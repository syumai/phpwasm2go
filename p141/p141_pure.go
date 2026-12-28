package p141

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p135"
	"unsafe"
)

func Fn69(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, j, d, e, c, g, k, h, l, n int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 0
	e = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j) < uint32(d) {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	h = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
a:
	d = d + 1
	e = e + 12
	goto d
b:
	m.StepsLeft = a - 1
	Fn9523(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
c:
	m.StepsLeft = a
	return
}
func Fn132(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, c, k, d, l, n, e, f int32
	g = 0
	if l0 == g {
		goto a
	}
	h = l0 + 12
	i = h
	j = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(i)))
	if c != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn9563(m, 16392)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(d))) = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if n == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = d
f:
	*(*int32)(unsafe.Add(b, uint32(h))) = d
	e = d
	f = 0
g:
	*(*int32)(unsafe.Add(b, uint32(e))) = f + 1
	m.StepsLeft = a
	return e + f<<4 + 8
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k != 1024 {
		e = c
		f = k
		goto g
	}
	i = c + 4
	j = c
	goto b
d:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	goto f
}
func Fn143(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, c, k, d, l, n, e, f int32
	g = 0
	if l0 == g {
		goto a
	}
	h = l0 + 4
	i = h
	j = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(i)))
	if c != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn9563(m, 16392)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(d))) = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = d
f:
	*(*int32)(unsafe.Add(b, uint32(h))) = d
	e = d
	f = 0
g:
	*(*int32)(unsafe.Add(b, uint32(e))) = f + 1
	m.StepsLeft = a
	return e + f<<4 + 8
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k != 1024 {
		e = c
		f = k
		goto g
	}
	i = c + 4
	j = c
	goto b
d:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	goto f
}
func Fn184(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, c, d, j, f, k, l, g, n, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(c) < uint32(e+i<<5)) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
		goto c
	}
	d = c + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j != 0 {
		goto e
	}
f:
	c = c + 32
	goto d
e:
	f = c + 24
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = -1
	goto f
g:
	m.StepsLeft = b - 1
	Fn12033(m, c+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == g {
		goto i
	}
	goto h
a:
	m.StepsLeft = b
	return
}
func Fn191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, h, i, e, n, j, k, c, d, o, l, f int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(h) <= uint32(l1) {
		f = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if i != h {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = n + l1<<5
a:
	m.StepsLeft = a
	return f
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = 5
	c = j + e<<(uint(k)%32)
	d = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j+i<<(uint(k)%32)) <= uint32(c) {
		f = g
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if o != 0 {
		goto f
	}
	l = d
g:
	c = c + 32
	d = l
	goto e
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(e) <= uint32(l1) {
		goto d
	}
	goto c
f:
	if l1 != d {
		l = d + 1
		goto g
	}
	m.StepsLeft = a
	return c
}
func Fn246(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, i, c, j, k, l, d, g, n, o, e, p, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == h {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = k + l<<4
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if g&65280 != 0 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (p - e) & (q + e)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn237(m, l0, f<<1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	goto d
}
func Fn252(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, h, i, c, e, j, k, l, n, o, p, q int32
	_ = n
	if l1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f == 7 {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn26374(m, l1, 75661976)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	m.StepsLeft = a - 1
	Fn166(m, p, 8466738, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	h = *(*int32)(unsafe.Add(b, uint32(d)+16))
	i = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = h
	e = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if j != 0 {
		goto f
	}
g:
	c = c + (g<<1&8 ^ 24)
	e = e - 1
	goto e
f:
	m.StepsLeft = a - 1
	Fn246(m, l0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto g
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	n = Fn7366(m, l1, 55, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn269(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, j, k, l, n, c, d, o, f, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(i-80)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	c = n
d:
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn166(m, k, 8687093, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	c = 0
	goto d
}
func Fn305(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, f, l, n, d, o, g, c, p, q, r, s, e int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(j-8)))
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	l = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if l != 0 {
		goto c
	}
	c = 0
d:
	if c == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	r = Fn456(m, c, c+16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
f:
	if e != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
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
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	d = n + 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	g = d + 32
	if o == 0 {
		d = g
		goto h
	}
	c = g - 40
	goto d
e:
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	m.StepsLeft = a - 1
	Fn166(m, p, 8687093, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return
}
func Fn314(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, e, d, k, l, n, o, f, g, p, c, q, r, s int32
	var t int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(j-8)))
	m.StepsLeft = a - 1
	d = Fn229(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+12))
	m.StepsLeft = a - 1
	Fn236(m, d, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	p = *(*int32)(unsafe.Add(b, uint32(f)+8))
	c = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(g+p<<5) {
		goto d
	}
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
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
d:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if q != 0 {
		goto f
	}
g:
	c = c + 32
	goto c
f:
	m.StepsLeft = a - 1
	Fn246(m, d, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
e:
	m.StepsLeft = a - 1
	s = Fn463(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	m.StepsLeft = a
	return
}
func Fn322(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, e, c, j, d, k, l, n, o, p, q, f, r, s, g int32
	var t int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn459(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn460(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	m.StepsLeft = a - 1
	Fn9667(m, l1, 8406913, 3, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9667(m, l1, 8683077, 5, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+9)))
	if q != 0 {
		goto c
	}
d:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+9)))
	if s != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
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
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = r + 1
	goto d
e:
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	t = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = t + 1
	goto f
}
func Fn323(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, d, k, l, e, n, o, f, p, q int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn9648(m, h, 8389961, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	e = Fn11430(m, l, 8406913, 3)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	f = Fn11430(m, o, 8683077, 5)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto d
	}
c:
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn458(m, d, f)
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
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn457(m, d, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn326(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, d, i, j, k, l, n, o, p, q int32
	e = m.G0
	c = e - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	g = Fn9648(m, f, 8637996, c+16)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn232(m, k-8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n-8)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn236(m, o, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Fn166(m, i, 8612536, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn336(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, k, l, n, o, e, f, g, p, q int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	j = Fn9648(m, i, 9005037, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn232(m, l-8)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(o-8)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn247(m, e, g, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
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
	Fn246(m, e, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn370(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, u, v, d, h, f, l, n, i, w, o, p, e, g, x int32
	var q, j, c, y, z, k, A, r, B int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u-8)))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = h - 1
	l = 0
	if uint32(h) <= uint32(f) {
		j = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != h {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w + f<<5
a:
	c = j
g:
	if c == 0 {
		goto h
	}
b:
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if r&65280 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return
	}
i:
	m.StepsLeft = b
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = 5
	e = o + i<<(uint(p)%32)
	g = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o+n<<(uint(p)%32)) <= uint32(e) {
		j = l
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if x != 0 {
		goto l
	}
	q = g
m:
	e = e + 32
	g = q
	goto k
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(i) <= uint32(f) {
		goto j
	}
	goto f
l:
	if f != g {
		q = g + 1
		goto m
	}
	c = e
	goto g
h:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	Fn166(m, y, 8687093, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn411(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, e, k, f, l, g, h, n, d, i, o, p, q, r, s int32
	j = m.G0
	c = j - 16
	m.G0 = c
	e = l0 - 8
	m.StepsLeft = a - 1
	Fn232(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if l1 == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if g == 10 {
		goto d
	}
	d = g
	i = l1
e:
	if d != 4 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn240(m, f, r, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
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
	m.StepsLeft = a - 1
	Fn246(m, f, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	d = n
	i = h + 8
	goto e
f:
	o = *(*int32)(unsafe.Add(b, _consts[3]))
	p = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(b, uint32(c))) = p
	m.StepsLeft = a - 1
	Fn166(m, o, 8610548, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, d, i, j, k, l, n, o, p, f, q, r, s, t, u int32
	var v, g, w, x, c int32
	_ = w
	h = m.G0
	e = h - 1040
	m.G0 = e
	d = -1
	if l0 == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn694(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn583(m, l0, 0, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn490(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != l2 {
		c = d
		goto b
	}
	f = 1
	m.StepsLeft = a - 1
	q = Fn583(m, l0, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn491(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 43 {
		goto c
	}
	m.StepsLeft = a - 1
	u = Fn598(m, l0, e+16, 1024, e+12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 <= u {
		c = 0
		goto b
	}
c:
	g = 1
	m.StepsLeft = a - 1
	w = Fn584(m, l0, g, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = e + 1040
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h int32
	var i, j, k int64
	d = m.G0
	c = d - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l3)))
	switch e - 16 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	k = *(*int64)(unsafe.Add(b, _consts[5]))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = k
	m.StepsLeft = a - 1
	Fn512(m, c, l1, l2, c+8)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *(*int64)(unsafe.Add(b, _consts[5]))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = j
	m.StepsLeft = a - 1
	Fn519(m, l1, l2, 1, 289, c+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto b
c:
	i = *(*int64)(unsafe.Add(b, _consts[5]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = i
	m.StepsLeft = a - 1
	Fn519(m, l1, l2, 1, 288, c+16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn524(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, k, g, l, n, o, p, q, r, h, s, t, e int32
	var f int64
	_ = o
	i = m.G0
	c = i - 32
	m.G0 = c
	f = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn609(m, l0, c+28)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if r == 0 {
		goto f
	}
	h = -1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if s == h {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn9675(m, l1, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	f = f - 1
	goto c
h:
	m.G0 = c + 32
	m.StepsLeft = a
	return e
b:
	goto h
d:
	e = 0
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)+28))
	g = c + 8
	m.StepsLeft = a - 1
	Fn616(m, l0, d, k, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	o = Fn11482(m, n, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9523(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
f:
	e = -1
	goto b
}
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, c, d, i, j, k, l, n, o, p, q, e int32
	var g, r int64
	_ = p
	f = 0
	h = m.G0
	c = h - 32
	m.G0 = c
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	m.StepsLeft = b - 1
	d = Fn609(m, l2, c+28)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	Fn629(m, d, c+8)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if l == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	p = Fn11483(m, o, c+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	e = -1
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = r
	e = f
	goto b
}
func Fn632(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, A, c, q, j, r, s, t, h, u, k, B, d, C, v, D int32
	var l, E, F, e, G, H, w, x, I, J, K, L, y, i, n, N int32
	var f, O, z, P, o, Q, R, g int32
	_ = K
	p = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = p
	q = l0
	j = p
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn26274(m, q, 10)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	t = 9104136
	h = c + 28
	if l0 != 0 {
		k = l0
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(h)))
	if u != 0 {
		k = u
		goto d
	}
	e = 0
a:
	if e != 0 {
		goto g
	}
h:
	m.G0 = c + 32
	m.StepsLeft = a
	return
f:
	s = 1
	q = r + s
	j = j + s
	goto e
d:
	m.StepsLeft = a - 1
	B = Fn26290(m, k, t)
	b = m.M
	a = m.StepsLeft
	d = B + k
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if C == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	D = Fn26278(m, d, t)
	b = m.M
	a = m.StepsLeft
	l = D + d
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if E != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	e = d
	goto a
i:
	v = 0
	*(*int32)(unsafe.Add(b, uint32(h))) = v
	e = v
	goto a
j:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(F)
	*(*int32)(unsafe.Add(b, uint32(h))) = l + 1
	e = d
	goto a
g:
	m.StepsLeft = a - 1
	G = Fn11437(m, j+1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	w = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = c + 8
	m.StepsLeft = a - 1
	Fn631(m, w, x)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	K = Fn11482(m, J, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	y = 9104136
	i = c + 28
	n = *(*int32)(unsafe.Add(b, uint32(i)))
	if n != 0 {
		goto l
	}
	g = 0
c:
	if g != 0 {
		w = g
		goto k
	}
	goto h
b:
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	N = Fn26290(m, n, y)
	b = m.M
	a = m.StepsLeft
	f = N + n
	O = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if O == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	P = Fn26278(m, f, y)
	b = m.M
	a = m.StepsLeft
	o = P + f
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if Q != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	g = f
	goto c
m:
	z = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = z
	g = z
	goto c
n:
	R = 0
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(R)
	*(*int32)(unsafe.Add(b, uint32(i))) = o + 1
	g = f
	goto c
}
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, g, j, k, l int32
	_ = j
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn26283(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn9571(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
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
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(g)
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	j = Fn10203(m, l0, c, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12033(m, c)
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
func Fn749(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, j, k, l, n, o, p, q, d, e, r, s int32
	_, _ = k, r
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(h-8)))
	if c != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	k = Fn10155(m, j, 8780502, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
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
	n = Fn693(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if i != 0 {
		goto e
	}
	goto d
f:
	p = *(*int32)(unsafe.Add(b, _consts[7]))
	if p == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
g:
	q = *(*int32)(unsafe.Add(b, _consts[6]))
	d = *(*int32)(unsafe.Add(b, uint32(c)+156))
	if d != 0 {
		goto i
	}
	e = 8464470
j:
	m.StepsLeft = a - 1
	r = Fn10155(m, q, e, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	e = d + 16
	goto j
}
func Fn751(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, c, n, f, o, g, p, q, r, d, h, s, t int32
	var i int32
	m.StepsLeft = b - 1
	Fn1421(m, l1)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn1421(m, l1)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = j + (k - l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if n&2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s = Fn581(m, l0, e, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = b
	return i
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn11966(m, l0+144, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	d = r
	h = q
g:
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = c + d
	m.StepsLeft = b
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if uint32(c) < uint32(o-g) {
		d = g
		h = f
		goto g
	}
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	base.MemoryCopy(m, d+h, e, c)
	goto i
c:
	i = -1
	goto d
}
func Fn780(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, e, h, c, i, j, k int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if d == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+128)))
	if g != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if c != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn745(m, l0, l1, 8881468, 5, 322, 323)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
b:
	e = 0
	m.StepsLeft = b - 1
	Fn9110(m, e, 1, 9053127, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if i&64 == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn781(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, e, h, c, i, j, k int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if d == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+128)))
	if g != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if c != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn745(m, l0, l1, 8881468, 5, 322, 324)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
b:
	e = 0
	m.StepsLeft = b - 1
	Fn9110(m, e, 1, 9053075, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if i&64 == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn789(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, j, k, g, d, l, e, n, o, h, i, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if k&8 == 0 {
		goto c
	}
	g = 10
d:
	d = 0
	m.StepsLeft = a - 1
	Fn9611(m, g, c, d, d, d)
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
	e = Fn1428(m, l0+48, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if o == 8 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = a - 1
	i = Fn728(m, h, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn746(m, l0, l1, i, e, 325)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = 1
	m.StepsLeft = a - 1
	Fn9610(m, f, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		g = f
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	h = l0 + 16
	goto g
h:
	m.StepsLeft = a - 1
	Fn592(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn1522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, e, n, o, c, p, f, q, r, g, h, i, j, s, t int32
	var k, u, v int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if l&8 != 0 {
		goto c
	}
	if d < 3 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o != 6 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn1402(m, l2, 8879303, 5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = l0 + 48
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn1405(m, c, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = f
	h = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h - 1
	if i == 0 {
		goto e
	}
	j = g + 16
	m.StepsLeft = a - 1
	s = Fn1409(m, c, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		g = j
		h = i
		goto d
	}
	k = 0
	m.StepsLeft = a - 1
	Fn9110(m, k, 2, 9051808, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1404(m, c, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn9611(m, 10, d, e, e, e)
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
	m.StepsLeft = a
	return c
}
func Fn1613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, r, f, s, c, t, u, g, h, v, i, j, k, l, w int32
	var n, o, x, y, p, q int32
	d = 0
	e = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != e {
		goto c
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn9628(m, c, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
	Fn9611(m, j, k, 0, l, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	o = Fn705(m, l2, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	y = int32(*(*uint8)(unsafe.Add(b, uint32(o)+4)))
	if y&64 != 0 {
		goto g
	}
	p = 262
h:
	q = p
	goto f
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9610(m, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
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
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	n = u
	goto b
g:
	p = 6
	goto h
}
func Fn1660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, c, k, l, d, f, g, h, n, o, i, j int32
	e = l0
	c = l1 + l0<<4
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		k = *(*int32)(unsafe.Add(b, uint32(c+8)))
		if k&134217727 != 0 {
			break
		}
		l = *(*int32)(unsafe.Add(b, uint32(c)))
		if l != 1 {
			break
		}
		e = e - 1
		c = c - 16
		continue
		break
	}
	*(*int32)(unsafe.Add(b, uint32(c+12))) = -1
	d = e
	f = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 0 {
			g = 4
			h = l1 + d<<(uint(g)%32)
			n = *(*int32)(unsafe.Add(b, uint32(h)+8))
			o = *(*int32)(unsafe.Add(b, uint32(h)))
			i = n&134217727 + o&33554431
			j = d - i
			*(*int32)(unsafe.Add(b, uint32(l1+j<<(uint(g)%32))+12)) = i
			d = j
			f = f + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return f
}
func Fn1724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	d := m.M
	var e, f, b, c int32
	var g int64
	e = 0
	f = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if base.B2i32(l1 == e)|base.B2i32(32768 < uint32(l2)) == e {
		b = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if b == l2 {
				break
			}
			g = *(*int64)(unsafe.Add(d, uint32(b+l3)))
			c = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if c != 32 {
					*(*int32)(unsafe.Add(d, uint32(f+(c+base.I32_wrap_i64(int64(uint64(g*-2064201331557805312)>>44)))&1048575<<2))) = 0
					c = c + 8
					continue
				}
				break
				break
			}
			b = b + 1
			continue
			break
		}
	} else {
		base.MemoryFill(m, f, int32(0), int32(4194304))
	}
	m.StepsLeft = a
	return
}
func Fn1728(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, b, d int32
	var g, h, l, n, i, j, o, p, k float64
	e = l0
	f = l1
	g = float64(0)
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f == 0 {
			break
		}
		d = *(*int32)(unsafe.Add(c, uint32(e)))
		j = base.F64_convert_i32_u(d)
		if uint32(d) <= 255 {
			o = *(*float64)(unsafe.Add(c, uint32(d<<3)+uint32(_consts[8])))
			k = o
		} else {
			m.StepsLeft = a - 1
			p = Fn26197(m, j)
			c = m.M
			a = m.StepsLeft
			k = p
		}
		e = e + 4
		f = f - 1
		g = base.F64_add(g, base.F64_mul(k, j))
		b = b + d
		continue
		break
	}
	h = base.F64_convert_i32_u(b)
	if uint32(b) <= 255 {
		l = *(*float64)(unsafe.Add(c, uint32(b<<3)+uint32(_consts[8])))
		i = l
	} else {
		m.StepsLeft = a - 1
		n = Fn26197(m, h)
		c = m.M
		a = m.StepsLeft
		i = n
	}
	m.StepsLeft = a
	return base.F64_sub(base.F64_mul(i, h), g)
}
func Fn1807(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, e, l, f, n, d, o, p, g, q, h, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1805(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11815(m, c, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 12
	l = *(*int32)(unsafe.Add(a, uint32(l0-e)))
	*(*int32)(unsafe.Add(a, uint32(c-e))) = l
	f = 7
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0-f))))
	*(*uint8)(unsafe.Add(a, uint32(c-f))) = uint8(n)
	d = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if d != 0 {
		goto b
	}
c:
	g = 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-g))))
	*(*uint8)(unsafe.Add(a, uint32(c-g))) = uint8(q)
	h = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c-4))) = d
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	goto g
d:
	m.StepsLeft = b - 1
	r = Fn2075(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = r
	goto e
}
func Fn1875(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var q, a, e, f, d, g, h, i, r, j, k, l, s, t int32
	var n, o, p int64
	q = m.G0
	a = q - 16
	m.G0 = a
	if l0 < 0 {
		e = 45
	} else {
		e = 43
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = e
	n = base.I64_rem_s(l0, int64(60))
	f = base.I32_wrap_i64(n)
	d = 31
	g = f >> (uint(d) % 32)
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = f ^ g - g
	o = 3600
	p = base.I64_div_s(l0, o)
	h = base.I32_wrap_i64(p)
	i = h >> (uint(d) % 32)
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = h ^ i - i
	r = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(l0-p*o)), int32(60))
	j = base.I32_extend16_s(r)
	k = j >> (uint(d) % 32)
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = j ^ k - k
	if n == 0 {
		l = 8813616
	} else {
		l = 8813628
	}
	m.StepsLeft = b - 1
	s = Fn12085(m, 0, l, a)
	c = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		m.StepsLeft = b
		return 0
	}
	m.G0 = a + 16
	m.StepsLeft = b
	return s
}
func Fn1914(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, e, j, k, l, n, o, p, d, q int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	j = Fn9649(m, g, e, 8637888, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1915(m, l, n)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1953(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, c, n, o, p, q, r, d, f, s, t, g, h, u int32
	var v, w, x, i, j, y int32
	_ = p
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = e - 20
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e-28)))
	m.StepsLeft = b - 1
	p = Fn9657(m, l1, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = r - 8
	m.StepsLeft = b - 1
	f = Fn2070(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, t, int32(224))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h != 0 {
		goto d
	}
	i = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = j
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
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
	m.StepsLeft = b - 1
	u = Fn9580(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = u
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x
	goto e
}
func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, j, k, l, n, h, o, f, i, d, p, q, r, s int32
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
	e = Fn2031(m, c+4, c+12)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966785
	m.StepsLeft = b - 1
	l = Fn9580(m, 8790403)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		o = *(*int32)(unsafe.Add(a, uint32(h)+12))
		f = h
		i = o
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn2031(m, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4 - l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(q)
	m.StepsLeft = b - 1
	r = Fn9580(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	goto e
}
func Fn2092(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i int64
	var c, j, k, l, n, o int32
	d = 86400
	e = base.I64_div_s(l1, d)
	m.StepsLeft = b - 1
	Fn2090(m, (l1-e*d)>>63+e, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	f = 86400
	g = base.I64_rem_s(l1, f)
	h = g>>63&f + g
	j = base.I32_wrap_i64(h)
	k = 60
	l = base.I32_rem_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(l)
	n = base.I32_div_u_s(j, int32(3600))
	i = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
	o = base.I32_div_s(base.I32_wrap_i64(i*4294963696+h), k)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(o)
	m.StepsLeft = b
	return
}
func Fn2113(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k int32
	d = m.G0
	c = d + -64
	m.G0 = c
	m.StepsLeft = a - 1
	Fn7953(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8677294
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8433845
	m.StepsLeft = a - 1
	Fn7956(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8971035
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8604029
	m.StepsLeft = a - 1
	Fn7956(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[10]))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8604068
	m.StepsLeft = a - 1
	Fn7956(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8798651
	*(*int32)(unsafe.Add(b, uint32(c))) = 8500217
	m.StepsLeft = a - 1
	Fn7956(m, 2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7955(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.G0 = c - -64
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, i, j, k, l, n, o, p, q int32
	var d int64
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
a:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	if c == 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 18
	m.StepsLeft = b - 1
	i = Fn12616(m, 8753212)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	m.StepsLeft = b - 1
	l = Fn12616(m, 8630014)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
		goto d
	}
b:
	m.StepsLeft = b
	return
}
func Fn2123(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, l, e, f, n, o, i, p, g, j, q, r, s, t, u int32
	var k, v, w, h int32
	d = 0
	if l0 == d {
		h = d
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		h = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = l - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	if e == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = e
b:
	m.StepsLeft = b
	return h
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn12412(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		goto k
	}
	k = g
l:
	m.StepsLeft = b - 1
	Fn9523(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn11494(m, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn9568(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = u
	goto l
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, h, i, j, d, k, g, l, c, n int32
	_ = i
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn9545(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
a:
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 == h {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn2122(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	m.StepsLeft = b
	return
}
func Fn2164(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	k := m.M
	var d, c, f, g, a, h, i, j, e int32
	if l1 == 0 {
		goto c
	}
	d = l0
	c = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	g = base.B2i32(c != f)
	if c == f {
		e = g
		goto a
	}
	a = int32(*(*uint8)(unsafe.Add(k, uint32(d))))
	h = a - 33
	if int32(1)<<(uint(h)%32)&13949 != 0 {
		goto e
	}
	i = 0
f:
	if i|base.B2i32(uint32(a-94) < 3) != 0 {
		goto b
	}
	switch a - 124 {
	case 0, 2:
		goto b
	default:
	}
	if uint32((a-48)&255) < 10 {
		goto b
	}
	if 25 < uint32((a&223-65)&255) {
		e = g
		goto a
	}
b:
	j = 1
	d = d + j
	c = c - j
	goto d
a:
	m.StepsLeft = b
	return e
c:
	e = 1
	goto a
e:
	i = base.B2i32(uint32(h) <= 13)
	goto f
}
func Fn2167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var h, j, b, e, f, g, i, c int32
	h = 0
	j = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if 9 < uint32((j-48)&255) {
		c = h
		goto a
	}
	b = l0 + 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if e == 0 {
		goto c
	}
	if uint32((e-48)&255) < 10 {
		b = b + 1
		goto b
	}
	if 25 < uint32((e&223-65)&255) {
		c = h
		goto a
	}
c:
	*(*int32)(unsafe.Add(d, uint32(l1))) = b
	f = b
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(d, uint32(f))))
	i = base.B2i32(g == 0)
	if g == 0 {
		c = i
		goto a
	}
	if uint32((g&223-65)&255) < 26 {
		f = f + 1
		goto d
	}
	c = i
a:
	m.StepsLeft = a
	return c
}
func Fn2256(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, k, l, n, d, o, p, q int32
	e = 0
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(e)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 15
	m.StepsLeft = a - 1
	h = Fn9648(m, g, 8824648, c)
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
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	m.StepsLeft = a - 1
	k = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(b, _consts[12]))
	if j != 0 {
		goto d
	}
	d = 1515
e:
	m.StepsLeft = a - 1
	Fn16367(m, n, 2, d, l1, 9479, 9480, 9481)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn11519(m, p, 1516, 1517, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
d:
	d = 1514
	goto e
}
func Fn2261(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, f, l, n, d, o, p, g, q, e int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	j = Fn9648(m, i, 8870420, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if l == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn2297(m, f+16)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = -1
e:
	if e == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9623(m, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	if d == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+12))
	g = p
h:
	m.StepsLeft = a - 1
	Fn2309(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = g
	goto e
g:
	g = 0
	goto h
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn2262(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, f, k, l, d, n, o, p, e int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn9648(m, h, 8870420, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn2297(m, f+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = -1
e:
	if e == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9623(m, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn2309(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn2273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, s, i, E, j, t, k, l, F, u, G, v, c, w, g int32
	var h, x, n, H, o, y, p, q, I, z, J, A, d, B, K, L int32
	var r, N, O, P, C, Q, R, S, T, U, D, V, W int32
	_ = V
	if l1 != 75554688 {
		goto d
	}
	e = 8904041
	f = 0
	m.StepsLeft = a - 1
	Fn26104(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	s = Fn26275(m, e, 61)
	b = m.M
	a = m.StepsLeft
	if e == s {
		goto e
	}
	i = s - e
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[13]))))
	if E != 0 {
		c = f
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[14]))
	if j == 0 {
		c = f
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)))
	if t == 0 {
		c = f
		goto b
	}
	k = t
	l = j + 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn26285(m, e, k, i)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(b, uint32(l)))
	if v != 0 {
		k = v
		l = l + 4
		goto f
	}
	c = f
b:
	w = c
i:
	if w != 0 {
		goto d
	}
	g = 8904029
	h = 0
	m.StepsLeft = a - 1
	Fn26104(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn26275(m, g, 61)
	b = m.M
	a = m.StepsLeft
	if g == x {
		goto j
	}
	n = x - g
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[15]))))
	if H != 0 {
		d = h
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[14]))
	if o == 0 {
		d = h
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	if y == 0 {
		d = h
		goto c
	}
	p = y
	q = o + 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn26285(m, g, p, n)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(b, uint32(q)))
	if A != 0 {
		p = A
		q = q + 4
		goto k
	}
	d = h
c:
	B = d
n:
	if B == 0 {
		goto o
	}
d:
	m.StepsLeft = a - 1
	K = Fn15580(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return K
o:
	m.StepsLeft = a - 1
	r = Fn15263(m, 10722560, 69)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r == 0 {
		goto p
	}
	if l0 == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	S = *(*int32)(unsafe.Add(b, uint32(R)+20))
	m.StepsLeft = a - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = T
r:
	m.StepsLeft = a - 1
	V = Fn15218(m, r)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a
	return D
e:
	w = 0
	goto i
s:
	c = u + 1
	goto b
g:
	u = k + i
	G = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if G == 61 {
		goto s
	}
	goto h
j:
	B = 0
	goto n
t:
	d = z + 1
	goto c
l:
	z = p + n
	J = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if J == 61 {
		goto t
	}
	goto m
a:
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a
	return 0
q:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8574791)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn16181(m, 14, 105, C, C)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	D = 0
	goto r
}
func Fn2318(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, o, c, p, q, j, r, e, s, f, d, t, k, u, l, g int32
	var v, w, x, y, z, A, n, B, h int32
	_, _ = w, z
	i = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, _consts[12]))
	q = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	j = Fn15509(m, p, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	if j == 0 {
		h = i
		goto b
	}
	e = c + 12
	if e != 0 {
		goto c
	}
	f = 0
d:
	if f != 0 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	k = t
h:
	if d == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+4))
	l = u
j:
	m.StepsLeft = a - 1
	g = Fn15442(m, 58527708, l0, e, k, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn15505(m, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	f = s
	goto d
e:
	d = f + 8
	goto f
g:
	k = 0
	goto h
i:
	l = 0
	goto j
k:
	m.StepsLeft = a - 1
	w = Fn16183(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15507(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn16184(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto l
m:
	h = n
	goto b
}
func Fn2319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, o, c, p, q, j, r, e, s, f, d, t, k, u, l, g int32
	var v, w, x, y, z, A, n, B, h int32
	_, _ = w, z
	i = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, _consts[12]))
	q = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	j = Fn15509(m, p, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	if j == 0 {
		h = i
		goto b
	}
	e = c + 12
	if e != 0 {
		goto c
	}
	f = 0
d:
	if f != 0 {
		goto e
	}
	d = 0
f:
	if d == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	k = t
h:
	if d == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+4))
	l = u
j:
	m.StepsLeft = a - 1
	g = Fn15462(m, l0, l1, 58527708, e, k, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn15505(m, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	f = s
	goto d
e:
	d = f + 8
	goto f
g:
	k = 0
	goto h
i:
	l = 0
	goto j
k:
	m.StepsLeft = a - 1
	w = Fn16183(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15507(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn16184(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto l
m:
	h = n
	goto b
}
func Fn2417(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, f, j, e, c, d, k, g, l int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[17]))
	if uint32(f) <= 5 {
		goto b
	}
	e = 8542784
c:
	m.StepsLeft = a - 1
	c = Fn26283(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9571(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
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
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn9609(m)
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
	j = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[18])))
	e = j
	goto c
e:
	base.MemoryCopy(m, g, e, c)
	goto f
}
func Fn2500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, k, l, f, e, n, o, p, q, r, g, s, t, u int32
	var v, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if j&1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l) < uint32(f+l2) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	p = Fn14131(m, o, l1, l2, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = r + l2
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(s) <= uint32(g) {
		goto e
	}
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	i = l2
g:
	m.StepsLeft = b
	return i
b:
	d = 0
	m.StepsLeft = b - 1
	Fn2438(m, d, d, 8400675, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
c:
	e = 0
	m.StepsLeft = b - 1
	Fn2438(m, e, e, 8924918, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	i = -1
	goto g
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	u = t | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = v
	goto f
}
func Fn2634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	o := m.M
	var c, b, e, p, d, f, g, h, i, j, k, l, n, q, v, r int32
	var s, t, u int32
	c = l1
	b = l2
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b != 0 {
			p = 4
			if uint32(p) <= uint32(b) {
				d = p
			} else {
				d = b
			}
			if uint32(b) <= 3 {
				g = 0
				i = 1
				k = d
				n = c
				f = g
				h = i
				j = k
				l = n
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if j == 0 {
						u = f
						break
					}
					q = 1
					v = int32(*(*int8)(unsafe.Add(o, uint32(l))))
					g = h*v + f
					i = h * 10
					k = j - q
					n = l - q
					f = g
					h = i
					j = k
					l = n
					continue
					break
				}
			} else {
				r = *(*int32)(unsafe.Add(o, uint32(c-3)))
				s = 983055
				t = int32(uint32(r)>>8)&s + r&s*10
				u = t&255*100 + int32(uint32(t)>>16)
			}
			*(*int32)(unsafe.Add(o, uint32(l0+e<<2))) = u
			c = c - d
			b = b - d
			e = e + 1
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn2685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, j, e, f, g, k, l, n, h, o, p, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l3 != 0 {
		goto d
	}
e:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+e))) = uint8(f)
	m.StepsLeft = b - 1
	g = Fn2686(m, l0, f, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l4
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	h = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = p
f:
	m.StepsLeft = b
	return i
c:
	i = d
	goto f
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, e, l2, l3)
	goto e
}
func Fn2690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, d, j, k, l, n, o, e, p int32
	if l2 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn9571(m, l2&-8+24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	d = c + 16
	if l2 != 0 {
		goto d
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+d))) = uint8(j)
	m.StepsLeft = a - 1
	k = Fn2686(m, l0, c, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	e = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return k
c:
	f = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	g = Fn2686(m, l0, f, l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = a
		return g
	}
a:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, d, l1, l2)
	goto e
}
func Fn2746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, d, i, j, q, c, k, r, l, s, t, u, n, v, f int32
	var h, o, w, g, x, y int32
	_ = t
	e = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j == 0 {
		c = e
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)))
	c = q
b:
	k = 0
	if base.B2i32(c == k)|base.B2i32(l1 < k) != 0 {
		g = e
		goto c
	}
	m.StepsLeft = a - 1
	Fn2737(m, d+8, l0, c, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if l == 0 {
		goto e
	}
	n = l
f:
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = n
	h = v
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 0
	if base.B2i32(f == o)|base.B2i32(h <= o) != 0 {
		g = f
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(f)+24))
	f = w
	h = h - 1
	goto g
c:
	m.StepsLeft = a - 1
	Fn2732(m, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s == 5 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	n = u
	goto f
i:
	m.StepsLeft = a - 1
	t = Fn3065(m, c)
	b = m.M
	a = m.StepsLeft
	goto j
h:
	m.StepsLeft = a - 1
	Fn2738(m, l0, g, l1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, k, e, l, g, c, d, n, i, j int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(h)))
	e = k
a:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+60))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn2683(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return -1
	}
d:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	c = Fn26283(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9571(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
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
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(j)
	m.StepsLeft = a
	return j
e:
	base.MemoryCopy(m, i, g, c)
	goto f
}
func Fn2768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, k, e, l, g, c, d, n, i, j int32
	f = 0
	if l0 == f {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(h)))
	e = k
a:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+56))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn2683(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return -1
	}
d:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	c = Fn26283(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9571(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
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
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(j)
	m.StepsLeft = a
	return j
e:
	base.MemoryCopy(m, i, g, c)
	goto f
}
func Fn2844(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, d, e, j, k, l, n, o, p, q int32
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	m.StepsLeft = c - 1
	h = Fn9648(m, g, 9005037, b+16)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn2972(m, e, o, p)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn12108(m, 0, 8860010, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, n, e, o, f, p, g, q, h, r, i, s, j, k, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[20]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn2695(m, e, n)
	a = m.M
	b = m.StepsLeft
	f = o
e:
	if f != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	q = Fn2695(m, g, p)
	a = m.M
	b = m.StepsLeft
	h = q
g:
	if h != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn2695(m, i, r)
	a = m.M
	b = m.StepsLeft
	j = s
i:
	if j != 0 {
		goto a
	}
	k = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, t, v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = k
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, z, 8949227, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		c = k
		goto c
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, D, E)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = G
c:
	m.StepsLeft = b
	return c
d:
	f = 0
	goto e
f:
	h = 0
	goto g
h:
	j = 0
	goto i
b:
	m.StepsLeft = b
	return 0
}
func Fn2923(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, h, c, o, p, q, r, f, i, s, e, t, u int32
	var g, v, j, w int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = h - 16
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto f
	}
	f = 0
	if c == f {
		e = f
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		e = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	e = s
c:
	m.StepsLeft = b - 1
	t = Fn2971(m, e, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8860010, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = v + 1
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
d:
	m.StepsLeft = b - 1
	Fn12444(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2936(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, c, e, f, g, l, n, o, h, p, i, q, j, r, s int32
	var t, u int32
	k = m.G0
	d = 16
	c = k - d
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = e - d
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if h < 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	q = *(*int32)(unsafe.Add(b, uint32(i)+32))
	m.StepsLeft = a - 1
	j = Fn12430(m, q, l2+16, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn2933(m, l1, i, f, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if uint32(s-1) < 4294967294 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn12405(m, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(e)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn12108(m, 0, 8860010, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9618(m, 2, 8656938, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var b, e, f, c, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if b != 0 {
		if l1 == 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b
		}
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
		e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
		if l2 == 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
			f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
			*(*int32)(unsafe.Add(a, uint32(l2)+28)) = f
		}
		c = b
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			if c == 0 {
				break
			}
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
			g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
			if c == g {
				break
			}
			h = *(*int32)(unsafe.Add(a, uint32(c)+24))
			c = h
			continue
			break
		}
		*(*int64)(unsafe.Add(a, uint32(l3)+12)) = 0
	} else {
	}
	m.StepsLeft = d
	return b
}
func Fn3064(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, g, p, q, r, h, s, t, u, d, e int32
	var i, v, f, w, x int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	l = Fn9648(m, k, 8534176, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = 0
	m.StepsLeft = a - 1
	p = Fn26348(m, o, g, g)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn12429(m, 0, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = u - 16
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
	v = *(*int32)(unsafe.Add(b, uint32(i)))
	f = v
c:
	if f != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	Fn2149(m, d, h, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2683(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn2683(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn2153(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, e, i, j, k, l, n, o, p, q, r, s, t int32
	var d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3074(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch k {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn2728(m, r, s, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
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
	Fn12108(m, e, 8859181, c)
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
e:
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn3078(m, l3, p, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = l3
	goto b
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	Fn12109(m, n, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn3097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, g, h, b, i, e, f int32
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = l1
	c = l2 + 4192
	if l1 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if g == 0 {
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = 10866412
a:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	i = base.B2i32(l1 == b)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	if l1 == b {
		goto d
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e
	if l1 == b {
		goto f
	}
	f = c
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = f
	return
b:
	d = 44
	base.MemoryFill(m, l2+d, int32(0), d)
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = l1
	goto c
d:
	e = l0
	goto e
f:
	f = 0
	goto g
}
func Fn3100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, e, b, r, s, t, u, g, v, h, f, i, w, x, j, k int32
	var y, z, A, B, d, C, D, E, F, l, G, n, H, I, J, o int32
	var K, L, N, p int32
	_ = A
	q = m.G0
	e = q - 16
	m.G0 = e
	b = l3 + 32
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 8 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(v) < uint32(h+f) {
		goto a
	}
	i = f << 2
	if i != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + f
a:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if j != 0 {
		goto h
	}
i:
	d = l3 + 4
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 8 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if o != 0 {
		goto l
	}
b:
	p = 1
m:
	m.G0 = e + 16
	m.StepsLeft = c
	return p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		goto a
	}
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, w+h<<2, g, i)
	goto g
h:
	k = l3 + 4192
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	y = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = c - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3+4, e+12, k+j<<2)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto i
	}
n:
	m.StepsLeft = c
	return 0
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if E == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(F) < uint32(l+3) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = G + l
	H = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + 3
c:
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	m.StepsLeft = c - 1
	L = Fn3104(m, l0, l1, l2, o, l3+96, K, l4, l5)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	if L == 0 {
		p = 0
		goto m
	}
	goto b
	goto b
}
func Fn3154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, k, c, l, n, h, d, e, o, i, j int32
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
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	c = k
a:
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n != 3 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	d = Fn26283(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(j)
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b - 1
	Fn2683(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, i, h, d)
	goto f
}
func Fn3273(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, o, p, q, r, e, s, f, g, h, j, t, k, c, u int32
	var l, v, w, x, i, y, z, A, B, C int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	q = Fn12479(m, p, 8485500, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn3268(m, q, d+15)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if e == f {
		goto d
	}
	if e == 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	g = e
	h = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if j != t {
		goto h
	}
	k = 1
	if j != 0 {
		g = g + k
		h = h + k
		goto g
	}
	c = 1
b:
	if c == 0 {
		goto i
	}
j:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	if A == 1 {
		goto k
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	c = 1
	goto b
e:
	c = 0
	goto b
f:
	c = 0
	goto b
h:
	c = 0
	goto b
i:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	l = u + 1
	if l != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn9523(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11494(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11433(m, l0, i, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3267(m, l0, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto j
l:
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = l
	goto m
k:
	B = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3293(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, g, z, c, G, A, H, o, h, I, p, i, J, K, q, j int32
	var L, N, k, O, P, Q, B, d, e, r, R, C, l, s, S, T int32
	var n, t, U, V, f, u, v, D, W, X, w, x, E, Y, Z, y int32
	var aa int32
	F = m.G0
	g = F - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	c = z - 72
	m.StepsLeft = a - 1
	Fn3273(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(b, uint32(z-24)))
	H = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if base.B2i32(A == H)&base.B2i32(A != -1) != 0 {
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = o
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if I&4 != 0 {
		goto j
	}
	q = 8
	j = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == h {
		k = h
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+16))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L+q))))
	if N != 0 {
		goto l
	}
	q = q + 24
	j = j + 1
	goto k
i:
	m.StepsLeft = a
	return
c:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = aa
	m.G0 = g + 16
	m.StepsLeft = a
	return
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(g)+12))
	P = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if O == P {
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = Q + 1
	B = g + 12
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(e) < uint32(d) {
		goto m
	}
	r = e
n:
	R = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = R & 4
	if C != 0 {
		goto o
	}
	n = e
	t = e*24 + 8
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == r {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U+t))))
	if V != 0 {
		f = n
		goto e
	}
	n = n + 1
	t = t + 24
	goto p
a:
	*(*int32)(unsafe.Add(b, uint32(g+12))) = k
	goto d
j:
	p = 8
	i = o
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == h {
		k = h
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+16))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(J+p))))
	if K == 0 {
		p = p + 16
		i = i + 1
		goto q
	}
	k = i
	goto a
l:
	k = j
	goto a
f:
	goto d
m:
	r = d
	goto n
b:
	goto f
e:
	if uint32(d) <= uint32(f) {
		goto b
	}
	if C != 0 {
		goto r
	}
	w = f
	x = f*24 + 32
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == d-1 {
		goto g
	}
	E = w + 1
	Y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y+x))))
	if Z == 0 {
		w = E
		x = x + 24
		goto s
	}
	y = E
h:
	*(*int32)(unsafe.Add(b, uint32(B))) = y
	goto f
o:
	l = e
	s = e<<4 | 8
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == r {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S+s))))
	if T != 0 {
		f = l
		goto e
	}
	l = l + 1
	s = s + 16
	goto t
g:
	y = d
	goto h
r:
	u = f
	v = f<<4 + 24
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == d-1 {
		goto g
	}
	D = u + 1
	W = *(*int32)(unsafe.Add(b, uint32(c)+16))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W+v))))
	if X == 0 {
		u = D
		v = v + 16
		goto u
	}
	y = D
	goto h
}
func Fn3327(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, p, q, A, B, C, r, s, D, g, t, E, F, h, i int32
	var G, u, j, v, d, e, H, w, I, J, x, k, y, l, n, K int32
	var o, L, N, O, P, Q, f int32
	_, _ = E, P
	z = m.G0
	c = z - 16
	m.G0 = c
	if l1 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto g
	}
	g = r
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto i
	}
	h = t
j:
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = *(*int32)(unsafe.Add(a, uint32(i+(G|h)<<2)))
	if u == -1 {
		goto c
	}
	j = u + i
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v == l1 {
		l = j
		goto d
	}
	d = j
	e = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(H != h) != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != I {
		goto e
	}
	m.StepsLeft = b - 1
	J = Fn26270(m, e+16, l1+16, w)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		l = d
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == -1 {
		goto c
	}
	k = x + i
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y != l1 {
		d = k
		e = y
		goto k
	}
	l = k
d:
	n = l
l:
	if n != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	o = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3321(m, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	P = Fn11468(m, O, l1, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = o
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.StepsLeft = b - 1
	Fn3321(m, q)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = C
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	s = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	g = s
	goto h
i:
	m.StepsLeft = b - 1
	E = Fn11993(m, l1)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = F
	goto j
c:
	n = 0
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	f = K
	goto b
}
func Fn3343(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, a, h, i, j, k, d, e, l, n, o, p, q, f int32
	g = m.G0
	a = g - 32
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 16
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 20
	m.StepsLeft = c - 1
	i = Fn9648(m, h, 8486017, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(b, uint32(k-16)))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+20))
	o = *(*int32)(unsafe.Add(b, uint32(a)+16))
	m.StepsLeft = c - 1
	p = Fn13192(m, d, n, o)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	f = 3
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = f
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 0
	m.StepsLeft = c - 1
	Fn12108(m, e, 8424598, e)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	f = 2
	goto e
}
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, g, e, h, l, n, o, p, c, q, i, f, d, r, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) < uint32(j) {
		goto c
	}
	g = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	e = g << 4
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn9572(m, h, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c != 0 {
		i = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3421(m, l0, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
b:
	f = l1 << 4
	d = 0
	*(*int32)(unsafe.Add(a, uint32(i+f)+4)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(r+f)+8)) = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(s+f)+12)) = d
	m.StepsLeft = b
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = k
	goto b
d:
	m.StepsLeft = b - 1
	l = Fn9571(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto e
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, j, x, y, k, z, d, l, A, B, e, f, g, n int32
	var o, p, h, q, i, r, s, t, u int32
	v = m.G0
	c = v - 864
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn3440(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	k = Fn3440(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j == k {
		goto b
	}
	if uint32(k) < uint32(j) {
		goto c
	}
	t = 1
d:
	u = t
e:
	m.G0 = c + 864
	m.StepsLeft = a
	return u
a:
	m.StepsLeft = a
	return 0
b:
	d = 432
	l = c + d
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, l, A, d)
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	base.MemoryCopy(m, c, B, d)
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+452)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	f = l
	g = c
	n = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if o == p {
		goto g
	}
	i = o - p
h:
	if i <= 0 {
		goto i
	}
	r = -1
j:
	if i != 0 {
		goto k
	}
	s = 0
l:
	u = s
	goto e
g:
	h = 1
	q = n - h
	if q != 0 {
		f = f + h
		g = g + h
		n = q
		goto f
	}
	i = e
	goto h
i:
	r = 1
	goto j
k:
	s = r
	goto l
c:
	t = -1
	goto d
}
func Fn3532(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, u, v, w, l, d, n, o, f, p, q, g, h, i, e int32
	var r, j, k, x, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 8
	m.StepsLeft = a - 1
	v = Fn9648(m, u, 8534176, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = -264
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = d + 12
	if n == 0 {
		s = 2
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[26])))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(f == 0)|base.B2i32(f != p) != 0 {
		j = f
		k = p
		goto a
	}
	q = 1
	g = o + q
	h = l + q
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
		goto a
	}
	r = 1
	if e == i {
		g = g + r
		h = h + r
		goto g
	}
	j = e
	k = i
a:
	if j-k != 0 {
		d = n
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	s = 4
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = s
	goto d
}
func Fn3678(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, e, f, j, k, g, l, n, o int32
	h = m.G0
	c = h - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	i = *(*int32)(unsafe.Add(b, _consts[28]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	e = 2
	if uint32(e) <= uint32(d) {
		goto c
	}
	f = d
d:
	m.StepsLeft = a - 1
	j = Fn9648(m, f, 9004766, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if 13 <= uint32(g) {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[29])))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	f = e
	goto d
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn9618(m, 2, 8478522, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3729(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, k, l, c, d, n, o, p, q, r, s int32
	var t, u int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[30]))))
	m.StepsLeft = a - 1
	Fn3804(m, e, l1)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	if g == 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[31])))
	m.StepsLeft = a - 1
	Fn3806(m, j, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	if l != 0 {
		goto b
	}
	c = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 1024 {
		goto b
	}
	d = l0 + c
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d+16))))
	m.StepsLeft = a - 1
	Fn3804(m, n, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d+1040))))
	m.StepsLeft = a - 1
	Fn3804(m, p, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d+2064))))
	m.StepsLeft = a - 1
	Fn3804(m, r, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[32]))))
	m.StepsLeft = a - 1
	Fn3804(m, t, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = c + 4
		goto e
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn3805(m, h, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, d, l, e, c, n, o, p, q, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	if l2 < f {
		b = l3
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	if g < l2 {
		b = l3
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	if l1 < h {
		b = l3
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	if i < l1 {
		b = l3
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j+l2<<2)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(k+l1))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if d == l {
		goto b
	}
	c = l0 + d<<2
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	p = *(*int32)(unsafe.Add(a, uint32(c)+1040))
	q = *(*int32)(unsafe.Add(a, uint32(c)+2064))
	b = n<<16 + o<<24 + p<<8 + q
a:
	return b
b:
	if l3 == -1 {
		goto c
	}
	e = l3
d:
	return e
c:
	e = 2130706432
	goto d
}
func Fn3795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, f, i, j, k, l, n, o, g, p, q, c, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d + l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < e {
		goto c
	}
	g = d
d:
	if l2 != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = q + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn3835(m, f, 2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn3796(m, l0, e<<1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = o
	goto d
b:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, p+g, l1, l2)
	goto f
}
func Fn3823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, h, e, b, i, j, f, k, d int32
	if l2 != 0 {
		goto b
	}
c:
	if l3 != 0 {
		goto d
	}
e:
	if l4 != 0 {
		goto f
	}
g:
	g = -6
	if l0 == 0 {
		d = g
		goto a
	}
	h = l0
	e = l1
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
		d = g
		goto a
	}
	if e != 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
k:
	if l3 != 0 {
		goto l
	}
m:
	f = 0
	if l4 == f {
		d = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	d = f
a:
	m.StepsLeft = c
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto g
i:
	h = b + 12
	e = e - 1
	goto h
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto k
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	goto m
}
func Fn3988(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, r, i, s, d, t, u, j, v, k, l, w, n, f, x int32
	var y, z, A, o, e, B, g, h, p, C, D, E, F int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != 1 {
		goto e
	}
	d = l0 + 48
	m.StepsLeft = a - 1
	t = Fn3950(m, d, c+12, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = 1
	v = *(*int32)(unsafe.Add(b, _consts[7]))
	if v != 0 {
		g = d
		h = j
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if k == 10 {
		goto g
	}
	n = d
	f = k
h:
	switch f {
	case 0:
		o = 8631063
		goto d
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = a - 1
	A = Fn9606(m, f)
	b = m.M
	a = m.StepsLeft
	e = A
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn9617(m, 1, 8609092, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = d
	h = j
c:
	p = 0
	m.StepsLeft = a - 1
	Fn9611(m, 1, h, p, p, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn3989(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn21829(m, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
e:
	i = 1
	m.StepsLeft = a - 1
	Fn9610(m, i, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		g = 0
		h = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
g:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l)+16)))
	n = l + 8
	f = w
	goto h
d:
	e = o
	goto b
j:
	o = 8679681
	goto d
i:
	e = 8694079
	goto b
k:
	x = *(*int32)(unsafe.Add(b, uint32(n)))
	y = *(*int32)(unsafe.Add(b, uint32(x)+16))
	z = *(*int32)(unsafe.Add(b, uint32(y)+4))
	e = z + 16
	goto b
}
func Fn3993(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f, g, h, i, d, j, k, l, n int32
	e = m.G0
	a = e - 48
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(b, _consts[37]))
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 40
	m.StepsLeft = c - 1
	h = Fn9648(m, f, 8637888, a+16)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+40))
	if d < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+44))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = c - 1
	Fn21612(m, l-16, d)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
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
	Fn9618(m, 2, 8818498, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4000(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, f, r, s int32
	var t, u, v, w, x, y int32
	_, _ = p, x
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 16
	m.StepsLeft = a - 1
	Fn3938(m, c, l-d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	p = Fn11482(m, o, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if r == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn11747(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn11525(m, s, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	x = Fn11482(m, w, c)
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
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn4142(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	e := m.StepsLeft
	a := m.M
	var w, c, d, j, k, l int32
	var f, x, y, g, n, z, A, h, b, o, p, i, q, r, s, t int64
	var u, B, v int64
	w = m.G0
	c = w - 16
	m.G0 = c
	f = l2
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if d != 64 {
			j = l1 + d
			k = 8
			x = *(*int64)(unsafe.Add(a, uint32(j+k)))
			l = l0 + d
			y = *(*int64)(unsafe.Add(a, uint32(l+k)))
			g = x ^ y
			n = 0
			z = *(*int64)(unsafe.Add(a, uint32(j)))
			A = *(*int64)(unsafe.Add(a, uint32(l)))
			h = z ^ A
			b = 32
			o = int64(uint64(h) >> (uint(b) % 64))
			p = int64(uint64(g) >> (uint(b) % 64))
			i = 4294967295
			q = h & i
			r = g & i
			s = q * r
			t = int64(uint64(s)>>(uint(b)%64)) + q*p
			u = r*o + t&i
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = g*n + n*h + o*p + int64(uint64(t)>>(uint(b)%64)) + int64(uint64(u)>>(uint(b)%64))
			*(*int64)(unsafe.Add(a, uint32(c))) = s&i | u<<(uint(b)%64)
			B = *(*int64)(unsafe.Add(a, uint32(c)+8))
			f = B ^ g*h + f
			d = d + 16
			continue
		}
		break
		break
	}
	m.G0 = c + 16
	v = (int64(uint64(f)>>37) ^ f) * 1609587791953885689
	m.StepsLeft = e
	return int64(uint64(v)>>32) ^ v
}
func Fn4209(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, d, v, w, e, x, y, k, l, n, z, o int32
	var f, g, h, i, j, A, B, p, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	t = Fn9648(m, s, 8389586, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if x != 6 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != z {
		p = -1
		goto c
	}
	o = 16
	f = k + o
	g = l + o
	h = 0
	i = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		p = h
		goto c
	}
	j = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = f + j
	g = g + j
	h = h | (A ^ B)
	i = i - j
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9616(m, 1, 4, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn9616(m, 2, 4, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
g:
	if p != 0 {
		goto h
	}
	q = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto a
c:
	goto g
h:
	q = 2
	goto i
}
func Fn4266(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, k, l, n, o, p, q, r, s, i, d, e, h, t, u int32
	var v, f, w, j, x int32
	if l0 != 0 {
		goto b
	}
	g = 75565848
c:
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(b) <= 31 {
		goto d
	}
	if uint32(b+128) <= 8 {
		goto e
	}
	if uint32(b-65536) <= 34 {
		goto f
	}
	if b&-32 == 65792 {
		goto g
	}
	if uint32(b-66048) <= 13 {
		goto h
	}
	if uint32(b-66304) <= 21 {
		goto i
	}
	if uint32(b-66560) <= 8 {
		goto j
	}
	if b&-2 == 66816 {
		goto k
	}
	i = 8838529
l:
	d = i
a:
	m.StepsLeft = c - 1
	e = Fn26283(m, d)
	a = m.M
	c = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto m
	}
	m.StepsLeft = c - 1
	f = Fn9571(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	if e != 0 {
		goto o
	}
p:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(x)
	m.StepsLeft = c
	return f
b:
	g = l0
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[38])))
	d = k
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[39])))
	d = l
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[40])))
	d = n
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[41])))
	d = o
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[42])))
	d = p
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[43])))
	d = q
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[44])))
	d = r
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[45])))
	i = s
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = c - 1
	u = Fn12007(m, h+16, t, 9061182, 2, d, e)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = c
		return u
	}
n:
	m.StepsLeft = c
	return 0
o:
	base.MemoryCopy(m, j, d, e)
	goto p
}
func Fn4344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, q, f, r, g, c, s, t, h, i, u, j, k, l, n int32
	var v, o, w, x, y, p int32
	d = 0
	e = 1
	q = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	if q != e {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = l1 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+56)))
	if s == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9628(m, c, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto b
	}
	j = 9
	k = c
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn9611(m, j, l, 0, n, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4273(m, g-16)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn4345(m, g+-64, l0, o+16)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	p = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = p
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9610(m, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = e
		k = d
		l = d
		n = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	o = t
	goto b
f:
	p = 3
	goto g
}
func Fn4459(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, e, f, j, k, l, n, g, o int32
	h = m.G0
	c = h - 32
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn10193(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	e = 9104265
d:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if l1 != 0 {
		goto e
	}
	f = 9104265
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	Fn12108(m, j, 8521131, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if l&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
	e = 9051781
	goto d
e:
	f = l1
	goto f
}
func Fn4461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, k, l, e, n, o, p, q, c, f, g, r, s, t int32
	var u, v, w, h int32
	_ = r
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 8 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j != 8 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if l == o {
		goto d
	}
b:
	m.StepsLeft = b - 1
	p = Fn11796(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return p
d:
	c = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if c != 0 {
		goto e
	}
c:
	g = 0
	m.StepsLeft = b - 1
	r = Fn10155(m, g, 8761675, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	h = 1
g:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		h = 0
		goto g
	}
	goto f
e:
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn4547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, l, n, o, f, p, q, r, s, t int32
	var u, g int32
	var v int64
	_ = t
	h = m.G0
	c = h - 80
	m.G0 = c
	if 0 < l1 {
		goto c
	}
	d = c + 8
	m.StepsLeft = a - 1
	j = Fn1831(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn26283(m, e)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l
e:
	v = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(c))) = v
	m.StepsLeft = a - 1
	Fn23020(m, c+16, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+20)))
	f = o & 1
	if f != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	q = Fn25369(m, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23442(m, l0, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	t = Fn23018(m, c+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = base.B2i32(f == 0)
g:
	m.G0 = c + 80
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	Fn4269(m, l1, 8689720)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		g = 0
		goto g
	}
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn4269(m, 1, 9022196)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4610(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, d, j, k, l, f, c, g, n, h, o, p, q int32
	m.StepsLeft = a - 1
	Fn12033(m, l0-24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = l0 - 32
	d = *(*int32)(unsafe.Add(b, uint32(e)))
	if d != 0 {
		goto c
	}
d:
	f = l0 - 8
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn4263(m, l0-40)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11811(m, l0)
	b = m.M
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
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	goto d
e:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	h = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	goto f
g:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, i, j, k, g, l, n, c, o, p, d, q, e int32
	_, _ = h, l
	if l2 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j-32)))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn9554(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11658(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 3064
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 21798112
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	m.StepsLeft = b
	return c
b:
	f = 0
	m.StepsLeft = b - 1
	h = Fn10155(m, f, 8774650, f)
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
c:
	g = 0
	m.StepsLeft = b - 1
	l = Fn10155(m, g, 8778859, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn4750(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, c, d, l, f, n, o, g, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if i == 0 {
		goto a
	}
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if k == 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = o
	h = 4
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn4749(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
e:
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	c = Fn26283(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto f
	}
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(n)
	g = d
	h = 262
	goto d
f:
	base.MemoryCopy(m, f, e, c)
	goto g
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	n := m.M
	var j, o, d, e, c, f, g, h, a, k, l, i int32
	j = 0
	o = *(*int32)(unsafe.Add(n, uint32(l0)))
	e = o - l2
	f = j
	h = j
	d = e
	c = f
	g = h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if c != l1<<2 {
			a = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
			k = a - 48
			if uint32(k&255) <= 9 {
				i = k
			} else {
				if uint32((a-65)&255) <= 5 {
					i = a - 55
				} else {
					if 6 <= uint32((a-97)&255) {
						l = -1
					} else {
						l = a - 87
					}
					i = l
				}
			}
			e = d - 1
			f = c + 4
			h = int32(int64(i<<(uint(c)%32)) | int64(g))
			d = e
			c = f
			g = h
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return g
}
func Fn4893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var n, e, f, g, b, d, h, i, o, c, j, k int32
	if uint32(l1+4) < uint32(l2) {
		n = m.G0
		e = n - 16
		if l0 < 0 {
			f = 45
		} else {
			f = 43
		}
		*(*uint8)(unsafe.Add(l, uint32(l1))) = uint8(f)
		g = l0 >> 31
		b = l0 ^ g - g
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = 10
			i = base.I32_div_u_s(b, h)
			o = b - i*h | 48
			*(*uint8)(unsafe.Add(l, uint32(d+e+14))) = uint8(o)
			c = d - 1
			if 9 < uint32(b) {
				b = i
				d = c
				continue
			}
			break
			break
		}
		j = 0 - c
		if j != 0 {
			base.MemoryCopy(m, l1+1, c+e+15, j)
		} else {
		}
		k = 1 - c
	} else {
		k = 0
	}
	m.StepsLeft = a
	return k
}
func Fn4896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, d, b, c, e, i, j, h int32
	if l0 != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	j = 48
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(j)
	h = 1
c:
	m.StepsLeft = a
	return h
a:
	if l3 != 0 {
		goto d
	}
	g = 21808336
e:
	d = l0
	b = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto g
	}
	c = l0
	e = b + (l1 - 1)
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		h = b
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(f, uint32(g+c&15))))
	*(*uint8)(unsafe.Add(f, uint32(e))) = uint8(i)
	c = int32(uint32(c) >> 4)
	e = e - 1
	goto h
d:
	g = 21808368
	goto e
g:
	d = int32(uint32(d) >> 4)
	b = b + 1
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn4910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, h, e, o, f, p, q, i, j, k, r, l, s, t int32
	var g int32
	c = 0
	if l3 == c {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-l3) < uint32(d) {
		g = c
		goto a
	}
	h = l3 + d + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if uint32(o) < uint32(h) {
		goto c
	}
	i = e
	j = d
d:
	k = j + i
	if l3 != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = r + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s+l))) = uint8(t)
	g = k
a:
	m.StepsLeft = b
	return g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n
c:
	m.StepsLeft = b - 1
	f = Fn4904(m, l1, e, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	if f == 0 {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = f
	j = q
	goto d
g:
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, k, l2, l3)
	goto f
}
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, l, g, n, o, d, e, h, i, c, p, q, r, s, f int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[47]))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = base.I32_rem_u_s(k*(g*g)+l2, n)
	d = l0 + o<<4 + 16
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == e {
		f = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l2 == i {
		goto d
	}
	if uint32(l2) < uint32(i) {
		f = e
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d = l0 + s<<4
	goto c
f:
	m.StepsLeft = b
	return f
a:
	goto f
d:
	c = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto h
	}
b:
	if base.B2i32(uint32(l2) <= uint32(c)) == 0 {
		goto e
	}
	f = d
	goto a
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[47]))))
	if p == r {
		c = c + 1
		goto g
	}
	goto b
	goto b
}
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, h, b, i, j, e, d, g, k, l, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	b = Fn4884(m, h)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return 0
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	} else {
	}
	if b == 0 {
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
		m.StepsLeft = c
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		k = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 3262
	m.StepsLeft = c
	return 0
}
func Fn5022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, i, s, t, u, v, w, A, d, j, B, C, D, x, E int32
	var F, G, e, f, y, k, l, g, n, o, H, I, p, q, J, K int32
	var L, c, N, O, z int32
	var P float64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch h - 43 {
	case 0, 2:
		goto h
	default:
	}
	if 10 <= uint32((h-48)&255) {
		t = l2
		u = h
		goto d
	}
	j = 1
e:
	if j != 0 {
		goto i
	}
	x = l2 + 3
	if uint32(l3) < uint32(x) {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if E != 45 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if F != 62 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 17
	m.StepsLeft = b
	return x
b:
	j = d
	goto e
d:
	v = 0
	if u != 46 {
		d = v
		goto b
	}
	w = t + 1
	if uint32(l3) <= uint32(w) {
		d = v
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = base.B2i32(uint32((A-48)&255) < 10)
	goto b
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((s-48)&255) < 10 {
		d = r
		goto b
	}
	t = i
	u = s
	goto d
h:
	r = 1
	i = l2 + r
	if uint32(i) < uint32(l3) {
		goto j
	}
	j = 0
	goto e
i:
	m.StepsLeft = b - 1
	B = Fn5018(m, l0, l1, l2+1, l3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		D = 1
		*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(D)
		P = *(*float64)(unsafe.Add(a, uint32(l1)+16))
		*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(P)
		m.StepsLeft = b
		return B
	}
k:
	m.StepsLeft = b
	return 0
c:
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	y = base.I32_extend8_s(f)
	if 0 <= y {
		goto l
	}
	m.StepsLeft = b - 1
	K = Fn5012(m, e+12, l3)
	a = m.M
	b = m.StepsLeft
	c = K
a:
	m.G0 = e + 16
	if c != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 45
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	m.StepsLeft = b
	return l2 + z
f:
	c = 0
	goto a
n:
	m.StepsLeft = b - 1
	L = Fn5026(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	c = L
	goto a
l:
	if f != 45 {
		goto o
	}
	k = l2 + 1
	if uint32(l3) <= uint32(k) {
		goto f
	}
	l = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = base.I32_extend8_s(g)
	if n < l {
		p = g
		q = l
		goto g
	}
	if n == 45 {
		goto p
	}
	o = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))))
	if H == o {
		c = o
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn5026(m, k, l3)
	a = m.M
	b = m.StepsLeft
	if I|base.B2i32(n == 0) != 0 {
		c = o
		goto a
	}
	p = g
	q = l
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[48]))))
	c = q | base.B2i32(J == 1)
	goto a
o:
	if f == 92 {
		goto n
	}
	p = f
	q = base.B2i32(y == 0)
	goto g
p:
	c = 1
	goto a
m:
	m.StepsLeft = b - 1
	N = Fn5025(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto k
	}
	m.StepsLeft = b
	return N
}
func Fn5073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, s, t, u, v, j, w, x, d, g, k, l, y int32
	var z, f, A, B, C, D, n, h, c, o, E, F, G, i int32
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		goto e
	}
	s = 21817392
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[47]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[47]))))
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	x = base.I32_rem_u_s(u*(j*j)+l2, w)
	d = x<<4 + 21817408
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == g {
		f = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l2 == l {
		goto g
	}
	if uint32(l2) < uint32(l) {
		f = g
		goto a
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d = s + z<<4
	goto f
b:
	m.StepsLeft = b
	return i
c:
	if h == 0 {
		i = e
		goto b
	}
	c = p
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		i = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == E {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if F == o {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+68))
	c = G
	goto i
e:
	n = 0
j:
	h = n
	goto c
k:
	if f != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	C = Fn5062(m, r, B, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto m
	}
	n = C
	goto j
a:
	goto k
g:
	m.StepsLeft = b - 1
	y = Fn4917(m, k, l1, l2)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto h
	}
	f = d
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = A
	goto c
m:
	m.StepsLeft = b
	return 0
n:
	i = c
	goto b
d:
	goto n
}
func Fn5086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, k, l, e, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_ = k
	if l0 == 0 {
		goto c
	}
	c = l0
d:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	switch g - 1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	}
	m.StepsLeft = a - 1
	x = Fn5093(m, c, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = f
	goto d
j:
	m.StepsLeft = a - 1
	v = Fn5081(m, c, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
i:
	m.StepsLeft = a - 1
	t = Fn5090(m, c, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return t
h:
	m.StepsLeft = a - 1
	r = Fn5078(m, c, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
g:
	m.StepsLeft = a - 1
	p = Fn5103(m, c, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
f:
	m.StepsLeft = a - 1
	n = Fn5106(m, c, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
e:
	m.StepsLeft = a - 1
	d = Fn5069(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
b:
	e = 0
l:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	i = Fn5070(m, d, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		e = d
		goto l
	}
	m.StepsLeft = a - 1
	k = Fn5071(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5200(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 65510 < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= 40891 {
		goto c
	}
	if uint32(l0) < 57344 {
		a = 65535
		goto a
	}
	if l0 == 65510 {
		a = 65535
		goto a
	}
	b = 58417536
	c = -114688
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-164) < 942 {
		goto d
	}
	if uint32(l0) <= 7742 {
		a = 65535
		goto a
	}
	b = 58351232
	c = -15486
	goto b
d:
	b = 58349344
	c = -328
	goto b
}
func Fn5244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, f, g, k, h, i, j, e int32
	if uint32(l3) <= 127 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(c+2) {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn26557(m, l3, -127488, 58345808, 65511, 63744, 58275328, 55204, -16426, 58265184, 8212, -322, 58263280, 945, 161, 13277)
	a = m.M
	b = m.StepsLeft
	if d == 65535 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	f = 190
	g = base.I32_div_u_s(d&65535, f)
	k = g - 127
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	h = d - g*f + 65
	i = 2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(h)
	e = i
a:
	m.StepsLeft = b
	return base.I32_extend8_s(e)
b:
	h = l3
	i = 1
	goto e
c:
	e = 254
	goto a
d:
	e = 255
	goto a
}
func Fn5291(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, e, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	switch f - 1 {
	case 0, 2, 7, 8, 9:
		goto c
	case 1:
		goto d
	case 3:
		goto e
	default:
		d = c
	case 6:
		goto f
	case 10:
		goto g
	}
b:
	m.StepsLeft = a
	return d
f:
	m.StepsLeft = a - 1
	w = Fn5104(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto b
g:
	m.StepsLeft = a - 1
	u = Fn5084(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
e:
	m.StepsLeft = a - 1
	s = Fn5083(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
d:
	m.StepsLeft = a - 1
	q = Fn5065(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 198 <= uint32(e) {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(b, uint32(e<<5+l<<2)+uint32(_consts[51])))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g == 2 {
		goto i
	}
	m.StepsLeft = a - 1
	j = Fn5071(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return j
i:
	m.StepsLeft = a - 1
	h = Fn5084(m, l0)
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
func Fn5300(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, f, e, k, d, l, n, o, p, q, g, h int32
	_ = o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	c = Fn4903(m, i, 96)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	h = 0
c:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	if l0 == f {
		goto d
	}
	e = f
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	k = *(*int32)(unsafe.Add(a, uint32(e)+84))
	m.StepsLeft = b - 1
	d = Fn4903(m, k, 56)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = d
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
	q = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = c
	g = c
i:
	h = g
	goto c
d:
	e = l0
	goto e
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 11
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	goto g
h:
	m.StepsLeft = b - 1
	o = Fn5317(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	goto i
}
func Fn5426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, g, d, h, o, i, v, w, x, p, c, y, z, A, e int32
	var j, q, r, k, s, B, t, u, C, f, D, E, F, G, H int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = l2 - l1
	g = l1
	d = l
	h = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 0 {
		p = d
		goto b
	}
	i = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[47]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[47]))))
	if w == x {
		g = g + i
		d = d + i
		h = h - i
		goto d
	}
	c = 0
f:
	if c == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
i:
	m.StepsLeft = b
	return l2
b:
	c = p
	goto f
e:
	p = l + n
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn5051(m, y, l1, 18)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 3712
		m.StepsLeft = b
		return l1
	}
c:
	m.StepsLeft = b
	return 0
h:
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == e {
		f = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if k == 1 {
		goto j
	}
	s = 0
k:
	if s == 0 {
		goto l
	}
	u = q
m:
	C = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f = C
a:
	if f&-3 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	E = Fn5343(m, l0, 8926903, 6)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn5051(m, G, l1, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3712
	m.StepsLeft = b
	return l1
j:
	s = q
	goto k
l:
	if k == 0 {
		f = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(B+k<<2-4)))
	if t == 0 {
		f = e
		goto a
	}
	u = t
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3733
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b
	return l1 + (c - D)
}
func Fn5498(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, d, k, l, q, r, e, f, n, s, t, u, g int32
	var o, p int32
	_ = u
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	c = base.B2i32(j == h)
	d = h
	k = i
	l = j
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	e = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	n = 0
	if base.B2i32(base.B2i32(f == 101)|base.B2i32(f == 189) == n)&base.B2i32(f != 181) == n {
		goto e
	}
b:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	u = Fn4878(m, t)
	b = m.M
	a = m.StepsLeft
	g = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if p == g {
		e = g
		goto d
	}
	c = 0
	d = g
	k = o
	l = p
	goto a
c:
	q = *(*int32)(unsafe.Add(b, uint32(k)))
	r = *(*int32)(unsafe.Add(b, uint32(q+l<<2-4)))
	c = 1
	d = r
	goto a
f:
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if s == 2 {
		goto f
	}
	goto b
	goto b
}
func Fn5503(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, l, c, d, e, n, r, s, f, g, o, t, p, h, i int32
	var q int32
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = base.B2i32(l == j)
	d = k
	e = j
	n = l
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto d
	}
	f = d
	g = e
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch o - 178 {
	case 0, 3:
		goto f
	case 1, 2:
		goto b
	default:
	}
	if o != 101 {
		goto b
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t == 2 {
		goto g
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p - 1
c:
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == h {
		f = i
		g = h
		goto e
	}
	c = 0
	d = i
	e = h
	n = q
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r+n<<2-4)))
	c = 1
	e = s
	goto a
g:
	m.StepsLeft = b
	return
	goto c
}
func Fn5519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, n, c, f, d, o, p, e, i, j, k, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 1 - h
	f = n + h<<2 - 4
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l1 == o {
		goto g
	}
a:
	c = c + 1
	f = f - 4
	goto e
b:
	m.StepsLeft = b
	return l
c:
	l = k
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	k = j
	goto c
f:
	e = 0
	if l2 == e {
		l = e
		goto b
	}
	i = e
	j = e
	goto d
h:
	if l2 == 0 {
		k = d
		goto c
	}
	i = 0 - c
	j = d
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 2 {
		goto h
	}
	goto a
	goto a
}
func Fn5590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, e, f, g, h, i, j, c, p, k, l, q, r, s, t int32
	var n int32
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(d-o) < uint32(l3) {
		goto a
	}
	n = 0
b:
	m.StepsLeft = b
	return n
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = 1
	g = d - e - 16
	h = int32(uint32(g) >> (uint(f) % 32))
	if uint32(l3) < uint32(h) {
		goto c
	}
	i = l3
d:
	j = i + g
	m.StepsLeft = b - 1
	c = Fn9587(m, e, f, j, 17)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	if c != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	n = -1
	goto b
c:
	i = h
	goto d
e:
	m.StepsLeft = b
	return 0
f:
	k = 16
	l = c + k
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + (q - r) - k
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b
	return 0
}
func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	i := m.M
	var c, j, e, f, a, g, h, d int32
	if l2 != 0 {
		goto a
	}
	e = l0
b:
	m.StepsLeft = b
	return e
c:
	if c != 0 {
		goto d
	}
e:
	f = l0 + l2
	a = l0 + c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(a) {
		goto g
	}
	g = a - l0
	h = f - a
	if g < h {
		goto h
	}
	d = h
i:
	if d != 0 {
		goto j
	}
k:
	a = a + d
	goto f
a:
	c = *(*int32)(unsafe.Add(i, uint32(l1)+12))
	if c != 1 {
		goto c
	}
	if l2 != 0 {
		goto l
	}
m:
	e = l0 + l2
	goto b
l:
	j = int32(*(*uint8)(unsafe.Add(i, uint32(l1)+16)))
	base.MemoryFill(m, l0, j, l2)
	goto m
d:
	base.MemoryCopy(m, l0, l1+16, c)
	goto e
g:
	m.StepsLeft = b
	return a
h:
	d = g
	goto i
j:
	base.MemoryCopy(m, a, l0, d)
	goto k
}
func Fn5788(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, l, n, o, p, q, r, s, t, u, e int32
	var f, v, w, x, c int32
	_ = w
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	d = -1
	switch h - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
c:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == e {
		c = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	w = m.T0[f].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = e
a:
	m.StepsLeft = b
	return c
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 61, n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p < 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, g, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t < 0 {
		c = d
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, 61, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if 0 <= k {
		goto c
	}
	c = d
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn6032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, k, l, e, f, n, o, p, q, r, g, s, t, u int32
	var v, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if j&1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l) < uint32(e+l2) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	p = Fn14131(m, o, l1, l2, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = r + l2
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(s) <= uint32(g) {
		goto e
	}
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	i = l2
g:
	m.StepsLeft = b
	return i
b:
	d = 0
	m.StepsLeft = b - 1
	Fn9110(m, d, 2, 8400675, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
c:
	f = 0
	m.StepsLeft = b - 1
	Fn9110(m, f, 2, 8924918, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	i = -1
	goto g
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	u = t | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = v
	goto f
}
func Fn6055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, d, k, e, l, f, g, h int32
	if 2 <= uint32(l1-4) {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn26283(m, 24994744)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9571(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(l)
	f = d
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	h = 1
f:
	m.StepsLeft = b
	return h
a:
	if l1 != 1005 {
		h = 0
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+48))
	f = j
	g = 4
	goto e
b:
	m.StepsLeft = b
	return 0
c:
	base.MemoryCopy(m, e, int32(24994744), c)
	goto d
}
func Fn6107(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, e, l, n, o, p, d, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn9648(m, h, 8627669, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn6210(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 8192 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	d = n
b:
	if d&1 != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto d
h:
	o = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	d = o | p
	goto b
e:
	if e != 4096 {
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	d = l
	goto b
f:
	f = 3
	goto g
}
func Fn6190(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, e, h, f, i, j, k, l int32
	var n int64
	g = m.G0
	d = g - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto d
	}
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j != 0 {
		goto f
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	f = h - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto e
g:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	Fn12033(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn6266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, q, n, r, o, c, s, t, u, v, w, f, g, h, x, y int32
	var z, A, B, C, D, E, i, j, p, e, F, d, G, H, I, k int32
	m.StepsLeft = b - 1
	l = Fn6261(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	if l2 != 0 {
		goto f
	}
	c = l0
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+106)))
	if s&8 != 0 {
		k = 0
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+107)))
	if t&1 != 0 {
		goto h
	}
	p = c + 56
i:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	switch l1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
		d = 0
	}
b:
	if d < e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G+e < d {
		k = -1
		goto d
	}
	m.StepsLeft = b - 1
	H = Fn9444(m, l, d, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = H
d:
	m.StepsLeft = b
	return k
c:
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	n = Fn6259(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if n != 0 {
		goto m
	}
	o = l0
n:
	c = o
	goto g
m:
	o = n
	goto n
h:
	u = *(*int32)(unsafe.Add(a, _consts[54]))
	v = *(*int32)(unsafe.Add(a, uint32(c)+88))
	w = *(*int32)(unsafe.Add(a, uint32(v)+232))
	f = *(*int32)(unsafe.Add(a, uint32(u+w*12)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h = f + g<<3
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		i = f
		j = g
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if y != 0 {
		i = f
		j = g
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	B = *(*int32)(unsafe.Add(a, uint32(c)+88))
	C = *(*int32)(unsafe.Add(a, uint32(B)+232))
	D = *(*int32)(unsafe.Add(a, uint32(A+C*12)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+100))
	i = D
	j = E
e:
	p = i + j<<3 + 4
	goto i
j:
	d = e
	goto b
k:
	d = e
	goto b
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	d = F + e
	goto b
}
func Fn6298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, j, k, l, n, e, o, p, f, q, r int32
	_, _, _ = i, l, q
	g = m.G0
	c = g - 16
	m.G0 = c
	d = 8
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 2504 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn6331(m, l0+d, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	p = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if p&64 != 0 {
		goto d
	}
	f = 262
e:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	q = Fn11482(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = d + 4
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	m.StepsLeft = a - 1
	i = Fn11482(m, l1, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	m.StepsLeft = a - 1
	l = Fn11482(m, l1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = 6
	goto e
}
func Fn6306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b int32
	var d, r, c, h, i, e, j, k, l, n, o, p, f, s, g int64
	q = m.G0
	b = q - 16
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = 32
	h = 1132846948
	i = int64(uint64(d) >> (uint(c) % 64))
	e = 4294967295
	j = 2681009733
	k = d & e
	l = j * k
	n = int64(uint64(l)>>(uint(c)%64)) + j*i
	o = k*h + n&e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d*2549297995355413924 + r*4865540595714422341 + h*i + int64(uint64(n)>>(uint(c)%64)) + int64(uint64(o)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = l&e | o<<(uint(c)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	f = p + 1442695040888963407
	*(*int64)(unsafe.Add(a, uint32(l1))) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = s + base.I64_extend_i32_u(base.B2i32(uint64(f) < uint64(p))) + 6364136223846793005
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_rotr(g^f, int64(uint64(g)>>58))
	m.G0 = b + 16
	return
}
func Fn6308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, d, e, k, l, f, g, n, o, h, p, q, i, r, s int32
	var t, u int64
	_, _ = n, r
	j = m.G0
	c = j - 32
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	d = c + 24
	m.StepsLeft = b - 1
	e = Fn6331(m, d, 8)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&64 != 0 {
		goto b
	}
	f = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	g = c + 8
	m.StepsLeft = b - 1
	n = Fn11482(m, l1, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	m.StepsLeft = b - 1
	h = Fn6331(m, d, 8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if q&64 != 0 {
		goto d
	}
	i = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	m.StepsLeft = b - 1
	r = Fn11482(m, l1, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
b:
	f = 6
	goto c
d:
	i = 6
	goto e
}
func Fn6309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, D, f, E, c, o, F, G, H, p, I, q, J, r, s, i int32
	var K, L, g, N, k, O, t, u, P, v, h, j, l, w, x, y int32
	var z, n, A, B, C, Q, e int32
	var R, S int64
	d = 0
	D = m.G0
	f = D - 16
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if E != 2 {
		e = d
		goto a
	}
	c = d
	o = f - 8
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 2 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	e = 1
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F&4 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = q + (J|c)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	i = s + q
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c == K {
		goto i
	}
j:
	r = i + 12
	goto h
k:
	if g == 0 {
		e = d
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if N != 6 {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O != 16 {
		e = d
		goto a
	}
	t = 1
	u = o + 8
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = int32(uint32(P) >> (uint(t) % 32))
	h = 0
	j = k + 17
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == v {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	w = l & 223
	x = w - 65 ^ (w - 71)
	y = 31
	if int32(uint32(x)>>(uint(y)%32))|(l^48-10)>>(uint(y)%32) == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n = z & 223
	A = n - 65 ^ (n - 71)
	B = 31
	if int32(uint32(A)>>(uint(B)%32))|(z^48-10)>>(uint(B)%32) == 0 {
		goto c
	}
	C = 31
	Q = n + A>>(uint(C)%32)&217 - 16 | (x>>(uint(C)%32)&9+l)<<4
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(Q)
	h = h + 1
	j = j + 2
	goto l
d:
	goto k
b:
	g = 0
	goto d
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(G) <= uint32(c) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = H + c<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if I != 0 {
		g = p
		goto d
	}
	goto b
i:
	L = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if L == 0 {
		g = i
		goto d
	}
	goto j
m:
	if uint32(v) <= uint32(h) {
		c = c + t
		o = u
		goto e
	}
	e = d
	goto a
c:
	goto m
}
func Fn6384(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, f, g, k, l, h, n, o, d, p, e, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if f == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if o != 0 {
		goto d
	}
	e = 0
	m.StepsLeft = b - 1
	Fn9910(m, l1, f, e, e, e)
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
	m.StepsLeft = b - 1
	Fn9609(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn12108(m, h, 8466016, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	if k == l {
		goto e
	}
	goto g
d:
	d = *(*int32)(unsafe.Add(a, uint32(c-32)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
}
func Fn6392(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6393(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, e, l, f, n, g, o, p, q, h, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto c
	}
d:
	g = 2
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 2 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = b - 1
	Fn6394(m, l0, l1, o, 0, f, g, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
h:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = b - 1
	Fn12108(m, e, 8466016, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	if j == k {
		goto h
	}
	goto j
a:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&12582912 != 4194304 {
		g = 4
		goto e
	}
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = q
	goto g
}
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, k, f, d, l, n, g int32
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	i = Fn9657(m, l2, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c-16))) = l0
	*(*int64)(unsafe.Add(a, uint32(c-12))) = 4294967296
	if l1 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
		*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
		*(*int32)(unsafe.Add(a, uint32(c-32))) = e
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if l&64 != 0 {
		g = 6
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
		g = 262
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	m.StepsLeft = b
	return
}
func Fn6415(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, p, q, r, s, g, t, d, h, i, j, f int32
	var u, v, w, e, x int32
	_ = q
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-32)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if o == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if s == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if g == 0 {
		goto f
	}
	f = g
g:
	u = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if u != 0 {
		e = f
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn11401(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
a:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	q = Fn10155(m, p, 8540699, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	e = c
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if h != 0 {
		d = h
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	f = d
	goto g
i:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = j
	goto j
}
func Fn6426(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, c, e, f, n, o, g, p, h, i, j, q, r, d, s int32
	var t int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(c-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	j = Fn6403(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c-24))))
	if r != 0 {
		goto d
	}
	d = 0
e:
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn6413(m, i, j, d, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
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
c:
	f = *(*int32)(unsafe.Add(b, _consts[7]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = a - 1
	Fn12108(m, g, 8466016, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, _consts[55]))
	if n == o {
		goto g
	}
	goto i
d:
	d = c - 32
	goto e
f:
	m.StepsLeft = a - 1
	Fn6412(m, j, d, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6441(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, d, j, k, e, l, n, o, p, f, q, r, s int32
	var t, u, v, w int32
	_, _ = q, v
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(i-16)))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn6442(m, l1, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if s != 11 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	v = Fn10202(m, l1, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9609(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[7]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn12108(m, e, 8466016, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[55]))
	if j == k {
		goto b
	}
	goto g
e:
	p = *(*int32)(unsafe.Add(b, _consts[55]))
	f = 0
	m.StepsLeft = a - 1
	q = Fn10176(m, p, f, 8680450, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6448(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, n, o, f, p, g, q, r, h int32
	var s int64
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if d == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	g = Fn6449(m, c+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	if n == o {
		goto a
	}
	goto h
e:
	h = 6
	goto f
}
func Fn6473(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, c, e, p, q, f, r, s, g, t, d, h, i, u int32
	var j, k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(o-16)))
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s&12582912 == 4194304 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	t = *(*int32)(unsafe.Add(b, uint32(g)+12))
	d = t
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto e
	}
	h = d - 1
	i = h + (g + 16)
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if u != 92 {
		d = h
		goto d
	}
	j = i
f:
	if j != 0 {
		goto g
	}
	k = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
i:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
j:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, _consts[7]))
	if e != 0 {
		goto k
	}
l:
	f = 0
	m.StepsLeft = a - 1
	Fn12108(m, f, 8466016, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	m.StepsLeft = a
	return
k:
	p = *(*int32)(unsafe.Add(b, uint32(e)+16))
	q = *(*int32)(unsafe.Add(b, _consts[55]))
	if p == q {
		goto i
	}
	goto l
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	j = 0
	goto f
g:
	k = 3
	goto h
}
func Fn6480(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, e, c, f, n, o, g, p, h, q, r, i, s, t, j int32
	var d int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if c == 0 {
		goto c
	}
	h = 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if q&32 == 0 {
		d = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e-12)))
	i = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if i == 0 {
		d = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == t {
		goto d
	}
	j = 2
e:
	d = j
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
g:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8466016, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto g
	}
	m.StepsLeft = b
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	if n == o {
		goto f
	}
	goto i
d:
	j = 3
	goto e
}
func Fn6490(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, d, o, g, p, e, h, i, j, q, f, k, r, c, s int32
	var t int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if o == 0 {
		goto c
	}
	e = d + 32
	h = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if h&65280 == 0 {
		c = e
		goto a
	}
	if h&255 == 10 {
		goto d
	}
	f = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	c = f
a:
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8592258, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		c = j
		goto a
	}
	f = j
	goto e
}
func Fn6491(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, e, k, l, f, n, o, p int32
	var q int64
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if o&33554431 == 0 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	m.StepsLeft = b - 1
	Fn6431(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	if k == l {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn6501(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6522(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+316))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, A, B, C, l, n, D, E, o, F, p, c, q, G int32
	var H, g, h, I, r, i, s, e, f, J, t, K, L, u, j, v int32
	var k, w, x int32
	_ = G
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	A = Fn9648(m, z, 8870420, d)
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
	l = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if l == 0 {
		goto f
	}
	p = l + 132
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto g
	}
	g = q
h:
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if r == -1 {
		goto c
	}
	i = r + h
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == c {
		k = i
		goto d
	}
	e = i
	f = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(J != g) != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != K {
		goto e
	}
	m.StepsLeft = b - 1
	L = Fn26270(m, f+16, c+16, t)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == -1 {
		goto c
	}
	j = u + h
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != c {
		e = j
		f = v
		goto i
	}
	k = j
d:
	w = k
j:
	if w != 0 {
		goto k
	}
	x = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	if n != 0 {
		goto m
	}
n:
	o = 0
	m.StepsLeft = b - 1
	Fn12108(m, o, 8466016, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(n)+16))
	E = *(*int32)(unsafe.Add(a, _consts[55]))
	if D == E {
		goto a
	}
	goto n
g:
	m.StepsLeft = b - 1
	G = Fn11993(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
	goto h
c:
	w = 0
	goto j
k:
	x = 3
	goto l
}
func Fn6608(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, f, g, k, l, h, n, c, o, d, p, q, i, r int32
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if f == e {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == 2 {
		goto d
	}
	i = e
e:
	m.StepsLeft = b - 1
	Fn6394(m, l0, l1, o, 0, d, 8, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn12108(m, h, 8466016, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	if k == l {
		goto f
	}
	goto h
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013032
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+320))
	i = q
	goto e
}
func Fn6678(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, k, l, f, n, d, o, g, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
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
d:
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto f
	}
b:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	if k == l {
		goto a
	}
	goto b
	goto b
}
func Fn6680(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, c, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12108(m, f, 8466016, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6722(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j int32
	e = m.G0
	c = e - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, _consts[57]))
	if d != 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[59])))
	if h == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn9110(m, 0, l0, 8534156, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = d
	f = *(*int32)(unsafe.Add(b, _consts[58]))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = f
	m.StepsLeft = a - 1
	Fn9110(m, 0, l0, 9007286, c+32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn9110(m, 0, l0, 9005777, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, h, t, i, j, d, e, k, u, l, v, w, n, x, y int32
	var o, p, f, g, q, z, r, A, B, C int32
	s = m.G0
	c = s - 32
	m.G0 = c
	h = l1 + 44
	m.StepsLeft = a - 1
	t = Fn11430(m, h, 8766541, 10)
	b = m.M
	a = m.StepsLeft
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[60]))
	j = -1
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = j + 1
	k = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if uint32(k) <= uint32(e) {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	l = *(*int32)(unsafe.Add(b, uint32(u+d)))
	if l == i {
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn11912(m, l, i)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		j = e
		d = d + 4
		goto f
	}
b:
	if uint32(e) < uint32(k) {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	n = 16
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = w + n
	m.StepsLeft = a - 1
	Fn12102(m, 2, 8994614, c+n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
a:
	m.StepsLeft = a - 1
	y = Fn11430(m, h, 8768457, 10)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[61]))
	p = -1
	f = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = p + 1
	q = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if uint32(q) <= uint32(g) {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	r = *(*int32)(unsafe.Add(b, uint32(z+f)))
	if r == o {
		goto e
	}
	m.StepsLeft = a - 1
	A = Fn11912(m, r, o)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		p = g
		f = f + 4
		goto g
	}
e:
	if uint32(g) < uint32(q) {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = B + 16
	m.StepsLeft = a - 1
	Fn12102(m, 2, 8994729, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
}
func Fn6763(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, i, j, e, d, f, s, t, k, l, n, g, u, o int32
	var h, v, p, w int32
	c = 0
	*(*uint16)(unsafe.Add(a, _consts[62])) = uint16(c)
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	*(*uint16)(unsafe.Add(a, _consts[64])) = uint16(c)
	*(*int64)(unsafe.Add(a, _consts[65])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[66])) = c
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(q)
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	*(*int64)(unsafe.Add(a, _consts[57])) = 0
	r = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = r
	i = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = i
	m.StepsLeft = b - 1
	j = Fn11615(m, 8554715, 20)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto c
	}
	e = i
d:
	if e != 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	if l != 0 {
		h = l
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn11615(m, 8554664, 25)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto g
	}
	g = 0
h:
	if g == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	o = Fn26591(m, g, 58500976)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[73])) = o
	h = o
a:
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	if h != 0 {
		goto j
	}
	p = 0
k:
	if p == 0 {
		goto l
	}
	if l0 != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return
c:
	e = j + 16
	goto d
e:
	d = -128
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	if f != 0 {
		goto q
	}
r:
	d = d + 4
	goto o
s:
	*(*int32)(unsafe.Add(a, _consts[72])) = k
	goto f
b:
	goto s
p:
	k = 0
	goto b
q:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	t = Fn26272(m, e, s)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		k = f
		goto b
	}
	goto r
g:
	g = n + 16
	goto h
i:
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	h = u
	goto a
j:
	p = v
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn6721(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto n
	}
	m.StepsLeft = b
	return
}
func Fn6789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, n, o, p, q, f, g, r, s, d, h, t, u, i int32
	var j, v, w, c, x int32
	if l5 != 16 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[76])))
	if k&1 == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn12108(m, e, 8617926, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	n = *(*int32)(unsafe.Add(b, _consts[75]))
	if n == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6720(m, 8444651)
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
g:
	m.StepsLeft = a - 1
	Fn6722(m, 2, 8676386)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	if l1 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 4 {
		goto i
	}
	d = f
j:
	if d == 3 {
		goto k
	}
	i = d
l:
	if i == 2 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	w = Fn26257(m, l1+16)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(w != 0)
e:
	*(*uint8)(unsafe.Add(b, uint32(l2+l3))) = uint8(c)
	if c != 0 {
		goto o
	}
f:
	m.StepsLeft = a
	return 0
h:
	c = 0
	goto e
b:
	c = 1
	goto e
i:
	g = 4
	m.StepsLeft = a - 1
	r = Fn11890(m, l1+16, g, 8679681, g)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = s
	goto j
k:
	h = 3
	m.StepsLeft = a - 1
	t = Fn11890(m, l1+16, h, 8505045, h)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = u
	goto l
m:
	j = 2
	m.StepsLeft = a - 1
	v = Fn11890(m, l1+16, j, 8605744, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn9110(m, 8594827, 8192, 8784026, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6804(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, f, c, p, q, r, d, g, h, s, t, i, j, u int32
	var v, k, w, l int32
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = o
	f = 3
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	c = Fn6705(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	r = m.G0
	d = r - 4240
	m.G0 = d
	g = 144
	base.MemoryFill(m, d, int32(0), g)
	h = d + g
	m.StepsLeft = a - 1
	s = Fn6801(m, h, q, c)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto g
	}
	j = -1
h:
	m.G0 = d + 4240
	if j != 0 {
		l = c
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	k = v - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	if f <= 0 {
		goto d
	}
i:
	f = f - 1
	goto e
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return l
j:
	l = 0
	goto b
d:
	goto j
a:
	m.StepsLeft = a
	return 0
f:
	if 0 < f {
		goto i
	}
	goto d
g:
	m.StepsLeft = a - 1
	t = Fn26112(m, h, d)
	b = m.M
	a = m.StepsLeft
	if t != 0 {
		goto k
	}
	i = 0
l:
	j = i
	goto h
k:
	i = -1
	goto l
}
func Fn6816(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, e, p, i, q, r, j, k, s, l, f, t, u int32
	var v, w, h, x, y, z, A, B, g int32
	n = m.G0
	c = n - 32
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	A = Fn6705(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
d:
	d = 0
	e = c + 16
	m.StepsLeft = b - 1
	Fn6809(m, 75572312, d, d, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if i == 0 {
		g = d
		goto b
	}
	if i != 6 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = z
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	if q == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn12033(m, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = d
	goto b
f:
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 10 {
		goto h
	}
	l = e
	f = j
i:
	if f == 0 {
		goto j
	}
	if f == 8 {
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn9606(m, f)
	a = m.M
	b = m.StepsLeft
	h = w
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn12108(m, r, 8611469, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	f = s
	goto i
j:
	h = 8631063
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = v + 16
	goto c
}
func Fn6881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, j, d, k, l, n, o, p, q, f, r, s, t int32
	var g int32
	_ = k
	h = m.G0
	c = h - 16
	m.G0 = c
	e = l0 - 8
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6847(m, l0-72)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 0
	m.StepsLeft = a - 1
	k = Fn11631(m, l0, j, e, 8440071, 5, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch n {
	case 0:
		g = -1
		goto d
	default:
	case 4:
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn11853(m, c, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a - 1
	Fn12033(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	f = o
	goto f
}
func Fn6946(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, j, k, e, l, f, n, o, p, q, r, s int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn9648(m, h, 8930456, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d-28))))
	if k != 0 {
		goto c
	}
	f = d - 56
	m.StepsLeft = a - 1
	n = Fn6922(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn11462(m, n)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6941(m, l0+16, f, r, 0, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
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
	e = 0
	m.StepsLeft = a - 1
	Fn12108(m, e, 8778100, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, e, i, d, j, k, l, n, o, f, p, q, r, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn6950(m, l0-56)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
b:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 0
	m.StepsLeft = a - 1
	Fn10206(m, e, l0, i, c, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch k {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	m.StepsLeft = a - 1
	n = Fn11853(m, c, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a - 1
	Fn12033(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	g = -1
	goto d
f:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	f = l
	goto g
}
func Fn7010(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, f, l, g, c, d, n, h, o int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(e-4128)))
	if k == 0 {
		goto c
	}
	g = e - 4104
	m.StepsLeft = a - 1
	c = Fn26283(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9571(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	o = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(o)
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9609(m)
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
	f = 0
	m.StepsLeft = a - 1
	Fn12108(m, f, 8769851, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	base.MemoryCopy(m, h, g, c)
	goto e
}
func Fn7089(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, i, j, k, e, f, l, n, o, p int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	m.StepsLeft = c - 1
	j = Fn9648(m, i, 8389544, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h-4128)))
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn7733(m, e, n, 1, o, l1)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	f = 0
	m.StepsLeft = c - 1
	Fn12108(m, f, 8769851, f)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7118(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, f, g, i, d, j, k, e, l int32
	m.StepsLeft = c - 1
	b = Fn9546(m)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if g&65280 != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = k
	} else {
		e = f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + 1
	m.StepsLeft = c
	return
}
func Fn7121(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, e, h, i, f, j, d, k, g, l int32
	var n int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i - f
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = k - f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == d {
		goto d
	}
e:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto c
d:
	m.StepsLeft = c - 1
	Fn9523(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
	m.StepsLeft = c
	return
}
func Fn7123(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, e, h, i, f, j, d, k, g, l int32
	var n int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i - f
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = k - f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g == d {
		goto d
	}
e:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto c
d:
	m.StepsLeft = c - 1
	Fn9523(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
	m.StepsLeft = c
	return
}
func Fn7128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, d, j, k, l, n, o, f, p, q, r, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if e != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	m.StepsLeft = b - 1
	Fn10206(m, e, l0, i, c, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch k {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	m.StepsLeft = b - 1
	n = Fn11853(m, c, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g = -1
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l
	goto g
}
func Fn7151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, c, i, j, f, k, l, d, n, o int32
	if l2 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn9553(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11658(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 22993552
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	l = *(*int32)(unsafe.Add(a, uint32(e-16)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l
	d = *(*int32)(unsafe.Add(a, uint32(e-20)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d
	n = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n & 3
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return c
b:
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8750452, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o + 1
	goto d
}
func Fn7227(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, f, o, c, g, h, i, p, e, j, q, d, r int32
	var s int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n-16)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&65280 == 0 {
		d = c
		goto a
	}
	if g&255 == 10 {
		goto d
	}
	e = c
e:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	d = e
a:
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if p == 0 {
		d = i
		goto a
	}
	e = i
	goto e
}
func Fn7240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, i, d, j, k, l, n, o, f, p, q, r, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if e != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
c:
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	m.StepsLeft = b - 1
	Fn10206(m, e, l0, i, c, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch k {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	m.StepsLeft = b - 1
	n = Fn11853(m, c, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn12033(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g = -1
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l
	goto g
}
func Fn7264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, d, f, g, k, h, l, n, o, p, i, q, r, s, c int32
	var t, u int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return -1
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = e * 40
	f = e + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f - 1
	if g < 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(k+d)))
	l = *(*int32)(unsafe.Add(b, uint32(h)+64))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		d = d - 40
		f = g
		goto e
	}
	m.StepsLeft = a
	return 0
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if q != 1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	c = 0
	m.StepsLeft = a - 1
	Fn10206(m, i, r, s, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+20)) = uint8(u)
	goto d
a:
	m.StepsLeft = a
	return 0
}
func Fn7302(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, l, n, o, p, q, r, s, e int32
	var t, u, v, w int32
	_ = k
	f = m.G0
	c = f - 16
	m.G0 = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn7294(m, l1, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7295(m, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	d = 0
	m.StepsLeft = a - 1
	k = Fn11631(m, i, j, d, 8438731, 6, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if n != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, _consts[7]))
	if s != 0 {
		goto b
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	t = *(*int32)(unsafe.Add(b, uint32(e)+64))
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	o = Fn11880(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12033(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[7]))
	if r == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn7307(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, e, j, f, k, l, n, d, o, p, q, r, s int32
	var t, u, v int32
	_, _ = o, t
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(e-48)))
	if j == -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(e-120)))
	n = *(*int32)(unsafe.Add(b, uint32(e-104)))
	d = 0
	m.StepsLeft = a - 1
	o = Fn11631(m, l, n, d, 8614512, 11, c, d, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(r)+16))
	m.StepsLeft = a - 1
	t = Fn9658(m, l1, s, 1, c, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12033(m, c)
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
	m.StepsLeft = a - 1
	Fn9609(m)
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
	f = 0
	m.StepsLeft = a - 1
	Fn12108(m, f, 8792987, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7397(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, u, l, v, n, o, w, p, q, r, s, x, h, c, y, z int32
	var A, B, t, d, C, i, e, D, E, j, f, F, G, g int32
	_ = z
	k = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != k {
		goto d
	}
	o = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 8 {
		goto e
	}
	p = o
	q = 9
	r = 1
	s = 18
f:
	m.StepsLeft = a - 1
	Fn9611(m, q, r, 0, s, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = h + -64
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	z = Fn7398(m, c, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, _consts[7]))
	if B == 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return
d:
	l = 1
	m.StepsLeft = a - 1
	Fn9610(m, l, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		n = 0
		p = n
		q = k
		r = 0
		s = n
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	t = 0
	d = *(*int32)(unsafe.Add(b, uint32(c)+20))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if C&4 != 0 {
		goto i
	}
	j = 8
	f = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == d {
		g = d
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+16))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F+j))))
	if G != 0 {
		goto c
	}
	j = j + 24
	f = f + 1
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(h-20))) = 0
	goto h
a:
	*(*int32)(unsafe.Add(b, uint32(h-16))) = g
	goto k
i:
	i = 8
	e = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == d {
		g = d
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D+i))))
	if E == 0 {
		i = i + 16
		e = e + 1
		goto l
	}
	g = e
	goto a
c:
	g = f
	goto a
	goto c
}
func Fn7398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, e, j, k, l, n, o, p, q, f, r, s, t, u int32
	var v, g, w, d int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[79]))
	if i != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if k&4 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn7394(m, c+8, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		d = -1
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	u = Fn11493(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
f:
	m.StepsLeft = a - 1
	Fn7396(m, c+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	e = 0
	m.StepsLeft = a - 1
	Fn12108(m, e, 8778157, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = -1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	n = Fn11493(m, l0, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto b
e:
	m.StepsLeft = a - 1
	r = Fn11490(m, l0, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto f
}
func Fn7505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var h, i, j, b, c, f, k, g, l, d int32
	h = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(e, uint32(l0)+20))
	b = 0
	c = i
	f = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(e, uint32(c+8))))
	if k == 0 {
		d = b
		goto a
	}
	if b == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn11897(m, b, c)
	e = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	if g <= 0 {
		d = b
		goto a
	}
f:
	d = c
a:
	b = d
	c = c + (h<<1&8 ^ 24)
	f = f - 1
	goto b
c:
	m.StepsLeft = a
	return b
d:
	m.StepsLeft = a
	return 0
e:
	if g < 0 {
		goto f
	}
	d = b
	goto a
}
func Fn7612(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, q, g, r, c, s, t, h, i, u, j, k, l, n, v int32
	var d, w, o, x, y, p int32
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
	i = Fn9628(m, c, h)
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
	Fn9611(m, k, l, 0, n, j)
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
	m.StepsLeft = a - 1
	o = Fn7610(m, d+16, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	y = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if y&64 != 0 {
		goto f
	}
	p = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9610(m, g, g)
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
f:
	p = 6
	goto g
}
func Fn7704(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, k, u, e, v, w, l, x, f, g, n, y, h, z, o int32
	var p, q, A, i, r, B, s, C, j, D, d int32
	t = m.G0
	c = t - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+56)))
	if u != 9 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[80]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if w != x {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s)+84)))
	if C&64 != 0 {
		d = s
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn12108(m, j, 8789326, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = j
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
e:
	e = 0
	m.StepsLeft = b - 1
	Fn12108(m, e, 8789326, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[81]))
	if g == f {
		i = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == 1 {
		q = n
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn10190(m, g)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z - 1 {
	case 0:
		q = h
		goto d
	case 1:
		goto g
	default:
		i = f
	}
c:
	r = i
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn12110(m, 8787629, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i = A + 16
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o != 0 {
		goto i
	}
	p = 8607164
j:
	r = p
	goto h
i:
	p = o + 16
	goto j
}
func Fn7980(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, e, k, l, f, n, o, p, q, g, r, c, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		m.StepsLeft = b - 1
		Fn9609(m)
		a = m.M
		b = m.StepsLeft
		j = m.ExcPending
		if j != 0 {
			m.StepsLeft = b
			return
		}
		m.StepsLeft = b
		return
	}
	d = 0
	e = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	f = l - 2
	if f != -1 {
		if e&1 == 0 {
			c = d
		} else {
			n = *(*int32)(unsafe.Add(a, _consts[83]))
			if n == 0 {
				c = d
			} else {
				o = *(*int32)(unsafe.Add(a, _consts[84]))
				if o != f {
					c = d
				} else {
					p = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
					c = p
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[83]))
		g = 0
		if e&base.B2i32(q != g) == g {
			c = d
		} else {
			r = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
			c = r
		}
	}
	if c&1 != 0 {
		h = 3
	} else {
		h = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	m.StepsLeft = b
	return
}
func Fn8113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, r, s, l, t, n, u, o, d, e, f, g, h, v int32
	var w, p, q, x, i int32
	j = 0
	k = 16
	m.StepsLeft = a - 1
	c = Fn7693(m, l0+k, l1+k)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		i = j
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if uint32(s) <= 12 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if n != u {
		p = -1
		goto c
	}
	o = 16
	d = c + o
	e = l1 + o
	f = 0
	g = n
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		p = f
		goto c
	}
	h = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	d = d + h
	e = e + h
	f = f | (v ^ w)
	g = g - h
	goto f
b:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l&64 != 0 {
		i = j
		goto b
	}
	if l&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
h:
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&64 != 0 {
		goto d
	}
	if q&128 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	i = base.B2i32(p == 0)
	goto b
c:
	goto h
i:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn8115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, h, i, j, k, d, l, e, n, f, a int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g != 60 {
		a = c
	} else {
		h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
		if h != 36 {
			a = c
		} else {
			i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
			if i != 50 {
				a = c
			} else {
				j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
				if j != 121 {
					a = c
				} else {
					k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+19)))
					if k != 36 {
						a = c
					} else {
						d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
						if 9 < uint32((d-48)&255) {
							a = c
						} else {
							l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+21)))
							e = l - 48
							if 9 < uint32(e&255) {
								a = c
							} else {
								n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+22)))
								if n != 36 {
									a = c
								} else {
									f = e&255 + (d*10+32)&254
									*(*int32)(unsafe.Add(b, uint32(l1))) = f
									a = base.B2i32(uint32(f-4) < 28)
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
func Fn8311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, l, f, n, g, o int32
	var d int64
	if l2 < 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l2 - 1
	d = base.I64_extend_i32_u(l2) - 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	e = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, 0, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[7]))
	if l != 0 {
		goto a
	}
	if base.I64_extend_i32_s(e) != d {
		goto d
	}
e:
	c = c - 1
	d = d - 1
	goto b
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
d:
	f = l1 + c
	n = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	g = e + l1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(o)
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(n)
	goto e
}
func Fn8321(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, f, k, e, l, g, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, h, E, F, i, c, d, G, H, I int32
	var J int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 1 {
		goto c
	}
	g = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch n - 1 {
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
		i = 0
	}
l:
	c = i
a:
	if c != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
	I = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	m.StepsLeft = b
	return
c:
	f = 1
	m.StepsLeft = b - 1
	Fn9610(m, f, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	m.StepsLeft = b - 1
	Fn9611(m, 1, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
k:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	D = Fn11723(m, C)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, _consts[88]))
	if D != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+192))
	i = F
	goto l
j:
	A = *(*int32)(unsafe.Add(a, _consts[88]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c = B
	goto a
i:
	y = *(*int32)(unsafe.Add(a, _consts[88]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+184))
	c = z
	goto a
h:
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+120))
	c = x
	goto a
g:
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+180))
	c = v
	goto a
f:
	s = *(*int32)(unsafe.Add(a, _consts[88]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+176))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+172))
	c = r
	goto a
d:
	o = *(*int32)(unsafe.Add(a, _consts[88]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+168))
	c = p
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(h)+188))
	c = E
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
}
func Fn8376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, p, q, r, s, t, l, n int32
	var o, u int32
	c = l1
	d = l2
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + e
	if d == 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = d - 1
	if base.B2i32(g != 37)|base.B2i32(uint32(h) < 2) != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if base.B2i32(uint32(i-48) < 10)|base.B2i32(uint32(i|32-97) < 6) == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if base.B2i32(uint32(j-48) < 10)|base.B2i32(uint32(j|32-97) < 6) == 0 {
		goto a
	}
	k = c + 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	q = Fn8370(m, p)
	b = m.M
	a = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	m.StepsLeft = a - 1
	s = Fn8370(m, r)
	b = m.M
	a = m.StepsLeft
	t = s + q<<4
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(t)
	l = c + 2
	n = d - 3
d:
	o = 1
	c = l + o
	d = n
	e = e + o
	goto b
c:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(u)
	m.StepsLeft = a
	return e
a:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(g)
	l = c
	n = h
	goto d
}
func Fn8437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, g, t, u, v, h, e, i, j, w, x, k, y, z, A, B int32
	var C, D, S, E, T, l, d, n, F, G, H, o, f, p, q, I int32
	var J, r, K, L, N, O, P, Q, U, R, V, s int32
	c = 23202640
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != 0 {
		goto b
	}
	l = -1
c:
	d = 23202640
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	if n != 0 {
		goto e
	}
	s = -1
f:
	m.StepsLeft = a
	return base.B2i32(s < l) - base.B2i32(l < s)
g:
	c = c + 12
	goto a
b:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c+4))))
	if t == 0 {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u == 0 {
		goto i
	}
	v = 1
	h = l0 + v
	e = g
	i = t - v
	j = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 0
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(i == w)|(base.B2i32(j != x)|base.B2i32(x == w)) != 0 {
		A = e
		B = j
		goto k
	}
	k = 1
	y = e + k
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if z != 0 {
		h = h + k
		e = y
		i = i - k
		j = z
		goto j
	}
	A = y
	B = 0
k:
	C = A
	D = B
l:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	E = D - S
m:
	if E != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(b, uint32(c+8)))
	l = T
	goto c
h:
	E = 0
	goto m
i:
	C = g
	D = 0
	goto l
n:
	d = d + 12
	goto d
e:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d+4))))
	if F == 0 {
		goto o
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if G == 0 {
		goto p
	}
	H = 1
	o = l1 + H
	f = n
	p = F - H
	q = G
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 0
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(p == I)|(base.B2i32(q != J)|base.B2i32(J == I)) != 0 {
		N = f
		O = q
		goto r
	}
	r = 1
	K = f + r
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L != 0 {
		o = o + r
		f = K
		p = p - r
		q = L
		goto q
	}
	N = K
	O = 0
r:
	P = N
	Q = O
s:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	R = Q - U
t:
	if R != 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(b, uint32(d+8)))
	s = V
	goto f
o:
	R = 0
	goto t
p:
	P = n
	Q = 0
	goto s
}
func Fn8499(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, g, j, c, k, l, n, o, p, q, r, d, e, s, t int32
	var f int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	g = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-4)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k == 0 {
		f = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[89]))
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o != 0 {
		d = 1
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p != 0 {
		d = 2
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r == 0 {
		goto c
	}
	d = 3
a:
	m.StepsLeft = b - 1
	e = Fn10144(m, n, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	f = 776
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9609(m)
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
c:
	d = 4
	goto a
}
func Fn8528(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, r, c, s, t, g, h, u, i, j, k, l, v, n int32
	var w, o, p, q, x int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e-3) <= 4294967293 {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn9628(m, c, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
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
	Fn9611(m, i, k, 0, l, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = 1
	p = 0
	if e != o {
		goto f
	}
	q = p
g:
	m.StepsLeft = a - 1
	Fn8475(m, l0, l1, n, w-8, o, p, q)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9610(m, f, 2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		i = f
		j = d
		k = d
		l = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	n = t
	goto b
f:
	q = l0 - -64
	goto g
}
func Fn8574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var n, c, d, b, o, g, e, h, i, j, p, k, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	d = l0
	b = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < 2 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if o == 48 {
		goto c
	}
	if 11 < uint32(b) {
		l = -1
		goto d
	}
	e = b
e:
	if e != 0 {
		goto f
	}
g:
	h = c + 4
	i = 0
	*(*uint8)(unsafe.Add(f, uint32(h+e))) = uint8(i)
	m.StepsLeft = a - 1
	j = Fn26266(m, h, i, 10)
	f = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	if j < 0 {
		goto i
	}
	k = j
j:
	l = k
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return l
b:
	e = base.B2i32(l1 != 0)
	goto e
c:
	g = 1
	d = d + g
	b = b - g
	goto a
f:
	base.MemoryCopy(m, c+4, d, e)
	goto g
h:
	m.StepsLeft = a
	return 0
i:
	k = -1
	goto j
}
func Fn8594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn8569(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = 1
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if i == 0 {
		g = h
		goto b
	}
	c = i - f
	m.StepsLeft = a - 1
	d = Fn9571(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+j))) = uint8(n)
	g = 262
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = g
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	base.MemoryCopy(m, j, f, c)
	goto e
}
func Fn8600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn8569(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = 1
	f = *(*int32)(unsafe.Add(b, uint32(e)+56))
	if f == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+60))
	if i == 0 {
		g = h
		goto b
	}
	c = i - f
	m.StepsLeft = a - 1
	d = Fn9571(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+j))) = uint8(n)
	g = 262
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = g
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	base.MemoryCopy(m, j, f, c)
	goto e
}
func Fn8601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn8569(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = 1
	f = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if f == 0 {
		g = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)+68))
	if i == 0 {
		g = h
		goto b
	}
	c = i - f
	m.StepsLeft = a - 1
	d = Fn9571(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+j))) = uint8(n)
	g = 262
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = g
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	base.MemoryCopy(m, j, f, c)
	goto e
}
func Fn8620(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, c, j, f, d int32
	if l0 == 0 {
		goto b
	}
	if l0 == 0 {
		d = 3
		goto a
	}
	g = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(e)
	m.StepsLeft = b - 1
	c = Fn5521(m, 32768)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c == 0 {
		d = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1024
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 32768
	d = f
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 3
c:
	m.StepsLeft = b
	return 0
}
func Fn8730(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, n int32
	m.StepsLeft = b - 1
	Fn8735(m, l0, l1, 23214960)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, 23214960, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
b:
	if 64 <= uint32(l1) {
		goto e
	}
f:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, 23214960, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e != k {
		goto g
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto f
g:
	l = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, 23214960, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, l, e, n, d, o, j, k, f int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == c {
		f = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		f = c
		goto a
	}
	if g != h {
		goto b
	}
c:
	f = 1
a:
	m.StepsLeft = a
	return f
b:
	i = h - g
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	e = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l2, i)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if e == 0 {
		f = c
		goto a
	}
	d = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != i {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	*(*int32)(unsafe.Add(b, uint32(l1))) = e + i
	goto c
d:
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(o+d))))
	if uint32((j-65)&255) < 26 {
		goto g
	}
	k = j
h:
	*(*uint8)(unsafe.Add(b, uint32(e+d))) = uint8(k)
	d = d + 1
	goto e
g:
	k = j | 32
	goto h
}
func Fn8815(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, t, d, g, u, v, w, l, x, n, y, o, p, h, z int32
	var A, c, q, r, B, e, s, f, C, D, E, F, G, i int32
	j = 0
	m.StepsLeft = b - 1
	k = Fn8812(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if k == 0 {
		i = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u&4 != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = n + (y|g)<<2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == -1 {
		goto b
	}
	h = p + n
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if g == z {
		goto h
	}
i:
	o = h + 12
	goto g
a:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b
	return 0
j:
	if c == 0 {
		i = j
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 10 {
		goto k
	}
	e = c
	s = q
l:
	if s != 7 {
		i = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(C) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn11462(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G - 1
e:
	i = e
	goto a
c:
	goto j
b:
	c = 0
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(v) <= uint32(g) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = w + g<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if x != 0 {
		c = l
		goto c
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if A == 0 {
		c = h
		goto c
	}
	goto i
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	e = r + 8
	s = B
	goto l
}
func Fn8880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, d, j, k, g, l, n, o, c, e, p, q, r, s, t int32
	var u, v, h int32
	_ = u
	i = m.G0
	f = 16
	d = i - f
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	m.StepsLeft = a - 1
	j = Fn11747(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn11462(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[93]))
	o = *(*int32)(unsafe.Add(b, _consts[94]))
	c = o
	e = n * 24
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto d
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+20)))
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	s = Fn8923(m, l0-f, r, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn11466(m, g, q, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 24
	c = c + h
	e = e - h
	goto c
}
func Fn8932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, e, n, o, p, q, f, g, r, s, t int32
	var h int32
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn9649(m, j, e, 8882249, c)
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
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = m.T0[l2].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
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
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8465396, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = 2
	goto g
}
func Fn8945(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, e, n, o, p, q, f, g, r, s, t int32
	var h int32
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn9649(m, j, e, 8882249, c)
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
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn13149(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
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
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8465396, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = 2
	goto g
}
func Fn8950(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, e, n, o, p, q, f, g, r, s, t int32
	var h int32
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn9649(m, j, e, 8882249, c)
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
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if f == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn13137(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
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
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8465396, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = 2
	goto g
}
func Fn8987(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, d, g, n, h, o, i, p, q, c, e, r, s, t, u int32
	var v, w, x, j, k int32
	_ = w
	f = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	g = l0 - 28
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	if n == f {
		k = f
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn11747(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	p = *(*int32)(unsafe.Add(b, uint32(i)+20))
	q = *(*int32)(unsafe.Add(b, uint32(i)+16))
	c = q
	e = p * 24
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		k = h
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if r != 0 {
		goto e
	}
c:
	j = 24
	c = c + j
	e = e - j
	goto d
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(c+20)))
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	u = Fn9083(m, l0-32, t, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn11466(m, h, s, u)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, f, q, x, y, g, h, z, r, i, s, c, d, A, t int32
	var B, C, u, j, v, k, l, D, n, E, F, G, H, o, I, J int32
	var K, p int32
	_ = x
	w = m.G0
	e = w - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(b, uint32(l0-28)))
	if f == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if q == 0 {
		goto h
	}
	g = q
i:
	h = *(*int32)(unsafe.Add(b, uint32(f)+16))
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	r = *(*int32)(unsafe.Add(b, uint32(h+(z|g)<<2)))
	if r == -1 {
		goto c
	}
	i = r + h
	s = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if s == l1 {
		k = i
		goto d
	}
	c = i
	d = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(A != g) != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	B = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if t != B {
		goto e
	}
	m.StepsLeft = a - 1
	C = Fn26270(m, d+16, l1+16, t)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		k = c
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == -1 {
		goto c
	}
	j = u + h
	v = *(*int32)(unsafe.Add(b, uint32(j)+20))
	if v != l1 {
		c = j
		d = v
		goto j
	}
	k = j
d:
	l = k
k:
	if l == 0 {
		goto b
	}
	if l2 == 2 {
		p = 1
		goto f
	}
	D = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	n = Fn9083(m, l0-32, D, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		o = 0
	}
g:
	m.StepsLeft = a - 1
	Fn12033(m, n)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = o
f:
	m.G0 = e + 16
	m.StepsLeft = a
	return p
b:
	m.StepsLeft = a - 1
	J = Fn11798(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = base.B2i32(J != 0)
	goto f
h:
	m.StepsLeft = a - 1
	x = Fn11993(m, l1)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = y
	goto i
c:
	l = 0
	goto k
a:
	m.StepsLeft = a
	return 0
l:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	o = base.B2i32(H != 1)
	goto g
m:
	m.StepsLeft = a - 1
	F = Fn11880(m, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = F
	goto g
}
func Fn9081(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var g, a, h, i, j, k, d, l, e, f int32
	g = m.G0
	a = g - 32
	m.G0 = a
	h = 1
	*(*uint8)(unsafe.Add(c, uint32(a)+27)) = uint8(h)
	i = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = a + 28
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = a + 27
	m.StepsLeft = b - 1
	j = Fn9648(m, i, 8824634, a+16)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(c, uint32(a)+28))
	if d <= -2 {
		goto c
	}
	if d == 0 {
		goto d
	}
	e = base.B2i32(d == -1) | base.B2i32(d&65535 == 8)
e:
	if e != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = f
b:
	m.G0 = a + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(c, uint32(a))) = 2147483647
	m.StepsLeft = b - 1
	Fn9618(m, 1, 8817127, a)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	e = 1
	goto e
f:
	f = 3
	goto g
}
func Fn9082(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var h, a, i, j, k, l, d, n, e, f, g int32
	h = m.G0
	a = h - 32
	m.G0 = a
	i = 1
	*(*uint8)(unsafe.Add(c, uint32(a)+27)) = uint8(i)
	j = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = a + 28
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = a + 27
	m.StepsLeft = b - 1
	k = Fn9648(m, j, 8824634, a+16)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(c, uint32(a)+28))
	if 65536 <= uint32(d) {
		goto c
	}
	e = 3
	f = 2
	if base.B2i32(uint32(d-257) < uint32(e))|base.B2i32(uint32(d) < uint32(f)) != 0 {
		goto d
	}
	g = f
e:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = g
b:
	m.G0 = a + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(c, uint32(a))) = 65535
	m.StepsLeft = b - 1
	Fn9618(m, 1, 8422448, a)
	c = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	g = e
	goto e
}
func Fn9266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, h, n, d, b, e, i, f, j, k, l, o int32
	g = l2 & 255
	m.StepsLeft = a - 1
	h = Fn9571(m, l1+1)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	d = h
	b = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(b) {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0+b))))
	if e == g {
		goto a
	}
	if e == 92 {
		goto e
	}
b:
	j = e
	k = b
f:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(j)
	l = 1
	d = d + l
	b = k + l
	goto d
c:
	m.StepsLeft = a
	return 0
g:
	o = 0
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(o)
	m.StepsLeft = a
	return h
a:
	goto g
e:
	i = b + 1
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0+i))))
	if base.B2i32(f == 92)|base.B2i32(f == g)&base.B2i32(l2 != 0) != 0 {
		j = f
		k = i
		goto f
	}
	goto b
	goto b
}
func Fn9270(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var k, b, c, U, B, l, u, n, V, C, o, v, p, W, w, q int32
	var x, r, X, D, E, e, f, j, Y, s, y, Z, F, G, H, I int32
	var z, J, A, g, h, t, K, aa, L, N, i, O, ab, ac, ad, P int32
	var ae, Q, R, S, T int32
	k = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(b&3 == k)|base.B2i32(c == k) == k {
		goto e
	}
	e = b
	f = c
	j = base.B2i32(c != k)
b:
	if j == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(10 == Y)|base.B2i32(uint32(f) < 4) == 0 {
		goto f
	}
	J = e
	A = f
g:
	if A == 0 {
		goto c
	}
	g = J
	h = A
a:
	t = g
	K = h
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 10 == aa {
		goto i
	}
	L = 1
	N = K - L
	if N != 0 {
		t = t + L
		K = N
		goto h
	}
c:
	i = 0
j:
	if i != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < Q {
		T = 0
		goto l
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+b))) = uint8(R)
	S = R
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	T = b
l:
	m.StepsLeft = d
	return T
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U == 10 {
		goto n
	}
	B = 1
	l = c - B
	u = 0
	n = b + B
	if base.B2i32(n&3 == u)|base.B2i32(l == u) != 0 {
		e = n
		f = l
		j = base.B2i32(l != u)
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if V == 10 {
		g = n
		h = l
		goto a
	}
	C = 2
	o = c - C
	v = 0
	p = b + C
	if base.B2i32(p&3 == v)|base.B2i32(o == v) != 0 {
		e = p
		f = o
		j = base.B2i32(o != v)
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W == 10 {
		g = p
		h = o
		goto a
	}
	w = 3
	q = c - w
	x = 0
	r = b + w
	if base.B2i32(r&w == x)|base.B2i32(q == x) != 0 {
		e = r
		f = q
		j = base.B2i32(q != x)
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X == 10 {
		g = r
		h = q
		goto a
	}
	D = 4
	E = c - D
	e = b + D
	f = E
	j = base.B2i32(E != 0)
	goto b
n:
	g = b
	h = c
	goto a
f:
	s = e
	y = f
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	F = Z ^ 168430090
	G = -2139062144
	if (16843008-F|F)&G != G {
		g = s
		h = y
		goto a
	}
	H = 4
	I = s + H
	z = y - H
	if 3 < uint32(z) {
		s = I
		y = z
		goto o
	}
	J = I
	A = z
	goto g
i:
	i = t
	goto j
k:
	if i-b <= 0 {
		goto d
	}
	O = i - 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ab != 13 {
		goto d
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ac)
p:
	P = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = ae + (b - P)
	goto m
d:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ad)
	goto p
}
func Fn9319(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, d, i, e, j, k, l, n, o int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = g
	d = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11494(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+44)))
	if n == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn9523(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
f:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if i == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+44)))
	if j == 1 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn9523(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = c + (f<<1&8 ^ 24)
	d = d - 1
	goto e
h:
	m.StepsLeft = a - 1
	Fn26296(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn26296(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g int32
	var h, b, e int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryFill(m, l1, int32(0), int32(144))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f&1 != 0 {
		c = 292
	} else {
		c = 438
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c | 32768
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = b
	e = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l1))) = 12
	return 0
}
func Fn9383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, e, l, f, g, h, n, o, p, q, r, s, i int32
	var t int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if j&32 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 0 <= f {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	o = Fn26242(m, n, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	r = Fn26243(m, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = r
	i = o
d:
	m.StepsLeft = a
	return i
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	if d != 0 {
		goto e
	}
	e = 0
f:
	m.StepsLeft = a - 1
	Fn9409(m, 0, e, 8, 2, 1, 6, 8626847, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = k
	goto f
a:
	m.StepsLeft = a
	return 0
c:
	g = -1
	m.StepsLeft = a - 1
	t = Fn26082(m, f, base.I64_extend_i32_s(l1), l2)
	b = m.M
	a = m.StepsLeft
	h = base.I32_wrap_i64(t)
	if h == g {
		i = g
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = h
	m.StepsLeft = a
	return 0
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, C, c, p, q, h, d, i, e, j, r, D, E, k, s, t int32
	var u, l, n, F, G, H, v, w, I, J, K, o, x, y, L, N int32
	var z, O, P, Q, R, A, B, S, g int32
	f = 0
	C = m.G0
	c = C - 272
	m.G0 = c
	p = 8998642
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if q != 0 {
		goto d
	}
	u = p
e:
	l = u
	n = 0
c:
	m.StepsLeft = a - 1
	F = Fn26165(m, n)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	H = Fn26165(m, G)
	b = m.M
	a = m.StepsLeft
	if F-H != 0 {
		goto f
	}
	v = 7
g:
	w = l1 + v
	m.StepsLeft = a - 1
	I = Fn9096(m, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		g = f
		goto b
	}
	K = m.G0
	o = K - 16
	m.G0 = o
	m.StepsLeft = a - 1
	x = Fn26103(m, w, o+12, 75681264, 75681268, 1)
	b = m.M
	a = m.StepsLeft
	y = -1
	if x == y {
		goto h
	}
	L = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a - 1
	N = Fn26100(m, x, L)
	b = m.M
	a = m.StepsLeft
	z = N
i:
	m.G0 = o + 16
	if z == -1 {
		goto j
	}
	A = 1
	B = 0
	m.StepsLeft = a - 1
	Fn7782(m, A, B, B)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = A
b:
	m.G0 = c + 272
	m.StepsLeft = a
	return g
d:
	h = l1 + 1
	d = p
	i = 6
	e = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = 0
	if base.B2i32(j == r)|base.B2i32(i == r) != 0 {
		l = d
		n = e
		goto c
	}
	if e != j {
		goto l
	}
m:
	k = 1
	s = d + k
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t != 0 {
		h = h + k
		d = s
		i = i - k
		e = t
		goto k
	}
	u = s
	goto e
l:
	m.StepsLeft = a - 1
	D = Fn26165(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	E = Fn26165(m, j)
	b = m.M
	a = m.StepsLeft
	if D != E {
		l = d
		n = e
		goto c
	}
	goto m
f:
	v = f
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, _consts[97])) = 44
	z = y
	goto i
j:
	if l2&8 == 0 {
		g = f
		goto b
	}
	O = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	P = Fn9157(m, O, c+16, 256)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = P
	m.StepsLeft = a - 1
	Fn9409(m, l0, l3, l2, 2, 1, 24, 8534156, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = f
	goto b
}
func Fn9454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, i, g, h, j, q, k, l, n, r, d, s, t, u, e int32
	var v, w, o, f int32
	p = m.G0
	c = p - 16
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn26283(m, l0)
	b = m.M
	a = m.StepsLeft
	g = l0
	h = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	q = Fn26155(m, j)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto f
	}
g:
	l = 1
	g = g + l
	h = h - l
	goto d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
h:
	if n == -1 {
		f = -1
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	d = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	t = Fn11465(m, 75656880, d, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto i
	}
	e = -1
j:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if v&64 != 0 {
		f = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	o = w - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = o
	if o != 0 {
		f = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn26296(m, d)
	b = m.M
	a = m.StepsLeft
	f = e
	goto a
c:
	goto h
e:
	n = 0
	goto c
f:
	k = j - 43
	if base.B2i32(3 < uint32(k))|base.B2i32(k == 1) != 0 {
		n = -1
		goto c
	}
	goto g
b:
	m.StepsLeft = a
	return 0
i:
	e = 0
	goto j
}
func Fn9495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, c, i, e, j, k, l, n, o, f, p, q int32
	var r, s int64
	_ = k
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 55834574848
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(e)
	r = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(c)+21)) = s
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	k = Fn10208(m, j, c, d, e, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn12033(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn9660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, k, h, r, l, f, s, i, j, n, o, d, g, t, u int32
	var p, e, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = c + 28
	f = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		e = f
		goto a
	}
	d = d*10 + p
	g = g + 1
	goto g
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	y = Fn11473(m, k, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
e:
	if h != 45 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((r-58)&255) < 246 {
		goto b
	}
	goto f
i:
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	w = Fn11484(m, k, v, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
a:
	goto i
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 45 {
		goto j
	}
	if d < 0 {
		e = f
		goto a
	}
k:
	e = 1
	goto a
j:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - d
	goto k
d:
	m.StepsLeft = b
	return
}
func Fn9662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, k, l, h, s, n, f, t, i, j, o, p, d, g, u int32
	var v, q, e, w, x, y, z, A int32
	_, _ = x, z
	r = m.G0
	c = r - 32
	m.G0 = c
	if l3 != 0 {
		goto e
	}
	k = 2
f:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = k
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto g
	}
h:
	n = c + 28
	f = 0
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(t == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	o = l2 - i
	p = 10
	if base.B2i32(p < o)|base.B2i32(o == p)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = d
	if l2 == g {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
	q = (v - 48) & 255
	if 9 < uint32(q) {
		e = f
		goto a
	}
	d = d*10 + q
	g = g + 1
	goto i
e:
	k = 3
	goto f
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	z = Fn11473(m, l, l1, l2, c+8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto c
g:
	if h != 45 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if uint32((s-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	x = Fn11484(m, l, w, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	goto c
a:
	goto k
j:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if u == 45 {
		goto l
	}
	if d < 0 {
		e = f
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0 - d
	goto m
d:
	m.StepsLeft = a
	return
}
func Fn9663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, k, h, r, l, f, s, i, j, n, o, d, g, t, u int32
	var p, e, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = c + 28
	f = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1+i))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = f
		goto a
	}
	n = l2 - i
	o = 10
	if base.B2i32(o < n)|base.B2i32(n == o)&base.B2i32(51 <= j) != 0 {
		e = f
		goto a
	}
	d = j - 48
	g = i + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	p = (u - 48) & 255
	if 9 < uint32(p) {
		e = f
		goto a
	}
	d = d*10 + p
	g = g + 1
	goto g
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	y = Fn11473(m, k, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto c
e:
	if h != 45 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((r-58)&255) < 246 {
		goto b
	}
	goto f
i:
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	w = Fn11484(m, k, v, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto c
a:
	goto i
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 45 {
		goto j
	}
	if d < 0 {
		e = f
		goto a
	}
k:
	e = 1
	goto a
j:
	if d-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - d
	goto k
d:
	m.StepsLeft = b
	return
}
func Fn9682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, e, f, i, j, k, l, n, o, g, p int32
	_ = k
	m.StepsLeft = b - 1
	c = Fn9571(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if l2 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, c, l3, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l1, l2)
	goto d
}
func Fn9693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, i, d, g, j, h, e, c, q, k, l, n, f, o, r, s int32
	var t, u, v, w int32
	_ = u
	p = *(*int32)(unsafe.Add(b, _consts[101]))
	if l2 != 0 {
		goto b
	}
	i = p
c:
	d = l0
	g = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	h = 0
	if base.B2i32(j == h)|base.B2i32(base.B2i32(l1 == -1)|base.B2i32(g < l1) == h) == h {
		goto e
	}
	m.StepsLeft = a
	return
b:
	i = l2
	goto c
e:
	m.StepsLeft = a - 1
	e = Fn26283(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn9571(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	l = c + 16
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	f = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n + f
	if uint32(o) < uint32(n+e) {
		goto g
	}
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(l+e))) = uint8(t)
	m.StepsLeft = a - 1
	u = Fn11490(m, i, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		d = d + 32
		g = g + 1
		goto d
	}
a:
	m.StepsLeft = a
	return
g:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(b, uint32(l+f))) = uint8(s)
	f = f + 1
	goto f
}
func Fn9717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, d, k, l, n, o int32
	var p, q int64
	m.StepsLeft = b - 1
	e = Fn10272(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if h != 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn12033(m, l1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	d = j - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11377(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn12032(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, g, c, d, h, e, q, f, r, s, i, t, j, k, l int32
	var n, u, v int32
	_ = r
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if o != 64 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if p != 6 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
	f = c
d:
	m.StepsLeft = b - 1
	r = Fn11962(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = i
	k = f
	l = t
e:
	if c != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9779(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = h + c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(q) {
		j = d
		k = e
		l = h
		goto e
	}
	f = e
	goto d
b:
	m.StepsLeft = b
	return
f:
	n = 16
	base.MemoryCopy(m, j+l+n, g+n, c)
	goto g
}
func Fn9815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, c, d, w, e, x, y, f, g, h, z, o, i, j, k int32
	var p, q, r, l, s, n, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = v
	d = u << 4
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if w == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == l1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if x != y {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != z {
		goto a
	}
	o = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = f + o
	k = g + o
	p = h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if q == r {
		goto f
	}
	n = q - r
c:
	if n == 0 {
		goto b
	}
a:
	t = 16
	c = c + t
	d = d - t
	goto d
g:
	m.StepsLeft = b
	return base.B2i32(d != 0)
b:
	goto g
f:
	l = 1
	s = p - l
	if s != 0 {
		j = j + l
		k = k + l
		p = s
		goto e
	}
	n = i
	goto c
}
func Fn9855(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, g, q, r, s, h, d, e, i, t int32
	var f, u, v, w, x int32
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	l = Fn9648(m, k, 8924347, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+17)))
	if q&16 == 0 {
		goto e
	}
f:
	h = 75658104
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if d == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if e != 0 {
		goto i
	}
c:
	h = d + 32
	goto g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	r = Fn9653(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	goto f
j:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn9856(m, f, u, 0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn9856(m, f, w, 1, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	goto j
h:
	f = 0
	goto d
i:
	i = *(*int32)(unsafe.Add(b, uint32(e)+12))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i|base.B2i32(t != 1) != 0 {
		f = i
		goto d
	}
	goto c
	goto c
}
func Fn9912(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, i, d, e, f, g, j, h, k, l, n int32
	m.StepsLeft = c - 1
	b = Fn9556(m)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = c
		return 0
	}
	base.MemoryCopy(m, b, l0+48, int32(56))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = e & 30720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 786433
	g = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if base.B2i32(e&67108864 == g)&base.B2i32(j == d) == g {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f | 67895297
	} else {
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 6778
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, _consts[88]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	m.StepsLeft = c
	return b
}
func Fn9929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, c int32
	var d int64
	_ = f
	b = 0
	e = 75657444
	base.MemoryCopy(m, l0, e, int32(56))
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(b)
	*(*int64)(unsafe.Add(a, _consts[105])) = -1
	*(*int64)(unsafe.Add(a, _consts[106])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[107])) = 64
	*(*uint16)(unsafe.Add(a, _consts[108])) = uint16(b)
	d = 0
	*(*int64)(unsafe.Add(a, _consts[109])) = d
	*(*int64)(unsafe.Add(a, _consts[110])) = d
	*(*int32)(unsafe.Add(a, _consts[111])) = -1
	f = 75657448
	g = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = l1
	if g != 0 {
		c = l0
	} else {
		c = b
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = c
	return
}
func Fn9947(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, g, l, n, h, o, y, p, i, q, e, f, z, r, A int32
	var B, s, j, t, k, u, d, C, D, v, E, F, w, G, H int32
	var I int64
	x = m.G0
	c = x - 32
	m.G0 = c
	if l2 != 0 {
		goto f
	}
	g = 1
g:
	if l2 != 0 {
		goto h
	}
	l = 75658076
i:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h+(o|y)<<2)))
	if p == -1 {
		goto a
	}
	i = p + h
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q == l0 {
		k = i
		goto b
	}
	e = i
	f = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(z != o) != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != A {
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn26270(m, f+16, l0+16, r)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		k = e
		goto b
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s == -1 {
		goto a
	}
	j = s + h
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t != l0 {
		e = j
		f = t
		goto j
	}
	k = j
b:
	u = k
k:
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 2 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if D == 0 {
		goto d
	}
	if l1 != 0 {
		goto l
	}
	v = d
m:
	E = *(*int32)(unsafe.Add(a, uint32(v)+8))
	I = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	m.StepsLeft = b - 1
	Fn12104(m, g, 9014969, c+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 64
	goto g
d:
	if l1 != 0 {
		goto n
	}
	w = d
o:
	G = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn12104(m, g, 9027807, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = 75657376
	goto i
a:
	u = 0
	goto k
l:
	v = l1
	goto m
e:
	m.StepsLeft = b
	return
n:
	w = l1
	goto o
}
func Fn9955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, l, n, o, p, g, b, h, i, j, d, k int32
	e = l1 + l3 + 2
	f = e&-8 + 24
	if l4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn9571(m, f)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = 22
	b = o
c:
	h = 0
	*(*uint8)(unsafe.Add(c, uint32(b)+16)) = uint8(h)
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = g
	i = 1
	*(*int32)(unsafe.Add(c, uint32(b))) = i
	j = b + 17
	d = l1 + i
	if d != 0 {
		goto d
	}
e:
	k = l3 + 1
	if k != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a - 1
	l = Fn9521(m, f)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = 150
		b = l
		goto c
	}
b:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, j, l0, d)
	goto e
f:
	base.MemoryCopy(m, d+j, l2, k)
	goto g
}
func Fn10089(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, j, d, k, l, n, o, p, f, q, g, r, s int32
	var t, u int32
	_ = t
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[114]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b - 1
	d = Fn9966(m, e, 198, l0, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if l != 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[114]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+124))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = o + p<<4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if q == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
a:
	if l1 == 3 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	t = Fn11973(m, 75657704, c+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s | 4
	goto d
}
func Fn10189(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, l, d, n, g, o, p, q, r, c, s, h, i, e, j int32
	var t, k int32
	b = *(*int32)(unsafe.Add(a, _consts[81]))
	if b == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != 1 {
		goto e
	}
	i = f
f:
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l0 != 0 {
		goto g
	}
h:
	if e != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(e)+4))
		return t + 16
	}
a:
	return 9104265
b:
	k = 9104265
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return k
d:
	if l0 != 0 {
		goto b
	}
	goto a
i:
	if l0 == 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 1 {
		c = d
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if o&252 != 204 {
		c = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	c = r
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = 1
	if uint32(h) < uint32((s-h)&255) {
		goto i
	}
	i = c
	goto f
g:
	if e != 0 {
		goto j
	}
	j = 9104265
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto h
j:
	j = 8949107
	goto k
}
func Fn10237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, f, g, j, k, l, n, o, p, h, q, r, s, e int32
	var t int64
	i = m.G0
	c = i - 16
	m.G0 = c
	d = 1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if int32(uint32(f)>>(uint(g)%32))&d != 0 {
		e = d
		goto a
	}
	if base.B2i32(f&29360128 == 0)|base.B2i32(g != 8) != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+16))
	t = *(*int64)(unsafe.Add(b, uint32(l0+24)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = t
	m.StepsLeft = a - 1
	n = Fn10238(m, j, c+8, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		e = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	h = p
d:
	m.StepsLeft = a - 1
	q = Fn10229(m, h, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	Fn10239(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	h = f
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn10246(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, f, d, j, k, e, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	if h == 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[81]))
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	switch d - 84 {
	case 0, 3:
		goto a
	case 1, 2:
		goto b
	default:
	}
	switch d - 93 {
	case 0, 3:
		goto a
	case 1, 2:
		goto b
	default:
	}
	if d == 27 {
		e = 8480663
		goto c
	}
	e = 8480615
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn12108(m, 0, 8534156, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto e
a:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[116])))
	e = k
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return
}
func Fn10539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int64
	_, _ = g, j
	e = m.G0
	c = e - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	if d != 8 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f != 6 {
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn11889(m, l1, l1, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[117])))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	o = Fn10237(m, l0, c, int32(uint32(n)>>31))
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn12033(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn12033(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	t = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = t
	goto c
}
func Fn10562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, f, l, n, d, o, p, q, e, r, g, s, h int32
	var t, u, v int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 12 {
		goto c
	}
	f = c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn10561(m, f, l, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if r == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn12032(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 56
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn10574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, g, n, c, o, p, h, q, r, d, s, i, t int32
	var j, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10270(m, e, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 75657784
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 12 {
		goto e
	}
	h = c
f:
	m.StepsLeft = b - 1
	Fn10572(m, l0+16, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12032(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 56
c:
	g = f
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = p
	goto f
}
func Fn10646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, h, c, i, d, j, k, l, n, o, p, q, r, s, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 6 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	p = Fn11866(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+r<<2))) = p
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = s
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
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e+l<<2))) = d
	f = l1
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	goto g
b:
	m.StepsLeft = b - 1
	Fn10263(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn10922(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, f, g, c, l, h, n, o, i, p, q, j, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch e - 8 {
	case 0:
		c = d
		goto b
	default:
		i = e
	case 2:
		goto e
	}
f:
	if i == 0 {
		goto g
	}
c:
	j = 0
	m.StepsLeft = b - 1
	Fn12108(m, j, 8481020, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn10179(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if g != 8 {
		i = g
		goto f
	}
	c = f + 8
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
	goto i
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	if q != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn10982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, f, g, d, h, l, i, n, o, p, q, r, j, s int32
	var t int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = e + k
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = f - 1
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(h) <= uint32(g) {
		goto b
	}
	i = g
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+i*20)+11)))
	if o&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn10978(m, l0, l1, f, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	m.StepsLeft = b
	return p
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + r
	t = *(*int64)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b
	return l1 + 28
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if l&64 == 0 {
		goto a
	}
	i = h
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn11048(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, e, f, j, k, l, c, n, g, o, p, q, r, s, h int32
	var t, u int32
	_, _ = k, p
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn11866(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, e+16, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c+16, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, e, c, o, f, p, g, q, h, r, i, j, s, t int32
	var k int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	k = l1
c:
	m.StepsLeft = b
	return k + 28
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == e {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 26 {
		goto e
	}
	i = c
	j = g
f:
	if j&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11377(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = t
	goto c
d:
	m.StepsLeft = b - 1
	Fn12032(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
g:
	m.StepsLeft = b
	return 0
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if q&2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	j = r
	goto f
}
func Fn11115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, j, k, d, l, e, n, o, f int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if g&2 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12033(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12033(m, c+72)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	l = *(*int32)(unsafe.Add(a, uint32(c)+108))
	e = l + d
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	h = Fn11101(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return h
	}
a:
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + o
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto d
}
func Fn11422(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, k, u, v, l, w, x, y, e, f, p, q, z, A, d int32
	var B, n, C, D, o, E, F, G, g, h, r, s, H, I, J, i int32
	var j int32
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+196)))
	k = int32(uint32(t&16) >> 4)
	if k != 0 {
		j = k
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+132))
	switch u {
	case 0:
		j = k
		goto a
	case 1:
		goto e
	default:
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+136))
	w = *(*int32)(unsafe.Add(b, uint32(l)+8))
	x = *(*int32)(unsafe.Add(b, uint32(l)+16))
	y = *(*int32)(unsafe.Add(b, uint32(l)+20))
	e = y
	f = x
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	q = base.B2i32(e != p)
	if e == p {
		j = q
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f+8))))
	if z != 0 {
		goto g
	}
h:
	e = e - 1
	f = f + (w<<1&8 ^ 24)
	goto f
a:
	m.StepsLeft = a
	return j
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)+136))
	c = v
	goto d
g:
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	d = A
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+196)))
	n = int32(uint32(B&16) >> 4)
	if n != 0 {
		i = n
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+132))
	switch C {
	case 0:
		i = n
		goto b
	case 1:
		goto j
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+136))
	E = *(*int32)(unsafe.Add(b, uint32(o)+8))
	F = *(*int32)(unsafe.Add(b, uint32(o)+16))
	G = *(*int32)(unsafe.Add(b, uint32(o)+20))
	g = G
	h = F
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 0
	s = base.B2i32(g != r)
	if g == r {
		i = s
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if H != 0 {
		goto l
	}
c:
	g = g - 1
	h = h + (E<<1&8 ^ 24)
	goto k
m:
	if i != 0 {
		j = q
		goto a
	}
	goto h
b:
	goto m
j:
	D = *(*int32)(unsafe.Add(b, uint32(d)+136))
	d = D
	goto i
l:
	I = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	J = Fn11422(m, I)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		i = s
		goto b
	}
	goto c
	goto c
}
func Fn11457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, c, k, d, f, l, n, e, g, o, p, j, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(l1) < uint32(i) {
		goto c
	}
	c = l1
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if k&4 != 0 {
		goto e
	}
	e = l1
	g = l1*24 + 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == c {
		h = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+g))))
	if p != 0 {
		j = e
		goto b
	}
	e = e + 1
	g = g + 24
	goto f
c:
	c = i
	goto d
a:
	m.StepsLeft = a
	return h
b:
	h = j
	goto a
e:
	d = l1
	f = l1<<4 | 8
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == c {
		h = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l+f))))
	if n != 0 {
		j = d
		goto b
	}
	d = d + 1
	f = f + 16
	goto g
}
func Fn11509(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var c, k, d, e, i, l, n, f, g, j, o, p, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if k&4 != 0 {
		goto c
	}
	f = c
	g = c*24 - 16
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	j = f - 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+g))))
	if p == 0 {
		f = j
		g = g - 24
		goto d
	}
	h = j
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	m.StepsLeft = a
	return
a:
	h = c
	goto b
c:
	d = c
	e = c<<4 - 8
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto a
	}
	i = d - 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l+e))))
	if n == 0 {
		d = i
		e = e - 16
		goto e
	}
	h = i
	goto b
}
func Fn11536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, r, c, F, s, t, u, f, g, h, i, G, H, v, w, j int32
	var k, I, J, x, d, K, y, z, A, l, n, o, p, L, N, B int32
	var C, q, D, O, e int32
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	r = *(*int32)(unsafe.Add(a, uint32(E)+264))
	c = *(*int32)(unsafe.Add(a, uint32(r)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != F {
		goto a
	}
	s = 16
	t = l1 + s
	u = r + s
	if t == u {
		goto f
	}
	f = t
	g = u
	h = c
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto h
	}
	i = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[102]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[102]))))
	if v == w {
		f = f + i
		g = g + i
		h = h - i
		goto g
	}
	j = v - w
c:
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if I&2 != 0 {
		D = k
		goto d
	}
	e = k
b:
	m.StepsLeft = b
	return e
d:
	O = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = O
	goto b
a:
	J = *(*int32)(unsafe.Add(a, _consts[88]))
	x = *(*int32)(unsafe.Add(a, uint32(J)+260))
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != K {
		e = l1
		goto b
	}
	y = 16
	z = l1 + y
	A = x + y
	if z == A {
		goto i
	}
	l = z
	n = A
	o = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto k
	}
	p = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[102]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[102]))))
	if B == C {
		l = l + p
		n = n + p
		o = o - p
		goto j
	}
	q = B - C
e:
	if q != 0 {
		e = l1
		goto b
	}
	D = l0
	goto d
f:
	j = 0
	goto c
h:
	j = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto c
i:
	q = 0
	goto e
k:
	q = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
}
func Fn11593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, d, l, n, e, o, f int32
	g = l1
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, _consts[119])) = c + 8
	m.StepsLeft = a - 1
	i = Fn26283(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn11597(m, l2, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto b
	}
	d = -1
c:
	if d != -1 {
		goto d
	}
	f = -1
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, _consts[120])) = l0
	*(*int32)(unsafe.Add(b, _consts[121])) = l0
	*(*int32)(unsafe.Add(b, _consts[122])) = l0 + i
	d = 0
	goto c
d:
	*(*uint8)(unsafe.Add(b, _consts[123])) = uint8(g)
	m.StepsLeft = a - 1
	l = Fn11584(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	e = 0
g:
	m.StepsLeft = a - 1
	Fn11596(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = e
	goto e
f:
	e = -1
	goto g
}
func Fn11678(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, c, k, l, n, o, p, f, q, r, s, d, g int32
	var t int32
	_ = h
	e = 0
	*(*int32)(unsafe.Add(b, _consts[124])) = e
	h = 75657389
	i = int32(*(*uint8)(unsafe.Add(b, _consts[125])))
	j = 1
	*(*uint8)(unsafe.Add(b, _consts[125])) = uint8(j)
	m.StepsLeft = a - 1
	c = Fn9563(m, 32768)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, _consts[126])) = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 32768
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 16
	m.StepsLeft = a - 1
	l = Fn11663(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	f = e
c:
	q = *(*int32)(unsafe.Add(b, _consts[124]))
	m.StepsLeft = a - 1
	Fn9775(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[126]))
	d = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn9523(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*uint8)(unsafe.Add(b, _consts[125])) = uint8(i)
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	o = Fn11679(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
	goto c
}
func Fn11707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, j, s, t, k, l, u, v, w, x, d, y, z, A, n int32
	var h, o, B, C, e, i, D, p, E, q, r, f int32
	c = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = (l1 - c - 32) >> 4
	if g < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if s <= g {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+184))
	k = *(*int32)(unsafe.Add(a, uint32(t+g<<2)))
	if k == 0 {
		h = c
		goto c
	}
	f = k
a:
	m.StepsLeft = b
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = *(*int32)(unsafe.Add(a, uint32(o)+108))
	C = *(*int32)(unsafe.Add(a, uint32(o)+104))
	e = C
	i = B * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if D != 0 {
		goto i
	}
d:
	q = 24
	e = e + q
	i = i - q
	goto g
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+184))
	n = *(*int32)(unsafe.Add(a, uint32(A+(l1-d-32)>>2)))
	if n != 0 {
		f = n
		goto a
	}
	h = d
	goto c
b:
	l = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u < l {
		f = l
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if v&64 != 0 {
		goto k
	}
	d = c
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if y&64 != 0 {
		c = d
		goto f
	}
	goto j
k:
	m.StepsLeft = b - 1
	w = Fn11697(m, c)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	d = x
	goto l
m:
	f = r
	goto a
e:
	goto m
h:
	r = 0
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E == l1-h {
		r = p
		goto e
	}
	goto d
	goto d
}
func Fn11712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, f, d, h, i, j, k, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[127]))
	if e != 0 {
		goto b
	}
	f = 1
c:
	m.StepsLeft = a - 1
	d = Fn9546(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = l0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(d))) = 107374182401
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	i = Fn11481(m, 75658200, f, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = c + 16
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a
	return l
d:
	m.StepsLeft = a - 1
	Fn12104(m, 1, 8417469, 0)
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
	if e == 2147483647 {
		goto d
	}
	f = e
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn11882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, i, f, e, j, n, o, k, p, q, r, s, l, c int32
	g = 3
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if uint32(d) < uint32(g) {
		c = g
		goto a
	}
	if d == 3 {
		c = 2
		goto a
	}
	if d == 10 {
		goto d
	}
	e = l1
	j = d
e:
	if j != 8 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+20))
	k = *(*int32)(unsafe.Add(b, uint32(o)+92))
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, 14, l0, e, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p == 0 {
		goto f
	}
b:
	m.StepsLeft = a - 1
	r = Fn11880(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto g
	}
	l = 3
h:
	c = l
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
f:
	m.StepsLeft = a
	return 0
d:
	h = 3
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(i)+16)))
	if uint32(f) < uint32(h) {
		c = h
		goto a
	}
	if f == 3 {
		c = 2
		goto a
	}
	e = i + 8
	j = f
	goto e
c:
	m.StepsLeft = a
	return 0
g:
	l = 2
	goto h
}
func Fn11923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, f, i, k, e, l, d, n, o, p, j int32
	g = 0
	h = l0 + l1
	c = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + c
	if uint32(h) <= uint32(f) {
		j = g
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[102]))))
	if i != k {
		goto c
	}
	c = c + 1
	goto b
a:
	m.StepsLeft = a
	return j
d:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+e))) = uint8(p)
	j = e
	goto a
c:
	m.StepsLeft = a - 1
	e = Fn9571(m, l1+1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if c != 0 {
		goto f
	}
g:
	d = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(d) {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(b, uint32(e-l0+d))) = uint8(o)
	d = d + 1
	goto h
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, e, l0, c)
	goto g
}
func Fn11927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, i, d, e, f, g, p, q, j, k, h, l, n, o int32
	if l0 == l2 {
		goto a
	}
	if uint32(l1) < uint32(l3) {
		goto b
	}
	c = l3
c:
	if uint32(l4) < uint32(c) {
		goto d
	}
	i = c
e:
	d = l0
	e = l2
	f = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto g
	}
	g = 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[102]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[102]))))
	if j == k {
		d = d + g
		e = e + g
		f = f - g
		goto f
	}
	m.StepsLeft = a
	return j - k
a:
	m.StepsLeft = a
	return 0
b:
	c = l1
	goto c
d:
	i = l4
	goto e
g:
	if uint32(l4) < uint32(l3) {
		goto h
	}
	h = l3
i:
	if uint32(l1) < uint32(h) {
		goto j
	}
	l = 1
k:
	if uint32(l4) < uint32(l1) {
		goto l
	}
	n = l1
m:
	if n != h {
		goto n
	}
	o = 0
o:
	m.StepsLeft = a
	return o
h:
	h = l4
	goto i
j:
	l = -1
	goto k
l:
	n = l4
	goto m
n:
	o = l
	goto o
}
func Fn11945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, d, e, q, j, k, r, s, t, u, f, g, h int32
	var v, i, l, w int32
	m.StepsLeft = b - 1
	c = Fn9548(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	p = int32(*(*uint16)(unsafe.Add(a, _consts[129])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(p)
	d = c + 22
	e = l0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		q = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[130]))))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
		j = d + 1
		k = int32(uint32(e) >> 4)
		if k != 0 {
			d = j
			e = k
			continue
		}
		break
		break
	}
	r = 58
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if s&64 == 0 {
		f = l1
	} else {
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		if t != 2 {
			f = l1
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l1)+68))
			f = u
		}
	}
	g = d + 2
	h = f
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		v = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[130]))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(v)
		i = g + 1
		l = int32(uint32(h) >> 4)
		if l != 0 {
			g = i
			h = l
			continue
		}
		break
		break
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i - (c + 16)
	m.StepsLeft = b
	return c
}
func Fn12024(m *base.Module, l0 int32) int32 {
	var k, d, a, l, e, b, n, f, c, o, g, h, i, j int32
	_, _, _, _ = k, l, n, o
	k = base.B2i32(uint32(l0) < 65536)
	if uint32(l0) < 65536 {
		d = 16
	} else {
		d = 0
	}
	if uint32(l0) < 65536 {
		a = l0 << 16
	} else {
		a = l0
	}
	l = base.B2i32(uint32(a) < 16777216)
	if uint32(a) < 16777216 {
		e = d | 8
	} else {
		e = d
	}
	if uint32(a) < 16777216 {
		b = a << 8
	} else {
		b = a
	}
	n = base.B2i32(uint32(b) < 268435456)
	if uint32(b) < 268435456 {
		f = e | 4
	} else {
		f = e
	}
	if uint32(b) < 268435456 {
		c = b << 4
	} else {
		c = b
	}
	o = base.B2i32(uint32(c) < 1073741824)
	if uint32(c) < 1073741824 {
		g = f | 2
	} else {
		g = f
	}
	if uint32(c) < 1073741824 {
		h = c << 2
	} else {
		h = c
	}
	if uint32(h) < 1073741824 {
		i = 32
	} else {
		i = g + 1
	}
	if h < 0 {
		j = g
	} else {
		j = i
	}
	return j
}
func Fn12175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, e, k, l, f, n, o, d, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if h&2 != 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
e:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	*(*int32)(unsafe.Add(b, uint32(l4))) = g
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return d >> 31 & d
f:
	m.StepsLeft = a - 1
	n = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = n
	goto a
c:
	if c != 0 {
		goto f
	}
	goto e
d:
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	e = m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, j, l1, l2, l3, l4, l5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e|base.B2i32(l5 == 0) != 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l4)))
	if l != i {
		goto g
	}
	f = 0
h:
	d = f
	goto a
b:
	m.StepsLeft = a
	return 0
g:
	f = -2
	goto h
}
func Fn12317(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, o, f, g, e, p, h, q, i, j, k, l, n, r, s int32
	d = 0
	if l0 == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	f = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if g != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if p == -554844497 {
		goto d
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	i = 0
	j = q
e:
	k = i
	l = j
	n = 4
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	m.StepsLeft = b - 1
	Fn12196(m, k, l, r, 1, l0+384)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	m.StepsLeft = b
	return
b:
	c = 0
	m.StepsLeft = b - 1
	Fn12196(m, c, c, c, 1, c)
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
c:
	k = g
	l = d
	n = 500
	goto f
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if h != 0 {
		i = h
		j = d
		goto e
	}
	goto a
	goto a
}
func Fn12318(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var i, c, j, g, f, h, a, d, k int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	switch l1 - 1524 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto b
	case 19:
		f = 2
		goto c
	default:
	}
	if l1 != 1500 {
		goto b
	}
g:
	j = *(*int32)(unsafe.Add(e, uint32(l0)+104))
	if j != 0 {
		goto h
	}
	g = 1
i:
	f = g
c:
	switch l1 - 1 {
	case 0:
		goto j
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		h = 8681850
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 22:
		goto v
	case 23:
		goto w
	case 24:
		goto x
	case 31:
		goto y
	case 32:
		goto z
	case 33:
		goto A
	case 35, 36:
		goto B
	case 37:
		goto C
	case 38:
		goto D
	case 42:
		goto E
	case 43:
		goto F
	case 45:
		goto G
	case 47:
		goto H
	case 48:
		goto I
	case 49:
		goto J
	case 50:
		goto K
	case 51:
		goto L
	case 53:
		goto M
	case 54:
		goto N
	case 55:
		goto O
	case 56:
		goto P
	case 58:
		goto Q
	case 59:
		goto R
	case 60:
		goto S
	case 61:
		goto T
	case 63:
		goto U
	case 66:
		goto V
	case 68:
		goto W
	case 69:
		goto X
	case 70:
		goto Y
	case 72:
		goto Z
	case 73:
		goto aa
	case 74:
		goto ab
	case 77:
		goto ac
	case 78:
		goto ad
	case 79:
		goto ae
	case 80:
		goto af
	case 81:
		goto ag
	case 82:
		goto ah
	case 83:
		goto ai
	case 84:
		goto aj
	case 85:
		goto ak
	case 87:
		goto al
	case 88:
		goto am
	case 91:
		goto an
	case 94:
		goto ao
	case 95:
		goto ap
	case 109:
		goto aq
	case 113:
		goto ar
	case 114:
		goto d
	case 115:
		goto as
	case 116:
		goto at
	case 117:
		goto au
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
		goto az
	case 5:
		goto aA
	case 6:
		goto aB
	case 7:
		goto aC
	case 8:
		goto aD
	case 9:
		goto aE
	case 10:
		goto aF
	case 11:
		goto aG
	case 12:
		goto aH
	case 13:
		goto aI
	case 14:
		goto aJ
	case 15:
		goto d
	case 16:
		goto aK
	case 17:
		goto aL
	case 18:
		goto aM
	case 19:
		goto aN
	case 20:
		goto aO
	case 21:
		goto aP
	case 22:
		goto aQ
	case 23:
		goto aR
	case 24:
		goto aS
	case 25:
		goto aT
	case 26:
		goto aU
	case 27:
		goto aV
	case 28:
		goto aW
	case 29:
		goto aX
	case 30:
		goto aY
	case 31:
		goto aZ
	case 32:
		goto a0
	case 33:
		goto a1
	case 34:
		goto a2
	case 35:
		goto a3
	case 36:
		goto a4
	case 37:
		goto a5
	case 38:
		goto a6
	case 39:
		goto a7
	case 40:
		goto a8
	case 41:
		goto a9
	case 42:
		goto ba
	case 43:
		goto bb
	case 44:
		goto bc
	case 45:
		goto bd
	case 46:
		goto be
	case 47:
		goto bf
	case 48:
		goto bg
	case 49:
		goto bh
	case 50:
		goto bi
	case 51:
		goto bj
	case 52:
		goto bk
	case 53:
		goto bl
	case 54:
		goto bm
	case 55:
		goto bn
	case 56:
		goto bo
	case 57:
		goto bp
	default:
	}
k:
	h = 8731253
n:
	a = h
a:
	d = 0
	*(*int32)(unsafe.Add(e, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(e, uint32(c))) = a
	m.StepsLeft = b - 1
	Fn12319(m, l0, 8, l1, f, d, d, d, d, 9075465, c)
	e = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto bq
	}
	goto f
b:
	f = 3
	goto c
h:
	g = 2
	goto i
bp:
	a = 8629582
	goto a
bo:
	a = 8401239
	goto a
bn:
	a = 8692708
	goto a
bm:
	a = 8692737
	goto a
bl:
	a = 8638517
	goto a
bk:
	a = 8785844
	goto a
bj:
	a = 8780484
	goto a
bi:
	a = 8461213
	goto a
bh:
	a = 8544100
	goto a
bg:
	a = 8631103
	goto a
bf:
	a = 8425701
	goto a
be:
	a = 8544178
	goto a
bd:
	a = 8543905
	goto a
bc:
	a = 8542536
	goto a
bb:
	a = 8392027
	goto a
ba:
	a = 8639640
	goto a
a9:
	a = 8426323
	goto a
a8:
	a = 8483680
	goto a
a7:
	a = 8640335
	goto a
a6:
	a = 8624729
	goto a
a5:
	a = 8728016
	goto a
a4:
	a = 8708687
	goto a
a3:
	a = 8772947
	goto a
a2:
	a = 8482764
	goto a
a1:
	a = 8595283
	goto a
a0:
	a = 8776416
	goto a
aZ:
	a = 8390682
	goto a
aY:
	a = 8394906
	goto a
aX:
	a = 8777846
	goto a
aW:
	a = 8752464
	goto a
aV:
	a = 8753906
	goto a
aU:
	a = 8724685
	goto a
aT:
	a = 8542131
	goto a
aS:
	a = 8394637
	goto a
aR:
	a = 8752488
	goto a
aQ:
	a = 8624656
	goto a
aP:
	a = 8657308
	goto a
aO:
	a = 8648115
	goto a
aN:
	a = 8501510
	goto a
aM:
	a = 8512963
	goto a
aL:
	a = 8395032
	goto a
aK:
	a = 8541768
	goto a
aJ:
	a = 8632363
	goto a
aI:
	a = 8482697
	goto a
aH:
	a = 8728459
	goto a
aG:
	a = 8482885
	goto a
aF:
	a = 8474495
	goto a
aE:
	a = 8543367
	goto a
aD:
	a = 8802866
	goto a
aC:
	a = 8509223
	goto a
aB:
	a = 8797529
	goto a
aA:
	a = 8393635
	goto a
az:
	a = 8731444
	goto a
ay:
	a = 8536341
	goto a
ax:
	a = 8724306
	goto a
aw:
	a = 8799103
	goto a
av:
	a = 8545266
	goto a
q:
	a = 8552864
	goto a
y:
	a = 8667324
	goto a
at:
	a = 8392058
	goto a
as:
	a = 8516590
	goto a
d:
	a = 8446477
	goto a
ar:
	a = 8803131
	goto a
af:
	a = 8666985
	goto a
aq:
	a = 8657407
	goto a
ap:
	a = 8603241
	goto a
ak:
	a = 8639236
	goto a
aj:
	a = 8804052
	goto a
m:
	a = 8446746
	goto a
l:
	a = 8390758
	goto a
ac:
	a = 9036351
	goto a
ad:
	a = 8716451
	goto a
z:
	a = 9051715
	goto a
A:
	a = 9039900
	goto a
ab:
	a = 9038765
	goto a
aa:
	a = 8758772
	goto a
S:
	a = 8780676
	goto a
v:
	a = 9038782
	goto a
ag:
	a = 8709487
	goto a
P:
	a = 8780200
	goto a
O:
	a = 8788796
	goto a
Q:
	a = 8787542
	goto a
ao:
	a = 8779832
	goto a
R:
	a = 8459352
	goto a
au:
	a = 8459492
	goto a
ah:
	a = 8780125
	goto a
Z:
	a = 9038752
	goto a
u:
	a = 8459431
	goto a
N:
	a = 8780279
	goto a
M:
	a = 8780317
	goto a
W:
	a = 8780162
	goto a
L:
	a = 8780239
	goto a
K:
	a = 8595983
	goto a
V:
	a = 8595943
	goto a
J:
	a = 8595901
	goto a
an:
	a = 8770851
	goto a
ai:
	a = 8788680
	goto a
I:
	a = 8596444
	goto a
H:
	a = 8699934
	goto a
U:
	a = 8717006
	goto a
G:
	a = 8715694
	goto a
ae:
	a = 9011601
	goto a
Y:
	a = 8659257
	goto a
X:
	a = 8659408
	goto a
T:
	a = 8443247
	goto a
F:
	a = 8780382
	goto a
E:
	a = 8780352
	goto a
C:
	a = 8505849
	goto a
D:
	a = 8780458
	goto a
al:
	a = 8459389
	goto a
B:
	a = 8780429
	goto a
am:
	a = 8568955
	goto a
x:
	a = 9038807
	goto a
w:
	a = 8716109
	goto a
t:
	a = 8655545
	goto a
s:
	a = 8655515
	goto a
r:
	a = 8446691
	goto a
j:
	a = 8543703
	goto a
p:
	a = 8682811
	goto a
o:
	a = 8681885
	goto a
bq:
	m.StepsLeft = b
	return
}
func Fn12408(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, i, j, k, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if e == 2 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if f != l0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
			}
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if l0 == h {
				i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
			} else {
			}
			j = *(*int32)(unsafe.Add(a, uint32(b)+16))
			if j != l0 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	} else {
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	return
}
func Fn12428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, i, f, j, b, k, l, g, e int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch base.I32_rotl(h-1, int32(31)) {
	case 0:
		goto c
	default:
		e = d
	case 4, 5, 6:
		f = l1
		goto b
	}
a:
	m.StepsLeft = c
	return e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	b = Fn12426(m, j, f, l2, l3)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if b == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
f:
	e = b
	goto a
c:
	if l1 != 0 {
		f = l1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = i
	goto b
d:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto f
}
func Fn12436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, i, f, j, b, k, l, g, e int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch base.I32_rotl(h-1, int32(31)) {
	case 0:
		goto c
	default:
		e = d
	case 4, 5, 6:
		f = l1
		goto b
	}
a:
	m.StepsLeft = c
	return e
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	b = Fn12424(m, j, f, l2, l3)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if b == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
f:
	e = b
	goto a
c:
	if l1 != 0 {
		f = l1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = i
	goto b
d:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto f
}
func Fn12513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, k, e int32
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	d = m.T0[h].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	if l0 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8103
h:
	e = c
	goto c
d:
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	goto h
}
func Fn12713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, c int32
	var t, u, v, w int32
	_, _, _, _, _, _ = d, g, j, p, r, v
	m.StepsLeft = a - 1
	d = Fn12582(m, l1, 11, 9058080)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn12611(m, l1, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn12582(m, l1, 8, 9058110)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = l0 + 8
c:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn12612(m, l1, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	v = Fn12582(m, l1, 3, 9094300)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	j = Fn12582(m, l1, 8, 9059013)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12612(m, l1, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn12582(m, l1, 1, 9061882)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = l0 + 8
	goto c
}
func Fn12724(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, g, G, n, o, p, q, r, h, H, d, s, t, u, v int32
	var w, I, i, f, j, x, y, z, A, J, k, e, B, C, D, K int32
	var L, N, O, E, F int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l
	g = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = G - 9
	o = 0
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388627 == o) == o {
		goto d
	}
	r = 50000
	h = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	s = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if s < h {
		goto e
	}
	u = s & 255
	if h == u {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	v = u
f:
	w = 0
	m.StepsLeft = a - 1
	I = Fn12252(m, v, w)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(r) < uint32(i) {
		goto b
	}
	f = c + i
	j = r - i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 <= x {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	z = Fn12633(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	if z < 0 {
		e = f
		goto a
	}
	A = z
i:
	m.StepsLeft = a - 1
	J = Fn12251(m, A, w)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(j) < uint32(k) {
		goto b
	}
	f = f + k
	j = j - k
	goto g
d:
	p = 1
	q = c + p
	*(*int32)(unsafe.Add(b, uint32(l0))) = q
	c = q
	g = g + p
	goto c
j:
	B = 0
	if base.B2i32(e == B)|base.B2i32(c == e) == B {
		goto k
	}
	F = 0
l:
	m.StepsLeft = a
	return F
a:
	m.G0 = d + 16
	goto j
e:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	t = Fn12633(m, c, d+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= t {
		v = t
		goto f
	}
	e = c
	goto a
b:
	e = 0
	goto a
h:
	y = x & 255
	if h == y {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	A = y
	goto i
k:
	C = e - g
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if D != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	N = Fn12615(m, c, C)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto n
	}
	E = N
o:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	F = E
	goto l
m:
	m.StepsLeft = a - 1
	K = Fn12155(m, D, c, C)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		E = K
		goto o
	}
n:
	m.StepsLeft = a
	return 0
}
func Fn12840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, j, k, v, L, w, h, l, n, x, N, y, e, z, o, p int32
	var A, O, B, i, q, r, C, P, D, f, c, Q, E, d, R, F int32
	var s, t, G, S, H, g, I, J, T, U, K, V, W int32
	u = 8663238
	if l1 == u {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	j = l1
	k = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if v != L {
		goto k
	}
	w = 1
	if v != 0 {
		j = j + w
		k = k + w
		goto j
	}
	h = 1
e:
	if h != 0 {
		goto l
	}
	z = 8616218
	if l1 == z {
		goto m
	}
	if l1 == 0 {
		goto n
	}
	o = l1
	p = z
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if A != O {
		goto p
	}
	B = 1
	if A != 0 {
		o = o + B
		p = p + B
		goto o
	}
	i = 1
f:
	if i == 0 {
		goto q
	}
	if l2 == l5 {
		goto r
	}
	if l2 == 0 {
		goto s
	}
	if l5 == 0 {
		goto t
	}
	q = l2
	r = l5
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if C != P {
		goto v
	}
	D = 1
	if C != 0 {
		q = q + D
		r = r + D
		goto u
	}
	f = 1
a:
	if f != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	c = Fn12841(m, 0, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = a - 1
	d = Fn12841(m, E, l5)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	F = 0
	if base.B2i32(c == E)|base.B2i32(d == F) == F {
		goto x
	}
	I = -1
	if c == 0 {
		K = I
		goto y
	}
	J = I
z:
	T = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[T].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	K = J
y:
	if d != 0 {
		goto A
	}
g:
	m.StepsLeft = a
	return K
h:
	h = 1
	goto e
i:
	h = 0
	goto e
k:
	h = 0
	goto e
l:
	if l2 == l5 {
		goto B
	}
	if l2 == 0 {
		goto C
	}
	if l5 == 0 {
		goto D
	}
	l = l2
	n = l5
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if x != N {
		goto F
	}
	y = 1
	if x != 0 {
		l = l + y
		n = n + y
		goto E
	}
	e = 1
c:
	m.StepsLeft = a
	return e
B:
	e = 1
	goto c
C:
	e = 0
	goto c
D:
	e = 0
	goto c
F:
	e = 0
	goto c
m:
	i = 1
	goto f
n:
	i = 0
	goto f
p:
	i = 0
	goto f
q:
	m.StepsLeft = a
	return -1
r:
	f = 1
	goto a
s:
	f = 0
	goto a
t:
	f = 0
	goto a
v:
	f = 0
	goto a
w:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
x:
	if c == d {
		goto G
	}
	if c == 0 {
		goto H
	}
	if d == 0 {
		goto I
	}
	s = c
	t = d
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if G != S {
		goto K
	}
	H = 1
	if G != 0 {
		s = s + H
		t = t + H
		goto J
	}
	g = 1
d:
	J = base.B2i32(g != 0)
	goto z
G:
	g = 1
	goto d
H:
	g = 0
	goto d
I:
	g = 0
	goto d
K:
	g = 0
	goto d
A:
	V = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[V].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn12878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, f, g, d, i, j, k, h, l, b int32
	e = 0
	f = -1
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		b = f
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+84))
	if g == 0 {
		b = f
		goto a
	}
	d = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	switch i {
	case 0:
		goto d
	default:
	case 9, 10, 13, 32:
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn12778(m, g, 8425097, l0)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if 0 <= j {
		b = 1
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn12866(m, l0, 39, 9058068, h, h)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return b
d:
	b = 1
	goto a
e:
	d = d + 1
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn12915(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, k, l, d, g, n, o, h, e, i, p, q, j, r, s int32
	var t, u int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	k = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	d = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	n = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto f
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if h != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if j != 0 {
		goto i
	}
c:
	t = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return
g:
	e = h
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	p = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto j
	}
	goto h
i:
	r = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, f, l, g, n, c, o, p, q, h, r, s, d, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto c
	}
d:
	if l1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	f = Fn12616(m, 8389528)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = a - 1
	g = Fn12630(m, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	m.StepsLeft = a - 1
	c = Fn12630(m, g, 8389356)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if l2 == 0 {
		h = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn12630(m, c, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	i = d
g:
	m.StepsLeft = a
	return i
c:
	j = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	r = Fn12630(m, h, 9018702)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
	goto f
e:
	if l2 != 0 {
		i = l2
		goto g
	}
	h = 0
	goto b
}
func Fn12951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, i, j, c, k, d, l, n, o, p, q, r, s, t int32
	var u, v, g int32
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn12451(m, l1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	c = f
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	d = Fn12155(m, k, c, -1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	u = Fn13033(m, l0, l1, d, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
i:
	m.StepsLeft = a
	return g
b:
	g = -1
	goto i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	i = Fn12616(m, 9104265)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = p + 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12196(m, q, r, s, 16, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	goto h
}
func Fn12978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, af, bt, ag, n, o, f, ah, ai, aj, ak, al, am, an int32
	var w, ao, x, ap, aq, y, ar, as, at, au, z, A, B, C, av, aw int32
	var D, ax, ay, az, c, E, aA, bu, aB, bv, bw, bx, by, bz, aC, F int32
	var G, aD, bA, g, aE, bB, aF, p, k, h, aG, aH, aI, aJ, aK, aL int32
	var aM, H, aN, I, aO, aP, J, aQ, aR, aS, aT, K, L, N, O, aU int32
	var aV, P, aW, aX, aY, d, Q, aZ, bC, a0, bD, bE, bF, bG, bH, a1 int32
	var R, S, a2, bI, i, bJ, q, j, a3, a4, a5, a6, a7, a8, a9, T int32
	var ba, U, bb, bc, V, bd, be, bf, bg, W, X, Y, Z, bh, bi, aa int32
	var bj, bk, bl, e, ab, bm, bK, bn, bL, bM, bN, bO, bP, bo, ac, ad int32
	var bp, bQ, l, bR, bS, bT, bq, bU, bV, bW, br, bs, bX, bY, bZ, ae int32
	var r, s int32
	switch l1 - 14 {
	case 0:
		goto q
	default:
		s = 0
	case 3:
		goto r
	}
e:
	m.StepsLeft = b
	return s
q:
	if l0 == 0 {
		goto s
	}
	if l2 == 0 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bS = Fn12619(m, l3, bR)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto u
	}
v:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	bV = Fn12230(m, bU)
	a = m.M
	b = m.StepsLeft
	if bV < 2 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l3 != 0 {
		goto x
	}
	br = 9040260
y:
	m.StepsLeft = b - 1
	bs = Fn12223(m, bW, br)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		ae = 0
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+40))
	m.StepsLeft = b - 1
	bZ = Fn12223(m, bY, l2)
	a = m.M
	b = m.StepsLeft
	ae = bZ
j:
	r = ae
f:
	s = r
	goto e
r:
	if l0 == 0 {
		goto z
	}
	if l2 == 0 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 == t {
		goto B
	}
	if l3 == 0 {
		goto C
	}
	if t == 0 {
		goto D
	}
	u = l3
	v = t
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if af != bt {
		goto F
	}
	ag = 1
	if af != 0 {
		u = u + ag
		v = v + ag
		goto E
	}
	n = 1
d:
	if n != 0 {
		goto G
	}
H:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aE == 0 {
		goto I
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = bB
J:
	if aF < 2 {
		goto K
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l3 != 0 {
		goto L
	}
	k = 9040260
M:
	h = 0
	if base.B2i32(p == h)|base.B2i32(k == h) != 0 {
		i = h
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aG == 0 {
		i = h
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aI = base.I32_rotl(aH, int32(15))
	aJ = aH ^ 15104
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aK != 0 {
		goto N
	}
	J = aJ
	aQ = aI
O:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = J * 81
	aT = 7
	K = 5
	L = base.I32_rotl(aS+base.I32_rotl(aQ+J*9, aT)*K, aT) * K
	N = L ^ aS + base.I32_rotl(L, int32(14))
	O = N ^ L + base.I32_rotl(N, int32(26))
	aU = O ^ N + base.I32_rotl(O, K)
	aV = aU ^ O + base.I32_rotl(aU, int32(24))
	P = aG - 1
	aW = aV & P
	aX = aR + aW*20
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		i = h
		goto a
	}
	d = aX
	Q = 0
	aZ = aY
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ != aV|-2147483648 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(bC == 0)|base.B2i32(a0 != k) != 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD != 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bE == 0 {
		goto l
	}
k:
	m.StepsLeft = b - 1
	bF = Fn26276(m, a0, k)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bG != 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bH == 0 {
		goto l
	}
g:
	a1 = Q + (aW + 1)
	if a1&P != 0 {
		goto Q
	}
	R = aR
R:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		i = h
		goto a
	}
	a2 = Q + 1
	if uint32(a2) <= uint32((a1-S)&P) {
		d = R
		Q = a2
		aZ = S
		goto P
	}
	i = h
a:
	if i == 0 {
		s = 0
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+52))
	q = *(*int32)(unsafe.Add(a, uint32(bJ)+56))
	j = 0
	if base.B2i32(q == j)|base.B2i32(l2 == j) != 0 {
		l = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a3 == 0 {
		l = j
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a5 = base.I32_rotl(a4, int32(15))
	a6 = a4 ^ 15104
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a7 != 0 {
		goto S
	}
	V = a6
	bd = a5
T:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	bf = V * 81
	bg = 7
	W = 5
	X = base.I32_rotl(bf+base.I32_rotl(bd+V*9, bg)*W, bg) * W
	Y = X ^ bf + base.I32_rotl(X, int32(14))
	Z = Y ^ X + base.I32_rotl(Y, int32(26))
	bh = Z ^ Y + base.I32_rotl(Z, W)
	bi = bh ^ Z + base.I32_rotl(bh, int32(24))
	aa = a3 - 1
	bj = bi & aa
	bk = be + bj*20
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 0 {
		l = j
		goto b
	}
	e = bk
	ab = 0
	bm = bl
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm != bi|-2147483648 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bK == 0)|base.B2i32(bn != l2) != 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bL != 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bM == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	bN = Fn26276(m, bn, l2)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bO != 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bP == 0 {
		goto n
	}
h:
	bo = ab + (bj + 1)
	if bo&aa != 0 {
		goto V
	}
	ac = be
W:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		l = j
		goto b
	}
	bp = ab + 1
	if uint32(bp) <= uint32((bo-ad)&aa) {
		e = ac
		ab = bp
		bm = ad
		goto U
	}
	l = j
b:
	m.StepsLeft = b
	return l
z:
	m.StepsLeft = b
	return 0
A:
	m.StepsLeft = b
	return 0
B:
	n = 1
	goto d
C:
	n = 0
	goto d
D:
	n = 0
	goto d
F:
	n = 0
	goto d
G:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = 0
	if base.B2i32(o == f)|base.B2i32(l2 == f) != 0 {
		g = f
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ah == 0 {
		g = f
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aj = base.I32_rotl(ai, int32(15))
	ak = ai ^ 15104
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if al != 0 {
		goto X
	}
	y = ak
	ar = aj
Y:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	at = y * 81
	au = 7
	z = 5
	A = base.I32_rotl(at+base.I32_rotl(ar+y*9, au)*z, au) * z
	B = A ^ at + base.I32_rotl(A, int32(14))
	C = B ^ A + base.I32_rotl(B, int32(26))
	av = C ^ B + base.I32_rotl(C, z)
	aw = av ^ C + base.I32_rotl(av, int32(24))
	D = ah - 1
	ax = aw & D
	ay = as + ax*20
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == 0 {
		g = f
		goto c
	}
	c = ay
	E = 0
	aA = az
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA != aw|-2147483648 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bu == 0)|base.B2i32(aB != l2) != 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw == 0 {
		goto p
	}
o:
	m.StepsLeft = b - 1
	bx = Fn26276(m, aB, l2)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by != 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bz == 0 {
		goto p
	}
i:
	aC = E + (ax + 1)
	if aC&D != 0 {
		goto aa
	}
	F = as
ab:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		g = f
		goto c
	}
	aD = E + 1
	if uint32(aD) <= uint32((aC-G)&D) {
		c = F
		E = aD
		aA = G
		goto Z
	}
	g = f
c:
	if g != 0 {
		s = g
		goto e
	}
	goto H
X:
	am = al
	an = ak
	w = l2 + 1
	ao = aj
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = (an + am&255) * 9
	ap = base.I32_rotl(x+ao, int32(7)) * 5
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aq != 0 {
		am = aq
		an = x
		w = w + 1
		ao = ap
		goto ac
	}
	y = x
	ar = ap
	goto Y
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bA
	goto c
p:
	goto ad
aa:
	F = c + 20
	goto ab
I:
	aF = -1
	goto J
K:
	m.StepsLeft = b
	return 0
L:
	k = l3
	goto M
N:
	aL = aK
	aM = aJ
	H = k + 1
	aN = aI
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = (aM + aL&255) * 9
	aO = base.I32_rotl(I+aN, int32(7)) * 5
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aP != 0 {
		aL = aP
		aM = I
		H = H + 1
		aN = aO
		goto ae
	}
	J = I
	aQ = aO
	goto O
af:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = bI
	goto a
l:
	goto af
Q:
	R = d + 20
	goto R
S:
	a8 = a7
	a9 = a6
	T = l2 + 1
	ba = a5
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = (a9 + a8&255) * 9
	bb = base.I32_rotl(U+ba, int32(7)) * 5
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bc != 0 {
		a8 = bc
		a9 = U
		T = T + 1
		ba = bb
		goto ag
	}
	V = U
	bd = bb
	goto T
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = bQ
	goto b
n:
	goto ah
V:
	ac = e + 20
	goto W
s:
	r = 0
	goto f
t:
	r = 0
	goto f
u:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	bq = Fn12223(m, bT, l2)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		ae = bq
		goto j
	}
	goto v
w:
	r = 0
	goto f
x:
	br = l3
	goto y
}
func Fn13001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, t, f, g, h, o, u, p, d, v, i, j, k, q, w int32
	var r, e, x, y, z, A, c, B, s int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if l != -1 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if f == l1 {
		goto h
	}
	if f == 0 {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	g = f
	h = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o != u {
		goto l
	}
	p = 1
	if o != 0 {
		g = g + p
		h = h + p
		goto k
	}
	d = 1
a:
	if d != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn12929(m, l0, 8519911, 8652392)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
o:
	m.StepsLeft = b - 1
	y = Fn12998(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y < 0 {
		goto p
	}
d:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if !(l < n) {
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = -1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = n - 1
	m.StepsLeft = b
	return
h:
	d = 1
	goto a
i:
	d = 0
	goto a
j:
	d = 0
	goto a
l:
	d = 0
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if i == l3 {
		goto q
	}
	if i == 0 {
		goto r
	}
	if l3 == 0 {
		goto s
	}
	j = i
	k = l3
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if q != w {
		goto u
	}
	r = 1
	if q != 0 {
		j = j + r
		k = k + r
		goto t
	}
	e = 1
b:
	if e != 0 {
		goto o
	}
	goto n
q:
	e = 1
	goto b
r:
	e = 0
	goto b
s:
	e = 0
	goto b
u:
	e = 0
	goto b
c:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn12929(m, l0, 8519911, 9025665)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	B = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if B != 0 {
		goto e
	}
	s = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
e:
	goto d
	goto d
}
func Fn13063(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, w, n, c, x, y, o, z, h, j, A, p, d, B, C int32
	var q, D, E, k, r, s, e, t, l, u, v, f int32
	g = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		f = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		f = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n == 0 {
		f = g
		goto a
	}
	c = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	o = y - 2
	if base.B2i32(o == 0)|base.B2i32(o == 12) != 0 {
		goto f
	}
	h = 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		e = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A == 0 {
		e = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p == 0 {
		e = h
		goto b
	}
	d = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	q = C - 2
	if base.B2i32(q == 0)|base.B2i32(q == 12) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = Fn13063(m, d)
	a = m.M
	b = m.StepsLeft
	k = base.B2i32(E == 0)
i:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 7 {
		goto j
	}
	if k == 0 {
		goto d
	}
	e = 0
b:
	t = e
k:
	l = base.B2i32(t == 0)
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 7 {
		goto m
	}
	if l == 0 {
		goto c
	}
	f = 0
a:
	m.StepsLeft = b
	return f
n:
	m.StepsLeft = b
	return base.B2i32(u != 7)
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = base.B2i32(z != 0)
	goto l
o:
	t = base.B2i32(r != 7)
	goto k
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = base.B2i32(D != 0)
	goto i
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		d = s
		goto g
	}
	goto o
j:
	if k == 0 {
		e = h
		goto b
	}
	goto d
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		c = v
		goto e
	}
	goto n
m:
	if l == 0 {
		f = g
		goto a
	}
	goto c
	goto c
}
func Fn13369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, r, h, i, s, j, t, u, e, v, w, k, d, l int32
	var n, o, x, f, y, p int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 != 0 {
		goto b
	}
c:
	e = 0
	m.StepsLeft = b - 1
	v = Fn13338(m, l0, e, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	p = e
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
b:
	g = c + 7
	m.StepsLeft = b - 1
	Fn13331(m, l0, g, 9)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if s&32 != 0 {
		goto f
	}
	j = base.B2i32(h&2048 == 0)
g:
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	u = Fn13879(m, t, g, 9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = u
h:
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	j = base.B2i32(h&i != i)
	goto g
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+7))
	d = 16711935
	l = 8
	n = 24
	o = *(*int32)(unsafe.Add(a, uint32(c)+11))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto i
	}
j:
	p = 3
	goto e
i:
	*(*uint8)(unsafe.Add(a, uint32(l1)+160)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+156)) = base.I32_rotr(o&d, l) | base.I32_rotr(o, n)&d
	*(*int32)(unsafe.Add(a, uint32(l1)+152)) = base.I32_rotr(k&d, l) | base.I32_rotr(k, n)&d
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y | 128
	goto j
}
func Fn13512(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, j, k, l, f, n, o, p, q int32
	var r, g, s, c, h, i float64
	_ = p
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	g = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	s = *(*float64)(unsafe.Add(a, uint32(l0)+56))
	c = base.F64_add(g, base.F64_sub(s, g))
	h = *(*float64)(unsafe.Add(a, uint32(l0)+40))
	e = 0
	i = float64(1)
	if base.B2i32(base.F64_lt(r, base.F64_sub(c, h)) == e)&(base.B2i32(base.F64_lt(h, i) == e)|base.F64_ne(c, i)) != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32, float64, int32))(m, j, c, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	p = m.T0[f].(func(*base.Module, int32, int32) int32)(m, n, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
}
func Fn13536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, i, g, j, k, h int32
	var f int64
	if l0 == 0 {
		if l2 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
			*(*int32)(unsafe.Add(a, uint32(l2))) = 18
		} else {
		}
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b - 1
	c = Fn26295(m, 56)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		if l2 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
			*(*int32)(unsafe.Add(a, uint32(l2))) = 14
		} else {
		}
		m.StepsLeft = b
		return 0
	}
	d = c + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	e = 0
	m.StepsLeft = b - 1
	i = Fn13878(m, e, e, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	g = Fn13556(m, l0, 8305, c, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	if g != 0 {
		h = g
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(d)+8))
		m.StepsLeft = b - 1
		Fn26296(m, k)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
		m.StepsLeft = b - 1
		Fn26296(m, c)
		a = m.M
		b = m.StepsLeft
		h = 0
	}
	m.StepsLeft = b
	return h
}
func Fn13552(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, d, k, e, f int32
	var l, g int64
	h = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j == 3 {
		goto e
	}
f:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if l&2097152 == 0 {
		f = h
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn13521(m, l0, l1, 4, 21)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	if g < 0 {
		goto a
	}
	if 4 < uint64(g) {
		goto c
	}
	switch base.I32_wrap_i64(g) - 1 {
	case 0, 1, 2:
		goto c
	case 3:
		goto h
	default:
		f = h
	}
b:
	m.StepsLeft = b
	return f
a:
	f = -1
	goto b
d:
	c = l0 + 12
	if c != 0 {
		goto i
	}
j:
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	goto j
e:
	d = l0 + 12
	if d != 0 {
		goto k
	}
l:
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	goto l
g:
	m.StepsLeft = b
	return 0
c:
	e = l0 + 12
	if e != 0 {
		goto m
	}
n:
	goto a
h:
	m.StepsLeft = b
	return 1
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 20
	goto n
}
func Fn13647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, i, d, e, f, j, g, h, a int32
	c = 2
	if uint32(l3) < uint32(c) {
		a = -2
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	e = i | d<<8
	switch d&252 - 216 {
	case 0:
		goto b
	default:
		g = e
		h = c
	case 4:
		a = -1
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	a = h
a:
	return a
b:
	if uint32(l3) < 4 {
		a = -2
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	if f&252 != 220 {
		a = -1
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+3)))
	g = j | f<<8 + e<<10 - 56613888
	h = 4
	goto c
}
func Fn13649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, i, d, e, f, j, g, h, a int32
	c = 2
	if uint32(l3) < uint32(c) {
		a = -2
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	e = i | d<<8
	switch d&252 - 216 {
	case 0:
		goto b
	default:
		g = e
		h = c
	case 4:
		a = -1
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	a = h
a:
	return a
b:
	if uint32(l3) < 4 {
		a = -2
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+3)))
	if f&252 != 220 {
		a = -1
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	g = j | f<<8 + e<<10 - 56613888
	h = 4
	goto c
}
func Fn13652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, d, c, e, f, i, j, k, g int32
	b = l2
	if base.B2i32(b&2095104 == 55296)|base.B2i32(1114111 < uint32(b)) == 0 {
		goto a
	}
	g = -1
b:
	return g
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h != 0 {
		goto c
	}
	if uint32(l3) < 4 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -131072
	d = 4
	c = l1 + d
	e = l3 - d
	f = 8
e:
	if uint32(e) < 4 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(b)
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	j = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
	k = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	g = f
	goto b
c:
	c = l1
	e = l3
	f = 4
	goto e
d:
	return -2
f:
	return -2
}
func Fn13728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l2) <= 127 {
		a = l2
		goto a
	}
	if uint32(l2-160) < 96 {
		goto b
	}
	if l2 == 305 {
		goto c
	}
	if l2 == 8215 {
		goto d
	}
	if l2 == 402 {
		goto e
	}
	if 167 < uint32(l2-9472) {
		goto f
	}
	b = -9472
	c = 24181472
g:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+c+b))))
	if d != 0 {
		a = d
		goto a
	}
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(a)
	return 1
d:
	a = 242
	goto a
b:
	b = -160
	c = 24181376
	goto g
c:
	a = 213
	goto a
e:
	a = 159
	goto a
f:
	return -1
}
func Fn13734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l2) <= 127 {
		goto c
	}
	if uint32(l2-160) < 24 {
		a = -160
		b = 24182880
		goto b
	}
	if uint32(l2-1024) < 152 {
		a = -1024
		b = 24182912
		goto b
	}
	if l2 == 8729 {
		c = 254
		goto a
	}
	if 151 < uint32(l2-9472) {
		goto d
	}
	a = -9472
	b = 24183072
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+b+a))))
	if d != 0 {
		c = d
		goto a
	}
d:
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(c)
	return 1
c:
	c = l2
	goto a
}
func Fn13764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l2) <= 39 {
		c = l2
		goto a
	}
	if uint32(l2) < 48 {
		goto c
	}
	if uint32(l2) <= 159 {
		c = l2
		goto a
	}
	if uint32(l2) < 192 {
		goto d
	}
	if uint32(l2-1328) < 96 {
		a = -1328
		b = 24191008
		goto b
	}
	if 23 < uint32(l2-8208) {
		goto e
	}
	a = -8208
	b = 24191104
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+b+a))))
	if d != 0 {
		c = d
		goto a
	}
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(c)
	return 1
c:
	a = -40
	b = 24190960
	goto b
d:
	a = -160
	b = 24190976
	goto b
e:
	return -1
}
func Fn13770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if uint32(l2) <= 127 {
		d = l2
		goto b
	}
	if l2&-32 == 160 {
		goto c
	}
	if uint32(l2-1024) < 240 {
		a = -1024
		b = 24191760
		goto a
	}
	if uint32(l2-8208) < 48 {
		a = -8208
		b = 24192960
		goto a
	}
	if 23 < uint32(l2-8464) {
		goto d
	}
	a = -8464
	b = 24193008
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
	a = -160
	b = 24191728
	goto a
d:
	return -1
}
func Fn13772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l2) <= 127 {
		c = l2
		goto a
	}
	if l2&-32 == 160 {
		goto c
	}
	if uint32(l2-1024) < 240 {
		goto d
	}
	if uint32(l2-8208) < 24 {
		goto e
	}
	if l2 == 8470 {
		c = 185
		goto a
	}
	return -1
a:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(c)
	return 1
b:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+b+a))))
	if d != 0 {
		c = d
		goto a
	}
	return -1
c:
	a = -160
	b = 24192128
	goto b
d:
	a = -1024
	b = 24192160
	goto b
e:
	a = -8208
	b = 24192400
	goto b
}
func Fn13968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, o, g, p, q, h, i, j, c, r, k, l, s, t, d int32
	var u, n, v, w, x, y int32
	if l1 == 0 {
		goto c
	}
	e = 0
	f = 58504704
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(g == 0)|base.B2i32(g != p) != 0 {
		k = g
		l = p
		goto a
	}
	q = 1
	h = l1 + q
	i = o + q
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if c == 0 {
		k = c
		l = j
		goto a
	}
	r = 1
	if c == j {
		h = h + r
		i = i + r
		goto e
	}
	k = c
	l = j
a:
	if k-l == 0 {
		goto f
	}
	s = 28
	t = e + 1
	if t != s {
		e = t
		f = f + 12
		goto d
	}
	d = s
b:
	u = d - 29
	n = d*12 + 58504704
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = u + 1
	if v == 0 {
		goto h
	}
	w = n + 12
	x = *(*int32)(unsafe.Add(b, uint32(n+16)))
	if x == 0 {
		u = v
		n = w
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(w)))
	m.StepsLeft = a
	return y
c:
	d = -1
	goto b
f:
	d = e
	goto b
h:
	m.StepsLeft = a
	return 0
}
func Fn14144(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, l, d, n, i, o, g, p, e, q, j, r, c, s, t int32
	var h int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if k&4 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if p&2 != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	j = Fn14145(m, l0, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if j != 0 {
		h = j
		goto d
	}
	c = e
a:
	m.StepsLeft = b - 1
	s = Fn14145(m, l0, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = s
d:
	m.StepsLeft = b
	return h
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if l&2 != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	i = Fn14145(m, l0, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if i == 0 {
		c = d
		goto a
	}
	h = i
	goto d
h:
	c = f
	goto a
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if n&2 != 0 {
		c = d
		goto a
	}
	goto j
b:
	m.StepsLeft = b
	return 0
f:
	c = g
	goto a
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if q&2 != 0 {
		c = e
		goto a
	}
	goto c
	goto c
}
func Fn14234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var g, b, h, i, c, j int32
	var d, k, f, l int64
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = g
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		h = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
		*(*int32)(unsafe.Add(a, uint32(b))) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 48
		i = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
		c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if j == 0 {
			b = c
			continue
		}
		break
		break
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	f = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k + f
	l = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l + f
	m.StepsLeft = e
	return c
}
func Fn14522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, g, h, c, d, i, j, f, k, l, n, o int32
	if l1 != 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
b:
	if l3 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn14127(m, n, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return l1
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l2
	if l4 == 0 {
		goto c
	}
	e = 0
	g = *(*int32)(unsafe.Add(b, uint32(l4)))
	if g == e {
		f = e
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	m.StepsLeft = a - 1
	d = Fn13942(m, h, base.I64_extend_i32_u(c)+1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto d
	}
	if c != 0 {
		goto g
	}
h:
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c))) = uint8(j)
	f = d
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = f
	m.StepsLeft = a
	return l1
a:
	m.StepsLeft = a
	return 0
g:
	base.MemoryCopy(m, d, g, c)
	goto h
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn14127(m, k, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, c, n, f, g, h, d, o, i, p, q, r, j, s, t int32
	var k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn14624(m, l, e, l2+1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(e <= f) == f {
		goto b
	}
c:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	g = 0
	h = c + 20
	d = l1 + 8
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	i = Fn14145(m, l0, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	j = r
f:
	*(*int32)(unsafe.Add(b, uint32(h))) = j
	s = *(*int32)(unsafe.Add(b, uint32(c)+16))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	*(*uint8)(unsafe.Add(b, uint32(s+g))) = uint8(t)
	k = g + 1
	if e != k {
		g = k
		h = h + 4
		d = d + 16
		goto d
	}
	goto c
e:
	j = i
	goto f
}
func Fn14619(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, f, G, n, g, o, p, d, q, h, H, r, i, s, I int32
	var t, u, J, K, v, w, x, L, y, e, z, j, N, A, k, B int32
	var O, C, D, P, Q, E, F int32
	if l0 != 0 {
		c = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*int32)(unsafe.Add(b, uint32(c)+36)) = l1
			l = *(*int32)(unsafe.Add(b, uint32(c)+4))
			*(*int32)(unsafe.Add(b, uint32(c)+4)) = l | l2
			if l&4096 != 0 {
			} else {
				f = *(*int32)(unsafe.Add(b, uint32(c)+20))
				if f == 0 {
				} else {
					G = *(*int32)(unsafe.Add(b, uint32(f)))
					if G <= 0 {
					} else {
						n = f
						g = 8
						o = 0
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							p = *(*int32)(unsafe.Add(b, uint32(n+g)))
							if p != 0 {
								d = p
								for {
									a--
									if a < 0 {
										a = base.StepsOut(m, a)
									}
									*(*int32)(unsafe.Add(b, uint32(d)+36)) = l1
									q = *(*int32)(unsafe.Add(b, uint32(d)+4))
									*(*int32)(unsafe.Add(b, uint32(d)+4)) = q | l2
									if q&4096 != 0 {
									} else {
										h = *(*int32)(unsafe.Add(b, uint32(d)+20))
										if h == 0 {
										} else {
											H = *(*int32)(unsafe.Add(b, uint32(h)))
											if H <= 0 {
											} else {
												r = h
												i = 8
												s = 0
												for {
													a--
													if a < 0 {
														a = base.StepsOut(m, a)
													}
													I = *(*int32)(unsafe.Add(b, uint32(r+i)))
													m.StepsLeft = a - 1
													Fn14619(m, I, l1, l2)
													b = m.M
													a = m.StepsLeft
													t = s + 1
													u = *(*int32)(unsafe.Add(b, uint32(d)+20))
													J = *(*int32)(unsafe.Add(b, uint32(u)))
													if t < J {
														r = u
														i = i + 16
														s = t
														continue
													}
													break
													break
												}
											}
										}
									}
									K = *(*int32)(unsafe.Add(b, uint32(d)+12))
									m.StepsLeft = a - 1
									Fn14619(m, K, l1, l2)
									b = m.M
									a = m.StepsLeft
									v = *(*int32)(unsafe.Add(b, uint32(d)+16))
									if v != 0 {
										d = v
										continue
									}
									break
									break
								}
							} else {
							}
							w = o + 1
							x = *(*int32)(unsafe.Add(b, uint32(c)+20))
							L = *(*int32)(unsafe.Add(b, uint32(x)))
							if w < L {
								n = x
								g = g + 16
								o = w
								continue
							}
							break
							break
						}
					}
				}
			}
			y = *(*int32)(unsafe.Add(b, uint32(c)+12))
			if y != 0 {
				e = y
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					*(*int32)(unsafe.Add(b, uint32(e)+36)) = l1
					z = *(*int32)(unsafe.Add(b, uint32(e)+4))
					*(*int32)(unsafe.Add(b, uint32(e)+4)) = z | l2
					if z&4096 != 0 {
					} else {
						j = *(*int32)(unsafe.Add(b, uint32(e)+20))
						if j == 0 {
						} else {
							N = *(*int32)(unsafe.Add(b, uint32(j)))
							if N <= 0 {
							} else {
								A = j
								k = 8
								B = 0
								for {
									a--
									if a < 0 {
										a = base.StepsOut(m, a)
									}
									O = *(*int32)(unsafe.Add(b, uint32(A+k)))
									m.StepsLeft = a - 1
									Fn14619(m, O, l1, l2)
									b = m.M
									a = m.StepsLeft
									C = B + 1
									D = *(*int32)(unsafe.Add(b, uint32(e)+20))
									P = *(*int32)(unsafe.Add(b, uint32(D)))
									if C < P {
										A = D
										k = k + 16
										B = C
										continue
									}
									break
									break
								}
							}
						}
					}
					Q = *(*int32)(unsafe.Add(b, uint32(e)+12))
					m.StepsLeft = a - 1
					Fn14619(m, Q, l1, l2)
					b = m.M
					a = m.StepsLeft
					E = *(*int32)(unsafe.Add(b, uint32(e)+16))
					if E != 0 {
						e = E
						continue
					}
					break
					break
				}
			} else {
			}
			F = *(*int32)(unsafe.Add(b, uint32(c)+16))
			if F != 0 {
				c = F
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
func Fn14665(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, h, i, j, k, l, n, o, p, d, e, q, r, s, t int32
	var u, v, g int32
	_, _ = n, u
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+7)))
	if c != 0 {
		goto c
	}
	f = 1
d:
	m.StepsLeft = a - 1
	Fn14663(m, l0, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+6)))
	d = 0
	e = p<<2 + 25001136
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+83)))
	if r == 0 {
		goto g
	}
b:
	g = d + 40
	if c*40 != g {
		d = g
		e = e + 4
		goto f
	}
h:
	m.StepsLeft = a
	return
c:
	f = c
	goto d
a:
	m.StepsLeft = a
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+83)))
	if j != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	n = Fn14056(m, k, l, -1, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	u = Fn14056(m, s+d, t, -1, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, f, j, k, l, d, g, e, n, o, p, q, h, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = l + c*20
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(d))) = 118
	e = c
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+83)))
	if o == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	f = 0
	m.StepsLeft = b - 1
	j = Fn14121(m, l0, 118, f, l1, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		e = j
		goto b
	}
e:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e < 0 {
		goto f
	}
	h = e
g:
	m.StepsLeft = b - 1
	Fn14111(m, l0, p+h*20, l2, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = q - 1
	goto g
}
func Fn14728(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, B, C, j, e, k, D, g, l, d, n, E, F, o, f int32
	var p, G, h, q, r, s int32
	var t, u, v, w, H, x, y, z, A int64
	c = l0
	t = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		i = *(*int32)(unsafe.Add(b, uint32(c)+4))
		if i&131072 != 0 {
			e = 52
		} else {
			B = *(*int32)(unsafe.Add(b, uint32(c)+12))
			if B != 0 {
				e = 28
			} else {
				C = *(*int32)(unsafe.Add(b, uint32(c)+20))
				if C != 0 {
					j = 28
				} else {
					j = 12
				}
				e = j
			}
		}
		if i&2048 != 0 {
			g = e
		} else {
			k = *(*int32)(unsafe.Add(b, uint32(c)+8))
			if k == 0 {
				g = e
			} else {
				m.StepsLeft = a - 1
				D = Fn26283(m, k)
				b = m.M
				a = m.StepsLeft
				g = D&1073741823 + e + 1
			}
		}
		u = base.I64_extend_i32_u((g + 7) & -8)
		l = *(*int32)(unsafe.Add(b, uint32(c)+12))
		if l != 0 {
			d = l
			v = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				n = *(*int32)(unsafe.Add(b, uint32(d)+4))
				if n&131072 != 0 {
					f = 52
				} else {
					E = *(*int32)(unsafe.Add(b, uint32(d)+12))
					if E != 0 {
						f = 28
					} else {
						F = *(*int32)(unsafe.Add(b, uint32(d)+20))
						if F != 0 {
							o = 28
						} else {
							o = 12
						}
						f = o
					}
				}
				if n&2048 != 0 {
					h = f
				} else {
					p = *(*int32)(unsafe.Add(b, uint32(d)+8))
					if p == 0 {
						h = f
					} else {
						m.StepsLeft = a - 1
						G = Fn26283(m, p)
						b = m.M
						a = m.StepsLeft
						h = G&1073741823 + f + 1
					}
				}
				w = base.I64_extend_i32_u((h + 7) & -8)
				q = *(*int32)(unsafe.Add(b, uint32(d)+12))
				if q != 0 {
					m.StepsLeft = a - 1
					H = Fn14728(m, q)
					b = m.M
					a = m.StepsLeft
					x = H + w
				} else {
					x = w
				}
				y = x + v
				r = *(*int32)(unsafe.Add(b, uint32(d)+16))
				if r != 0 {
					d = r
					v = y
					continue
				}
				break
				break
			}
			z = y + u
		} else {
			z = u
		}
		A = z + t
		s = *(*int32)(unsafe.Add(b, uint32(c)+16))
		if s != 0 {
			c = s
			t = A
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return A
}
func Fn14784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, b, d, o, p, q, f, g int32
	var e, h, i, j, r int64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 168 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l != n {
		goto a
	}
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if b < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if o&96 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+b*12)+10)))
	if q&96 == 0 {
		goto b
	}
	e = -1
	h = int64(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if 63 < h {
		goto c
	}
	i = e<<(uint(h)%64) ^ e
d:
	j = i
e:
	r = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | r
a:
	return 0
b:
	f = 63
	if uint32(f) <= uint32(b) {
		goto f
	}
	g = b
g:
	j = int64(1) << (uint(base.I64_extend_i32_u(g)) % 64)
	goto e
c:
	i = e
	goto d
f:
	g = f
	goto g
}
func Fn14803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, l, e, n, g, o, p, c, h, f, q, r, s, t int32
	var u, v, i, w int32
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if j == 44 {
		goto d
	}
	g = l0
e:
	o = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if 0 < o {
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	d = l0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn14803(m, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if n == 44 {
		d = e
		goto g
	}
	g = e
	goto e
b:
	m.StepsLeft = a
	return
f:
	p = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	c = p
	h = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = c + 10
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if q&4 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	s = Fn14708(m, 0, r, g, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	v = u | 4
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(v)
c:
	i = h + 1
	w = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if i < w {
		c = c + 48
		h = i
		goto h
	}
	goto a
	goto a
}
func Fn14850(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, l, n, j, d, o, p, q, r, h, s, i, t int32
	var u, v, e int64
	var k float64
	_ = r
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&36 != 0 {
		goto d
	}
	if f&8 != 0 {
		goto e
	}
	g = 0
	if f&18 == g {
		h = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		h = g
		goto a
	}
	n = m.G0
	j = 16
	d = n - j
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	r = Fn14101(m, o, d+8, p, q)
	a = m.M
	b = m.StepsLeft
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + j
	e = v
b:
	if 40 < uint64(e) {
		goto f
	}
	h = base.I32_wrap_i64(e)
a:
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[131])))
	i = s
c:
	m.StepsLeft = b - 1
	Fn14055(m, l0, i, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	m.StepsLeft = b
	return
f:
	i = 0
	goto c
d:
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	e = u
	goto b
e:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_gt(base.F64_abs(k), float64(9.223372036854775e+18)) != 0 {
		i = 0
		goto c
	}
	e = base.I64_trunc_sat_f64_s(k)
	goto b
g:
	m.StepsLeft = b
	return
}
func Fn14896(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, d, k, l, n, o, p, q, r, s int32
	var t, u int32
	_, _ = p, r
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(e)+16)))
	if 0 <= f {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = i
d:
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14068(m, l0, c, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[132]))
	if k != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	g = Fn14078(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		c = g
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 75669648
	q = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = q - n
	r = 75669684
	s = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = s - 1
	goto f
}
func Fn15075(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, j, k, d, e, l, n, o, p int32
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn17004(m, 16, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn15074(m, c, h, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = d & 128
	if j != 0 {
		goto e
	}
	if d&16 == 0 {
		goto f
	}
c:
	if e != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l&-129 | e
	m.StepsLeft = a
	return c
f:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn17007(m, n, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, c, j, k, h, l, e, f, n, o, p, q, g int32
	d = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(d)
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if l3 == d {
		goto c
	}
	if l0 != 0 {
		goto d
	}
	e = c + 4
e:
	f = 0
	m.StepsLeft = a - 1
	n = Fn15103(m, e, l1, l2, l3, -1, f, f, c+8, f, l4, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	g = q
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8581369)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, 786690, h, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	e = l0
	goto e
f:
	m.StepsLeft = a - 1
	Fn15123(m, e, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = d
	goto b
}
func Fn15362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, c, d, l, n, o, f, p, g, h, q, r, s, t, u int32
	var i, v, w, j int32
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	if l3 != 0 {
		g = l3
		h = e
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn15281(m, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		g = d
		h = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8692891)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 3, 524291, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	j = e
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	q = Fn15361(m, l0, l1, l2, g, c+12)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if s != 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn15285(m, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		j = q
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8692891)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 3, 108, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15453(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, f, h, i, g, j, k, l, n, o, e int32
	_, _ = h, j
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	if b == 0 {
		e = d
		goto b
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+36))
	if f != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(c, uint32(b)+44))
	if g != 0 {
		goto f
	}
c:
	l = *(*int32)(unsafe.Add(c, uint32(b)+4))
	m.StepsLeft = a - 1
	Fn17007(m, l, 9104265, 0)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, b, 9104265, 0)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(c, uint32(l0)+20)) = 0
	e = 1
b:
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	h = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+48, b+52, b+60)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	j = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+48, b+52, b+60)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, h, j, k, l, n, o, p, q, d, r, s, t, g int32
	var u, v, w, f int32
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	h = Fn15114(m, l2, c+12, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h < 0 {
		f = e
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if k == 0 {
		f = e
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if l == 0 {
		goto c
	}
	d = l1
d:
	if d != 0 {
		goto e
	}
	g = e
f:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17007(m, u, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == l1 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	Fn16232(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	n = Fn16398(m, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn16254(m, l5, n, l6)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
	goto d
e:
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	s = Fn16252(m, r, h, l3, l4, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto f
}
func Fn15547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, g, h, i, e, j, k, l, c, n, o, p, q, r, s, f int32
	var t, d, u int32
	_ = n
	m.StepsLeft = a - 1
	b = Fn15512(m, l0, 0)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn15459(m, l1, b, l2)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	c = 0
	m.StepsLeft = a - 1
	n = Fn15231(m, b, 11, c, c)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn15513(m, l0, b)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8636868)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 103, f, f)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = c
b:
	m.StepsLeft = a - 1
	Fn15242(m, b)
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8636868)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 104, e, e)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	d = 0
	goto b
e:
	d = 1
	goto b
}
func Fn15558(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, e, f, g, h, n, o, p, d, q, r, s, t, u int32
	var i, j, v, w, x, y int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	e = l
f:
	if 0 < e {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn15244(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn17007(m, w, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, l0, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	e = -1
	goto f
g:
	f = e + 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f - 2
	h = 0
	if base.B2i32(c == h)|base.B2i32(g < h) != 0 {
		d = h
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	if n <= g {
		d = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	p = *(*int32)(unsafe.Add(b, uint32(o+g<<2)))
	d = p
b:
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn17007(m, q, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	Fn17007(m, s, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, d, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 1
	j = f - i
	if uint32(i) < uint32(j) {
		f = j
		goto i
	}
	goto h
a:
	m.StepsLeft = a
	return
}
func Fn15585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, c, g, k, f, l, n, o, h, p, q, i, r, d int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	if l0 == e {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn26266(m, l0, c+12, 10)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if l == 0 {
		goto c
	}
	if f != l0+l1 {
		d = e
		goto b
	}
c:
	if g < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	n = Fn15100(m, l2, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = 1
		goto b
	}
	h = 524301
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8827639)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, h, i, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	h = 187
	goto e
}
func Fn15760(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, j, e, k, l, f, n, o, p int32
	m.StepsLeft = a - 1
	c = Fn17004(m, 40, 9104265, 0)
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
	m.StepsLeft = a - 1
	d = Fn17702(m, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = 58532192
	f = *(*int32)(unsafe.Add(b, _consts[137]))
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	n = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn15761(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8757227)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 37, 524303, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return c
f:
	m.StepsLeft = a
	return c
}
func Fn15821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, q, r, i, s, e, t, u, v, j, w, k, l, d, x, n int32
	var f, b, y, g, o, p, z int32
	h = 0
	if l0 == h {
		goto e
	}
	if l2 != 0 {
		k = l2
		l = h
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn15281(m, 0)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if e != 0 {
		k = e
		l = e
		goto c
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8675712)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 524291, j, j)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8675712)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 786690, i, i)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	d = Fn15826(m, l0, k)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	n = 0
	if base.B2i32(l1 == 0)|base.B2i32(d <= n) == n {
		goto f
	}
	p = d
g:
	m.StepsLeft = a - 1
	Fn15285(m, l)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.StepsLeft = a
	return p
f:
	f = 0
	switch d - 713 {
	case 0:
		goto h
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		g = f
		goto d
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	case 10:
		b = 58546528
		goto a
	case 13:
		goto l
	case 14:
		goto m
	case 16:
		goto n
	case 17:
		goto o
	case 18:
		goto p
	case 19:
		goto q
	case 20:
		goto r
	case 21:
		goto s
	default:
	}
	switch d - 409 {
	case 0:
		goto t
	default:
		g = f
	case 6:
		goto u
	}
d:
	if g != 0 {
		goto v
	}
	o = f
w:
	p = o
	goto g
a:
	y = *(*int32)(unsafe.Add(c, uint32(b)))
	g = y
	goto d
j:
	b = 58546640
	goto a
i:
	b = 58546632
	goto a
u:
	b = 58546624
	goto a
h:
	b = 58546616
	goto a
t:
	b = 58546608
	goto a
r:
	b = 58546600
	goto a
p:
	b = 58546592
	goto a
n:
	b = 58546584
	goto a
l:
	b = 58546576
	goto a
k:
	b = 58546568
	goto a
s:
	b = 58546560
	goto a
q:
	b = 58546552
	goto a
o:
	b = 58546544
	goto a
m:
	b = 58546536
	goto a
v:
	o = d
	goto w
}
func Fn15852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, e, j, k, l, n, f, o, p, q, r, s, t, u int32
	var v, w, g, c int32
	if l3 != 0 {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	l = Fn15311(m, k, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	f = 0
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = 0
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	q = Fn15311(m, p, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = f
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(s)+12)) = 0
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	u = Fn15311(m, t, 58525292)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(w)+12)) = 0
	g = 1
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = g
	c = g
b:
	m.StepsLeft = a
	return c
c:
	d = l2
	goto d
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8508643)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 786690, e, e)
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
f:
	m.StepsLeft = a
	return 0
}
func Fn15920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, k, l, f, g, n, o, h, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if d == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == c {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8675643)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 101, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8675643)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 786689, e, e)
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
c:
	m.StepsLeft = a - 1
	q = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if base.B2i32(g == 0)|base.B2i32(f == g) != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn15922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, k, l, f, g, n, o, h, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if d == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == c {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8392460)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 101, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8392460)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 786689, e, e)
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
c:
	m.StepsLeft = a - 1
	q = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if base.B2i32(g == 0)|base.B2i32(f == g) != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn15925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, k, l, f, g, n, o, h, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+92))
	if d == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == c {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8435408)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 101, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8435408)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 786689, e, e)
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
c:
	m.StepsLeft = a - 1
	q = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if base.B2i32(g == 0)|base.B2i32(f == g) != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn15958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, l, n, o, p, q, d, r, s, t, u, f, g, h int32
	var v, w, x, i, c int32
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn15371(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn15306(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = 0
	m.StepsLeft = a - 1
	o = Fn15973(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = e
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	if q != 0 {
		goto d
	}
c:
	f = 1
	g = *(*int32)(unsafe.Add(b, uint32(l1)+84))
	if g == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn15310(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = h
	if h != 0 {
		c = f
		goto b
	}
e:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn15371(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = i
	c = i
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	d = Fn15370(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = d
	if d == 0 {
		c = e
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	m.StepsLeft = a - 1
	t = Fn15373(m, d, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn15968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, j, k, g, l, n, o, d, p, q, e, h, r, s, t int32
	var u, v, w, i, x int32
	c = 0
	if l3 != 0 {
		goto c
	}
	f = 1
d:
	if f != 0 {
		goto e
	}
	if l4 != 0 {
		e = l4
		h = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	d = Fn15281(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		e = d
		h = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn15285(m, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	f = base.B2i32(l2 == c) | (base.B2i32(l0 == c) | base.B2i32(l1 == c))
	goto d
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8627795)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 786690, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15285(m, 0)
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
	r = Fn15379(m, l1, l2, l3, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	i = c
g:
	m.StepsLeft = a - 1
	Fn15285(m, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
f:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l1, t, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = base.B2i32(v != 0)
	goto g
}
func Fn16053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, e, h, l, n, o, p, q, r, d, s, i, t, f int32
	var j, u, v, w, x int32
	g = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	e = c + 12
	h = c + 4
	if e != 0 {
		goto b
	}
c:
	if h != 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn15131(m, 0, e, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = t
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	v = Fn16052(m, u, j, f, 0, 1, l1, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15077(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return v
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = g
	j = g
	goto g
}
func Fn16280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	switch l1 {
	case 0:
		goto c
	default:
		i = -1
	case 8:
		goto d
	}
e:
	return i
a:
	i = 1
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(g)+500)) = h
	goto a
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f
	g = b
	h = f
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	d = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if e == 0 {
		goto a
	}
	if b+248 != e {
		goto h
	}
	g = c
	h = c + 248
	goto b
f:
	if b == d {
		*(*int32)(unsafe.Add(a, uint32(c)+496)) = c
		goto g
	}
	return 0
h:
	return 0
}
func Fn16341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, w, d, x, l, f, n, y, o, p, g, q, z, A int32
	var r, h, s, B, t, u, i, v, C, D, c int32
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == e {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+132))
	if k == 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	m.StepsLeft = a - 1
	d = m.T0[k].(func(*base.Module, int32, int32) int32)(m, w, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if d <= 0 {
		c = d
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto c
	}
	f = l1
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn26276(m, 8615427, n)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto g
	}
	o = f + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		f = o
		n = p
		goto f
	}
c:
	g = 0
h:
	if g == 0 {
		goto d
	}
	q = l0 + 88
	m.StepsLeft = a - 1
	z = Fn17066(m, g, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = -1
i:
	c = 0
a:
	m.StepsLeft = a
	return c
b:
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
	h = l1
	s = r
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn26276(m, 8615441, s)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto k
	}
	t = h + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		h = t
		s = u
		goto j
	}
e:
	i = 0
l:
	if i == 0 {
		c = d
		goto a
	}
	v = l0 + 92
	m.StepsLeft = a - 1
	C = Fn17066(m, i, v)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(v))) = -1
	goto i
g:
	g = f
	goto h
k:
	i = h
	goto l
}
func Fn16367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, h, i, f, j, k, l, n, g, o int32
	_ = h
	d = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l0
	m.StepsLeft = a - 1
	h = Fn16363(m, e+-40, d, l1, d, d, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	f = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if f != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	k = Fn16795(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17410(m, k, 9483, e+-52)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if g != 0 {
		goto e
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
	Fn17410(m, f, 9483, e+-52)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn17402(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, v, w, p, x, h, y, i, q, z, e, f, d, j, k, A int32
	var B, C, c, D, r, E, l, s, F, G, t, g, u, n int32
	o = 0
	if l0 == o {
		goto f
	}
	h = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if y == 0 {
		n = h
		goto b
	}
	i = 0
	if l0 == i {
		e = i
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q == 0 {
		e = i
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn17714(m, q)
	b = m.M
	a = m.StepsLeft
	e = z
c:
	if e == 0 {
		n = h
		goto b
	}
	f = h
	d = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = 0
	if base.B2i32(j == k)|base.B2i32(d < k) != 0 {
		c = k
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(j)))
	if A <= d {
		c = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(j)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+d<<2)))
	c = C
d:
	if c == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	r = D
i:
	if c == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = E
k:
	if l == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(r)+40))
	if s == 0 {
		g = f
		goto e
	}
	m.StepsLeft = a - 1
	F = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto l
	}
	t = 0
m:
	g = t
e:
	u = d + 1
	if e != u {
		f = g
		d = u
		goto g
	}
	n = g
b:
	m.StepsLeft = a
	return n
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8499531)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn16181(m, 59, 786690, p, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
h:
	r = 0
	goto i
j:
	l = 0
	goto k
l:
	t = f
	goto m
}
func Fn16464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, f, c, j, k, l, n, o, p, g, q, d int32
	if l2 == 0 {
		d = 1
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if h != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn17702(m, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = e
	if e != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return d
c:
	f = 0
	m.StepsLeft = a - 1
	c = Fn17003(m, 12, 9104265, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if c == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	k = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = k + 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	n = Fn17710(m, l, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		d = 1
		goto a
	}
	m.StepsLeft = a - 1
	Fn16474(m, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		d = g
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn16523(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, k, b, l, f, g, h, i, n, o, p, q, r, s, e int32
	var j int64
	d = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == d {
		e = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8674727
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h == f {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	q = m.T0[h].(func(*base.Module, int32, int32) int32)(m, p, b)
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
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = s
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
c:
	i = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if i == 0 {
		e = d
		goto a
	}
	m.StepsLeft = c - 1
	n = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto d
	}
	e = d
	goto a
b:
	m.StepsLeft = c
	return 0
}
func Fn16536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, o, e, p, f, q, g, r, s, t, h, u, v, w int32
	var x, y, i, z, j, A, B, C, k, d int32
	_, _ = s, x
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = a - 1
	n = Fn16977(m, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = 0
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn17255(m, l1, 2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	if e != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn16816(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn16815(m, f, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	j = g
d:
	m.StepsLeft = a - 1
	A = Fn16814(m, f, j, 9570, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if A != 0 {
		goto e
	}
	k = 0
f:
	d = k
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	s = Fn16183(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	u = Fn16360(m, l0, l1, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16335(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn16184(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn16815(m, f, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i == 0 {
		d = h
		goto b
	}
	j = i
	goto d
e:
	k = C
	goto f
}
func Fn16539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, o, e, p, f, q, g, r, s, t, h, u, v, w int32
	var x, y, i, z, j, A, B, C, k, d int32
	_, _ = s, x
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = a - 1
	n = Fn16977(m, 8)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = 0
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn17255(m, l1, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	if e != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn16816(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn16815(m, f, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	j = g
d:
	m.StepsLeft = a - 1
	A = Fn16814(m, f, j, 9571, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if A != 0 {
		goto e
	}
	k = 0
f:
	d = k
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	s = Fn16183(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	u = Fn16254(m, l0, l1, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16232(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn16184(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn16815(m, f, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i == 0 {
		d = h
		goto b
	}
	j = i
	goto d
e:
	k = C
	goto f
}
func Fn16580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, i, j, k, l, n, o, h, p, q, r, s, d, e, t int32
	var u, v, w, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	g = Fn16638(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if g != 116 {
		goto c
	}
	m.StepsLeft = a - 1
	q = Fn16634(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(q)+8))
	d = s
d:
	e = 0
	if d == e {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	u = *(*int32)(unsafe.Add(b, uint32(t)+4))
	if u != 2 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = d
	m.StepsLeft = a - 1
	v = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	if g == 28 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8572476)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 224, h, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	j = Fn16637(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(j)+8))
	d = l
	goto d
}
func Fn16588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, u, v, w, x, y, e, z, A, i, j, k, l int32
	var B, n, f, g, C, D, E, o, p, h, q, F, G, H, I, c int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	t = Fn16638(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 6 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	i = Fn17714(m, A)
	b = m.M
	a = m.StepsLeft
	j = 0
	if j < i {
		goto e
	}
	k = j
f:
	if k != 0 {
		goto g
	}
h:
	c = 0
b:
	m.G0 = d + 48
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	w = Fn16638(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 912 {
		c = 0
		goto b
	}
	goto d
i:
	h = 0
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q == h {
		c = h
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	if G != 2 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = q
	m.StepsLeft = a - 1
	H = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
e:
	k = i
	goto f
g:
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	n = Fn17714(m, B)
	b = m.M
	a = m.StepsLeft
	if n <= l {
		goto j
	}
	f = d
	g = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	D = Fn17715(m, C, g)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	o = g + 1
	if n != o {
		f = f + 4
		g = o
		goto k
	}
	p = 1
l:
	if p != 0 {
		goto i
	}
	goto h
j:
	p = 0
	goto l
}
func Fn16589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, u, v, w, x, y, e, z, A, i, j, k, l int32
	var B, n, f, g, C, D, E, o, p, h, q, F, G, H, I, c int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	t = Fn16638(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 6 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	i = Fn17714(m, A)
	b = m.M
	a = m.StepsLeft
	j = 0
	if j < i {
		goto e
	}
	k = j
f:
	if 2 <= uint32(k) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = d + 48
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	w = Fn16638(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 912 {
		c = 0
		goto b
	}
	goto d
i:
	h = 0
	q = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if q == h {
		c = h
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	if G != 2 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = q
	m.StepsLeft = a - 1
	H = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
e:
	k = i
	goto f
g:
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	n = Fn17714(m, B)
	b = m.M
	a = m.StepsLeft
	if n <= l {
		goto j
	}
	f = d
	g = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	D = Fn17715(m, C, g)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	o = g + 1
	if n != o {
		f = f + 4
		g = o
		goto k
	}
	p = 1
l:
	if p != 0 {
		goto i
	}
	goto h
j:
	p = 0
	goto l
}
func Fn16590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, u, v, w, x, y, e, z, A, i, j, k, l int32
	var B, n, f, g, C, D, E, o, p, h, q, F, G, H, I, c int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	t = Fn16638(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 6 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	i = Fn17714(m, A)
	b = m.M
	a = m.StepsLeft
	j = 0
	if j < i {
		goto e
	}
	k = j
f:
	if 3 <= uint32(k) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = d + 48
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	w = Fn16638(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 912 {
		c = 0
		goto b
	}
	goto d
i:
	h = 0
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if q == h {
		c = h
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	if G != 2 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = q
	m.StepsLeft = a - 1
	H = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
e:
	k = i
	goto f
g:
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	n = Fn17714(m, B)
	b = m.M
	a = m.StepsLeft
	if n <= l {
		goto j
	}
	f = d
	g = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	D = Fn17715(m, C, g)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	o = g + 1
	if n != o {
		f = f + 4
		g = o
		goto k
	}
	p = 1
l:
	if p != 0 {
		goto i
	}
	goto h
j:
	p = 0
	goto l
}
func Fn16591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, u, v, w, x, y, e, z, A, i, j, k, l int32
	var B, n, f, g, C, D, E, o, p, h, q, F, G, H, I, c int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	t = Fn16638(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 6 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	i = Fn17714(m, A)
	b = m.M
	a = m.StepsLeft
	j = 0
	if j < i {
		goto e
	}
	k = j
f:
	if 4 <= uint32(k) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = d + 48
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	w = Fn16638(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 912 {
		c = 0
		goto b
	}
	goto d
i:
	h = 0
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if q == h {
		c = h
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	if G != 2 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = q
	m.StepsLeft = a - 1
	H = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
e:
	k = i
	goto f
g:
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	n = Fn17714(m, B)
	b = m.M
	a = m.StepsLeft
	if n <= l {
		goto j
	}
	f = d
	g = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	D = Fn17715(m, C, g)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	o = g + 1
	if n != o {
		f = f + 4
		g = o
		goto k
	}
	p = 1
l:
	if p != 0 {
		goto i
	}
	goto h
j:
	p = 0
	goto l
}
func Fn16592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, u, v, w, x, y, e, z, A, i, j, k, l int32
	var B, n, f, g, C, D, E, o, p, h, q, F, G, H, I, c int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	t = Fn16638(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 6 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	i = Fn17714(m, A)
	b = m.M
	a = m.StepsLeft
	j = 0
	if j < i {
		goto e
	}
	k = j
f:
	if 5 <= uint32(k) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = d + 48
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	w = Fn16638(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 912 {
		c = 0
		goto b
	}
	goto d
i:
	h = 0
	q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if q == h {
		c = h
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	if G != 2 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = q
	m.StepsLeft = a - 1
	H = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
e:
	k = i
	goto f
g:
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	n = Fn17714(m, B)
	b = m.M
	a = m.StepsLeft
	if n <= l {
		goto j
	}
	f = d
	g = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	D = Fn17715(m, C, g)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	o = g + 1
	if n != o {
		f = f + 4
		g = o
		goto k
	}
	p = 1
l:
	if p != 0 {
		goto i
	}
	goto h
j:
	p = 0
	goto l
}
func Fn16593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, u, v, w, x, y, e, z, A, i, j, k, l int32
	var B, n, f, g, C, D, E, o, p, h, q, F, G, H, I, c int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	t = Fn16638(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 6 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	i = Fn17714(m, A)
	b = m.M
	a = m.StepsLeft
	j = 0
	if j < i {
		goto e
	}
	k = j
f:
	if 6 <= uint32(k) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = d + 48
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	w = Fn16638(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 912 {
		c = 0
		goto b
	}
	goto d
i:
	h = 0
	q = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if q == h {
		c = h
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	if G != 2 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = q
	m.StepsLeft = a - 1
	H = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
e:
	k = i
	goto f
g:
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	n = Fn17714(m, B)
	b = m.M
	a = m.StepsLeft
	if n <= l {
		goto j
	}
	f = d
	g = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	D = Fn17715(m, C, g)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	o = g + 1
	if n != o {
		f = f + 4
		g = o
		goto k
	}
	p = 1
l:
	if p != 0 {
		goto i
	}
	goto h
j:
	p = 0
	goto l
}
func Fn16594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, u, v, w, x, y, e, z, A, i, j, k, l int32
	var B, n, f, g, C, D, E, o, p, h, q, F, G, H, I, c int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	t = Fn16638(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 6 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	i = Fn17714(m, A)
	b = m.M
	a = m.StepsLeft
	j = 0
	if j < i {
		goto e
	}
	k = j
f:
	if 7 <= uint32(k) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = d + 48
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	w = Fn16638(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 912 {
		c = 0
		goto b
	}
	goto d
i:
	h = 0
	q = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if q == h {
		c = h
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	if G != 2 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = q
	m.StepsLeft = a - 1
	H = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
e:
	k = i
	goto f
g:
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	n = Fn17714(m, B)
	b = m.M
	a = m.StepsLeft
	if n <= l {
		goto j
	}
	f = d
	g = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	D = Fn17715(m, C, g)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	o = g + 1
	if n != o {
		f = f + 4
		g = o
		goto k
	}
	p = 1
l:
	if p != 0 {
		goto i
	}
	goto h
j:
	p = 0
	goto l
}
func Fn16595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, u, v, w, x, y, e, z, A, i, j, k, l int32
	var B, n, f, g, C, D, E, o, p, h, q, F, G, H, I, c int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	t = Fn16638(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 6 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn16552(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	i = Fn17714(m, A)
	b = m.M
	a = m.StepsLeft
	j = 0
	if j < i {
		goto e
	}
	k = j
f:
	if 8 <= uint32(k) {
		goto g
	}
h:
	c = 0
b:
	m.G0 = d + 48
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	w = Fn16638(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 912 {
		c = 0
		goto b
	}
	goto d
i:
	h = 0
	q = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if q == h {
		c = h
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	G = *(*int32)(unsafe.Add(b, uint32(F)+4))
	if G != 2 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = q
	m.StepsLeft = a - 1
	H = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
e:
	k = i
	goto f
g:
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	n = Fn17714(m, B)
	b = m.M
	a = m.StepsLeft
	if n <= l {
		goto j
	}
	f = d
	g = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	D = Fn17715(m, C, g)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(f))) = E
	o = g + 1
	if n != o {
		f = f + 4
		g = o
		goto k
	}
	p = 1
l:
	if p != 0 {
		goto i
	}
	goto h
j:
	p = 0
	goto l
}
func Fn16621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, e, o, f, p, d, q, g, r, s, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	j = Fn16478(m, l1, 9630, c+8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, e, 8452137)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 786691, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = e
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d != 0 {
		goto f
	}
	g = -1
g:
	m.StepsLeft = a - 1
	r = Fn16620(m, l0, 0, d, g, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		h = r
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l == 0 {
		goto e
	}
	goto c
f:
	m.StepsLeft = a - 1
	q = Fn26283(m, d)
	b = m.M
	a = m.StepsLeft
	g = q
	goto g
}
func Fn16625(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, e, l, n, o, p int32
	m.StepsLeft = a - 1
	c = Fn17004(m, 88, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 1
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	d = Fn17180(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 1
	m.StepsLeft = a - 1
	h = Fn16834(m, 17, c, c+48)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		m.StepsLeft = a
		return c
	}
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8418178)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 524303, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn17182(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, e, l, n, o, f, p, q, g, r, h, s, t, i, u int32
	var v, j, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	l = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	f = Fn16623(m, l, n, c+12, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = *(*int32)(unsafe.Add(b, uint32(t)+96))
	if i != 0 {
		goto e
	}
	j = 1
f:
	d = j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	d = -1
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, g, 8641363)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 134, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = g
	goto b
e:
	m.StepsLeft = a - 1
	u = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = u
	goto f
}
func Fn16701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, k, l, n, g, o, c, p, q, r, s, h, t, u int32
	var v, w, x, i, y, z, d int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	if k != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8616356)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 139, g, g)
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
	c = Fn15872(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto c
	}
	m.StepsLeft = a - 1
	q = Fn16631(m, l1, 408, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if h != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	w = Fn15888(m, c, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
f:
	if i == 0 {
		d = e
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn15877(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
c:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn15874(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	t = Fn16618(m, l1, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = t
	goto f
}
func Fn16774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, e, f, g, j, k int32
	m.StepsLeft = a - 1
	c = Fn17004(m, 60, 9104265, 0)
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
	m.StepsLeft = a - 1
	d = Fn17004(m, 64, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto d
	}
	g = 0
	m.StepsLeft = a - 1
	Fn17007(m, g, 9104265, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 256
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = 2199023255560
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = 68719476744
	if l1 != 0 {
		goto e
	}
	e = 8292
f:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if l0 != 0 {
		goto g
	}
	f = 9677
h:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a
	return c
e:
	e = l1
	goto f
g:
	f = l0
	goto h
}
func Fn16776(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, e, k, l, f, n, r, s, t, c, g, o, p int32
	var q, u, v int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	p = h
e:
	q = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+52)) = q
	m.StepsLeft = a - 1
	Fn17007(m, p, 9104265, q)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, l0, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
d:
	d = h
	j = i
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = e << 2
	l = *(*int32)(unsafe.Add(b, uint32(d+k)))
	if l != 0 {
		goto g
	}
	c = d
	g = j
h:
	*(*int32)(unsafe.Add(b, uint32(c+k))) = 0
	o = e + 1
	if uint32(o) < uint32(g) {
		d = c
		j = g
		e = o
		goto f
	}
	p = c
	goto e
g:
	f = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	Fn17007(m, f, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = t
	g = s
	goto h
a:
	m.StepsLeft = a
	return
}
func Fn16869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, h, E, F, d, l, w, n, x, G, y, e, z, af, ag, H int32
	var I, ah, ai, c, J, o, A, B, K, p, L, f, i, q, N, O int32
	var P, Q, aj, ak, R, r, S, T, C, D, U, s, V, g, j, t int32
	var W, X, Y, Z, al, aa, am, u, ab, ac, k, an, ao, v, ad int32
	ae = m.G0
	h = ae - 16
	m.G0 = h
	if l3 != 0 {
		goto c
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
c:
	E = 1073741824
	if uint32(E) <= uint32(l3) {
		goto e
	}
	F = l3
f:
	d = l0 + 32
	w = l1
	x = l2
	y = l3
	z = F
	l = w
	n = x
	G = y
	e = z
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	af = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = af
	H = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	I = h + 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = m.G0
	c = ai - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J < 0 {
		goto h
	}
	o = J & 7
	if ah != 0 {
		goto i
	}
	if e == 0 {
		k = o
		goto a
	}
	C = n
	D = l
	U = e
	s = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto k
	}
l:
	Z = d + s
	al = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aa)
	am = aa ^ al
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(am)
	u = 1
	ab = (s + u) & 7
	ac = U - u
	if ac != 0 {
		C = C + u
		D = D + u
		U = ac
		s = ab
		goto j
	}
	k = ab
a:
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	m.G0 = c + 16
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn16394(m, l0, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	v = G - e
	if uint32(v) < uint32(e) {
		goto m
	}
	ad = e
n:
	if v != 0 {
		w = l + e
		x = n + e
		y = v
		z = ad
		l = w
		n = x
		G = y
		e = z
		goto g
	}
	goto d
e:
	F = E
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	k = -1
	goto a
i:
	if e == 0 {
		k = o
		goto a
	}
	A = n
	B = l
	K = e
	p = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto p
	}
q:
	Q = d + p
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	R = aj ^ ak
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	r = 1
	S = (p + r) & 7
	T = K - r
	if T != 0 {
		A = A + r
		B = B + r
		K = T
		p = S
		goto o
	}
	k = S
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 16711935
	i = 8
	q = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(L&f, i) | base.I32_rotr(L, q)&f
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(N&f, i) | base.I32_rotr(N, q)&f
	m.StepsLeft = b - 1
	Fn16863(m, c+i, H)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(O&f, i) | base.I32_rotr(O, q)&f
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(P&f, i) | base.I32_rotr(P, q)&f
	goto q
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 16711935
	j = 8
	t = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(V&g, j) | base.I32_rotr(V, t)&g
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(W&g, j) | base.I32_rotr(W, t)&g
	m.StepsLeft = b - 1
	Fn16863(m, c+j, H)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(X&g, j) | base.I32_rotr(X, t)&g
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Y&g, j) | base.I32_rotr(Y, t)&g
	goto l
m:
	ad = v
	goto n
}
func Fn16874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var q, d, l, n, f, g, h, i, o, j, b, k, r, s, t, u int32
	var v, w, x, e, p int32
	q = m.G0
	d = q - 16
	m.G0 = d
	if l3 != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
b:
	l = 1073741824
	if uint32(l) <= uint32(l3) {
		goto d
	}
	n = l3
e:
	g = l1
	i = l2
	j = l3
	k = n
	f = g
	h = i
	o = j
	b = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn16393(m, l0)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = r
	t = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	u = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17652(m, h, f, b, t, l0+32, d+12, u)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn16394(m, l0, w)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = o - b
	if uint32(e) < uint32(b) {
		goto g
	}
	p = b
h:
	if e != 0 {
		g = f + b
		i = h + b
		j = e
		k = p
		f = g
		h = i
		o = j
		b = k
		goto f
	}
	goto c
d:
	n = l
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	p = e
	goto h
}
func Fn16884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, c, n, o, h, i, j, k, l, g, p, q int32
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
			n = *(*int32)(unsafe.Add(b, uint32(l0)+100))
			o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			m.StepsLeft = a - 1
			Fn17480(m, e, d, c, n+4, l0+32, o)
			b = m.M
			a = m.StepsLeft
			h = d + c
			i = e + c
			j = f - c
			if f < c {
				d = h
				e = i
				f = j
				continue
			}
			break
			break
		}
		k = h
		l = i
		g = j
	} else {
		k = l1
		l = l2
		g = l3
	}
	if g != 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)+100))
		q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		m.StepsLeft = a - 1
		Fn17480(m, l, k, g, p+4, l0+32, q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn16888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, f, y, z, e, g, q, h, r, A, s, c, t, Q, R, S int32
	var B, C, T, U, d, V, i, u, v, D, j, E, W, X, F, k int32
	var G, H, w, x, I, l, J, Y, K, Z, n, L, N, o, aa, ab int32
	var p, O int32
	var ac, ad, ae, af int64
	P = m.G0
	f = P - 16
	m.G0 = f
	if l3 != 0 {
		goto c
	}
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
c:
	y = 1073741824
	if uint32(y) <= uint32(l3) {
		goto e
	}
	z = l3
f:
	e = l0 + 32
	q = l1
	r = l2
	s = l3
	t = z
	g = q
	h = r
	A = s
	c = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Q = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	B = S + 4
	C = f + 12
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	i = V & 7
	if T != 0 {
		goto h
	}
	if c == 0 {
		o = i
		goto a
	}
	w = h
	x = g
	I = c
	l = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto j
	}
k:
	J = e + l
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	Z = K ^ Y
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Z)
	n = 1
	L = (l + n) & 7
	N = I - n
	if N != 0 {
		w = w + n
		x = x + n
		I = N
		l = L
		goto i
	}
	o = L
a:
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	m.G0 = d + 16
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn16394(m, l0, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	p = A - c
	if uint32(p) < uint32(c) {
		goto l
	}
	O = c
m:
	if p != 0 {
		q = g + c
		r = h + c
		s = p
		t = O
		g = q
		h = r
		A = s
		c = t
		goto g
	}
	goto d
e:
	z = y
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	if c == 0 {
		o = i
		goto a
	}
	u = h
	v = g
	D = c
	j = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto o
	}
p:
	E = e + j
	W = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	F = W ^ X
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	k = 1
	G = (j + k) & 7
	H = D - k
	if H != 0 {
		u = u + k
		v = v + k
		D = H
		j = G
		goto n
	}
	o = G
	goto a
o:
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	m.StepsLeft = b - 1
	Fn17481(m, d+8, B)
	a = m.M
	b = m.StepsLeft
	ad = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ad
	goto p
j:
	ae = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ae
	m.StepsLeft = b - 1
	Fn17481(m, d+8, B)
	a = m.M
	b = m.StepsLeft
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	goto k
l:
	O = p
	goto m
}
func Fn16900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h, E, F, d, k, w, l, x, G, y, e, z, ae, af, H int32
	var I, ag, ah, c, ai, n, A, B, J, o, K, f, i, p, L, N int32
	var O, P, aj, ak, Q, q, R, S, C, D, T, r, U, g, j, s int32
	var V, W, X, Y, al, Z, am, t, aa, ab, u, an, ao, v, ac int32
	ad = m.G0
	h = ad - 16
	m.G0 = h
	if l3 != 0 {
		goto c
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
c:
	E = 1073741824
	if uint32(E) <= uint32(l3) {
		goto e
	}
	F = l3
f:
	d = l0 + 32
	w = l1
	x = l2
	y = l3
	z = F
	k = w
	l = x
	G = y
	e = z
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ae = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	H = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	I = h + 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	n = ai & 7
	if ag != 0 {
		goto h
	}
	if e == 0 {
		u = n
		goto a
	}
	C = l
	D = k
	T = e
	r = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto j
	}
k:
	Y = d + r
	al = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	am = Z ^ al
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(am)
	t = 1
	aa = (r + t) & 7
	ab = T - t
	if ab != 0 {
		C = C + t
		D = D + t
		T = ab
		r = aa
		goto i
	}
	u = aa
a:
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	m.G0 = c + 16
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn16394(m, l0, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	v = G - e
	if uint32(v) < uint32(e) {
		goto l
	}
	ac = e
m:
	if v != 0 {
		w = k + e
		x = l + e
		y = v
		z = ac
		k = w
		l = x
		G = y
		e = z
		goto g
	}
	goto d
e:
	F = E
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	if e == 0 {
		u = n
		goto a
	}
	A = l
	B = k
	J = e
	o = n
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto o
	}
p:
	P = d + o
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Q = aj ^ ak
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	q = 1
	R = (o + q) & 7
	S = J - q
	if S != 0 {
		A = A + q
		B = B + q
		J = S
		o = R
		goto n
	}
	u = R
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 16711935
	i = 8
	p = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(K&f, i) | base.I32_rotr(K, p)&f
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(L&f, i) | base.I32_rotr(L, p)&f
	m.StepsLeft = b - 1
	Fn16891(m, c+i, H)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(N&f, i) | base.I32_rotr(N, p)&f
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, p)&f
	goto p
j:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 16711935
	j = 8
	s = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(U&g, j) | base.I32_rotr(U, s)&g
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(V&g, j) | base.I32_rotr(V, s)&g
	m.StepsLeft = b - 1
	Fn16891(m, c+j, H)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(W&g, j) | base.I32_rotr(W, s)&g
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, s)&g
	goto k
l:
	ac = v
	goto m
}
func Fn16912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, h, E, F, d, k, w, l, x, G, y, e, z, ae, af, H int32
	var I, ag, ah, c, ai, n, A, B, J, o, K, f, i, p, L, N int32
	var O, P, aj, ak, Q, q, R, S, C, D, T, r, U, g, j, s int32
	var V, W, X, Y, al, Z, am, t, aa, ab, u, an, ao, v, ac int32
	ad = m.G0
	h = ad - 16
	m.G0 = h
	if l3 != 0 {
		goto c
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
c:
	E = 1073741824
	if uint32(E) <= uint32(l3) {
		goto e
	}
	F = l3
f:
	d = l0 + 32
	w = l1
	x = l2
	y = l3
	z = F
	k = w
	l = x
	G = y
	e = z
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ae = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	H = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	I = h + 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	n = ai & 7
	if ag != 0 {
		goto h
	}
	if e == 0 {
		u = n
		goto a
	}
	C = l
	D = k
	T = e
	r = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto j
	}
k:
	Y = d + r
	al = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	am = Z ^ al
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(am)
	t = 1
	aa = (r + t) & 7
	ab = T - t
	if ab != 0 {
		C = C + t
		D = D + t
		T = ab
		r = aa
		goto i
	}
	u = aa
a:
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	m.G0 = c + 16
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn16394(m, l0, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	v = G - e
	if uint32(v) < uint32(e) {
		goto l
	}
	ac = e
m:
	if v != 0 {
		w = k + e
		x = l + e
		y = v
		z = ac
		k = w
		l = x
		G = y
		e = z
		goto g
	}
	goto d
e:
	F = E
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	if e == 0 {
		u = n
		goto a
	}
	A = l
	B = k
	J = e
	o = n
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto o
	}
p:
	P = d + o
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Q = aj ^ ak
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	q = 1
	R = (o + q) & 7
	S = J - q
	if S != 0 {
		A = A + q
		B = B + q
		J = S
		o = R
		goto n
	}
	u = R
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 16711935
	i = 8
	p = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(K&f, i) | base.I32_rotr(K, p)&f
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(L&f, i) | base.I32_rotr(L, p)&f
	m.StepsLeft = b - 1
	Fn16904(m, c+i, H)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(N&f, i) | base.I32_rotr(N, p)&f
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, p)&f
	goto p
j:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 16711935
	j = 8
	s = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(U&g, j) | base.I32_rotr(U, s)&g
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(V&g, j) | base.I32_rotr(V, s)&g
	m.StepsLeft = b - 1
	Fn16904(m, c+j, H)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(W&g, j) | base.I32_rotr(W, s)&g
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, s)&g
	goto k
l:
	ac = v
	goto m
}
func Fn16924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var q, d, l, n, f, g, h, i, o, j, b, k, r, s, t, u int32
	var v, w, x, e, p int32
	q = m.G0
	d = q - 16
	m.G0 = d
	if l3 != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
b:
	l = 1073741824
	if uint32(l) <= uint32(l3) {
		goto d
	}
	n = l3
e:
	g = l1
	i = l2
	j = l3
	k = n
	f = g
	h = i
	o = j
	b = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	r = Fn16393(m, l0)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = r
	t = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	u = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17221(m, h, f, b, t, l0+32, u, 9752)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn16394(m, l0, w)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = o - b
	if uint32(e) < uint32(b) {
		goto g
	}
	p = b
h:
	if e != 0 {
		g = f + b
		i = h + b
		j = e
		k = p
		f = g
		h = i
		o = j
		b = k
		goto f
	}
	goto c
d:
	n = l
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	p = e
	goto h
}
func Fn16937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var b, c9, da, x, aS, db, E, dc, F, aj, dd, de, G, y, df, dg int32
	var ak, dh, di, z, dj, dk, al, dl, dm, A, dn, do, am, dp, dq, B int32
	var aT, H, aU, aV, an, aW, ao, aX, aY, aZ, I, a0, a1, a2, a3, a4 int32
	var ap, a5, aq, ar, a6, J, l, e, dr, n, o, ds, p, dt, q, du int32
	var a7, K, dv, dw, dx, dy, a8, a9, L, dz, dA, dB, dC, ba, N, bb int32
	var O, dD, dE, dF, dG, bc, bd, P, dH, dI, dJ, dK, be, Q, dL, dM int32
	var dN, dO, bf, bg, v, R, dP, dQ, dR, dS, bh, w, S, dT, dU, dV int32
	var dW, bi, C, D, c, bj, d, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, r, bN, s, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, as, b1, b2, b3, b4, at, T, b5, b6, b7, b8, au int32
	var U, b9, ca, av, cb, cc, aw, cd, V, W, k, dX, X, f, dY, Y int32
	var dZ, Z, d0, ce, ax, cf, aa, d1, d2, d3, d4, cg, ay, ab, az, ch int32
	var ac, ci, g, cj, ck, cl, cm, ad, d5, d6, d7, d8, cn, ae, d9, ea int32
	var eb, ec, co, aA, aB, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var t, u, h, cA, i, cB, cC, cD, aC, cE, cF, cG, aD, cH, cI, cJ int32
	var aE, cK, cL, aF, cM, cN, cO, cP, cQ, cR, cS, cT, cU, aG, cV, aH int32
	var cW, aI, cX, aJ, aK, af, aL, ag, aM, ah, aN, ai, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, aO, ed, ee, c7, ef, c8, eg, aP, eh, aQ, aR int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = j - 1
	c9 = Fn16395(m, l0)
	a = m.M
	j = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	x = c9 << 3
	aS = 0
	if base.B2i32(l1 == aS)|base.B2i32(b == aS) != 0 {
		aO = -1
		goto b
	}
	if base.B2i32(x == 128)|base.B2i32(x == 256) == 0 {
		goto c
	}
d:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	E = 16
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	F = 24
	aj = db<<(uint(E)%32) | dc<<(uint(F)%32)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	G = 8
	y = aj | (dd | de<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ak = df<<(uint(E)%32) | dg<<(uint(F)%32)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	z = ak | (dh | di<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	al = dj<<(uint(E)%32) | dk<<(uint(F)%32)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	A = al | (dl | dm<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	am = dn<<(uint(E)%32) | do<<(uint(F)%32)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	B = am | (dp | dq<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	if x != 128 {
		goto e
	}
	a5 = A
	aq = y
	ar = z
	a6 = B
f:
	J = aq ^ -1600231809
	l = 6
	e = 1020
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(l)%32))&e)+uint32(_consts[138])))
	n = 255
	o = 2
	ds = *(*int32)(unsafe.Add(a, uint32(J&n<<(uint(o)%32))+uint32(_consts[139])))
	p = 14
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(p)%32))&e)+uint32(_consts[140])))
	q = 22
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(q)%32))&e)+uint32(_consts[141])))
	a7 = dr ^ ds ^ dt ^ du
	K = ar ^ 1003262091
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(l)%32))&e)+uint32(_consts[139])))
	dw = *(*int32)(unsafe.Add(a, uint32(K&n<<(uint(o)%32))+uint32(_consts[141])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(p)%32))&e)+uint32(_consts[138])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(q)%32))&e)+uint32(_consts[140])))
	a8 = a7 ^ (dv ^ dw ^ dx ^ dy)
	a9 = a5 ^ a8
	L = a9 ^ -1233459112
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(l)%32))&e)+uint32(_consts[138])))
	dA = *(*int32)(unsafe.Add(a, uint32(L&n<<(uint(o)%32))+uint32(_consts[139])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(p)%32))&e)+uint32(_consts[140])))
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(q)%32))&e)+uint32(_consts[141])))
	ba = dz ^ dA ^ dB ^ dC
	N = 24
	bb = base.I32_rotl(a7, N) ^ a6 ^ a8
	O = bb ^ 1286239154
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(l)%32))&e)+uint32(_consts[139])))
	dE = *(*int32)(unsafe.Add(a, uint32(O&n<<(uint(o)%32))+uint32(_consts[141])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(p)%32))&e)+uint32(_consts[138])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(q)%32))&e)+uint32(_consts[140])))
	bc = ba ^ (dD ^ dE ^ dF ^ dG)
	bd = ar ^ (z ^ base.I32_rotl(ba, N)) ^ bc
	P = bd ^ -380665154
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(l)%32))&e)+uint32(_consts[139])))
	dI = *(*int32)(unsafe.Add(a, uint32(P&n<<(uint(o)%32))+uint32(_consts[141])))
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(p)%32))&e)+uint32(_consts[138])))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(q)%32))&e)+uint32(_consts[140])))
	be = aq ^ y ^ bc
	Q = be ^ -957401297
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(l)%32))&e)+uint32(_consts[138])))
	dM = *(*int32)(unsafe.Add(a, uint32(Q&n<<(uint(o)%32))+uint32(_consts[139])))
	dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(p)%32))&e)+uint32(_consts[140])))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(q)%32))&e)+uint32(_consts[141])))
	bf = dL ^ dM ^ dN ^ dO
	bg = dH ^ dI ^ dJ ^ dK ^ bf
	v = a9 ^ A ^ bg
	R = v ^ 1426019237
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(l)%32))&e)+uint32(_consts[138])))
	dQ = *(*int32)(unsafe.Add(a, uint32(R&n<<(uint(o)%32))+uint32(_consts[139])))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(p)%32))&e)+uint32(_consts[140])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(q)%32))&e)+uint32(_consts[141])))
	bh = dP ^ dQ ^ dR ^ dS
	w = B ^ base.I32_rotl(bf, N) ^ bb ^ bg
	S = w ^ -237801700
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(l)%32))&e)+uint32(_consts[139])))
	dU = *(*int32)(unsafe.Add(a, uint32(S&n<<(uint(o)%32))+uint32(_consts[141])))
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(p)%32))&e)+uint32(_consts[138])))
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(q)%32))&e)+uint32(_consts[140])))
	bi = bh ^ (dT ^ dU ^ dV ^ dW)
	C = base.I32_rotl(bh, N) ^ bd ^ bi
	D = bi ^ be
	if x == 128 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cd = aw ^ D
	V = cd ^ 283453434
	W = 6
	k = 1020
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(W)%32))&k)+uint32(_consts[138])))
	X = 255
	f = 2
	dY = *(*int32)(unsafe.Add(a, uint32(V&X<<(uint(f)%32))+uint32(_consts[139])))
	Y = 14
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Y)%32))&k)+uint32(_consts[140])))
	Z = 22
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Z)%32))&k)+uint32(_consts[141])))
	ce = dX ^ dY ^ dZ ^ d0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cf = ax ^ C
	aa = cf ^ -563598051
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&k)+uint32(_consts[139])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aa&X<<(uint(f)%32))+uint32(_consts[141])))
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Y)%32))&k)+uint32(_consts[138])))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&k)+uint32(_consts[140])))
	cg = ce ^ (d1 ^ d2 ^ d3 ^ d4)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = cg ^ (ay ^ v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ch = 24
	ac = cg ^ (az ^ (w ^ base.I32_rotl(ce, ch)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ci = int32(uint32(ac) >> (uint(f) % 32))
	g = 30
	cj = ci | ab<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = int32(uint32(cj) >> (uint(f) % 32))
	cl = int32(uint32(ab) >> (uint(f) % 32))
	cm = ck | cl<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cm
	ad = ab ^ -1336506174
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(W)%32))&k)+uint32(_consts[138])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ad&X<<(uint(f)%32))+uint32(_consts[139])))
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Y)%32))&k)+uint32(_consts[140])))
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Z)%32))&k)+uint32(_consts[141])))
	cn = d5 ^ d6 ^ d7 ^ d8
	ae = ac ^ -1276722691
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(W)%32))&k)+uint32(_consts[139])))
	ea = *(*int32)(unsafe.Add(a, uint32(ae&X<<(uint(f)%32))+uint32(_consts[141])))
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Y)%32))&k)+uint32(_consts[138])))
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Z)%32))&k)+uint32(_consts[140])))
	co = cn ^ (d9 ^ ea ^ eb ^ ec)
	aA = cf ^ base.I32_rotl(cn, ch) ^ co
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = co ^ cd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	cp = int32(uint32(aB) >> (uint(f) % 32))
	cq = cp | ac<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	cr = aA<<(uint(g)%32) | cl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	cs = int32(uint32(aA) >> (uint(f) % 32))
	ct = cs | aB<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	cu = int32(uint32(ct) >> (uint(f) % 32))
	cv = cu | cp<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	cw = int32(uint32(cq) >> (uint(f) % 32))
	cx = cw | ci<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cx
	cy = int32(uint32(cr) >> (uint(f) % 32))
	cz = cy | cs<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	t = 19
	u = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cy<<(uint(t)%32) | int32(uint32(cm)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cu<<(uint(t)%32) | int32(uint32(cz)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cw<<(uint(t)%32) | int32(uint32(cv)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ck<<(uint(t)%32) | int32(uint32(cx)>>(uint(u)%32))
	h = 15
	cA = ay << (uint(h) % 32)
	i = 17
	cB = int32(uint32(cA) >> (uint(i) % 32))
	cC = ax << (uint(h) % 32)
	cD = cC | int32(uint32(ay)>>(uint(i)%32))
	aC = cB | cD<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aC
	cE = int32(uint32(cC) >> (uint(i) % 32))
	cF = aw << (uint(h) % 32)
	cG = cF | int32(uint32(ax)>>(uint(i)%32))
	aD = cE | cG<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aD
	cH = int32(uint32(cF) >> (uint(i) % 32))
	cI = az << (uint(h) % 32)
	cJ = cI | int32(uint32(aw)>>(uint(i)%32))
	aE = cH | cJ<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aE
	cK = int32(uint32(cI) >> (uint(i) % 32))
	cL = cA | int32(uint32(az)>>(uint(i)%32))
	aF = cK | cL<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cH<<(uint(g)%32) | int32(uint32(aD)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cK<<(uint(g)%32) | int32(uint32(aE)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cB<<(uint(g)%32) | int32(uint32(aF)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cE<<(uint(g)%32) | int32(uint32(aC)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cG
	cM = int32(uint32(C) >> (uint(i) % 32))
	cN = cM | D<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = int32(uint32(v) >> (uint(i) % 32))
	cP = cO | C<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cP
	cQ = int32(uint32(w) >> (uint(i) % 32))
	cR = cQ | v<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cR
	cS = int32(uint32(D) >> (uint(i) % 32))
	cT = cS | w<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	cU = int32(uint32(cP) >> (uint(f) % 32))
	aG = cU | cM<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	cV = int32(uint32(cR) >> (uint(f) % 32))
	aH = cV | cO<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	cW = int32(uint32(cT) >> (uint(f) % 32))
	aI = cW | cQ<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	cX = int32(uint32(cN) >> (uint(f) % 32))
	aJ = cX | cS<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cV<<(uint(i)%32) | int32(uint32(aI)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cW<<(uint(i)%32) | int32(uint32(aJ)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cX<<(uint(i)%32) | int32(uint32(aG)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cU<<(uint(i)%32) | int32(uint32(aH)>>(uint(h)%32))
	aK = z << (uint(u) % 32)
	af = aK | int32(uint32(al)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = af
	aL = y << (uint(u) % 32)
	ag = aL | int32(uint32(ak)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ag
	aM = B << (uint(u) % 32)
	ah = aM | int32(uint32(aj)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ah
	aN = A << (uint(u) % 32)
	ai = aN | int32(uint32(am)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag<<(uint(h)%32) | int32(uint32(aK)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah<<(uint(h)%32) | int32(uint32(aL)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai<<(uint(h)%32) | int32(uint32(aM)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af<<(uint(h)%32) | int32(uint32(aN)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	cY = af<<(uint(f)%32) | int32(uint32(aN)>>(uint(g)%32))
	cZ = ag<<(uint(f)%32) | int32(uint32(aK)>>(uint(g)%32))
	c0 = 244
	c1 = ah<<(uint(f)%32) | int32(uint32(aL)>>(uint(g)%32))
	c2 = 240
	c3 = 248
	c4 = ai<<(uint(f)%32) | int32(uint32(aM)>>(uint(g)%32))
	c5 = 252
	c6 = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b+c2))) = c1
	*(*int32)(unsafe.Add(a, uint32(b+c0))) = cZ
	*(*int32)(unsafe.Add(a, uint32(b+c3))) = cY
	*(*int32)(unsafe.Add(a, uint32(b+c5))) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c6
	aO = 0
b:
	if aO < 0 {
		goto i
	}
	c8 = 0
	if l0 == c8 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = eg
k:
	if aP == 0 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	aQ = eh & 983047
m:
	if aQ == 2 {
		goto n
	}
	aR = c8
o:
	if l3|base.B2i32(uint32(aQ-3) < 4294967294) == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 9780
	m.StepsLeft = j
	return 1
a:
	m.StepsLeft = j
	return 0
c:
	if x != 192 {
		aO = -2
		goto b
	}
	goto d
e:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = 16711935
	aU = 8
	aV = 24
	an = base.I32_rotr(aT&H, aU) | base.I32_rotr(aT, aV)&H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = base.I32_rotr(aW&H, aU) | base.I32_rotr(aW, aV)&H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if x == 192 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = 16711935
	a0 = 8
	a1 = 24
	a2 = base.I32_rotr(aZ&I, a0) | base.I32_rotr(aZ, a1)&I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a4 = a2
	ap = base.I32_rotr(a3&I, a0) | base.I32_rotr(a3, a1)&I
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	a5 = a4 ^ A
	aq = an ^ y
	ar = ao ^ z
	a6 = ap ^ B
	goto f
q:
	aX = -1
	aY = an ^ aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	a4 = aY
	ap = ao ^ aX
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	c = 15
	bj = w << (uint(c) % 32)
	d = 17
	bk = bj | int32(uint32(D)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	bl = v << (uint(c) % 32)
	bm = bl | int32(uint32(w)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = C << (uint(c) % 32)
	bo = bn | int32(uint32(v)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = D << (uint(c) % 32)
	bq = bp | int32(uint32(C)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	br = bk << (uint(c) % 32)
	bs = br | int32(uint32(bp)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	bt = bm << (uint(c) % 32)
	bu = bt | int32(uint32(bj)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = bo << (uint(c) % 32)
	bw = bv | int32(uint32(bl)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	bx = bq << (uint(c) % 32)
	by = bx | int32(uint32(bn)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = bw << (uint(c) % 32)
	bA = bz | int32(uint32(bt)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	bB = by << (uint(c) % 32)
	bC = bB | int32(uint32(bv)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = bs << (uint(c) % 32)
	bE = (bD | int32(uint32(bx)>>(uint(d)%32))) << (uint(c) % 32)
	bF = bE | int32(uint32(bB)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	bG = bu << (uint(c) % 32)
	bH = (bG | int32(uint32(br)>>(uint(d)%32))) << (uint(c) % 32)
	bI = bH | int32(uint32(bD)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
	bJ = bA << (uint(c) % 32)
	bK = bJ | int32(uint32(bG)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK
	bL = bC << (uint(c) % 32)
	bM = bL | int32(uint32(bz)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	r = 2
	bN = bM << (uint(r) % 32)
	s = 30
	bO = bN | int32(uint32(bJ)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	bP = bF << (uint(r) % 32)
	bQ = bP | int32(uint32(bL)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bQ
	bR = bI << (uint(r) % 32)
	bS = bR | int32(uint32(bE)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bS
	bT = bK << (uint(r) % 32)
	bU = bT | int32(uint32(bH)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bO<<(uint(d)%32) | int32(uint32(bT)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bQ<<(uint(d)%32) | int32(uint32(bN)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bS<<(uint(d)%32) | int32(uint32(bP)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bU<<(uint(d)%32) | int32(uint32(bR)>>(uint(c)%32))
	bV = int32(uint32(al) >> (uint(d) % 32))
	bW = bV | z<<(uint(c)%32)
	bX = int32(uint32(bW) >> (uint(r) % 32))
	bY = int32(uint32(am) >> (uint(d) % 32))
	bZ = bY | A<<(uint(c)%32)
	b0 = int32(uint32(bZ) >> (uint(r) % 32))
	as = b0 | bV<<(uint(s)%32)
	b1 = int32(uint32(as) >> (uint(c) % 32))
	b2 = bX<<(uint(d)%32) | b1
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	b3 = int32(uint32(ak) >> (uint(d) % 32))
	b4 = b3 | y<<(uint(c)%32)
	at = int32(uint32(b4) >> (uint(r) % 32))
	T = bX | b3<<(uint(s)%32)
	b5 = int32(uint32(T) >> (uint(c) % 32))
	b6 = at<<(uint(d)%32) | b5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	b7 = int32(uint32(aj) >> (uint(d) % 32))
	b8 = b7 | B<<(uint(c)%32)
	au = int32(uint32(b8) >> (uint(r) % 32))
	U = at | b7<<(uint(s)%32)
	b9 = int32(uint32(U) >> (uint(c) % 32))
	ca = au<<(uint(d)%32) | b9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ca
	av = au | bY<<(uint(s)%32)
	cb = int32(uint32(av) >> (uint(c) % 32))
	cc = cb | b0<<(uint(d)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at<<(uint(c)%32) | int32(uint32(T)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au<<(uint(c)%32) | int32(uint32(U)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	cY = b5<<(uint(d)%32) | int32(uint32(b2)>>(uint(c)%32))
	cZ = b9<<(uint(d)%32) | int32(uint32(b6)>>(uint(c)%32))
	c0 = 180
	c1 = cb<<(uint(d)%32) | int32(uint32(ca)>>(uint(c)%32))
	c2 = 176
	c3 = 184
	c4 = b1<<(uint(d)%32) | int32(uint32(cc)>>(uint(c)%32))
	c5 = 188
	c6 = 3
	goto h
i:
	m.StepsLeft = j - 1
	Fn16179(m)
	a = m.M
	j = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	m.StepsLeft = j - 1
	Fn16180(m, 9104265, 0, 8403670)
	a = m.M
	j = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	c7 = 0
	m.StepsLeft = j - 1
	Fn16181(m, 6, 157, c7, c7)
	a = m.M
	j = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = j
	return 0
j:
	aP = 0
	goto k
l:
	aQ = 0
	goto m
n:
	aR = 9782
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 9781
	m.StepsLeft = j
	return 1
}
func Fn17001(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, u, v, d, w, x, j, y, k, b, f, g, z, A, B, h int32
	var e, l, i, C, n, o, D, p, q, r, E, s int32
	m.StepsLeft = c - 1
	t = Fn17183(m, 75671372, 9841)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if t == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[142]))
	if v == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[143]))
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y
f:
	if k <= 0 {
		goto a
	}
	b = 0
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 0
	if base.B2i32(f == g)|base.B2i32(b < g) != 0 {
		h = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= b {
		h = 0
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+b<<2)))
	h = B
b:
	if h == l0 {
		goto h
	}
	q = b + 1
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	s = E
j:
	if q < s {
		b = q
		goto g
	}
a:
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c
	return
e:
	k = -1
	goto f
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 0
	if base.B2i32(e == l)|base.B2i32(b < l) != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i <= b {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = C + b<<2
	if i-1 != b {
		goto k
	}
	p = b
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
c:
	goto a
k:
	o = (i + (b ^ -1)) << 2
	if o != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	p = D - 1
	goto l
m:
	base.MemoryCopy(m, n, n+4, o)
	goto n
i:
	s = -1
	goto j
}
func Fn17160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, e, f, o, p, q, r, d, g, s, t, u int32
	var h, i, v, w, x int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	c = Fn17466(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+92))
	if base.B2i32(n != 0) == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f != 0 {
		goto d
	}
	d = e
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if g != 0 {
		goto f
	}
	h = d
g:
	i = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if i == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn17014(m, l1, l2, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	p = m.T0[f].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	d = r
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, s, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = u
	goto g
}
func Fn17221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, g, d, e, h, o, i, p, j, k, f, l int32
	var q, r, s, t int64
	n = m.G0
	c = n - 16
	m.G0 = c
	if l2 != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	g = c | 1
	d = l0
	e = l1
	h = l2
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	j = i ^ p
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j)
	s = *(*int64)(unsafe.Add(a, uint32(g)+7))
	*(*int64)(unsafe.Add(a, uint32(l4)+7)) = s
	t = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = t
	if l5 != 0 {
		goto e
	}
	k = i
f:
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(k)
	f = 1
	l = h - f
	if l != 0 {
		d = d + f
		e = e + f
		h = l
		goto c
	}
	goto b
d:
	m.StepsLeft = b
	return
e:
	k = j
	goto f
}
func Fn17312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, i, j, k, l, e, n, o, p, f, q, r, s, g int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	i = Fn17300(m, c+8, c+4, d, l1, l2, d, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto c
	}
	g = d
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	e = m.T0[l0].(func(*base.Module, int32, int32, int32) int32)(m, l3, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
b:
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn17007(m, r, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = e
	goto d
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8574824)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 9, 524301, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17397(m *base.Module, l0 int32, l1 int64) int32 {
	e := m.StepsLeft
	a := m.M
	var b, n, f, j, k, g, c, o, d int32
	var p, l, h, i int64
	b = 0
	if l0 == b {
		d = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		d = b
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(p) < uint64(l1) {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		c = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < 2 {
		c = f
		goto b
	}
	l = base.I64_extend_i32_u(j)
	k = f
	h = l
	i = l<<2 - 4
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(int64(uint64(l1)>>(uint(i)%64)))&15<<2)))
	if g == 0 {
		c = g
		goto b
	}
	if 2 < uint64(h) {
		k = g
		h = h - 1
		i = i - 4
		goto c
	}
	c = g
b:
	if c == 0 {
		d = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(l1)&15<<2)))
	d = o
a:
	m.StepsLeft = e
	return d
}
func Fn17534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, i, j, d, e, k, l, f, n, s, o, p, g, t, u int32
	var v, w, x, y, z, q, h int32
	r = m.G0
	c = r - 16
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	i = 1
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if j == 0 {
		h = i
		goto c
	}
	d = l2 + 4
	e = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 0
	if base.B2i32(l1 == k)|base.B2i32(e == k) != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto d
	}
	f = l1
	n = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn26276(m, e, n)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto h
	}
	o = f + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		f = o
		n = p
		goto g
	}
d:
	g = 0
i:
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	t = Fn17081(m, g, c+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	w = Fn17710(m, l0, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn15306(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	h = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
j:
	h = i
	goto c
e:
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q != 0 {
		d = d + 4
		e = q
		goto f
	}
	goto j
h:
	g = f
	goto i
a:
	m.StepsLeft = a
	return 0
}
func Fn17567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, g, h, i, j, k, l, n, o, p, q, f, r, d int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1|e == c {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l2|g == 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l3|h == 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = r + f
	d = f
a:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b - 1
	Fn15306(m, e)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
		j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j | 4
		goto e
	}
c:
	m.StepsLeft = b
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn15306(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = n | 4
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn15306(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l3
	q = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = q | 4
	goto b
	goto b
}
func Fn17863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, h, c, i, j, k, l, d, n, o, p, q, g, r int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	f = Fn15079(m, 4)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	d = 0
f:
	if l0 != 0 {
		goto g
	}
c:
	m.StepsLeft = a - 1
	Fn15077(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8749137)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 39, 524301, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	j = Fn15099(m, c, i, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = l + l2
	if l0 != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return c
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		c = e
		goto b
	}
	goto e
a:
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	goto j
g:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == d {
		goto h
	}
	goto c
	goto c
}
func Fn17935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_, _, _, _, _, _ = e, h, k, o, r, u
	d = m.G0
	c = d - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9104265
	m.StepsLeft = a - 1
	e = Fn15247(m, l2, 8520941, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn15228(m, l2, 9060545, 12)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	k = Fn15477(m, l2, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if n == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn15228(m, l2, 9061476, 2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if q != 0 {
		goto d
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	r = Fn15228(m, l2, 9059881, 11)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	u = Fn15477(m, l2, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, g, d, e, p, q, r, f, s, t, h, u, i, v int32
	var w, x, j, y, k, z, l int32
	_ = w
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	if l1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = o
d:
	if 0 < g {
		goto e
	}
	l = l2
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return l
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
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p <= d {
		f = 0
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(b, uint32(q+d<<2)))
	f = r
b:
	m.StepsLeft = a - 1
	s = Fn15025(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s - 5
	if h != 0 {
		goto h
	}
	i = 58636528
i:
	v = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	w = Fn18002(m, e, v, c+12)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
j:
	j = d + 1
	if l1 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = y
l:
	if j < k {
		d = j
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = z
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	if h == 12 {
		i = 58636536
		goto i
	}
	m.StepsLeft = a - 1
	Fn18009(m, 0, f, c+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
k:
	k = -1
	goto l
}
func Fn18001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var f, g, c, h, b, i, j, k, d, l, n, o, p, q, r, e int32
	var s, t int32
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	b = Fn15079(m, 12)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn26283(m, l2)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn15074(m, b, l2, n)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8901793)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 34, 524301, e, e)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15077(m, b)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8901793)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn16181(m, 34, 107, c, c)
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
	Fn16179(m)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8901793)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 34, 524301, d, d)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return b
}
func Fn18089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, j, d, k, l, n, e, o, f, p, q, r, s, t int32
	var g int32
	m.StepsLeft = a - 1
	c = Fn15124(m, 58639424)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn15038(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn17284(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e == 0 {
		goto b
	}
	if l1 != 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	p = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	r = Fn15099(m, c+8, p, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	g = c
f:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8895486)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 524301, d, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn18167(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	goto f
d:
	f = 255
	goto e
}
func Fn18117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, o, p, q, r, h, i, c, f, s, t, u, v, j, k int32
	var d, l, w, n int32
	g = 0
	m.StepsLeft = a - 1
	e = Fn18055(m, l0, l2, -1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= e {
		goto b
	}
	c = g
c:
	m.StepsLeft = a - 1
	f = Fn18055(m, l1, l2, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 <= f {
		goto d
	}
	d = g
e:
	if c|d == 0 {
		goto f
	}
	l = 0
	if base.B2i32(c == l)|base.B2i32(d == l) != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	w = Fn15081(m, c, d)
	b = m.M
	a = m.StepsLeft
	n = w
h:
	m.StepsLeft = a
	return base.B2i32(n == 0)
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	p = Fn18055(m, l0, l2, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	h = Fn18087(m, r, e)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto j
	}
	i = 0
k:
	c = i
	goto c
i:
	m.StepsLeft = a
	return 0
j:
	i = h + 8
	goto k
d:
	m.StepsLeft = a - 1
	t = Fn18055(m, l1, l2, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != -1 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	m.StepsLeft = a - 1
	j = Fn18087(m, v, f)
	b = m.M
	a = m.StepsLeft
	if j != 0 {
		goto m
	}
	k = 0
n:
	d = k
	goto e
l:
	m.StepsLeft = a
	return 0
m:
	k = j + 8
	goto n
f:
	m.StepsLeft = a
	return 1
g:
	n = 1
	goto h
}
func Fn18176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, e, k, f, l, n, g, o, p, q, r, h int32
	m.StepsLeft = a - 1
	c = Fn17004(m, 20, 9104265, 0)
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
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	h = 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn17702(m, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto e
	}
	f = 524303
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8417864)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, f, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn15244(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	e = Fn15398(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e != 0 {
		goto d
	}
	f = 524295
	goto f
}
func Fn18571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, z, l, n, d, A, B, o, e, p, C, q, r, f int32
	var D, E, s, t, g, u, F, v, w, h, G, H, I, J, K, x int32
	var L, y, N, i int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto b
	}
	c = l1
	k = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn26276(m, 8615441, k)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto h
	}
	l = c + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		c = l
		k = n
		goto g
	}
b:
	d = 0
i:
	if d != 0 {
		goto j
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto c
	}
	e = l1
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn26276(m, 8615427, p)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto m
	}
	q = e + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		e = q
		p = r
		goto l
	}
c:
	f = 0
n:
	if f != 0 {
		goto o
	}
p:
	s = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto d
	}
	g = l1
	u = t
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn26276(m, 8823448, u)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto r
	}
	v = g + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		g = v
		u = w
		goto q
	}
d:
	h = 0
s:
	if h == 0 {
		i = s
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	I = Fn17095(m, h, G, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		i = s
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, x, 8498949)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 104, y, y)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = x
e:
	m.StepsLeft = a
	return i
h:
	d = c
	goto i
j:
	m.StepsLeft = a - 1
	A = Fn17074(m, d, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto f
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
	D = Fn17074(m, f, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto f
	}
	goto p
r:
	h = g
	goto s
}
func Fn18845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, i, j, g, f, k, l, n, o, p, q, r, s, t int32
	var u, v, w, d, x int32
	c = 0
	h = m.G0
	e = h - 32
	m.G0 = e
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+144))
	g = *(*int32)(unsafe.Add(b, uint32(j)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	k = Fn16238(m, f, c, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	n = Fn16244(m, f, l1, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn16244(m, f, l2, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn16244(m, f, l3, l4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn16247(m, f, e, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 1 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	v = Fn17045(m, l5, e, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = base.B2i32(v != 0)
b:
	m.StepsLeft = a - 1
	Fn17010(m, e, 32)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.G0 = e + 32
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn18874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c int32
	var f, g, h, i, j, k, l, n int64
	b = 0
	if l2 == b {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l2)+32))
		if d|base.B2i32(l1 != 64) != 0 {
			c = b
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l2)+48))
			if e != 0 {
				c = b
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2)+48)) = l2 + 88
				*(*int32)(unsafe.Add(a, uint32(l2)+44)) = l2 + 56
				f = *(*int64)(unsafe.Add(a, uint32(l0)))
				*(*int64)(unsafe.Add(a, uint32(l2)+88)) = f
				g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				*(*int64)(unsafe.Add(a, uint32(l2)+96)) = g
				h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				*(*int64)(unsafe.Add(a, uint32(l2)+104)) = h
				i = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				*(*int64)(unsafe.Add(a, uint32(l2)+112)) = i
				j = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				*(*int64)(unsafe.Add(a, uint32(l2)+56)) = j
				k = *(*int64)(unsafe.Add(a, uint32(l0)+40))
				*(*int64)(unsafe.Add(a, uint32(l2)+64)) = k
				l = *(*int64)(unsafe.Add(a, uint32(l0)+48))
				*(*int64)(unsafe.Add(a, uint32(l2)+72)) = l
				n = *(*int64)(unsafe.Add(a, uint32(l0)+56))
				*(*int64)(unsafe.Add(a, uint32(l2)+80)) = n
				c = l2
			}
		}
	}
	return c
}
func Fn18913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	c := m.M
	var l, f, a, d, g, h, e, i, j int32
	var n, o, k int64
	l = m.G0
	f = l - 16
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		n = int64(*(*uint32)(unsafe.Add(c, uint32(l1+a))))
		o = int64(*(*uint32)(unsafe.Add(c, uint32(l0+a))))
		k = n * o
		d = base.I32_wrap_i64(int64(uint64(k*4236238847&4294967295*8380417+k) >> 32))
		g = d - 8380417
		h = -1
		e = g & (d ^ h) >> 31
		*(*int32)(unsafe.Add(c, uint32(f)+8)) = e
		i = e ^ h
		*(*int32)(unsafe.Add(c, uint32(f)+12)) = i
		*(*int32)(unsafe.Add(c, uint32(l2+a))) = g&i | d&e
		j = a + 4
		if j != 1024 {
			a = j
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn18918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, c, j, e, k, f, l, g, n, o, p, q int32
	h = l2 - 1457
	if uint32(h) <= 2 {
		goto b
	}
	d = 0
c:
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn17004(m, 192, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[144])))
	d = i
	goto c
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = 3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	e = Fn16254(m, l0, 8953462, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	f = Fn16254(m, l0, 8961031, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = 0
	if base.B2i32(e == g)|base.B2i32(f == g) == g {
		goto g
	}
	m.StepsLeft = a - 1
	Fn16232(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16232(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18919(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
}
func Fn19005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, e, i, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, f, A int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn15093(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	g = c + 12
	if g != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = Fn17277(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if n != q {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x != 0 {
	}
g:
	m.StepsLeft = b - 1
	y = Fn15657(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	m.StepsLeft = b - 1
	Fn15095(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	t = Fn17277(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 408 {
		f = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 1172 {
		f = d
		goto b
	}
	goto f
	goto g
}
func Fn19009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, e, i, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, f, A int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn15093(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	g = c + 12
	if g != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = Fn17277(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if n != q {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x != 0 {
	}
g:
	m.StepsLeft = b - 1
	y = Fn15737(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	m.StepsLeft = b - 1
	Fn15095(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	t = Fn17277(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 408 {
		f = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 1172 {
		f = d
		goto b
	}
	goto f
	goto g
}
func Fn19027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, e, i, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, f, A int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn15093(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	g = c + 12
	if g != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = Fn17277(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if n != q {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x != 0 {
	}
g:
	m.StepsLeft = b - 1
	y = Fn17542(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	m.StepsLeft = b - 1
	Fn15095(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	t = Fn17277(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 408 {
		f = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 1172 {
		f = d
		goto b
	}
	goto f
	goto g
}
func Fn19386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, g, l, d, c, n, o, p, q, e, r, s, t, u, v int32
	var h, w, x, f, y, i int32
	_ = w
	if l3 != 0 {
		goto c
	}
	d = 0
	if l4&3 != 0 {
		goto d
	}
	i = d
e:
	m.StepsLeft = a
	return i
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8745830)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524550, g, g)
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
d:
	m.StepsLeft = a - 1
	c = Fn16625(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn16635(m, c, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		f = d
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn18249(m, q, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	if l4&1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn19041(m, e, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
g:
	m.StepsLeft = a - 1
	w = Fn15218(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = h
b:
	m.StepsLeft = a - 1
	Fn16629(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = f
	goto e
f:
	m.StepsLeft = a - 1
	s = Fn19043(m, e, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
	goto g
}
func Fn19389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, g, l, d, c, n, o, p, q, e, r, s, t, u, v int32
	var h, w, x, f, y, i int32
	_ = w
	if l3 != 0 {
		goto c
	}
	d = 0
	if l4&3 != 0 {
		goto d
	}
	i = d
e:
	m.StepsLeft = a
	return i
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8745812)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524550, g, g)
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
d:
	m.StepsLeft = a - 1
	c = Fn16625(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn16551(m, c, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		f = d
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn18249(m, q, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	if l4&1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn19041(m, e, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
g:
	m.StepsLeft = a - 1
	w = Fn15218(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = h
b:
	m.StepsLeft = a - 1
	Fn16629(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = f
	goto e
f:
	m.StepsLeft = a - 1
	s = Fn19043(m, e, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = s
	goto g
}
func Fn19553(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, f, c, d, n, o, g, h, p, i, q, r, s, t, j int32
	var k int64
	e = 0
	l = m.G0
	f = 48
	c = l - f
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn17004(m, f, 9104265, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	j = e
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	if l0 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = o
f:
	h = 8988466
	m.StepsLeft = b - 1
	p = Fn26283(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8432509
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = k
	i = d + 32
	m.StepsLeft = b - 1
	q = Fn18257(m, i, c, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
b:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 2048
	t = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	j = d
	goto d
e:
	g = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn18254(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19580(m *base.Module, l0 int32) {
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
	m.StepsLeft = b - 1
	Fn18254(m, l0+4)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn17009(m, f, g, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn17009(m, i, j, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn17009(m, l, n, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b - 1
	Fn17007(m, l0, 9104265, 0)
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
func Fn19589(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn16452(m, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18254(m, l0+8)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn17009(m, h, i, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn17009(m, k, l, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn17009(m, o, p, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+44)) = c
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
func Fn19597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, h, e, i, t, j, k, f, u, l, v, n, w, o, x int32
	var p, y, q, r, g, z, A, c int32
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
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
	e = l1
	i = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn26276(m, 8674727, i)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto f
	}
	j = e + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		e = j
		i = k
		goto e
	}
c:
	f = 0
g:
	if f == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if u != 0 {
		g = -1
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if l == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	p = Fn16400(m, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = 0
	if q < p {
		goto i
	}
	r = q
j:
	g = r
d:
	m.StepsLeft = a - 1
	z = Fn17074(m, f, g)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		c = d
		goto a
	}
	c = 0
a:
	m.StepsLeft = a
	return c
f:
	f = e
	goto g
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, n, 8674068)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 129, o, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		g = n
		goto d
	}
b:
	m.StepsLeft = a
	return 0
i:
	r = p
	goto j
}
func Fn19628(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, I, i, J, s, t, K, u, d, j, L, k, N, v, w int32
	var O, x, e, l, P, n, Q, y, z, R, A, f, o, S, p, T int32
	var B, C, U, D, g, q, V, r, W, E, F, X, G, Y, Z, H int32
	var aa int32
	c = l0
	h = 8961014
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	i = Fn16829(m, I)
	b = m.M
	a = m.StepsLeft
	J = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	s = Fn16829(m, J)
	b = m.M
	a = m.StepsLeft
	if i != s {
		u = s
		goto c
	}
	t = 1
	K = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if K != 0 {
		c = c + t
		h = h + t
		goto b
	}
	u = i
c:
	if i-u == 0 {
		goto d
	}
	d = l0
	j = 8968985
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	k = Fn16829(m, L)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	v = Fn16829(m, N)
	b = m.M
	a = m.StepsLeft
	if k != v {
		x = v
		goto f
	}
	w = 1
	O = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if O != 0 {
		d = d + w
		j = j + w
		goto e
	}
	x = k
f:
	if k-x == 0 {
		goto g
	}
	e = l0
	l = 8989062
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	n = Fn16829(m, P)
	b = m.M
	a = m.StepsLeft
	Q = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	y = Fn16829(m, Q)
	b = m.M
	a = m.StepsLeft
	if n != y {
		A = y
		goto i
	}
	z = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if R != 0 {
		e = e + z
		l = l + z
		goto h
	}
	A = n
i:
	if n-A == 0 {
		goto j
	}
	f = l0
	o = 8949931
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	p = Fn16829(m, S)
	b = m.M
	a = m.StepsLeft
	T = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	B = Fn16829(m, T)
	b = m.M
	a = m.StepsLeft
	if p != B {
		D = B
		goto l
	}
	C = 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if U != 0 {
		f = f + C
		o = o + C
		goto k
	}
	D = p
l:
	if p-D == 0 {
		goto m
	}
	g = l0
	q = 8952937
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	r = Fn16829(m, V)
	b = m.M
	a = m.StepsLeft
	W = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	E = Fn16829(m, W)
	b = m.M
	a = m.StepsLeft
	if r != E {
		G = E
		goto o
	}
	F = 1
	X = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if X != 0 {
		g = g + F
		q = q + F
		goto n
	}
	G = r
o:
	if r-G == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8675682)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 176, H, H)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 58732448
g:
	m.StepsLeft = a
	return 58732484
j:
	m.StepsLeft = a
	return 58732520
m:
	m.StepsLeft = a
	return 58732556
p:
	m.StepsLeft = a
	return 58732592
a:
	m.StepsLeft = a
	return 0
}
func Fn19666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l, n, o int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if e == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	n = Fn18888(m, l1, l3, l4, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8687938)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 128, d, d)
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
		*(*int32)(unsafe.Add(b, uint32(l2))) = 32
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	if !(uint32(i) <= 31) {
		*(*int32)(unsafe.Add(b, uint32(l2))) = 32
		goto e
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8687938)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16181(m, 57, 106, 8631791, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn19689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, d, a, g, e, h, i, j int32
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = f
c:
	if l1&7 != 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return 0
b:
	d = 0
	goto c
d:
	m.StepsLeft = c - 1
	a = Fn17004(m, 76, 9104265, 0)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	h = Fn19691(m, a, l2)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn17007(m, a, 9104265, 0)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = c
	return 0
f:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 962072676352
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = l3
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = -4294967294
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = base.B2i32(l3 == 4096)
	goto g
h:
	m.StepsLeft = c
	return a
}
func Fn19708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, h, g, i, j, k, e, l, n, o, p, d, q, f int32
	b = 0
	if base.B2i32(l1&7 == b)|base.B2i32(l0 == b) != 0 {
		f = b
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn17048(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		f = b
		goto c
	}
	if l1&132 != 0 {
		goto f
	}
	if l1&3 == 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	j = Fn15655(m, l0, c, 0, l1&1)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = b
		goto b
	}
d:
	m.StepsLeft = a - 1
	e = Fn17058(m, c)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		d = b
		goto b
	}
	m.StepsLeft = a - 1
	n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, e, l3)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17104(m, e)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = n
b:
	m.StepsLeft = a - 1
	Fn17049(m, c)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = d
c:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	g = Fn15654(m, l0, c, 0)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l1&3 != 0 {
		goto g
	}
	if g == 0 {
		d = b
		goto b
	}
	goto d
g:
	if g == 0 {
		d = b
		goto b
	}
	goto e
	goto e
}
func Fn19748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, n, o, p, h, e, i, q, j, k, c, r, d, s, t int32
	var u, v, w, x, y, z, A, B, f int32
	if l0 == 0 {
		goto f
	}
	g = 1
	if l1 == 0 {
		f = g
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	o = Fn15932(m, n, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto c
	}
	e = l1
	i = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	q = Fn26276(m, 8404269, i)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto i
	}
	j = e + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		e = j
		i = k
		goto h
	}
c:
	c = 0
j:
	if c != 0 {
		goto k
	}
d:
	m.StepsLeft = a - 1
	A = Fn15815(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
b:
	m.StepsLeft = a
	return f
f:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
i:
	c = e
	goto j
k:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	d = Fn15281(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if t != 5 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	w = Fn15894(m, l0, u, v, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto l
	}
e:
	m.StepsLeft = a - 1
	Fn15285(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn15285(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn19750(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, c, j, f, g, h, k, b, l, i, n, a int32
	e = 0
	if l0 == e {
		a = e
		goto a
	}
	if l1&135 == 0 {
		goto d
	}
	if l1&2 != 0 {
		goto e
	}
	h = 1
	if l1&h == 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	b = base.B2i32(k != 0)
b:
	l = base.B2i32(l1&4 == 0)
	i = l & b
	if l1&4 == 0 {
		a = i
		goto a
	}
	if b != 0 {
		goto c
	}
	a = i
a:
	return a
d:
	return 1
c:
	n = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	a = base.B2i32(n != 0)
	goto a
f:
	if l1&4 == 0 {
		a = h
		goto a
	}
	goto c
e:
	c = 0
	j = base.B2i32(l1&1 == c)
	f = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	g = j & base.B2i32(f != c)
	if l1&1 == c {
		b = g
		goto b
	}
	if f != 0 {
		goto g
	}
	b = g
	goto b
}
func Fn19784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, k, l, h, n, o, p, f, q, r, s, t, e int32
	var u, g int32
	c = 0
	if base.B2i32(l1&3 == c)|base.B2i32(l0 == c) != 0 {
		g = c
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn17048(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		g = c
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	k = Fn17061(m, d, 0, 8825497, l0+9, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		e = c
		goto b
	}
	if l1&1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if h == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	o = Fn17061(m, d, 0, 8419352, h, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		e = c
		goto b
	}
d:
	m.StepsLeft = a - 1
	f = Fn17058(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	r = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, f, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17104(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = r
b:
	m.StepsLeft = a - 1
	Fn17049(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = e
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
}
func Fn19924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, i, f, j, k, l, n, o, g, p, q, d int32
	var r, s, t, u int64
	c = 0
	h = m.G0
	e = h - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if base.B2i32(l1&131 == c)|base.B2i32(l0 == c) != 0 {
		d = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l1&128 == 0 {
		goto b
	}
	f = l0 + 52
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	k = Fn17537(m, f, e+12, l2, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		d = c
		goto a
	}
	if i&61440 == 4096 {
		goto b
	}
	if f == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	o = *(*int32)(unsafe.Add(a, _consts[146]))
	r = *(*int64)(unsafe.Add(a, uint32(f)))
	s = *(*int64)(unsafe.Add(a, _consts[147]))
	t = *(*int64)(unsafe.Add(a, _consts[148]))
	u = *(*int64)(unsafe.Add(a, uint32(l0+60)))
	g = base.B2i32(base.I64_extend_i32_u(n^o)|(r^s|(t^u)) == 0)
e:
	if g == 0 {
		d = c
		goto a
	}
b:
	if l1&3 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn17533(m, l0, l2, l1&1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	d = base.B2i32(p != 0)
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return 0
d:
	g = 1
	goto e
f:
	d = 1
	goto a
}
func Fn20011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, b, j, k, l, i, d, n, o, p, q, h int32
	var e int64
	f = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	k = Fn16349(m, j, l1, g+-52)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		h = f
		goto b
	}
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = g + -48
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8669968
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	o = Fn16357(m, n, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		h = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	h = 1
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return h
a:
	m.StepsLeft = c
	return 0
}
func Fn20136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, d, j, k, l, n, o, p, e, q, r, s, t int32
	var f, u, v int32
	m.StepsLeft = a - 1
	c = Fn17472(m, l2, 1, l3, l4)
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
	k = Fn20151(m, c)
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
	n = Fn17478(m, c, l6, l7)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = e
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a - 1
	Fn17473(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return p
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8801469)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 524324, d, d)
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
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8801469)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 186, f, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17473(m, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn20235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, b, k, l, d, g, n, o, p, q, r, h, s, t, f int32
	var i, u, v int64
	e = 0
	j = m.G0
	b = j - 80
	m.G0 = b
	if l0 == e {
		f = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if k == 0 {
		f = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l&1 != 0 {
		f = e
		goto a
	}
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8697255
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	u = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = v
	m.StepsLeft = c - 1
	o = Fn20228(m, l0, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	h = 0
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	t = s | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(t)
	f = h
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return f
b:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	q = Fn20229(m, l0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = q
	goto d
}
func Fn20370(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, j, k, l, n, o, c, p, q, r, s, t int32
	var u, d, v, w, x, y int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn16237(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn16232(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	Fn16232(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	m.StepsLeft = a - 1
	Fn17007(m, k, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17007(m, n, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if c != 0 {
		goto d
	}
	d = 0
e:
	m.StepsLeft = a - 1
	Fn17007(m, d, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = 0
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17560(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17009(m, l0, 168, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(p)+20))
	m.StepsLeft = a - 1
	r = Fn15305(m, q)
	b = m.M
	a = m.StepsLeft
	s = base.I32_div_s(r+7, int32(8))
	m.StepsLeft = a - 1
	Fn17010(m, c, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	d = u
	goto e
}
func Fn20494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, e, k, l, n, o, p, q, r, f, s, t, g, h, i int32
	var u, v, w, d int32
	c = 0
	j = m.G0
	e = j - 80
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	if l0 == c {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+328))
	if k == 0 {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	m.StepsLeft = a - 1
	n = Fn16400(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if uint32(n-65) < 4294967232 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn20492(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+328))
	f = e + 16
	m.StepsLeft = a - 1
	s = Fn16246(m, r, f, e+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if g != h {
		goto c
	}
	i = 0
d:
	if i != 0 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	v = Fn20483(m, f, h, l1, l2, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = v
a:
	m.G0 = e + 80
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	i = g
	goto d
}
func Fn20528(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	a := m.M
	var e, b, c, f int32
	var g, h, i, j, k, l, n, o, p, q, r, s int64
	e = 0
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		b = l1 + e
		c = l0 + e
		g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
		h = int64(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
		*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(h)
		i = *(*int64)(unsafe.Add(a, uint32(c)))
		j = int64(uint64(i) >> 40)
		*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(j)
		k = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
		*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(k)
		l = *(*int64)(unsafe.Add(a, uint32(c)))
		n = int64(uint64(l) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(n)
		o = *(*int64)(unsafe.Add(a, uint32(c)))
		p = int64(uint64(o) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(p)
		q = *(*int64)(unsafe.Add(a, uint32(c)))
		r = int64(uint64(q) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(r)
		s = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(s)
		f = e + 8
		if f != 64 {
			e = f
			continue
		}
		break
		break
	}
	m.StepsLeft = d
	return
}
func Fn20540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	h = l0 + 128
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
			q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			i = 1
			m.StepsLeft = a - 1
			Fn16893(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
			c = m.M
			a = m.StepsLeft
			j = d + b
			k = e + b
			l = f - b
			if f < b {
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
		r = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		p = 1
		m.StepsLeft = a - 1
		Fn16893(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn20551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	h = l0 + 128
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
			q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			i = 1
			m.StepsLeft = a - 1
			Fn16906(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
			c = m.M
			a = m.StepsLeft
			j = d + b
			k = e + b
			l = f - b
			if f < b {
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
		r = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		p = 1
		m.StepsLeft = a - 1
		Fn16906(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn20593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	h = l0 + 128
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
			q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			i = 1
			m.StepsLeft = a - 1
			Fn16862(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
			c = m.M
			a = m.StepsLeft
			j = d + b
			k = e + b
			l = f - b
			if f < b {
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
		r = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		p = 1
		m.StepsLeft = a - 1
		Fn16862(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn20614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, b, q, i, j, k, l, n, o, g, r, p int32
	h = l0 + 128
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
			q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
			i = 1
			m.StepsLeft = a - 1
			Fn17480(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
			c = m.M
			a = m.StepsLeft
			j = d + b
			k = e + b
			l = f - b
			if f < b {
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
		r = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
		p = 1
		m.StepsLeft = a - 1
		Fn17480(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn20631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, z, l, n, d, A, B, C, o, e, p, D, q, r int32
	var f, E, F, G, s, t, g, u, H, v, w, h, I, J, K, L int32
	var x, N, y, O, i int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto b
	}
	c = l1
	k = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn26276(m, 8615427, k)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto h
	}
	l = c + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		c = l
		k = n
		goto g
	}
b:
	d = 0
i:
	if d != 0 {
		goto j
	}
k:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto c
	}
	e = l1
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	D = Fn26276(m, 8615441, p)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
		goto m
	}
	q = e + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		e = q
		p = r
		goto l
	}
c:
	f = 0
n:
	if f != 0 {
		goto o
	}
p:
	s = 1
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto d
	}
	g = l1
	u = t
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn26276(m, 8804589, u)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto r
	}
	v = g + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		g = v
		u = w
		goto q
	}
d:
	h = 0
s:
	if h == 0 {
		i = s
		goto e
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+672))
	m.StepsLeft = a - 1
	J = Fn17074(m, h, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		i = s
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, x, 8499095)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 104, y, y)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = x
e:
	m.StepsLeft = a
	return i
h:
	d = c
	goto i
j:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	B = Fn17074(m, d, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	goto k
a:
	m.StepsLeft = a
	return 0
m:
	f = e
	goto n
o:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	F = Fn17074(m, f, E)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
	goto p
r:
	h = g
	goto s
}
func Fn20645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, f, q, i, r, b, j, k, l, n, o, g, s, p int32
	var t int32
	h = l0 + 128
	if 1073741824 <= uint32(l3) {
		goto c
	}
	n = l1
	o = l2
	g = l3
d:
	if g != 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 1
c:
	d = l1
	e = l2
	f = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
	i = 1
	m.StepsLeft = a - 1
	Fn17651(m, e, d, 1073741824, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = 1073741824
	j = d + b
	k = e + b
	l = f - b
	if f < b {
		d = j
		e = k
		f = l
		goto f
	}
	n = j
	o = k
	g = l
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
	p = 1
	m.StepsLeft = a - 1
	Fn17651(m, o, n, g, h, l0+32, int32(uint32(s)>>(uint(p)%32))&p)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, e, q, r, s, t, u, f, i, g, j, v, w, x, k int32
	var y, d, l, h, n, o int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	q = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, c+8)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	u = base.I32_rem_u_s(r, t)
	f = e + u<<2
	i = *(*int32)(unsafe.Add(b, uint32(f)))
	if i == 0 {
		h = f
		goto b
	}
	g = f
	j = i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, j, c+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		h = g
		goto b
	}
	k = g - 4
	if uint32(k) < uint32(e) {
		goto d
	}
	d = k
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l != 0 {
		g = d
		j = l
		goto c
	}
	h = d
b:
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	m.G0 = c + 16
	if n != 0 {
		goto f
	}
	o = 0
g:
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return 0
d:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = e + y<<2 - 4
	goto e
f:
	o = n + 4
	goto g
}
func Fn20748(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, c, n, i, f, d, j, g, k, l, o, p, q, r int32
	h = 0
	if l0 == h {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(e)+84))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)+96))
	i = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if l0 != c {
		goto c
	}
	j = c
	g = h
d:
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = k
f:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn20747(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, i, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	f = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if d == 0 {
		goto a
	}
	if d != l0 {
		f = d
		goto i
	}
	j = d
	g = f
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = k
	goto f
g:
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto h
	}
b:
	m.StepsLeft = a
	return
}
func Fn20754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e int32
	var f, l, g, b, c, d, h, n, i, o, j, p, k int64
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		f = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
		l = int64(*(*int32)(unsafe.Add(a, uint32(l1)+12)))
		g = f * l
		b = 63
		c = 32768
		d = 16
		h = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
		n = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
		i = h * n
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_wrap_i64(int64(uint64(g+g>>(uint(b)%64)+c)>>(uint(d)%64))) + base.I32_wrap_i64(int64(uint64(i+i>>(uint(b)%64)+c)>>(uint(d)%64)))
		o = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
		j = f * o
		p = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
		k = h * p
		*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_wrap_i64(int64(uint64(j+j>>(uint(b)%64)+c)>>(uint(d)%64))) + base.I32_wrap_i64(int64(uint64(k+k>>(uint(b)%64)+c)>>(uint(d)%64)))
	} else {
	}
	return
}
func Fn20783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, g, p, q, c, h, i, j, d, e, r, k, l, s, n, f int32
	if l0 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(o)+32))
	if g != 0 {
		goto d
	}
	c = 0
e:
	if c|base.B2i32(l2 == 0) != 0 {
		f = c
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if i == 0 {
		goto a
	}
	j = h + 20
	d = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == l0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	k = *(*int32)(unsafe.Add(b, uint32(r)+32))
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if l != 0 {
		f = l
		goto b
	}
c:
	n = d + 4
	if uint32(n) < uint32(j+i<<2) {
		d = n
		goto f
	}
a:
	f = 0
b:
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	p = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto e
	}
g:
	m.StepsLeft = a
	return 0
}
func Fn20832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var an, ao, R, S, ap, T, aq, U, c, ar, x, d, V, W, X, y int32
	var z, k, l, A, Y, B, C, n, o, D, Z, p, E, q, r, F int32
	var aa, G, ab, e, g, f, j, as, H, s, t, I, ac, J, ad, ae int32
	var K, u, L, v, af, ag, ah, N, O, w, ai, P, aj, ak, Q, h int32
	var i, at, au, al, av, aw, ax, ay, am int32
	_, _ = aw, ay
	m.StepsLeft = a - 1
	an = Fn26283(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ao = Fn26283(m, l2)
	b = m.M
	a = m.StepsLeft
	R = an + ao
	S = R + 1
	if uint32(R) <= 2147483646 {
		goto e
	}
	U = 0
	if S != 0 {
		am = U
		goto f
	}
	c = U
g:
	m.StepsLeft = a - 1
	ar = Fn26283(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn26271(m, l1, 47, ar+1)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		goto h
	}
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(au)
	al = l1
i:
	m.StepsLeft = a - 1
	av = Fn26283(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aw = Fn26277(m, av+c, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ax = Fn26283(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ay = Fn26277(m, ax+c, al)
	b = m.M
	a = m.StepsLeft
	am = c
f:
	m.StepsLeft = a
	return am
e:
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	T = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, S)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto j
	}
	if T != 0 {
		c = T
		goto g
	}
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
h:
	d = x - l1 + 1
	if (c^l1)&3 != 0 {
		goto k
	}
	V = 0
	W = base.B2i32(d != V)
	if l1&3 == V {
		goto l
	}
	if d == 0 {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(X)
	if X == 0 {
		goto n
	}
	y = 1
	z = c + y
	k = d - y
	l = 0
	A = l1 + y
	if base.B2i32(A&3 == l)|base.B2i32(k == l) == l {
		goto o
	}
	e = k
	g = A
	f = z
	j = base.B2i32(k != l)
b:
	if j == 0 {
		Q = f
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if as == 0 {
		goto p
	}
	if uint32(e) < 4 {
		u = e
		L = g
		v = f
		goto d
	}
	H = e
	s = g
	t = f
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(s)))
	ac = -2139062144
	if (16843008-I|I)&ac != ac {
		af = H
		ag = s
		ah = t
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(t))) = I
	J = 4
	ad = t + J
	ae = s + J
	K = H - J
	if 3 < uint32(K) {
		H = K
		s = ae
		t = ad
		goto q
	}
	u = K
	L = ae
	v = ad
d:
	if u == 0 {
		Q = v
		goto c
	}
	af = u
	ag = L
	ah = v
r:
	N = af
	O = ag
	w = ah
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ai)
	if ai == 0 {
		goto t
	}
	P = 1
	aj = w + P
	ak = N - P
	if ak != 0 {
		N = ak
		O = O + P
		w = aj
		goto s
	}
	Q = aj
c:
	h = 0
	i = Q
a:
	if h != 0 {
		goto u
	}
v:
	at = 0
	*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(at)
	al = x + 1
	goto i
k:
	u = d
	L = l1
	v = c
	goto d
l:
	e = d
	g = l1
	f = c
	j = W
	goto b
m:
	e = d
	g = l1
	f = c
	j = W
	goto b
n:
	h = d
	i = c
	goto a
o:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(Y)
	if Y == 0 {
		h = k
		i = z
		goto a
	}
	B = 2
	C = c + B
	n = d - B
	o = 0
	D = l1 + B
	if base.B2i32(D&3 == o)|base.B2i32(n == o) != o {
		e = n
		g = D
		f = C
		j = base.B2i32(n != o)
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	*(*uint8)(unsafe.Add(b, uint32(C))) = uint8(Z)
	if Z == 0 {
		h = n
		i = C
		goto a
	}
	p = 3
	E = c + p
	q = d - p
	r = 0
	F = l1 + p
	if base.B2i32(F&p == r)|base.B2i32(q == r) != r {
		e = q
		g = F
		f = E
		j = base.B2i32(q != r)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(aa)
	if aa == 0 {
		h = q
		i = E
		goto a
	}
	G = 4
	ab = d - G
	e = ab
	g = l1 + G
	f = c + G
	j = base.B2i32(ab != 0)
	goto b
p:
	h = e
	i = f
	goto a
t:
	h = N
	i = w
	goto a
u:
	base.MemoryFill(m, i, int32(0), h)
	goto v
}
func Fn20833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, j, h, k, d, e, l, i int32
	var n, o int64
	m.StepsLeft = b - 1
	c = Fn26283(m, l2)
	a = m.M
	b = m.StepsLeft
	f = c + 18
	if -17 <= c {
		goto a
	}
	if f != 0 {
		goto b
	}
	d = 0
c:
	if c != 0 {
		goto d
	}
e:
	e = d + c
	l = int32(*(*uint16)(unsafe.Add(a, _consts[149])))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(l)
	n = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	o = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	m.StepsLeft = b
	return i
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	h = m.T0[j].(func(*base.Module, int32, int32) int32)(m, g, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	if h != 0 {
		d = h
		goto c
	}
	m.StepsLeft = b
	return 64
f:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 6
d:
	base.MemoryCopy(m, d, l2, c)
	goto e
}
func Fn20843(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, f, k, l, v, g, n, o, h, p, w, x, y, q, c int32
	var r, s, t, z, i, A, B, C, D, j, E, F, G, d int32
	e = 0
	u = m.G0
	f = u - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+320))
	v = *(*int32)(unsafe.Add(a, uint32(k)+96))
	g = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if g == e {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if n == 0 {
		goto e
	}
	o = g + 20
	h = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.StepsLeft = b - 1
	y = Fn26276(m, x, 8550563)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto g
	}
	q = h + 4
	if uint32(q) < uint32(o+n<<2) {
		h = q
		goto f
	}
	c = 0
b:
	r = 0
	if base.B2i32(c == r)|base.B2i32(l == r) != 0 {
		d = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if t == 0 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+100))
	B = *(*int32)(unsafe.Add(a, uint32(i)+304))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	j = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, A, B+C*252, f+12)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if j != 0 {
		d = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	d = j
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
d:
	c = 0
	goto b
e:
	c = 0
	goto b
g:
	c = p
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn21041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, o, v, c, e, p, q, f, r, s, g, h, i, d, t, j int32
	var k, u, w, x, l int32
	n = 6
	o = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if o <= 0 {
		l = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	c = v - 8
	e = 1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = c + 12
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(f == 0)|base.B2i32(f != r) != 0 {
		j = f
		k = r
		goto b
	}
	s = 1
	g = q + s
	h = l1 + s
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d == 0 {
		j = d
		k = i
		goto b
	}
	t = 1
	if d == i {
		g = g + t
		h = h + t
		goto d
	}
	j = d
	k = i
b:
	u = j - k
	if o <= e {
		goto e
	}
	if u != 0 {
		c = p
		e = e + 1
		goto c
	}
e:
	if u != 0 {
		l = n
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if w != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
g:
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = x
	l = 0
a:
	m.StepsLeft = b
	return l
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
}
func Fn21097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, j, k, e, l, c, n, o, p, f, g, q, r, s, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d)+58)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(k) < uint32(i+j+1) {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if n != 0 {
		goto c
	}
d:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	s = r + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(s)
	h = 0
e:
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b - 1
	e = Fn20724(m, d, 1, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	if e != 0 {
		h = e
		goto e
	}
	goto b
f:
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	g = p + f<<3
	*(*int32)(unsafe.Add(a, uint32(g))) = (l1 + l1>>31 + 32768) & -65536 >> 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = (l2 + l2>>31 + 32768) & -65536 >> 16
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(o+f))) = uint8(q)
	goto d
}
func Fn21208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, d, e, i, j, k, f, c, l, h, n, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l3 >> (uint(g) % 32)
	d = l2 >> (uint(g) % 32)
	if d < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if e < d {
		goto c
	}
	if base.B2i32(b < 0)|base.B2i32(e < b) != 0 {
		f = e
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(b)>>3)))))
	if j<<(uint(b&7)%32)&128 == 0 {
		f = e
		c = d
		goto a
	}
b:
	return
a:
	if f < c {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	h = l + int32(uint32(c)>>3)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	o = n | int32(base.Ui32(int32(128))>>(uint(c&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(o)
	goto b
c:
	if b < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = k
	c = b
	goto a
}
func Fn21229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, F, h, i, j, c, G, k, l, H, n, I, o, p, q, d int32
	var J, r, s, R, K, t, L, u, v, w, e, N, x, y, S, O int32
	var z, P, A, B, C, f, Q, D, E, T int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if base.B2i32(g == 0)|base.B2i32(g != F) != 0 {
		k = g
		l = F
		goto a
	}
	h = l1 + 1
	i = 8812562
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c == 0 {
		k = c
		l = j
		goto a
	}
	G = 1
	if c == j {
		h = h + G
		i = i + G
		goto e
	}
	k = c
	l = j
a:
	if k-l == 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if base.B2i32(n == 0)|base.B2i32(n != I) != 0 {
		r = n
		s = I
		goto b
	}
	o = l1 + 1
	p = 8607800
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if d == 0 {
		r = d
		s = q
		goto b
	}
	J = 1
	if d == q {
		o = o + J
		p = p + J
		goto g
	}
	r = d
	s = q
b:
	if r-s == 0 {
		goto h
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if base.B2i32(t == 0)|base.B2i32(t != L) != 0 {
		x = t
		y = L
		goto c
	}
	u = l1 + 1
	v = 8411018
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if e == 0 {
		x = e
		y = w
		goto c
	}
	N = 1
	if e == w {
		u = u + N
		v = v + N
		goto i
	}
	x = e
	y = w
c:
	if x-y == 0 {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if base.B2i32(z == 0)|base.B2i32(z != P) != 0 {
		D = z
		E = P
		goto d
	}
	A = l1 + 1
	B = 8492841
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if f == 0 {
		D = f
		E = C
		goto d
	}
	Q = 1
	if f == C {
		A = A + Q
		B = B + Q
		goto k
	}
	D = f
	E = C
d:
	if D-E != 0 {
		goto l
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+70)) = uint8(T)
	m.StepsLeft = b
	return 0
f:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(uint32(H-33) < 4294967265) {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = H
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return 6
h:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(base.B2i32(R != K))
	m.StepsLeft = b
	return K
j:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(base.B2i32(S != O))
	m.StepsLeft = b
	return O
l:
	m.StepsLeft = b
	return 12
}
func Fn21241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, d, k, l, c, n, o, p, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)+168))
	if uint32(f) < uint32(l0+4) {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+168))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	d = i | j<<8
	if base.B2i32(uint32(l0+d) <= uint32(h))&base.B2i32(261 < uint32(d)) == 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(b, uint32(l1)+172))
	if l != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn20737(m, l1, 8)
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
	m.StepsLeft = a - 1
	Fn20737(m, l1, 8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	c = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+180))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c+(l0+6)))))
	if uint32(n) <= uint32(o) {
		goto j
	}
b:
	e = c + 1
	if e != 256 {
		c = e
		goto i
	}
	goto h
j:
	m.StepsLeft = a - 1
	Fn20737(m, l1, 16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, d, l, e, f, g, h, n, i, o, p, q int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l2 != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+356)))
		if k != 0 {
			d = 1447908440
		} else {
			d = 1986884728
		}
		f = 812
		g = 912
		h = d
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
		if l != 0 {
			e = 1213027416
		} else {
			e = 1752003704
		}
		f = 808
		g = 908
		h = e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	i = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, l1, c+12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return 0
	}
	if i == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+f))) = p
		q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0+g))) = q
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return i
}
func Fn21354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, d, q, k, e, g, r, s, h, c, i, l, n, j, t int32
	var o int32
	f = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = 1
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+8)))
	m.StepsLeft = a - 1
	g = Fn20776(m, l1, k, f, e+k, f, d+12)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if s == 0 {
		goto c
	}
	o = f
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return o
b:
	m.StepsLeft = a
	return 0
c:
	h = 0
	if e == h {
		j = h
		goto a
	}
	c = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*int8)(unsafe.Add(b, uint32(c+q))))
	if i == 0 {
		j = c
		goto a
	}
	if i < 32 {
		goto f
	}
	l = i
g:
	*(*uint8)(unsafe.Add(b, uint32(c+g))) = uint8(l)
	n = c + 1
	if e != n {
		c = n
		goto e
	}
	j = e
a:
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(j+g))) = uint8(t)
	o = g
	goto d
f:
	l = 63
	goto g
}
func Fn21465(m *base.Module, l0 int32) {
	a := m.M
	var b, l, c, d int32
	var e, n, i, f, g, h, o, j, p, k int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if l&8 != 0 {
		e = int64(*(*int32)(unsafe.Add(a, uint32(l0)+56)))
		n = int64(*(*int16)(unsafe.Add(a, uint32(b)+70)))
		i = e * n
		f = 63
		g = 32768
		h = 16
		c = 32
		d = -64
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (base.I32_wrap_i64(int64(uint64(i+i>>(uint(f)%64)+g)>>(uint(h)%64))) + c) & d
		o = int64(*(*int16)(unsafe.Add(a, uint32(b)+72)))
		j = e * o
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (base.I32_wrap_i64(int64(uint64(j+j>>(uint(f)%64)+g)>>(uint(h)%64))) + c) & d
		p = int64(*(*int16)(unsafe.Add(a, uint32(b)+74)))
		k = e * p
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (base.I32_wrap_i64(int64(uint64(k+k>>(uint(f)%64)+g)>>(uint(h)%64))) + c) & d
	} else {
	}
	return
}
func Fn21587(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	h := m.M
	var a, d, i, e, f, j, k, l, n, g, o, b int32
	a = 0
	d = int32(*(*uint8)(unsafe.Add(h, uint32(l0))))
	if uint32((d-58)&255) < 246 {
		b = a
		goto a
	}
	i = d
	e = a
	f = a
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 429496729 < uint32(e) {
		b = a
		goto a
	}
	j = i&255 - 48
	k = e * 10
	if uint32(k^-1) < uint32(j) {
		b = a
		goto a
	}
	l = j + k
	n = 1
	g = f + n
	o = int32(*(*uint8)(unsafe.Add(h, uint32(l0+f+n))))
	if 245 < uint32((o-58)&255) {
		i = o
		e = l
		f = g
		goto b
	}
	if base.B2i32(d == 48)&base.B2i32(g != 1) != 0 {
		b = a
		goto a
	}
	*(*int32)(unsafe.Add(h, uint32(l1))) = l
	b = l0 + g
a:
	m.StepsLeft = c
	return b
}
func Fn21644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, k, l, n, o, g, p, h, q, i, j, d, r int32
	if l1 < 134217728 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn21632(m, 16)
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
	e = 1
	if l1 <= e {
		goto d
	}
	c = l1
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = 2
	p = *(*int32)(unsafe.Add(b, _consts[157]))
	m.StepsLeft = a - 1
	h = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, f<<(uint(g)%32), c<<(uint(g)%32))
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = i >> 31
	if uint32(i^j-j) <= uint32(c) {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	d = h
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	m.StepsLeft = a
	return d
d:
	c = e
	goto e
f:
	k = *(*int32)(unsafe.Add(b, _consts[156]))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c<<2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		d = l
		goto b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn21866(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, e, d, f, k, l int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = l1 + 9
	if e == d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn21881(m, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto c
	}
	m.StepsLeft = b
	return
d:
	f = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if c == 0 {
		goto a
	}
	base.MemoryCopy(m, f, d, c)
	goto a
}
func Fn22068(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, e, o, p, q, f, r, g, s, t, u, h, i int32
	var j, v, c int32
	_ = n
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < k {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[158]))
	if l == 2 {
		goto c
	}
	n = 75676192
	e = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if o == e {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, _consts[158]))
	if q == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	if r != 1 {
		g = e
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return c
b:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[160]))
	if j == i {
		c = i
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	c = v
	goto a
c:
	h = *(*int32)(unsafe.Add(a, _consts[159]))
	if h <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto b
h:
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn22064(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = s
	m.StepsLeft = b - 1
	Fn22869(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[162])) = 14357
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[159])) = u
	*(*int32)(unsafe.Add(a, _consts[158])) = 2
	goto b
e:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(p)
	goto f
d:
	goto h
g:
	f = 1
	*(*int32)(unsafe.Add(a, _consts[158])) = f
	g = f
	goto d
i:
	m.StepsLeft = b
	return 0
}
func Fn22342(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, f, l, n, d, g, o, p, e, h, q, r int32
	_ = j
	i = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = i + 1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	j = Fn21981(m, c+60)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn23071(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn22778(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
e:
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if g != 0 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	Fn23071(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
k:
	m.StepsLeft = a - 1
	Fn22778(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto l
g:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h != 0 {
		goto m
	}
b:
	m.StepsLeft = a - 1
	Fn23071(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
m:
	m.StepsLeft = a - 1
	Fn22778(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, n, o, p, q, r, s, t, h, i, c, j, d, u, v int32
	var w, e, x, y, f, z, A, B, C, k int32
	_ = s
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	if l1 == 0 {
		goto f
	}
	g = 75676488
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[163]))
	if o != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if p == 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[163]))
	if r != 0 {
		goto b
	}
	s = 75676948
	t = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = g
	*(*int32)(unsafe.Add(a, _consts[165])) = t
	*(*int32)(unsafe.Add(a, _consts[163])) = g
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i <= 0 {
		goto a
	}
	c = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 0
	if c < d {
		e = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if u <= c {
		e = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+c<<2)))
	e = w
c:
	if e == l1 {
		goto j
	}
	k = c + 1
	if i != k {
		c = k
		goto i
	}
a:
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(q)
	goto h
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn23380(m, x, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		goto a
	}
k:
	m.StepsLeft = b
	return
}
func Fn22504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var n, d, e, o, f, g, h, p, c, i, q, j, r, k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if d&2 != 0 {
		e = l0 + 14
	} else {
		e = n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = base.I32_extend16_s(d)
	if f < 0 {
		g = o
	} else {
		g = f >> 5
	}
	h = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = p + l1<<3
	i = l1 - h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		j = l2 + h + q
		if uint32(j) < uint32(g) {
			r = int32(*(*uint16)(unsafe.Add(a, uint32(e+j<<1))))
			k = r
		} else {
			k = 65535
		}
		l = i + 1
		if l3 == k&65535 {
			c = c + 8
			i = l
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return l
}
func Fn22511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, l, n, o, e, f, g, h, p, q, r, i int32
	c = l1
	j = m.G0
	d = j - 16
	m.G0 = d
	if uint32(c) <= 16383 {
		goto a
	}
	e = int32(uint32(c) >> 16)
	if 1073676288 <= uint32(c) {
		goto b
	}
	f = c
	g = e | 16384
	h = 2
c:
	*(*uint16)(unsafe.Add(b, uint32(d)+12)) = uint16(f)
	p = g | l2<<15
	*(*uint16)(unsafe.Add(b, uint32(d)+10)) = uint16(p)
	m.StepsLeft = a - 1
	q = Fn22507(m, l0, d+10, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	i = q
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return i
a:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+60))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l2<<15|c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		i = n
		goto e
	}
d:
	m.StepsLeft = a
	return 0
b:
	*(*uint16)(unsafe.Add(b, uint32(d)+14)) = uint16(c)
	f = e
	g = 32767
	h = 3
	goto c
}
func Fn22535(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f <= b {
		d = 65535
	} else {
		g = 1
		e = b + g
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		c = int32(*(*uint16)(unsafe.Add(a, uint32(h+b<<(uint(g)%32)))))
		if base.B2i32(e == f)|base.B2i32(c&64512 != 55296) != 0 {
			d = c
		} else {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(h+e<<1))))
			if i&64512 != 56320 {
				d = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 2
				d = c<<10 + i - 56613888
			}
		}
	}
	return d
}
func Fn22536(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b <= f {
		d = 65535
	} else {
		g = 1
		e = b - g
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		c = int32(*(*uint16)(unsafe.Add(a, uint32(h+e<<(uint(g)%32)))))
		if base.B2i32(c&64512 != 56320)|base.B2i32(e <= f) != 0 {
			d = c
		} else {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(h+b<<1-4))))
			if i&64512 != 55296 {
				d = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - 2
				d = c + i<<10 - 56613888
			}
		}
	}
	return d
}
func Fn22596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d, g, h, e, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = 4
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(c+f)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+200)))
	m.StepsLeft = a - 1
	Fn22704(m, d, l1, l2, base.B2i32(g == 219), l3)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = c + 4
	if e != 80 {
		c = e
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, i, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l, 9)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, p, 10)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, s, 32, 127)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32, int32, int32))(m, v, 160, 255)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn22730(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	c := m.M
	var k, e, l, f, b, r, n, g, d, h, o, i, s, p, j, t int32
	var q int32
	k = l1
	e = l0 + 76
	l = int32(*(*int8)(unsafe.Add(c, uint32(l0)+75)))
	f = l
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f <= 0 {
			b = 7
		} else {
			b = f - 1
		}
		r = int32(*(*uint8)(unsafe.Add(c, uint32(e+b))))
		if r != k&255 {
			f = b
			continue
		}
		break
		break
	}
	n = b + 1
	if n != 8 {
		g = n
	} else {
		g = 0
	}
	if l != g {
		h = g
		i = b
		d = h
		o = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			s = int32(*(*uint8)(unsafe.Add(c, uint32(e+d))))
			*(*uint8)(unsafe.Add(c, uint32(o+e))) = uint8(s)
			p = d + 1
			if p != 8 {
				j = p
			} else {
				j = 0
			}
			t = int32(*(*int8)(unsafe.Add(c, uint32(l0)+75)))
			if j != t {
				h = j
				i = d
				d = h
				o = i
				continue
			}
			break
			break
		}
		q = d
	} else {
		q = b
	}
	*(*uint8)(unsafe.Add(c, uint32(q+e))) = uint8(k)
	m.StepsLeft = a
	return
}
func Fn22918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var i, e, r, j, b, s, n, f, o, p, k, t, g, h, q, c int32
	var u, l int32
	_ = t
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 < r {
		l = i
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		b = j - 1
		if j < 2 {
			c = b
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(e+j<<2-8)))
			if s <= l1 {
				c = b
			} else {
				n = int32(uint32(b) >> 1)
				if n == 0 {
					c = b
				} else {
					f = n
					o = b
					p = i
					for {
						d--
						if d < 0 {
							d = base.StepsOut(m, d)
						}
						k = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
						t = base.B2i32(l1 < k)
						if l1 < k {
							g = p
						} else {
							g = f
						}
						if l1 < k {
							h = f
						} else {
							h = o
						}
						q = int32(uint32(g+h) >> 1)
						if g != q {
							f = q
							o = h
							p = g
							continue
						}
						break
						break
					}
					c = h
				}
			}
		}
		if c&1 == 0 {
			l = i
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
			l = base.B2i32(l2 < u)
		}
	}
	m.StepsLeft = d
	return l
}
func Fn22928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, n, e, o, f, c, g, p, q, r, d, j, s, t, u int32
	var k, l, v int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if h <= 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn22896(m, l0, i, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if e == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if o <= 0 {
		goto c
	}
	f = e
	c = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	if c < g {
		d = g
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if p <= c {
		d = g
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)+12))
	r = *(*int32)(unsafe.Add(b, uint32(q+c<<2)))
	d = r
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if j != 0 {
		goto g
	}
e:
	m.StepsLeft = a - 1
	Fn22929(m, l0, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
h:
	k = c + 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	v = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if k < v {
		f = l
		c = k
		goto f
	}
c:
	m.StepsLeft = a
	return l0
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	s = Fn23383(m, j, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 0 <= s {
		goto h
	}
	goto e
	goto e
}
func Fn23076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, w, o, x, p, J, f, K, q, g, L, e, y, z, N int32
	var h, A, O, r, i, s, B, C, D, j, k, P, E, F, t, u int32
	var l, G, Q, v, n, H, I int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == d {
		goto c
	}
	w = 0
	if base.B2i32(c == w)|base.B2i32(d == w) != 0 {
		goto d
	}
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if x&1 != 0 {
		goto e
	}
	p = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o < p {
		goto f
	}
	f = o >> 5
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = base.I32_extend16_s(x)
	if q&2 != 0 {
		goto h
	}
	g = K
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q < 0 {
		goto j
	}
	e = q >> 5
k:
	y = 0
	if y < e {
		goto l
	}
	z = y
m:
	N = m.G0
	h = N - 16
	m.G0 = h
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if A&1 != 0 {
		n = 255
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = base.I32_extend16_s(A)
	if r < 0 {
		goto n
	}
	i = r >> 5
o:
	if p < i {
		goto p
	}
	s = i
q:
	B = i - s
	if f < B {
		goto r
	}
	C = B
s:
	D = 0
	if D <= f {
		goto t
	}
	j = D
u:
	if g != 0 {
		goto v
	}
	k = 0
w:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r&2 != 0 {
		goto x
	}
	E = P
y:
	F = s<<1 + E
	if g != 0 {
		goto z
	}
	t = 0
A:
	u = g + t<<1
	if F != u {
		goto B
	}
	if k < 0 {
		goto C
	}
	v = k
D:
	if j == v {
		goto b
	}
	n = int32(uint32(j-v)>>24) | 1
a:
	m.G0 = h + 16
	H = base.I32_extend8_s(n)
E:
	I = base.B2i32(H == 0)
F:
	m.StepsLeft = b
	return I
c:
	m.StepsLeft = b
	return 1
d:
	I = 0
	goto F
e:
	H = (o ^ -1) & 1
	goto E
f:
	f = J
	goto g
h:
	g = d + 6
	goto i
j:
	e = L
	goto k
l:
	z = e
	goto m
n:
	i = O
	goto o
p:
	s = p
	goto q
r:
	C = f
	goto s
t:
	j = C
	goto u
v:
	k = z
	goto w
b:
	n = 0
	goto a
x:
	E = c + 6
	goto y
z:
	t = e >> 31 & e
	goto A
B:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	m.StepsLeft = b - 1
	G = Fn23247(m, F, j, u, k, 65536, l, l, h+12)
	a = m.M
	b = m.StepsLeft
	if G == l {
		goto b
	}
	n = int32(uint32(G)>>24) | 1
	goto a
C:
	m.StepsLeft = b - 1
	Q = Fn23267(m, u+t<<1)
	a = m.M
	b = m.StepsLeft
	v = Q
	goto D
}
func Fn23139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, k, f, g, l, b, n, c, h, i, d int32
	e = 0
	if l2 != 0 {
		goto b
	}
c:
	d = 0
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		d = e
		goto a
	}
	if l0 != 0 {
		goto d
	}
	i = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f&-268435456 == 268435456 {
		goto f
	}
	c = 0
	h = e
g:
	if l1 != 0 {
		goto h
	}
i:
	if c != 0 {
		d = c
		goto a
	}
	i = 17
	goto e
f:
	g = f & 268435455
	if g != 0 {
		goto j
	}
	b = 25695480
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	c = b + 4
	h = n
	goto g
j:
	l = *(*int32)(unsafe.Add(a, uint32(k+20)+4))
	b = l + g<<2
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto i
}
func Fn23140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, k, f, g, l, b, n, h, c, i, d int32
	e = 0
	if l2 != 0 {
		goto b
	}
c:
	d = 0
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		d = e
		goto a
	}
	if l0 != 0 {
		goto d
	}
	i = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f&-268435456 == -536870912 {
		goto f
	}
	h = 0
	c = e
g:
	if l1 != 0 {
		goto h
	}
i:
	if c != 0 {
		d = c
		goto a
	}
	i = 17
	goto e
f:
	g = f & 268435455
	if g != 0 {
		goto j
	}
	b = 25695480
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	h = n
	c = b + 4
	goto g
j:
	l = *(*int32)(unsafe.Add(a, uint32(k+20)+4))
	b = l + g<<2
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto i
}
func Fn23166(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var s, P, b, t, u, v, w, d, x, e, f, y, z, j, g, k int32
	var Q, A, B, C, l, n, R, D, E, F, h, G, H, o, i, p int32
	var S, I, J, K, q, r, T, L, N, O int32
	s = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	d = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	e = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if e == f {
		goto c
	}
	y = 0
	if base.B2i32(e == y)|base.B2i32(f == y) != 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if z == 0 {
		l = f
		n = s
		goto a
	}
	j = z
	g = f
	k = e + 1
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Q != j&255 {
		goto f
	}
	A = 1
	B = g + A
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C != 0 {
		j = C
		g = B
		k = k + A
		goto e
	}
	l = B
	n = s
a:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = base.B2i32(R == n&255)
g:
	E = D
h:
	if E != 0 {
		goto i
	}
	O = 0
j:
	m.G0 = b + 32
	m.StepsLeft = c
	return O
c:
	E = 1
	goto h
d:
	D = 0
	goto g
f:
	l = g
	n = j
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	F = 0
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h == d {
		goto k
	}
	G = 0
	if base.B2i32(h == G)|base.B2i32(d == G) != 0 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		q = d
		r = F
		goto b
	}
	o = H
	i = d
	p = h + 1
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if S != o&255 {
		goto n
	}
	I = 1
	J = i + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != 0 {
		o = K
		i = J
		p = p + I
		goto m
	}
	q = J
	r = F
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	L = base.B2i32(T == r&255)
o:
	N = L
p:
	O = base.B2i32(N != 0)
	goto j
k:
	N = 1
	goto p
l:
	L = 0
	goto o
n:
	q = i
	r = o
	goto b
}
func Fn23323(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var h, c, i, d, e, j int64
	var k, l, q, n, f, o, p, r, g, s int32
	h = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if h < 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		c = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		l = base.I32_wrap_i64(c)
		q = int32(*(*uint16)(unsafe.Add(a, uint32(k+l<<1))))
		if q != 0 {
			n = base.I32_wrap_i64(c)
			i = c
			f = n<<1 + k + 2
			o = n
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				p = o + 1
				d = i + 1
				r = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
				if r != 0 {
					i = d
					f = f + 2
					o = p
					continue
				}
				break
				break
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
			e = d
			g = p
		} else {
			e = c
			g = l
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+80)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
		s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s & -3
		j = e
	} else {
		j = h
	}
	m.StepsLeft = b
	return j
}
func Fn23380(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, q, f, g, h, c, r, i, j, s, k, l, t, n, o int32
	var p, u int32
	if l1 < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d <= l1 {
		goto a
	}
	e = l1 << 2
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(e+q)))
	g = d - 1
	if uint32(l1) < uint32(g) {
		goto b
	}
	o = g
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = o
	if f == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if p == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	h = l1
	c = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = r + c
	j = 4
	s = *(*int32)(unsafe.Add(b, uint32(i+j)))
	*(*int32)(unsafe.Add(b, uint32(i))) = s
	k = 1
	l = h + k
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = t - k
	if l < n {
		h = l
		c = c + j
		goto e
	}
	o = n
	goto c
d:
	m.StepsLeft = a
	return
}
func Fn23480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, d, q int32
	if 22 < uint32(l1) {
		goto a
	}
	if int32(1)<<(uint(l1)%32)&7732864 != 0 {
		goto d
	}
	if l1 != 4 {
		goto a
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		d = l2
		goto b
	default:
	}
	if l2 == 2 {
		goto f
	}
	c = 13
g:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+260)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+148))
	m.StepsLeft = a - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = base.I32_div_s(c-f+i, int32(7))
	m.StepsLeft = a
	return k
d:
	q = *(*int32)(unsafe.Add(b, uint32(l1<<4+l2<<2)+uint32(_consts[166])))
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a
	return d
a:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+148))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	d = o
	goto b
e:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+260)))
	m.StepsLeft = a
	return base.B2i32(e == 1)
f:
	c = 7
	goto g
c:
	m.StepsLeft = a
	return 0
}
func Fn23696(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, c, w, x, y, z, A int32
	_, _, _, _, _, _, _, _, _, _ = d, f, h, j, l, o, q, s, u, z
	m.StepsLeft = a - 1
	d = Fn23018(m, l0+648)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn23018(m, l0+584)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn23018(m, l0+520)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn23018(m, l0+456)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn23018(m, l0+372)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn23018(m, l0+300)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn23018(m, l0+236)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn23018(m, l0+172)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn23018(m, l0+108)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if c != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	z = Fn24086(m, l0+12)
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
c:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+4))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23727(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, e, j, f, k, l, n, o, p, g, d, q, r, s int32
	var t int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn21879(m, 2848)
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
	o = Fn23679(m, e, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	d = *(*int32)(unsafe.Add(b, uint32(g)+744))
	if d != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(b, uint32(g)+744)) = o
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn23693(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+352)) = 0
	goto b
f:
	m.StepsLeft = a - 1
	k = Fn23694(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23071(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
e:
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, d, o, p, q, r, s int32
	var t, u, v, w int32
	_, _, _ = l, t, v
	e = m.G0
	c = e - 80
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+352))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 25347900
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+272))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn23024(m, l1, j)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = c + 8
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+156))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn24473(m, d, l1, q, 1, c+76)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn23026(m, l1, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn23018(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	m.StepsLeft = a
	return l1
b:
	m.StepsLeft = a - 1
	Fn23001(m, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn23844(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, d, g, h int32
	var i int64
	var j float64
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f <= 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return float64(0)
a:
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if e != 6 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	g = Fn26041(m, d, 25677832, 57574672, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	if g != 0 {
		c = d + 8
		goto c
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 3
	goto b
d:
	switch e - 1 {
	case 0:
	case 1, 4:
		goto h
	default:
		goto g
	}
	j = *(*float64)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a
	return j
h:
	i = *(*int64)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a
	return base.F64_convert_i64_s(i)
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 7
	m.StepsLeft = a
	return float64(0)
f:
	m.StepsLeft = a
	return float64(0)
}
func Fn24038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, o, p, e, f, g, d, h, q, r, s, i, j, k, l int32
	var t, u, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1<<4+l2<<2)+uint32(_consts[169])))
	b = u
a:
	m.G0 = c + 16
	return b
c:
	e = 1
	if uint32(e) < uint32(l2-3) {
		b = e
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[167]))
	d = *(*int32)(unsafe.Add(a, _consts[168]))
	h = c + 12
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q <= f {
		goto d
	}
	k = 2147483647
e:
	l = k
f:
	t = *(*int32)(unsafe.Add(a, _consts[170]))
	b = t - l
	goto a
b:
	if uint32(l2) < 2 {
		b = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[167]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b = p - 1
	goto a
d:
	if 0 <= d {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	l = 2147483647
	goto f
i:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(s+d<<2)))
	if i == -2147483391 {
		goto j
	}
	j = i >> 16
k:
	k = j
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if d < r {
		goto i
	}
	goto h
j:
	j = -1
	goto k
}
func Fn24057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, j, k, d, l, n, o, p, q, f, r, g, h, s int32
	_, _ = k, o
	m.StepsLeft = b - 1
	c = Fn21879(m, 284)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57565000
	m.StepsLeft = b - 1
	k = Fn23862(m, c+4)
	a = m.M
	b = m.StepsLeft
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 152
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 57571872
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	o = Fn23871(m, c+4, n, l1, 49, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if g < f {
		goto d
	}
	h = g >> 5
e:
	m.StepsLeft = b - 1
	Fn23890(m, q, 4099, f, -1, h, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return l0
d:
	h = r
	goto e
}
func Fn24331(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, i, j, k, l, c, g, h, e, n, o, p, q int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57579272
	f = l0 - 4
	*(*int32)(unsafe.Add(b, uint32(f))) = 57579248
	d = *(*int32)(unsafe.Add(b, uint32(l0)+428))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn24234(m, l0+20)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn23071(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	g = c - 4
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn23071(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	e = h<<6 + c + -64
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn23018(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != n {
		e = e + -64
		goto h
	}
	goto b
	goto b
}
func Fn24338(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, i, h, t, j, u, v, w, k, d, f, x int32
	var l, n, y, z, A, B, e, g, o, C int32
	_, _ = r, v
	p = m.G0
	c = p - 16
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if q&1 == 0 {
		goto f
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	h = l1 + 16
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	j = Fn23661(m, h, t, i, c+12, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	k = 8
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677624
	f = *(*int32)(unsafe.Add(a, uint32(c+k)))
	if f == 0 {
		goto h
	}
	l = -1
	n = base.B2i32(d == l)
	if n&0|base.B2i32(d < l) != 0 {
		goto b
	}
	if n|0 != 0 {
		goto i
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f+d<<1))))
	if y != 0 {
		goto b
	}
	e = d
	g = 8
c:
	if e <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	o = g | -32
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	r = Fn23012(m, l0, l1+80)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	v = Fn23006(m, l0, h, 3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
h:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	goto d
i:
	if d != -1 {
		e = d
		g = 8
		goto c
	}
	m.StepsLeft = b - 1
	A = Fn23267(m, f)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	e = A
	g = B
	goto c
b:
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
j:
	o = g&31 | e<<5
	goto k
}
func Fn24341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k, l, n, o, p, q, r int32
	_, _, _, _ = g, j, n, q
	e = m.G0
	c = e - 32
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	d = c + 16
	m.StepsLeft = a - 1
	j = Fn23660(m, i, d, 4, c+28)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if l <= 0 {
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn23590(m, l0)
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
	g = Fn23588(m, l0, l1+12)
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
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	n = Fn23587(m, l0, c+12, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = p
	goto b
}
func Fn24486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, k, l, c, n, o, e, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, f, E, h, F, g, G, H, I int32
	var J, K, L, N, O, P int32
	_, _ = w, O
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = i + j - 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l2, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	r = Fn22163(m, q, c, l1+8)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	t = Fn22163(m, s, c, l1+32)
	a = m.M
	b = m.StepsLeft
	if (r|t)&255 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	w = Fn22163(m, u, v, e+12)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = b - 1
	Fn24487(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < z {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A+B-1 == c+d {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	f = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l2, d+1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == f {
		goto g
	}
	h = f - c
	F = m.G0
	g = F - 16
	m.G0 = g
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	I = Fn22163(m, H, h, l1+8)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	K = Fn22163(m, J, h, l1+32)
	a = m.M
	b = m.StepsLeft
	if (I|K)&255 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	O = Fn22163(m, L, N, g+12)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = g + 16
	m.StepsLeft = b - 1
	Fn24487(m, l0, l1, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b
	return c
}
func Fn24512(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, R, S, an, ao, T, ap, U, aq, c, ar, V, d, e, W, X int32
	var Y, y, z, l, n, A, Z, B, C, o, p, D, aa, q, E, r int32
	var s, F, ab, G, ac, f, h, g, k, as, H, t, u, I, ad, J int32
	var ae, af, K, v, L, w, ag, ah, ai, N, O, x, aj, P, ak, al int32
	var Q, i, j int32
	if l0 == l1 {
		goto c
	}
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(am)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 0 {
		goto f
	}
	T = R
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = 0
	if base.B2i32(ap == U)|base.B2i32(U < T) != 0 {
		goto c
	}
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	m.StepsLeft = b - 1
	c = Fn21879(m, aq+1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c == 0 {
		goto i
	}
	V = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(V)
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = V + 1
	if (c^d)&3 != 0 {
		goto j
	}
	W = 0
	X = base.B2i32(e != W)
	if d&3 == W {
		goto k
	}
	if e == 0 {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
	if Y == 0 {
		goto m
	}
	y = 1
	z = c + y
	l = e - y
	n = 0
	A = d + y
	if base.B2i32(A&3 == n)|base.B2i32(l == n) == n {
		goto n
	}
	f = l
	h = A
	g = z
	k = base.B2i32(l != n)
b:
	if k == 0 {
		Q = g
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if as == 0 {
		goto o
	}
	if uint32(f) < 4 {
		v = f
		L = h
		w = g
		goto e
	}
	H = f
	t = h
	u = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = -2139062144
	if (16843008-I|I)&ad != ad {
		ag = H
		ah = t
		ai = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	J = 4
	ae = u + J
	af = t + J
	K = H - J
	if 3 < uint32(K) {
		H = K
		t = af
		u = ae
		goto p
	}
	v = K
	L = af
	w = ae
e:
	if v == 0 {
		Q = w
		goto d
	}
	ag = v
	ah = L
	ai = w
q:
	N = ag
	O = ah
	x = ai
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aj)
	if aj == 0 {
		goto s
	}
	P = 1
	ak = x + P
	al = N - P
	if al != 0 {
		N = al
		O = O + P
		x = ak
		goto r
	}
	Q = ak
d:
	i = 0
	j = Q
a:
	if i != 0 {
		goto t
	}
c:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn21881(m, S)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		T = ao
		goto g
	}
h:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	m.StepsLeft = b
	return
j:
	v = e
	L = d
	w = c
	goto e
k:
	f = e
	h = d
	g = c
	k = X
	goto b
l:
	f = e
	h = d
	g = c
	k = X
	goto b
m:
	i = e
	j = c
	goto a
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(Z)
	if Z == 0 {
		i = l
		j = z
		goto a
	}
	B = 2
	C = c + B
	o = e - B
	p = 0
	D = d + B
	if base.B2i32(D&3 == p)|base.B2i32(o == p) != p {
		f = o
		h = D
		g = C
		k = base.B2i32(o != p)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aa)
	if aa == 0 {
		i = o
		j = C
		goto a
	}
	q = 3
	E = c + q
	r = e - q
	s = 0
	F = d + q
	if base.B2i32(F&q == s)|base.B2i32(r == s) != s {
		f = r
		h = F
		g = E
		k = base.B2i32(r != s)
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ab)
	if ab == 0 {
		i = r
		j = E
		goto a
	}
	G = 4
	ac = e - G
	f = ac
	h = d + G
	g = c + G
	k = base.B2i32(ac != 0)
	goto b
o:
	i = f
	j = g
	goto a
s:
	i = N
	j = x
	goto a
t:
	base.MemoryFill(m, j, int32(0), i)
	goto c
}
func Fn24548(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, g, p, h, q, i, r, s, t, j, c, d, e, k, l int32
	var n, u, v, w int32
	var x, y int64
	_, _, _, _ = o, p, q, r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57564868
	if l0 != l1 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57584704
	if l0 != l1 {
		goto c
	}
d:
	m.StepsLeft = b
	return l0
a:
	f = 161
	m.StepsLeft = b - 1
	o = Fn26277(m, l0+f, l1+f)
	a = m.M
	b = m.StepsLeft
	g = 4
	m.StepsLeft = b - 1
	p = Fn26277(m, l0+g, l1+g)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	if l0 != l1 {
		goto e
	}
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+318)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+318)) = uint8(s)
	x = *(*int64)(unsafe.Add(a, uint32(l1)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = y
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+336)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+336)) = uint8(t)
	j = 338
	c = l0 + j
	d = l1 + j
	e = 3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	if k == 0 {
		goto h
	}
	l = 2
	n = 1
	if uint32(n) < uint32(e) {
		c = c + l
		d = d + l
		e = e - n
		goto g
	}
h:
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+344)) = uint16(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+337)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+337)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = w
	goto d
e:
	h = 161
	m.StepsLeft = b - 1
	q = Fn26277(m, l0+h, l1+h)
	a = m.M
	b = m.StepsLeft
	i = 4
	m.StepsLeft = b - 1
	r = Fn26277(m, l0+i, l1+i)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn24653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, e, f, g, j, h, k, l, n, o, p, q, r int32
	_, _ = o, q
	i = m.G0
	c = i + -64
	m.G0 = c
	d = 2
	*(*uint16)(unsafe.Add(b, uint32(l0)+8)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57586940
	e = 25677624
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if l1&32768 != 0 {
		goto c
	}
	f = 1
d:
	m.StepsLeft = a - 1
	g = Fn23653(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = g
	h = l0 + 4
	m.StepsLeft = a - 1
	k = Fn22919(m, g, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	o = Fn23024(m, h, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	q = Fn23018(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57587004
	m.G0 = c - -64
	m.StepsLeft = a
	return l0
c:
	f = d
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn23001(m, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, b int32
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
			n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			if n != o {
				b = c
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				if p != q {
					b = c
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
					if r != s {
						b = c
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
						u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
						if t != u {
							b = c
						} else {
							v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
							w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
							if v != w {
								b = c
							} else {
								x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
								y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
								b = base.B2i32(x == y)
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn24773(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, i, f, j, k, l, n, o, p, q, r, g, s, h, e, t int32
	var u, v, w, x, y, b int32
	var z, A int64
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k != o {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != q {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if base.B2i32(r == g) == base.B2i32(s != g) {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto b
	}
	if h != 0 {
		b = d
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if z != A {
		b = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = base.B2i32(x == y)
a:
	m.StepsLeft = c
	return b
b:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = c - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto c
	}
	b = d
	goto a
d:
	m.StepsLeft = c
	return 0
}
func Fn24856(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, i, j, k, l, h, e, n, o, p, g, q, r, s int32
	var t, u, v int32
	_ = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if f != d {
		goto e
	}
	e = f
f:
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if g != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	m.StepsLeft = b - 1
	t = Fn23018(m, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
e:
	if d != 0 {
		goto j
	}
	h = f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	e = h
	goto f
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(c)+80))
		h = l
		goto k
	}
a:
	m.StepsLeft = b
	return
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
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24857(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, i, j, k, l, h, e, n, o, p, g, q, r, s int32
	var t, u, v int32
	_ = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if f != d {
		goto e
	}
	e = f
f:
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if g != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	m.StepsLeft = b - 1
	t = Fn23018(m, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
e:
	if d != 0 {
		goto j
	}
	h = f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	e = h
	goto f
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(c)+80))
		h = l
		goto k
	}
a:
	m.StepsLeft = b
	return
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
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24996(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, v, f, g, d, h, r, i, s, w, t, x, b, j, y, k int32
	var u, l, n, z, o, p, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if f < 0 {
		goto c
	}
	g = f >> 5
d:
	if g <= l1 {
		q = l1
		goto a
	}
	d = l1
	h = e
	r = f
	i = l1 << 1
	s = g
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(d) < uint32(s) {
		goto f
	}
	b = 65535
g:
	j = 0
	if b < j {
		k = j
		goto b
	}
	if uint32(b) <= 255 {
		goto h
	}
	if 27 < uint32(b-8206) {
		k = j
		goto b
	}
	k = base.B2i32(uint32(b-8232) < 4294967272)
b:
	u = k
i:
	if u == 0 {
		q = d
		goto a
	}
	l = d + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if o < 0 {
		goto j
	}
	p = o >> 5
k:
	if l < p {
		d = l
		h = n
		r = o
		i = i + 2
		s = p
		goto e
	}
	q = l
a:
	m.StepsLeft = c
	return q
c:
	g = v
	goto d
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if r&2 != 0 {
		goto l
	}
	t = w
m:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(t+i))))
	b = x
	goto g
l:
	t = h + 6
	goto m
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))))
	u = int32(uint32(y)>>2) & 1
	goto i
j:
	p = z
	goto k
}
func Fn25032(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_, _, _, _, _, _ = n, p, r, t, v, x
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57601104
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn23345(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+460))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+464))
	if d != 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	n = Fn22904(m, l0+304)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn23018(m, l0+236)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn22904(m, l0+84)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn23369(m, l0+60)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn25002(m, l0+40)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn23392(m, l0+20)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return l0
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
func Fn25036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, h, i, j, k, l, n, e, f int32
	_ = i
	g = *(*int32)(unsafe.Add(b, uint32(l3)))
	if g <= 0 {
		goto c
	}
	f = -1
d:
	m.StepsLeft = a
	return f
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if 524288 <= d {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn21879(m, 88)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < k {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
b:
	m.StepsLeft = a - 1
	Fn23375(m, l0+60, c, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < n {
		goto g
	}
	e = d
h:
	f = e
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 15
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	i = Fn23012(m, c+4, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+80)) = -1
	*(*int64)(unsafe.Add(b, uint32(c)+72)) = 4294967297
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = l2
	goto b
g:
	e = -1
	goto h
}
func Fn25125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, d, j, k, l, e, n, o, p, f, q, r, s int32
	var t, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57602056
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	t = Fn25367(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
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
	goto e
f:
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
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto g
h:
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
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto i
}
func Fn25126(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, d, j, k, l, e, n, o, p, f, q, r, s int32
	var t, u, v int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57602056
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	t = Fn25367(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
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
	goto e
f:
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
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto g
h:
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
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto i
}
func Fn25140(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, f, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e int32
	var y float64
	_ = n
	d = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	f = 75679756
	h = *(*int32)(unsafe.Add(a, _consts[172]))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[172]))
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if j == 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[172]))
	if l != 0 {
		goto a
	}
	n = 75676948
	o = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = f
	*(*int32)(unsafe.Add(a, _consts[173])) = o
	*(*int32)(unsafe.Add(a, _consts[172])) = f
a:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if p == 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < r {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn25137(m, l0, l1, l2, c+16, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		e = d
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = y
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn25610(m, l3, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn25611(m, l3, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = 1
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(k)
	goto e
f:
	m.StepsLeft = b - 1
	Fn25123(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn25141(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, f, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e int32
	var y float64
	_ = n
	d = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	f = 75679756
	h = *(*int32)(unsafe.Add(a, _consts[172]))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[172]))
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if j == 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[172]))
	if l != 0 {
		goto a
	}
	n = 75676948
	o = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = f
	*(*int32)(unsafe.Add(a, _consts[173])) = o
	*(*int32)(unsafe.Add(a, _consts[172])) = f
a:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if p == 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < r {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn25142(m, l0, l1, l2, c+16, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		e = d
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = y
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn25610(m, l3, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn25611(m, l3, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = 1
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(k)
	goto e
f:
	m.StepsLeft = b - 1
	Fn25123(m, l0, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn25235(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, d, l, n, o, e, p, q, r, f, s, t, u int32
	var g, v, w, x int32
	var h int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57603928
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if f != 0 {
		goto i
	}
b:
	g = l0 + 120
	h = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = h
	m.StepsLeft = b - 1
	w = Fn25367(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return w
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto d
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25237(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, d, l, n, o, e, p, q, r, f, s, t, u int32
	var g, v, w, x, y int32
	var h int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57603928
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if f != 0 {
		goto i
	}
b:
	g = l0 + 120
	h = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = h
	m.StepsLeft = b - 1
	w = Fn25367(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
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
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25534(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, d, f, n, o, p, e, g, q, r, s, t, u, h int32
	var v, i, j, w, x int32
	var y, z float64
	_ = w
	m.StepsLeft = a - 1
	c = Fn26027(m, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l <= 0 {
		goto b
	}
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	if d < f {
		e = f
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n <= d {
		e = f
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = *(*int32)(unsafe.Add(b, uint32(o+d<<2)))
	e = p
c:
	y = *(*float64)(unsafe.Add(b, uint32(e)+8))
	if base.F64_ge(l2, y) != 0 {
		goto e
	}
f:
	g = d + 1
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g < q {
		d = g
		goto d
	}
b:
	m.StepsLeft = a - 1
	Fn23001(m, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
g:
	m.StepsLeft = a
	return l3
h:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+4)))
	if t&1 != 0 {
		goto i
	}
j:
	h = 0
	v = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	i = int32(*(*int16)(unsafe.Add(b, uint32(l3)+4)))
	if i < h {
		goto k
	}
	j = i >> 5
l:
	m.StepsLeft = a - 1
	w = Fn23015(m, l3, h, j, s, 0, -1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
e:
	z = *(*float64)(unsafe.Add(b, uint32(e)+16))
	if base.F64_gt(z, l2) != 0 {
		goto h
	}
	goto f
i:
	u = 2
	*(*uint16)(unsafe.Add(b, uint32(l3)+4)) = uint16(u)
	goto j
k:
	j = v
	goto l
}
func Fn25629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, d, j, k, l, n, o, p int32
	_ = j
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < e {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1+16)+32))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	h = Fn26276(m, f, g)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn21879(m, 224)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a - 1
	Fn23400(m, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l1
d:
	m.StepsLeft = a
	return l1
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = 57597828
	d = *(*int32)(unsafe.Add(b, uint32(l1)+220))
	m.StepsLeft = a - 1
	j = Fn21986(m, c+16, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+220)) = d
	if d != 0 {
		goto f
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n + 1
	m.StepsLeft = a - 1
	Fn23400(m, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
f:
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l + 1
	goto b
	goto b
}
func Fn25664(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, c, d, t, h, i, j, k, l, n, o float64
	var e, g, f, p, q int32
	r = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	s = *(*float64)(unsafe.Add(b, uint32(l0)))
	e = l0 + 28
	g = -120
	c = r
	d = s
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = *(*int32)(unsafe.Add(b, uint32(e)))
		if f != 0 {
			t = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[174])))
			p = f >> 31
			m.StepsLeft = a - 1
			h = Fn26199(m, t, base.F64_convert_i32_u(f^p-p))
			b = m.M
			a = m.StepsLeft
			if f < 0 {
				i = base.F64_mul(h, c)
				*(*float64)(unsafe.Add(b, uint32(l0)+8)) = i
				k = i
				l = d
			} else {
				j = base.F64_mul(h, d)
				*(*float64)(unsafe.Add(b, uint32(l0))) = j
				k = c
				l = j
			}
			*(*int32)(unsafe.Add(b, uint32(e))) = 0
			n = k
			o = l
		} else {
			n = c
			o = d
		}
		q = g + 8
		if q != 0 {
			e = e + 4
			g = q
			c = n
			d = o
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn25717(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, e, l, f, n, g, o, h, p, i, q, r int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+44))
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
j:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if g != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if h != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	if i != 0 {
		goto q
	}
b:
	m.StepsLeft = a - 1
	Fn21881(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn21881(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn21881(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn21881(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn21881(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = a - 1
	Fn21881(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn21881(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = a - 1
	Fn21881(m, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25737(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, h, i, j, f, k, l, g, n, o, p, q, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57612408
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d - e
	if d != e {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if h != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	Fn23071(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto h
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn21881(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	m.StepsLeft = b
	return l0
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn21881(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn22764(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	n = Fn22904(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if b == e {
		d = -1
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if e|c == 0 {
		goto b
	}
	f = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = f
	if base.B2i32(e == f)|base.B2i32(c&64512 != 55296) != 0 {
		d = c
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if g&64512 != 56320 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = b + 4
	d = c<<10 + g - 56613888
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = b
	return -1
}
func Fn25756(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	b := m.M
	var g, k, d, h, a, l, f, n, e, i, j int32
	if l1 <= 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+376))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+380))
	d = k
	h = l1 + 1
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d == g {
		goto b
	}
	a = d - 2
	*(*int32)(unsafe.Add(b, uint32(l0)+380)) = a
	if a == g {
		e = a
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
	if l&-1024 != 56320 {
		e = a
		goto a
	}
	f = d - 4
	n = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if n&64512 != 55296 {
		e = a
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+380)) = f
	e = f
a:
	i = 1
	j = h - i
	if uint32(i) < uint32(j) {
		d = e
		h = j
		goto c
	}
b:
	m.StepsLeft = c
	return
}
func Fn25794(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, e, g, d, h, i, j int32
	m.StepsLeft = b - 1
	Fn22869(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[175])) = 16725
	*(*int32)(unsafe.Add(a, _consts[176])) = 16812
	m.StepsLeft = b - 1
	c = Fn21879(m, 56)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, _consts[177])) = 0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < g {
		goto c
	}
	d = c + 4
	m.StepsLeft = b - 1
	Fn22776(m, d, 15384, 15385, 0, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < i) {
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 14262
	}
c:
	*(*int32)(unsafe.Add(a, _consts[177])) = c
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 14262
	m.StepsLeft = b
	return
}
func Fn25822(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, g, h, d, i, o, e, p, q, r, s, f, j, t int32
	var u, k, v, w, x int32
	_ = w
	c = 0
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1108)))
	if l == c {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+1104))
	if n == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+1112))
	if g <= 0 {
		goto a
	}
	h = g
	d = c
	i = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+1104))
	e = *(*int32)(unsafe.Add(b, uint32(o+d)))
	if e != 0 {
		goto e
	}
	f = h
f:
	j = i + 1
	if j < f {
		h = f
		d = d + 4
		i = j
		goto d
	}
a:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+1104))
	m.StepsLeft = a - 1
	Fn21881(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+1048))
	if k != 0 {
		goto g
	}
c:
	m.StepsLeft = a - 1
	w = Fn25815(m, l0+4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return l0
e:
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(b, uint32(l0)+1112))
		f = s
		goto f
	}
b:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn22778(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn25836(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, l, n, g, e, x, h, i, y, j, o, c, p, q, r, d int32
	var f, z, k, A, B, C, D, E, F, s, t, G, u, v int32
	_ = B
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if l < 0 {
		goto c
	}
	n = l >> 5
d:
	if 0 < n {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	n = w
	goto d
e:
	g = l0 + 8
	e = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if h < 0 {
		goto h
	}
	i = h >> 5
i:
	if uint32(i) <= uint32(e) {
		d = 65535
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h&2 != 0 {
		goto j
	}
	j = y
k:
	o = j + e<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto l
	}
	if e <= 0 {
		d = c
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if r&64512 != 55296 {
		d = c
		goto a
	}
	d = c + r<<10 - 56613888
a:
	f = d
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	k = Fn25825(m, z, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, k, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
o:
	if uint32(f) < 65536 {
		goto p
	}
	s = 2
q:
	t = s + e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if u < 0 {
		goto r
	}
	v = u >> 5
s:
	if t < v {
		e = t
		goto g
	}
	goto f
h:
	i = x
	goto i
j:
	j = l0 + 14
	goto k
l:
	p = e + 1
	if p == i {
		d = c
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j+p<<1))))
	if q&64512 != 56320 {
		d = c
		goto a
	}
	f = c<<10 + q - 56613888
	goto m
b:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	B = Fn22897(m, l1, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto o
p:
	s = 1
	goto q
r:
	v = G
	goto s
}
func Fn25837(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, l, n, g, e, x, h, i, y, j, o, c, p, q, r, d int32
	var f, z, k, A, B, C, D, E, F, s, t, G, u, v int32
	_ = B
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if l < 0 {
		goto c
	}
	n = l >> 5
d:
	if 0 < n {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	n = w
	goto d
e:
	g = l0 + 4
	e = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if h < 0 {
		goto h
	}
	i = h >> 5
i:
	if uint32(i) <= uint32(e) {
		d = 65535
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h&2 != 0 {
		goto j
	}
	j = y
k:
	o = j + e<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto l
	}
	if e <= 0 {
		d = c
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if r&64512 != 55296 {
		d = c
		goto a
	}
	d = c + r<<10 - 56613888
a:
	f = d
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	k = Fn25825(m, z, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, k, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
o:
	if uint32(f) < 65536 {
		goto p
	}
	s = 2
q:
	t = s + e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if u < 0 {
		goto r
	}
	v = u >> 5
s:
	if t < v {
		e = t
		goto g
	}
	goto f
h:
	i = x
	goto i
j:
	j = l0 + 10
	goto k
l:
	p = e + 1
	if p == i {
		d = c
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j+p<<1))))
	if q&64512 != 56320 {
		d = c
		goto a
	}
	f = c<<10 + q - 56613888
	goto m
b:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	B = Fn22897(m, l1, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto o
p:
	s = 1
	goto q
r:
	v = G
	goto s
}
func Fn25838(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, p, q, g, e, A, h, i, B, j, r, c, s, t, u, d int32
	var k, l, n, C, o, D, E, F, f, G, H, I, J, v, w, K int32
	var x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if p < 0 {
		goto c
	}
	q = p >> 5
d:
	if 0 < q {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	q = z
	goto d
e:
	g = l0 + 8
	e = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if h < 0 {
		goto h
	}
	i = h >> 5
i:
	if uint32(i) <= uint32(e) {
		d = 65535
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h&2 != 0 {
		goto j
	}
	j = B
k:
	r = j + e<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto l
	}
	if e <= 0 {
		d = c
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(r-2))))
	if u&64512 != 55296 {
		d = c
		goto a
	}
	d = c + u<<10 - 56613888
a:
	k = d
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	n = 0
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l)+1110)))
	o = k - C
	if o < n {
		f = n
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+1112))
	if D <= o {
		f = n
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+1104))
	F = *(*int32)(unsafe.Add(a, uint32(E+o<<2)))
	f = F
b:
	if f != 0 {
		goto n
	}
o:
	if uint32(k) < 65536 {
		goto p
	}
	v = 2
q:
	w = v + e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if x < 0 {
		goto r
	}
	y = x >> 5
s:
	if w < y {
		e = w
		goto g
	}
	goto f
h:
	i = A
	goto i
j:
	j = l0 + 14
	goto k
l:
	s = e + 1
	if s == i {
		d = c
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(j+s<<1))))
	if t&64512 != 56320 {
		d = c
		goto a
	}
	k = c<<10 + t - 56613888
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, f, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto o
	}
	m.StepsLeft = b
	return
p:
	v = 1
	goto q
r:
	y = K
	goto s
}
func Fn25854(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, l, n, g, e, x, h, i, y, j, o, c, p, q, r, d int32
	var f, z, k, A, B, C, D, E, F, s, t, G, u, v int32
	_ = B
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if l < 0 {
		goto c
	}
	n = l >> 5
d:
	if 0 < n {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	n = w
	goto d
e:
	g = l0 + 12
	e = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if h < 0 {
		goto h
	}
	i = h >> 5
i:
	if uint32(i) <= uint32(e) {
		d = 65535
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h&2 != 0 {
		goto j
	}
	j = y
k:
	o = j + e<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto l
	}
	if e <= 0 {
		d = c
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if r&64512 != 55296 {
		d = c
		goto a
	}
	d = c + r<<10 - 56613888
a:
	f = d
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	k = Fn25824(m, z, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, k, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
o:
	if uint32(f) < 65536 {
		goto p
	}
	s = 2
q:
	t = s + e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if u < 0 {
		goto r
	}
	v = u >> 5
s:
	if t < v {
		e = t
		goto g
	}
	goto f
h:
	i = x
	goto i
j:
	j = l0 + 18
	goto k
l:
	p = e + 1
	if p == i {
		d = c
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j+p<<1))))
	if q&64512 != 56320 {
		d = c
		goto a
	}
	f = c<<10 + q - 56613888
	goto m
b:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	B = Fn22897(m, l1, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto o
p:
	s = 1
	goto q
r:
	v = G
	goto s
}
func Fn25855(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, l, n, g, e, x, h, i, y, j, o, c, p, q, r, d int32
	var f, z, k, A, B, C, D, E, F, s, t, G, u, v int32
	_ = B
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if l < 0 {
		goto c
	}
	n = l >> 5
d:
	if 0 < n {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	n = w
	goto d
e:
	g = l0 + 8
	e = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if h < 0 {
		goto h
	}
	i = h >> 5
i:
	if uint32(i) <= uint32(e) {
		d = 65535
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h&2 != 0 {
		goto j
	}
	j = y
k:
	o = j + e<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto l
	}
	if e <= 0 {
		d = c
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if r&64512 != 55296 {
		d = c
		goto a
	}
	d = c + r<<10 - 56613888
a:
	f = d
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	k = Fn25824(m, z, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, k, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
o:
	if uint32(f) < 65536 {
		goto p
	}
	s = 2
q:
	t = s + e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if u < 0 {
		goto r
	}
	v = u >> 5
s:
	if t < v {
		e = t
		goto g
	}
	goto f
h:
	i = x
	goto i
j:
	j = l0 + 14
	goto k
l:
	p = e + 1
	if p == i {
		d = c
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j+p<<1))))
	if q&64512 != 56320 {
		d = c
		goto a
	}
	f = c<<10 + q - 56613888
	goto m
b:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	B = Fn22897(m, l1, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto o
p:
	s = 1
	goto q
r:
	v = G
	goto s
}
func Fn25860(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, p, q, g, e, A, h, i, B, j, r, c, s, t, u, d int32
	var k, l, n, C, o, D, E, F, f, G, H, I, J, v, w, K int32
	var x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if p < 0 {
		goto c
	}
	q = p >> 5
d:
	if 0 < q {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	q = z
	goto d
e:
	g = l0 + 12
	e = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if h < 0 {
		goto h
	}
	i = h >> 5
i:
	if uint32(i) <= uint32(e) {
		d = 65535
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h&2 != 0 {
		goto j
	}
	j = B
k:
	r = j + e<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto l
	}
	if e <= 0 {
		d = c
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(r-2))))
	if u&64512 != 55296 {
		d = c
		goto a
	}
	d = c + u<<10 - 56613888
a:
	k = d
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = 0
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l)+1110)))
	o = k - C
	if o < n {
		f = n
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+1112))
	if D <= o {
		f = n
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+1104))
	F = *(*int32)(unsafe.Add(a, uint32(E+o<<2)))
	f = F
b:
	if f != 0 {
		goto n
	}
o:
	if uint32(k) < 65536 {
		goto p
	}
	v = 2
q:
	w = v + e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	if x < 0 {
		goto r
	}
	y = x >> 5
s:
	if w < y {
		e = w
		goto g
	}
	goto f
h:
	i = A
	goto i
j:
	j = l0 + 18
	goto k
l:
	s = e + 1
	if s == i {
		d = c
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(j+s<<1))))
	if t&64512 != 56320 {
		d = c
		goto a
	}
	k = c<<10 + t - 56613888
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, f, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		goto o
	}
	m.StepsLeft = b
	return
p:
	v = 1
	goto q
r:
	y = K
	goto s
}
func Fn25958(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, f, n, c, o, g, p, e, h, i, j, q, r, s, t int32
	var u, k, v, w, x, y, z int32
	_ = r
	l = m.G0
	d = l - 80
	m.G0 = d
	m.StepsLeft = b - 1
	f = Fn21879(m, 76)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 57616064
	c = d + 16
	o = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	g = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn23267(m, g)
	a = m.M
	b = m.StepsLeft
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	i = h | -32
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
f:
	m.StepsLeft = b - 1
	j = Fn25993(m, f, c, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j))) = 57616120
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if u == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn25996(m, j, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = d + 80
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
c:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	goto f
d:
	i = h&31 | e<<5
	goto e
}
func Fn25991(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, d, k, f, l, n, o, g, h, p, q int32
	_ = l
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn21879(m, 148)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn25995(m, e, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 57617448
	f = 80
	m.StepsLeft = a - 1
	l = Fn23012(m, d+f, l0+f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	*(*int32)(unsafe.Add(b, uint32(d)+144)) = o
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	h = Fn22775(m, 15182, 14309, g, 7, c+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = h
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if !(0 < q) {
		*(*int32)(unsafe.Add(b, uint32(h)+20)) = 17011
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn26063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var j, b, c, e, k, f, h, l, n, g, i, o, p int32
	j = m.G0
	b = j - 256
	m.G0 = b
	if l4&73728|base.B2i32(l2 <= l3) != 0 {
		goto a
	}
	c = l2 - l3
	e = 256
	k = base.B2i32(uint32(c) < uint32(e))
	if uint32(c) < uint32(e) {
		goto b
	}
	f = e
c:
	if f != 0 {
		goto d
	}
e:
	if k == 0 {
		goto f
	}
	i = c
g:
	o = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if o&32 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn26244(m, b, i, l0)
	d = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
a:
	m.G0 = b + 256
	m.StepsLeft = a
	return
b:
	f = c
	goto c
d:
	base.MemoryFill(m, b, l1, f)
	goto e
f:
	h = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if l&32 == 0 {
		goto j
	}
k:
	g = h - 256
	if 255 < uint32(g) {
		h = g
		goto i
	}
	i = g
	goto g
j:
	m.StepsLeft = a - 1
	Fn26244(m, b, 256, l0)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto k
	}
h:
	m.StepsLeft = a
	return
}
func Fn26097(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, g, f int32
	m.StepsLeft = a - 1
	c = Fn26295(m, 40)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto a
	}
	f = 0
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a - 1
	d = Fn26295(m, 4096)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn26090(m, l0, d, 4096, 0, c+28)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 17592186044416
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	f = c
	goto b
c:
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
d:
	g = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn26296(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn26296(m, c)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[97])) = e
	m.StepsLeft = a
	return 0
}
func Fn26114(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, d, e, j, f, k, g int32
	var h, l, n int64
	i = m.G0
	b = i - 48
	m.G0 = b
	m.StepsLeft = c - 1
	d = Fn26103(m, l0, b+44, 75681264, 75681268, 1)
	a = m.M
	c = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(a, _consts[97])) = 44
		g = e
	} else {
		j = *(*int32)(unsafe.Add(a, _consts[96]))
		if l1 != 0 {
			h = 0
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
			l = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
			n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
			f = b + 8
		} else {
			f = 0
		}
		m.StepsLeft = c - 1
		k = Fn26099(m, d, j, f)
		a = m.M
		c = m.StepsLeft
		g = k
	}
	m.G0 = b + 48
	m.StepsLeft = c
	return g
}
func Fn26126(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, ab, A, g, B, h, C, D, i, E, c, p, F, q, G, H int32
	var I, r, s, J, t, K, j, L, d, k, l, ac, u, N, n, v int32
	var O, P, w, o, x, y, Q, R, z, S, T, U, V, W, X, ad int32
	var Y, Z, ae, aa, e int32
	f = 0
	ab = *(*int32)(unsafe.Add(b, _consts[14]))
	if ab == -1 {
		goto g
	}
h:
	if l0&3 == 0 {
		c = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto i
	}
	if A != 61 {
		goto j
	}
	k = l0
d:
	if l0 == k {
		goto k
	}
	l = k - l0
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l))))
	if ac != 0 {
		e = f
		goto c
	}
	u = *(*int32)(unsafe.Add(b, _consts[14]))
	if u == 0 {
		e = f
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(u)))
	if N == 0 {
		e = f
		goto c
	}
	n = N
	v = u + 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if O == 0 {
		goto n
	}
	P = 1
	w = l0 + P
	o = n
	x = l - P
	y = O
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 0
	R = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(x == Q)|(base.B2i32(y != R)|base.B2i32(R == Q)) != 0 {
		U = o
		V = y
		goto p
	}
	z = 1
	S = o + z
	T = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if T != 0 {
		w = w + z
		o = S
		x = x - z
		y = T
		goto o
	}
	U = S
	V = 0
p:
	W = U
	X = V
q:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	Y = X - ad
r:
	if Y == 0 {
		goto s
	}
e:
	aa = *(*int32)(unsafe.Add(b, uint32(v)))
	if aa != 0 {
		n = aa
		v = v + 4
		goto l
	}
	e = f
c:
	m.StepsLeft = a
	return e
g:
	m.StepsLeft = a - 1
	Fn26105(m)
	b = m.M
	a = m.StepsLeft
	goto h
b:
	k = d
	goto d
a:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	F = -2139062144
	if (16843008-p|p)&F != F {
		t = c
		goto f
	}
	q = c
	G = p
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G ^ 1027423549
	I = -2139062144
	if (16843008-H|H)&I != I {
		t = q
		goto f
	}
	r = q + 4
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	J = -2139062144
	if (16843008-s|s)&J == J {
		q = r
		G = s
		goto t
	}
	t = r
f:
	K = t - 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = K + 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if L == 0 {
		d = j
		goto b
	}
	if L != 61 {
		K = j
		goto u
	}
	d = j
	goto b
j:
	g = l0 + 1
	if g&3 == 0 {
		goto v
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(B == 0)|base.B2i32(B == 61) != 0 {
		d = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		goto w
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(C == 0)|base.B2i32(C == 61) != 0 {
		d = h
		goto b
	}
	D = 3
	i = l0 + D
	if i&D == 0 {
		goto x
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(E == 0)|base.B2i32(E == 61) != 0 {
		d = i
		goto b
	}
	c = l0 + 4
	goto a
i:
	k = l0
	goto d
v:
	c = g
	goto a
w:
	c = h
	goto a
x:
	c = i
	goto a
k:
	m.StepsLeft = a
	return 0
y:
	e = Z + 1
	goto c
m:
	Y = 0
	goto r
n:
	W = n
	X = 0
	goto q
s:
	Z = n + l
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if ae == 61 {
		goto y
	}
	goto e
	goto e
}
func Fn26131(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, h, i, d, b, o, j, p, q, k, e, l, n int32
	_ = p
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	if f == 0 {
		goto b
	}
	h = f
c:
	i = *(*int32)(unsafe.Add(a, _consts[179]))
	if i == 32 {
		goto d
	}
	k = h
	e = i
e:
	*(*int32)(unsafe.Add(a, _consts[179])) = e + 1
	l = k + e<<2
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l+132))) = n
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l0
	m.StepsLeft = c
	return n
b:
	g = 75681308
	*(*int32)(unsafe.Add(a, _consts[178])) = g
	h = g
	goto c
d:
	d = base.I32_wrap_i64(base.I64_extend_i32_u(int32(260)) * base.I64_extend_i32_u(int32(1)))
	m.StepsLeft = c - 1
	b = Fn26295(m, d)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	j = 0
	if base.B2i32(o&3 == j)|base.B2i32(d == j) != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), d)
a:
	if b != 0 {
		p = 75681300
		q = *(*int32)(unsafe.Add(a, _consts[178]))
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		*(*int32)(unsafe.Add(a, _consts[178])) = b
		k = b
		e = 0
		goto e
	}
	m.StepsLeft = c
	return -1
}
func Fn26152(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var s, f, b, t, u, h, i, j, k, v, w, l, n, c, d, o int32
	var p, q, r, g int32
	s = m.G0
	f = s - 400
	m.G0 = f
	b = f + 10
	t = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = h
	i = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(b)+130)) = j
	k = int32(*(*uint16)(unsafe.Add(a, _consts[185])))
	*(*uint16)(unsafe.Add(a, uint32(b)+134)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+195)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+199)) = uint16(k)
	v = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(b)+263)) = v
	w = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+325)) = h
	l = 0
	if l1 == l {
		g = l
		goto a
	}
	n = 65
	if uint32(n) <= uint32(l1) {
		goto b
	}
	c = l1
c:
	d = 0
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+(f+75)))))
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(o)
	if o == 0 {
		q = d
		goto e
	}
	p = d + 1
	if c != p {
		d = p
		goto d
	}
	q = c
e:
	if q != c {
		g = 0
		goto a
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+c-1))) = uint8(r)
	g = r
a:
	m.G0 = f + 400
	m.StepsLeft = e
	return g
b:
	c = n
	goto c
}
func Fn26206(m *base.Module, l0 float64) float64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	w := m.M
	var Z, g, l, x, y, aa, z, ab, A, B, C, ac, D, E int32
	var n, F, d, o, h, G, a, H, j, I, J, K, L, N, p, q float64
	var O, c, r, i, P, b, s, e, Q, R, S, T, U, t, V, W float64
	var X, k float64
	var u, v, Y int64
	Z = m.G0
	g = Z - 16
	m.G0 = g
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(l) <= 1072243195 {
		if uint32(l) < 1044381696 {
			k = l0
		} else {
			n = float64(0)
			x = 0
			u = base.I64_reinterpret_f64(l0)
			y = base.B2i32(uint64(u&9223372002495037440) < 4604249089280835585)
			if y == x {
				aa = base.B2i32(0 <= u)
				if 0 <= u {
					F = n
				} else {
					F = base.F64_neg(n)
				}
				d = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), F))
				o = float64(0)
				z = aa
			} else {
				d = l0
				o = n
				z = x
			}
			h = base.F64_mul(d, d)
			G = base.F64_mul(d, h)
			a = base.F64_mul(h, h)
			H = base.F64_add(base.F64_mul(G, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), o)), o))
			j = base.F64_add(d, H)
			if y == 0 {
				I = base.F64_convert_i32_s(int32(1))
				J = base.F64_add(d, base.F64_sub(H, base.F64_div(base.F64_mul(j, j), base.F64_add(j, I))))
				K = base.F64_sub(I, base.F64_add(J, J))
				if z != 0 {
					L = K
				} else {
					L = base.F64_neg(K)
				}
				N = L
			} else {
				N = j
			}
			k = N
		}
	} else {
		if 2146435072 <= uint32(l) {
			k = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = f - 1
			ab = Fn26179(m, l0, g)
			w = m.M
			f = m.StepsLeft
			p = *(*float64)(unsafe.Add(w, uint32(g)))
			q = *(*float64)(unsafe.Add(w, uint32(g)+8))
			A = ab & 1
			B = 0
			v = base.I64_reinterpret_f64(p)
			C = base.B2i32(uint64(v&9223372002495037440) < 4604249089280835585)
			if C == B {
				ac = base.B2i32(0 <= v)
				if 0 <= v {
					O = q
				} else {
					O = base.F64_neg(q)
				}
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(p)), base.F64_sub(float64(3.061616997868383e-17), O))
				r = float64(0)
				D = ac
			} else {
				c = p
				r = q
				D = B
			}
			i = base.F64_mul(c, c)
			P = base.F64_mul(c, i)
			b = base.F64_mul(i, i)
			s = base.F64_add(base.F64_mul(P, float64(0.3333333333333341)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), r)), r))
			e = base.F64_add(c, s)
			if C == 0 {
				E = 1
				Q = base.F64_convert_i32_s(E - A<<(uint(E)%32))
				R = base.F64_add(c, base.F64_sub(s, base.F64_div(base.F64_mul(e, e), base.F64_add(e, Q))))
				S = base.F64_sub(Q, base.F64_add(R, R))
				if D != 0 {
					T = S
				} else {
					T = base.F64_neg(S)
				}
				X = T
			} else {
				if A != 0 {
					U = base.F64_div(float64(-1), e)
					Y = -4294967296
					t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(U) & Y)
					V = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & Y)
					W = base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(t, base.F64_sub(s, base.F64_sub(V, c))), base.F64_add(base.F64_mul(t, V), float64(1)))), t)
				} else {
					W = e
				}
				X = W
			}
			k = X
		}
	}
	m.G0 = g + 16
	m.StepsLeft = f
	return k
}
func Fn26234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, c, h, l, n, o, i, p, j, q, k, r, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != c {
		goto d
	}
	i = f
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, p, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= j {
		e = j
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r | 32
	e = k
b:
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	h = g - c
	m.StepsLeft = b - 1
	l = Fn26234(m, l0, c, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if uint32(l) < uint32(h) {
		e = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn26287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var h, O, z, i, r, j, P, A, k, s, l, Q, t, n, u, o int32
	var R, B, C, b, c, g, D, S, p, v, T, E, F, G, H, w int32
	var I, x, e, f, q, J, U, K, L, y, N int32
	h = 0
	if base.B2i32(l0&3 == h)|base.B2i32(l1 == h) == h {
		goto d
	}
	b = l0
	c = l1
	g = base.B2i32(l1 != h)
b:
	if g == 0 {
		goto c
	}
	D = 0
	S = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if base.B2i32(D == S)|base.B2i32(uint32(c) < 4) == D {
		goto e
	}
	I = b
	x = c
f:
	if x == 0 {
		goto c
	}
	e = I
	f = x
a:
	q = e
	J = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(d, uint32(q))))
	if 0 == U {
		goto h
	}
	K = 1
	L = J - K
	if L != 0 {
		q = q + K
		J = L
		goto g
	}
c:
	y = 0
i:
	if y != 0 {
		goto j
	}
	N = l1
k:
	m.StepsLeft = a
	return N
d:
	O = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if O == 0 {
		goto l
	}
	z = 1
	i = l1 - z
	r = 0
	j = l0 + z
	if base.B2i32(j&3 == r)|base.B2i32(i == r) != 0 {
		b = j
		c = i
		g = base.B2i32(i != r)
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if P == 0 {
		e = j
		f = i
		goto a
	}
	A = 2
	k = l1 - A
	s = 0
	l = l0 + A
	if base.B2i32(l&3 == s)|base.B2i32(k == s) != 0 {
		b = l
		c = k
		g = base.B2i32(k != s)
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if Q == 0 {
		e = l
		f = k
		goto a
	}
	t = 3
	n = l1 - t
	u = 0
	o = l0 + t
	if base.B2i32(o&t == u)|base.B2i32(n == u) != 0 {
		b = o
		c = n
		g = base.B2i32(n != u)
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(d, uint32(o))))
	if R == 0 {
		e = o
		f = n
		goto a
	}
	B = 4
	C = l1 - B
	b = l0 + B
	c = C
	g = base.B2i32(C != 0)
	goto b
l:
	e = l0
	f = l1
	goto a
e:
	p = b
	v = c
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = *(*int32)(unsafe.Add(d, uint32(p)))
	E = T ^ 0
	F = -2139062144
	if (16843008-E|E)&F != F {
		e = p
		f = v
		goto a
	}
	G = 4
	H = p + G
	w = v - G
	if 3 < uint32(w) {
		p = H
		v = w
		goto m
	}
	I = H
	x = w
	goto f
h:
	y = q
	goto i
j:
	N = y - l0
	goto k
}
func Fn26395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, B, n, o, d, C, D, p, e, q, E, r, s, f int32
	var F, G, t, g, u, H, v, w, h, I, J, x, i, y, K, z int32
	var A, j, L, N int32
	if base.B2i32(l0 == 0)|0 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		goto b
	}
	c = l0
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn26276(m, 8717017, l)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto j
	}
	n = c + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		c = n
		l = o
		goto i
	}
b:
	d = 0
k:
	if d == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	C = Fn17094(m, d, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		m.StepsLeft = a
		return 0
	}
l:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p == 0 {
		goto c
	}
	e = l0
	q = p
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn26276(m, 8603564, q)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto n
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto m
	}
c:
	f = 0
o:
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	F = Fn17094(m, f, 8993497)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
j:
	d = c
	goto k
a:
	m.StepsLeft = a
	return 0
d:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	if t == 0 {
		goto e
	}
	g = l0
	u = t
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn26276(m, 8575377, u)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto q
	}
	v = g + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		g = v
		u = w
		goto p
	}
e:
	h = 0
r:
	if h == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	I = Fn17094(m, h, 8993497)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
n:
	f = e
	goto o
f:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x == 0 {
		goto g
	}
	i = l0
	y = x
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	K = Fn26276(m, 8472101, y)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto t
	}
	z = i + 20
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A != 0 {
		i = z
		y = A
		goto s
	}
g:
	j = 0
u:
	if j == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	L = Fn17068(m, j, 1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	m.StepsLeft = a
	return 0
q:
	h = g
	goto r
h:
	m.StepsLeft = a
	return 1
t:
	j = i
	goto u
}
func Fn26461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, e, n, o, p, f, q, g, r, s, t, h, u int32
	var c, i int32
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
	k = *(*int32)(unsafe.Add(a, _consts[158]))
	if k == 2 {
		goto b
	}
	l = 75676192
	e = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if n == e {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, _consts[158]))
	if p == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[158]))
	if q != 1 {
		g = e
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = *(*int32)(unsafe.Add(a, _consts[160]))
	c = u
	goto e
b:
	h = *(*int32)(unsafe.Add(a, _consts[159]))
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
	r = Fn22064(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = r
	m.StepsLeft = b - 1
	Fn22869(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[162])) = 14357
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[159])) = t
	*(*int32)(unsafe.Add(a, _consts[158])) = 2
	goto a
h:
	m.StepsLeft = b - 1
	Fn22546(m, 28, 14842)
	a = m.M
	b = m.StepsLeft
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(o)
	goto i
c:
	goto k
j:
	f = 1
	*(*int32)(unsafe.Add(a, _consts[158])) = f
	g = f
	goto c
l:
	m.StepsLeft = b
	return 0
f:
	i = l1 + c
	goto g
}
func Fn26540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, h, d, e, f, o, c, p, q, r, g int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	d = n * 24
	e = h
	f = h + 20
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if o != 0 {
		goto e
	}
f:
	g = 24
	d = d - g
	e = e + g
	f = f + g
	goto d
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9609(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if p&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn9677(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 1
	goto h
}
func Fn26557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if uint32(l3) < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= uint32(l14) {
		goto c
	}
	if uint32(l0) < 19968 {
		a = 65535
		goto a
	}
	if uint32(l0) < uint32(l6) {
		goto d
	}
	if uint32(l0) < uint32(l4) {
		a = 65535
		goto a
	}
	if l0 == l3 {
		a = 65535
		goto a
	}
	b = l2
	c = l1
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-l13) < uint32(l12) {
		goto e
	}
	if uint32(l0) <= uint32(l9) {
		a = 65535
		goto a
	}
	b = l8
	c = l7
	goto b
e:
	b = l11
	c = l10
	goto b
d:
	b = l5
	c = -39936
	goto b
}
func Fn26575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var g, h, b, e, d, i, f, j, k, l, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = g
	e = h
	d = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(g+h) <= uint32(b) {
			break
		}
		i = l2 + d
		if uint32(l2+l3<<2) <= uint32(i) {
			break
		}
		f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		if 160 <= uint32(f) {
			j = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1+l4))))
			if j != 0 {
				k = j
			} else {
				k = -1
			}
			l = k
		} else {
			l = f
		}
		n = 1
		*(*int32)(unsafe.Add(a, uint32(i))) = l
		b = b + n
		e = e - n
		d = d + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
