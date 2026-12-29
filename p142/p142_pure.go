package p142

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p136"
	"math"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, f, e, l, n, o, p, g, c, q, r, s, t, d, h int32
	var i int32
	var u int64
	_, _ = l, q
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch j {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 5:
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	h = d
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(h) {
		goto g
	}
h:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = s + 4
	goto a
d:
	p = m.G0
	g = 16
	c = p - g
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	q = Fn47(m, l0, c+8)
	a = m.M
	b = m.StepsLeft
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + g
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = r + base.I32_wrap_i64(u)
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = o + 8
	goto a
b:
	k = m.G0
	f = 16
	e = k - f
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	l = Fn47(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + f
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = n
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto h
}
func Fn107(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, d, g, h, i, j, k, l int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	h = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	m.StepsLeft = c - 1
	j = Fn9652(m, g, 8824740, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return
	}
	if j != -1 {
		*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(i)
		l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
		*(*uint8)(unsafe.Add(a, uint32(d-4))) = uint8(h)
		*(*int32)(unsafe.Add(a, uint32(d-8))) = l
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, d, k, e, l, n, f, o, p, q, r, s int32
	var t int32
	_ = q
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn172(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	l = Fn11441(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	f = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn174(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	i = Fn11438(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(b, uint32(l1))) = i
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn178(m, d, c, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	q = Fn11486(m, p, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+8))
	f = s
	goto c
}
func Fn267(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, d, e, k, c, l, n, o, p, q, f, r int32
	_ = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	i = Fn11441(m, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = e
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(e+k<<5) {
		goto d
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	o = Fn11486(m, n, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if q == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
b:
	c = c + 32
	goto c
}
func Fn279(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, j, k, c, f, l, n, o, e, p, q, r, g, s int32
	var t, u, v, w, x int32
	var y, z int64
	_ = v
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = k - 80
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	n = Fn11441(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a - 1
	e = Fn172(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if q == 1 {
		goto d
	}
	g = 278
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if s != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn174(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	base.MemoryCopy(m, int32(75552032), c+8, int32(48))
	r = *(*int32)(unsafe.Add(b, uint32(c)+72))
	*(*int32)(unsafe.Add(b, _consts[3])) = r
	y = *(*int64)(unsafe.Add(b, uint32(c)+64))
	*(*int64)(unsafe.Add(b, _consts[4])) = y
	z = *(*int64)(unsafe.Add(b, uint32(c)+56))
	*(*int64)(unsafe.Add(b, _consts[5])) = z
	g = 279
	goto b
e:
	m.StepsLeft = a - 1
	Fn178(m, e, d, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	v = Fn11486(m, u, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn289(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, t int32
	var f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn9652(m, h, 8882372, c)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 8
	n = *(*int32)(unsafe.Add(a, uint32(l-d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-d)))
	m.StepsLeft = b - 1
	e = Fn229(m, n, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	m.StepsLeft = b - 1
	s = Fn454(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	f = 776
	goto e
}
func Fn293(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, t int32
	var f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn9652(m, h, 8882372, c)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 8
	n = *(*int32)(unsafe.Add(a, uint32(l-d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-d)))
	m.StepsLeft = b - 1
	e = Fn228(m, n, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	m.StepsLeft = b - 1
	s = Fn454(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	f = 776
	goto e
}
func Fn317(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, t int32
	var f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn9652(m, h, 8882372, c)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 8
	n = *(*int32)(unsafe.Add(a, uint32(l-d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-d)))
	m.StepsLeft = b - 1
	e = Fn230(m, n, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	m.StepsLeft = b - 1
	s = Fn454(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	f = 776
	goto e
}
func Fn319(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, t int32
	var f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn9652(m, h, 8882372, c)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 8
	n = *(*int32)(unsafe.Add(a, uint32(l-d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-d)))
	m.StepsLeft = b - 1
	e = Fn227(m, n, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	m.StepsLeft = b - 1
	s = Fn454(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	f = 776
	goto e
}
func Fn370(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, t int32
	var f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn9652(m, h, 8882372, c)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 8
	n = *(*int32)(unsafe.Add(a, uint32(l-d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-d)))
	m.StepsLeft = b - 1
	e = Fn228(m, n, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	m.StepsLeft = b - 1
	s = Fn472(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	f = 776
	goto e
}
func Fn371(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, t int32
	var f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn9652(m, h, 8882372, c)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 8
	n = *(*int32)(unsafe.Add(a, uint32(l-d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-d)))
	m.StepsLeft = b - 1
	e = Fn229(m, n, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	m.StepsLeft = b - 1
	s = Fn472(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	f = 776
	goto e
}
func Fn372(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, t int32
	var f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn9652(m, h, 8882372, c)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 8
	n = *(*int32)(unsafe.Add(a, uint32(l-d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-d)))
	m.StepsLeft = b - 1
	e = Fn227(m, n, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	m.StepsLeft = b - 1
	s = Fn472(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	f = 776
	goto e
}
func Fn373(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, t, u, d, e, k, l, h, v, n, o, f, g, w, p int32
	var i, c, x, y, j, z, q, A int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t-8)))
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(k) <= uint32(e) {
		i = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != k {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	i = v + 0
a:
	c = i
g:
	if c == 0 {
		goto h
	}
b:
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if q&65280 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
i:
	m.StepsLeft = b
	return
j:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = 5
	f = n + h<<(uint(o)%32)
	g = h
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n+l<<(uint(o)%32)) <= uint32(f) {
		i = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if w != 0 {
		goto l
	}
	p = g
m:
	f = f + 32
	g = p
	goto k
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(h) <= uint32(e) {
		goto j
	}
	goto f
l:
	if e != g {
		p = g + 1
		goto m
	}
	c = f
	goto g
h:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Fn170(m, x, 8687185, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn377(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, t int32
	var f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn9652(m, h, 8882372, c)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 8
	n = *(*int32)(unsafe.Add(a, uint32(l-d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-d)))
	m.StepsLeft = b - 1
	e = Fn230(m, n, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	m.StepsLeft = b - 1
	s = Fn472(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	f = 776
	goto e
}
func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, k, d, l, n, o, p, q, f, e, r int32
	var s, t int64
	if l2 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	c = Fn9583(m, 1, 88)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11662(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 57640592
	d = i - 80
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	n = Fn172(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	if p == 1 {
		goto c
	}
	f = 278
d:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	m.StepsLeft = b
	return c
b:
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn170(m, g, 8774782, 0)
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
	base.MemoryCopy(m, int32(75552032), d+8, int32(48))
	q = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, _consts[3])) = q
	s = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, _consts[4])) = s
	t = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, _consts[5])) = t
	f = 279
	goto d
}
func Fn496(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, e, f, h, k, c, i, l, j, n, o, p int32
	g = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = g
	f = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if uint32(k) <= uint32(e) {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(h+f)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	j = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		goto a
	}
	if i&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	e = e + 1
	f = f + 4
	goto c
d:
	m.StepsLeft = a - 1
	Fn9527(m, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9527(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn26301(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return
}
func Fn519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, i, j, k, l, n, o, p, q int32
	var d float64
	e = *(*int32)(unsafe.Add(b, uint32(l2)+uint32(_consts[10])))
	if e == 36 {
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(b, uint32(i)+128)))
	if j != 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9679(m, l2+81952, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	d = Fn26260(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(o)+128)))
	if p != 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn9680(m, l2+81952, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	f = *(*int32)(unsafe.Add(b, uint32(l2)+uint32(_consts[11])))
	g = *(*int32)(unsafe.Add(b, uint32(l2)+uint32(_consts[12])))
	m.StepsLeft = a - 1
	c = Fn598(m, f, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	goto c
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return
}
func Fn520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k int32
	var l int64
	c = *(*int32)(unsafe.Add(b, uint32(l2)+uint32(_consts[10])))
	if c != 43 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(l2)+uint32(_consts[12])))
	if l != 2 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+uint32(_consts[13]))))
	if d != 79 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+uint32(_consts[14]))))
	if e == 75 {
		goto c
	}
a:
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f)+128)))
	if g != 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9679(m, l2+81952, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(b, uint32(i)+128)))
	if j != 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9679(m, l2+81952, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	default:
	}
	i = *(*int64)(unsafe.Add(b, _consts[15]))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = i
	m.StepsLeft = a - 1
	Fn516(m, c, l1, l2, c+8)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
d:
	k = *(*int64)(unsafe.Add(b, _consts[15]))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = k
	m.StepsLeft = a - 1
	Fn523(m, l1, l2, 1, 291, c+24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
c:
	j = *(*int64)(unsafe.Add(b, _consts[15]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = j
	m.StepsLeft = a - 1
	Fn523(m, l1, l2, 1, 290, c+16)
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
func Fn617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, l, n, o, e, p, f, q, r, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn605(m, l0, c+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn606(m, l1, base.I64_extend_i32_s(d))
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn607(m, l0, l1, d, 3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+9)))
	if o == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	f = p - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	if f != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn12036(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	g = 0
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	g = l1
	goto d
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p int32
	var d, q, r int64
	_ = o
	e = m.G0
	b = e - 32
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	f = Fn605(m, l2, b+12)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if 0 <= f {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if k == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	o = Fn11487(m, n, b+16)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
b:
	q = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = c - 1
	i = Fn653(m, b+16, l2, q, h)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 <= i {
		goto d
	}
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = r
	goto f
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, f, j, k, l, n, o, p, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	if int32(1)<<(uint(e)%32)&45 != 0 {
		d = 0
		goto b
	}
	if e == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn4858(m, l3, l1, l2, 1, 512)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = base.B2i32(o == 0)
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	h = Fn8401(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	m.StepsLeft = a - 1
	f = Fn8409(m, l3, c+12, l1+l2, c+8)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
c:
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8402(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		d = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn12037(m, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn702(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, d, j, f, k, l, e, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if c != h {
		goto b
	}
	if c == 0 {
		d = 8
		goto a
	}
	if uint32(c) <= 32767 {
		d = c << 1
		goto a
	}
	d = c + 4096
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	m.StepsLeft = b - 1
	f = Fn9576(m, j, d<<4)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	e = l
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = e + 1
	m.StepsLeft = b
	return g + e<<4
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	e = c
	g = i
	goto d
c:
	m.StepsLeft = b
	return 0
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, j, k, l, n, e, o, f, p int32
	m.StepsLeft = a - 1
	c = Fn11870(m, l2)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = c + 16
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if h&64 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn9585(m, d, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = k
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	f = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn26301(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 1
}
func Fn780(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, c, h, i, j, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto b
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+128)))
	if d&2 != 0 {
		goto c
	}
	if d&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	i = Fn10159(m, h, 8408790, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b
	return
}
func Fn782(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn733(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9613(m)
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
	f = *(*int32)(unsafe.Add(b, uint32(e)+8))
	c = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	d = Fn9575(m, c&-8+24)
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
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+g))) = uint8(l)
	m.StepsLeft = a
	return
d:
	base.MemoryCopy(m, g, f+16, c)
	goto e
}
func Fn1073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, j, k, d, e, f, l, n, o, p, q, h, r, s int32
	_ = o
	g = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	j = Fn11438(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	d = 0
	e = g
	f = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e < l {
		goto c
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = Fn10207(m, n+f, l2, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(q+d)))
	r = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Fn9671(m, l1, h+16, r, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = d + 4
	e = e + 1
	f = f + 16
	goto b
}
func Fn1101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, o, p, d, e, f, v, g, h, w, i, j, k, q, r, s int32
	var l, t, n, x, u int32
	c = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c < o {
		goto c
	}
	p = c
d:
	d = p
	e = c
	f = c
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto f
	}
	u = 0
g:
	m.StepsLeft = a
	return u
c:
	p = o
	goto d
a:
	d = d - 1
	e = e + 4
	f = f - 16
	goto e
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(v+e)))
	if g != l1 {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	u = x - f
	goto g
h:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h != w {
		goto a
	}
	i = 0
	if h == i {
		n = i
		goto b
	}
	j = l1 + 16
	k = g + 16
	q = h
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if r == s {
		goto k
	}
	n = r - s
b:
	if n != 0 {
		goto a
	}
	goto i
k:
	l = 1
	t = q - l
	if t != 0 {
		j = j + l
		k = k + l
		q = t
		goto j
	}
	n = i
	goto b
}
func Fn1122(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var d, k, l, n, e, c, o, f, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = n
	c = l
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			o = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
			if o == 0 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(c)))
				if f == 0 {
				} else {
					g = *(*int32)(unsafe.Add(a, uint32(f)))
					h = 0
					*(*uint16)(unsafe.Add(a, uint32(g)+128)) = uint16(h)
					*(*uint8)(unsafe.Add(a, uint32(g)+77)) = uint8(h)
				}
			}
			e = e - 1
			c = c + (k<<1&8 ^ 24)
			continue
		}
		break
		break
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+128)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(i)+77)) = uint8(j)
	m.StepsLeft = b
	return
}
func Fn1406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, i, j, e, k, f, l, n, o, d, g, h, p int32
	var q, r int64
	m.StepsLeft = c - 1
	b = Fn9583(m, 1, 36)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto c
	}
b:
	m.StepsLeft = c - 1
	Fn11970(m, b+8, 13)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = o
	g = n
d:
	h = d + g
	q = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(h)+5)) = q
	r = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 13
	m.StepsLeft = c - 1
	Fn1407(m, b, l1, l2)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = c
		return b
	}
a:
	m.StepsLeft = c
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 13 < uint32(k-f) {
		d = f
		g = e
		goto d
	}
	goto b
	goto b
}
func Fn1418(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, d, l, c, e, n, o, p, f, q int32
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	switch g - 3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 3:
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn11870(m, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = d
	e = d
f:
	m.StepsLeft = a - 1
	Fn1409(m, l0, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	f = p - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = 0
	e = k
	goto f
d:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn1410(m, l0, i)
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
	Fn1407(m, l0, 8991827, 1)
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
}
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, e, q, f, c, r, s, g, h, t, i, j, k, l, u int32
	var n, o, v, w int32
	d = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != d {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn9632(m, c, g)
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
	i = c
	j = 9
	k = g
	l = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, j, k, 0, l, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	o = Fn1406(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1409(m, o, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
c:
	e = 1
	m.StepsLeft = a - 1
	Fn9614(m, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		f = 0
		i = f
		j = d
		k = 0
		l = f
		goto e
	}
a:
	m.StepsLeft = a
	return 0
d:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	n = s
	goto b
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, l, g, h, c, n, i, o, e, f, p, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(d) < 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if l&8 == 0 {
		goto c
	}
	g = d
	h = 10
d:
	c = 0
	m.StepsLeft = a - 1
	Fn9615(m, h, g, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	j = c
e:
	m.StepsLeft = a
	return j
c:
	m.StepsLeft = a - 1
	i = Fn1406(m, l2, 8882113, 4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = d
	f = l0 + 48
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		j = i
		goto e
	}
	m.StepsLeft = a - 1
	Fn1418(m, i, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = e - 1
	f = f + 16
	goto f
b:
	m.StepsLeft = a - 1
	Fn9614(m, 0, -1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		g = 0
		h = 1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn1518(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, n, c, d, f, h, o, p, q, i, j, e, k, r, s int32
	var t int32
	g = 0
	l = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = n
	d = g
	f = l
	h = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		m.StepsLeft = a
		return
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if o&4 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+20))
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	i = q
	j = d
	e = p
	k = c + 24
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if r == 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn1410(m, l0, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
a:
	c = k
	d = j
	f = f - 1
	h = e
	goto b
c:
	i = d
	j = d + 1
	e = h
	k = c + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn1409(m, l0, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
f:
	m.StepsLeft = a
	return
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, o, g, p, c, q, r, h, i, s, j, k, l, n, t int32
	var d, u, v int32
	e = 0
	f = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != f {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9632(m, c, h)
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
	j = c
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn620(m, l2, d+16, u, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9614(m, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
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
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	d = r
	goto b
}
func Fn1703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, c, v, j, w, b, k, g, d, l, n, h, i, e, o, p int32
	var q, r, x, s, y, t, u, z int32
	var A, B, C, D int64
	f = 3
	c = l4 + int32(uint32(l2)>>(uint(f)%32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = -1
	w = v & int32(int64(j<<(uint(l2&7)%32))^int64(j))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	b = l1 - l0
	k = 1
	g = l2 + k
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	d = l2 + f
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	l = l4 + int32(uint32(g)>>(uint(f)%32))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(b) < 1048577 {
		n = 5
	} else {
		n = 6
	}
	if uint32(b) < 65537 {
		h = 4
	} else {
		h = n
	}
	i = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = B | base.I64_extend_i32_u(h-4)<<(uint(base.I64_extend_i32_u(g&i))%64)
	e = d + h<<2
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	o = 3
	p = l4 + int32(uint32(d)>>(uint(o)%32))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 1
	*(*int64)(unsafe.Add(a, uint32(p))) = C | base.I64_extend_i32_u(b-q)<<(uint(base.I64_extend_i32_u(d&i))%64)
	*(*int32)(unsafe.Add(a, uint32(l3))) = e + q
	r = l4 + int32(uint32(e)>>(uint(o)%32))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int64)(unsafe.Add(a, uint32(r))) = D | base.I64_extend_i32_u(k)<<(uint(base.I64_extend_i32_u(e&i))%64)
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	s = x + 7
	*(*int32)(unsafe.Add(a, uint32(l3))) = s & -8
	if b != 0 {
		base.MemoryCopy(m, l4+int32(uint32(s)>>3), l0, b)
	} else {
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = 3
	u = y + b<<(uint(t)%32)
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+int32(uint32(u)>>(uint(t)%32))))) = uint8(z)
	return
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, d, e, u, E, F, v, w, G, H, x, l, I, J, y, n float64
	var o, z float64
	var A, h, K, B, L, C, i, p, q, f, c, g, r, s, j, k int32
	var D int32
	t = base.F64_convert_i32_u(l2)
	if base.F64_lt(base.F64_convert_i32_u(l3), base.F64_mul(t, float64(0.98))) != 0 {
		D = 1
	} else {
		A = 0
		base.MemoryFill(m, l0, A, int32(1024))
		h = A
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(h) < uint32(l2) {
				K = int32(*(*uint8)(unsafe.Add(b, uint32(l1+h))))
				B = l0 + K<<2
				L = *(*int32)(unsafe.Add(b, uint32(B)))
				*(*int32)(unsafe.Add(b, uint32(B))) = L + 1
				h = h + 43
				continue
			}
			break
			break
		}
		C = 0
		p = l0
		f = C
		e = float64(0)
		g = C
		s = l0
		i = p
		q = f
		d = e
		c = g
		r = s
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if q == 0 {
			} else {
				k = *(*int32)(unsafe.Add(b, uint32(r)))
				w = base.F64_convert_i32_u(k)
				if uint32(k) <= 255 {
					G = *(*float64)(unsafe.Add(b, uint32(k<<3)+uint32(_consts[20])))
					x = G
				} else {
					m.StepsLeft = a - 1
					H = Fn26201(m, w)
					b = m.M
					a = m.StepsLeft
					x = H
				}
				p = r + 4
				f = 0
				e = base.F64_sub(d, base.F64_mul(x, w))
				g = k + c
				i = p
				q = f
				d = e
				c = g
				continue
			}
			if uint32(l0+1024) <= uint32(i) {
				break
			}
			j = *(*int32)(unsafe.Add(b, uint32(i)))
			u = base.F64_convert_i32_u(j)
			if uint32(j) <= 255 {
				E = *(*float64)(unsafe.Add(b, uint32(j<<3)+uint32(_consts[20])))
				v = E
			} else {
				m.StepsLeft = a - 1
				F = Fn26201(m, u)
				b = m.M
				a = m.StepsLeft
				v = F
			}
			f = 1
			e = base.F64_sub(d, base.F64_mul(v, u))
			g = j + c
			s = i + 4
			q = f
			d = e
			c = g
			r = s
			continue
			break
		}
		if c == 0 {
			n = float64(0)
			o = d
		} else {
			l = base.F64_convert_i32_u(c)
			if uint32(c) <= 255 {
				I = *(*float64)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[20])))
				y = I
			} else {
				m.StepsLeft = a - 1
				J = Fn26201(m, l)
				b = m.M
				a = m.StepsLeft
				y = J
			}
			n = l
			o = base.F64_add(d, base.F64_mul(y, l))
		}
		if base.F64_gt(n, o) != 0 {
			z = n
		} else {
			z = o
		}
		D = base.F64_lt(z, base.F64_div(base.F64_mul(base.F64_mul(t, float64(8)), float64(0.98)), float64(43)))
	}
	m.StepsLeft = a
	return D
}
func Fn1800(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, c, o, e, f, p, q, g, h, r, s, t, u int32
	var i, j, v int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	d = Fn1797(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11819(m, d, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l0 - 8
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto b
	}
	e = d - 8
	m.StepsLeft = b - 1
	f = Fn2074(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, q, int32(224))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h != 0 {
		goto c
	}
	i = g
d:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = j
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	r = Fn9584(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = r
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = u
	goto d
}
func Fn1822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, n, o, p, q, i, r, c, s, g, t, u, v int32
	var h, w, x, y, z, j, A, e int32
	var B int64
	d = 0
	k = m.G0
	f = k - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch l - 3 {
	case 0:
		goto f
	default:
		c = d
	case 2:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 8:
		goto j
	case 13:
		goto k
	case 15:
		goto l
	}
a:
	g = c
e:
	if g == 0 {
		goto m
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0-8))))
	if v == 0 {
		goto n
	}
	if l2 == 2 {
		e = 1
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn1826(m, l0, l1, 3, l3, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if l2 == 1 {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	j = base.B2i32(z != 1)
p:
	m.StepsLeft = a - 1
	Fn12037(m, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	e = j
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return e
b:
	g = 1
	goto e
l:
	m.StepsLeft = a - 1
	s = Fn26274(m, l1+16, 8689727, 18)
	b = m.M
	a = m.StepsLeft
	g = base.B2i32(s == 0)
	goto e
k:
	i = 16
	m.StepsLeft = a - 1
	r = Fn26274(m, l1+i, 8689759, i)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(r == 0)
	goto a
j:
	m.StepsLeft = a - 1
	q = Fn26274(m, l1+16, 8516732, 11)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto b
	}
	c = d
	goto a
i:
	B = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if B == 7809653462537629289 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = a - 1
	p = Fn26274(m, l1+16, 8761728, 3)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto b
	}
	c = d
	goto a
h:
	m.StepsLeft = a - 1
	o = Fn26274(m, l1+16, 8445032, 7)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto b
	}
	c = d
	goto a
g:
	m.StepsLeft = a - 1
	n = Fn26274(m, l1+16, 8436576, 5)
	b = m.M
	a = m.StepsLeft
	if n != 0 {
		c = d
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	t = Fn11802(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = t
		goto c
	}
d:
	m.StepsLeft = a
	return 0
n:
	e = base.B2i32(l2 == 2)
	goto c
o:
	m.StepsLeft = a - 1
	x = Fn11884(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	j = x
	goto p
}
func Fn1824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, h, i, c, j, k, l, n, o, p, f, q, r, s, d int32
	g = m.G0
	e = g - 16
	m.G0 = e
	if l1 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h)+228))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a - 1
	c = Fn11754(m, l0, e+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if k != 0 {
		d = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if l&64 != 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = n + 1
	d = c
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	o = Fn11751(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn11466(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0-8))))
	if r != 1 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	Fn1973(m, l0-32, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = f
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn1832(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, e, c, k, i, l, f, n, g, o, p, q, h int32
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	if e == 0 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q != 0 {
		h = e
		goto b
	}
a:
	h = 8921787
b:
	m.StepsLeft = b
	return h
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j != 0 {
		h = d
		goto b
	}
	goto d
e:
	m.StepsLeft = b - 1
	c = Fn11434(m, 75656148, 8709103, 14)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 6 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto a
	}
	f = 16
	n = m.G0
	g = n - f
	m.G0 = g
	m.StepsLeft = b - 1
	o = Fn2057(m, g+12, i+f, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + f
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return p + 16
}
func Fn1904(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, c, d, i, j, k, l, n int32
	var o, p int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn9527(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	switch d - c {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	p = int64(*(*int32)(unsafe.Add(a, uint32(l1)+56)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	j = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	l = Fn9584(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	goto f
c:
	o = int64(*(*int32)(unsafe.Add(a, uint32(l1)+56)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	m.StepsLeft = b
	return
}
func Fn1916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, k, l, n, o, p, q, r, s, t int32
	var h, d, i, e, j int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = f - 8
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto a
	}
	h = base.I64_extend_i32_s(l1)
	*(*int64)(unsafe.Add(a, uint32(g))) = h
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = d
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = d
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, p+72, int32(0), int32(104))
	i = 7
	m.StepsLeft = b - 1
	e = Fn2014(m, h, d, d)
	a = m.M
	b = m.StepsLeft
	if 4 < e {
		goto b
	}
	j = e
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(q)+88)) = base.I64_extend_i32_s(l2)*i + base.I64_extend_i32_s(l3) - j - 7
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn2093(m, s, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	k = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1867(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
b:
	j = e - i
	goto c
}
func Fn1936(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, i, j, k, e, l, n, o, f, g, p, q, r, s int32
	h = m.G0
	d = 16
	c = h - d
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	l = Fn9653(m, i, e, 8882372, c)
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
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	g = f - 24
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1934(m, g, l1)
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
	goto b
}
func Fn1962(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, f, g, c, d, k, h, l int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[24]))
	if e != 0 {
		goto b
	}
	f = 10714564
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	c = Fn26287(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9575(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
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
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(l)
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
b:
	f = e
	goto c
e:
	base.MemoryCopy(m, h, g, c)
	goto f
}
func Fn1970(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, d, n, e, f, o, g, h, i, j, p, q, r, s, t int32
	var u, v, w, k, x int32
	_ = s
	c = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != c {
		goto c
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 7 {
		goto d
	}
	g = 6
	h = 9
	i = f
	j = 1
e:
	m.StepsLeft = a - 1
	Fn9615(m, h, j, 0, g, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, uint32(f)))
	r = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	s = Fn9661(m, l1, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	v = Fn1971(m, u-32, q)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
b:
	m.StepsLeft = a
	return
c:
	d = 1
	m.StepsLeft = a - 1
	Fn9614(m, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = 0
		g = e
		h = c
		i = 0
		j = e
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	k = 0
	m.StepsLeft = a - 1
	Fn12112(m, k, 8466826, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1976(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, d, p, e, f, q, g, h, i, j, r, k, s, l, t int32
	var u, n, v, w int32
	c = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != c {
		goto b
	}
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto c
	}
	g = f
	h = 9
	i = 6
	j = 1
d:
	m.StepsLeft = a - 1
	Fn9615(m, h, j, 0, i, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	k = l0 + 16
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	t = Fn1971(m, s-32, l)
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
	Fn1977(m, k, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn9614(m, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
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
e:
	n = 0
	m.StepsLeft = a - 1
	Fn12112(m, n, 8466826, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, e, f, o, g, d, p, h, i, q, j, k, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[24]))
	if e != 0 {
		goto b
	}
	f = 10714564
c:
	o = m.G0
	g = 16
	d = o - g
	m.G0 = d
	m.StepsLeft = a - 1
	p = Fn2057(m, d+12, l1+16, f)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + g
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	h = *(*int32)(unsafe.Add(b, _consts[22]))
	if h != 0 {
		goto d
	}
	i = 8921787
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	m.StepsLeft = a - 1
	Fn9114(m, 0, 2, 8812586, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	l = -1
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return l
a:
	j = 0
	if l1 != 0 {
		goto h
	}
	k = j
i:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = k
	l = j
	goto g
b:
	f = e
	goto c
d:
	i = h
	goto e
f:
	m.StepsLeft = a
	return 0
h:
	k = l1 + 16
	goto i
}
func Fn1986(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, e, d, c, f, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	_, _ = l, p
	g = m.G0
	e = 16
	d = g - e
	m.G0 = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	f = c - 24
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	i = *(*int32)(unsafe.Add(b, uint32(c-e)))
	m.StepsLeft = a - 1
	Fn1987(m, h, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 1073741824 <= uint32(k) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if o != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn11749(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	s = *(*int32)(unsafe.Add(b, uint32(c-28)))
	m.StepsLeft = a - 1
	Fn1974(m, r, s, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12037(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = v + 1
	m.StepsLeft = a - 1
	Fn1982(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.G0 = d + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	l = Fn11710(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1994(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, k, l, n, e, o, p, q, r, f, s int32
	var t int32
	_, _, _ = j, o, s
	g = m.G0
	c = g - 16
	m.G0 = c
	switch l0 - 10 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 4, 5, 6, 7:
		goto e
	}
	q = *(*int32)(unsafe.Add(b, _consts[26]))
	if uint32(l0) <= 17 {
		goto f
	}
	f = 8746976
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	s = Fn10180(m, q, 0, 8529950, c)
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
e:
	l = *(*int32)(unsafe.Add(b, _consts[26]))
	if uint32(l0) <= 17 {
		goto h
	}
	e = 8746976
i:
	m.StepsLeft = a - 1
	o = Fn10159(m, l, e, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	i = *(*int32)(unsafe.Add(b, _consts[28]))
	d = 0
	m.StepsLeft = a - 1
	j = Fn10180(m, i, d, 8573761, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	Fn1995(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[27])))
	e = n
	goto i
f:
	r = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[27])))
	f = r
	goto g
}
func Fn2050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, j, k, l, n, h, o, f, i, d, p, q, r, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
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
	e = Fn2035(m, c, c+8)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966529
	m.StepsLeft = b - 1
	l = Fn9584(m, 8790441)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		o = *(*int32)(unsafe.Add(a, uint32(h)+8))
		f = h
		i = o
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn2035(m, f, f+8)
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
	r = Fn9584(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	goto e
}
func Fn2069(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var f, c, g, h, e, d, i, j, k, o, l int32
	var n int64
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		g = f + c
		h = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
		if h != 48 {
			break
		}
		l = 1
		*(*int32)(unsafe.Add(b, uint32(l0))) = g + l
		c = c + l
		continue
		break
	}
	e = 0
	d = c
	i = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		j = (i - 48) & 255
		if uint32(j) <= 9 {
			k = d + (f + 1)
			*(*int32)(unsafe.Add(b, uint32(l0))) = k
			o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
			e = e*10 + j
			d = d + 1
			i = o
			continue
		}
		break
		break
	}
	if d != 0 {
		n = base.I64_extend_i32_s(e)
	} else {
		n = -9999999
	}
	m.StepsLeft = a
	return n
}
func Fn2083(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, i, j, k, l, e, f, h, n, o, p, q, r int32
	c = 12
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if i <= d {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c+g)))
	m.StepsLeft = a - 1
	Fn9527(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = c + 16
	d = d + 1
	goto c
d:
	m.StepsLeft = a - 1
	Fn9527(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 12
	f = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if n <= f {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(e+h)))
	m.StepsLeft = a - 1
	Fn9527(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		e = e + 16
		f = f + 1
		goto e
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9527(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
	goto b
}
func Fn2198(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, k, l, n, e, f, o, p, g, q int32
	_ = o
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	c = l0 + 8
	m.StepsLeft = a - 1
	h = Fn16798(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	m.StepsLeft = a - 1
	d = Fn17008(m, 164, 9104388, 0)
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
	e = 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e == 0 {
		goto e
	}
	f = 0
	m.StepsLeft = a - 1
	o = Fn15597(m, e, f, f, 50)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = l0 + 16
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	k = Fn16795(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = d
		goto d
	}
	m.StepsLeft = a - 1
	Fn17011(m, d, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
e:
	g = l0 + 12
	goto f
}
func Fn2261(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, e, r, j, c, d, s, t, u, v, w, x, y, z, k int32
	var f, g, l, A, B, n, C, D, h, i, E, o, F, G, H int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn9575(m, 656)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	if base.B2i32(e == j)|0 != 0 {
		goto d
	}
	c = e
	d = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	t = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(b, uint32(c+28))) = t
	u = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(b, uint32(c+24))) = u
	v = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(b, uint32(c+20))) = v
	w = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(b, uint32(c+16))) = w
	x = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(b, uint32(c+12))) = x
	y = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(b, uint32(c+8))) = y
	z = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(b, uint32(c+4))) = z
	k = d - -64
	if 1280 != k {
		c = c + 32
		d = k
		goto e
	}
	f = e + 640
	g = 58534912
	l = 2
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(f))) = A
	B = *(*int32)(unsafe.Add(b, uint32(g+12)))
	*(*int32)(unsafe.Add(b, uint32(f+4))) = B
	n = l - 1
	if n != 0 {
		f = f + 8
		g = g + 16
		l = n
		goto f
	}
d:
	m.StepsLeft = a - 1
	C = Fn11438(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = C
	h = e
	i = 82
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn9527(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9613(m)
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
h:
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	o = Fn17273(m, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
b:
	h = h + 8
	i = i - 1
	goto g
i:
	m.StepsLeft = a - 1
	Fn9682(m, l1, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	c := m.M
	var f, b, e, g, h, i, d, j int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	b = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b != l2 {
			e = b + (l0 + 20)
			g = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
			h = int32(*(*uint8)(unsafe.Add(c, uint32(b+(l1+f+512)))))
			i = g | (h ^ -1)
			*(*uint8)(unsafe.Add(c, uint32(e))) = uint8(i)
			b = b + 1
			continue
		}
		break
		break
	}
	if l2 == 32 {
	} else {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d == 8 {
				break
			}
			j = 255
			*(*uint8)(unsafe.Add(c, uint32(l0+44+d))) = uint8(j)
			d = d + 1
			continue
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var f, g, a, c, h, i, j, k, e int32
	f = 0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	a = l0
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = a + 1
	if l1-c < 2 {
		e = f
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch h - 91 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		e = f
		goto b
	default:
	}
c:
	if g != h {
		a = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if k != 93 {
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	e = 1
b:
	m.StepsLeft = d
	return e
d:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if j == g {
		e = f
		goto b
	}
	goto c
e:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if i&254 == 92 {
		a = a + 2
		goto a
	}
	goto c
	goto c
}
func Fn2435(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, e, j, f, k, l int32
	m.StepsLeft = a - 1
	Fn11498(m, l0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[37]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[38]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, _consts[39]))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, _consts[40]))
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn11498(m, 75559072)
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
b:
	m.StepsLeft = a - 1
	Fn2328(m, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[37])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn2328(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[38])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn2328(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[39])) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn2378(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[40])) = 0
	goto i
}
func Fn2467(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, k, l, d, n, e, o, p, q, f int32
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	m.StepsLeft = b - 1
	k = Fn9652(m, j, 8824740, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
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
	d = i - 71
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 0 {
		goto d
	}
	e = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if o != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9114(m, 8974074, 8192, 8785446, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	f = q
g:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
	goto c
d:
	e = 3
	goto e
f:
	f = 1
	goto g
}
func Fn2493(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, d, i, e, j, k, f, l, n, o, p, q, r, s int32
	var t, u, v int32
	_ = u
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = c - 24
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i != 0 {
		goto d
	}
e:
	f = 0
	m.StepsLeft = a - 1
	Fn12112(m, f, 8787478, f)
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
	Fn9613(m)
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
f:
	m.StepsLeft = a - 1
	Fn2492(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c-16))))
	if o == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	m.StepsLeft = a - 1
	u = Fn13976(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	e = c - 20
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j)+8)))
	if k != 0 {
		goto f
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn11732(m, p+40, q, 1558)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, r, f, d, g, h, i, s, e, j, k, l, n, t int32
	var u, v, o, w int32
	p = m.G0
	b = p - 32
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if q&1 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = b + 28
	if d == f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(h != 31153)&base.B2i32(h != 7247) != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if g != 0 {
		goto c
	}
d:
	if i != -4 {
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s != -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	if j == 0 {
		goto e
	}
	l = j
f:
	if uint32(e) <= 76 {
		goto g
	}
	n = 0
h:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[43]))))
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = c - 1
	v = Fn26171(m, t+57620024, u)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	o = 0
	m.StepsLeft = c - 1
	Fn9414(m, l0, o, 8, o, 3, 8528343, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto i
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto d
e:
	k = 75681764
	*(*int32)(unsafe.Add(a, _consts[42])) = k
	l = k
	goto f
g:
	n = e
	goto h
i:
	m.StepsLeft = c
	return
}
func Fn2569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, i, j, k, l, g, n, o, p, h, q, d, r, e int32
	var s int64
	f = -1
	if l1 == 0 {
		e = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if c == 0 {
		e = f
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+77)))
	if i == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn13895(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	h = 0
	m.StepsLeft = a - 1
	Fn9114(m, h, 2, 8687347, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
a:
	m.StepsLeft = a
	return e
c:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*uint8)(unsafe.Add(b, uint32(c)+77)) = uint8(d)
	r = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	s = *(*int64)(unsafe.Add(b, uint32(c)+64))
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = s
	e = d
	goto a
d:
	j = *(*int32)(unsafe.Add(b, uint32(c)+72))
	m.StepsLeft = a - 1
	k = Fn13896(m, c, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	Fn9114(m, g, 2, 8687393, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn2570(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, e, k, l, n, o int32
	_ = g
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+77)))
	if f == 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(c)+56))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if i == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9527(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(c)+64))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if k == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn9527(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
h:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+76)))
	if n == 1 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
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
	g = Fn13899(m, c)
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
	Fn26301(m, d)
	b = m.M
	a = m.StepsLeft
	goto f
g:
	m.StepsLeft = a - 1
	Fn26301(m, e)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn26301(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2951(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, e, d, f, k, l, n, o, p, q, g, r, s int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = e - 16
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	g = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b - 1
	Fn2952(m, q+8, g, o, d)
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
c:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, j, c, k, l, g, n, o, h, p, i, q, r, s, e int32
	var t int32
	_ = q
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
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	c = j
a:
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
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
b:
	m.StepsLeft = a
	return 0
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(g)+24)))
	if o&255 == 2 {
		goto f
	}
	h = 75561520
g:
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	i = p
h:
	m.StepsLeft = a - 1
	q = Fn9661(m, l1, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = 0
	m.StepsLeft = a - 1
	Fn2731(m, l0, s-16, e, e, e, 10866368)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, _consts[44]))
	i = n
	goto h
f:
	h = 75561568
	goto g
}
func Fn3027(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, e, k, l, n, f, g, o, p, q int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(d-16)))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	g = *(*int32)(unsafe.Add(b, uint32(d-12)))
	if g == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g)+24)))
	if o != 2 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3232(m, f)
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
d:
	m.StepsLeft = a - 1
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn12112(m, 0, 8860102, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
c:
	m.StepsLeft = a - 1
	Fn3229(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3098(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, e, J, r, s, f, d, t, u, v, h, i, j, k, l int32
	var w, x, K, y, n, o, g, p, L, q, N, z, A, B, C, D int32
	var E, F, G, O, H, P int32
	I = m.G0
	c = I - 16
	m.G0 = c
	e = l0 + 20
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = l2 - J
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(s) {
		f = r
	} else {
		f = s
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v != 0 {
		if uint32(f) < uint32(d) {
			h = d
		} else {
			h = f
		}
		i = v + d<<2
		j = t
		k = h - d
		l = u
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if k == 0 {
				A = j
				B = h
				C = l
				break
			}
			w = 1
			x = *(*int32)(unsafe.Add(a, uint32(i)))
			K = base.B2i32(x == 10)
			if x == 10 {
				y = w
			} else {
				y = l + w
			}
			i = i + 4
			j = j + K
			k = k - 1
			l = y
			continue
			break
		}
	} else {
		if uint32(f) < uint32(d) {
			n = d
		} else {
			n = f
		}
		o = t
		g = d
		p = u
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if g == n {
				A = o
				B = n
				C = p
				break
			}
			L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			q = int32(*(*int8)(unsafe.Add(a, uint32(L+g))))
			N = base.B2i32(q&255 == 10)
			if q&255 == 10 {
				z = 1
			} else {
				z = p + base.B2i32(-65 < q)
			}
			o = o + N
			g = g + 1
			p = z
			continue
			break
		}
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(G) <= 48 {
		O = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[45])))
		H = O
	} else {
		H = 8542819
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	m.StepsLeft = b - 1
	Fn2133(m, F, E, D, 9065626, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		m.StepsLeft = b
		return
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn3124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, f, w, n, d, x, o, y, p, i, q, j, k, r, z int32
	var s, g, t, c, A, B, u, C, v, D, E, F, h int32
	e = 0
	if l0 == e {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == 0 {
		goto d
	}
	f = l
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if w == 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if n != 0 {
		f = n
		goto e
	}
d:
	d = 0
g:
	if d == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, _consts[46]))
	o = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if o == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	y = Fn2699(m, o, x)
	b = m.M
	a = m.StepsLeft
	p = y
j:
	if p == 0 {
		h = e
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	q = 8630199
	if i == q {
		goto k
	}
	if i == 0 {
		goto l
	}
	j = i
	k = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if r != z {
		goto n
	}
	s = 1
	if r != 0 {
		j = j + s
		k = k + s
		goto m
	}
	g = 1
b:
	if g == 0 {
		h = e
		goto a
	}
	t = d + 12
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(t)))
	if c == 0 {
		h = e
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if A != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, _consts[46]))
	u = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if u == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	C = Fn2699(m, u, B)
	b = m.M
	a = m.StepsLeft
	v = C
q:
	if v == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	E = m.T0[l1].(func(*base.Module, int32) int32)(m, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto r
	}
	if E == 0 {
		goto c
	}
	h = c
a:
	m.StepsLeft = a
	return h
f:
	d = f
	goto g
h:
	m.StepsLeft = a
	return 0
i:
	p = 0
	goto j
k:
	g = 1
	goto b
l:
	g = 0
	goto b
n:
	g = 0
	goto b
c:
	t = c + 24
	goto o
p:
	v = 0
	goto q
r:
	m.StepsLeft = a
	return 0
}
func Fn3171(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, o, g, p, q, r, d, e, h, s, f int32
	var t, u int32
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn9652(m, j, 8534238, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	g = Fn12435(m, 0, n, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = r - 16
	e = 0
	if d == e {
		f = e
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h == 0 {
		f = e
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(h)))
	f = s
c:
	if f != 0 {
		goto f
	}
d:
	m.StepsLeft = a - 1
	Fn2153(m, d, g, d)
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
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2687(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn2157(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3229(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, e, j, k, l, n, o, f, d, p, q int32
	g = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	b = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		m.StepsLeft = a
		return
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+4))
	switch h - 1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
c:
	q = *(*int32)(unsafe.Add(c, uint32(b)+24))
	b = q
	goto b
e:
	m.StepsLeft = a - 1
	Fn3229(m, b)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = b + 44
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(c, uint32(f)))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn3229(m, d)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = d + 24
	goto g
f:
	m.StepsLeft = a - 1
	Fn3230(m, b)
	c = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if e != 0 {
		goto h
	}
d:
	k = *(*int32)(unsafe.Add(c, uint32(b)+24))
	m.StepsLeft = a - 1
	Fn12448(m, b)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3231(m, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		b = k
		goto b
	}
a:
	m.StepsLeft = a
	return
h:
	j = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if j != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn3234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, c, d, h, i, f, p, q, u, g, j, k, l, r, v int32
	var s, e, t, w int32
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if o == n {
		goto c
	}
	d = o
	i = n
	c = d
	h = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if p == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn12480(m, l2, p)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto f
	}
g:
	t = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	if h == t {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = f
i:
	m.StepsLeft = a - 1
	Fn2120(m, l0, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	d = f
	c = d
	goto d
c:
	m.StepsLeft = a
	return
b:
	d = f
	i = c
	c = d
	h = i
	goto d
e:
	m.StepsLeft = a
	return
f:
	j = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if j == g {
		goto j
	}
	if j == 0 {
		goto k
	}
	if g == 0 {
		goto l
	}
	k = j
	l = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if r != v {
		goto n
	}
	s = 1
	if r != 0 {
		k = k + s
		l = l + s
		goto m
	}
	e = 1
a:
	if e == 0 {
		goto b
	}
	goto g
j:
	e = 1
	goto a
k:
	e = 0
	goto a
l:
	e = 0
	goto a
n:
	e = 0
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = f
	goto i
}
func Fn3239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, h, i, j, d, e, k, l, n, o, p, q, f int32
	_, _ = i, n
	g = m.G0
	b = g - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn9305(m, b+16, 50, 8452772, 0)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = b + 16
	m.StepsLeft = a - 1
	k = Fn12479(m, l0, e)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn12403(m, l0, l1, b+16)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
e:
	m.G0 = b + 80
	m.StepsLeft = a
	return f
b:
	f = 0
	goto e
a:
	m.StepsLeft = a
	return 0
d:
	if d == 1001 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = d
	m.StepsLeft = a - 1
	n = Fn9305(m, e, 50, 8813808, b)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = d + 1
	goto c
}
func Fn3241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, N, i, j, k, c, O, l, n, o, P, p, q, r, d, Q int32
	var s, t, u, R, v, w, x, e, S, y, z, T, A, U, B, C int32
	var D, f, V, E, F, G, W, H, I, J, g, X, K, L, Y, ab int32
	var Z, aa int32
	if l3 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	N = int32(*(*uint8)(unsafe.Add(b, _consts[47])))
	if base.B2i32(h == 0)|base.B2i32(h != N) != 0 {
		l = h
		n = N
		goto c
	}
	i = l3 + 1
	j = 8630077
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if c == 0 {
		l = c
		n = k
		goto c
	}
	O = 1
	if c == k {
		i = i + O
		j = j + O
		goto h
	}
	l = c
	n = k
c:
	if l-n == 0 {
		goto i
	}
j:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	R = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	if base.B2i32(u == 0)|base.B2i32(u != R) != 0 {
		y = u
		z = R
		goto d
	}
	v = l3 + 1
	w = 8496730
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if e == 0 {
		y = e
		z = x
		goto d
	}
	S = 1
	if e == x {
		v = v + S
		w = w + S
		goto k
	}
	y = e
	z = x
d:
	T = y - z
	if T == 0 {
		goto l
	}
m:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	W = int32(*(*uint8)(unsafe.Add(b, _consts[49])))
	if base.B2i32(G == 0)|base.B2i32(G != W) != 0 {
		K = G
		L = W
		goto e
	}
	H = l1 + 1
	I = 8997069
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if g == 0 {
		K = g
		L = J
		goto e
	}
	X = 1
	if g == J {
		H = H + X
		I = I + X
		goto n
	}
	K = g
	L = J
e:
	if T == 0 {
		goto b
	}
	if K-L == 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Y = Fn3240(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto o
	}
	if Y != 0 {
		Z = Y
		aa = 0
		goto p
	}
a:
	Z = 0
	aa = 14
p:
	*(*int32)(unsafe.Add(b, uint32(l2))) = aa
	m.StepsLeft = a
	return Z
i:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	P = int32(*(*uint8)(unsafe.Add(b, _consts[50])))
	if base.B2i32(o == 0)|base.B2i32(o != P) != 0 {
		s = o
		t = P
		goto f
	}
	p = l1 + 1
	q = 8753305
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if d == 0 {
		s = d
		t = r
		goto f
	}
	Q = 1
	if d == r {
		p = p + Q
		q = q + Q
		goto q
	}
	s = d
	t = r
f:
	if s-t != 0 {
		goto a
	}
	goto j
l:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	U = int32(*(*uint8)(unsafe.Add(b, _consts[49])))
	if base.B2i32(A == 0)|base.B2i32(A != U) != 0 {
		E = A
		F = U
		goto g
	}
	B = l1 + 1
	C = 8997069
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if f == 0 {
		E = f
		F = D
		goto g
	}
	V = 1
	if f == D {
		B = B + V
		C = C + V
		goto r
	}
	E = f
	F = D
g:
	if E-F != 0 {
		goto a
	}
	goto m
o:
	m.StepsLeft = a
	return 0
}
func Fn3277(m *base.Module, l0 int32) {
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
	q = Fn12483(m, p, 8485551, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn3272(m, q, d+15)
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
	Fn9527(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11498(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11437(m, l0, i, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3271(m, l0, l0)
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
	B = *(*int32)(unsafe.Add(b, _consts[51]))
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
func Fn3366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, e, k, l, n, f int32
	g = m.G0
	c = g - 48
	m.G0 = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if h == 1 {
		goto b
	}
	f = 0
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
b:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	d = Fn3364(m, l0, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1801
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	m.StepsLeft = b - 1
	k = Fn3365(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3363(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = k
		goto c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn3386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, s, t, h, u, v, w, i, j, x, k, e, y, l, f int32
	var z, n, g, A, o, p, q, B, C, r, D, E int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if s == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = w + 24
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x != 8 {
		goto c
	}
	l = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if f == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if z != 1 {
		l = f
		goto d
	}
	n = f
e:
	g = n
f:
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2176
	m.StepsLeft = b
	return l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if t != 0 {
		goto h
	}
	h = 2178
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return u
h:
	h = 2186
	goto i
a:
	g = 0
	goto f
c:
	k = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if e == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y != 1 {
		k = e
		goto j
	}
	n = e
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if o != 0 {
		goto k
	}
	p = 2177
l:
	if o != 0 {
		goto m
	}
	q = 2178
n:
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	C = Fn3387(m, B, A)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto o
	}
	r = q
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return D
k:
	p = 2187
	goto l
m:
	q = 2186
	goto n
o:
	r = p
	goto p
}
func Fn3456(m *base.Module, l0 int32) {
	e := m.M
	var g, a, h, i, c, b, j, d, f int32
	g = *(*int32)(unsafe.Add(e, uint32(l0)))
	a = int32(*(*int8)(unsafe.Add(e, uint32(g))))
	if uint32((a-65)&255) <= 25 {
		goto c
	}
	i = a
d:
	c = base.B2i32(i == 117) + g
	b = int32(*(*int8)(unsafe.Add(e, uint32(c))))
	if uint32((b-65)&255) <= 25 {
		goto e
	}
	d = b
f:
	if uint32(d-98) < 2 {
		goto a
	}
	switch d - 104 {
	case 0, 4:
		goto a
	case 1, 2, 3:
		f = c
		goto b
	default:
	}
	if d != 115 {
		f = c
		goto b
	}
a:
	f = c + 1
b:
	*(*int32)(unsafe.Add(e, uint32(l0))) = f
	return
c:
	if uint32(a-65) < 26 {
		goto g
	}
	h = a
h:
	i = h
	goto d
g:
	h = a | 32
	goto h
e:
	if uint32(b-65) < 26 {
		goto i
	}
	j = b
j:
	d = j
	goto f
i:
	j = b | 32
	goto j
}
func Fn3493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, e, f, n, j, k, g, h, l, o, i, p, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) <= uint32(e) {
		c = d
		goto a
	}
	f = e + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0+e))))
	j = 31
	k = n & j
	if k != j {
		goto b
	}
	if uint32(l2) <= uint32(f) {
		c = d
		goto a
	}
	g = 31
	h = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = l0 + h
	o = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	if 0 <= o {
		c = g
		goto a
	}
	i = h + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if uint32(i) < uint32(l2) {
		g = p + g<<7 - 128
		h = i
		goto c
	}
	c = -1
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return k
}
func Fn3717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, g, h, i, j, k, l, n, o, p, q, r, s, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	e = 1
	m.StepsLeft = a - 1
	g = Fn3816(m, c+12, l0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn3816(m, c+8, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn3816(m, c+4, l0)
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
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = n
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+52)) = o
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = p
	if l2 != 0 {
		goto c
	}
d:
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	q = Fn3816(m, c, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(l1)+60)) = s
	goto d
}
func Fn3757(m *base.Module, l0 float64, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	var a, c, e, d float64
	if base.F64_lt(l0, float64(0)) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_lt(a, float64(1)) != 0 {
		c = base.F64_mul(a, a)
		m.StepsLeft = b
		return base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_mul(c, float64(0.5))), c), float64(0.6666666666666666))
	}
	if base.F64_lt(a, float64(2)) != 0 {
		m.StepsLeft = b - 1
		e = Fn26203(m, base.F64_sub(float64(2), a), float64(3))
		b = m.StepsLeft
		d = base.F64_div(e, float64(6))
	} else {
		d = float64(0)
	}
	m.StepsLeft = b
	return d
}
func Fn3992(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn3954(m, d, c+12, 1)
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
	v = *(*int32)(unsafe.Add(b, _consts[52]))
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
		o = 8631125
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
	A = Fn9610(m, f)
	b = m.M
	a = m.StepsLeft
	e = A
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8609154, c)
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
	Fn9615(m, 1, h, p, p, g)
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
	Fn3993(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn21833(m, E)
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
	Fn9614(m, i, i)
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
	o = 8679773
	goto d
i:
	e = 8694171
	goto b
k:
	x = *(*int32)(unsafe.Add(b, uint32(n)))
	y = *(*int32)(unsafe.Add(b, uint32(x)+16))
	z = *(*int32)(unsafe.Add(b, uint32(y)+4))
	e = z + 16
	goto b
}
func Fn4043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, k, x, y, l, L, N, c, g, d, r, s, n, o, z, i int32
	var O, A, B, C, D, E, P, t, Q, F, u, R, S, e, h, f int32
	var v, w, p, q, G, j, T, H, I, J, U int32
	K = m.G0
	k = K - 16
	m.G0 = k
	x = 3
	y = l2 << (uint(x) % 32)
	l = int32(uint32(y) >> (uint(x) % 32))
	L = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if L != 0 {
		D = 1
	} else {
		N = *(*int32)(unsafe.Add(b, uint32(l0)+200))
		c = int32(uint32(N) >> 3)
		g = l1
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l) <= uint32(d) {
				D = 0
				break
			}
			r = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			s = l - d
			if r|base.B2i32(uint32(s) < uint32(c)) == 0 {
				n = g
				o = 0 - d
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(c) <= uint32(l+o) {
						m.StepsLeft = a - 1
						Fn4035(m, l0, n, 0, c)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn4038(m, l0)
						b = m.M
						a = m.StepsLeft
						n = n + c
						o = o - c
						continue
					}
					break
					break
				}
				g = n
				d = 0 - o
				continue
			}
			z = c - r
			if uint32(s) < uint32(z) {
				i = s
			} else {
				i = z
			}
			m.StepsLeft = a - 1
			Fn4035(m, l0, g, r, i)
			b = m.M
			a = m.StepsLeft
			O = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			A = O + i
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = A
			B = g + i
			C = d + i
			if c != A {
				g = B
				d = C
				continue
			}
			m.StepsLeft = a - 1
			Fn4038(m, l0)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
			g = B
			d = C
			continue
			break
		}
	}
	E = y & 7
	if D|base.B2i32(E == 0) != 0 {
	} else {
		P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+216)))
		t = P << (uint(E) % 32)
		Q = int32(*(*uint8)(unsafe.Add(b, uint32(l1+l))))
		F = int32(int64(t) | int64(Q))
		if uint32(t) <= 255 {
			*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(F)
		} else {
			*(*uint8)(unsafe.Add(b, uint32(k)+15)) = uint8(F)
			u = 1
			R = *(*int32)(unsafe.Add(b, uint32(l0)+208))
			if R != 0 {
			} else {
				S = *(*int32)(unsafe.Add(b, uint32(l0)+200))
				e = int32(uint32(S) >> 3)
				h = k + 15
				f = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(u) <= uint32(f) {
						break
					}
					v = *(*int32)(unsafe.Add(b, uint32(l0)+204))
					w = u - f
					if v|base.B2i32(uint32(w) < uint32(e)) == 0 {
						p = h
						q = 0 - f
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if uint32(e) <= uint32(u+q) {
								m.StepsLeft = a - 1
								Fn4035(m, l0, p, 0, e)
								b = m.M
								a = m.StepsLeft
								m.StepsLeft = a - 1
								Fn4038(m, l0)
								b = m.M
								a = m.StepsLeft
								p = p + e
								q = q - e
								continue
							}
							break
							break
						}
						h = p
						f = 0 - q
						continue
					}
					G = e - v
					if uint32(w) < uint32(G) {
						j = w
					} else {
						j = G
					}
					m.StepsLeft = a - 1
					Fn4035(m, l0, h, v, j)
					b = m.M
					a = m.StepsLeft
					T = *(*int32)(unsafe.Add(b, uint32(l0)+204))
					H = T + j
					*(*int32)(unsafe.Add(b, uint32(l0)+204)) = H
					I = h + j
					J = f + j
					if e != H {
						h = I
						f = J
						continue
					}
					m.StepsLeft = a - 1
					Fn4038(m, l0)
					b = m.M
					a = m.StepsLeft
					*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
					h = I
					f = J
					continue
					break
				}
			}
			U = int32(uint32(t) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(l0)+216)) = uint8(U)
		}
	}
	m.G0 = k + 16
	m.StepsLeft = a
	return
}
func Fn4085(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, h, N, O, P, aN, aO, aP, aQ, aR, aS, aT, aU, Q, R, S int32
	var T, U, V, W, X, p, q, r, s, t, u, v, Y, Z, aa, ab int32
	var ac, ad, w, ae, j, af, ag, f, g, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, k, K, l, L, c, d, ah, ai, aj, ak int32
	var al, e, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, i, n, o, aV int32
	var aW, aX, aY, aZ int32
	var a0 int64
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if aM != 0 {
		h = -32
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != 0 {
				N = *(*int32)(unsafe.Add(a, uint32(l1+73+h+32)))
				O = 16711935
				*(*int32)(unsafe.Add(a, uint32(l1+h - -64))) = base.I32_rotr(N&O, int32(8)) | base.I32_rotr(N, int32(24))&O
				h = h + 4
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn4084(m, l1)
		a = m.M
		b = m.StepsLeft
		P = 32
		m.StepsLeft = b - 1
		Fn26272(m, l1+P, P)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = a0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = aO
	q = aP
	r = aQ
	s = aR
	t = aS
	u = aT
	v = aU
	Y = S
	Z = T
	aa = U
	ab = V
	ac = W
	ad = X
	w = aN
	ae = Q
	j = 0
	af = R
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if j != 8 {
			ag = j << 11
			f = ag + 21737472
			g = ag + 21736448
			x = p
			y = q
			z = r
			A = s
			B = t
			C = u
			D = v
			E = Y
			F = Z
			G = aa
			H = ab
			I = ac
			J = ad
			k = -16
			K = w
			l = ae
			L = af
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if k != 0 {
					c = 255
					d = 2
					ah = *(*int32)(unsafe.Add(a, uint32(g+l&c<<(uint(d)%32))))
					ai = ah ^ L
					aj = *(*int32)(unsafe.Add(a, uint32(g+ai&c<<(uint(d)%32))))
					ak = aj ^ E
					al = *(*int32)(unsafe.Add(a, uint32(f+ak&c<<(uint(d)%32))))
					e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
					am = al ^ F
					an = *(*int32)(unsafe.Add(a, uint32(f+am&c<<(uint(d)%32))))
					ao = an ^ G
					ap = *(*int32)(unsafe.Add(a, uint32(g+ao&c<<(uint(d)%32))))
					aq = ap ^ H
					ar = *(*int32)(unsafe.Add(a, uint32(g+aq&c<<(uint(d)%32))))
					as = ar ^ I
					at = *(*int32)(unsafe.Add(a, uint32(f+as&c<<(uint(d)%32))))
					au = at ^ J
					av = *(*int32)(unsafe.Add(a, uint32(f+au&c<<(uint(d)%32))))
					aw = av ^ D
					ax = *(*int32)(unsafe.Add(a, uint32(g+aw&c<<(uint(d)%32))))
					ay = ax ^ C
					az = *(*int32)(unsafe.Add(a, uint32(g+ay&c<<(uint(d)%32))))
					aA = az ^ B
					aB = *(*int32)(unsafe.Add(a, uint32(f+aA&c<<(uint(d)%32))))
					aC = aB ^ A
					aD = *(*int32)(unsafe.Add(a, uint32(f+aC&c<<(uint(d)%32))))
					aE = aD ^ z
					aF = *(*int32)(unsafe.Add(a, uint32(g+aE&c<<(uint(d)%32))))
					aG = aF ^ y
					aH = *(*int32)(unsafe.Add(a, uint32(g+aG&c<<(uint(d)%32))))
					aI = aH ^ x
					aJ = *(*int32)(unsafe.Add(a, uint32(f+aI&c<<(uint(d)%32))))
					aK = aJ ^ (ah ^ K)
					aL = *(*int32)(unsafe.Add(a, uint32(f+aK&c<<(uint(d)%32))))
					x = base.I32_rotr(aL^aI, e)
					y = base.I32_rotr(aJ^aG, e)
					z = base.I32_rotr(aH^aE, e)
					A = base.I32_rotr(aF^aC, e)
					B = base.I32_rotr(aD^aA, e)
					C = base.I32_rotr(aB^ay, e)
					D = base.I32_rotr(az^aw, e)
					E = base.I32_rotr(an^ak, e)
					F = base.I32_rotr(ap^am, e)
					G = base.I32_rotr(ar^ao, e)
					H = base.I32_rotr(at^aq, e)
					I = base.I32_rotr(av^as, e)
					J = base.I32_rotr(ax^au, e)
					k = k + 4
					K = base.I32_rotr(aK, e)
					l = base.I32_rotr(l^aj^aL, e)
					L = base.I32_rotr(al^ai, e)
					continue
				}
				break
				break
			}
			p = x
			q = y
			r = z
			s = A
			t = B
			u = C
			v = D
			Y = E
			Z = F
			aa = G
			ab = H
			ac = I
			ad = J
			w = K
			ae = l
			j = j + 1
			af = L
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = v ^ X
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = u ^ W
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = t ^ V
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = s ^ U
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r ^ T
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q ^ S
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p ^ R
	*(*int32)(unsafe.Add(a, uint32(l1))) = w ^ Q
	i = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 32 {
			n = l0 + i
			o = l1 + i
			aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aV)
			aW = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
			*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(aW)
			aX = *(*int32)(unsafe.Add(a, uint32(o)))
			aY = int32(uint32(aX) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(aY)
			aZ = *(*int32)(unsafe.Add(a, uint32(o)))
			*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(aZ)
			i = i + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(108))
	m.StepsLeft = b
	return
}
func Fn4337(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, c, f, r, g, s, d, t, h, i, u, v, j, k, l int32
	var n, w, o, x, p int32
	e = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 4 {
		goto d
	}
	h = 1
	i = c + 12
	m.StepsLeft = a - 1
	u = Fn9639(m, d, i, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		o = i
		goto b
	}
	j = d
	k = 9
	l = h
e:
	n = 0
	m.StepsLeft = a - 1
	Fn9615(m, k, l, n, n, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, uint32(o)))
	if x <= 0 {
		goto g
	}
	p = 3
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	goto f
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9614(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = e
		k = f
		l = e
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	o = d
	goto b
g:
	p = 2
	goto h
}
func Fn4390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, u, c, v, w, n, x, y, o, p, f, g, z, q, d, A int32
	var e, h, B, j, k, r, i, s, C, D, E, t int32
	l = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	if l2 < l {
		goto d
	}
	m.StepsLeft = b - 1
	v = Fn23026(m, l0, l2+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if y&2 != 0 {
		goto e
	}
	o = x
f:
	p = -1
	m.StepsLeft = b - 1
	Fn23289(m, v, o, c+12, l1, l2, p, l3)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f < p {
		goto b
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if g&16 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = g & 2
	if q != 0 {
		goto g
	}
	d = z
h:
	if f == -1 {
		goto i
	}
	if f < d {
		goto j
	}
	r = d
k:
	i = r
l:
	if i <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	s = g | -32
n:
	C = s & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(C)
b:
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if D <= 0 {
		t = l
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn23005(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = -1
o:
	m.G0 = c + 16
	m.StepsLeft = b
	return t
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto p
a:
	m.StepsLeft = b
	return 0
e:
	o = 29
	goto f
g:
	d = 29
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q != 0 {
		goto q
	}
	e = A
r:
	if d <= 0 {
		k = e
		goto c
	}
	h = e
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if B == 0 {
		k = h
		goto c
	}
	j = h + 2
	if uint32(j) < uint32(e+d<<1) {
		h = j
		goto s
	}
	k = j
c:
	i = (k - e) >> 1
	goto l
q:
	e = l0 + 6
	goto r
j:
	r = f
	goto k
m:
	s = g&31 | i<<5
	goto n
}
func Fn4449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, c, g, d, n, o, p, h, e, i, j, q, r, k int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = c + 12
	m.StepsLeft = a - 1
	d = Fn4445(m, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o <= 0 {
		goto c
	}
	k = -1
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn22422(m, d, l0, l1, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	e = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = base.B2i32(h == -1)
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i&1 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn22426(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == -1 {
		i = 1
		goto f
	}
	h = j
	e = e + 1
	goto e
b:
	m.StepsLeft = a - 1
	Fn21978(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = e
	goto d
	goto b
}
func Fn4603(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, e, c, j, k, l, f, n, o, p, q, g, r, s, h int32
	d = 0
	i = m.G0
	e = 16
	c = i - e
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto b
	}
	f = d
c:
	m.StepsLeft = b - 1
	n = Fn9653(m, j, f, 8882372, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	f = l0 + e
	goto c
a:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	g = Fn4270(m, q-32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s&64 != 0 {
		goto f
	}
	h = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto e
f:
	h = 6
	goto g
}
func Fn4635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, k, l, n, e, o, f, g, p, h, i, q, r, j, s int32
	var t int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4267(m, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	Fn4267(m, e-40)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(e-32)))
	if f == 0 {
		goto c
	}
	h = 1
	i = f + c>>(uint(h)%32)
	if c&h != 0 {
		goto d
	}
	j = d
e:
	m.StepsLeft = a - 1
	s = m.T0[j].(func(*base.Module, int32) int32)(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l2))) = s
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	g = 0
	m.StepsLeft = a - 1
	Fn12112(m, g, 8539511, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	r = *(*int32)(unsafe.Add(b, uint32(q+d)))
	j = r
	goto e
}
func Fn4674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, f, g, c, d, k, l, n, h, o, p, i int32
	_ = l
	j = *(*int32)(unsafe.Add(b, uint32(l3)))
	if j <= 0 {
		goto b
	}
	i = 0
c:
	m.StepsLeft = a
	return i
b:
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if e <= 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	f = 0
f:
	g = l1 & 7
	if g != 0 {
		goto g
	}
	c = 0
h:
	if uint32(f-c) <= 487 {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	o = Fn4654(m, l1+c, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = o
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 496
	m.StepsLeft = a
	return 0
e:
	f = e
	goto f
g:
	c = 8 - g
	goto h
i:
	m.StepsLeft = a - 1
	d = Fn21883(m, 488)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	h = 7
l:
	*(*int32)(unsafe.Add(b, uint32(l3))) = h
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	l = Fn4654(m, d, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = -126
	goto l
j:
	m.StepsLeft = a
	return 0
}
func Fn4732(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var g, d, e, b, h, i, j, c int32
	g = 0
	d = -1
	if l0 == g {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn26287(m, l0)
	f = m.M
	a = m.StepsLeft
	if e == 0 {
		c = d
		goto a
	}
	b = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == e {
		c = d
		goto a
	}
	h = l0 + b
	i = int32(*(*uint8)(unsafe.Add(f, uint32(h))))
	if base.B2i32(i != 95)&base.B2i32(i != 45) != 0 {
		goto b
	}
	if b == 1 {
		goto d
	}
	if uint32(e) <= uint32(b+2) {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(h+2))))
	if base.B2i32(j != 95)&base.B2i32(j != 45) != 0 {
		goto b
	}
	c = b + 1
a:
	m.StepsLeft = a
	return c
b:
	b = b + 1
	goto c
d:
	m.StepsLeft = a
	return 0
}
func Fn4737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, e, f, k, c, g, h, l, n, o, p, i, q, r, s int32
	var t, u int32
	if l1 == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if e == 10 {
		goto c
	}
	c = l1
	g = e
d:
	switch g - 4 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(b, uint32(s)+4))
	m.StepsLeft = a - 1
	Fn12113(m, t, c, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	d = 0
	m.StepsLeft = a - 1
	Fn12112(m, d, 8466578, d)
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
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	i = 0
	m.StepsLeft = a - 1
	q = Fn4738(m, l0, p, i, l3, 1, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
e:
	h = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	n = Fn4738(m, l0, h, l, l3, 1, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return n
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	c = f + 8
	g = k
	goto d
}
func Fn4789(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, e, p, f, q, d, r, s, g, h, t, i, j, k, l int32
	var u, n, v, w int32
	c = 0
	m.StepsLeft = a - 1
	Fn4267(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto c
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn9632(m, d, g)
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
	i = d
	j = 9
	k = g
	l = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, j, k, 0, l, i)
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
b:
	m.StepsLeft = a - 1
	v = Fn22158(m, n+16)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9614(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = c
	j = e
	k = c
	l = 0
	goto e
d:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	n = s
	goto b
}
func Fn4915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, c, h, d, o, e, p, q, i, j, r, k, l, s, t int32
	var u, v, f int32
	n = l2
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 4294967293 < uint32(c) {
		f = g
		goto a
	}
	h = c + 2
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if uint32(o) < uint32(h) {
		goto b
	}
	i = d
	j = c
c:
	*(*uint8)(unsafe.Add(a, uint32(j+i))) = uint8(n)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 1
	l = r + k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s+l))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = u + v - k
a:
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b - 1
	e = Fn4908(m, l1, d, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if e == 0 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = e
	j = q
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn4932(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, c, n, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(g) <= uint32(f) {
		goto b
	}
	d = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	e = 0
a:
	m.StepsLeft = b
	return e
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = g - h
	j = i >> 2
	if 4294966271 < uint32(j) {
		e = 13
		goto a
	}
	k = 2
	l = j + 1024
	m.StepsLeft = b - 1
	c = Fn5526(m, h, l<<(uint(k)%32))
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if c == 0 {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c + l<<2
	d = c + i
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn4978(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, s, t, u, d, i, f, j, v, k, l, n, h, w, c int32
	var x, y, o, e, p, z, A, B, C, D, E, F, G, q, H, I int32
	m.StepsLeft = b - 1
	g = Fn4995(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if u == 1 {
		goto d
	}
	q = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+51)) = uint8(I)
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+52))
	m.StepsLeft = b
	return t
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = f & -261633
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		h = j | (f&261632 + 512)
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 262144 <= uint32(f) {
		goto e
	}
	l = 512
	if k != 1 {
		goto f
	}
	n = f&511 | l
g:
	h = n
b:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn4949(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	E = Fn5051(m, g, c+8, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4996(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return E
e:
	if k != 1 {
		goto h
	}
	h = j | 512
	goto b
f:
	n = l
	goto g
i:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if p != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	z = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = c
	goto m
}
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, k, c, l, n, o, p, q, d, r, s int32
	var t, u, v int32
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f != 3228 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+51)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, h, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5050(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn5049(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	u = Fn5004(m, l0, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return u
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g
	m.StepsLeft = b
	return l0 + 48
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = c
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = t
	m.StepsLeft = b
	return 0
}
func Fn5021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = l2 + 1
	if uint32(l3) <= uint32(c) {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32((d-48)&255) <= 9 {
		goto c
	}
	if d != 46 {
		goto b
	}
	e = l2 + 2
	if uint32(l3) <= uint32(e) {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if 9 < uint32((f-48)&255) {
		goto b
	}
c:
	g = 1
	*(*uint8)(unsafe.Add(b, uint32(l1)+25)) = uint8(g)
	m.StepsLeft = a - 1
	h = Fn5022(m, l0, l1, c, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	m.StepsLeft = a
	return h
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = 43
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 1
	m.StepsLeft = a
	return c
b:
	goto a
d:
	m.StepsLeft = a
	return 0
}
func Fn5027(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, e, c, f, g, h, i, j, k, a int32
	b = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	switch b - 43 {
	case 0, 2:
		goto c
	default:
	}
	if 10 <= uint32((b-48)&255) {
		g = l0
		h = b
		goto b
	}
	return 1
a:
	return a
b:
	i = 0
	if h != 46 {
		a = i
		goto a
	}
	j = g + 1
	if uint32(l1) <= uint32(j) {
		a = i
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	a = base.B2i32(uint32((k-48)&255) < 10)
	goto a
d:
	f = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	if uint32((f-48)&255) < 10 {
		a = e
		goto a
	}
	g = c
	h = f
	goto b
c:
	e = 1
	c = l0 + e
	if uint32(c) < uint32(l1) {
		goto d
	}
	return 0
}
func Fn5226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, i, j, e, k, f, g, l, h, n, o int32
	b = l2
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		d = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + d
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		j = int32(uint32(b) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + d
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(b)
		return
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(b)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h+n))) = uint8(o)
	return
}
func Fn5304(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, f, e, k, d, l, n, o, p, q, g, h int32
	_ = o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	c = Fn4907(m, i, 96)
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
	d = Fn4907(m, k, 56)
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
	o = Fn5321(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	goto i
}
func Fn5327(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, e, f, n, o, p, q, g, c, h, i, r, s, j int32
	var t, u, v int32
	_, _, _ = k, n, t
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f != 0 {
		goto e
	}
	g = e
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == c {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto g
	}
	j = c
h:
	m.StepsLeft = b - 1
	t = Fn5314(m, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	k = Fn5088(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		goto d
	}
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	n = Fn5295(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = q
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = s
	goto h
}
func Fn5338(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _ = o, r, u, x
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if e == 0 {
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	A = Fn4874(m, z, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = A
	m.StepsLeft = a - 1
	C = Fn5528(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return C
b:
	m.StepsLeft = a
	return 0
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if c&1 != 0 {
		goto e
	}
	d = c
f:
	if d&2 != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	o = Fn4905(m, n, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	r = Fn4887(m, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	u = Fn4887(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	x = Fn5528(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	g = Fn5063(m, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = g
		i = *(*int32)(unsafe.Add(b, uint32(l0)+120))
		d = i
		goto f
	}
a:
	m.StepsLeft = a
	return 0
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	k = Fn5063(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = k
	goto h
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, g, h, e, i, j, k, f int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch c - 60 {
	case 0:
		goto e
	case 1:
		goto a
	case 2:
		goto f
	default:
	}
	if c != 45 {
		goto a
	}
	d = 1
	m.StepsLeft = a - 1
	g = Fn5347(m, l0, 9004762, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto g
	}
	e = l1 + d
h:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return f
d:
	f = l1
	goto c
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3672
	goto d
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3664
	goto d
e:
	m.StepsLeft = a - 1
	i = Fn5347(m, l0, 8947899, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		f = l2
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = 3671
	m.StepsLeft = a
	return l1 + 1
b:
	m.StepsLeft = a
	return 0
g:
	e = l2
	goto h
}
func Fn5438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, f, g, h, i, j, k, l, n, o, p, e int32
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l1 + d
	if uint32(c) < uint32(l2) {
		goto e
	}
	if uint32(l1) < uint32(c) {
		goto f
	}
b:
	e = c
c:
	m.StepsLeft = a
	return e
e:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[55])))
	if g != 255 {
		d = d + 1
		goto d
	}
	m.StepsLeft = a - 1
	h = Fn5347(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		e = l2
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if j == 59 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
g:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn5055(m, k, c, 48)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto h
f:
	m.StepsLeft = a - 1
	o = Fn5347(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		e = l2
		goto c
	}
	goto b
	goto b
}
func Fn5442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, k, l, e, n, o, f, g int32
	c = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != l2 {
		goto c
	}
	f = c
d:
	m.StepsLeft = a
	return f
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if uint32(g) <= 1114111 {
		goto f
	}
g:
	c = c + 1
	goto b
c:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[56]))))
	if d != 255 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if j == 59 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn5055(m, k, c, 28)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c
i:
	m.StepsLeft = a - 1
	n = Fn5443(m, l0, e, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto d
h:
	e = c + 1
	goto i
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+112)) = g*10 + d
	goto g
}
func Fn5460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, y, h, o, z, c, p, q, r, A, B, e, C, D, E, s int32
	var t, j, F, G, H, u, I, J, K, L, N, v, w, O, P, Q int32
	var f, d, R, S, T, i, k, U, V, g, W, X, Y, Z, x, aa int32
	var ab, n int32
	l = 0
	y = m.G0
	h = y - 16
	m.G0 = h
	if l2 == l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	k = l2
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	g = Fn5455(m, l0, U, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if g == 0 {
		n = l
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	m.StepsLeft = b - 1
	x = Fn5332(m, l1, g+52, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	if x != 0 {
		n = l
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ab == 1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5102(m, k, g)
	a = m.M
	b = m.StepsLeft
k:
	n = g
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return n
h:
	o = h + 12
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == p {
		e = p
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(A+r<<2-4)))
	e = B
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if C != 1 {
		f = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D != 2 {
		d = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = E - 178
	if base.B2i32(11 < uint32(s))|base.B2i32(int32(1)<<(uint(s)%32)&2371 == 0) != 0 {
		d = e
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn5523(m, l0, 181, c+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn5523(m, l0, 178, c+8)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto m
	}
	if j != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if I == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	f = K
a:
	if f != 0 {
		d = f
		goto c
	}
	i = 0
b:
	m.G0 = c + 16
	k = i
	goto i
c:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R != 181 {
		i = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != 2 {
		i = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+92))
	i = T
	goto b
g:
	f = 0
	goto a
f:
	L = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if L != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = N - 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(O) <= uint32(v) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+v<<2)))
	f = Q
	goto a
m:
	if j != 0 {
		goto o
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(t)+92))
	i = H
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(F) <= uint32(G) {
		goto f
	}
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	f = j
	goto a
d:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn5104(m, k, g)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn5475(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var f, c, g, d, h, i, j, e, o, k, l, n, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	h = c + 1
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = h - 1
	if i == 0 {
		goto b
	}
	j = 4
	e = d - j
	o = *(*int32)(unsafe.Add(a, uint32(d+(g+c<<2)-j)))
	if o != l1 {
		d = e
		h = i
		goto a
	}
	k = -4 - e
	if k != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p - 1
b:
	m.StepsLeft = b
	return
c:
	l = g + c<<2 + e
	base.MemoryCopy(m, l, l+4, k)
	goto d
}
func Fn5517(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var f, c, g, d, h, i, j, e, o, k, l, n, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	h = c + 1
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = h - 1
	if i == 0 {
		goto b
	}
	j = 4
	e = d - j
	o = *(*int32)(unsafe.Add(a, uint32(d+(g+c<<2)-j)))
	if o != l1 {
		d = e
		h = i
		goto a
	}
	k = -4 - e
	if k != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p - 1
b:
	m.StepsLeft = b
	return
c:
	l = g + c<<2 + e
	base.MemoryCopy(m, l, l+4, k)
	goto d
}
func Fn5545(m *base.Module, l0 int32) {
	a := m.M
	var d, b int32
	var c, e int64
	d = 22940228
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 1
	b = 0
	base.MemoryFill(m, l0+20, b, int32(44))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b
	e = 270582939649
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 22157888
	*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+96)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+123)) = b
	return
}
func Fn5574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var c, e, g, j, k, b, f, l, n, h, i int32
	if l2 < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(d, _consts[57]))
	b = l0
	f = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < f {
		goto d
	}
	if uint32(l1) < uint32(b) {
		goto e
	}
	h = b
f:
	i = h
g:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
b:
	c = l1
	e = l2
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 <= e {
		i = c
		goto g
	}
	if uint32(c) <= uint32(l0) {
		goto a
	}
	g = c - 1
	j = int32(*(*int8)(unsafe.Add(d, uint32(g))))
	c = g
	e = e + base.B2i32(-65 < j)
	goto h
d:
	if uint32(l1) <= uint32(b) {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	n = int32(*(*uint8)(unsafe.Add(d, uint32(k+l))))
	b = b + n
	f = f - 1
	goto c
e:
	h = l1
	goto f
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, f, h, i, j, k, d, l, e, n, c, o, p, q int32
	if l1 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	f = 0
h:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = f
	if l1 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if h == 0 {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(b, _consts[60])) = uint8(i)
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn5547(m, l1+16, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn9114(m, 8660191, 8192, 8784423, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto f
	}
b:
	m.StepsLeft = a
	return 0
g:
	f = l1 + 16
	goto h
i:
	m.StepsLeft = a
	return 0
a:
	d = *(*int32)(unsafe.Add(b, _consts[58]))
	if d != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(b, _consts[59]))
	if e != 0 {
		goto l
	}
c:
	c = 8954809
d:
	o = 0
	*(*uint8)(unsafe.Add(b, _consts[60])) = uint8(o)
	m.StepsLeft = a - 1
	p = Fn26287(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5547(m, c, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto i
j:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if l != 0 {
		c = d
		goto d
	}
	goto k
l:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if n != 0 {
		c = e
		goto d
	}
	goto c
	goto c
}
func Fn5659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var f, g, i, j, b, c, h, e, k, l int32
	f = 1
	g = l1 << (uint(f) % 32)
	i = int32(*(*uint16)(unsafe.Add(d, uint32(g)+uint32(_consts[61]))))
	j = int32(*(*uint16)(unsafe.Add(d, uint32(g)+uint32(_consts[62]))))
	b = i - f
	c = j
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b < c {
			break
		}
		h = int32(uint32(b+c) >> 1)
		e = h & 2147483646
		k = *(*int32)(unsafe.Add(d, uint32(h<<2|4)+uint32(_consts[63])))
		if uint32(k) < uint32(l0) {
			c = e + 2
			continue
		}
		l = *(*int32)(unsafe.Add(d, uint32(e<<2)+uint32(_consts[63])))
		if uint32(l) <= uint32(l0) {
			break
		}
		b = e - 2
		continue
		break
	}
	m.StepsLeft = a
	return base.B2i32(c <= b)
}
func Fn5678(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, i, j, k, l, n, o, p, q, d, h, r, s, t int32
	var c int32
	_ = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	if f < 2 {
		goto c
	}
	g = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, int32(uint32(e)>>16)&255, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k < 0 {
		c = g
		goto b
	}
	if f == 2 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, int32(uint32(e)>>8)&255, n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		c = g
		goto b
	}
c:
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == d {
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	s = m.T0[h].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = d
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
}
func Fn5793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, b, d, e, h, i, j, k int32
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
		i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		if i < 0 {
			j = -1
		} else {
			j = i & 255
		}
		*(*int32)(unsafe.Add(a, uint32(h))) = j
		k = 1
		b = b + k
		d = d + 4
		e = e - k
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
func Fn5925(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, c, n, d, i, o, j, e, p, q, f, k, g int32
	l = l0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(h) < uint32(c) {
		goto b
	}
	d = -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(i^d) < uint32(c) {
		g = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + i
	m.StepsLeft = b - 1
	e = Fn9591(m, o, 1, j, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if e == 0 {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = q
	k = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(l)
	g = 0
a:
	m.StepsLeft = b
	return g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = h
	k = n
	goto d
c:
	m.StepsLeft = b
	return 0
}
func Fn5935(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, g, r, s, t, h, i, u, j, e, v int32
	var w, x, y, k, d, z, f int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch n - 2 {
	case 0, 1:
		goto f
	case 2:
		goto g
	default:
	case 4:
		goto h
	}
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 10 {
		goto j
	}
	j = l1
	e = h
k:
	switch e {
	case 0:
		k = 8631125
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
	y = Fn9610(m, e)
	a = m.M
	b = m.StepsLeft
	d = y
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn12114(m, 8611842, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	f = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn11919(m, r, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 4 {
		f = 1
		goto d
	}
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	f = 1
	goto d
f:
	m.StepsLeft = b - 1
	p = Fn11857(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = p
	goto e
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = o
	goto e
b:
	m.StepsLeft = b
	return 0
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = u
	goto k
c:
	d = k
	goto a
m:
	k = 8679773
	goto c
l:
	d = 8694171
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = x + 16
	goto a
}
func Fn5957(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, f, E, l, n, o, p, F, q, G, H, r, i int32
	var I, d, e, s, J, j, t, u, K, v, L, w, x, g, h, y int32
	var k, z, N, O, P, Q, R, S, A, T, U int32
	var V, W int64
	_, _ = O, R
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn9575(m, (B-int32(uint32(C^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	f = c + 8
	m.StepsLeft = b - 1
	Fn11811(m, f, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == l {
		goto c
	}
	o = c + 40
	p = n << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if F&2 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	r = H
e:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 1 {
		goto f
	}
	g = i
	h = o
	y = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	k = 16
	z = y - k
	if z != 0 {
		g = g + k
		h = h + k
		y = z
		goto g
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 1073741824 <= uint32(N) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	R = Fn11749(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	A = Fn9583(m, 1, 96)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = A
		U = *(*int32)(unsafe.Add(a, _consts[65]))
		*(*int32)(unsafe.Add(a, uint32(A)+64)) = U
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
d:
	r = l0 + 32
	goto e
f:
	d = i
	e = o
i:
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
		goto j
	}
k:
	v = 12
	L = *(*int32)(unsafe.Add(a, uint32(d+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = L
	w = 16
	x = d + w
	if x != i+p {
		d = x
		e = e + w
		goto i
	}
	goto c
j:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto k
h:
	m.StepsLeft = b - 1
	O = Fn11710(m, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5970(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, h, f, i, j, d, k, l, g, n, o, p, q, r, s int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if f != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 0 {
		goto f
	}
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if q != 0 {
		goto h
	}
c:
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	i = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, c, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn12037(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
h:
	m.StepsLeft = b - 1
	Fn12037(m, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, o, c, e, t, f, g, u, h, i, j, p, q, r, k int32
	var s, l, v int32
	d = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if d < n {
		goto c
	}
	o = d
d:
	c = 0
	e = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == o {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(b, uint32(t+e)))
	if f == l1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g == u {
		goto g
	}
h:
	c = c + 1
	e = e + 12
	goto e
c:
	o = n
	goto d
i:
	m.StepsLeft = a - 1
	Fn5976(m, l0, l2, c, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto j
	}
	m.StepsLeft = a
	return l2
f:
	m.StepsLeft = a
	return 0
a:
	goto i
g:
	h = 0
	if g == h {
		l = h
		goto b
	}
	i = f + 16
	j = l1 + 16
	p = g
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q == r {
		goto l
	}
	l = q - r
b:
	if l == 0 {
		goto a
	}
	goto h
l:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto k
	}
	l = h
	goto b
j:
	m.StepsLeft = a
	return 0
}
func Fn6072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, j, e, f, k, g, h, l, i, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 1001 {
	case 0:
		goto b
	default:
		b = 0
	case 2:
		goto c
	case 3:
		goto d
	}
a:
	return b
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+153)))
	i = l & 3
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	b = 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+151)))
	g = base.B2i32(k == 2)
h:
	if g == 0 {
		b = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	return 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+153)))
	e = int32(uint32(j)>>4) & 1
j:
	if e == 0 {
		b = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	return 1
i:
	e = 1
	goto j
g:
	g = 0
	goto h
e:
	i = 0
	goto f
}
func Fn6123(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, d, k, l, e, n, f, o, p, q int32
	_ = o
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn9652(m, h, 8627731, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(d-l)))
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	f = 0
	m.StepsLeft = b - 1
	o = Fn10180(m, n, f, 8465444, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6128(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, d, k, e, l, n, f int32
	_ = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(c-j)))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if f&1048576 != 0 {
		goto c
	}
	if f&2097152 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	k = *(*int32)(unsafe.Add(a, _consts[66]))
	e = 0
	m.StepsLeft = b - 1
	l = Fn10180(m, k, e, 8465444, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4096
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 8192
	m.StepsLeft = b
	return
}
func Fn6191(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, f, k, g, e, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	if h == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11504(m, 75568628, 4311, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+176))
	*(*int32)(unsafe.Add(b, uint32(c)+176)) = g - 1
	if 0 < g {
		goto b
	}
	e = c
c:
	m.StepsLeft = a - 1
	Fn6193(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn11503(m, c+36, 4310)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, _consts[52]))
	if j != 0 {
		e = d
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+176))
	*(*int32)(unsafe.Add(b, uint32(d)+176)) = f - 1
	if f <= 0 {
		e = d
		goto c
	}
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn6207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, e, i, c, j, k int32
	m.StepsLeft = b - 1
	Fn6194(m, l0)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = b
		return
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		if e&65280 == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if j&64 == 0 {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn6256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var g, b, n, c, h, i, d, e, f, j, k int32
	g = 0
	b = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == b {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(l, uint32(l0+b))))
	if n != 32 {
		c = b
		goto a
	}
	b = b + 1
	goto c
e:
	h = l1 - c
	if uint32(h) <= uint32(l1) {
		goto f
	}
	i = 0
g:
	d = i
	e = l0 + c
	f = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(l, uint32(e))))
	if j&248 != 48 {
		goto b
	}
	k = 1
	d = d - k
	e = e + k
	f = (j-48)&255 | f<<3
	goto h
a:
	goto e
d:
	c = l1
	goto a
f:
	i = h
	goto g
i:
	m.StepsLeft = a
	return f
b:
	goto i
}
func Fn6271(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, k, b, c, d, l, n, o, p, q, r, s, t, e int32
	var f, g, u int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if h&1 != 0 {
		i = *(*int32)(unsafe.Add(a, _consts[68]))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		k = *(*int32)(unsafe.Add(a, uint32(j)+232))
		b = *(*int32)(unsafe.Add(a, uint32(i+k*12)+8))
		c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		d = b + c<<3
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if l != 0 {
			e = b
			f = c
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(d)+4))
			if n != 0 {
				e = b
				f = c
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
				p = *(*int32)(unsafe.Add(a, _consts[68]))
				q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
				r = *(*int32)(unsafe.Add(a, uint32(q)+232))
				s = *(*int32)(unsafe.Add(a, uint32(p+r*12)+8))
				t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
				e = s
				f = t
			}
		}
		g = e + f<<3 + 4
	} else {
		g = l0 + 56
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	return u
}
func Fn6283(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, h, f, i, j, e, k, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if d == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if g&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if f != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if k&64 == 0 {
		goto d
	}
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	o = n & 65279
	*(*uint16)(unsafe.Add(a, uint32(c)+106)) = uint16(o)
	m.StepsLeft = b - 1
	Fn6208(m, c+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	i = Fn9584(m, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+84)) = i
		goto c
	}
f:
	m.StepsLeft = b
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
	goto e
}
func Fn6335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, e, f, d, g, h, j, k, l int32
	m.StepsLeft = a - 1
	c = Fn9578(m, l1, 2, 24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1 << 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	e = l0
	f = l1
	d = c + 16
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f != 0 {
			g = 1
			h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
			j = int32(*(*uint8)(unsafe.Add(b, uint32(h&15)+uint32(_consts[69]))))
			*(*uint8)(unsafe.Add(b, uint32(d+g))) = uint8(j)
			k = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(h)>>4))+uint32(_consts[69]))))
			*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(k)
			e = e + g
			f = f - g
			d = d + 2
			continue
		}
		break
		break
	}
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(l)
	m.StepsLeft = a
	return c
}
func Fn6366(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o, p, q int32
	var r, s int64
	_ = p
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d-12)))
	i = *(*int32)(unsafe.Add(a, uint32(d-16)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[52]))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 5 <= uint32(n) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	s = int64(uint64(r) >> 1)
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(s)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	p = Fn10159(m, o, 8442662, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6382(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6384(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, e, j, k, f, l, n, o, c, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if i == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d-32)))
	c = *(*int32)(unsafe.Add(a, uint32(o)+204))
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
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
d:
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e != 0 {
		goto f
	}
b:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	if j == k {
		goto a
	}
	goto b
	goto b
}
func Fn6429(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6444(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, d, f, p, q, g, r, h, s, t, u, i, v, w int32
	var c, e, x, y, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s == 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+68))
	c = w
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if base.B2i32(2 <= uint32(e-63))&base.B2i32(e != 164) == 0 {
		goto f
	}
g:
	c = c + 28
	goto e
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	m.StepsLeft = b - 1
	Fn12112(m, g, 8466022, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto h
	}
	m.StepsLeft = b
	return
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, _consts[71]))
	if p == q {
		goto a
	}
	goto j
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto k
	}
	i = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	m.StepsLeft = b
	return
k:
	i = 3
	goto l
m:
	if j != 0 {
		goto n
	}
	k = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto a
p:
	if e == 64 {
		goto q
	}
	j = 0
r:
	goto m
f:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if x == v+1 {
		goto p
	}
	goto g
q:
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = y
	goto r
n:
	k = 3
	goto o
}
func Fn6445(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn6446(m, l1, c)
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
	v = Fn10206(m, l1, u)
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
	Fn9613(m)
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
	d = *(*int32)(unsafe.Add(b, _consts[52]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn12112(m, e, 8466022, e)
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
	k = *(*int32)(unsafe.Add(b, _consts[71]))
	if j == k {
		goto b
	}
	goto g
e:
	p = *(*int32)(unsafe.Add(b, _consts[71]))
	f = 0
	m.StepsLeft = a - 1
	q = Fn10180(m, p, f, 8680542, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn6446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, j, k, l, n, o, p, c, f, q, r, d, g, s, h int32
	var t int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+68))
	c = p
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if base.B2i32(2 <= uint32(f-63))&base.B2i32(f != 164) == 0 {
		goto d
	}
e:
	c = c + 28
	goto c
a:
	m.StepsLeft = b
	return -1
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if j&4 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	l = Fn9751(m, l0, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return l
	}
	m.StepsLeft = b
	return 0
f:
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if h&65280 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return 0
i:
	if f == 64 {
		goto j
	}
	d = 0
k:
	goto f
d:
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q == o+1 {
		goto i
	}
	goto e
j:
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = r
	goto k
g:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	goto h
}
func Fn6520(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6543(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, d, j, k, e, l, n, f, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n&268435539 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o&1 | 2
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[52]))
	if d != 0 {
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn12112(m, e, 8466022, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	if j == k {
		goto e
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
}
func Fn6653(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, d, e, j, k, f, l, n, c, o, p int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6668(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, d, f, j, k, l, n, o, p, q, r int32
	_ = q
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6491(m, l0, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if d == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if k&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+32))
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	p = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	q = Fn10180(m, p, 0, 8695311, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6669(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, e, f, k, g, l, n, o, p, q, r int32
	_ = q
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6668(m, l0, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+24))
	l = *(*int32)(unsafe.Add(a, uint32(g)+308))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+32))
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	p = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	q = Fn10180(m, p, 0, 8695271, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6678(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
d:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[52]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, d, j, c, k, h, l, n, o, p, e, q, r, f int32
	g = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if i != 10 {
		f = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[73]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if j != 7 {
		f = g
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(k) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn11466(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		e = h
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o - 1
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = p
c:
	m.StepsLeft = b - 1
	q = Fn11470(m, e, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = q
a:
	m.StepsLeft = b
	return f
d:
	e = c
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn6798(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, j, d, k, l, g, n, e, o, p, h, q, r, i int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != -1 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	h = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	j = Fn26090(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	goto e
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, n, o int32
	f = m.G0
	c = f - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	d = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if i&64 != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
	e = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	m.StepsLeft = b - 1
	Fn6813(m, 75572456, 2, c+16, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn6814(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return l
b:
	d = 6
	goto c
d:
	e = 6
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn6838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, f, d, g, j, h, c, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if e != 0 {
		goto d
	}
e:
	f = l0 + 44
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(f)))
	if d != 0 {
		goto g
	}
	if l1 == 0 {
		goto a
	}
	h = l0 + 12
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k == 1 {
		goto i
	}
b:
	h = c + 24
	goto h
d:
	m.StepsLeft = a - 1
	Fn6839(m, l2, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto e
	}
c:
	m.StepsLeft = a
	return
g:
	g = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if g != 0 {
		goto j
	}
k:
	f = d + 24
	goto f
j:
	m.StepsLeft = a - 1
	Fn6839(m, l2, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	goto k
a:
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn6838(m, c, 1, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn6911(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, k, d, l, n, o, p, e, q, f, r int32
	_ = o
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn9652(m, h, 8870543, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn11928(m, k, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	o = Fn9828(m, n, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	f = q - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9527(m, d)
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
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn26301(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn6946(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, n, e, o, f, p, q, g, h, i, r, s int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, _consts[74]))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	d = 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != d {
		goto b
	}
	f = l0 + 48
	m.StepsLeft = a - 1
	p = Fn9631(m, f, c+12, 1, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	g = d
	h = f
d:
	i = 0
	m.StepsLeft = a - 1
	Fn9615(m, 1, g, i, i, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(k-4))) = s
	goto e
b:
	e = 1
	m.StepsLeft = a - 1
	Fn9614(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		g = 0
		h = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn7068(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, f, j, k, l, n, o, p, q, g, r, s int32
	var t int32
	_, _ = o, s
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if d == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	j = Fn9448(m, d, f, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn7069(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+80)) = g
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+24)))
	if r&2 == g {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn7070(m, l0, l1)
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
c:
	e = 0
	m.StepsLeft = a - 1
	Fn12112(m, e, 8769943, e)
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
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	n = *(*int32)(unsafe.Add(b, _consts[75]))
	m.StepsLeft = a - 1
	o = Fn10180(m, n, 0, 8861485, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7167(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, e, j, d, k, l, n, o int32
	_ = n
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn9652(m, g, 8627731, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d-12)))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d-8)))
	if 0 <= l {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn7168(m, d-16, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
	m.StepsLeft = a - 1
	Fn9622(m, 1, 8995924, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, d, i, j, k, l, n, f, o, p int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0-4)))
	if e != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = 0
	m.StepsLeft = a - 1
	Fn10210(m, e, l0, h, c, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn11857(m, c, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = l
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a - 1
	Fn12037(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto a
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	f = k
	goto f
}
func Fn7212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, c, n, f, g, h, i, o, p, q, j, k, r, s, d int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, _consts[52]))
	if n != 0 {
		d = e
		goto a
	}
	f = 16
	g = l1 + f
	h = l0 + f
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	o = *(*int32)(unsafe.Add(b, uint32(i-8)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	p = Fn7215(m, l2, i-16, h, g, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p == -1 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = 0
	d = base.B2i32(k < j) - base.B2i32(j < k)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a - 1
	r = Fn11901(m, h, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = r
		goto a
	}
c:
	m.StepsLeft = a
	return 0
}
func Fn7220(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, d, j, k, l, n int32
	_ = k
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	g = Fn9652(m, f, 8638088, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i & 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(n-12))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	k = Fn10159(m, j, 8670173, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7276(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, f, i, c, j, k, l, d, n, o, p int32
	_ = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-88)))
	if f == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e-84)))
	c = f + i*40
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = 0
	m.StepsLeft = b - 1
	n = Fn11635(m, k, l, c+32, 8614590, 11, l1, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
}
func Fn7277(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, e, f, g, j, k, c, l, n, o, d, p, q, r int32
	_ = p
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(b, uint32(e-88)))
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(e-84)))
	c = f + k*40
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	d = 0
	m.StepsLeft = a - 1
	p = Fn11635(m, n, o, c+36, 8614574, 11, l1, d, d, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9613(m)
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
	g = 0
	m.StepsLeft = a - 1
	Fn12112(m, g, 8793079, g)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto f
}
func Fn7319(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, j, d, k, e, l, f, n int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	i = Fn9652(m, h, 8638088, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 5 <= uint32(d) {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(e-48)))
	if l == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e-24))) = d
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9622(m, 1, 8915581, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
d:
	f = 0
	m.StepsLeft = a - 1
	Fn12112(m, f, 8793079, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7326(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, e, k, f, l, n, g, o, d, p, q int32
	_ = p
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(c-48)))
	if j == -1 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c-80))))
	if f != 7 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(c-88)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if n != 0 {
		goto e
	}
	g = 2
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9613(m)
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
	Fn12112(m, e, 8793079, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	o = *(*int32)(unsafe.Add(b, _consts[76]))
	d = 0
	m.StepsLeft = a - 1
	p = Fn11635(m, c, o, d, 8438737, 6, l1, d, d, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	g = 3
	goto f
}
func Fn7332(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, d, j, e, k, l, n, o int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	h = Fn9652(m, g, 8638088, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if j == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn7329(m, d-120, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d-56)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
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
	Fn12112(m, e, 8793079, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, z, f, q, r, s, t, A, B, g, h, C, u, i, v int32
	var c, d, D, w, E, F, x, j, y, k, l, n, G, H, I, J int32
	var K, L, N, O, e int32
	_ = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn11794(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if p != 0 {
		e = p
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(o-104)))
	if q == f {
		e = f
		goto a
	}
	r = o - 120
	s = q + 44
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto f
	}
	g = t
g:
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h+(C|g)<<2)))
	if u == -1 {
		goto c
	}
	i = u + h
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v == l1 {
		k = i
		goto d
	}
	c = i
	d = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(D != g) != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != E {
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn26274(m, d+16, l1+16, w)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		k = c
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto c
	}
	j = x + h
	y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if y != l1 {
		c = j
		d = y
		goto h
	}
	k = j
d:
	l = k
i:
	if l == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	e = N
a:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	A = Fn11997(m, l1)
	a = m.M
	b = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = B
	goto g
c:
	l = 0
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+60))
	if H == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	I = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+60))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b
	return K
}
func Fn7405(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, e, k, l, n, o, p int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn9652(m, g, 8882372, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	e = -64
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	n = Fn7406(m, d+e, l+e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn7409(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, e, E, f, F, G, H, r, I, s, J, t, u, g, K, L int32
	var j, N, O, c, v, P, Q, k, l, R, w, n, x, h, i, S int32
	var y, T, U, z, o, A, p, B, q, V, W, C, X, d int32
	_ = P
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if E == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn7398(m, e+8, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	if N == -1 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto j
	}
	k = v
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l+(R|k)<<2)))
	if w == -1 {
		goto e
	}
	n = w + l
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == c {
		p = n
		goto f
	}
	h = n
	i = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(S != k) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != T {
		goto g
	}
	m.StepsLeft = b - 1
	U = Fn26274(m, i+16, c+16, y)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		p = h
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z == -1 {
		goto e
	}
	o = z + l
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if A != c {
		h = o
		i = A
		goto l
	}
	p = o
f:
	B = p
m:
	q = base.B2i32(B != 0)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		d = q
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	C = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		d = q
		goto a
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	d = q
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if F&4 != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s + (J|f)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == -1 {
		goto b
	}
	g = u + s
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f == K {
		goto p
	}
q:
	t = g + 12
	goto o
r:
	d = base.B2i32(j != 0)
	goto a
c:
	goto r
b:
	j = 0
	goto c
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(G) <= uint32(f) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = H + f<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if I != 0 {
		j = r
		goto c
	}
	goto b
p:
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if L == 0 {
		j = g
		goto c
	}
	goto q
d:
	m.StepsLeft = b
	return 0
i:
	d = 1
	goto a
j:
	m.StepsLeft = b - 1
	P = Fn11997(m, c)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = Q
	goto k
e:
	B = 0
	goto m
}
func Fn7410(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, d, n, e, f, o, g, h, i, j, p, q, r, s, t int32
	var u, k int32
	c = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != c {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 8 {
		goto c
	}
	g = 1
	h = 9
	i = f
	j = 18
d:
	m.StepsLeft = a - 1
	Fn9615(m, h, g, 0, j, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	s = Fn7409(m, q+-64, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[52]))
	if u == 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	d = 1
	m.StepsLeft = a - 1
	Fn9614(m, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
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
e:
	if s != 0 {
		goto g
	}
	k = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = k
	goto f
g:
	k = 3
	goto h
}
func Fn7411(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, e, l, n, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	i = Fn9652(m, h, 8627731, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d-40)))
	f = n
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	e = Fn7450(m, d+-64)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if 0 <= e {
		f = e
		goto d
	}
	goto a
	goto a
}
func Fn7428(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, i, p, q, r, d, s, t, u, v, w, l, e, x int32
	var j, f, y, z, k, g, A, B, h int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	q = Fn9652(m, o, 8882372, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == -1 {
		goto b
	}
	d = i + -64
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	u = Fn7402(m, d, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	if w != 0 {
		goto b
	}
	l = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x&4 != 0 {
		goto e
	}
	k = 8
	g = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == e {
		h = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	if B != 0 {
		goto d
	}
	k = k + 24
	g = g + 1
	goto f
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(i-20))) = 0
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(i-16))) = h
	goto g
e:
	j = 8
	f = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == e {
		h = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+j))))
	if z == 0 {
		j = j + 16
		f = f + 1
		goto h
	}
	h = f
	goto a
d:
	h = g
	goto a
	goto d
}
func Fn7446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, d, k, e, l, n, o, p int32
	_ = o
	f = *(*int32)(unsafe.Add(b, _consts[79]))
	if f != 0 {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h != 8 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0-12))))
	if i&2 == 0 {
		goto e
	}
b:
	m.StepsLeft = a - 1
	Fn11781(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	c = 0
	m.StepsLeft = a - 1
	Fn12112(m, c, 8778249, c)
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
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = *(*int32)(unsafe.Add(b, uint32(k)+244))
	if e != 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	Fn12114(m, 8754348, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	o = Fn7397(m, l0+-64, d, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	l = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if l != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn7484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, q, h, r, i, j, s, t, k, l, n int32
	var o, p, u, c, d float64
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn12012(m, e+16, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if i == 0 {
		goto c
	}
	j = i
	p = o
d:
	m.StepsLeft = a - 1
	u = Fn12012(m, j+16, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = p
	d = u
e:
	if base.F64_ne(c, d) != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a
	return base.B2i32(uint32(n) < uint32(l)) - base.B2i32(uint32(l) < uint32(n))
c:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = o
	d = base.F64_convert_i32_s(t)
	goto e
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if g != 0 {
		j = g
		p = base.F64_convert_i32_s(f)
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if q < f {
		goto g
	}
	h = -1
h:
	m.StepsLeft = a
	return h
g:
	h = 1
	goto h
a:
	m.StepsLeft = a
	return 0
f:
	if base.F64_lt(c, d) != 0 {
		goto i
	}
	k = 1
j:
	m.StepsLeft = a
	return k
i:
	k = -1
	goto j
}
func Fn7545(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, p, D, q, E, r, s, F, t, u, v, w, G, e, k int32
	var c, l, H, x, y, h, n, I, J, z, i, o, K, L, j, A int32
	var N, B, f, O, P, Q, d int32
	C = m.G0
	g = C - 16
	m.G0 = g
	p = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != p {
		goto c
	}
	s = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 7 {
		goto d
	}
	t = 1
	u = 9
	v = s
	w = 6
e:
	m.StepsLeft = b - 1
	Fn9615(m, u, t, 0, w, v)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if uint32(c) < uint32(k) {
		goto h
	}
	l = c
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = H & 4
	if x != 0 {
		goto j
	}
	z = 1
	i = c
	o = c*24 + 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == l {
		d = z
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+o))))
	if L != 0 {
		j = i
		A = z
		goto b
	}
	i = i + 1
	o = o + 24
	goto k
c:
	q = 1
	m.StepsLeft = b - 1
	Fn9614(m, q, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		r = 0
		t = r
		u = p
		v = 0
		w = r
		goto e
	}
f:
	m.StepsLeft = b
	return
h:
	l = k
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto g
b:
	if uint32(k) <= uint32(j) {
		d = A
		goto a
	}
	if x != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = N + j*24
	f = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if f != 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
n:
	d = 4
	goto a
j:
	y = 1
	h = c
	n = c<<4 | 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l {
		d = y
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+n))))
	if J != 0 {
		j = h
		A = y
		goto b
	}
	h = h + 1
	n = n + 16
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if O&64 == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
		d = 262
		goto a
	}
	d = 6
	goto a
}
func Fn7546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, k, v, N, w, O, x, y, P, z, A, B, C, Q, c, D int32
	var f, R, l, n, E, S, T, o, p, F, U, V, q, r, d, s int32
	var W, G, H, h, t, X, Y, I, i, u, Z, aa, j, J, ab, K int32
	var g, ac, ad, ae, e int32
	L = m.G0
	k = L - 16
	m.G0 = k
	v = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != v {
		goto e
	}
	y = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 7 {
		goto f
	}
	z = 1
	A = 9
	B = y
	C = 6
g:
	m.StepsLeft = b - 1
	Fn9615(m, A, z, 0, C, B)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
i:
	m.G0 = k + 16
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	D = k + 12
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R&4 != 0 {
		goto j
	}
	o = f
	p = f*24 - 16
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto b
	}
	F = o - 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	if V == 0 {
		o = F
		p = p - 24
		goto k
	}
	q = F
c:
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(d) < uint32(r) {
		goto l
	}
	s = d
m:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = W & 4
	if G != 0 {
		goto n
	}
	I = 1
	i = d
	u = d*24 + 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s {
		e = I
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+u))))
	if aa != 0 {
		j = i
		J = I
		goto d
	}
	i = i + 1
	u = u + 24
	goto o
e:
	w = 1
	m.StepsLeft = b - 1
	Fn9614(m, w, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		x = 0
		z = x
		A = v
		B = 0
		C = x
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	q = f
	goto c
j:
	l = f
	n = f<<4 - 8
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto b
	}
	E = l - 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+n))))
	if T == 0 {
		l = E
		n = n - 16
		goto p
	}
	q = E
	goto c
l:
	s = r
	goto m
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto i
d:
	if uint32(r) <= uint32(j) {
		e = J
		goto a
	}
	if G != 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = ab + j*24
	g = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if g != 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
s:
	e = 4
	goto a
n:
	H = 1
	h = d
	t = d<<4 | 8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == s {
		e = H
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+t))))
	if Y != 0 {
		j = h
		J = H
		goto d
	}
	h = h + 1
	t = t + 16
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ac&64 == 0 {
		ad = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
		e = 262
		goto a
	}
	e = 6
	goto a
}
func Fn7677(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, g, l, c, n, o, d, p, q, e, r, s, f int32
	var t, u int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if h == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if l&4 == 0 {
		e = g
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn9560(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, c, o, int32(156))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	e = c
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	m.StepsLeft = b - 1
	Fn10210(m, e, r, s, f, k, j, f, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(u)
		goto c
	}
d:
	m.StepsLeft = b
	return
}
func Fn7696(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, s, j, t, d, u, v, k, l, w, n, o, p, q, x int32
	var e, y, c, f, g, z, A, r int32
	h = 0
	i = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != i {
		goto c
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn9632(m, d, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	n = d
	o = 9
	p = k
	q = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, o, p, 0, q, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	y = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = -1
	f = e + 16
	g = y
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c ^ -1
	m.StepsLeft = a
	return
c:
	j = 1
	m.StepsLeft = a - 1
	Fn9614(m, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = h
		o = i
		p = h
		q = 0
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
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	A = *(*int32)(unsafe.Add(b, uint32((z^c)&255<<2)+uint32(_consts[80])))
	r = 1
	c = A ^ int32(uint32(c)>>8)
	f = f + r
	g = g - r
	goto f
}
func Fn7821(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, g, j, k, e, l, n, f, o, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9527(m, g)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if e == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if l == 1 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9527(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if o == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn9527(m, f)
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
	m.StepsLeft = a - 1
	Fn26301(m, g)
	b = m.M
	a = m.StepsLeft
	goto b
e:
	m.StepsLeft = a - 1
	Fn26301(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
f:
	m.StepsLeft = a - 1
	Fn26301(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, q, r, e, b, h, i, g, j, f, k, l, s, t, n, o int32
	var p, u, v, w, x, y int32
	_ = w
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == -1 {
		goto b
	}
c:
	e = 0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != 0 {
		goto e
	}
	if l4 != 0 {
		goto f
	}
g:
	if l5&2 != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + e
	m.StepsLeft = c
	return 2
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	f = g
a:
	if f == 0 {
		goto k
	}
	l = f
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b != n {
		goto n
	}
o:
	e = e + t
	goto d
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	f = i
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto m
	}
	l = k
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if o != 0 {
		goto p
	}
	p = l3
q:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	goto o
p:
	p = o
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = c - 1
	w = Fn9448(m, l0, u+v, 0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto i
	}
	m.StepsLeft = c
	return 0
}
func Fn7854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, g, l, n, o, p, e, d, c, h, q, i, r, j int32
	var s int64
	f = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	g = Fn9578(m, k, 16, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = a
		return 0
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = p
	d = o
	c = f
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if e != 0 {
			h = d + 8
			q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
			if q != 0 {
				i = g + c<<4
				r = *(*int32)(unsafe.Add(b, uint32(h)))
				*(*int32)(unsafe.Add(b, uint32(i)+8)) = r
				s = *(*int64)(unsafe.Add(b, uint32(d)))
				*(*int64)(unsafe.Add(b, uint32(i))) = s
				j = c + 1
			} else {
				j = c
			}
			e = e - 1
			d = d + (n<<1&8 ^ 24)
			c = j
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return g
}
func Fn7970(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, g, h, i, d, e, j int32
	f = m.G0
	a = f - 48
	m.G0 = a
	g = *(*int32)(unsafe.Add(c, _consts[81]))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn26287(m, l1)
	c = m.M
	b = m.StepsLeft
	d = 9062005
	*(*int32)(unsafe.Add(c, uint32(a+32))) = d
	*(*int32)(unsafe.Add(c, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = d
	e = base.I32_div_s(74-i, int32(2))
	*(*int32)(unsafe.Add(c, uint32(a)+28)) = e
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = e
	m.StepsLeft = b - 1
	Fn7956(m, 9070658, a+16)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	m.G0 = a + 48
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = l1
	*(*int32)(unsafe.Add(c, uint32(a))) = l0
	m.StepsLeft = b - 1
	Fn7956(m, 9087312, a)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
}
func Fn8050(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, t, l, u, n, h, v, o, w, p, q, r, s, x, y, e int32
	var i, z int32
	var A, j, c, B, f, g, C, D, E, F, d float64
	k = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != k {
		goto d
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 5 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	j = Fn9642(m, h, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if base.F64_eq(j, j) != 0 {
		c = j
		goto c
	}
	p = o
	q = h
	r = 9
	s = 20
f:
	m.StepsLeft = a - 1
	Fn9615(m, r, p, 0, s, q)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	y = m.G0
	e = y - 16
	m.G0 = e
	i = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(i) <= 1072243195 {
		goto g
	}
	if 2146435072 <= uint32(i) {
		goto h
	}
	m.StepsLeft = a - 1
	z = Fn26183(m, c, e)
	b = m.M
	a = m.StepsLeft
	f = *(*float64)(unsafe.Add(b, uint32(e)+8))
	g = *(*float64)(unsafe.Add(b, uint32(e)))
	switch z&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	m.StepsLeft = a - 1
	C = Fn26184(m, g, f, 1)
	b = m.M
	a = m.StepsLeft
	d = C
a:
	m.G0 = e + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return
d:
	l = 1
	m.StepsLeft = a - 1
	Fn9614(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto f
	}
b:
	m.StepsLeft = a
	return
e:
	A = *(*float64)(unsafe.Add(b, uint32(h)))
	c = A
	goto c
g:
	if uint32(i) < 1045430272 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn26184(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	d = B
	goto a
h:
	d = base.F64_sub(c, c)
	goto a
k:
	m.StepsLeft = a - 1
	F = Fn26182(m, g, f)
	b = m.M
	a = m.StepsLeft
	d = base.F64_neg(F)
	goto a
j:
	m.StepsLeft = a - 1
	E = Fn26184(m, g, f, 1)
	b = m.M
	a = m.StepsLeft
	d = base.F64_neg(E)
	goto a
i:
	m.StepsLeft = a - 1
	D = Fn26182(m, g, f)
	b = m.M
	a = m.StepsLeft
	d = D
	goto a
}
func Fn8051(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, t, l, u, n, h, v, o, w, p, q, r, s, x, y, e int32
	var i, z int32
	var A, j, d, B, f, g, C, D, E, F, c float64
	k = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != k {
		goto d
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 5 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	j = Fn9642(m, h, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if base.F64_eq(j, j) != 0 {
		d = j
		goto c
	}
	p = o
	q = h
	r = 9
	s = 20
f:
	m.StepsLeft = a - 1
	Fn9615(m, r, p, 0, s, q)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	y = m.G0
	e = y - 16
	m.G0 = e
	i = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(i) <= 1072243195 {
		goto g
	}
	if 2146435072 <= uint32(i) {
		c = base.F64_sub(d, d)
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn26183(m, d, e)
	b = m.M
	a = m.StepsLeft
	f = *(*float64)(unsafe.Add(b, uint32(e)+8))
	g = *(*float64)(unsafe.Add(b, uint32(e)))
	switch z&3 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	m.StepsLeft = a - 1
	C = Fn26182(m, g, f)
	b = m.M
	a = m.StepsLeft
	c = C
a:
	m.G0 = e + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
d:
	l = 1
	m.StepsLeft = a - 1
	Fn9614(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 0
		p = n
		q = 0
		r = k
		s = n
		goto f
	}
b:
	m.StepsLeft = a
	return
e:
	A = *(*float64)(unsafe.Add(b, uint32(h)))
	d = A
	goto c
g:
	if uint32(i) < 1044816030 {
		c = float64(1)
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn26182(m, d, float64(0))
	b = m.M
	a = m.StepsLeft
	c = B
	goto a
j:
	m.StepsLeft = a - 1
	F = Fn26184(m, g, f, 1)
	b = m.M
	a = m.StepsLeft
	c = F
	goto a
i:
	m.StepsLeft = a - 1
	E = Fn26182(m, g, f)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(E)
	goto a
h:
	m.StepsLeft = a - 1
	D = Fn26184(m, g, f, 1)
	b = m.M
	a = m.StepsLeft
	c = base.F64_neg(D)
	goto a
}
func Fn8052(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, r, j, s, k, f, t, l, u, n, o, p, q, v, w, d int32
	var g, x int32
	var y, h, c, z, A, B, C, e float64
	i = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != i {
		goto d
	}
	f = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 5 {
		goto e
	}
	l = 1
	m.StepsLeft = a - 1
	h = Fn9642(m, f, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if base.F64_eq(h, h) != 0 {
		c = h
		goto c
	}
	n = l
	o = f
	p = 9
	q = 20
f:
	m.StepsLeft = a - 1
	Fn9615(m, p, n, 0, q, o)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	w = m.G0
	d = w - 16
	m.G0 = d
	g = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(g) <= 1072243195 {
		goto g
	}
	if 2146435072 <= uint32(g) {
		goto h
	}
	m.StepsLeft = a - 1
	x = Fn26183(m, c, d)
	b = m.M
	a = m.StepsLeft
	A = *(*float64)(unsafe.Add(b, uint32(d)))
	B = *(*float64)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	C = Fn26209(m, A, B, x&1)
	b = m.M
	a = m.StepsLeft
	e = C
a:
	m.G0 = d + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = e
	m.StepsLeft = a
	return
d:
	j = 1
	m.StepsLeft = a - 1
	Fn9614(m, j, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = 0
		n = k
		o = 0
		p = i
		q = k
		goto f
	}
b:
	m.StepsLeft = a
	return
e:
	y = *(*float64)(unsafe.Add(b, uint32(f)))
	c = y
	goto c
g:
	if uint32(g) < 1044381696 {
		e = c
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn26209(m, c, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	e = z
	goto a
h:
	e = base.F64_sub(c, c)
	goto a
}
func Fn8053(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e := m.M
	var o, D, p, E, q, j, F, r, G, s, t, u, v, H, g int32
	var I, k, c, d, w, a, x, f, y, z, h, A, l, B, C, i float64
	var n int64
	o = 1
	D = *(*int32)(unsafe.Add(e, uint32(l0)+28))
	if D != o {
		goto d
	}
	j = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+56)))
	if F == 5 {
		goto e
	}
	r = 1
	m.StepsLeft = b - 1
	k = Fn9642(m, j, r)
	e = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if base.F64_eq(k, k) != 0 {
		c = k
		goto c
	}
	s = r
	t = j
	u = 9
	v = 20
f:
	m.StepsLeft = b - 1
	Fn9615(m, u, s, 0, v, t)
	e = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(e, uint32(l1)+8)) = 5
	n = base.I64_reinterpret_f64(c)
	g = base.I32_wrap_i64(int64(uint64(n)>>32)) & 2147483647
	if 1072693248 <= uint32(g) {
		goto g
	}
	if uint32(g) <= 1071644671 {
		goto h
	}
	w = float64(1)
	a = base.F64_mul(base.F64_sub(w, base.F64_abs(c)), float64(0.5))
	x = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), w))
	f = base.F64_sqrt(a)
	if 1072640819 <= uint32(g) {
		goto i
	}
	z = float64(0.7853981633974483)
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(f) & -4294967296)
	A = base.F64_div(base.F64_sub(a, base.F64_mul(h, h)), base.F64_add(f, h))
	l = base.F64_add(base.F64_sub(base.F64_sub(z, base.F64_add(h, h)), base.F64_sub(base.F64_mul(base.F64_add(f, f), x), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(A, A)))), z)
j:
	if n < 0 {
		goto k
	}
	B = l
l:
	C = B
m:
	i = C
a:
	*(*float64)(unsafe.Add(e, uint32(l1))) = i
	m.StepsLeft = b
	return
d:
	p = 1
	m.StepsLeft = b - 1
	Fn9614(m, p, p)
	e = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		q = 0
		s = q
		t = 0
		u = o
		v = q
		goto f
	}
b:
	m.StepsLeft = b
	return
e:
	I = *(*float64)(unsafe.Add(e, uint32(j)))
	c = I
	goto c
g:
	if base.I32_wrap_i64(n)|(g-1072693248) != 0 {
		i = base.F64_div(float64(0), base.F64_sub(c, c))
		goto a
	}
	i = base.F64_add(base.F64_mul(c, float64(1.5707963267948966)), float64(7.52316384526264e-37))
	goto a
h:
	if uint32(g+-1048576) < 1044381696 {
		C = c
		goto m
	}
	d = base.F64_mul(c, c)
	i = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), c)
	goto a
i:
	y = base.F64_add(base.F64_mul(f, x), f)
	l = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(y, y), float64(-6.123233995736766e-17)))
	goto j
k:
	B = base.F64_neg(l)
	goto l
}
func Fn8054(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f := m.M
	var o, D, p, E, q, k, F, r, G, s, t, u, v, H, h int32
	var I, l, d, w, e, x, c, y, z, A, a, n, i, B, C, g float64
	var j int64
	o = 1
	D = *(*int32)(unsafe.Add(f, uint32(l0)+28))
	if D != o {
		goto d
	}
	k = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(f, uint32(l0)+56)))
	if F == 5 {
		goto e
	}
	r = 1
	m.StepsLeft = b - 1
	l = Fn9642(m, k, r)
	f = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if base.F64_eq(l, l) != 0 {
		d = l
		goto c
	}
	s = r
	t = k
	u = 9
	v = 20
f:
	m.StepsLeft = b - 1
	Fn9615(m, u, s, 0, v, t)
	f = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(f, uint32(l1)+8)) = 5
	j = base.I64_reinterpret_f64(d)
	h = base.I32_wrap_i64(int64(uint64(j)>>32)) & 2147483647
	if 1072693248 <= uint32(h) {
		goto g
	}
	if uint32(h) <= 1071644671 {
		goto h
	}
	if j < 0 {
		goto i
	}
	A = float64(1)
	a = base.F64_mul(base.F64_sub(A, d), float64(0.5))
	n = base.F64_sqrt(a)
	i = base.F64_reinterpret_i64(base.I64_reinterpret_f64(n) & -4294967296)
	B = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), A)), n), base.F64_div(base.F64_sub(a, base.F64_mul(i, i)), base.F64_add(n, i))), i)
	C = base.F64_add(B, B)
j:
	g = C
a:
	*(*float64)(unsafe.Add(f, uint32(l1))) = g
	m.StepsLeft = b
	return
d:
	p = 1
	m.StepsLeft = b - 1
	Fn9614(m, p, p)
	f = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		q = 0
		s = q
		t = 0
		u = o
		v = q
		goto f
	}
b:
	m.StepsLeft = b
	return
e:
	I = *(*float64)(unsafe.Add(f, uint32(k)))
	d = I
	goto c
g:
	if base.I32_wrap_i64(j)|(h-1072693248) != 0 {
		g = base.F64_div(float64(0), base.F64_sub(d, d))
		goto a
	}
	if 0 <= j {
		goto k
	}
	w = float64(3.141592653589793)
l:
	g = w
	goto a
k:
	w = float64(0)
	goto l
h:
	if uint32(h) < 1012924417 {
		C = float64(1.5707963267948966)
		goto j
	}
	e = base.F64_mul(d, d)
	g = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(d, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), d), float64(1.5707963267948966))
	goto a
i:
	x = float64(1)
	c = base.F64_mul(base.F64_add(d, x), float64(0.5))
	y = base.F64_sqrt(c)
	z = base.F64_sub(float64(1.5707963267948966), base.F64_add(y, base.F64_add(base.F64_mul(y, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), x))), float64(-6.123233995736766e-17))))
	g = base.F64_add(z, z)
	goto a
}
func Fn8055(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var o, C, p, D, q, i, E, r, F, s, t, u, v, G, g, h int32
	var w int32
	var H, j, e, f, b, k, c, x, y, I, J, z, A, l, n float64
	var B int64
	o = 1
	C = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	if C != o {
		goto f
	}
	i = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+56)))
	if E == 5 {
		goto g
	}
	r = 1
	m.StepsLeft = a - 1
	j = Fn9642(m, i, r)
	d = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if base.F64_eq(j, j) != 0 {
		e = j
		goto c
	}
	s = r
	t = i
	u = 9
	v = 20
h:
	m.StepsLeft = a - 1
	Fn9615(m, u, s, 0, v, t)
	d = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(d, uint32(l1)+8)) = 5
	B = base.I64_reinterpret_f64(e)
	g = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1141899264 <= uint32(g) {
		goto i
	}
	if uint32(g) <= 1071382527 {
		goto j
	}
	f = base.F64_abs(e)
	if uint32(g) <= 1072889855 {
		goto k
	}
	if uint32(g) <= 1073971199 {
		goto l
	}
	b = base.F64_div(float64(-1), f)
	h = 3
a:
	k = base.F64_mul(b, b)
	c = base.F64_mul(k, k)
	x = base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	y = base.F64_mul(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(g) <= 1071382527 {
		goto m
	}
	w = h << 3
	I = *(*float64)(unsafe.Add(d, uint32(w)+uint32(_consts[82])))
	J = *(*float64)(unsafe.Add(d, uint32(w)+uint32(_consts[83])))
	z = base.F64_sub(I, base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_add(x, y)), J), b))
	if B < 0 {
		goto n
	}
	A = z
o:
	l = A
d:
	n = l
e:
	*(*float64)(unsafe.Add(d, uint32(l1))) = n
	m.StepsLeft = a
	return
f:
	p = 1
	m.StepsLeft = a - 1
	Fn9614(m, p, p)
	d = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		q = 0
		s = q
		t = 0
		u = o
		v = q
		goto h
	}
b:
	m.StepsLeft = a
	return
g:
	H = *(*float64)(unsafe.Add(d, uint32(i)))
	e = H
	goto c
i:
	if base.F64_ne(e, e) != 0 {
		l = e
		goto d
	}
	n = base.F64_copysign(float64(1.5707963267948966), e)
	goto e
j:
	if 1044381696 <= uint32(g) {
		b = e
		h = -1
		goto a
	}
	l = e
	goto d
k:
	if !(uint32(g) <= 1072037887) {
		b = base.F64_div(base.F64_add(f, float64(-1)), base.F64_add(f, float64(1)))
		h = 1
		goto a
	}
	b = base.F64_div(base.F64_add(base.F64_add(f, f), float64(-1)), base.F64_add(f, float64(2)))
	h = 0
	goto a
l:
	b = base.F64_div(base.F64_add(f, float64(-1.5)), base.F64_add(base.F64_mul(f, float64(1.5)), float64(1)))
	h = 2
	goto a
m:
	n = base.F64_sub(b, base.F64_mul(b, base.F64_add(x, y)))
	goto e
n:
	A = base.F64_neg(z)
	goto o
}
func Fn8065(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, f, q, g, c, r, h, s, i, j, k, l, t, n int32
	var u, d, o float64
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto c
	}
	c = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 5 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	d = Fn9642(m, c, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.F64_eq(d, d) != 0 {
		o = d
		goto b
	}
	i = h
	j = c
	k = 9
	l = 20
e:
	m.StepsLeft = a - 1
	Fn9615(m, k, i, 0, l, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	n = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = n
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9614(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = 0
		i = g
		j = 0
		k = e
		l = g
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*float64)(unsafe.Add(b, uint32(c)))
	o = u
	goto b
f:
	n = 3
	goto g
}
func Fn8068(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, K, r, L, s, h, N, t, O, u, v, w, x, P, d, y int32
	var z int32
	var Q, i, e, R, S, T, A, B, C, U, V, f, j, W, X, Y float64
	var Z, aa, k, D, l, E, g, F, G, H, I, J, c float64
	var n, o, ab, p int64
	q = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != q {
		goto e
	}
	h = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 5 {
		goto f
	}
	t = 1
	m.StepsLeft = b - 1
	i = Fn9642(m, h, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if base.F64_eq(i, i) != 0 {
		e = i
		goto c
	}
	u = t
	v = h
	w = 9
	x = 20
g:
	m.StepsLeft = b - 1
	Fn9615(m, w, u, 0, x, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	n = base.I64_reinterpret_f64(e)
	d = base.I32_wrap_i64(int64(uint64(n)>>52)) & 2047
	if uint32(d-969) < 63 {
		goto h
	}
	if uint32(d) < 969 {
		goto i
	}
	if uint32(d) < 1033 {
		y = 0
		goto d
	}
	if n == -4503599627370496 {
		goto j
	}
	if d == 2047 {
		goto k
	}
	if n < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	S = Fn26189(m, 0)
	a = m.M
	b = m.StepsLeft
	c = S
a:
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
e:
	r = 1
	m.StepsLeft = b - 1
	Fn9614(m, r, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		s = 0
		u = s
		v = 0
		w = q
		x = s
		goto g
	}
b:
	m.StepsLeft = b
	return
f:
	Q = *(*float64)(unsafe.Add(a, uint32(h)))
	e = Q
	goto c
d:
	T = *(*float64)(unsafe.Add(a, _consts[84]))
	A = *(*float64)(unsafe.Add(a, _consts[85]))
	B = base.F64_add(base.F64_mul(e, T), A)
	C = base.F64_sub(B, A)
	U = *(*float64)(unsafe.Add(a, _consts[86]))
	V = *(*float64)(unsafe.Add(a, _consts[87]))
	f = base.F64_add(base.F64_mul(C, U), base.F64_add(base.F64_mul(C, V), e))
	j = base.F64_mul(f, f)
	W = *(*float64)(unsafe.Add(a, _consts[88]))
	X = *(*float64)(unsafe.Add(a, _consts[89]))
	Y = *(*float64)(unsafe.Add(a, _consts[90]))
	Z = *(*float64)(unsafe.Add(a, _consts[91]))
	o = base.I64_reinterpret_f64(B)
	z = base.I32_wrap_i64(o) << 4 & 2032
	aa = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	k = base.F64_add(base.F64_mul(base.F64_mul(j, j), base.F64_add(base.F64_mul(f, W), X)), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(f, Y), Z)), base.F64_add(aa, f)))
	ab = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	p = ab + o<<45
	if y == 0 {
		goto m
	}
	J = base.F64_reinterpret_i64(p)
	c = base.F64_add(base.F64_mul(J, k), J)
	goto a
h:
	y = d
	goto d
i:
	c = float64(1)
	goto a
j:
	c = float64(0)
	goto a
k:
	c = base.F64_add(e, float64(1))
	goto a
l:
	m.StepsLeft = b - 1
	R = Fn26188(m, 0)
	a = m.M
	b = m.StepsLeft
	c = R
	goto a
m:
	if o&2147483648 == 0 {
		goto n
	}
	l = base.F64_reinterpret_i64(p + 4602678819172646912)
	E = base.F64_mul(l, k)
	g = base.F64_add(E, l)
	if base.F64_lt(g, float64(1)) != 0 {
		goto o
	}
	H = g
p:
	I = base.F64_mul(H, float64(2.2250738585072014e-308))
q:
	c = I
	goto a
n:
	D = base.F64_reinterpret_i64(p - 4544132024016830464)
	I = base.F64_mul(base.F64_add(base.F64_mul(D, k), D), float64(5.486124068793689e+303))
	goto q
o:
	F = float64(1)
	G = base.F64_add(g, F)
	H = base.F64_add(base.F64_add(G, base.F64_add(base.F64_add(E, base.F64_sub(l, g)), base.F64_add(g, base.F64_sub(F, G)))), float64(-1))
	goto p
}
func Fn8069(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g := m.M
	var t, P, u, Q, v, l, R, w, S, x, y, z, A, T, i, B int32
	var n, d int32
	var U, o, a, C, j, k, D, b, p, E, e, F, G, H, h, I float64
	var J, q, K, L, N, O, r, f float64
	var s int64
	t = 1
	P = *(*int32)(unsafe.Add(g, uint32(l0)+28))
	if P != t {
		goto g
	}
	l = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(g, uint32(l0)+56)))
	if R == 5 {
		goto h
	}
	w = 1
	m.StepsLeft = c - 1
	o = Fn9642(m, l, w)
	g = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if base.F64_eq(o, o) != 0 {
		a = o
		goto c
	}
	x = w
	y = l
	z = 9
	A = 20
i:
	m.StepsLeft = c - 1
	Fn9615(m, z, x, 0, A, y)
	g = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(g, uint32(l1)+8)) = 5
	s = base.I64_reinterpret_f64(a)
	i = base.I32_wrap_i64(int64(uint64(s)>>32)) & 2147483647
	if 1078159482 <= uint32(i) {
		goto j
	}
	if uint32(i) < 1071001155 {
		goto k
	}
	if 1072734897 < uint32(i) {
		goto d
	}
	if 0 <= s {
		goto l
	}
	n = -1
	j = float64(-1.9082149292705877e-10)
	k = base.F64_add(a, float64(0.6931471803691238))
e:
	D = base.F64_sub(k, j)
	b = D
	d = n
	p = base.F64_sub(base.F64_sub(k, D), j)
m:
	E = base.F64_mul(b, float64(0.5))
	e = base.F64_mul(b, E)
	F = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	G = base.F64_sub(float64(3), base.F64_mul(F, E))
	H = base.F64_mul(e, base.F64_div(base.F64_sub(F, G), base.F64_sub(float64(6), base.F64_mul(b, G))))
	if d == 0 {
		goto n
	}
	h = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(H, p)), p), e)
	switch d + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	J = base.F64_reinterpret_i64(base.I64_extend_i32_u(d+1023) << 52)
	if 57 <= uint32(d) {
		goto q
	}
	L = float64(1)
	N = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-d) << 52)
	if uint32(d) <= 19 {
		goto r
	}
	O = base.F64_add(base.F64_sub(b, base.F64_add(h, N)), L)
s:
	r = base.F64_mul(O, J)
f:
	f = r
a:
	*(*float64)(unsafe.Add(g, uint32(l1))) = f
	m.StepsLeft = c
	return
g:
	u = 1
	m.StepsLeft = c - 1
	Fn9614(m, u, u)
	g = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		v = 0
		x = v
		y = 0
		z = t
		A = v
		goto i
	}
b:
	m.StepsLeft = c
	return
h:
	U = *(*float64)(unsafe.Add(g, uint32(l)))
	a = U
	goto c
k:
	if uint32(i) < 1016070144 {
		r = a
		goto f
	}
	b = a
	d = 0
	p = float64(0)
	goto m
d:
	B = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	C = base.F64_convert_i32_s(B)
	n = B
	j = base.F64_mul(C, float64(1.9082149292705877e-10))
	k = base.F64_add(a, base.F64_mul(C, float64(-0.6931471803691238)))
	goto e
j:
	if base.F64_ne(a, a) != 0 {
		r = a
		goto f
	}
	if s < 0 {
		goto t
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto d
	}
	f = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
t:
	f = float64(-1)
	goto a
l:
	n = 1
	j = float64(1.9082149292705877e-10)
	k = base.F64_add(a, float64(-0.6931471803691238))
	goto e
n:
	f = base.F64_sub(b, base.F64_sub(base.F64_mul(b, H), e))
	goto a
p:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto u
	}
	I = base.F64_sub(b, h)
	f = base.F64_add(base.F64_add(I, I), float64(1))
	goto a
o:
	f = base.F64_add(base.F64_mul(base.F64_sub(b, h), float64(0.5)), float64(-0.5))
	goto a
u:
	f = base.F64_mul(base.F64_sub(h, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
q:
	q = base.F64_add(base.F64_sub(b, h), float64(1))
	if d == 1024 {
		goto v
	}
	K = base.F64_mul(q, J)
w:
	f = base.F64_add(K, float64(-1))
	goto a
v:
	K = base.F64_mul(base.F64_add(q, q), float64(8.98846567431158e+307))
	goto w
r:
	O = base.F64_add(base.F64_sub(L, N), base.F64_sub(b, h))
	goto s
}
func Fn8070(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var o, G, p, H, q, j, I, r, J, s, t, u, v, K, g int32
	var L, k, b, w, x, h, y, z, A, d, B, C, l, D, n, e float64
	var E, i float64
	var f, F int64
	o = 1
	G = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if G != o {
		goto g
	}
	j = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if I == 5 {
		goto h
	}
	r = 1
	m.StepsLeft = a - 1
	k = Fn9642(m, j, r)
	c = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if base.F64_eq(k, k) != 0 {
		b = k
		goto c
	}
	s = r
	t = j
	u = 9
	v = 20
i:
	m.StepsLeft = a - 1
	Fn9615(m, u, s, 0, v, t)
	c = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	w = float64(0)
	f = base.I64_reinterpret_f64(b)
	if f <= 4601133429810003967 {
		goto j
	}
	if uint64(f) <= 9218868437227405311 {
		goto d
	}
	i = b
a:
	*(*float64)(unsafe.Add(c, uint32(l1))) = i
	m.StepsLeft = a
	return
g:
	p = 1
	m.StepsLeft = a - 1
	Fn9614(m, p, p)
	c = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		q = 0
		s = q
		t = 0
		u = o
		v = q
		goto i
	}
b:
	m.StepsLeft = a
	return
h:
	L = *(*float64)(unsafe.Add(c, uint32(j)))
	b = L
	goto c
e:
	i = E
	goto a
f:
	l = base.F64_div(d, base.F64_add(d, float64(2)))
	D = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	n = base.F64_mul(l, l)
	e = base.F64_mul(n, n)
	E = base.F64_add(base.F64_mul(B, float64(0.6931471803691238)), base.F64_add(d, base.F64_sub(base.F64_add(base.F64_mul(l, base.F64_add(D, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(n, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), C), D)))
	goto e
d:
	x = float64(1)
	h = base.F64_add(b, x)
	F = base.I64_reinterpret_f64(h)
	g = base.I32_wrap_i64(int64(uint64(F)>>32)) + 614242
	if 1074790399 < uint32(g) {
		goto k
	}
	y = base.F64_sub(b, base.F64_add(h, float64(-1)))
l:
	if uint32(g) <= 1129316351 {
		goto m
	}
	z = float64(0)
n:
	A = base.F64_convert_i32_s(int32(uint32(g)>>20) - 1023)
	d = base.F64_add(base.F64_reinterpret_i64(F&4294967295|base.I64_extend_i32_u(g&1048575+1072079006)<<32), float64(-1))
	B = A
	C = base.F64_add(base.F64_mul(A, float64(1.9082149292705877e-10)), z)
	goto f
j:
	if 13830554455654793216 <= uint64(f) {
		goto o
	}
	if uint32(base.I32_wrap_i64(int64(uint64(f)>>31))) < 2034237440 {
		goto p
	}
	if 13822319959671308288 <= uint64(f) {
		goto d
	}
	d = b
	B = w
	C = w
	goto f
o:
	if base.F64_eq(b, float64(-1)) != 0 {
		E = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	i = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
p:
	i = b
	goto a
k:
	y = base.F64_add(base.F64_sub(b, h), x)
	goto l
m:
	z = base.F64_div(y, h)
	goto n
}
func Fn8072(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, K, s, L, t, h, N, u, O, v, w, x, y, P, z, i int32
	var j, A int32
	var Q, k, b, B, C, e, l, n, D, E, F, o, p, f, G, H float64
	var g float64
	var d, I, J, q int64
	r = 1
	K = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if K != r {
		goto f
	}
	h = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if N == 5 {
		goto g
	}
	u = 1
	m.StepsLeft = a - 1
	k = Fn9642(m, h, u)
	c = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if base.F64_eq(k, k) != 0 {
		b = k
		goto d
	}
	v = u
	w = h
	x = 9
	y = 20
h:
	m.StepsLeft = a - 1
	Fn9615(m, x, v, 0, y, w)
	c = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	d = base.I64_reinterpret_f64(b)
	if d <= 4503599627370495 {
		goto i
	}
	if 9218868437227405311 < uint64(d) {
		H = b
		goto e
	}
	z = -1023
	I = int64(uint64(d) >> 32)
	if I != 1072693248 {
		goto j
	}
	if base.I32_wrap_i64(d) != 0 {
		q = d
		i = z
		j = 1072693248
		goto a
	}
	g = float64(0)
b:
	*(*float64)(unsafe.Add(c, uint32(l1))) = g
	m.StepsLeft = a
	return
f:
	s = 1
	m.StepsLeft = a - 1
	Fn9614(m, s, s)
	c = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		t = 0
		v = t
		w = 0
		x = r
		y = t
		goto h
	}
c:
	m.StepsLeft = a
	return
g:
	Q = *(*float64)(unsafe.Add(c, uint32(h)))
	b = Q
	goto d
e:
	g = H
	goto b
a:
	A = j + 614242
	B = base.F64_convert_i32_s(int32(uint32(A)>>20) + i)
	C = base.F64_mul(B, float64(0.30102999566361177))
	e = base.F64_add(base.F64_reinterpret_i64(q&4294967295|base.I64_extend_i32_u(A&1048575+1072079006)<<32), float64(-1))
	l = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(e, l)) & -4294967296)
	D = float64(0.4342944818781689)
	E = base.F64_mul(n, D)
	F = base.F64_add(C, E)
	o = base.F64_div(e, base.F64_add(e, float64(2)))
	p = base.F64_mul(o, o)
	f = base.F64_mul(p, p)
	G = base.F64_add(base.F64_mul(o, base.F64_add(l, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(e, n), l))
	H = base.F64_add(F, base.F64_add(base.F64_add(E, base.F64_sub(C, F)), base.F64_add(base.F64_mul(G, D), base.F64_add(base.F64_mul(B, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(G, n), float64(2.5082946711645275e-11))))))
	goto e
k:
	J = base.I64_reinterpret_f64(base.F64_mul(b, float64(1.8014398509481984e+16)))
	q = J
	i = -1077
	j = base.I32_wrap_i64(int64(uint64(J) >> 32))
	goto a
i:
	if base.F64_eq(b, float64(0)) != 0 {
		goto l
	}
	if 0 <= d {
		goto k
	}
	g = base.F64_div(base.F64_sub(b, b), float64(0))
	goto b
l:
	g = base.F64_div(float64(-1), base.F64_mul(b, b))
	goto b
j:
	q = d
	i = z
	j = base.I32_wrap_i64(I)
	goto a
}
func Fn8126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, x, j, d, e, k, l, n, f, o, p, g, h, q, r int32
	var s, i, t, u, v, y, z int32
	_ = y
	w = m.G0
	c = w - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(x) < 11 {
		goto a
	}
	j = l0 + 16
	d = j
	e = 9040276
	k = 9
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if l == n {
		goto c
	}
	p = l - n
d:
	if p != 0 {
		goto e
	}
	v = 25
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	y = Fn26254(m, l0+v, 8813983, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto g
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	f = 1
	o = k - f
	if o != 0 {
		d = d + f
		e = e + f
		k = o
		goto b
	}
	p = 0
	goto d
e:
	g = j
	h = 9040304
	q = 10
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if r == s {
		goto i
	}
	u = r - s
j:
	if u != 0 {
		goto a
	}
	v = 26
	goto f
i:
	i = 1
	t = q - i
	if t != 0 {
		g = g + i
		h = h + i
		q = t
		goto h
	}
	u = 0
	goto j
g:
	m.StepsLeft = a
	return
}
func Fn8127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, a, d, f, g, h, i, j, k, l int32
	e = m.G0
	a = e - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = 65536
	d = 4
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(c, uint32(a))) = 1
	m.StepsLeft = b - 1
	Fn8126(m, l1, a+12, a+8, a+d, a)
	c = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(a)+8))
	m.StepsLeft = b - 1
	Fn9664(m, l0, 8427130, 11, g)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(c, uint32(a)+4))
	m.StepsLeft = b - 1
	Fn9664(m, l0, 8427240, 9, i)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(a)))
	m.StepsLeft = b - 1
	Fn9664(m, l0, 8518364, 7, k)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 16
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn8229(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, q, f, r, c, s, t, g, h, u, i, j, k, l, v int32
	var n, o, w, x, p int32
	d = 0
	e = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != e {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn9632(m, c, g)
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
	i = c
	j = 9
	k = g
	l = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, j, k, 0, l, i)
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
	o = Fn11929(m, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	x = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if x&64 != 0 {
		goto f
	}
	p = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9614(m, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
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
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	n = t
	goto b
f:
	p = 6
	goto g
}
func Fn8231(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, q, f, r, c, s, t, g, h, u, i, j, k, l, v int32
	var n, o, w, x, p int32
	d = 0
	e = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != e {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn9632(m, c, g)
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
	i = c
	j = 9
	k = g
	l = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, j, k, 0, l, i)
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
	o = Fn11928(m, n, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	x = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if x&64 != 0 {
		goto f
	}
	p = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9614(m, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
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
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	n = t
	goto b
f:
	p = 6
	goto g
}
func Fn8342(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, f, h, d, i, j, e, k, l, c, n, o int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 1 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch j - 4 {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9614(m, f, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn9615(m, 1, d, d, d, d)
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
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	k = int32(*(*int8)(unsafe.Add(b, uint32(e)+16)))
	if 57 < k {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = 0
	m.StepsLeft = a - 1
	n = Fn11850(m, e+16, l, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn8370(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, o, g, p, c, q, r, h, i, s, j, k, l, n, t int32
	var d, u, v, w int32
	e = 0
	f = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != f {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9632(m, c, h)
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
	j = c
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = Fn8369(m, d+16, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9614(m, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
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
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	d = r
	goto b
}
func Fn8378(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, o, g, p, c, q, r, h, i, s, j, k, l, n, t int32
	var d, u, v, w int32
	e = 0
	f = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != f {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9632(m, c, h)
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
	j = c
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = Fn8376(m, d+16, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9614(m, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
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
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	d = r
	goto b
}
func Fn8412(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var g, k, a, b, e, h, l, i, j, n, o, f, p int32
	g = 0
	k = *(*int32)(unsafe.Add(d, uint32(l0)))
	a = k + 32
	b = l1
	e = l1<<2 + 8
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = 0
	if base.B2i32(a == h)|base.B2i32(b < 1018) != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(d, uint32(a)))
	if l == 1018 {
		goto d
	}
	i = 1
e:
	j = 0
	if base.B2i32(i == j)|base.B2i32(b < j) != 0 {
		f = g
		goto a
	}
	n = *(*int32)(unsafe.Add(d, uint32(a)))
	if n <= b {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(d, uint32(a+e)))
	f = o
a:
	m.StepsLeft = c
	return f
d:
	p = *(*int32)(unsafe.Add(d, uint32(a)+4))
	a = p
	b = b - 1018
	e = e - 4072
	goto b
c:
	i = base.B2i32(a != h)
	goto e
}
func Fn8568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	_ = t
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d-4)))
	i = *(*int32)(unsafe.Add(a, uint32(d-8)))
	j = *(*int32)(unsafe.Add(a, uint32(i+l2<<3+20)))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, l3, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != -1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[94]))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[95]))
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	r = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[97])))
	s = *(*int32)(unsafe.Add(a, uint32(q+r)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	t = Fn10180(m, p, 0, 8772805, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9603(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, f, g, n, o, p, c, q, r, h, i, s, t int32
	var u, d int32
	_ = t
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = f + 16
	n = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	o = Fn8798(m, l0, g, g+n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
d:
	switch c {
	case 0:
		d = c
		goto b
	case 1:
		h = 8792735
		i = 75654256
		goto e
	default:
	}
	m.StepsLeft = a - 1
	q = Fn8576(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = -1
		goto b
	}
	h = 8713196
	i = 75654232
e:
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	t = Fn10159(m, s, h, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = -1
b:
	m.StepsLeft = a
	return d
c:
	e = 0
	m.StepsLeft = a - 1
	k = Fn8798(m, l0, e, e)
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
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, f, g, n, o, p, c, q, r, h, i, s, t int32
	var u, d int32
	_ = t
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = f + 16
	n = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	o = Fn8796(m, l0, g, g+n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
d:
	switch c {
	case 0:
		d = c
		goto b
	case 1:
		h = 8792504
		i = 75654256
		goto e
	default:
	}
	m.StepsLeft = a - 1
	q = Fn8576(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = -1
		goto b
	}
	h = 8397683
	i = 75654232
e:
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	t = Fn10159(m, s, h, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = -1
b:
	m.StepsLeft = a
	return d
c:
	e = 0
	m.StepsLeft = a - 1
	k = Fn8796(m, l0, e, e)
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
func Fn8592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, f, g, n, o, p, c, q, r, h, i, s, t int32
	var u, d int32
	_ = t
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if j == 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = f + 16
	n = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	o = Fn8784(m, l0, g, g+n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
d:
	switch c {
	case 0:
		d = c
		goto b
	case 1:
		h = 8792601
		i = 75654256
		goto e
	default:
	}
	m.StepsLeft = a - 1
	q = Fn8576(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = -1
		goto b
	}
	h = 8448289
	i = 75654232
e:
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	t = Fn10159(m, s, h, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = -1
b:
	m.StepsLeft = a
	return d
c:
	e = 0
	m.StepsLeft = a - 1
	k = Fn8784(m, l0, e, e)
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
func Fn8691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, e, f, g, d, h, p, q, c, i, j, k, l, r, s, t int32
	var u, n int32
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if o == 6 {
		goto b
	}
	d = 9104388
	h = 0
c:
	m.StepsLeft = a - 1
	Fn8636(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = m.G0
	c = q - 32
	m.G0 = c
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(i)
	if d != 0 {
		goto d
	}
	j = c + 11
e:
	if d != 0 {
		goto f
	}
	k = 0
g:
	l = 1
	m.StepsLeft = a - 1
	r = Fn8644(m, l0, i, j, k, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 75654472 {
		goto h
	}
i:
	m.G0 = c + 32
	if r != 0 {
		goto j
	}
	n = 0
k:
	m.StepsLeft = a
	return n
b:
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if f != 0 {
		goto l
	}
	g = 9104388
m:
	d = g
	h = f
	goto c
l:
	g = e + 16
	goto m
a:
	m.StepsLeft = a
	return 0
d:
	j = d
	goto e
f:
	k = h
	goto g
h:
	m.StepsLeft = a - 1
	Fn8637(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn8686(m, l2, 8713324)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = -1
	goto k
}
func Fn8742(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, n, d, f, o, g, p, h, q, i, r, j, k, s, l, e int32
	if base.B2i32(l0 == 0)|base.B2i32(uint32(l1) <= uint32(l0)) != 0 {
		goto b
	}
	a = l0 + 2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l1) <= uint32(a) {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a-2))))
	if n == 37 {
		goto d
	}
e:
	a = a + 1
	goto c
a:
	m.StepsLeft = c
	return e
b:
	e = 0
	goto a
d:
	d = 1
	f = int32(*(*int8)(unsafe.Add(b, uint32(a-d))))
	if uint32((f-97)&255) < 6 {
		e = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if uint32((o-97)&255) < 6 {
		e = d
		goto a
	}
	g = (f - 48) & 255
	if uint32(g) <= 54 {
		goto f
	}
	h = 0
g:
	q = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	i = (q - 48) & 255
	if uint32(i) <= 54 {
		goto h
	}
	j = 0
i:
	k = h<<4 + j - 45
	if uint32(k) <= 81 {
		goto j
	}
	l = 0
k:
	if l != 0 {
		e = d
		goto a
	}
	goto e
f:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[98]))))
	h = p
	goto g
h:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[98]))))
	j = r
	goto i
j:
	s = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[99])))
	l = s
	goto k
}
func Fn8780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, c, o, p, q, b int32
	switch l1 - 1 {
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
f:
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(b)
	goto f
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = 4
	o = l + n<<(uint(c)%32)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b = p + q<<(uint(c)%32)
	goto a
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	b = j + k<<4
	goto a
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = g + h<<4
	goto a
b:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = e
	goto a
}
func Fn8871(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, f, g, c, d, l, h, i, n, j, o, p, q, r, s int32
	var t int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if k != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	if l1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn26287(m, l1)
	b = m.M
	a = m.StepsLeft
	f = 0
	if f < e {
		goto e
	}
	g = f
f:
	c = g
g:
	m.StepsLeft = a - 1
	d = Fn9575(m, c+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 757932348
	h = d + 4
	if c != 0 {
		goto h
	}
i:
	i = c + 7
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(d+i))) = uint8(n)
	j = c + h
	o = int32(*(*uint8)(unsafe.Add(b, _consts[100])))
	*(*uint8)(unsafe.Add(b, uint32(j)+2)) = uint8(o)
	p = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(p)
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, q, d, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
d:
	c = 0
	goto g
e:
	g = e
	goto f
a:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, h, l1, c)
	goto i
}
func Fn9028(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, c, e, n, f, o, p, g, h, i, j, q, r, s, t int32
	var k, u, v int32
	_ = u
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	e = 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != e {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == 7 {
		goto c
	}
	g = 9
	h = l0 + 48
	i = 6
	j = 1
d:
	m.StepsLeft = a - 1
	Fn9615(m, g, j, 0, i, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(r)+16))
	t = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	k = 0
	m.StepsLeft = a - 1
	u = Fn10180(m, k, k, 8456874, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
b:
	f = 1
	m.StepsLeft = a - 1
	Fn9614(m, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		g = e
		h = d
		i = d
		j = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn9088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k, l, n, o, p int32
	var e, q, r int64
	_ = k
	m.StepsLeft = b - 1
	c = Fn9583(m, 1, 40)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if g&64 == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	i = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	e = 1000000000
	m.StepsLeft = b - 1
	k = Fn26091(m, 0, e, d+8)
	a = m.M
	b = m.StepsLeft
	q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	r = base.I64_div_u_s(q, e)
	m.G0 = d + 16
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	o = Fn13553(m, 6492, c, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return o
	}
a:
	m.StepsLeft = b
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	goto c
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if l&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto e
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	goto g
}
func Fn9182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, j, k, f, l int32
	m.StepsLeft = a - 1
	c = Fn9575(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	d = c + 16
	if l1 != 0 {
		goto c
	}
d:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(h)
	m.StepsLeft = a - 1
	e = Fn9184(m, c, l3, l4&-61456)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = l2
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if j&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l0, l1)
	goto d
}
func Fn9187(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, d, e, k, l, n, o, f, p, q, r, g, h, s, i int32
	var t int64
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto a
	}
	i = -1
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return i
a:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32))(m, k, l, b+12, b+8, n)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g & h
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s&h | g&1
e:
	i = 0
	goto b
c:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q | 1
	goto e
}
func Fn9193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c int32
	d = -1
	b = *(*int32)(unsafe.Add(a, _consts[103]))
	if b == 0 {
		c = d
		goto b
	}
	switch l0 {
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
	default:
		c = d
	}
b:
	return c
a:
	c = 0
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h | 8192
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g & -81
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 32
	goto a
}
func Fn9200(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, d, n, o, p int32
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn9179(m, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn9175(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[104]))
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(b, uint32(c))) = n + 16
	m.StepsLeft = a - 1
	Fn9114(m, 8629106, 8, 9015575, c)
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
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9114(m, 8629106, 8, 8650528, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn9337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, l, n, c, e, f, o, g, h int32
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+64)))
	d = i & 1
	if d != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn9551(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
c:
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	e = 0
	if l4|base.B2i32(d == e) == e {
		goto d
	}
	g = l1
	h = base.B2i32(l3 != 0)
e:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+21)) = uint8(d)
	*(*uint8)(unsafe.Add(b, uint32(c)+20)) = uint8(h)
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	j = Fn9525(m, 28)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	f = Fn9525(m, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
g:
	g = f
	h = 1
	goto e
f:
	base.MemoryCopy(m, f, l1, l2)
	goto g
}
func Fn9398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, C, c, p, q, g, d, h, e, i, r, D, E, j, s, t int32
	var u, k, l, F, G, H, v, w, I, J, K, n, x, y, L, N int32
	var z, O, P, Q, R, A, B, S, o int32
	f = 0
	C = m.G0
	c = C - 272
	m.G0 = c
	p = 8998765
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if q != 0 {
		goto d
	}
	u = p
e:
	k = u
	l = 0
b:
	m.StepsLeft = a - 1
	F = Fn26169(m, l)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	H = Fn26169(m, G)
	b = m.M
	a = m.StepsLeft
	if F-H != 0 {
		goto f
	}
	v = 7
g:
	w = l1 + v
	m.StepsLeft = a - 1
	I = Fn9100(m, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		o = f
		goto c
	}
	K = m.G0
	n = K - 16
	m.G0 = n
	m.StepsLeft = a - 1
	x = Fn26107(m, w, n+12, 75681456, 75681460, 1)
	b = m.M
	a = m.StepsLeft
	y = -1
	if x == y {
		goto h
	}
	L = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a - 1
	N = Fn26105(m, x, L)
	b = m.M
	a = m.StepsLeft
	z = N
i:
	m.G0 = n + 16
	if z < 0 {
		goto j
	}
	A = 1
	B = 0
	m.StepsLeft = a - 1
	Fn7786(m, A, B, B)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = A
c:
	m.G0 = c + 272
	m.StepsLeft = a
	return o
d:
	g = l1 + 1
	d = p
	h = 6
	e = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	r = 0
	if base.B2i32(i == r)|base.B2i32(h == r) != 0 {
		k = d
		l = e
		goto b
	}
	if e != i {
		goto l
	}
m:
	j = 1
	s = d + j
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if t != 0 {
		g = g + j
		d = s
		h = h - j
		e = t
		goto k
	}
	u = s
	goto e
l:
	m.StepsLeft = a - 1
	D = Fn26169(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	E = Fn26169(m, i)
	b = m.M
	a = m.StepsLeft
	if D != E {
		k = d
		l = e
		goto b
	}
	goto m
f:
	v = f
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, _consts[41])) = 44
	z = y
	goto i
j:
	O = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a - 1
	P = Fn9161(m, O, c+16, 256)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = P
	m.StepsLeft = a - 1
	Fn9413(m, l0, l3, l2, 2, 1, 27, 8534218, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = f
	goto c
}
func Fn9423(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, j, k, c, d, l, e, n, f, g int32
	h = *(*int32)(unsafe.Add(a, _consts[106]))
	i = *(*int32)(unsafe.Add(a, _consts[107]))
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	k = *(*int32)(unsafe.Add(a, _consts[109]))
	c = j
	d = k
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
			if l == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(c)))
				n = *(*int32)(unsafe.Add(a, uint32(e)+12))
				if n != i {
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(e)+16))
					g = 0
					*(*int32)(unsafe.Add(a, uint32(f)+100)) = g
					*(*int32)(unsafe.Add(a, uint32(f)+88)) = g
				}
			}
			c = c + (h<<1&8 ^ 24)
			d = d - 1
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return 0
}
func Fn9545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, e, h, c, i, j, k int32
	d = l1 & 2097151
	if d == 0 {
		goto b
	}
	e = l1 & -2097152
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if l0 == h {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9524(m, 8777419)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a - 1
	f = Fn9546(m, l0, l1)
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
d:
	m.StepsLeft = a - 1
	Fn9524(m, 8777419)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(e|int32(uint32(d)>>10)&2044)+432))
	if c < 0 {
		goto e
	}
	if uint32(c) <= 1073741823 {
		goto d
	}
	m.StepsLeft = a
	return c << 12 & 4190208
e:
	i = *(*int32)(unsafe.Add(b, uint32(c&31<<2)+uint32(_consts[110])))
	m.StepsLeft = a
	return i
}
func Fn9599(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, k, l, n, o, p, q, e, f, g, h, i, r, s, j int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[111]))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+224))
		n = *(*int32)(unsafe.Add(a, uint32(b)+220))
		o = *(*int32)(unsafe.Add(a, uint32(b)+208))
		p = *(*int32)(unsafe.Add(a, uint32(b)+212))
		q = *(*int32)(unsafe.Add(a, uint32(b)+216))
		e = q
		f = o
		g = p
		h = l
		i = n
	} else {
		e = d
		f = d
		g = d
		h = d
		i = d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	m.StepsLeft = c - 1
	r = Fn9528(m, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = c
		return 0
	}
	if e|g|f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
		j = 1
	} else {
		j = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	m.StepsLeft = c
	return r
}
func Fn9608(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, q, g, r, c, h, i, j, s, k, f, t, u, v int32
	var w, l, e, x, y, z, n, A int32
	o = m.G0
	d = o - 16
	m.G0 = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	g = Fn11870(m, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = g
	h = g
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 10 {
		goto g
	}
	k = l0
	f = i
h:
	switch f {
	case 0:
		l = 8631125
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
	w = Fn9610(m, f)
	a = m.M
	b = m.StepsLeft
	e = w
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = b - 1
	Fn12106(m, 2, 8526842, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	h = q
	goto f
a:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	f = s
	goto h
d:
	e = l
	goto b
j:
	l = 8679773
	goto d
i:
	e = 8694171
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = v + 16
	goto b
}
func Fn9665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, k, h, r, l, f, s, i, j, n, o, d, g, t, u int32
	var p, e, v, w, x, y, z int32
	_, _ = w, y
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	if 57 < h {
		goto b
	}
	if h <= 47 {
		goto e
	}
f:
	l = c + 28
	f = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	i = base.B2i32(s == 45)
	j = int32(*(*int8)(unsafe.Add(b, uint32(l1+i))))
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
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = d
	if l2 == g {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1+g))))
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
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	y = Fn11477(m, k, l1, l2, c+8)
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
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	w = Fn11488(m, k, v, c+8)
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
	*(*int32)(unsafe.Add(b, uint32(l))) = 0 - d
	goto k
d:
	m.StepsLeft = a
	return
}
func Fn9689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, f, i, j, k int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn26287(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn9575(m, d&-8+24)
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
	Fn9686(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12037(m, c)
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
	base.MemoryCopy(m, f, l3, d)
	goto c
}
func Fn9714(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, d, e, j, k, l, f, n, o, g, h, p, q, r, i int32
	var s, t, v, w, x, y, z int32
	_ = x
	u = m.G0
	c = u - 16
	m.G0 = c
	switch l1 - 3 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	w = *(*int32)(unsafe.Add(b, _consts[112]))
	m.StepsLeft = a - 1
	x = Fn11496(m, w, l0, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn12106(m, 2, 9024358, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto g
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	if v == 1953069157 {
		goto b
	}
	goto a
f:
	g = l0
	h = 8709573
	p = 5
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q == r {
		goto i
	}
	t = q - r
j:
	if t != 0 {
		goto a
	}
	goto b
d:
	d = l0
	e = 8727457
	j = 3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if k == l {
		goto l
	}
	o = k - l
m:
	if o == 0 {
		goto b
	}
	goto a
l:
	f = 1
	n = j - f
	if n != 0 {
		d = d + f
		e = e + f
		j = n
		goto k
	}
	o = 0
	goto m
i:
	i = 1
	s = p - i
	if s != 0 {
		g = g + i
		h = h + i
		p = s
		goto h
	}
	t = 0
	goto j
c:
	m.StepsLeft = a
	return
}
func Fn9746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, e, l int32
	m.StepsLeft = a - 1
	c = Fn9575(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	d = c + 16
	if l3 != 0 {
		goto c
	}
d:
	g = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+d))) = uint8(g)
	m.StepsLeft = a - 1
	h = Fn9745(m, l0, l1, c, l4, l5)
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
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn9758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, j, d, c, t, k, l, n, e, f, g, h, u, v, o, p int32
	var i, q, w, r, x, y, z, A, B int32
	s = *(*int32)(unsafe.Add(b, _consts[96]))
	j = *(*int32)(unsafe.Add(b, uint32(s)+12))
	d = *(*int32)(unsafe.Add(b, uint32(j)+12))
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != t {
		goto c
	}
	k = 16
	l = c + k
	n = j + k
	if l == n {
		goto e
	}
	e = l
	f = n
	g = d
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	h = 1
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[113]))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[113]))))
	if o == p {
		e = e + h
		f = f + h
		g = g - h
		goto f
	}
	i = o - p
d:
	if i != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&64 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	r = w - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.StepsLeft = a - 1
	y = Fn9759(m, 275, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.StepsLeft = a
	return y
c:
	m.StepsLeft = a - 1
	A = Fn9760(m, 517, l0, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = a
	return A
e:
	i = 0
	goto d
g:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
h:
	m.StepsLeft = a - 1
	Fn26301(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn9803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	d = c - 68
	if 5 < uint32(d) {
		switch c - 774 {
		case 0:
			*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l1
			m.StepsLeft = a
			return l0
		case 1:
			base.Wasm_trap_unreachable()
			for {
			}
		case 2:
			*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l1
			m.StepsLeft = a
			return l0
		default:
			if c == 139 {
				m.StepsLeft = a - 1
				e = Fn9772(m, l0, l1)
				b = m.M
				a = m.StepsLeft
				f = m.ExcPending
				if f != 0 {
					m.StepsLeft = a
					return 0
				}
				m.StepsLeft = a
				return e
			}
			*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l1
			m.StepsLeft = a
			return l0
		}
	} else {
		if d != 3 {
			*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l1
			m.StepsLeft = a
			return l0
		}
		*(*int32)(unsafe.Add(b, uint32(l0)+36)) = l1
		m.StepsLeft = a
		return l0
	}
}
func Fn9825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, d, b, e, h, i, j, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(c, uint32(l2)+16))
	if b&2 != 0 {
		e = 8857805
		goto a
	}
	if b&1 != 0 {
		e = 8861730
		goto a
	}
	if b&65536 != 0 {
		e = 8858001
		goto a
	}
	if b&268435456 == 0 {
		goto b
	}
	e = 8859812
a:
	h = *(*int32)(unsafe.Add(c, uint32(l2)+4))
	*(*int32)(unsafe.Add(c, uint32(d))) = h
	m.StepsLeft = a - 1
	i = Fn12089(m, 0, e, d)
	c = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	f = i
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
b:
	*(*int32)(unsafe.Add(c, uint32(l2)+16)) = b | 32768
	f = 0
	goto d
c:
	m.StepsLeft = a
	return 0
}
func Fn9938(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, k, e, l, n, o, p int32
	c = *(*int32)(unsafe.Add(b, _consts[114]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[115]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, _consts[116]))
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn11501(m, 75657716)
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
	Fn11498(m, c)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[114]))
	m.StepsLeft = a - 1
	Fn9527(m, g)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(b, _consts[114])) = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn11498(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a - 1
	Fn9527(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[115])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn11498(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	Fn9527(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[116])) = 0
	goto g
}
func Fn9970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, e, k, l, n int32
	f = l1
	m.StepsLeft = b - 1
	c = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(f)
	if l2 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	if d == 1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
b:
	if l3 == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	if e == 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
c:
	if l0 != 0 {
		goto g
	}
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	h = Fn9972(m, l2+8)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	goto b
f:
	m.StepsLeft = b - 1
	k = Fn9972(m, l3+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
g:
	m.StepsLeft = b - 1
	Fn26336(m, l0, c, 4)
	a = m.M
	b = m.StepsLeft
	goto d
	goto d
}
func Fn10007(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, f, k, l, d, n, o, p, q int32
	g = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if g&1 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = 101
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(i)
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		d = e
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if j == 0 {
		d = 1
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = l
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n == 1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	o = Fn9972(m, l0+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	m.StepsLeft = b
	return
}
func Fn10025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, d, h, i, j, e, k, l, n int32
	f = l1
	m.StepsLeft = b - 1
	c = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(f)
	if l2 == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	if d == 1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
b:
	if l3 == 0 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	if e == 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
c:
	if l0 != 0 {
		goto g
	}
d:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	h = Fn9972(m, l2+8)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	goto b
f:
	m.StepsLeft = b - 1
	k = Fn9972(m, l3+8)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
g:
	m.StepsLeft = b - 1
	Fn26336(m, l0, c, 2)
	a = m.M
	b = m.StepsLeft
	goto d
	goto d
}
func Fn10060(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, t, n, u, v, c, g, h, o, p, q, w, r, x, y int32
	var d, i, j, s, z, e, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(k) < uint32(l) {
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k - l
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 8
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = v
	g = t + n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = base.B2i32(c == 0)
	if c == 0 {
		f = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 7 <= uint32(o) {
		goto e
	}
f:
	c = c - 1
	g = g + (u<<1&n ^ 24)
	goto d
a:
	m.StepsLeft = b
	return f
e:
	if o != 7 {
		f = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) < uint32(q) {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p - q
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 8
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = y
	i = w + r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = base.B2i32(d == 0)
	if d == 0 {
		e = j
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 7 <= uint32(s) {
		goto h
	}
c:
	d = d - 1
	i = i + (x<<1&r ^ 24)
	goto g
i:
	if e == 0 {
		f = h
		goto a
	}
	goto f
b:
	goto i
h:
	if s != 7 {
		e = j
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn10060(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		e = j
		goto b
	}
	goto c
	goto c
}
func Fn10071(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, d, e, n, g, o, p, f, h, i, q, j, k, r, s int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[118]))
	if e == d {
		f = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if n&64 != 0 {
		f = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[119]))
	if g == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	f = base.B2i32(p&2 == 0)
b:
	h = f
e:
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[119]))
	if i == 0 {
		goto f
	}
	if l0 != 2 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 0 {
		goto g
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8445265, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l0 == 2 {
		goto h
	}
	j = 8820463
i:
	if l0 == 1 {
		goto j
	}
	k = j
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn12108(m, 64, 8677013, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = base.B2i32(o != 0)
	goto e
h:
	j = 8445445
	goto i
j:
	k = 8672467
	goto k
c:
	m.StepsLeft = b
	return
}
func Fn10144(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, j, k, f, g, c, e, l, h, n, o, p, q, i int32
	d = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = k<<(uint(d)%32)&8 ^ 24
	g = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = j + f*(g-d)
	e = g
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		i = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if l != 0 {
		goto d
	}
b:
	c = c + (0 - f)
	e = e - 1
	goto c
a:
	m.StepsLeft = b
	return i
e:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	i = q + 1
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if n&64 != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn10163(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, e, a, f, g, h, i, j, k, l, n, o int32
	_ = n
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(b, _consts[120]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	m.StepsLeft = c - 1
	h = Fn9652(m, f, 9054382, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != -1 {
		goto c
	}
b:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(a)+28))
	k = *(*int32)(unsafe.Add(b, uint32(a)+24))
	l = *(*int32)(unsafe.Add(b, uint32(a)+20))
	m.StepsLeft = c - 1
	n = Fn10161(m, l0, j, k, l)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10175(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, f, d, o, g, p, h, q, r, s, e, t int32
	var u, v, w, i, x, y, z int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = *(*int32)(unsafe.Add(a, _consts[121]))
	if f != d {
		goto d
	}
	h = d
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[96]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+124))
	m.StepsLeft = b - 1
	e = Fn9745(m, h, q, s, 1, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[52]))
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 10 {
		goto f
	}
	i = e
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	y = Fn10174(m, x, 1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	m.StepsLeft = b - 1
	o = Fn11916(m, f, d)
	a = m.M
	b = m.StepsLeft
	if o&1 != 0 {
		goto h
	}
	g = 75659920
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = p
	goto e
h:
	g = 75659796
	goto i
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w + 8
	goto g
}
func Fn10249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, d, e, f, j, c, g, k, b, l, h int32
	var n int64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d&65280 == 0 {
		b = l2
		goto a
	}
	if d&255 == 10 {
		goto c
	}
	c = l2
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	b = c
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0+l1<<4)+48)) = n
	h = l
e:
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<4)+56)) = h
	return
b:
	h = 1
	goto e
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = e + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if j == 0 {
		b = f
		goto a
	}
	c = f
	goto d
}
func Fn10320(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 0 {
		goto c
	}
	f = e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn11880(m, l0+l, l0+i, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12036(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn10274(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = 75657976
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn10322(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn11880(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12036(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn10274(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 75657976
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn10326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, i, j, k, e, l, n, o, p, f, g, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = l0 + h
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	switch e + 1 {
	case 0:
		f = 0
		goto b
	case 1:
		goto c
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = base.I32_rem_s(o, e)
	f = p
b:
	g = l0 + k
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	m.StepsLeft = a
	return l1 + 28
a:
	m.StepsLeft = a - 1
	q = Fn10325(m, l0, l1, d, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a - 1
	l = Fn10327(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn10328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, j, k, e, l, n, o, p, f, g, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if i != 4 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if j != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	switch e + 1 {
	case 0:
		f = 0
		goto b
	case 1:
		goto c
	default:
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = base.I32_rem_s(o, e)
	f = p
b:
	g = l0 + k
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	m.StepsLeft = a
	return l1 + 28
a:
	m.StepsLeft = a - 1
	q = Fn10325(m, l0, l1, d, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a - 1
	l = Fn10327(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return l
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn10329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, l, e, n, o, p, q, f, g, r, s int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = l0 + h
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if j != 4 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if k != 4 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	switch e + 1 {
	case 0:
		f = 0
		goto b
	case 1:
		goto c
	default:
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	q = base.I32_rem_s(p, e)
	f = q
b:
	g = l0 + l
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(g))) = f
	m.StepsLeft = a
	return l1 + 28
a:
	m.StepsLeft = a - 1
	r = Fn10325(m, l0, l1, d, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	m.StepsLeft = a
	return r
c:
	m.StepsLeft = a - 1
	n = Fn10327(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return n
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn10365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 0 {
		goto c
	}
	f = e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn11877(m, l0+l, l0+i, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12036(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn10274(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = 75657976
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn10367(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn11877(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12036(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn10274(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 75657976
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn10379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn11883(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12036(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn10274(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 75657976
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn10646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, c, k, l, n, o, p, d, q, f, r, g, s, t int32
	var u, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	n = Fn11870(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if q == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn12036(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = u
d:
	m.StepsLeft = b
	return h + 28
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	h = l1
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn10745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, d, e, f, g, k, l, n, o, p, q, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch j - 8 {
	case 0:
		f = c
		goto b
	default:
	case 2:
		goto d
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s + 28
e:
	if e != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10268(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto a
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+44))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, g, k, l+n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if e != 8 {
		goto e
	}
	f = d + 8
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn10920(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, h, e, i, j, k, l, n, o, p, q, r, c int32
	_, _, _ = f, j, p
	f = 75658312
	g = *(*int32)(unsafe.Add(a, _consts[122]))
	d = g + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(d) < uint32(h) {
		c = l1
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = e
	i = *(*int32)(unsafe.Add(a, _consts[123]))
	if i == e {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 75661740
	k = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = 75661740
	q = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = r
a:
	m.StepsLeft = b
	return c + 28
b:
	m.StepsLeft = b
	return 0
}
func Fn10944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, d, e, j, f, k, l, n, g, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = l0 + i
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch d - 6 {
	case 0:
		f = c
		goto c
	case 1, 2, 3:
		goto a
	case 4:
		goto e
	default:
	}
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10267(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[52]))
	if n != 0 {
		goto d
	}
a:
	g = 0
	m.StepsLeft = a - 1
	Fn12112(m, g, 8662963, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p
c:
	m.StepsLeft = a - 1
	Fn10942(m, h, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if j != 6 {
		goto a
	}
	f = e + 8
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn10984(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, c, k, l, g, h, n, o, d, e, p, i, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = f + j
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = 1
	if int32(uint32(l)>>(uint(g<<(uint(h)%32)+6)%32))&h != 0 {
		m.StepsLeft = b - 1
		n = Fn10982(m, l0, l1, g, c)
		a = m.M
		b = m.StepsLeft
		o = m.ExcPending
		if o != 0 {
			m.StepsLeft = b
			return 0
		}
		m.StepsLeft = b
		return n
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if i&65280 != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	} else {
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn11017(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, c, n, h, i, o, j, e, p, q, r, s, f, t, u int32
	var v, g, w, x, y, z, k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 7 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	g = Fn11018(m, u, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = x
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = z + 28
	goto f
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 10 {
		goto g
	}
	j = c
	e = h
h:
	if e == 0 {
		goto i
	}
	if e == 8 {
		goto j
	}
	m.StepsLeft = b - 1
	s = Fn9610(m, e)
	a = m.M
	b = m.StepsLeft
	f = s
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8724255, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = o
	goto h
i:
	f = 8631125
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = r + 16
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn11139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, e, f, l, g, n, o, p, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 2 <= uint32(i) {
		goto a
	}
	h = l1 + 28
b:
	m.StepsLeft = b
	return h
a:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + k
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if f&65280 != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if n != 1 {
		h = g
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn10297(m, l0, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	m.StepsLeft = b
	return o
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn11147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 0 {
		goto c
	}
	f = e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn11900(m, l0+l, l0+i, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12036(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn10274(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = 75657976
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn11149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, f, k, l, n, o, p, c, q, g, r, h, s int32
	var t, u int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 0 {
		goto c
	}
	f = e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	n = Fn11900(m, l0+k, f, l0+l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12036(m, s)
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
c:
	m.StepsLeft = b - 1
	Fn10274(m, d, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		f = 75657976
		goto d
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn11189(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, f, C, D, g, b, E, d, F, G, H, h, i, j, I int32
	var J int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch k - 1 {
	case 0:
		goto b
	case 1, 2:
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
	default:
		g = 0
	}
j:
	b = g
a:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto k
	}
	h = 6
	i = b
l:
	j = l0 + E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c
	return I + 28
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	B = Fn11727(m, A)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, _consts[96]))
	if B != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+192))
	g = D
	goto j
h:
	y = *(*int32)(unsafe.Add(a, _consts[96]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b = z
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[96]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+184))
	b = x
	goto a
f:
	u = *(*int32)(unsafe.Add(a, _consts[96]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+120))
	b = v
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[96]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+180))
	b = t
	goto a
d:
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+176))
	b = r
	goto a
c:
	o = *(*int32)(unsafe.Add(a, _consts[96]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+172))
	b = p
	goto a
b:
	l = *(*int32)(unsafe.Add(a, _consts[96]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+168))
	b = n
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(f)+188))
	b = C
	goto a
k:
	m.StepsLeft = c - 1
	d = Fn9551(m)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
		*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
		G = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(G)
		J = *(*int64)(unsafe.Add(a, _consts[126]))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = J
		H = *(*int32)(unsafe.Add(a, _consts[127]))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
		h = 262
		i = d
		goto l
	}
	m.StepsLeft = c
	return 0
}
func Fn11325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, l, g, h, i, n, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = e + 1
	if c < e {
		f = 5
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
		g = 1105199104
		h = 0
		i = f
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = k
		h = c
		i = l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	return l1 + 28
}
func Fn11329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, l, g, h, i, n, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = e - 1
	if e <= c {
		f = 5
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
		g = -1042284544
		h = 2097152
		i = f
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = k
		h = c
		i = l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	return l1 + 28
}
func Fn11346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, i, j, k, l, n, c, d, o, p, e, g, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(i)>>(uint(j<<1+6)%32))&3 != 0 {
		m.StepsLeft = b - 1
		k = Fn10683(m, l0, l1)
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
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = f + p
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if g&65280 != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	} else {
	}
	m.StepsLeft = b
	return l1 + 28
}
func Fn11351(m *base.Module, l0 int32) {
	a := m.M
	var h, o, i, p, q, r, s, t, u, b, v, w, e, x, y, d int32
	var z, f, A, j, k, B, C, D, E, l, g, n, F, c, G int32
	var H int64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))))
	i = *(*int32)(unsafe.Add(a, _consts[129]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i+h<<2)+2)))
	if p&128 == 0 {
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
		if uint32(r) <= uint32(q) {
		} else {
			s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
			*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(t)
			*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(s)
			H = *(*int64)(unsafe.Add(a, uint32(l0)+4))
			*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(H, int64(32))
		}
	}
	u = *(*int32)(unsafe.Add(a, _consts[130]))
	b = *(*int32)(unsafe.Add(a, uint32(i+o<<2)))
	if b&65536 != 0 {
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
		w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[131])))
		e = w
	} else {
		e = 0
	}
	if b&131072 != 0 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
		y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[131])))
		d = y + e*5
	} else {
		d = e
	}
	if uint32(b) < 262144 {
		c = d
	} else {
		if b&524288 != 0 {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
			f = d<<1 | base.B2i32(z != 0)
			A = *(*int32)(unsafe.Add(a, _consts[132]))
			if A != -1 {
				j = f + 2
			} else {
				j = f
			}
			if int32(uint32(b&33554432)>>25) != 0 {
				k = j
			} else {
				k = f
			}
			c = k
		} else {
			if b&1048576 != 0 {
				B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				c = d<<1 | base.B2i32(uint32(B) < 13)
			} else {
				if b&262144 != 0 {
					C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
					D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[131])))
					c = D + d*5
				} else {
					if b&16777216 != 0 {
						E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
						l = 1
						c = E&l | d<<(uint(l)%32)
					} else {
						if b&2097152 != 0 {
							g = d * 3
							n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
							if n != 34 {
								if n != 18 {
									c = g
								} else {
									c = g + 1
								}
							} else {
								c = g + 2
							}
						} else {
							if b&33554432 == 0 {
								c = d
							} else {
								F = *(*int32)(unsafe.Add(a, _consts[132]))
								c = d<<1 | base.B2i32(F != -1)
							}
						}
					}
				}
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(u+(c+b&65535)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	return
}
func Fn11354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, d, s, t, u, e, f, g, h, F, G, v, w, i int32
	var H, I, c, x, y, J, z, A, B, j, k, l, n, K, L, C int32
	var D, o, N, O, P, E int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+260))
	d = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if p == d {
		goto e
	}
	c = p
	x = q
f:
	y = *(*int32)(unsafe.Add(a, uint32(x)+264))
	J = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if c != J {
		goto a
	}
	z = 16
	A = l0 + z
	B = y + z
	if A == B {
		goto g
	}
	j = A
	k = B
	l = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto i
	}
	n = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[113]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[113]))))
	if C == D {
		j = j + n
		k = k + n
		l = l - n
		goto h
	}
	o = C - D
b:
	if o != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b
	return N
c:
	m.StepsLeft = b
	return E
e:
	s = 16
	t = l0 + s
	u = r + s
	if t == u {
		goto j
	}
	e = t
	f = u
	g = d
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto l
	}
	h = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[113]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[113]))))
	if v == w {
		e = e + h
		f = f + h
		g = g - h
		goto k
	}
	i = v - w
d:
	if i == 0 {
		E = l1
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[96]))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = I
	x = H
	goto f
j:
	i = 0
	goto d
l:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
a:
	m.StepsLeft = b - 1
	O = Fn10214(m, l0, 0, 128)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto m
	}
	E = O
	goto c
g:
	o = 0
	goto b
i:
	o = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto b
m:
	m.StepsLeft = b
	return 0
}
func Fn11364(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, h, i, f, j, k, g, l, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = d
	if d != 0 {
		goto b
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if h&8 != 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = f
	j = *(*int32)(unsafe.Add(a, _consts[124]))
	if j != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if k == 0 {
		goto g
	}
	g = 8777191
h:
	l = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	Fn12112(m, l, g, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	e = l0 + 48
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = i
	goto e
g:
	m.StepsLeft = b - 1
	Fn12108(m, 1, 8763122, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = 8423499
	goto h
a:
	m.StepsLeft = b
	return
}
func Fn11377(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, c, e, i, f, j, k, l, n, o int32
	var g int64
	m.StepsLeft = a - 1
	Fn12037(m, l0+120)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+160)) = g
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(l0)+168)) = g
	*(*int32)(unsafe.Add(b, uint32(l0)+176)) = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if c == d {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+144)) = e
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	f = i - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	if f == e {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11381(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn12037(m, l0+192)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11815(m, l0)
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
c:
	m.StepsLeft = a - 1
	Fn11809(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11418(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, k, e, l, n, d, o, f, p int32
	_ = l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn11411(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	if j != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if k == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	o = *(*int32)(unsafe.Add(a, uint32(c)+92))
	f = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	e = 0
	m.StepsLeft = b - 1
	l = Fn10159(m, e, 8790570, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn11443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, d, f, g, h int32
	var i, j int64
	m.StepsLeft = b - 1
	c = Fn9553(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 280
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934572
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 8
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 8589934594
	m.StepsLeft = b - 1
	d = Fn9560(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 8
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		i = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
		h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
		j = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn11458(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var k, g, h, i, j, c, d, e, l, n, o, p, q, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	g = 24
	h = k * g
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i + h
	c = j - 12
	d = l1*g - h
	e = j
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(e-16))))
			if l != 0 {
				n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n - 1
				o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				p = *(*int32)(unsafe.Add(a, uint32(c+4)))
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(i+(o|p)<<2))) = q
			} else {
			}
			f = 24
			c = c - f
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
func Fn11512(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var i, c, j, g, d, k, l, h, e, n, o, f int32
	i = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if j&4 != 0 {
		goto c
	}
	h = 8
	e = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == c {
		f = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n+h))))
	if o != 0 {
		goto b
	}
	h = h + 24
	e = e + 1
	goto d
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
c:
	g = 8
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == c {
		f = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k+g))))
	if l == 0 {
		g = g + 16
		d = d + 1
		goto e
	}
	f = d
	goto a
b:
	f = e
	goto a
	goto b
}
func Fn11601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, c, h, i, d, j, f int32
	_ = j
	if 3 <= uint32(l0) {
		m.StepsLeft = b - 1
		Fn12106(m, 2, 8734838, 0)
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
	*(*int32)(unsafe.Add(a, _consts[134])) = l0
	*(*int32)(unsafe.Add(a, _consts[135])) = 1
	*(*int32)(unsafe.Add(a, _consts[136])) = l1
	e = 0
	if l1 == e {
		d = e
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if h&64 != 0 {
			d = c
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
			d = c
		}
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = d
	j = 75662128
	*(*int32)(unsafe.Add(a, _consts[138])) = 0
	*(*int64)(unsafe.Add(a, _consts[139])) = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = 4
	f = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = f
	m.StepsLeft = b
	return f
}
func Fn11614(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, e, f, j, k, l, g, n, h, o int32
	_ = k
	m.StepsLeft = a - 1
	c = Fn9575(m, 24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 22
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	f = 16
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(j)
	*(*uint8)(unsafe.Add(b, uint32(c+17))) = uint8(e)
	m.StepsLeft = a - 1
	k = Fn11613(m, l0, c, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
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
		goto c
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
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
	m.StepsLeft = a - 1
	Fn26301(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11621(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var y, z, A, d, e, f, g, ab, ac, B, C, h, ad, i, D, E int32
	var j, k, l, n, ae, af, F, G, o, ag, H, I, J, p, q, r int32
	var s, ah, ai, K, L, t, u, c, v, N, O, P, aj, Q, R, S int32
	var T, U, w, V, W, X, Y, ak, Z, x, aa int32
	if l0 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if y == 4 {
		goto g
	}
	i = y
h:
	if i == 3 {
		goto i
	}
	H = i
j:
	if H == 2 {
		goto k
	}
l:
	u = l0 + 16
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = u + 1
	v = int32(*(*int8)(unsafe.Add(b, uint32(u))))
	N = v & 255
	if base.B2i32(N == 32)|base.B2i32(4294967290 < uint32(v-14)) != 0 {
		u = c
		goto m
	}
	O = 1
	switch N - 43 {
	case 0:
		P = O
		goto b
	default:
	case 2:
		goto n
	}
	Q = c - 1
	R = v
	S = O
o:
	T = 0
	U = R - 48
	if uint32(U) <= 9 {
		goto p
	}
	x = T
q:
	if S != 0 {
		goto r
	}
	aa = x
s:
	m.StepsLeft = a
	return base.B2i32(aa != 0)
f:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 1
g:
	z = l0 + 16
	A = 8679773
	if z == A {
		goto t
	}
	d = z
	e = A
	f = 4
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto v
	}
	g = 1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[113]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[113]))))
	if B == C {
		d = d + g
		e = e + g
		f = f - g
		goto u
	}
	h = B - C
c:
	if h == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = ad
	goto h
t:
	h = 0
	goto c
v:
	h = 0
	goto c
i:
	D = l0 + 16
	E = 8505096
	if D == E {
		goto w
	}
	j = D
	k = E
	l = 3
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto y
	}
	n = 1
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[113]))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(ae)+uint32(_consts[113]))))
	if F == G {
		j = j + n
		k = k + n
		l = l - n
		goto x
	}
	o = F - G
d:
	if o == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	H = ag
	goto j
w:
	o = 0
	goto d
y:
	o = 0
	goto d
k:
	I = l0 + 16
	J = 8605806
	if I == J {
		goto z
	}
	p = I
	q = J
	r = 2
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		goto B
	}
	s = 1
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[113]))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+uint32(_consts[113]))))
	if K == L {
		p = p + s
		q = q + s
		r = r - s
		goto A
	}
	t = K - L
e:
	if t == 0 {
		goto a
	}
	goto l
z:
	t = 0
	goto e
B:
	t = 0
	goto e
b:
	aj = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	Q = c
	R = aj
	S = P
	goto o
n:
	P = 0
	goto b
p:
	w = Q + 1
	V = U
	W = T
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 10
	Y = W*X - V
	ak = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	Z = ak - 48
	if uint32(Z) < uint32(X) {
		w = w + 1
		V = Z
		W = Y
		goto C
	}
	x = Y
	goto q
r:
	aa = 0 - x
	goto s
}
func Fn11625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, e, k, f, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	h = Fn11623(m, l0, 1, c+12)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	m.StepsLeft = a - 1
	Fn12106(m, 2, 8862074, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if e&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)))
	f = k - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9527(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn26301(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn11681(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, f, g, b, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var h, O, P, i, Q, j, R, S, T, d, U int32
	var V, W, X, Y, Z, aa, ab int64
	_ = x
	e = 0
	k = m.G0
	f = k - 144
	m.G0 = f
	g = 8
	b = f + g
	l = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = 75662668
	V = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = V
	W = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = W
	m.StepsLeft = c - 1
	Fn11976(m, s, 4)
	a = m.M
	c = m.StepsLeft
	X = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	t = 75662704
	Y = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	m.StepsLeft = c - 1
	Fn11976(m, t, g)
	a = m.M
	c = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	Z = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aa
	m.StepsLeft = c - 1
	Fn11963(m)
	a = m.M
	c = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = 75657556
	ab = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(ab, int64(32))
	y = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	z = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	D = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	F = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	H = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int32)(unsafe.Add(a, _consts[157])) = e
	I = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	m.StepsLeft = c - 1
	J = Fn11680(m, l0)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if i == 0 {
		goto e
	}
c:
	m.StepsLeft = c - 1
	j = Fn11682(m, 2)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i != 0 {
		d = j
		goto b
	}
	m.StepsLeft = c - 1
	Fn12110(m)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn12111(m)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = j
b:
	m.StepsLeft = c - 1
	Fn11673(m, f+8)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.G0 = f + 144
		m.StepsLeft = c
		return d
	}
a:
	m.StepsLeft = c
	return 0
d:
	L = *(*int32)(unsafe.Add(a, _consts[52]))
	if L != 0 {
		d = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = N + 16
	if l1 == 8 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn12099(m, 1, h)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = e
	goto b
f:
	m.StepsLeft = c - 1
	Fn12099(m, 2, h)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = e
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[170])) = 0
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(Q)
	goto c
	goto c
}
func Fn11717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, o, e, d, f, p, B, q, C, r, s, g, t, D, u int32
	var h, E, i, j, v, F, k, G, w, x, y, H, l, z, I, J int32
	var n int32
	A = m.G0
	c = A - 32
	m.G0 = c
	if l0 != 0 {
		goto g
	}
h:
	e = 0
	if l1 == e {
		n = e
		goto b
	}
	d = c + 28
	f = *(*int32)(unsafe.Add(a, _consts[171]))
	if f == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != 1 {
		goto j
	}
	s = p
k:
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if d != 0 {
		goto l
	}
m:
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = D + 16
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[171]))
	if j == i {
		l = i
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if F == 1 {
		y = v
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn10194(m, j)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch G - 1 {
	case 0:
		y = k
		goto e
	case 1:
		goto n
	default:
		l = i
	}
d:
	z = l
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn12114(m, 8748677, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto p
	}
	n = e
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = J
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(l2 == o)|base.B2i32(l3 == o) != 0 {
		goto q
	}
	goto h
a:
	h = 9104388
	goto c
f:
	u = 9104388
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	h = u
	goto c
i:
	if d != 0 {
		goto f
	}
	goto a
r:
	if d == 0 {
		goto a
	}
	goto f
j:
	m.StepsLeft = b - 1
	q = Fn10194(m, f)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = 1
	if uint32(r) < uint32((C-r)&255) {
		goto r
	}
	s = q
	goto k
l:
	if g != 0 {
		goto s
	}
	t = 9104388
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	goto m
s:
	t = 8949230
	goto t
e:
	H = *(*int32)(unsafe.Add(a, uint32(y)+8))
	l = H + 16
	goto d
n:
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if w != 0 {
		goto u
	}
	x = 8607226
v:
	z = x
	goto o
u:
	x = w + 16
	goto v
p:
	m.StepsLeft = b
	return 0
}
func Fn11732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, k, l, g, h, d, i, n, j, o, p, q, r int32
	e = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto c
	}
	f = c + 8
	m.StepsLeft = a - 1
	k = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, f, l1)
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
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto d
	}
	h = l0
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(h))) = d
	if d != 0 {
		goto f
	}
	i = l0
g:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = n
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if j != 0 {
		goto h
	}
i:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if p != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
k:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r - 1
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	h = g
	goto e
f:
	i = d
	goto g
h:
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn26301(m, c)
	b = m.M
	a = m.StepsLeft
	goto k
}
func Fn11739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, f, k, l, g, n, o, p, h, i, q, r, e int32
	_, _ = k, q
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if l0 == d {
		goto b
	}
	g = -1
	n = *(*int32)(unsafe.Add(a, _consts[174]))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, c+12, c+8, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == -1 {
		e = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		goto d
	}
	q = 75657808
	r = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	Fn26301(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[173])) = i
	*(*int32)(unsafe.Add(a, _consts[172])) = h
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	f = 0
	k = 75657808
	l = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	Fn26301(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[173])) = f
	*(*int32)(unsafe.Add(a, _consts[172])) = f
	e = d
	goto a
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn26301(m, h)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
}
func Fn11766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, i, e, j, k, c, l, n, o, p, q, r, d, s, t int32
	var g, u, v, w int32
	m.StepsLeft = a - 1
	h = Fn11767(m, l0)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		c = 1
		goto a
	}
	f = 0
	i = *(*int32)(unsafe.Add(b, _consts[171]))
	e = *(*int32)(unsafe.Add(b, uint32(i)+16))
	if e == l3 {
		c = f
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if j&-1073741824 == 1073741824 {
		goto d
	}
e:
	c = 1
a:
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = q + 1
	r = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	d = 0
	m.StepsLeft = a - 1
	Fn10210(m, l2, l3, r, l4, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	g = t - 1
	*(*int32)(unsafe.Add(b, uint32(l3))) = g
	if g == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if v&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11381(m, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	k = Fn11702(m, e)
	b = m.M
	a = m.StepsLeft
	if k == l3 {
		c = f
		goto a
	}
	goto e
f:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if l&2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	Fn11773(m, o, l1, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return c
	}
b:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11809(m, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a
	return c
}
func Fn11961(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, k, q, l, r, n, s, t, h, c, d, u, i, e, v, w int32
	var j, f, x, y, g, z, o, A, B, C int32
	m.StepsLeft = b - 1
	Fn12037(m, l0+128)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = k
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if q == k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	n = r - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn12036(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u&4 != 0 {
		goto e
	}
	j = 8
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == d {
		g = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+j))))
	if y != 0 {
		goto d
	}
	j = j + 24
	f = f + 1
	goto f
b:
	m.StepsLeft = b
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+96)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(base.B2i32(z == o))
	A = *(*int32)(unsafe.Add(a, _consts[175]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(A+B*12)+4)) = C
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = g
	goto g
e:
	i = 8
	e = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == d {
		g = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+i))))
	if w == 0 {
		i = i + 16
		e = e + 1
		goto h
	}
	g = e
	goto a
d:
	g = f
	goto a
	goto d
}
func Fn11974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	m.StepsLeft = a - 1
	b = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j <= 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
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
	d = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn11982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, e, h, i, j, c, k, l, n, o, p int32
	switch l0 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = a
	return
d:
	c = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, _consts[176]))
	if k <= c {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[177]))
	n = *(*int32)(unsafe.Add(b, _consts[178]))
	m.StepsLeft = a - 1
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l*c+n, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		c = c + 1
		goto e
	}
	goto a
c:
	f = *(*int32)(unsafe.Add(b, _consts[176]))
	d = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d <= 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[178]))
	e = d - 1
	h = *(*int32)(unsafe.Add(b, _consts[177]))
	m.StepsLeft = a - 1
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g+e*h, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		d = e
		goto f
	}
	goto a
b:
	m.StepsLeft = a
	return
}
func Fn12104(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var j, v, w, x, y, k, l, e, f, z, A, n, o, p, q, c int32
	var g, B, d, C, D, E, F, r, h, G, s, t, u, i, H, I int32
	var J int32
	if base.I32_popcnt(l0) != 1 {
		goto a
	}
	j = base.I32_ctz(l0)
	if base.B2i32(14 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&30671 == 0) != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if v != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[171]))
	if base.B2i32(y != 0) == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[180]))
	if k != 0 {
		goto g
	}
	l = 75658296
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto j
	}
k:
	l = e + 32
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
a:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	i = u
	goto b
f:
	w = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	x = *(*int32)(unsafe.Add(a, _consts[181]))
	i = x
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	p = *(*int32)(unsafe.Add(a, _consts[182]))
	if p == -1 {
		goto n
	}
	s = p
o:
	t = s
p:
	i = t
	goto b
g:
	n = k
q:
	o = n
	goto d
r:
	A = *(*int32)(unsafe.Add(a, uint32(f)+104))
	n = A
	goto q
i:
	o = 0
	goto d
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z != 1 {
		goto r
	}
	goto k
n:
	q = 75658296
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
		goto t
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto u
	}
v:
	q = c + 32
	goto s
w:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	if D == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if E != 149 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if F != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[183]))
	if r != 0 {
		h = r
		goto e
	}
c:
	h = d
e:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = G
	goto o
t:
	t = 0
	goto p
u:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B != 1 {
		goto w
	}
	goto v
x:
	C = *(*int32)(unsafe.Add(a, uint32(g)+68))
	h = C
	goto e
l:
	I = *(*int32)(unsafe.Add(a, _consts[96]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+44))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto m
}
func Fn12117(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, v, j, k, l, n, d, f, w, e, x, y int32
	var z, A, o, g, B, p, q, h, i, C, D, E int32
	_ = C
	r = m.G0
	c = r - 16
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if s != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[171]))
	if base.B2i32(v != 0) == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn10202(m)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto f
	}
	k = 8838604
g:
	l = *(*int32)(unsafe.Add(a, _consts[182]))
	if l == -1 {
		goto h
	}
	p = l
i:
	q = p
j:
	h = k
	i = q
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	C = Fn12087(m, c+12, 0, 8533074, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	m.StepsLeft = b
	return E
d:
	t = *(*int32)(unsafe.Add(a, _consts[157]))
	u = *(*int32)(unsafe.Add(a, _consts[181]))
	h = t + 16
	i = u
	goto b
e:
	h = 8579914
	i = 0
	goto b
f:
	k = j + 16
	goto g
h:
	n = 75658296
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto n
	}
o:
	n = d + 32
	goto l
p:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, _consts[52]))
	if y == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if z != 149 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[183]))
	if o != 0 {
		g = o
		goto c
	}
a:
	g = e
c:
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = B
	goto i
m:
	q = 0
	goto j
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != 1 {
		goto p
	}
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(f)+68))
	g = x
	goto c
k:
	m.StepsLeft = b
	return 0
}
func Fn12146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, j, e, k, l, n, f, o, p, g, h, q, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i&7 != 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if l1 == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(j-e) < uint32(l2) {
		goto c
	}
	f = e
d:
	if l2 != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = p + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(q+g))) = uint8(h)
	c = h
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	k = Fn12139(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	if k < 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = n
	goto d
g:
	m.StepsLeft = b
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, o+f, l1, l2)
	goto f
}
func Fn12431(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, e, h, i, j, k int32
	var d int64
	f = *(*int32)(unsafe.Add(a, _consts[184]))
	m.StepsLeft = c - 1
	b = m.T0[f].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 11
	h = *(*int32)(unsafe.Add(a, _consts[185]))
	if h == e {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[186]))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[186]))
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return b
b:
	m.StepsLeft = c
	return 0
}
func Fn12493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, i, c, j, h, k, l, e int32
	var d int64
	f = 1
	if l1 == 0 {
		e = f
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	if l0 == g {
		e = f
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[184]))
	m.StepsLeft = a - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 44)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 0
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	h = Fn12494(m, c, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	e = 0
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	Fn12495(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return h
}
func Fn12551(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, s, f, j, t, u, c, k, d, l, e, v, n, o, g, p int32
	var w, q, x, y, h, r, z, A int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if i != 0 {
		goto f
	}
	f = 0
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j != 0 {
		goto h
	}
i:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c == 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	q = c
k:
	x = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h != 0 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto e
f:
	s = *(*int32)(unsafe.Add(b, uint32(i)+80))
	f = s
	goto g
h:
	t = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto i
	}
b:
	m.StepsLeft = a
	return
j:
	k = -1
	if c == 0 {
		g = k
		goto c
	}
	d = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		g = k
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if l != 0 {
		goto o
	}
p:
	o = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if o != 0 {
		d = o
		goto n
	}
	g = 0
c:
	p = g
q:
	if p != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	q = w
	goto k
o:
	e = l
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(e+20) {
		goto s
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if !(uint32(v) < uint32(c)) {
		p = 1
		goto q
	}
s:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	if n != 0 {
		e = n
		goto r
	}
	goto p
l:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(h)+40)) = r
	*(*int32)(unsafe.Add(b, uint32(h)+48)) = r
	goto m
}
func Fn12618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, c, l, g, h, i, j, f, n, k, o, d int32
	b = 0
	if l2 == b {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(e, uint32(l2)))
	if 0 < c {
		goto b
	}
	if l3 < 0 {
		d = b
		goto a
	}
	f = l3
c:
	n = *(*int32)(unsafe.Add(e, _consts[187]))
	m.StepsLeft = a - 1
	k = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1*f)
	e = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if k == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(e, uint32(l2))) = f
	d = k
a:
	m.StepsLeft = a
	return d
b:
	if 1000000000 <= c {
		d = b
		goto a
	}
	l = base.I32_div_u_s(int32(2147483647), l1)
	if uint32(l) < uint32(c) {
		d = b
		goto a
	}
	g = 1000000000
	h = 1
	i = int32(uint32(c+h) >> (uint(h) % 32))
	if g-i < c {
		goto e
	}
	j = i + c
f:
	f = j
	goto c
e:
	j = g
	goto f
d:
	m.StepsLeft = a
	return 0
}
func Fn12654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, P, e, Q, c, R, w, S, x, p, y, k, T, l, U, z int32
	var A, V, W, X, Y, Z, i, B, q, C, aa, D, f, E, ab, ac int32
	var r, h, d, ad, F, ae, G, s, H, n, af, o, ag, I, J, ah int32
	var ai, aj, ak, al, j, K, t, L, am, N, g, O, u int32
	var an, ao, ap int64
	v = 0
	P = m.G0
	e = P - 32
	m.G0 = e
	if base.B2i32(l0 == v)|base.B2i32(l1 == v) != 0 {
		u = 1
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Q != 18 {
		goto g
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ap
	if l2 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ab != 2 {
		r = l2
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	r = ac
f:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	h = e + 8
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(h == d) != 0 {
		g = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad != 18 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G <= 0 {
		g = d
		goto a
	}
	s = d
	H = d
	n = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(af+s)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ag != 18 {
		j = n
		goto c
	}
	I = 1
	if h == o {
		g = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J == 0 {
		j = n
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah != J {
		j = n
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	ak = Fn12623(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		g = I
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = al
c:
	K = H + 1
	if K < j {
		s = s + 4
		H = K
		n = j
		goto j
	}
	O = 0
k:
	u = O
e:
	m.G0 = e + 32
	m.StepsLeft = b
	return u
g:
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		f = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if R != 18 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 0 {
		f = c
		goto b
	}
	p = c
	y = c
	k = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(T+p)))
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U != 18 {
		i = k
		goto d
	}
	z = 1
	if l1 == l {
		f = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		i = k
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V != A {
		i = k
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	Y = Fn12623(m, W, X)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		f = z
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Z
d:
	B = y + 1
	if B < i {
		p = p + 4
		y = B
		k = i
		goto m
	}
	E = 0
n:
	u = E
	goto e
b:
	E = f
	goto n
o:
	q = S
	C = w
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if l1 != aa {
		goto q
	}
	f = 1
	goto b
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 0 {
		f = c
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	goto o
q:
	D = C - 1
	if D != 0 {
		q = q + 4
		C = D
		goto p
	}
	f = c
	goto b
h:
	r = 0
	goto f
a:
	O = g
	goto k
r:
	t = ae
	L = F
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if h != am {
		goto t
	}
	g = 1
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F <= 0 {
		g = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	goto r
t:
	N = L - 1
	if N != 0 {
		t = t + 4
		L = N
		goto s
	}
	g = d
	goto a
}
func Fn12758(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, d, n, e, h, o, i, j, k, l, f, b int32
	g = -1
	if l0 == 0 {
		b = g
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c == 0 {
		b = g
		goto a
	}
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n != 1 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = o - 2
	if i != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if k == 0 {
		b = d
		goto a
	}
	f = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	b = 1
a:
	return b
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l == 0 {
		b = d
		goto a
	}
	f = l
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h != 0 {
		f = h
		goto b
	}
	goto c
e:
	if i != 16 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto c
	}
	f = j
	goto b
}
func Fn12760(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, f, g, d, s, t, h, i, j, k, l, n, o, p, q, r int32
	var e int32
	c = 0
	if l0 == c {
		m.StepsLeft = a
		return -1
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if f == 0 {
		e = c
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l0)+68))
		if g != 0 {
			d = g
		} else {
			d = f
		}
		s = *(*int32)(unsafe.Add(b, uint32(d)+4))
		if s != 1 {
			e = c
		} else {
			t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
			switch t - 2 {
			case 0, 2:
				e = c
			default:
				h = *(*int32)(unsafe.Add(b, uint32(d)+44))
				if h != 0 {
					i = h
					j = c
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						k = j + 1
						l = *(*int32)(unsafe.Add(b, uint32(i)+24))
						if l != 0 {
							i = l
							j = k
							continue
						}
						break
						break
					}
					n = k
				} else {
					n = c
				}
				o = d + 48
				p = n - 1
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					q = p + 1
					r = *(*int32)(unsafe.Add(b, uint32(o)))
					if r != 0 {
						o = r
						p = q
						continue
					}
					break
					break
				}
				e = q
			}
		}
	}
	m.StepsLeft = a
	return e
}
func Fn12796(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, z, c, A, l, n, g, h, o, B, p, q, C, r, D, d int32
	var E, s, t, i, j, u, F, v, w, G, H, e, x, I, f, y int32
	k = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(z+l1<<2)))
	if c == k {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if uint32(A) < 2 {
		} else {
			l = 0
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
			n = *(*int32)(unsafe.Add(a, uint32(c)+24))
			if n <= l {
			} else {
				g = 4
				h = n
				o = k
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					B = *(*int32)(unsafe.Add(a, uint32(c)+28))
					p = B + g
					q = *(*int32)(unsafe.Add(a, uint32(p)))
					if q < 0 {
						f = h
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(p-4)))
						if C != 0 {
							f = h
						} else {
							r = 0
							D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
							d = *(*int32)(unsafe.Add(a, uint32(D+q<<2)))
							if d == r {
							} else {
								E = *(*int32)(unsafe.Add(a, uint32(d)+4))
								if uint32(E) < 2 {
								} else {
									s = 0
									*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
									t = *(*int32)(unsafe.Add(a, uint32(d)+24))
									if t <= s {
									} else {
										i = 4
										j = t
										u = r
										for {
											b--
											if b < 0 {
												b = base.StepsOut(m, b)
											}
											F = *(*int32)(unsafe.Add(a, uint32(d)+28))
											v = F + i
											w = *(*int32)(unsafe.Add(a, uint32(v)))
											if w < 0 {
												e = j
											} else {
												G = *(*int32)(unsafe.Add(a, uint32(v-4)))
												if G != 0 {
													e = j
												} else {
													m.StepsLeft = b - 1
													Fn12796(m, l0, w)
													a = m.M
													b = m.StepsLeft
													H = *(*int32)(unsafe.Add(a, uint32(d)+24))
													e = H
												}
											}
											x = u + 1
											if x < e {
												i = i + 20
												j = e
												u = x
												continue
											}
											break
											break
										}
									}
								}
							}
							I = *(*int32)(unsafe.Add(a, uint32(c)+24))
							f = I
						}
					}
					y = o + 1
					if y < f {
						g = g + 20
						h = f
						o = y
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
func Fn12852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, e, i, f, j, k, l, n, g, o, p, q, r int32
	m.StepsLeft = b - 1
	c = Fn12353(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if g != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	p = Fn12316(m, c, l1, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12352(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return p
	}
a:
	m.StepsLeft = b
	return 0
b:
	e = 0
	if d == e {
		goto g
	}
	f = e
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn12200(m, d, f, k, 18, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = i
	goto h
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto i
	}
j:
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = d
	goto j
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if c != 0 {
		goto k
	}
l:
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = g
	goto l
}
func Fn12903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, Z, aa, f, g, e, u, v, w, x, y, z int32
	var A, h, B, i, C, D, j, E, F, G, H, k, l, n, o, I int32
	var J, p, K, L, N, c, q, O, ab, P, ac, ad, ae, af, ag, Q int32
	var r, s, R, ah, d, S, T, ai, t, aj, ak int32
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	V = U | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(W)+28))
	m.StepsLeft = b - 1
	Y = Fn12224(m, X, l2, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y < 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 0
	if base.B2i32(f == e)|base.B2i32(g == e) != 0 {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u == 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = base.I32_rotl(v, int32(15))
	x = v ^ 15104
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if y != 0 {
		goto h
	}
	j = x
	E = w
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = j * 81
	H = 7
	k = 5
	l = base.I32_rotl(G+base.I32_rotl(E+j*9, H)*k, H) * k
	n = l ^ G + base.I32_rotl(l, int32(14))
	o = n ^ l + base.I32_rotl(n, int32(26))
	I = o ^ n + base.I32_rotl(o, k)
	J = I ^ o + base.I32_rotl(I, int32(24))
	p = u - 1
	K = J & p
	L = F + K*20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		d = e
		goto a
	}
	c = L
	q = 0
	O = N
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != J|-2147483648 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(ab == 0)|base.B2i32(P != g) != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		goto e
	}
d:
	m.StepsLeft = b - 1
	ae = Fn26280(m, P, g)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag == 0 {
		goto e
	}
c:
	Q = q + (K + 1)
	if Q&p != 0 {
		goto k
	}
	r = F
l:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		d = e
		goto a
	}
	R = q + 1
	if uint32(R) <= uint32((Q-s)&p) {
		c = r
		q = R
		O = s
		goto j
	}
	d = e
a:
	if d == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0
	goto g
h:
	z = y
	A = x
	h = g + 1
	B = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = (A + z&255) * 9
	C = base.I32_rotl(i+B, int32(7)) * 5
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D != 0 {
		z = D
		A = i
		h = h + 1
		B = C
		goto n
	}
	j = i
	E = C
	goto i
o:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = ah
	goto a
e:
	goto o
k:
	r = c + 20
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S != 0 {
		goto p
	}
	t = 0
	m.StepsLeft = b - 1
	Fn12851(m, l1, t, 1098, 9069151, t, t)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.StepsLeft = b
	return
p:
	T = 0
	m.StepsLeft = b - 1
	Fn12851(m, l1, T, 1098, 9099437, S, T)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn12943(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, d, a, f, b int32
	c = 0
	d = *(*int32)(unsafe.Add(e, uint32(l0)))
	switch d - 2 {
	case 0, 19, 20, 21, 22:
		goto c
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		b = c
		goto b
	case 2, 3, 12:
		a = 36
		goto a
	case 4, 5, 6:
		goto d
	case 13:
		goto e
	case 14:
		goto f
	case 15, 23:
		goto g
	case 24:
		goto h
	default:
	}
	if d != 2000 {
		b = c
		goto b
	}
h:
	a = 20
a:
	f = *(*int32)(unsafe.Add(e, uint32(l0+a)))
	b = f
b:
	return b
f:
	a = 32
	goto a
d:
	a = 16
	goto a
g:
	a = 24
	goto a
c:
	a = 12
	goto a
e:
	a = 52
	goto a
}
func Fn12969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, d, k, e, l, n int32
	_ = h
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = c - 1
	h = Fn12944(m, b+28, l1, g)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8452772
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8770627
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	d = 0
	m.StepsLeft = c - 1
	Fn12952(m, l0, l2, 3051, 2, d, d, d, 9096753, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = c - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13111(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, d, C, h, D, i, j, k, e, E, l, n, o, F, p, q int32
	var r, f, G, s, t, u, H, v, I, J, w, K, x, y, z, g int32
	var L, A, B, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = d + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	if base.B2i32(h == 0)|base.B2i32(h != D) != 0 {
		l = h
		n = D
		goto a
	}
	i = d + 2
	j = 8995362
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == 0 {
		l = e
		n = k
		goto a
	}
	E = 1
	if e == k {
		i = i + E
		j = j + E
		goto d
	}
	l = e
	n = k
a:
	if l-n != 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	if base.B2i32(o == 0)|base.B2i32(o != F) != 0 {
		s = o
		t = F
		goto b
	}
	p = c + 2
	q = 8995362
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
		goto b
	}
	G = 1
	if f == r {
		p = p + G
		q = q + G
		goto f
	}
	s = f
	t = r
b:
	if s-t == 0 {
		m.StepsLeft = b
		return 0
	}
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u != H {
		goto g
	}
	if u == 45 {
		goto h
	}
	v = 1
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I != J {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if base.B2i32(w == 0)|base.B2i32(w != K) != 0 {
		A = w
		B = K
		goto c
	}
	N = 2
	x = d + N
	y = c + N
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if g == 0 {
		A = g
		B = z
		goto c
	}
	L = 1
	if g == z {
		x = x + L
		y = y + L
		goto k
	}
	A = g
	B = z
c:
	m.StepsLeft = b
	return (A - B) * v
g:
	m.StepsLeft = b
	return H - u
h:
	v = -1
	goto i
j:
	m.StepsLeft = b
	return (I - J) * v
}
func Fn13133(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, k, l, c, n, f, o, p, g, q, r, s, i, t, j int32
	var u, v, d int32
	e = 0
	if l0 == e {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(h)))
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	c = l
e:
	if c == 0 {
		d = e
		goto a
	}
	if c == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = n
g:
	if f == 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if o&-2 != 4 {
		goto h
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn12615(m, p, 8947080)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g < 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if r != 0 {
		goto j
	}
	j = g
k:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12525(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = j
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return -1
d:
	c = 0
	goto e
f:
	f = 0
	goto g
h:
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return -1
j:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	i = Fn12615(m, s, 9104337)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i < 0 {
		d = -1
		goto a
	}
	j = g + i
	goto k
}
func Fn13192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, h, i, j, d, k, l, n, o, p, q int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if f != 0 {
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn12215(m, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
	if c != 0 {
		d = c
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	m.StepsLeft = a - 1
	Fn12200(m, h, 0, i, 12, l0+136)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn12225(m, d, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	m.StepsLeft = a - 1
	Fn12200(m, o, 0, p, 12, l0+136)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn12237(m, d, l1, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn13313(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, c, e, f, k, l, g, h, n int32
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+176))
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = m.G0
	c = j - 16
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	e = 8791512
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	f = *(*int32)(unsafe.Add(b, _consts[189]))
	m.StepsLeft = a - 1
	Fn26241(m, f, 8529601, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn26242(m, 10, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, h, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
d:
	e = l1
	goto e
}
func Fn13324(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, J, d, j, K, L, N, v, g, p, w, k, O, P, x int32
	var Q, R, h, q, y, l, S, T, z, U, V, i, A, n, W, X int32
	var B, Y, C, Z, f, r, aa, ab, e, s, D, t, E, F, u, o int32
	var ac, G, ad, ae, H, af, ag, ah, ai int32
	I = m.G0
	c = I - 224
	m.G0 = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if J&128 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ae&4194304 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn13313(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn13316(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	j = int32(uint32(d) >> 24)
	if base.B2i32(4294967238 <= uint32(j-123))&base.B2i32(5 < uint32(j-91)) == 0 {
		goto g
	}
	v = j
	g = 1
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	p = int32(uint32(d) >> 16)
	w = p & 255
	if base.B2i32(uint32(w-123) < 4294967238)|base.B2i32(uint32(w-91) < 6) == 0 {
		goto i
	}
	k = c + g
	O = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
	P = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(P)
	x = 15
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p&x)+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>20)&x)+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(R)
	h = g + 4
j:
	q = int32(uint32(d) >> 8)
	y = q & 255
	if base.B2i32(uint32(y-123) < 4294967238)|base.B2i32(uint32(y-91) < 6) == 0 {
		goto k
	}
	l = h + c
	S = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(S)
	T = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(T)
	z = 15
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q&z)+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&z)+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(V)
	i = h + 4
l:
	A = d & 255
	if base.B2i32(uint32(A-123) < 4294967238)|base.B2i32(uint32(A-91) < 6) == 0 {
		goto m
	}
	n = i + c
	W = 91
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(W)
	X = 93
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(X)
	B = 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d&B)+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(Y)
	C = 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(C)%32))&B)+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(Z)
	f = i + C
n:
	r = f + c
	if l1 == 0 {
		goto o
	}
	ab = 8250
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ab)
	e = -195
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = e + l1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s+195))))
	if D == 0 {
		goto q
	}
	t = e + r
	*(*uint8)(unsafe.Add(a, uint32(t+197))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+196))))
	if E == 0 {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(t+198))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+197))))
	if F == 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(t+199))) = uint8(F)
	u = e + 3
	if u != 0 {
		e = u
		goto p
	}
	o = u + f + 197
c:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(ac)
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if G == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	K = 93
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>28))+uint32(_consts[190]))))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(N)
	v = 91
	g = 4
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(p)
	h = g + 1
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(q)
	i = h + 1
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(d)
	f = i + 1
	goto n
o:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aa)
	goto t
q:
	o = e + f + 197
	goto c
s:
	o = e + f + 199
	goto c
r:
	o = e + f + 198
	goto c
a:
	m.StepsLeft = b
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if H != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn13316(m, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13442(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, w, Q, R, S, T, U, x, V, W, X int64
	var j, e, Y, k, l, y, Z, aa, f, c, n, z, A, ab, B, C int32
	var d, o, p, q, ac, ad, D, r, h, s, t, E, F, G, u, H int32
	var g, I, J, ae, K, L, N, v, af, ag, ah, ai, i int32
	O = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(O) <= uint64(l1) {
		goto g
	}
	e = l0 + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if Y&2 != 0 {
		goto h
	}
	k = -1
	l = 0
	m.StepsLeft = b - 1
	y = Fn13453(m, l0, l1, l, e)
	a = m.M
	b = m.StepsLeft
	if y == l {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y)+48))
	m.StepsLeft = b - 1
	aa = Fn13590(m, Z, 0, l, e)
	a = m.M
	b = m.StepsLeft
	f = aa
j:
	if f == 0 {
		i = k
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	n = 0
	if f != 0 {
		goto k
	}
	z = n
l:
	if z == 0 {
		goto m
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if P == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn13502(m, f, c+20)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	R = base.I64_rem_u_s(w, Q)
	B = ab + base.I32_wrap_i64(R)<<2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		goto b
	}
	o = C
	q = n
	d = o
	p = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if S != w {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ad = Fn26280(m, f, ac)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if T == -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -1
d:
	v = 1
e:
	if v == 0 {
		i = k
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn13595(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto p
	}
	if af != 0 {
		i = k
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah+base.I32_wrap_i64(l1)<<4)+12)) = uint8(ai)
	i = 0
a:
	m.StepsLeft = b
	return i
g:
	j = l0 + 8
	if j != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return -1
q:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 18
	goto r
h:
	if e != 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return -1
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto t
i:
	f = 0
	goto j
k:
	z = c
	goto l
m:
	A = 0
	m.StepsLeft = b - 1
	Fn13464(m, e, 18, A)
	a = m.M
	b = m.StepsLeft
	v = A
	goto e
f:
	v = 0
	goto e
b:
	m.StepsLeft = b - 1
	Fn13464(m, e, 9, 0)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if N != 0 {
		o = N
		q = d
		d = o
		p = q
		goto n
	}
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if p != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = D
v:
	m.StepsLeft = b - 1
	Fn26301(m, d)
	a = m.M
	b = m.StepsLeft
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	x = U - 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(uint32(r) < 257)|base.B2i32(base.F64_lt(base.F64_convert_i64_u(x), base.F64_mul(base.F64_convert_i32_u(r), float64(0.01))) == 0) != 0 {
		goto d
	}
	h = int32(uint32(r) >> 1)
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != s {
		goto w
	}
x:
	L = 1
y:
	if L != 0 {
		goto d
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = D
	goto v
w:
	m.StepsLeft = b - 1
	t = Fn26302(m, h, 4)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = 0
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(s == G)|base.B2i32(V == 0) == G {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn26301(m, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	goto x
z:
	E = 0
	m.StepsLeft = b - 1
	Fn13464(m, e, 14, E)
	a = m.M
	b = m.StepsLeft
	L = E
	goto y
A:
	u = n
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(F+u<<2)))
	if H != 0 {
		goto D
	}
E:
	K = u + 1
	if K != s {
		u = K
		goto C
	}
	goto B
D:
	g = H
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	W = *(*int64)(unsafe.Add(a, uint32(g)+32))
	X = base.I64_rem_u_s(W, base.I64_extend_i32_u(h))
	J = t + base.I32_wrap_i64(X)<<2
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	if I != 0 {
		g = I
		goto F
	}
	goto E
p:
	m.StepsLeft = b
	return 0
}
func Fn13551(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, e, f, p, g, h, i, j, q, r int32
	var c, d int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l&128 != 0 {
		goto b
	}
	f = 1
c:
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32, int64, int32) int64)(m, l1, 0, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if c < 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h == 0 {
		d = c
		goto a
	}
	i = h
	j = 20
f:
	q = *(*int32)(unsafe.Add(a, uint32(j+l1)))
	d = c + base.I64_extend_i32_s(q-i)
a:
	if d < 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n == o {
		goto i
	}
	e = 2
j:
	f = e
	goto c
i:
	e = 1
	goto j
d:
	m.StepsLeft = b
	return 0
e:
	i = g
	j = 4
	goto f
g:
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	if l0 != 0 {
		goto k
	}
l:
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	goto l
}
func Fn13562(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, f int64
	var i, c, d, e int32
	switch l3 {
	case 0, 2, 5, 19, 20:
		f = 0
		goto b
	case 1, 4, 6, 7, 18, 21, 22:
		goto c
	case 3:
		goto d
	case 8, 9, 10, 11, 12, 13, 15, 17:
		goto e
	case 14:
		goto f
	default:
	}
	e = l0 + 12
	if e != 0 {
		goto g
	}
a:
	f = -1
b:
	m.StepsLeft = a
	return f
f:
	if uint64(l2) <= 7 {
		goto h
	}
	h = *(*int64)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a
	return h
e:
	c = l0 + 12
	if c != 0 {
		goto i
	}
j:
	goto a
c:
	m.StepsLeft = a - 1
	g = Fn13525(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto k
	}
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return 64
k:
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = 28
	goto j
h:
	d = l0 + 12
	if d != 0 {
		goto l
	}
m:
	goto a
l:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 20
	goto m
g:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(e))) = 28
	goto a
}
func Fn13663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.M
	var d, b, c, i, e, a, f, h, j int32
	_ = i
	d = *(*int32)(unsafe.Add(g, uint32(l0)+52))
	b = d & 3
	if b == 0 {
		goto b
	}
	c = 1
	i = base.B2i32(b == c)
	if b == c {
		goto c
	}
	e = 2
d:
	if uint32(l2) < uint32(e) {
		goto e
	}
	if b == c {
		goto f
	}
	a = d & -4
	if uint32(a) <= 25 {
		goto g
	}
	if uint32(d) <= 51 {
		f = a + 71
		goto a
	}
	if 61 < uint32(a) {
		goto h
	}
	f = a - 4
a:
	*(*uint8)(unsafe.Add(g, uint32(l1))) = uint8(f)
	h = l1 + 1
i:
	j = 45
	*(*uint8)(unsafe.Add(g, uint32(h))) = uint8(j)
	return e
b:
	return 0
c:
	e = c
	goto d
e:
	return -2
h:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = l1
	goto i
g:
	f = a | 65
	goto a
}
func Fn13705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var d, a, b, e, c int32
	if uint32(l2) <= 159 {
		c = l2
		goto a
	}
	if uint32(l2) < 384 {
		goto c
	}
	d = l2 & -8
	if d == 536 {
		goto d
	}
	if d != 8216 {
		goto e
	}
	a = 24173176
	b = -8216
b:
	e = int32(*(*uint8)(unsafe.Add(f, uint32(b+(l2+a)))))
	if e != 0 {
		c = e
		goto a
	}
	return -1
a:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(c)
	return 1
e:
	if l2 == 8364 {
		c = 164
		goto a
	}
	return -1
c:
	a = 24172944
	b = -160
	goto b
d:
	a = 24173168
	b = -536
	goto b
}
func Fn13720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, b, e, g, h, c, f int32
	a = int32(*(*int8)(unsafe.Add(d, uint32(l2))))
	b = a & 255
	if 0 <= a {
		c = b
		goto a
	}
	if uint32(a) <= 4294967199 {
		goto b
	}
	if uint32(a) < 4294967248 {
		c = b
		goto a
	}
	if uint32(a) <= 4294967263 {
		goto c
	}
	if uint32(a) < 4294967280 {
		c = b
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(d, uint32(b<<1)+uint32(_consts[192]))))
	c = h
a:
	*(*int32)(unsafe.Add(d, uint32(l1))) = c
	f = 1
d:
	return f
b:
	e = int32(*(*uint16)(unsafe.Add(d, uint32(b<<1)+uint32(_consts[191]))))
	if e != 65533 {
		c = e
		goto a
	}
	f = -1
	goto d
c:
	g = int32(*(*uint16)(unsafe.Add(d, uint32(b<<1)+uint32(_consts[193]))))
	c = g
	goto a
}
func Fn13786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var b, c, d, e, a int32
	if uint32(l2) <= 127 {
		goto b
	}
	b = 160
	if l2 == b {
		a = b
		goto a
	}
	if uint32(l2-3584) < 96 {
		goto c
	}
	if 24 <= uint32(l2-8208) {
		goto d
	}
	c = -8208
	d = 24194144
e:
	e = int32(*(*uint8)(unsafe.Add(f, uint32(l2+d+c))))
	if e != 0 {
		a = e
		goto a
	}
f:
	return -1
a:
	*(*uint8)(unsafe.Add(f, uint32(l1))) = uint8(a)
	return 1
b:
	a = l2
	goto a
d:
	if l2 == 8364 {
		a = 128
		goto a
	}
	goto f
c:
	c = -3584
	d = 24194048
	goto e
}
func Fn13845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, g, i, h, a int32
	c = -1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 91 < uint32((d-33)&255) {
		a = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
		if 93 < uint32((e-33)&255) {
			a = c
		} else {
			f = d*94 + e
			if 11737 < uint32(f) {
				a = c
			} else {
				g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[194]))))
				i = *(*int32)(unsafe.Add(b, uint32(int32(uint32(g)>>6)&1020)+uint32(_consts[195])))
				h = g&255 | i
				if h == 65533 {
					a = c
				} else {
					*(*int32)(unsafe.Add(b, uint32(l0))) = h
					a = 2
				}
			}
		}
	}
	return a
}
func Fn13846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, g, i, h, a int32
	c = -1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 67 < uint32((d-33)&255) {
		a = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
		if 93 < uint32((e-33)&255) {
			a = c
		} else {
			f = d*94 + e
			if 9522 < uint32(f) {
				a = c
			} else {
				g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[196]))))
				i = *(*int32)(unsafe.Add(b, uint32(int32(uint32(g)>>6)&1020)+uint32(_consts[197])))
				h = g&255 | i
				if h == 65533 {
					a = c
				} else {
					*(*int32)(unsafe.Add(b, uint32(l0))) = h
					a = 2
				}
			}
		}
	}
	return a
}
func Fn13847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, g, i, h, a int32
	c = -1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 69 < uint32((d-33)&255) {
		a = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
		if 93 < uint32((e-33)&255) {
			a = c
		} else {
			f = d*94 + e
			if 9673 < uint32(f) {
				a = c
			} else {
				g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[198]))))
				i = *(*int32)(unsafe.Add(b, uint32(int32(uint32(g)>>6)&1020)+uint32(_consts[199])))
				h = g&255 | i
				if h == 65533 {
					a = c
				} else {
					*(*int32)(unsafe.Add(b, uint32(l0))) = h
					a = 2
				}
			}
		}
	}
	return a
}
func Fn13899(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, f, e, l, n, g, o, p, q, r, h, i, s, t, j int32
	var c int32
	d = -2
	if l0 == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != l0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 31 < uint32(n-16180) {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if g != 0 {
		goto b
	}
	h = e
	i = f
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, s, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	c = j
a:
	m.StepsLeft = b
	return c
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, o, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		h = r
		i = q
		goto c
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn13955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, e, c, g, h, i, l, n, d, j, k, o, p int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if 0 < l2 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
b:
	if l1 != 0 {
		goto f
	}
	f = 0
g:
	m.StepsLeft = a
	return f
f:
	f = -1
	goto g
c:
	m.StepsLeft = a
	return 1
a:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[200]))))
	m.StepsLeft = a
	return k - p
d:
	e = l0
	c = l1
	g = l2 + 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if h == 0 {
		goto i
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[200]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[200]))))
	if i != n {
		k = i
		goto a
	}
	d = 1
	j = g - d
	if uint32(d) < uint32(j) {
		e = e + d
		c = c + d
		g = j
		goto h
	}
	goto e
i:
	k = 0
	goto a
}
func Fn13976(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, i, f, j, d, k, l, n, o, p, g int32
	var q, h int64
	e = 0
	if l0 == e {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if 0 < q {
		goto d
	}
e:
	m.StepsLeft = b - 1
	f = Fn13983(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+151)) = uint8(k)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h
	l = 65282
	*(*uint16)(unsafe.Add(a, uint32(l0)+148)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	if f == d {
		goto f
	}
b:
	m.StepsLeft = b - 1
	o = Fn13984(m, c, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
g:
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn13982(m, c, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if n == 0 {
		g = e
		goto g
	}
	goto b
	goto b
}
func Fn14030(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, d, h, i, j, k, l, n, o, p, q, r int32
	_, _ = l, o
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if e != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[201]))
	if h != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(b, _consts[202]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	c = 12
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	m.StepsLeft = a - 1
	Fn14030(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = c + 4
	if d != 512 {
		c = d
		goto h
	}
	goto e
a:
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, _consts[203]))
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 75669840
	n = *(*int32)(unsafe.Add(b, _consts[204]))
	*(*int32)(unsafe.Add(b, _consts[204])) = n - j
	o = 75669876
	p = *(*int32)(unsafe.Add(b, _consts[205]))
	*(*int32)(unsafe.Add(b, _consts[205])) = p - 1
	goto g
}
func Fn14054(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, j, d int64
	var e, k, l, h, c, n, o, p, q int32
	var f float64
	_ = q
	g = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if e&36 != 0 {
		i = *(*int64)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return i
	}
	if e&8 != 0 {
		f = *(*float64)(unsafe.Add(b, uint32(l0)))
		if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return int64(-9223372036854775807 - 1)
		}
		if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return 9223372036854775807
		}
		m.StepsLeft = a
		return base.I64_trunc_sat_f64_s(f)
	}
	if e&18 == 0 {
		d = g
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if k == 0 {
			d = g
		} else {
			l = m.G0
			h = 16
			c = l - h
			m.G0 = c
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
			n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
			m.StepsLeft = a - 1
			q = Fn14105(m, n, c+8, o, p)
			b = m.M
			a = m.StepsLeft
			j = *(*int64)(unsafe.Add(b, uint32(c)+8))
			m.G0 = c + h
			d = j
		}
	}
	m.StepsLeft = a
	return d
}
func Fn14086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, n, d, e, o, f, p, q, g, h, i, r, s, t int32
	var j int32
	if l0 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn14047(m, 24999776)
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
	p = Fn14047(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if h == 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	s = Fn13984(m, g, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = s
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = j
	m.StepsLeft = a
	return p
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 25
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = e
	m.StepsLeft = a - 1
	Fn13993(m, d, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 24999776
	goto b
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if c == 0 {
		goto d
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+144)))
	if uint32(k) <= uint32(l1) {
		goto d
	}
	f = c + l1*40
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	i = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g)+83)))
	if r == i {
		j = i
		goto g
	}
	goto c
	goto c
}
func Fn14089(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, d, e, l, f, n, o, g, h, i, p, q, r, j int32
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c == 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(k) <= uint32(l1) {
		goto a
	}
	f = c + l1*40
d:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n&63)+uint32(_consts[206]))))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto e
	}
b:
	m.StepsLeft = b - 1
	q = Fn13984(m, g, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	j = q
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	m.StepsLeft = b
	return o
c:
	m.StepsLeft = b
	return 5
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 25
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = e
	m.StepsLeft = b - 1
	Fn13993(m, d, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		f = 24999776
		goto d
	}
f:
	m.StepsLeft = b
	return 0
e:
	i = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if p == i {
		j = i
		goto g
	}
	goto b
	goto b
}
func Fn14168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var d, e, v, o, b, f, w, p, c, i, j, k, l, q, r, s int32
	var n, t, g, u int32
	d = 0
	if l1 == d {
		b = d
		goto a
	}
	e = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(h, uint32(l2-1+e))))
	if v != 32 {
		b = e
		goto a
	}
	o = e - 1
	if o != 0 {
		e = o
		goto d
	}
	b = 0
a:
	if l3 == 0 {
		c = d
		goto b
	}
	f = l3
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(h, uint32(l4-1+f))))
	if w != 32 {
		goto f
	}
	p = f - 1
	if p != 0 {
		f = p
		goto e
	}
	c = d
b:
	if b < c {
		goto g
	}
	i = c
h:
	j = 0
	if i == j {
		g = j
		goto c
	}
	k = l2
	l = l4
	q = i
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(h, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(h, uint32(l))))
	if r == s {
		goto j
	}
	g = r - s
c:
	if g != 0 {
		goto k
	}
	u = b - c
l:
	m.StepsLeft = a
	return u
f:
	c = f
	goto b
g:
	i = b
	goto h
j:
	n = 1
	t = q - n
	if t != 0 {
		k = k + n
		l = l + n
		q = t
		goto i
	}
	g = j
	goto c
k:
	u = g
	goto l
}
func Fn14231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, d, f, j, g, k, e, b, l, n, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+220))
	m.StepsLeft = c - 1
	g = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l1, d+12, 0)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	if g == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		b = *(*int32)(unsafe.Add(a, uint32(e)+8))
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l != l1 {
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
			n = *(*int32)(unsafe.Add(a, uint32(e)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
			if l1 == 1 {
				h = 100
			} else {
				h = 0
			}
			*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(h)
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = c
	return g
}
func Fn14283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, e, f, q, r, s int32
	_ = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 32 <= g {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn13986(m, l0, 32, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = l
e:
	m.StepsLeft = b - 1
	Fn14282(m, d, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(o)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = p | 514
	if l2 != 0 {
		goto f
	}
	f = e
g:
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(f)
	if l1 != 1 {
		goto h
	}
b:
	m.StepsLeft = b
	return 0
d:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(s)
	m.StepsLeft = b
	return 7
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	i = h & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(i)
	d = c
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	f = e & 65491
	goto g
h:
	m.StepsLeft = b - 1
	q = Fn14062(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, o, g, e, p, q, h, c int32
	var i, f int64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if j != 0 {
		c = 0
		goto a
	}
	d = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 100
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = o + l1
	if uint32(g) <= 100 {
		goto b
	}
	f = base.I64_extend_i32_u(g) + i
c:
	m.StepsLeft = b - 1
	e = Fn13946(m, n, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if e == 0 {
		goto e
	}
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		c = d
		goto a
	}
	base.MemoryCopy(m, e, l, h)
	c = d
a:
	m.StepsLeft = b
	return c
b:
	f = i
	goto c
d:
	m.StepsLeft = b
	return 0
e:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(q)
	m.StepsLeft = b
	return 0
}
func Fn14607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, i, e, f, g int32
	if l1 == 1 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
		if b == 0 {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			c = h + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
			return c
		}
		d = b - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(d)
		i = *(*int32)(unsafe.Add(a, uint32(l0+d&255<<2)+132))
		return i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 <= e {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e - l1
		f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f + l1
		return f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g + l1
	return g + 1
}
func Fn14610(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	b := m.M
	var a, d, i, f, g, h, j, e, k int32
	if l0 == 0 {
		goto a
	}
	a = l0
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if d&532480 != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	e = j
d:
	if e == 176 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l1
	k = 176
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(k)
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d & -8193
a:
	m.StepsLeft = c
	return
c:
	if d&524288 != 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if f != 114 {
		e = f
		goto d
	}
	g = a + 12
f:
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		a = h
		goto b
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(b, uint32(a)+20))
	g = i + 8
	goto f
}
func Fn14618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, x, k, e, l, n, o, d, p, q, y, r int32
	var f, z, A, s, t, u, v, w int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g < h {
		goto e
	}
f:
	m.StepsLeft = a
	return 0
e:
	c = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == c {
		goto a
	}
	i = l0 + 8 + c*48
	j = int32(*(*uint16)(unsafe.Add(b, uint32(i)+13)))
	if j&64 != 0 {
		goto c
	}
	if j&4 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(i)+44))
	k = *(*int32)(unsafe.Add(b, uint32(x)))
	if k == 0 {
		goto a
	}
	e = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+24))
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l)))
	if n < o {
		goto i
	}
j:
	u = 0
k:
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+44))
	if v != 0 {
		e = v
		goto h
	}
a:
	w = c + 1
	if w != h {
		c = w
		goto g
	}
	goto f
c:
	m.StepsLeft = a
	return 1
i:
	d = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if -1 == d {
		goto b
	}
	p = l + 8 + d*48
	q = int32(*(*uint16)(unsafe.Add(b, uint32(p)+13)))
	if q&64 != 0 {
		goto d
	}
	if q&4 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(p)+44))
	r = *(*int32)(unsafe.Add(b, uint32(y)))
	if r == 0 {
		goto b
	}
	f = r
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	A = Fn14618(m, z, -1)
	b = m.M
	a = m.StepsLeft
	if A != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)+44))
	if s != 0 {
		f = s
		goto m
	}
b:
	t = d + 1
	if t != o {
		d = t
		goto l
	}
	goto j
d:
	u = 1
	goto k
}
func Fn14689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var e, a, f, d, g, h, i int32
	e = m.G0
	a = e - 48
	m.G0 = a
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+27)))
	d = 32
	g = f | d
	*(*uint16)(unsafe.Add(b, uint32(l0)+27)) = uint16(g)
	*(*int32)(unsafe.Add(b, uint32(a+d))) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	m.StepsLeft = c - 1
	Fn14548(m, l0, 9058242, a+16)
	b = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
b:
	m.G0 = a + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	m.StepsLeft = c - 1
	Fn14548(m, l0, 9058417, a)
	b = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, f, j, g, k, h, l, n, o, p, q, c int32
	d = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch e - 158 {
	case 0, 15:
		c = d
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13:
		goto b
	case 11, 14:
		goto c
	default:
	}
	if base.B2i32(e == 36)|base.B2i32(e == 114) != 0 {
		c = d
		goto a
	}
b:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return c
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 0 {
		goto d
	}
	h = 0
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	m.StepsLeft = b - 1
	n = Fn14161(m, f, j, h, l, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	if p&1 == 0 {
		c = d
		goto a
	}
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(q)
	c = 2
	goto a
d:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	h = k
	goto e
f:
	m.StepsLeft = b
	return 0
}
func Fn14807(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn14807(m, k, l1, l2)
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
	s = Fn14712(m, 0, r, g, l1)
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
func Fn15009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var d, e, i, f, c, g, j, h, k, l int32
	d = l1 - 8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = i - 1
	c = e + f&l2<<2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if d != g {
			c = g + 16
			continue
		}
		break
		break
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	h = e + l3&f<<2
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1-4))) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(l) < uint32(l3) {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn15032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, d, j, k, l, c, n, o, p, e, q, r, s, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l2 != g&-257 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn15320(m, k, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if r&1 != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8616822)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 225, d, d)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8616822)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 105, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s != 0 {
		f = 1
		goto f
	}
	f = 0
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	goto b
	goto b
}
func Fn15042(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, c, k, l, n, e, o int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d&4 != 0 {
		goto c
	}
	c = d
d:
	if c&8 != 0 {
		goto e
	}
	e = c
f:
	if e&1 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn17011(m, l0, 9104388, 0)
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
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn17011(m, f, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17011(m, h, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0))) = 0
		j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		c = j
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn17011(m, k, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = n
	goto f
}
func Fn15075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	var d, e, f, g, h, c, i, j, k, l, n, b, o int32
	if l1 < 0 {
		m.StepsLeft = a
		return -1
	}
	d = 1
	if 31 <= l2 {
		e = l2
		f = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = f + 1
			h = int32(uint32(e) >> 7)
			if h != 0 {
				e = h
				f = g
				continue
			}
			break
			break
		}
		c = g
	} else {
		c = d
	}
	if l0 == 2 {
		b = c + 3
	} else {
		i = c + 1
		if uint32(l1) < 128 {
			b = i
		} else {
			j = i
			k = l1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = j + 1
				n = int32(uint32(k) >> 8)
				if n != 0 {
					j = l
					k = n
					continue
				}
				break
				break
			}
			b = l
		}
	}
	if l1^2147483647 <= b {
		o = -1
	} else {
		o = l1 + b
	}
	m.StepsLeft = a
	return o
}
func Fn15180(m *base.Module, l0 int32) {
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
	Fn18216(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn18164(m, f)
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
	Fn17011(m, s, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, l0, 9104388, 0)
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
	Fn15169(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn15081(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16633(m, l)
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
	Fn17011(m, c, 9104388, 0)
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
	Fn17011(m, p, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, j, k, l, n, o, p, q, r, f, s, c int32
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g == 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	e = Fn26244(m, l1, l2, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if int32(uint32(k)>>5)&1 == 0 {
		c = 0
		goto b
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8812764)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a - 1
	Fn16185(m, 2, o, 9027090, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8812764)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 32, 524290, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = -1
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn15440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, j, k, l, n, e, o, p, q, f, r, s int32
	var t int32
	if l0 != 2 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	switch g {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	}
b:
	m.StepsLeft = a
	return 1
e:
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	r = *(*int32)(unsafe.Add(b, uint32(f)+16))
	s = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	Fn17013(m, r, s, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	o = *(*int32)(unsafe.Add(b, uint32(e)+16))
	p = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	Fn17013(m, o, p, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
c:
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	h = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	Fn16633(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn18216(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	Fn16715(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return 1
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn15469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, h, i, j, d, k, c, l, e, n, o, p, f, q, g, r int32
	var s, t, u, v, w int32
	_, _, _ = r, t, v
	m.StepsLeft = a - 1
	b = Fn15221(m, 58538252)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn15242(m, b, l0)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn15446(m, l1, c, l2, l3, l4)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
b:
	g = 0
	m.StepsLeft = a - 1
	r = Fn15235(m, c, 11, g, g)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn15243(m, c)
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn15222(m, b)
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8986972)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 524320, d, d)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16183(m)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8986972)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, 110, f, f)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15486(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	e = Fn26144(m, h+-8)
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
	Fn16183(m)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = c - 1
	Fn16184(m, 9104388, q, 8643026)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = c - 1
	Fn16185(m, 13, 173, r, r)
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
	ag = Fn15485(m, l0, b, -1)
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
func Fn15527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, h, i, j, k, l, n, o, p, d, q, r, f, s int32
	var t int32
	e = 524301
	m.StepsLeft = a - 1
	c = Fn15128(m, 58525504)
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
	h = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	m.StepsLeft = a - 1
	i = Fn18179(m, c, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	l = Fn15077(m, k, l1+4)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = e
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn15123(m, o, 58525504)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8519714)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 46, d, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15123(m, c, 58525504)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	d = 524299
	goto b
}
func Fn15571(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var e, d, f, g, j, c, h, i, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = l1 - 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = d + 1
	g = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if g < 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e+g<<1))))
	if j&8 == 0 {
		goto a
	}
	c = d
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(l1) {
		goto b
	}
	h = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if h < 0 {
		goto b
	}
	i = 1
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e+h<<(uint(i)%32)))))
	if k&16 != 0 {
		c = c - i
		goto d
	}
b:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c+1))) = uint8(l)
	m.StepsLeft = a
	return
a:
	d = f
	goto c
}
func Fn15637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, k, l, d, n, o, e, p, q, r, f, s, t int32
	var u, v, w, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	c = Fn15693(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+76))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = o & -61441
	if l2 != 28 {
		goto d
	}
	e = 0
e:
	p = *(*int32)(unsafe.Add(b, uint32(c)+76))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = p | e
	m.StepsLeft = a - 1
	q = Fn15656(m, c, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	f = 1
	m.StepsLeft = a - 1
	s = Fn15657(m, c, l0, f)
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
	u = Fn16635(m, h, l2, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		g = f
		goto f
	}
b:
	m.StepsLeft = a - 1
	Fn15694(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
f:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8701115)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16185(m, 5, 524293, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	e = 4096
	goto e
}
func Fn15659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, f, g, k, l, h, n, o, i, p, q, e int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if l0 == d {
		e = d
		goto a
	}
	f = c + 8
	g = c + 12
	if f != 0 {
		goto e
	}
f:
	if g != 0 {
		goto g
	}
h:
	if l3 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn17066(m, l1, l2, 8419352, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		e = d
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto i
	}
d:
	e = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	goto h
c:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	p = Fn17066(m, l1, l2, 8825589, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p == 0 {
		e = d
		goto a
	}
	goto d
	goto d
}
func Fn15694(m *base.Module, l0 int32) {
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
	Fn16841(m, 6, l0, l0+88)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	m.StepsLeft = a - 1
	Fn17186(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16750(m, l0+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn15310(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn15310(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, l0, 9104388, 0)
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
func Fn15743(m *base.Module, l0 int32) {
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
	Fn16841(m, 7, l0, l0+84)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	Fn17186(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16750(m, l0+8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	Fn15310(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	Fn15310(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, l0, 9104388, 0)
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
func Fn15794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, k, l, d, n, o, p, q, r, e, s, t int32
	var u, v, w, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	c = Fn15877(m, h, i)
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
	o = Fn15818(m, c, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn15819(m, c, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	e = 1
	m.StepsLeft = a - 1
	s = Fn15817(m, c, l0, e)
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
	u = Fn16635(m, g, 408, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		f = e
		goto d
	}
b:
	m.StepsLeft = a - 1
	Fn15878(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8621534)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 524304, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn15881(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, n, o, d, e, p, q, f, r, g, s, h, t int32
	var i int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8404096)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 786690, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(o)+32))
	if d != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, g, 8404096)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 152, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = g
f:
	m.StepsLeft = a
	return i
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j != 0 {
		goto d
	}
	goto c
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	e = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 1 {
		i = e
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = q + f
	m.StepsLeft = a
	return f
}
func Fn15973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, j, k, g, l, n, o, d, p, q, e, h, r, s, t int32
	var u, v, w, i, x int32
	c = 0
	if l2 != 0 {
		goto c
	}
	f = 1
d:
	if f != 0 {
		goto e
	}
	if l3 != 0 {
		e = l3
		h = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	d = Fn15285(m, o)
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
	Fn15289(m, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	f = base.B2i32(l0 == c) | base.B2i32(l1 == c)
	goto d
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8536047)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 134, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15289(m, 0)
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
	r = Fn15393(m, l1, l2, e)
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
	Fn15289(m, h)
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
func Fn16074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, l, n, o, p, g, h, q, r, s, i, j, t, u, v int32
	var k, e, f, w, x int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	c = Fn17052(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+72))
	m.StepsLeft = a - 1
	o = Fn17061(m, c, 8825589, d+9, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+68))
	if h != 0 {
		goto e
	}
	i = 2
f:
	m.StepsLeft = a - 1
	j = Fn17062(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, i, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = j
	f = u
b:
	m.StepsLeft = a - 1
	Fn17053(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17108(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = a
		return f
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
d:
	g = 0
	e = g
	f = g
	goto b
g:
	k = 0
	e = k
	f = k
	goto b
e:
	q = *(*int32)(unsafe.Add(b, uint32(d)+72))
	m.StepsLeft = a - 1
	r = Fn17061(m, c, 8419352, h, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	i = 3
	goto f
}
func Fn16082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, f, e, l, g, n, o, p, q, r, s, t, h, u, d int32
	var v, w, i, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = c + 12
	e = c + 8
	if f != 0 {
		goto c
	}
d:
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(e))) = n
b:
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	p = Fn17281(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 4294967294 <= uint32(p-1089) {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8401998)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 102, h, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
c:
	l = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(f))) = l
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(e))) = -1
	goto b
i:
	d = 0
	m.StepsLeft = a - 1
	v = Fn16518(m, l0, d, d, d, l5)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto j
	}
	i = d
k:
	j = i
	goto h
a:
	m.StepsLeft = a
	return 0
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if r == -1 {
		goto i
	}
	goto g
j:
	i = 2
	goto k
}
func Fn16257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, k, d, c, l, h, f, n, o, i, j, p, e, q int32
	g = 0
	k = m.G0
	d = k - 16
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn16366(m, l0, 1, 8980751, g, 9439, 9440, 9441)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	if c == h {
		e = g
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn16256(m, l1, l2, l3, d+12, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if o != 0 {
		e = f
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+68))
	j = 1
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = i - j
	if j < i {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	Fn16406(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = f
b:
	if l4 != 0 {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l4))) = q
	goto d
}
func Fn16525(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, e, j, f, d, k, l, n, o, p, q, g, r, s int32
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
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+108))
	f = j
e:
	m.StepsLeft = a - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l + 1
	m.StepsLeft = a
	return c
d:
	f = 0
	goto e
f:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8418238)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 524294, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, k, l, n, o, p, e, q, r, s, t, f int32
	var u, v, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 0
	h = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if i == 2 {
		goto b
	}
	g = 0
c:
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a - 1
	d = Fn16642(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 408 {
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn16557(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(r)+20))
	f = t
e:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = f
	m.StepsLeft = a - 1
	u = Fn16559(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		g = u
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	if d == 28 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8404031)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 224, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	k = Fn16641(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(k)+72))
	f = n
	goto e
}
func Fn16631(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, t, u, j, k, v, f, l, n, g, d, h, w, x, y int32
	var e, z, o, A, B, i, p, q, C, D, r, E, F, G, H, I int32
	_, _ = t, H
	s = m.G0
	c = s - 16
	m.G0 = c
	m.StepsLeft = a - 1
	t = Fn16187(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn26287(m, l0)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	k = c + 12
	if j == -1 {
		goto d
	}
	f = j
e:
	if k != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(b, _consts[207]))
	if l != 0 {
		goto h
	}
	g = 15
i:
	d = g
	h = g<<2 + 58523020
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) <= 15 {
		goto k
	}
	x = *(*int32)(unsafe.Add(b, _consts[207]))
	m.StepsLeft = a - 1
	y = Fn17719(m, x, d-16)
	b = m.M
	a = m.StepsLeft
	e = y
l:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if z&1 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	A = Fn26287(m, o)
	b = m.M
	a = m.StepsLeft
	if A != f {
		goto c
	}
	m.StepsLeft = a - 1
	B = Fn17033(m, o, l0, f)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		q = e
		goto m
	}
c:
	i = 1
	p = d - i
	if uint32(i) < uint32(p+i) {
		d = p
		h = h - 4
		goto j
	}
n:
	q = 0
m:
	if q == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	if F == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = l0
b:
	m.StepsLeft = a - 1
	H = Fn16188(m)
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
d:
	m.StepsLeft = a - 1
	v = Fn26287(m, l0)
	b = m.M
	a = m.StepsLeft
	f = v
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	goto g
h:
	m.StepsLeft = a - 1
	n = Fn17718(m, l)
	b = m.M
	a = m.StepsLeft
	if n < -14 {
		goto n
	}
	g = n + 15
	goto i
k:
	w = *(*int32)(unsafe.Add(b, uint32(h)))
	e = w
	goto l
o:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8700952)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 156, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	goto b
}
func Fn16747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, E, u, F, G, e, b, H, I, d, J, K, L, N, O, j int32
	var v, P, Q, R, S, k, T, f, w, U, x, l, V, g, n, h int32
	var o, y, p, z, W, X, q, r, A, s, Y, Z, t, aa, ab, B int32
	var C, ac, i int32
	m.StepsLeft = c - 1
	D = Fn16746(m, l0, l1, l2)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	u = 1
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F != 0 {
		i = u
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G == 0 {
		i = u
		goto b
	}
	e = 0
	m.StepsLeft = c - 1
	b = Fn15285(m, e)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		i = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn15290(m, b)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	d = Fn15292(m, b)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	N = Fn15303(m, d, l1, K, L, b)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		f = e
		goto c
	}
	j = 1
	v = 0
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P != j {
		k = v
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 1 {
		k = v
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = base.B2i32(S == 0)
d:
	if k != 0 {
		f = j
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = T | 4
	f = j
c:
	if b != 0 {
		goto i
	}
e:
	m.StepsLeft = c - 1
	Fn15289(m, b)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = f
b:
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c
	return 0
h:
	m.StepsLeft = c
	return 0
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(V+x<<2)))
	if uint32(l) <= uint32(g) {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = l - g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n - h
	o = 1
	y = (n - o) & 15
	if h&o == 0 {
		q = h
		r = y
		goto g
	}
	p = 1
	z = h - p
	if n&15 != p {
		q = z
		r = y - p
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	q = z
	r = 15
g:
	if l == g+o {
		goto f
	}
	A = q
	s = r
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if s == 0 {
		goto l
	}
	t = s - 1
m:
	if t != 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	B = 15
o:
	C = A - 2
	if C != 0 {
		A = C
		s = B
		goto k
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w - 1
	goto e
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	t = 15
	goto m
n:
	B = t - 1
	goto o
}
func Fn16785(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, f, g, c, k, h, d, i, e, l, n int32
	if l0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	f = j - 1
	if f < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(k+c<<2)))
	if h == 0 {
		goto b
	}
	d = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if g == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, i, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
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
	m.T0[l1].(func(*base.Module, int32))(m, i)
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
	goto b
d:
	m.StepsLeft = a
	return
}
func Fn16787(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	o := m.M
	var b, i, c, d, e, f, j, k, l, g, n, h int32
	b = 0
	if l0 == b {
		h = b
	} else {
		i = int32(*(*uint8)(unsafe.Add(o, uint32(l0))))
		if i == 0 {
			h = b
		} else {
			c = 0
			d = i
			e = l0 + 1
			f = 256
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				j = d & 223
				k = (d ^ int32(uint32(j)>>2)) & 15
				l = f | base.I32_extend8_s(j)
				g = int32(int64(c<<(uint(k)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(c))>>(uint(base.I64_extend_i32_u(32-k))%64))))) ^ l*l
				n = int32(*(*uint8)(unsafe.Add(o, uint32(e))))
				if n != 0 {
					c = g
					d = n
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
func Fn16855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn16847(m, e, d, 8, c, n, l0+32, o)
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
		Fn16847(m, l, k, 8, g, p, l0+32, q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn16872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn16866(m, e, d, c, n, l0+32, o)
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
		Fn16866(m, l, k, g, p, l0+32, q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn16877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, n, o, p, c, h, i, j, k, l, g, q, r, s int32
	if 1073741824 <= uint32(l3) {
		goto c
	}
	k = l1
	l = l2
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
	n = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17655(m, e, d, 1073741824, n, l0+32, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = 1073741824
	h = d + c
	i = e + c
	j = f - c
	if f < c {
		d = h
		e = i
		f = j
		goto f
	}
	k = h
	l = i
	g = j
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17655(m, l, k, g, q, l0+32, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn16903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn16897(m, e, d, c, n, l0+32, o)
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
		Fn16897(m, l, k, g, p, l0+32, q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn16915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn16910(m, e, d, c, n, l0+32, o)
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
		Fn16910(m, l, k, g, p, l0+32, q)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn17025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var h, i, b, j, k, l, c, e, f, g, p, n, o, q int32
	h = 0
	if 2 <= uint32(l2) {
		goto b
	}
	if l2 == 0 {
		n = l1
		o = h
		goto c
	}
	e = l0
	f = l1
	g = h
a:
	p = 0
	*(*uint8)(unsafe.Add(d, uint32(e))) = uint8(p)
	n = f
	o = g
c:
	m.StepsLeft = a - 1
	q = Fn26287(m, n)
	d = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return q + o
b:
	i = l2 - 1
	b = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + b
	k = l1 + b
	l = int32(*(*uint8)(unsafe.Add(d, uint32(k))))
	if l == 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(d, uint32(j))) = uint8(l)
	c = b + 1
	if i != c {
		b = c
		goto d
	}
	e = l0 + c
	f = l1 + c
	g = i
	goto a
e:
	e = j
	f = k
	g = b
	goto a
}
func Fn17098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, k, e, l, n, o, f, p, g int32
	c = 0
	if l0 == c {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	if l1 != 0 {
		goto c
	}
	e = c
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l != 6 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8535049)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16185(m, 15, 786690, d, d)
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
	k = Fn26287(m, l1)
	b = m.M
	a = m.StepsLeft
	e = k
	goto d
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8636174)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 15, 129, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(g))) = l1
	goto g
}
func Fn17195(m *base.Module) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var o, e, a, p, d, q, r int32
	var f, g, h, i, j, k, l, s, n int64
	_ = q
	o = m.G0
	e = 16
	a = o - e
	m.G0 = a
	p = m.G0
	d = p - e
	m.G0 = d
	if a != 0 {
		*(*int64)(unsafe.Add(b, uint32(d)+8)) = 0
		m.StepsLeft = c - 1
		q = Fn26091(m, 0, 1000, d+8)
		b = m.M
		c = m.StepsLeft
		f = *(*int64)(unsafe.Add(b, uint32(d)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(b, uint32(a))) = h
		r = base.I32_div_u_s(base.I32_wrap_i64(f-h*g), int32(1000))
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(r)
	} else {
	}
	m.G0 = d + 16
	i = *(*int64)(unsafe.Add(b, uint32(a)))
	if i <= 0 {
		j = *(*int64)(unsafe.Add(b, uint32(a)+8))
		k = 0
		if k < j {
			l = j
		} else {
			l = k
		}
		n = l
	} else {
		s = *(*int64)(unsafe.Add(b, uint32(a)+8))
		n = s + i*1000000
	}
	m.G0 = a + 16
	m.StepsLeft = c
	return n * 1000
}
func Fn17377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, o, c, p, q, d, r, h, s, t, i, j, u, e, v int32
	var k, w, l, x, n int32
	_ = p
	f = 108
	m.StepsLeft = a - 1
	g = Fn15244(m, l1, 520)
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
	c = g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn15235(m, c, 120, 0, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d == 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	h = r
f:
	s = *(*int32)(unsafe.Add(b, uint32(h)))
	if l2 == s {
		n = c
		goto g
	}
	if c == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+44))
	i = t
i:
	m.StepsLeft = a - 1
	j = Fn15244(m, i, 520)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto c
	}
	e = f
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, k, 8432094)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16185(m, 33, e, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = k
g:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
d:
	e = 786691
	goto b
e:
	h = 0
	goto f
h:
	i = 0
	goto i
}
func Fn17389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, b, h, i, j, e, k, l, n, f, o, p, q, r, s, t int32
	var g, u, c, v int32
	_ = o
	d = 0
	m.StepsLeft = a - 1
	b = Fn17373(m, l0, d)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn15463(m, l1, b, l2)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = d
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	o = Fn15235(m, b, 11, f, f)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn17376(m, l0, b)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = 1
		goto b
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8636970)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 33, 145, g, g)
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
b:
	m.StepsLeft = a - 1
	Fn15246(m, b)
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8636970)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 33, 524321, e, e)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn17436(m *base.Module, l0 int32) {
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
	Fn17186(m, f)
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
	Fn15248(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn15248(m, o)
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
	Fn17011(m, l0, 9104388, 0)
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
	Fn16785(m, c, 10014)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16780(m, c)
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
	Fn16785(m, d, 10014)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16780(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	goto g
}
func Fn17709(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	c := m.M
	var g, d, k, b, e, f, l, n, h, i, j int32
	g = 0
	if l0 == g {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	if d <= 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	b = k
	e = d<<2 - 4
	f = g
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(c, uint32(b)))
	if l1 == l {
		goto c
	}
	i = 4
	j = f + 1
	if d != j {
		b = b + i
		e = e - i
		f = j
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	if f != d-1 {
		goto d
	}
	h = f
e:
	*(*int32)(unsafe.Add(c, uint32(l0))) = h
	m.StepsLeft = a
	return
d:
	if e != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(c, uint32(l0)))
	h = n - 1
	goto e
f:
	base.MemoryCopy(m, b, b+4, e)
	goto g
}
func Fn17744(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, d, i, e, j, k, l, f, n, o, g, p, q int32
	m.StepsLeft = a - 1
	c = Fn17007(m, 12, 9104388, 0)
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
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = c
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn15402(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto e
	}
	f = 524291
f:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8547108)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 11, f, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	m.StepsLeft = a - 1
	e = Fn17184(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn15403(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 524303
	goto f
}
func Fn17927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	o := m.M
	var d, e, f, k, b, c, g, h, i, l, n, j int32
	d = 0
	if l2 == d {
		j = d
		goto a
	}
	e = l0
	f = l1
	k = l2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(o, uint32(e))))
	c = int32(*(*uint8)(unsafe.Add(o, uint32(f))))
	if b != c {
		goto c
	}
d:
	i = 1
	l = k - i
	if l != 0 {
		e = e + i
		f = f + i
		k = l
		goto b
	}
	j = d
a:
	m.StepsLeft = a
	return j
e:
	if uint32(g) < uint32(h) {
		goto f
	}
	n = 1
g:
	j = n
	goto a
c:
	if uint32((b-65)&255) < 26 {
		goto h
	}
	g = b
i:
	if uint32((c-65)&255) < 26 {
		goto j
	}
	h = c
k:
	if g != h {
		goto e
	}
	goto d
h:
	g = b | 32
	goto i
j:
	h = c | 32
	goto k
f:
	n = -1
	goto g
}
func Fn17941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, g, d, h, i, f, p, q, r, e, s, t, u, v int32
	var w, x, j, y, k, z, l int32
	_ = w
	n = m.G0
	c = n - 176
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+172)) = l2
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
	m.G0 = c + 176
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
	h = 80
	i = c + h
	f = 0
	if base.B2i32(l1 == f)|base.B2i32(d < f) != 0 {
		e = f
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p <= d {
		e = 0
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(b, uint32(q+d<<2)))
	e = r
b:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn15038(m, i, h, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	Fn15038(m, c, 80, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn18006(m, i, c, c+172)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = d + 1
	if l1 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	k = y
i:
	if j < k {
		d = j
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+172))
	l = z
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	k = -1
	goto i
}
func Fn18434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, c, e, r, i, f, j, s, k, l, g, t, u, v, w int32
	var n, x, o, y, p, z, d int32
	h = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	e = 1
	if l1 == h {
		d = e
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		d = e
		goto a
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
	s = Fn26280(m, 8615489, j)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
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
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn17075(m, g, c+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto g
	}
	n = 103
h:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, o, 8497980)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	p = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, n, p, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = o
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	g = f
	goto f
b:
	m.StepsLeft = a
	return 0
g:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		d = e
		goto a
	}
	n = 105
	goto h
}
func Fn18466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, g, p, h, e, i, q, j, k, f, r, s, t, l, u int32
	var n, v, w, x, c int32
	o = m.G0
	d = o - 16
	m.G0 = d
	g = 1
	if l1 == 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		c = g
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
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	q = Fn26280(m, 8615489, i)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto e
	}
	j = e + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		e = j
		i = k
		goto d
	}
c:
	f = 0
f:
	if f != 0 {
		goto g
	}
h:
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	f = e
	goto f
g:
	m.StepsLeft = a - 1
	r = Fn17075(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	x = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if w != x {
		c = 0
		goto a
	}
	goto h
b:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, l, 8497847)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 103, n, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = l
	goto a
}
func Fn18470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ay, c, bG, az, aA, i, x, y, z, aB, L, aC, N, aD, O int32
	var P, Q, aE, k, bH, v, R, bI, bJ, aF, bK, bL, S, bM, aG, bN int32
	var aH, aI, aJ, A, aK, aL, aM, aN, B, p, aO, aP, aQ, aR, T, l int32
	var bO, U, bP, bQ, bR, bS, V, W, X, Y, bT, aS, aT, aU, C, aV int32
	var aW, aX, aY, D, q, aZ, a0, a1, a2, Z, f, bU, aa, bV, bW, bX int32
	var bY, ab, ac, ad, r, bZ, b0, ae, b1, b2, b3, a3, b4, a4, b5, a5 int32
	var a6, b6, a7, h, e, a8, a9, j, E, F, G, ba, af, bb, ag, bc int32
	var ah, ai, aj, bd, n, b7, w, ak, b8, b9, be, ca, cb, al, cc, bf int32
	var cd, bg, bh, bi, H, bj, bk, bl, bm, I, s, bn, bo, bp, bq, am int32
	var o, ce, an, cf, cg, ch, ci, ao, ap, aq, ar, cj, br, bs, bt, J int32
	var bu, bv, bw, bx, K, t, by, bz, bA, bB, as, g, ck, at, cl, cm int32
	var cn, co, au, av, aw, u, cp, cq, ax, cr, cs, ct, bC, cu, bD, cv int32
	var bE, bF int32
	_ = b6
	d = l0 + 128
	ay = int32(uint32(l2) >> 1)
	c = ay << 3
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bG&2 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	b6 = Fn16266(m, l1, c, d)
	a = m.M
	b = m.StepsLeft
	a7 = 9444
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = a7
	h = l1 + ay
	e = l0 + 376
	a8 = 0
	if base.B2i32(h == a8)|base.B2i32(e == a8) != 0 {
		goto a
	}
	if base.B2i32(c == 128)|base.B2i32(c == 256)|base.B2i32(c == 192) == 0 {
		goto c
	}
	if c == 128 {
		goto k
	}
	if c == 192 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 14
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 16711935
	E = 8
	F = 24
	G = base.I32_rotr(a9&j, E) | base.I32_rotr(a9, F)&j
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = base.I32_rotr(ba&j, E) | base.I32_rotr(ba, F)&j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = base.I32_rotr(bb&j, E) | base.I32_rotr(bb, F)&j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = base.I32_rotr(bc&j, E) | base.I32_rotr(bc, F)&j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	if c == 128 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = 16711935
	bj = 8
	bk = 24
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = base.I32_rotr(bi&H, bj) | base.I32_rotr(bi, bk)&H
	bl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bm = base.I32_rotr(bl&H, bj) | base.I32_rotr(bl, bk)&H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bm
	if c == 192 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)+24))
	J = 16711935
	bu = 8
	bv = 24
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = base.I32_rotr(bt&J, bu) | base.I32_rotr(bt, bv)&J
	bw = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bx = base.I32_rotr(bw&J, bu) | base.I32_rotr(bw, bv)&J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bx
	if c != 256 {
		goto a
	}
	K = -192
	t = bx
	by = af
	bz = ag
	bA = G
	bB = ah
	as = 25114704
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = K + e
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	at = 1020
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>22)&at)+uint32(_consts[211]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>14)&at)+uint32(_consts[208]))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&at)+uint32(_consts[209]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(t&255<<2)+uint32(_consts[210]))))
	au = ck ^ (cl ^ (cm<<24 ^ bA ^ cn<<16 ^ co<<8))
	*(*int32)(unsafe.Add(a, uint32(g+224))) = au
	av = by ^ au
	*(*int32)(unsafe.Add(a, uint32(g+228))) = av
	aw = av ^ bz
	*(*int32)(unsafe.Add(a, uint32(g+232))) = aw
	u = aw ^ bB
	*(*int32)(unsafe.Add(a, uint32(g+236))) = u
	if K == 0 {
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(u&255<<2)+uint32(_consts[211]))))
	cq = *(*int32)(unsafe.Add(a, uint32(g+208)))
	ax = 1020
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>22)&ax)+uint32(_consts[208]))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>14)&ax)+uint32(_consts[209]))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>6)&ax)+uint32(_consts[210]))))
	bC = cp ^ (cq ^ cr<<24 ^ cs<<16 ^ ct<<8)
	*(*int32)(unsafe.Add(a, uint32(g+240))) = bC
	cu = *(*int32)(unsafe.Add(a, uint32(g+212)))
	bD = cu ^ bC
	*(*int32)(unsafe.Add(a, uint32(g+244))) = bD
	cv = *(*int32)(unsafe.Add(a, uint32(g+216)))
	bE = cv ^ bD
	*(*int32)(unsafe.Add(a, uint32(g+248))) = bE
	bF = t ^ bE
	*(*int32)(unsafe.Add(a, uint32(g+252))) = bF
	K = K + 32
	t = bF
	by = av
	bz = aw
	bA = au
	bB = u
	as = as + 4
	goto o
i:
	az = 0
	if base.B2i32(l1 == az)|base.B2i32(d == az) != 0 {
		goto b
	}
	if base.B2i32(c == 128)|base.B2i32(c == 256)|base.B2i32(c == 192) == 0 {
		goto e
	}
	if c == 128 {
		goto p
	}
	if c == 192 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 14
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 16711935
	x = 8
	y = 24
	z = base.I32_rotr(aA&i, x) | base.I32_rotr(aA, y)&i
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = base.I32_rotr(aB&i, x) | base.I32_rotr(aB, y)&i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = base.I32_rotr(aC&i, x) | base.I32_rotr(aC, y)&i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = base.I32_rotr(aD&i, x) | base.I32_rotr(aD, y)&i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	if c == 128 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = 16711935
	aK = 8
	aL = 24
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_rotr(aJ&A, aK) | base.I32_rotr(aJ, aL)&A
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aN = base.I32_rotr(aM&A, aK) | base.I32_rotr(aM, aL)&A
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN
	if c == 192 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = 16711935
	aV = 8
	aW = 24
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = base.I32_rotr(aU&C, aV) | base.I32_rotr(aU, aW)&C
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aY = base.I32_rotr(aX&C, aV) | base.I32_rotr(aX, aW)&C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aY
	if c != 256 {
		goto b
	}
	D = -192
	q = aY
	aZ = L
	a0 = N
	a1 = z
	a2 = O
	Z = 25114704
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = D + d
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 1020
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>22)&aa)+uint32(_consts[211]))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>14)&aa)+uint32(_consts[208]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>6)&aa)+uint32(_consts[209]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(q&255<<2)+uint32(_consts[210]))))
	ab = bU ^ (bV ^ (bW<<24 ^ a1 ^ bX<<16 ^ bY<<8))
	*(*int32)(unsafe.Add(a, uint32(f+224))) = ab
	ac = aZ ^ ab
	*(*int32)(unsafe.Add(a, uint32(f+228))) = ac
	ad = ac ^ a0
	*(*int32)(unsafe.Add(a, uint32(f+232))) = ad
	r = ad ^ a2
	*(*int32)(unsafe.Add(a, uint32(f+236))) = r
	if D == 0 {
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(r&255<<2)+uint32(_consts[211]))))
	b0 = *(*int32)(unsafe.Add(a, uint32(f+208)))
	ae = 1020
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>22)&ae)+uint32(_consts[208]))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>14)&ae)+uint32(_consts[209]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>6)&ae)+uint32(_consts[210]))))
	a3 = bZ ^ (b0 ^ b1<<24 ^ b2<<16 ^ b3<<8)
	*(*int32)(unsafe.Add(a, uint32(f+240))) = a3
	b4 = *(*int32)(unsafe.Add(a, uint32(f+212)))
	a4 = b4 ^ a3
	*(*int32)(unsafe.Add(a, uint32(f+244))) = a4
	b5 = *(*int32)(unsafe.Add(a, uint32(f+216)))
	a5 = b5 ^ a4
	*(*int32)(unsafe.Add(a, uint32(f+248))) = a5
	a6 = q ^ a5
	*(*int32)(unsafe.Add(a, uint32(f+252))) = a6
	D = D + 32
	q = a6
	aZ = ac
	a0 = ad
	a1 = ab
	a2 = r
	Z = Z + 4
	goto t
e:
	a7 = 9443
	goto j
b:
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 10
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 12
	goto f
g:
	goto b
r:
	P = 25114704
	Q = -160
	aE = z
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = d + Q
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	v = *(*int32)(unsafe.Add(a, uint32(k+172)))
	R = 1020
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>14)&R)+uint32(_consts[208]))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>6)&R)+uint32(_consts[209]))))
	aF = 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(v&255<<2)+uint32(_consts[210]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>22)&R)+uint32(_consts[211]))))
	S = bH ^ (bI<<24 ^ aE ^ bJ<<(uint(aF)%32) ^ bK<<8 ^ bL)
	*(*int32)(unsafe.Add(a, uint32(k+176))) = S
	bM = *(*int32)(unsafe.Add(a, uint32(k+164)))
	aG = bM ^ S
	*(*int32)(unsafe.Add(a, uint32(k+180))) = aG
	bN = *(*int32)(unsafe.Add(a, uint32(k+168)))
	aH = bN ^ aG
	*(*int32)(unsafe.Add(a, uint32(k+184))) = aH
	*(*int32)(unsafe.Add(a, uint32(k+188))) = v ^ aH
	aI = Q + aF
	if aI != 0 {
		P = P + 4
		Q = aI
		aE = S
		goto u
	}
	goto g
s:
	B = -168
	p = aN
	aO = L
	aP = N
	aQ = z
	aR = O
	T = 25114704
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = B + d
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 1020
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>22)&U)+uint32(_consts[211]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>14)&U)+uint32(_consts[208]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>6)&U)+uint32(_consts[209]))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(p&255<<2)+uint32(_consts[210]))))
	V = bO ^ (bP ^ (bQ<<24 ^ aQ ^ bR<<16 ^ bS<<8))
	*(*int32)(unsafe.Add(a, uint32(l+192))) = V
	W = aO ^ V
	*(*int32)(unsafe.Add(a, uint32(l+196))) = W
	X = W ^ aP
	*(*int32)(unsafe.Add(a, uint32(l+200))) = X
	Y = X ^ aR
	*(*int32)(unsafe.Add(a, uint32(l+204))) = Y
	if B == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l+184)))
	aS = bT ^ Y
	*(*int32)(unsafe.Add(a, uint32(l+208))) = aS
	aT = p ^ aS
	*(*int32)(unsafe.Add(a, uint32(l+212))) = aT
	B = B + 24
	p = aT
	aO = W
	aP = X
	aQ = V
	aR = Y
	T = T + 4
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = 9443
	m.StepsLeft = b
	return 1
a:
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 10
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = 12
	goto d
h:
	goto a
m:
	ai = 25114704
	aj = -160
	bd = G
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = e + aj
	b7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	w = *(*int32)(unsafe.Add(a, uint32(n+172)))
	ak = 1020
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>14)&ak)+uint32(_consts[208]))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>6)&ak)+uint32(_consts[209]))))
	be = 16
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(w&255<<2)+uint32(_consts[210]))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>22)&ak)+uint32(_consts[211]))))
	al = b7 ^ (b8<<24 ^ bd ^ b9<<(uint(be)%32) ^ ca<<8 ^ cb)
	*(*int32)(unsafe.Add(a, uint32(n+176))) = al
	cc = *(*int32)(unsafe.Add(a, uint32(n+164)))
	bf = cc ^ al
	*(*int32)(unsafe.Add(a, uint32(n+180))) = bf
	cd = *(*int32)(unsafe.Add(a, uint32(n+168)))
	bg = cd ^ bf
	*(*int32)(unsafe.Add(a, uint32(n+184))) = bg
	*(*int32)(unsafe.Add(a, uint32(n+188))) = w ^ bg
	bh = aj + be
	if bh != 0 {
		ai = ai + 4
		aj = bh
		bd = al
		goto w
	}
	goto h
n:
	I = -168
	s = bm
	bn = af
	bo = ag
	bp = G
	bq = ah
	am = 25114704
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = I + e
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 1020
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>22)&an)+uint32(_consts[211]))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>14)&an)+uint32(_consts[208]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>6)&an)+uint32(_consts[209]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(s&255<<2)+uint32(_consts[210]))))
	ao = ce ^ (cf ^ (cg<<24 ^ bp ^ ch<<16 ^ ci<<8))
	*(*int32)(unsafe.Add(a, uint32(o+192))) = ao
	ap = bn ^ ao
	*(*int32)(unsafe.Add(a, uint32(o+196))) = ap
	aq = ap ^ bo
	*(*int32)(unsafe.Add(a, uint32(o+200))) = aq
	ar = aq ^ bq
	*(*int32)(unsafe.Add(a, uint32(o+204))) = ar
	if I == 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o+184)))
	br = cj ^ ar
	*(*int32)(unsafe.Add(a, uint32(o+208))) = br
	bs = s ^ br
	*(*int32)(unsafe.Add(a, uint32(o+212))) = bs
	I = I + 24
	s = bs
	bn = ap
	bo = aq
	bp = ao
	bq = ar
	am = am + 4
	goto x
}
func Fn18507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	o := m.StepsLeft
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	a := m.M
	var b, bD, bE, D, aC, bF, bG, P, aD, Q, aE, aq, bH, L, z, R int32
	var t, bI, T, U, u, bJ, V, bK, W, bL, X, bM, aF, bN, aG, aH int32
	var ar, bO, A, bP, Y, bQ, bR, bS, bT, aI, aJ, bU, aK, aL, as, bV int32
	var B, bW, Z, bX, bY, bZ, b0, aM, aN, at, b1, aO, aP, au, b2, C int32
	var b3, aa, b4, b5, b6, b7, aQ, av, aR, aS, aT, aU, aV, aW, aw, ax int32
	var ay, b8, aX, aY, ab, aZ, a0, a1, a2, a3, a4, ac, a5, a6, a7, az int32
	var e, f, aA, g, d, h, i, j, k, l, n, b9, ad, E, c, ca int32
	var F, cb, G, cc, H, I, cd, a8, ce, ae, cf, cg, ch, ci, a9, ba int32
	var cj, af, ck, cl, cm, cn, bb, bc, N, O, bd, co, ag, cp, cq, cr int32
	var cs, be, bf, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, q, r, s int32
	var ct, ah, cu, cv, cw, cx, bp, cy, ai, cz, cA, cB, cC, bq, cD, aj int32
	var cE, cF, cG, cH, br, bs, bt, bu, cI, ak, cJ, cK, cL, cM, bv, bw int32
	var aB, bx, by, v, bz, w, al, bA, x, y, J, K, am, an, ao, ap int32
	var S, cN, bB, cO, cP, bC, cQ int32
	_ = b8
	b = l0 + 128
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bD&2 == 0 {
		goto d
	}
e:
	D = l2 << 3
	aC = 0
	bF = base.I32_div_s(D+256, int32(32))
	if base.B2i32(l1 == aC)|base.B2i32(b == aC) != 0 {
		S = -1
		goto a
	}
	if base.B2i32(D == 128)|base.B2i32(D == 256) == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	P = 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	Q = 24
	aE = bG<<(uint(P)%32) | aD<<(uint(Q)%32)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	L = 8
	z = aE | (aq | bH<<(uint(L)%32))
	R = 2
	t = int32(uint32(D-128) >> (uint(R) % 32))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[212])))
	T = z ^ bI
	U = 14
	u = 1020
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&u)+uint32(_consts[213])))
	V = 22
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(V)%32))&u)+uint32(_consts[214])))
	W = 6
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(W)%32))&u)+uint32(_consts[215])))
	X = 255
	bM = *(*int32)(unsafe.Add(a, uint32(T&X<<(uint(R)%32))+uint32(_consts[216])))
	aF = bJ ^ bK ^ bL ^ bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aH = bN<<(uint(P)%32) | aG<<(uint(Q)%32)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	A = aH | (ar | bO<<(uint(L)%32))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[217])))
	Y = A ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(U)%32))&u)+uint32(_consts[213])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&u)+uint32(_consts[214])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(W)%32))&u)+uint32(_consts[215])))
	bT = *(*int32)(unsafe.Add(a, uint32(Y&X<<(uint(R)%32))+uint32(_consts[216])))
	aI = bQ ^ bR ^ bS ^ bT
	aJ = aF ^ aI
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aL = bU<<(uint(P)%32) | aK<<(uint(Q)%32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	B = aL | (as | bV<<(uint(L)%32))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[218])))
	Z = B ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(U)%32))&u)+uint32(_consts[213])))
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&u)+uint32(_consts[214])))
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&u)+uint32(_consts[215])))
	b0 = *(*int32)(unsafe.Add(a, uint32(Z&X<<(uint(R)%32))+uint32(_consts[216])))
	aM = bX ^ bY ^ bZ ^ b0
	aN = aJ ^ aM
	at = 16711935
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aP = b1<<(uint(P)%32) | aO<<(uint(Q)%32)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	C = aP | (au | b2<<(uint(L)%32))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[219])))
	aa = C ^ b3
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(U)%32))&u)+uint32(_consts[213])))
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(V)%32))&u)+uint32(_consts[214])))
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&u)+uint32(_consts[215])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa&X<<(uint(R)%32))+uint32(_consts[216])))
	aQ = b4 ^ b5 ^ b6 ^ b7 ^ aI
	av = aQ ^ aM
	aR = base.I32_rotl(aJ^av, P)
	aS = aN<<(uint(L)%32)&-16711936 | int32(uint32(aN)>>(uint(L)%32))&at ^ aR
	aT = aS ^ av
	aU = aF ^ aQ
	aV = base.I32_rotr(aU&at, L) | base.I32_rotr(aU, Q)&at
	aW = aR ^ aV
	aw = aT ^ aW
	ax = aV ^ aS
	ay = 0
	b8 = base.B2i32(uint32(D) < 129)
	if uint32(D) < 129 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ab = 16711935
	aZ = 8
	a0 = 24
	a1 = base.I32_rotr(aY&ab, aZ) | base.I32_rotr(aY, a0)&ab
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = base.I32_rotr(a2&ab, aZ) | base.I32_rotr(a2, a0)&ab
	if uint32(D) < 193 {
		az = a3
		e = ax
		f = aw
		aA = a1
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ac = 16711935
	a5 = 8
	a6 = 24
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = a3
	e = ax ^ (base.I32_rotr(a4&ac, a5) | base.I32_rotr(a4, a6)&ac)
	f = base.I32_rotr(a7&ac, a5) | base.I32_rotr(a7, a6)&ac ^ aw
	aA = a1
b:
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
	l = az ^ aT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e<<(uint(g)%32) | int32(uint32(l)>>(uint(d)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e<<(uint(h)%32) | int32(uint32(l)>>(uint(i)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e<<(uint(d)%32) | int32(uint32(l)>>(uint(g)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b))) = e<<(uint(j)%32) | int32(uint32(l)>>(uint(k)%32)) ^ B
	n = aA ^ av ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n<<(uint(g)%32) | int32(uint32(f)>>(uint(d)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l<<(uint(g)%32) | int32(uint32(n)>>(uint(d)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l<<(uint(h)%32) | int32(uint32(n)>>(uint(i)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n<<(uint(h)%32) | int32(uint32(f)>>(uint(i)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n<<(uint(d)%32) | int32(uint32(f)>>(uint(g)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l<<(uint(d)%32) | int32(uint32(n)>>(uint(g)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n<<(uint(j)%32) | int32(uint32(f)>>(uint(k)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l<<(uint(j)%32) | int32(uint32(n)>>(uint(k)%32)) ^ C
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[220])))
	ad = b9 ^ e
	E = 14
	c = 1020
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(E)%32))&c)+uint32(_consts[216])))
	F = 22
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(F)%32))&c)+uint32(_consts[215])))
	G = 6
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(G)%32))&c)+uint32(_consts[214])))
	H = 255
	I = 2
	cd = *(*int32)(unsafe.Add(a, uint32(ad&H<<(uint(I)%32))+uint32(_consts[213])))
	a8 = ca ^ cb ^ cc ^ cd
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[221])))
	ae = ce ^ f
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(E)%32))&c)+uint32(_consts[216])))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(F)%32))&c)+uint32(_consts[215])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(G)%32))&c)+uint32(_consts[214])))
	ci = *(*int32)(unsafe.Add(a, uint32(ae&H<<(uint(I)%32))+uint32(_consts[213])))
	a9 = cf ^ cg ^ ch ^ ci
	ba = a8 ^ a9
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222])))
	af = cj ^ l
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(E)%32))&c)+uint32(_consts[216])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(F)%32))&c)+uint32(_consts[215])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(G)%32))&c)+uint32(_consts[214])))
	cn = *(*int32)(unsafe.Add(a, uint32(af&H<<(uint(I)%32))+uint32(_consts[213])))
	bb = ck ^ cl ^ cm ^ cn
	bc = ba ^ bb
	N = 16711935
	O = 8
	bd = 24
	co = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[223])))
	ag = co ^ n
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(E)%32))&c)+uint32(_consts[216])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(F)%32))&c)+uint32(_consts[215])))
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(G)%32))&c)+uint32(_consts[214])))
	cs = *(*int32)(unsafe.Add(a, uint32(ag&H<<(uint(I)%32))+uint32(_consts[213])))
	be = cp ^ cq ^ cr ^ cs ^ a9
	bf = bb ^ be
	bg = ba ^ bf
	bh = base.I32_rotr(bc&N, O) | base.I32_rotr(bc, bd)&N ^ bg
	bi = 16
	bj = base.I32_rotl(bf, bi)
	bk = bh ^ bj
	p = bk ^ B
	bl = a8 ^ be
	bm = -16711936
	bn = bl<<(uint(O)%32)&bm | int32(uint32(bl)>>(uint(O)%32))&N
	bo = bn ^ bg
	q = bo ^ (bj ^ C)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p<<(uint(h)%32) | int32(uint32(q)>>(uint(i)%32)) ^ e
	r = bh ^ z ^ bn
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r<<(uint(h)%32) | int32(uint32(p)>>(uint(i)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p<<(uint(d)%32) | int32(uint32(q)>>(uint(g)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r<<(uint(d)%32) | int32(uint32(p)>>(uint(g)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p<<(uint(j)%32) | int32(uint32(q)>>(uint(k)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(j)%32) | int32(uint32(p)>>(uint(k)%32)) ^ l
	s = A ^ bk ^ bo
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s<<(uint(h)%32) | int32(uint32(r)>>(uint(i)%32)) ^ n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q<<(uint(h)%32) | int32(uint32(s)>>(uint(i)%32)) ^ l
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s<<(uint(d)%32) | int32(uint32(r)>>(uint(g)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q<<(uint(d)%32) | int32(uint32(s)>>(uint(g)%32)) ^ f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s<<(uint(j)%32) | int32(uint32(r)>>(uint(k)%32)) ^ e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q<<(uint(j)%32) | int32(uint32(s)>>(uint(k)%32)) ^ f
	ct = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[224])))
	ah = r ^ ct
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(E)%32))&c)+uint32(_consts[213])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(F)%32))&c)+uint32(_consts[214])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(G)%32))&c)+uint32(_consts[215])))
	cx = *(*int32)(unsafe.Add(a, uint32(ah&H<<(uint(I)%32))+uint32(_consts[216])))
	bp = cu ^ cv ^ cw ^ cx
	cy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[225])))
	ai = s ^ cy
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(E)%32))&c)+uint32(_consts[213])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(F)%32))&c)+uint32(_consts[214])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(G)%32))&c)+uint32(_consts[215])))
	cC = *(*int32)(unsafe.Add(a, uint32(ai&H<<(uint(I)%32))+uint32(_consts[216])))
	bq = cz ^ cA ^ cB ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[226])))
	aj = q ^ cD
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(E)%32))&c)+uint32(_consts[213])))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(F)%32))&c)+uint32(_consts[214])))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(G)%32))&c)+uint32(_consts[215])))
	cH = *(*int32)(unsafe.Add(a, uint32(aj&H<<(uint(I)%32))+uint32(_consts[216])))
	br = bq ^ (cE ^ cF ^ cG ^ cH)
	bs = bp ^ br
	bt = base.I32_rotr(bs&N, O) | base.I32_rotr(bs, bd)&N
	bu = bp ^ bq
	cI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[227])))
	ak = p ^ cI
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(E)%32))&c)+uint32(_consts[213])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(F)%32))&c)+uint32(_consts[214])))
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(G)%32))&c)+uint32(_consts[215])))
	cM = *(*int32)(unsafe.Add(a, uint32(ak&H<<(uint(I)%32))+uint32(_consts[216])))
	bv = cJ ^ cK ^ cL ^ cM
	bw = bu ^ bv
	aB = br ^ bv
	bx = base.I32_rotl(bu^aB, bi)
	by = bw<<(uint(O)%32)&bm | int32(uint32(bw)>>(uint(O)%32))&N ^ bx
	v = bt ^ e ^ by
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v ^ (as<<(uint(h)%32) | int32(uint32(C)>>(uint(i)%32)))
	bz = bx ^ bt
	w = bz ^ (n ^ aB)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = w ^ (ar<<(uint(h)%32) | int32(uint32(z)>>(uint(i)%32)))
	al = 7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v ^ (A<<(uint(d)%32) | int32(uint32(aD)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w ^ (B<<(uint(d)%32) | int32(uint32(aO)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v ^ (A<<(uint(j)%32) | int32(uint32(aE)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w ^ (B<<(uint(j)%32) | int32(uint32(aP)>>(uint(k)%32)))
	bA = aB ^ by
	x = bA ^ (f ^ bz)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x ^ (aq<<(uint(h)%32) | int32(uint32(B)>>(uint(i)%32)))
	y = l ^ bA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y ^ (au<<(uint(h)%32) | int32(uint32(A)>>(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x ^ (C<<(uint(d)%32) | int32(uint32(aG)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y ^ (z<<(uint(d)%32) | int32(uint32(aK)>>(uint(al)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x ^ (C<<(uint(j)%32) | int32(uint32(aH)>>(uint(k)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y ^ (z<<(uint(j)%32) | int32(uint32(aL)>>(uint(k)%32)))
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
		S = ay
		goto a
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
		S = ay
		goto a
	}
	am = 19
	an = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e<<(uint(am)%32) | int32(uint32(l)>>(uint(an)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f<<(uint(am)%32) | int32(uint32(e)>>(uint(an)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n<<(uint(am)%32) | int32(uint32(f)>>(uint(an)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l<<(uint(am)%32) | int32(uint32(n)>>(uint(an)%32)) ^ B
	ao = 31
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = v ^ (aq<<(uint(ao)%32) | int32(uint32(B)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = x ^ (ar<<(uint(ao)%32) | int32(uint32(z)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w ^ (au<<(uint(ao)%32) | int32(uint32(A)>>(uint(ap)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = y ^ (as<<(uint(ao)%32) | int32(uint32(C)>>(uint(ap)%32)))
	S = ay
a:
	bB = S
i:
	if bB < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 9754
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	m.StepsLeft = o
	return 1
k:
	m.StepsLeft = o - 1
	cN = Fn16921(m, l1, l2<<3, b)
	a = m.M
	o = m.StepsLeft
	bB = cN
	goto i
d:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if 4294967293 < uint32(bE-3) {
		goto k
	}
	goto e
f:
	if D != 192 {
		S = -2
		goto a
	}
	goto g
h:
	aX = 0
	az = aX
	e = ax
	f = aw
	aA = aX
	goto b
j:
	m.StepsLeft = o - 1
	Fn16183(m)
	a = m.M
	o = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto c
	}
	m.StepsLeft = o - 1
	Fn16184(m, 9104388, 0, 8402833)
	a = m.M
	o = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto c
	}
	bC = 0
	m.StepsLeft = o - 1
	Fn16185(m, 57, 101, bC, bC)
	a = m.M
	o = m.StepsLeft
	cQ = m.ExcPending
	if cQ == 0 {
		m.StepsLeft = o
		return 0
	}
c:
	m.StepsLeft = o
	return 0
}
func Fn18598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, e, n, o, p, q, r, s, t int32
	var c int32
	d = 0
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	g = f&253 | l6<<1
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(g)
	if l3 != 0 {
		goto c
	}
d:
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	s = Fn18604(m, l0, l5)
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
c:
	m.StepsLeft = a - 1
	h = Fn18671(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if j != l2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8453906)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 105, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn18814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, t, i, e, j, u, k, l, f, v, w, x, n, g, o, y int32
	var p, q, h, z, A, B, C, r, D, s, E, c int32
	if l0 == 0 {
		goto e
	}
	d = 1
	if l1 == 0 {
		c = d
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		c = d
		goto b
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
	u = Fn26280(m, 8615821, j)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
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
	if f != 0 {
		goto i
	}
j:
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
	y = Fn26280(m, 8674819, o)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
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
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+372))
	m.StepsLeft = a - 1
	A = Fn17078(m, h, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		c = d
		goto b
	}
n:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, r, 8499020)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 103, s, s)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = r
b:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 0
g:
	f = e
	goto h
i:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+372))
	m.StepsLeft = a - 1
	w = Fn17078(m, f, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto n
	}
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	h = g
	goto m
}
func Fn18847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, g, f, i, d, j, k, l, n, o, p, q, r, s, t int32
	var u, v, e int32
	c = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(h)+144))
	f = *(*int32)(unsafe.Add(b, uint32(g)+12))
	i = *(*int32)(unsafe.Add(b, uint32(g)+36))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	j = Fn16242(m, d, c, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn16248(m, d, l1, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 1 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn16248(m, d, l2, f)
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
	q = Fn16248(m, d, l3, f)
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
	s = Fn16248(m, d, l4, l5)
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
	u = Fn16251(m, d, l6, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = base.B2i32(u == 1)
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn18909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn17042(m, c+4, l2, l3)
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
	r = Fn17046(m, c+4)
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
	e = 11138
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
	e = 11137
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
func Fn19061(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn26280(m, 8514644, j)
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
	t = Fn17088(m, e, c+12, 256)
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
	v = Fn26280(m, 8696299, o)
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
	w = Fn17088(m, g, c+12, 32)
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
func Fn19114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, g, l, n, o, p, q, r, h, i, e, s, t, u int32
	var j, v, f int32
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	g = -1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	l = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	if l == d {
		f = d
		goto b
	}
	if l4 != 0 {
		goto c
	}
	h = g
	i = d
d:
	m.StepsLeft = a - 1
	e = Fn19375(m, l1, l2, i, h, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	j = d
f:
	m.StepsLeft = a - 1
	Fn17320(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
c:
	n = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	m.StepsLeft = a - 1
	o = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, n, c+12, c+8)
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
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = r
	i = q
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	t = Fn18155(m, l0, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = t
	goto f
}
func Fn19116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, g, l, n, o, p, q, r, h, i, e, s, t, u int32
	var j, v, f int32
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	g = -1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	l = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	if l == d {
		f = d
		goto b
	}
	if l4 != 0 {
		goto c
	}
	h = g
	i = d
d:
	m.StepsLeft = a - 1
	e = Fn19375(m, l1, l2, i, h, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	j = d
f:
	m.StepsLeft = a - 1
	Fn17320(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
c:
	n = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	m.StepsLeft = a - 1
	o = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, n, c+12, c+8)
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
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = r
	i = q
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	t = Fn17321(m, l0, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = t
	goto f
}
func Fn19122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, f, l, n, o, p, q, g, h, e, r, s, t, i int32
	var u, j int32
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	f = -1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	if l4 != 0 {
		goto b
	}
	g = f
	h = d
c:
	m.StepsLeft = a - 1
	e = Fn19377(m, l1, l2, h, g, l5, l6)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	i = d
e:
	m.StepsLeft = a - 1
	Fn18192(m, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = i
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
b:
	l = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	m.StepsLeft = a - 1
	n = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, l, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		j = d
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g = q
	h = p
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	s = Fn15448(m, 9953, l0, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
	goto e
}
func Fn19357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, f, j, g, k, l, n, o, h, p, q, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if f == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
b:
	q = *(*int32)(unsafe.Add(b, uint32(d)+52))
	e = q
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, g, 8403379)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn16185(m, 57, 220, 8725101, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = g
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	o = *(*int32)(unsafe.Add(b, uint32(d)+52))
	m.StepsLeft = a - 1
	h = Fn17024(m, f, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	if h == 0 {
		e = 0
		goto c
	}
	goto b
	goto b
}
func Fn19459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, c, e, i, n, g, o, p, q, r, s, t, u, v, w int32
	var f, x, y, j, z, k, A, B, h int32
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l0 == d) != 0 {
		h = d
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = l1 + 8
	e = l + 8
	i = 0
	if base.B2i32(c == 0)|base.B2i32(e == i) == i {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8499887)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 203, j, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return h
f:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+84))
	*(*int32)(unsafe.Add(b, uint32(l1)+84)) = k + 1
	if base.B2i32(0 < k) == 0 {
		h = d
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn15694(m, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l1
	h = 1
	goto b
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = 0
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	q = Fn15329(m, o, p)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		f = g
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	s = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	t = Fn15329(m, r, s)
	b = m.M
	a = m.StepsLeft
	if t != 0 {
		f = g
		goto c
	}
	if n == g {
		f = 1
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	v = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	w = Fn15329(m, u, v)
	b = m.M
	a = m.StepsLeft
	f = base.B2i32(w == 0)
c:
	if f != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn19575(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, j, c, k, l, n, d, o int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17011(m, e, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn16236(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn17011(m, i, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn17013(m, k, l, 9104388, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 1074790400
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1048576
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	m.StepsLeft = b - 1
	Fn17011(m, l0, 9104388, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn19585(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o int32
	var c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn18258(m, l0+4)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn17013(m, l, n, 9104388, 0)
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
func Fn19651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, e, j, k, l, f, n, c, o, p, q, r, s, t int32
	var u, d int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	h = Fn15919(m, g)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = base.I32_div_s(h+7, int32(8))
	if base.B2i32(l4 == e)&base.B2i32(uint32(e) <= uint32(l3)) == 0 {
		goto c
	}
	f = 0
	n = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	m.StepsLeft = a - 1
	c = Fn15285(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn15888(m, l1, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15289(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if p == 0 {
		d = f
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	t = Fn15904(m, l2, l4, s, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = base.B2i32(0 < t)
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8622231)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16185(m, 57, 142, 8767040, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn19758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, g, l, h, n, e, i, o, p, f, j, k, q, r, c int32
	b = 0
	if base.B2i32(l1&4 == b)|base.B2i32(l0 == b) != 0 {
		c = b
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn15818(m, l0, l2)
	d = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	if h == 0 {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(d, uint32(h)+16))
	if l3 != base.B2i32(n == 1172) {
		c = b
		goto a
	}
	e = 0
	i = base.B2i32(l1&3 == e)
	if i|base.B2i32(g == e) == e {
		goto c
	}
	f = i & base.B2i32(g != e)
d:
	j = 0
	k = base.B2i32(l1&128 == j)
	if k|base.B2i32(f == j) != 0 {
		c = k & f
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn15819(m, l0, l2)
	d = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = base.B2i32(q != 0)
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	o = Fn15817(m, l0, l2, l1&1)
	d = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = base.B2i32(o != 0)
	goto d
}
func Fn19824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, j, h, k, l, n, i, o, p, q, r, f, s, t, u int32
	var v, e, w, g int32
	c = 0
	if base.B2i32(l1&1 == c)|base.B2i32(l0 == c) != 0 {
		g = c
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn17052(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		g = c
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if h != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if i != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	f = Fn17062(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	t = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, f, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17108(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = t
b:
	m.StepsLeft = a - 1
	Fn17053(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = e
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	l = Fn17065(m, d, 0, 8419352, h, k)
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
	goto f
g:
	m.StepsLeft = a - 1
	o = Fn16400(m, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn17064(m, d, 0, 8557562, o)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		e = c
		goto b
	}
	goto d
	goto d
}
func Fn19867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, f, b, c, g, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u int64
	if l2&3 == 0 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if base.B2i32(e == d)|base.B2i32(f == d) == d {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		n = *(*int64)(unsafe.Add(a, uint32(b)))
		c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		o = *(*int64)(unsafe.Add(a, uint32(c)))
		g = 8
		p = *(*int64)(unsafe.Add(a, uint32(b+g)))
		q = *(*int64)(unsafe.Add(a, uint32(c+g)))
		h = 16
		r = *(*int64)(unsafe.Add(a, uint32(b+h)))
		s = *(*int64)(unsafe.Add(a, uint32(c+h)))
		i = 24
		t = *(*int64)(unsafe.Add(a, uint32(b+i)))
		u = *(*int64)(unsafe.Add(a, uint32(c+i)))
		l = base.B2i32(n^o|(p^q)|(r^s|(t^u)) == 0)
	} else {
		j = 0
		k = base.B2i32(e != j)
		l = k ^ (k | base.B2i32(f == j))
	}
	return l
}
func Fn19915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, c, g, d, h, i, j, k, l, n, o, p int32
	if l0 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = f
e:
	if l1&3 != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return 0
d:
	e = 0
	goto e
f:
	m.StepsLeft = a - 1
	c = Fn17008(m, 56, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
b:
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	d = Fn17706(m, 1)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	i = Fn15319(m, d, 65537)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 2048
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	k = Fn19916(m, c, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		m.StepsLeft = a
		return c
	}
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn15312(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, u, k, v, e, w, x, l, f, n, y, o, p, d, z int32
	var A, B, C, D, q, g, r, E, s, t, h, F, G, c int32
	i = 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(j)+4))
	k = u
g:
	if l1 == 0 {
		c = i
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		c = i
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	w = Fn18261(m, l0+8, l1, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = e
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
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn26280(m, 8406913, n)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto i
	}
	o = f + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		f = o
		n = p
		goto h
	}
c:
	d = 0
j:
	if d != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto d
	}
	g = l1
	r = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn26280(m, 8674283, r)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto n
	}
	s = g + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		g = s
		r = t
		goto m
	}
d:
	h = 0
o:
	if h != 0 {
		goto p
	}
e:
	c = 1
a:
	m.StepsLeft = a
	return c
f:
	k = 0
	goto g
b:
	m.StepsLeft = a
	return 0
i:
	d = f
	goto j
k:
	z = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if z != 5 {
		c = e
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)+8))
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	C = Fn20024(m, l0, A, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = e
		goto a
	}
	goto l
n:
	h = g
	goto o
p:
	m.StepsLeft = a - 1
	F = Fn17075(m, h, l0+28)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		c = e
		goto a
	}
	goto e
	goto e
}
func Fn20031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, e, i, j, k, f, l, n, o, p, q, r, s int32
	var t, u int32
	m.StepsLeft = a - 1
	c = Fn20033(m, l0)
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
	i = Fn18261(m, d, l1, e)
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
	f = Fn16404(m, k)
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
	Fn16241(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18258(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn17014(m, c+36, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn17014(m, c+708, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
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
func Fn20061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, z, k, l, d, A, B, C, n, e, o, D, p, q int32
	var f, r, s, E, F, t, g, u, G, v, w, h, x, y, H, I int32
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
	z = Fn26280(m, 8674819, j)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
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
	A = *(*int32)(unsafe.Add(b, uint32(l0+8)+44))
	m.StepsLeft = a - 1
	B = Fn17078(m, d, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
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
	D = Fn26280(m, 8517867, o)
	b = m.M
	a = m.StepsLeft
	if D == 0 {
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
	r = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	if r != 0 {
		goto n
	}
	s = 2
o:
	m.StepsLeft = a - 1
	E = Fn17078(m, f, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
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
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto e
	}
	g = l1
	u = t
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn26280(m, 8517858, u)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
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
	x = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	if x != 0 {
		goto s
	}
	y = 4
t:
	m.StepsLeft = a - 1
	H = Fn17078(m, h, y)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
l:
	f = e
	goto m
n:
	s = r
	goto o
f:
	m.StepsLeft = a
	return 1
q:
	h = g
	goto r
s:
	y = x
	goto t
}
func Fn20170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, l, g, h, i, n, o, p, j, q, r, e, s, t int32
	var f int32
	d = 0
	k = m.G0
	c = k - 80
	m.G0 = c
	if l0 == d {
		f = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if l&1 != 0 {
		f = d
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if h == g {
		e = d
		goto b
	}
	i = c + 16
	if l1 != 0 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = a - 1
	q = Fn20162(m, l0, l1, l2, l3, i, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	e = q
b:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	t = s | 2
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(t)
	f = e
a:
	m.G0 = c + 80
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	n = Fn16250(m, h, i, c+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		e = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = p
	goto e
c:
	m.StepsLeft = a
	return 0
}
func Fn20172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, j, b, k, d, f, l, n, o, p, q, h, r, s, g int32
	var i, t, u int64
	e = 0
	j = m.G0
	b = j - 80
	m.G0 = b
	if l0 == e {
		g = e
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if k&1 != 0 {
		g = e
		goto a
	}
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8697347
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(f))) = i
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	t = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = u
	m.StepsLeft = c - 1
	n = Fn20165(m, l0, d)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto c
	}
	h = 0
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = r | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(s)
	g = h
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return g
b:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	p = Fn20166(m, l0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	h = p
	goto d
}
func Fn20175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, l, z, n, o, d, p, q, A, B, r, e, s, C int32
	var t, u, f, D, E, v, g, w, F, x, y, h, G, H, I, i int32
	j = 0
	if l0 == j {
		goto h
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	c = l1
	l = k
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn26280(m, 8769138, l)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto j
	}
	n = c + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		c = n
		l = o
		goto i
	}
c:
	d = 0
k:
	if d != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto d
	}
	e = l1
	s = r
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn26280(m, 8432515, s)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto o
	}
	t = e + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		e = t
		s = u
		goto n
	}
d:
	f = 0
p:
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	D = Fn17091(m, f, l0+284)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return i
j:
	d = c
	goto k
l:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+280))
	if p != 0 {
		goto q
	}
	q = 0
r:
	m.StepsLeft = a - 1
	A = Fn17093(m, d, q, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		i = j
		goto b
	}
	goto m
q:
	q = l0 + 24
	goto r
a:
	m.StepsLeft = a
	return 0
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto f
	}
	g = l1
	w = v
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn26280(m, 8701629, w)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto t
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto s
	}
f:
	h = 0
u:
	if h != 0 {
		goto v
	}
g:
	i = 1
	goto b
o:
	f = e
	goto p
t:
	h = g
	goto u
v:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	H = Fn17078(m, h, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		i = 0
		goto b
	}
	goto g
	goto g
}
func Fn20184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, l, n, o, f, p, q, g, d, r, h, s, t, u, v int32
	var i, w, j, c int32
	e = 0
	m.StepsLeft = a - 1
	k = Fn20160(m, l0, l1, 13006, l2, l4)
	b = m.M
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
	n = Fn20177(m, l0, l3, 0)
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
	f = 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	q = p&252 | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(q)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if g != 0 {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn16240(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = d
	if d != 0 {
		h = d
		goto c
	}
	i = 0
d:
	m.StepsLeft = a - 1
	Fn16241(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = j
	c = j
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	t = Fn16242(m, h, s, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		c = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	i = v
	goto d
}
func Fn20233(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, d, f, g, l, n, o, p, h, i, j, q, r, s, e int32
	c = 0
	k = m.G0
	d = k - 80
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if f == 0 {
		e = c
		goto a
	}
	g = d + 16
	m.StepsLeft = a - 1
	l = Fn16250(m, f, g, d+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+348))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h != i {
		goto c
	}
	j = 0
d:
	if j != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	r = Fn15957(m, 0, g, i, p, o, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = r
a:
	m.G0 = d + 80
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
c:
	j = h
	goto d
}
func Fn20237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, l, g, h, i, n, o, p, j, q, r, e, s, t int32
	var f int32
	d = 0
	k = m.G0
	c = k - 80
	m.G0 = c
	if l0 == d {
		f = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if l&1 != 0 {
		f = d
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if h == g {
		e = d
		goto b
	}
	i = c + 16
	if l1 != 0 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = a - 1
	q = Fn20229(m, l0, l1, l2, l3, i, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	e = q
b:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	t = s | 2
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(t)
	f = e
a:
	m.G0 = c + 80
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	n = Fn16250(m, h, i, c+12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 0 {
		e = d
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = p
	goto e
c:
	m.StepsLeft = a
	return 0
}
func Fn20251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, l, n, o, f, p, q, g, d, r, h, s, t, u, v int32
	var i, w, j, c int32
	e = 0
	m.StepsLeft = a - 1
	k = Fn20227(m, l0, l1, 13068, l2, l4)
	b = m.M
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
	n = Fn20244(m, l0, l3, 0)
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
	f = 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	q = p&252 | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(q)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if g != 0 {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn16240(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = d
	if d != 0 {
		h = d
		goto c
	}
	i = 0
d:
	m.StepsLeft = a - 1
	Fn16241(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = j
	c = j
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	t = Fn16242(m, h, s, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		c = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	i = v
	goto d
}
func Fn20298(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, e, j, f, g, k, l, h, n, o, p int32
	m.StepsLeft = a - 1
	c = Fn17008(m, 532, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	g = 0
c:
	m.StepsLeft = a
	return g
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
	Fn16184(m, 9104388, 0, 8411218)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 786691, h, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16050(m, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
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
b:
	base.MemoryCopy(m, c, l0, int32(532))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		goto e
	}
	f = 0
f:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	g = c
	goto c
e:
	e = *(*int32)(unsafe.Add(b, uint32(d)+80))
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = e + 1
	if base.B2i32(0 < e) == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = j
	goto f
}
func Fn20462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, e, i, j, k, f, l, n, o int32
	m.StepsLeft = a - 1
	c = Fn17008(m, 584, 9104388, 0)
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
	Fn18859(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn17011(m, f, 9104388, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17014(m, c+268, 32)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
g:
	m.StepsLeft = a - 1
	e = Fn17021(m, l2)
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
func Fn20511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, f, g, e, h, o, i, j, d, c, p, q, r, k, s, t int32
	var l, u, v int32
	if l0 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = n
e:
	if l1&2 == 0 {
		goto b
	}
	if base.B2i32(l2 == 0)|0 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	if g == 0 {
		goto c
	}
	e = l2
	h = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn26280(m, 8506532, h)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto g
	}
	i = e + 20
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		e = i
		h = j
		goto f
	}
c:
	d = 0
h:
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn17008(m, 16, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	k = Fn17024(m, q, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	if k != 0 {
		goto i
	}
	l = 0
	m.StepsLeft = a - 1
	Fn17011(m, l, 9104388, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	f = 0
	goto e
g:
	d = e
	goto h
a:
	m.StepsLeft = a
	return 0
i:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t
	m.StepsLeft = a
	return c
}
func Fn20523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, d, k, f, l, n, o, p, q, r, g, s, t, u int32
	var e, v, w, x, h int32
	_, _, _ = l, q, t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn18253(m, j, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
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
	l = Fn16187(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn15445(m, d, c+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn16188(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 0 <= o {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn15403(m, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
b:
	m.StepsLeft = a - 1
	t = Fn15222(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	w = Fn20524(m, l0, e, e, e, v, l3, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto d
}
func Fn20711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, c, j, e, f, g, h, k, l, n, o int32
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	e = l0 + d
	f = l0 + 32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if h != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn17226(m, l2, l1, l3, g, f, e, c+12, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = o
	m.G0 = c + 16
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a - 1
	Fn17227(m, l2, l1, l3, g, f, e, c+12, h)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn20813(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, f, d, k, g, l, n, o, p, q, h, e, r int32
	i = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	f = 85
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) <= uint32(d) {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+d))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(q)
	h = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + 1
	e = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	m.G0 = c + 16
	m.StepsLeft = b
	return r
b:
	m.StepsLeft = b - 1
	l = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, c+15, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 1 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = o
	goto c
d:
	m.StepsLeft = b
	return 0
}
func Fn20838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, l, h, n, d, i, j, o, p, k int32
	e = 6
	m.StepsLeft = a - 1
	c = Fn26287(m, l2)
	b = m.M
	a = m.StepsLeft
	f = c + e
	if -5 <= c {
		goto a
	}
	if f != 0 {
		k = e
		goto b
	}
	d = 0
c:
	if c != 0 {
		goto d
	}
e:
	i = 0
	j = d + c
	o = int32(*(*uint16)(unsafe.Add(b, _consts[228])))
	*(*uint16)(unsafe.Add(b, uint32(j)+4)) = uint16(o)
	p = *(*int32)(unsafe.Add(b, _consts[229]))
	*(*int32)(unsafe.Add(b, uint32(j))) = p
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	*(*int32)(unsafe.Add(b, uint32(l4))) = i
	k = i
b:
	m.StepsLeft = a
	return k
a:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	h = m.T0[l].(func(*base.Module, int32, int32) int32)(m, g, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	if h != 0 {
		d = h
		goto c
	}
	m.StepsLeft = a
	return 64
f:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, d, l2, c)
	goto e
}
func Fn20891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, g, h, p, q, d, c, e, i, j, k, l, n int32
	var r int64
	m.StepsLeft = a - 1
	f = Fn20883(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = a
		return 0
	}
	if f != 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(l1)+24))
		if g <= 0 {
		} else {
			h = *(*int32)(unsafe.Add(b, uint32(l1)+28))
			p = *(*int32)(unsafe.Add(b, uint32(l2)+4))
			q = *(*int32)(unsafe.Add(b, uint32(l2)+8))
			d = p
			c = h
			e = q
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				r = *(*int64)(unsafe.Add(b, uint32(c+16)))
				*(*int64)(unsafe.Add(b, uint32(d))) = r
				i = 2
				j = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
				if j&i != 0 {
					k = i
				} else {
					k = 1
				}
				if j&1 != 0 {
					l = 0
				} else {
					l = k
				}
				*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(l)
				n = c + 40
				if uint32(n) < uint32(h+g*40) {
					d = d + 8
					c = n
					e = e + 1
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = a
	return f
}
func Fn20939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, p, b, i, j, k, c, q, r, d, e, l, h, n, o int32
	_ = r
	g = *(*int32)(unsafe.Add(f, uint32(l0)+16))
	if g != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	p = *(*int32)(unsafe.Add(f, uint32(l0)+20))
	b = int32(uint32(g) >> 1)
	i = g
	j = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = p + b<<3
	c = *(*int32)(unsafe.Add(f, uint32(k)))
	if c == l1 {
		goto d
	}
	r = base.B2i32(uint32(l1) < uint32(c))
	if uint32(l1) < uint32(c) {
		goto e
	}
	d = b + 1
f:
	if uint32(l1) < uint32(c) {
		goto g
	}
	e = i
h:
	l = int32(uint32(d+e) >> 1)
	h = l1 - c + b
	if uint32(h) < uint32(d) {
		goto i
	}
	n = h
j:
	if uint32(e) <= uint32(h) {
		goto k
	}
	o = n
l:
	if uint32(d) < uint32(e) {
		b = o
		i = e
		j = d
		goto c
	}
	goto b
d:
	q = int32(*(*uint16)(unsafe.Add(f, uint32(k)+4)))
	m.StepsLeft = a
	return (q + 1) & 65535
e:
	d = j
	goto f
g:
	e = b
	goto h
i:
	n = l
	goto j
k:
	o = l
	goto l
}
func Fn21033(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, h, e, f, i, j, k, l int32
	var g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(b)+180))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if f != b+112 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	Fn20724(m, e, j)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), int32(184))
	m.StepsLeft = c - 1
	Fn20724(m, h, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto c
d:
	m.StepsLeft = c - 1
	Fn20724(m, e, f)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
		goto e
	}
a:
	m.StepsLeft = c
	return
}
func Fn21055(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	h := m.M
	var f, o, i, a, j, d, p, e, b, k, g, l, n int32
	_ = p
	f = *(*int32)(unsafe.Add(h, uint32(l0)+16))
	if f != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return 0
a:
	o = *(*int32)(unsafe.Add(h, uint32(l0)+20))
	i = 0
	a = int32(uint32(f) >> 1)
	j = f
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = *(*int32)(unsafe.Add(h, uint32(o+a<<4)))
	if d == l1 {
		goto d
	}
	p = base.B2i32(uint32(d) < uint32(l1))
	if uint32(d) < uint32(l1) {
		goto e
	}
	e = a
f:
	if uint32(d) < uint32(l1) {
		goto g
	}
	b = i
h:
	k = int32(uint32(e-b)>>1) + b
	g = l1 - d + a
	if uint32(g) < uint32(b) {
		goto i
	}
	l = g
j:
	if uint32(e) <= uint32(g) {
		goto k
	}
	n = l
l:
	if uint32(b) < uint32(e) {
		i = b
		a = n
		j = e
		goto c
	}
	goto b
d:
	m.StepsLeft = c
	return a + 1
e:
	e = j
	goto f
g:
	b = a + 1
	goto h
i:
	l = k
	goto j
k:
	n = k
	goto l
}
func Fn21067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, y, z, n, A, e, f, g, B, h, o, C, i, j, k, D int32
	var l, p, q, r int32
	var s, b, t, u, E, v, c, w, x, F int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1 != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+300))
		*(*int32)(unsafe.Add(a, uint32(l1))) = y
	} else {
	}
	if l2 != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l0)+304))
		*(*int32)(unsafe.Add(a, uint32(l2))) = z
	} else {
	}
	if d == 0 {
		n = 65536
		q = n
		r = n
	} else {
		A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
		e = A << 6
		f = *(*int32)(unsafe.Add(a, uint32(l0)+304))
		g = 0
		s = base.I64_extend_i32_s(f)
		B = base.B2i32(f < g)
		if f < g {
			b = 0 - s
		} else {
			b = s
		}
		if b == 0 {
			h = 2147483647
		} else {
			t = base.I64_extend_i32_s(e)
			if e < 0 {
				u = 0 - t
			} else {
				u = t
			}
			E = base.I64_div_u_s(u<<16+int64(uint64(b)>>1), b)
			h = base.I32_wrap_i64(E)
		}
		if base.B2i32(e < 0)^B != 0 {
			o = g - h
		} else {
			o = h
		}
		C = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
		i = C << 6
		j = *(*int32)(unsafe.Add(a, uint32(l0)+304))
		k = 0
		v = base.I64_extend_i32_s(j)
		D = base.B2i32(j < k)
		if j < k {
			c = 0 - v
		} else {
			c = v
		}
		if c == 0 {
			l = 2147483647
		} else {
			w = base.I64_extend_i32_s(i)
			if i < 0 {
				x = 0 - w
			} else {
				x = w
			}
			F = base.I64_div_u_s(x<<16+int64(uint64(c)>>1), c)
			l = base.I32_wrap_i64(F)
		}
		if base.B2i32(i < 0)^D != 0 {
			p = k - l
		} else {
			p = l
		}
		q = o
		r = p
	}
	if l3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
	} else {
	}
	if l4 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = r
	} else {
	}
	return 0
}
func Fn21077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g int64
	var h int32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int64)(unsafe.Add(a, _consts[230]))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	c = *(*int64)(unsafe.Add(a, _consts[231]))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
	d = *(*int64)(unsafe.Add(a, _consts[232]))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = d
	e = *(*int64)(unsafe.Add(a, _consts[233]))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = e
	f = *(*int64)(unsafe.Add(a, _consts[234]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = f
	g = *(*int64)(unsafe.Add(a, _consts[235]))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = g
	h = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
	return
}
func Fn21102(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, k, l, n, e, o, f, p, g, q, r, s, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto b
	}
c:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	h = s + 1
d:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
	i = 0
e:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 3
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(n) <= uint32(k+l) {
		goto f
	}
g:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if f == 0 {
		h = 1
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = 1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	r = q - g
	*(*uint16)(unsafe.Add(a, uint32(p+f<<(uint(g)%32)-2))) = uint16(r)
	goto c
f:
	m.StepsLeft = b - 1
	e = Fn20728(m, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	if e != 0 {
		i = e
		goto e
	}
	goto g
h:
	m.StepsLeft = b
	return 0
}
func Fn21124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, e, n, c, o, p, f, g, h, q, r, s, t int32
	var i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+58)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(l) < uint32(j+k+1) {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if o != 0 {
		goto c
	}
d:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	t = s + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(t)
	i = 0
e:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b - 1
	e = Fn20728(m, d, 1, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	if e != 0 {
		i = e
		goto e
	}
	goto b
f:
	m.StepsLeft = b
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	g = p + f<<3
	h = 10
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2 >> (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(g))) = l1 >> (uint(h) % 32)
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(r)
	goto d
}
func Fn21161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, u, v, w, e, x, p, y, f, g, c, z, A, h, q, r int32
	var i, j, k, d, s, l, n, t int32
	if 255 < uint32(l1) {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+604))
	u = *(*int32)(unsafe.Add(b, uint32(o)+24))
	v = int32(*(*uint16)(unsafe.Add(b, uint32(u+l1<<1))))
	w = *(*int32)(unsafe.Add(b, uint32(o)+20))
	m.StepsLeft = a - 1
	e = m.T0[w].(func(*base.Module, int32) int32)(m, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+584))
	if p == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+580))
	f = 0
	g = y
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	if c == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if z != A {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(h == 0)|base.B2i32(h != q) != 0 {
		l = h
		n = q
		goto c
	}
	r = 1
	i = c + r
	j = e + r
f:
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
	s = 1
	if d == k {
		i = i + s
		j = j + s
		goto f
	}
	l = d
	n = k
c:
	if l-n != 0 {
		goto b
	}
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a
	return 0
b:
	t = f + 1
	if p != t {
		f = t
		g = g + 4
		goto e
	}
	goto a
	goto a
}
func Fn21303(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, h, i, d, l, n, e, o, p, q, j, r, s, t, f int32
	var g, u int32
	k = m.G0
	b = k - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = b + 12
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = c - 1
	e = m.T0[n].(func(*base.Module, int32, int32) int32)(m, i, d)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = c - 1
	j = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, b+8)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
b:
	f = j
	g = b + 8
c:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	m.G0 = b + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
d:
	if j == 0 {
		f = e
		g = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(s) <= uint32(t) {
		f = e
		g = d
		goto c
	}
	goto b
	goto b
}
func Fn21392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	b := m.M
	var j, k, l, e, c, n, o, d, p, f, q, g, r, h, s, i int32
	if l1 != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l3)))
		k = *(*int32)(unsafe.Add(b, uint32(l3)+4))
		l = base.I32_div_s(l0, int32(-4))
		e = l1
		c = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			n = int32(*(*uint16)(unsafe.Add(b, uint32(c)+2)))
			if n != 0 {
				o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
				d = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					p = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
					f = j + k*l + int32(uint32(d+p)>>2)
					q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
					g = int32(uint32(o+8)>>4) + q
					r = g - int32(uint32(g)>>8)
					*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(r)
					h = d + 1
					s = int32(*(*uint16)(unsafe.Add(b, uint32(c)+2)))
					if uint32(h) < uint32(s) {
						d = h
						continue
					}
					break
					break
				}
			} else {
			}
			i = e - 1
			if i != 0 {
				e = i
				c = c + 6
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
func Fn21507(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, f, j, k, v, g, l, n, h, o, w, x, y, p, c int32
	var q, r, s, z, t, A, B, i, C, D, E, d int32
	e = 0
	u = m.G0
	f = u - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+552))
	v = *(*int32)(unsafe.Add(a, uint32(j)+96))
	g = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if g == e {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l == 0 {
		goto e
	}
	n = g + 20
	h = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.StepsLeft = b - 1
	y = Fn26280(m, x, 8550625)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto g
	}
	p = h + 4
	if uint32(p) < uint32(n+l<<2) {
		h = p
		goto f
	}
	c = 0
b:
	q = 0
	if base.B2i32(c == q)|base.B2i32(k == q) != 0 {
		d = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if s == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(t)+100))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	i = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, t+168, f+12)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if i != 0 {
		d = i
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	d = i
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
	c = o
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn21587(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var c, d, f, g, e, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w int64
	c = -1024
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = l0 + c
		f = 1024
		g = d + f
		p = *(*int64)(unsafe.Add(a, uint32(g)))
		e = l1 + c
		q = *(*int64)(unsafe.Add(a, uint32(e+f)))
		*(*int64)(unsafe.Add(a, uint32(g))) = p ^ q
		h = 1032
		i = d + h
		r = *(*int64)(unsafe.Add(a, uint32(i)))
		s = *(*int64)(unsafe.Add(a, uint32(e+h)))
		*(*int64)(unsafe.Add(a, uint32(i))) = r ^ s
		j = 1040
		k = d + j
		t = *(*int64)(unsafe.Add(a, uint32(k)))
		u = *(*int64)(unsafe.Add(a, uint32(e+j)))
		*(*int64)(unsafe.Add(a, uint32(k))) = t ^ u
		l = 1048
		n = d + l
		v = *(*int64)(unsafe.Add(a, uint32(n)))
		w = *(*int64)(unsafe.Add(a, uint32(e+l)))
		*(*int64)(unsafe.Add(a, uint32(n))) = v ^ w
		o = c + 32
		if o != 0 {
			c = o
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn21647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, g, c, h, e, i, j, k, l int32
	f = m.G0
	d = f - 16
	m.G0 = d
	g = m.G0
	c = g - 32
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	e = *(*int32)(unsafe.Add(b, _consts[189]))
	m.StepsLeft = a - 1
	Fn26241(m, e, 8948509, c+16)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if l1 == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn26241(m, e, 9060991, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	*(*int32)(unsafe.Add(b, uint32(d))) = l2
	k = *(*int32)(unsafe.Add(b, _consts[189]))
	m.StepsLeft = a - 1
	Fn26241(m, k, 9074924, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = a
	return
}
func Fn21799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, f, h, u, v, i, w, b, j, k, e, l, n, x, y, o int32
	var c, p, g, q, r, s, t int32
	d = l0 - l1
	if l1 < d {
		goto c
	}
	if d*3 <= l1 {
		b = d
		goto b
	}
	i = 1
	w = base.I32_div_s(d-i, int32(2))
	b = w + i
b:
	j = 1
	k = b + b<<(uint(j)%32) + 4
	e = l1 + j
	if 16 <= e {
		goto d
	}
	o = e
e:
	c = o
a:
	p = 1
	g = c >> (uint(p) % 32)
	if g < b {
		goto f
	}
	q = g
g:
	if g < l1 {
		goto h
	}
	r = 0
i:
	s = c<<(uint(p)%32) + r + 4
	if s < k {
		goto j
	}
	t = s
k:
	m.StepsLeft = a
	return b + t
c:
	f = 1
	h = d - f
	u = base.I32_div_s(h, l1)
	v = base.I32_div_s(h, u+f)
	b = v + f
	goto b
d:
	if uint32(e) <= 60 {
		goto l
	}
	if uint32(e) <= 120 {
		goto m
	}
	if uint32(e) <= 598 {
		goto n
	}
	l = 1
	n = int32(uint32(l1+2) >> (uint(l) % 32))
	m.StepsLeft = a - 1
	x = Fn21767(m, n, 0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	y = Fn21768(m, n, x)
	a = m.StepsLeft
	o = y << (uint(l) % 32)
	goto e
l:
	c = (l1 + 2) & 126
	goto a
m:
	c = (l1 + 4) & 252
	goto a
n:
	c = (l1 + 8) & 2040
	goto a
f:
	q = c
	goto g
h:
	r = q
	goto i
j:
	t = k
	goto k
}
func Fn21934(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, e, o, p, q, f, r, g, s, t, h, i, j int32
	var u, c int32
	_ = n
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < k {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[237]))
	if l == 2 {
		goto c
	}
	n = 75676128
	e = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[240])))
	if o == e {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, _consts[237]))
	if q == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[237]))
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
	j = *(*int32)(unsafe.Add(a, _consts[239]))
	if j == i {
		c = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	c = u
	goto a
c:
	h = *(*int32)(unsafe.Add(a, _consts[238]))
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
	Fn21927(m, 8673291, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[238])) = t
	*(*int32)(unsafe.Add(a, _consts[237])) = 2
	goto b
e:
	m.StepsLeft = b - 1
	Fn22550(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[240])) = uint8(p)
	goto f
d:
	goto h
g:
	f = 1
	*(*int32)(unsafe.Add(a, _consts[237])) = f
	g = f
	goto d
i:
	m.StepsLeft = b
	return 0
}
func Fn22190(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, k, e, l, n, o, p, q, r, s int32
	var t, u int32
	_, _, _, _ = n, p, r, t
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25434468
	c = *(*int32)(unsafe.Add(b, uint32(l0)+612))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+620))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+628))
	if e != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	n = Fn22908(m, l0+460)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn22908(m, l0+308)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn22908(m, l0+156)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 25433792
	m.StepsLeft = a - 1
	t = Fn22908(m, l0+4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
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
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn22782(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, e, j, f, k, l, g, n, o, p, q, r, c int32
	if 0 < l1 {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+56))
	m.StepsLeft = a - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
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
c:
	d = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+52))
	m.StepsLeft = a - 1
	e = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if uint32(d) < 2 {
		c = e
		goto a
	}
	if e != -1 {
		d = d - 1
		goto e
	}
	c = e
	goto a
b:
	m.StepsLeft = a
	return 0
d:
	f = l1 + 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+48))
	m.StepsLeft = a - 1
	g = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == 0 {
		c = g
		goto a
	}
	if g != -1 {
		f = f + 1
		goto f
	}
	c = g
	goto a
}
func Fn22278(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, j, f, k, l, n, o, p, e, q, r, s, g int32
	var t, u, v, w int32
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn22278(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	if q != 0 {
		c = e
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+8))
	s = *(*int32)(unsafe.Add(b, uint32(r)+8))
	m.StepsLeft = a - 1
	g = Fn22276(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	u = Fn22274(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
d:
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	f = Fn22276(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	m.StepsLeft = a - 1
	l = Fn22274(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn22409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, j, d, s, t, e, f, k, g, l, n, o, c, p, q, r int32
	var h int32
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i < d {
		goto b
	}
	q = 0
c:
	if q < j {
		goto d
	}
	r = i
e:
	h = r
a:
	m.StepsLeft = a
	return h
b:
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = j
	f = s
	k = d
	g = t
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 1
	if e == 0 {
		h = l
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	o = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if n < o {
		goto g
	}
	if o < n {
		h = l
		goto a
	}
	c = 1
	p = k - c
	if p != 0 {
		e = e - c
		f = f + c
		k = p
		g = g + c
		goto f
	}
	q = d
	goto c
g:
	m.StepsLeft = a
	return -1
d:
	r = -1
	goto e
}
func Fn22492(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, c, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	_ = u
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 <= f {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g <= f {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = l
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+76))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l1, r)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+60))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l1, w)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f <= h {
		c = d
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn22493(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	_ = w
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g <= j {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+60))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l1, t-1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, y, z, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+12)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+72))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l, n, o-1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	m.StepsLeft = b
	return
}
func Fn22544(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
func Fn22545(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, e, h, c, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
func Fn22602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	a := m.M
	var ai, g, aj, ak, al, am, h, j, N, k, q, O, f, r, s, t int32
	var u, an, v, w, l, x, y, z, A, B, ao, C, D, E, n, F int32
	var G, H, I, J, i, o, e, P, Q, K, R, L, ap, S, T, U int32
	var V, W, X, Y, c, Z, d, aq, aa, ar, ab, as, ac, at, p, au int32
	var ad, av, ae, aw, af, ax, ag, ah int32
	if 2 < l4 {
		goto a
	}
	if l0 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+62)))
	if aj != 1 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+66)))
	if ak == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < al {
		goto a
	}
	h = 25652252
i:
	j = 1
	N = l1 + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = l1 + 24
	O = 0
	f = *(*int32)(unsafe.Add(a, uint32(N)))
	if q == O {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto d
	}
	if uint32(f) < uint32(k) {
		goto j
	}
	G = h
	H = f
	I = j
	J = r
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	i = G
	o = H
	e = I
b:
	*(*int32)(unsafe.Add(a, uint32(N))) = o
	if 0 < e {
		goto k
	}
a:
	m.StepsLeft = b
	return
g:
	if l4 != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai != 105 {
		goto a
	}
	goto h
c:
	am = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < am {
		goto a
	}
	h = 25652254
	goto i
j:
	y = h
	z = j
	A = f
	B = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ao)
	C = z - 1
	D = B + 4
	E = 2
	n = A + E
	F = y + E
	if uint32(z) < uint32(E) {
		G = F
		H = n
		I = C
		J = D
		goto e
	}
	if uint32(n) < uint32(k) {
		y = F
		z = C
		A = n
		B = D
		goto l
	}
	G = F
	H = n
	I = C
	J = D
	goto e
d:
	if uint32(k) <= uint32(f) {
		goto m
	}
	s = h
	t = j
	u = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(an)
	v = t - 1
	w = 2
	l = u + w
	x = s + w
	if uint32(t) < uint32(w) {
		i = x
		o = l
		e = v
		goto b
	}
	if uint32(l) < uint32(k) {
		s = x
		t = v
		u = l
		goto n
	}
	i = x
	o = l
	e = v
	goto b
m:
	i = h
	o = f
	e = j
	goto b
k:
	if g == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+65)) = uint8(e)
	P = g + 116
	Q = e & 7
	if Q == 0 {
		goto o
	}
	K = i
	R = Q
	L = P
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ap)
	S = 2
	T = L + S
	U = K + S
	V = R - 1
	if V != 0 {
		K = U
		R = V
		L = T
		goto p
	}
	W = U
	X = T
	Y = e & -8
q:
	if uint32(e) < 8 {
		goto f
	}
	c = W
	Z = Y + 8
	d = X
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aq)
	aa = 2
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa))))
	*(*uint16)(unsafe.Add(a, uint32(d+aa))) = uint16(ar)
	ab = 4
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab))))
	*(*uint16)(unsafe.Add(a, uint32(d+ab))) = uint16(as)
	ac = 6
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac))))
	*(*uint16)(unsafe.Add(a, uint32(d+ac))) = uint16(at)
	p = 8
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+p))))
	*(*uint16)(unsafe.Add(a, uint32(d+p))) = uint16(au)
	ad = 10
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad))))
	*(*uint16)(unsafe.Add(a, uint32(d+ad))) = uint16(av)
	ae = 12
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae))))
	*(*uint16)(unsafe.Add(a, uint32(d+ae))) = uint16(aw)
	af = 14
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+af))))
	*(*uint16)(unsafe.Add(a, uint32(d+af))) = uint16(ax)
	ag = 16
	ah = Z - p
	if p < ah {
		c = c + ag
		Z = ah
		d = d + ag
		goto r
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	goto a
o:
	W = i
	X = P
	Y = e
	goto q
}
func Fn22693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, i, j, c, d, e, f, g, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= l1 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 65535
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	j = 65534
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(j)
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(c)
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if l1 == 1 {
		goto b
	}
	e = c
	f = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(e)
b:
	return
a:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = h
	f = i
	goto c
}
func Fn22722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var g, i, j, f, b, d, k, e, l, n, o, h int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(g)+36))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g)+29)))
	f = -1024
	b = l1
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		d = f + (i + j<<10)
		k = *(*int32)(unsafe.Add(a, uint32(d+1024)))
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(base.B2i32(e <= k))
		l = *(*int32)(unsafe.Add(a, uint32(d+1028)))
		*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(base.B2i32(e <= l))
		n = *(*int32)(unsafe.Add(a, uint32(d+1032)))
		*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(base.B2i32(e <= n))
		o = *(*int32)(unsafe.Add(a, uint32(d+1036)))
		*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(base.B2i32(e <= o))
		h = f + 16
		if h != 0 {
			f = h
			b = b + 4
			continue
		}
		break
		break
	}
	m.StepsLeft = c
	return
}
func Fn22932(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn22900(m, l0, i, h)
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
	Fn22933(m, l0, d)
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
	s = Fn23387(m, j, d)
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
func Fn22944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, e, r, f, c, g, s, t, u, d, h int32
	var v, w, x, i, j, y int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k|l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if n&1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Fn22936(m, l0, o, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if e == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if r <= 0 {
		goto a
	}
	f = e
	c = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	if c < g {
		d = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s <= c {
		d = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t+c<<2)))
	d = u
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if h != 0 {
		goto f
	}
d:
	m.StepsLeft = b - 1
	Fn22933(m, l0, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
g:
	i = c + 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i < y {
		f = j
		c = i
		goto e
	}
a:
	m.StepsLeft = b
	return l0
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	v = Fn23386(m, h, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		goto g
	}
	goto d
	goto d
}
func Fn22967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, d, g, e, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(f)
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 25677816
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g <= d {
		goto b
	}
c:
	m.StepsLeft = b
	return l0
b:
	m.StepsLeft = b - 1
	e = Fn21883(m, 20)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	i = Fn23394(m, e, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = i
	m.StepsLeft = b
	return l0
}
func Fn22983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, l, n, o, f, e, p, d, g, q, h, r, s, t, i int32
	var j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25386908
	m.StepsLeft = c - 1
	Fn22982(m, l0, l1, b+4, 0, l2)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		m.StepsLeft = c
		return
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < n {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		e = base.I32_extend16_s(f)
		if f&17 != 0 {
			d = 0
		} else {
			if e&2 != 0 {
				d = l1 + 6
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				d = p
			}
		}
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if e < 0 {
			h = q
		} else {
			h = e >> 5
		}
		m.StepsLeft = c - 1
		r = Fn22152(m, d+g<<1, h-g)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(b))) = (r - d) >> 1
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
		if i < 0 {
			j = t
		} else {
			j = i >> 5
		}
		if s == j {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		}
	}
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn23017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25677816
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(b)
	if b&2 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	if b < 0 {
		goto c
	}
d:
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
a:
	return
b:
	if l0 == l1 {
		goto a
	}
	c = b >> 5 << 1
	if c == 0 {
		goto a
	}
	d = 6
	base.MemoryCopy(m, l0+d, l1+d, c)
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	goto d
}
func Fn23043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var p, e, f, q, g, a, h, i, b, j, k, l, n, c, o int32
	p = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	e = int32(*(*uint16)(unsafe.Add(d, uint32(l0)+4)))
	if e&2 != 0 {
		f = l0 + 6
	} else {
		f = p
	}
	q = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	g = base.I32_extend16_s(e)
	if g < 0 {
		a = q
	} else {
		a = g >> 5
	}
	if l1 < a {
		h = l1
	} else {
		h = a
	}
	i = 0
	if i <= l1 {
		b = h
	} else {
		b = i
	}
	j = f + b<<1
	if l3 == j {
	} else {
		k = a - b
		if l2 < k {
			l = l2
		} else {
			l = k
		}
		n = 0
		if n <= l2 {
			c = l
		} else {
			c = n
		}
		if c <= 0 {
		} else {
			o = c << 1
			if o == 0 {
			} else {
				base.MemoryCopy(m, l3, j, o)
			}
		}
	}
	return
}
func Fn23089(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, c int32
	d = *(*int32)(unsafe.Add(a, _consts[241]))
	m.StepsLeft = b - 1
	Fn22768(m, d)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[241])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[242]))
	m.StepsLeft = b - 1
	Fn21885(m, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[242])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[243]))
	m.StepsLeft = b - 1
	Fn21885(m, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[243])) = 0
	j = *(*int32)(unsafe.Add(a, _consts[244]))
	m.StepsLeft = b - 1
	Fn21885(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		c = 0
		*(*int32)(unsafe.Add(a, _consts[245])) = c
		*(*int32)(unsafe.Add(a, _consts[244])) = c
		*(*int32)(unsafe.Add(a, _consts[246])) = c
		*(*int32)(unsafe.Add(a, _consts[247])) = c
		*(*int32)(unsafe.Add(a, _consts[248])) = c
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn23230(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, d, n, h, o, c, p, q, r, i, s, j, k, t, u int32
	var e, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto b
	}
	l = f
c:
	m.StepsLeft = b
	return l
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto d
	}
	c = g
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&1 != 0 {
		goto f
	}
g:
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if j < i {
		goto h
	}
	k = j >> 5
i:
	m.StepsLeft = b - 1
	Fn23057(m, c, i, k, p)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = u
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	l = e
	goto c
d:
	m.StepsLeft = b - 1
	d = Fn21883(m, 64)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25677816
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	c = d
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
	e = h
	goto j
f:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(r)
	goto g
h:
	k = s
	goto i
}
func Fn23247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, e, h, i, j, f int32
	var d int64
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	m.StepsLeft = c - 1
	e = Fn23246(m, l0, l1, l3, l4, l5, b+4, 0, l6, l7, l8)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	i = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < i {
	} else {
		if l4 < e {
			*(*int32)(unsafe.Add(a, uint32(l8))) = 15
		} else {
			if l7 == 0 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l8)))
				if 0 < j {
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(l7)+20))
					if f <= 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(l8))) = f
					}
				}
			}
		}
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return e
}
func Fn23274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, o, z, e, p, d, f, t, u, q, g, A, v, r, w, B int32
	var h, x, i, c, C, D, E, j, s, k, F, y, l int32
	n = l1
	o = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(b, uint32(e)+14)) = uint16(n)
	if l2 <= o {
		l = o
		goto c
	}
	if n&63488 == 55296 {
		goto f
	}
	k = l2 << 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint16)(unsafe.Add(b, uint32(k+(l0-2)))))
	if n != F {
		goto h
	}
	l = l0 + k - 2
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return l
f:
	if e+14 == 0 {
		goto i
	}
	if base.B2i32(l0 == 0)|base.B2i32(l2 < -1) != 0 {
		goto a
	}
	p = 0
	d = int32(*(*uint16)(unsafe.Add(b, uint32(e+14))))
	if p|base.B2i32(d&-2048 == 55296) == p {
		goto j
	}
	if l2 < 0 {
		goto k
	}
	h = l2
l:
	if base.B2i32(h == p)|base.B2i32(h < 1) != 0 {
		goto a
	}
	x = l0 + h<<1
	i = x
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = i - 2
	C = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if C != d {
		goto d
	}
	if base.B2i32(l0 == c)|base.B2i32(d&64512 != 56320) == 0 {
		goto n
	}
o:
	if base.B2i32(i == x)|base.B2i32(d&64512 != 55296) != 0 {
		j = c
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if E&64512 != 56320 {
		j = c
		goto b
	}
d:
	if c != l0+0 {
		i = c
		goto m
	}
a:
	s = 0
e:
	l = s
	goto c
i:
	s = l0
	goto e
b:
	s = j
	goto e
p:
	j = l0 + g - 2
	goto b
j:
	if l2 < 0 {
		goto q
	}
	if l2 == 0 {
		goto a
	}
	g = l2 << 1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint16)(unsafe.Add(b, uint32(l0-2+g))))
	if A == d {
		goto p
	}
	v = g - 2
	if v != 0 {
		g = v
		goto r
	}
	goto a
q:
	f = l0
	t = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if u == d {
		goto t
	}
	q = t
u:
	if u != 0 {
		f = f + 2
		t = q
		goto s
	}
	j = q
	goto b
t:
	q = f
	goto u
k:
	r = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = r + 2
	B = int32(*(*uint16)(unsafe.Add(b, uint32(l0+r))))
	if B != 0 {
		r = w
		goto v
	}
	h = (w - 2) >> 1
	goto l
n:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(c-2))))
	if D&64512 == 55296 {
		goto d
	}
	goto o
h:
	y = k - 2
	if y != 0 {
		k = y
		goto g
	}
	l = o
	goto c
}
func Fn23420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, f, l, n, o, p, d, g, q, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < i {
		c = e
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0+132)))
		k = *(*int32)(unsafe.Add(a, uint32(l0+204)))
		if j <= k {
			f = 19
		} else {
			f = 1
		}
		if f == 19 {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+204))
			if l <= 0 {
				c = 1970
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
				c = n
			}
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			p = *(*int32)(unsafe.Add(a, uint32(l0)+132))
			if p <= 0 {
				d = 2513
			} else {
				d = o
			}
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
			g = d + -543
			*(*int32)(unsafe.Add(a, uint32(b+12))) = g
			if 1^base.B2i32(g < d) != 0 {
				*(*int32)(unsafe.Add(a, uint32(l1))) = 1
				c = e
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(b)+12))
				c = q
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn23456(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < c {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if d == 0 {
		goto d
	}
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+128))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < s {
		goto a
	}
	t = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(t)
a:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+124))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < h {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if i == 0 {
		goto f
	}
c:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(k)
g:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(l)
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(n)
	goto e
b:
	m.StepsLeft = b
	return
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if j != 0 {
		goto g
	}
	goto c
	goto c
}
func Fn23532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, e, l, n, o, p, f, q, r, g, s, t int32
	var d int32
	var u int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(i)+228))
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, c, l0, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	l = *(*int32)(unsafe.Add(b, uint32(l3)))
	if e < l {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+156))
	m.StepsLeft = a - 1
	u = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, l2, 1, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f < q {
		d = f
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = base.I32_wrap_i64(u)
	m.StepsLeft = a - 1
	s = Fn23533(m, r, base.F64_convert_i32_s(g-2440562), 1, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s - g + 2440587
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
}
func Fn23578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, c, i, j, e, k, l, n, o, p, f, q, g, r, s int32
	var b int32
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < h {
		b = d
		goto a
	}
	c = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+204)))
	if i <= j {
		goto c
	}
	e = c
d:
	if e == 19 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if n <= 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch o {
	case 0:
		goto f
	case 1:
		goto b
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
a:
	return b
c:
	e = 19
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if k <= 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if r <= 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	return s
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if f < q {
		goto g
	}
	g = f
h:
	return g
g:
	g = 1 - p
	goto h
}
func Fn23613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, f, j, c, k, l, n, o, g, d, p, q, r, s, h int32
	var t int64
	_, _ = i, j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57565060
	if l0 != l1 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57559952
	if l0 != l1 {
		goto c
	}
d:
	m.StepsLeft = b
	return l0
a:
	e = 161
	m.StepsLeft = b - 1
	i = Fn26281(m, l0+e, l1+e)
	a = m.M
	b = m.StepsLeft
	f = 4
	m.StepsLeft = b - 1
	j = Fn26281(m, l0+f, l1+f)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if c != 0 {
		goto e
	}
	g = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if d != 0 {
		goto g
	}
	h = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = h
	t = *(*int64)(unsafe.Add(a, uint32(l1)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = t
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		g = n
		goto f
	}
i:
	m.StepsLeft = b
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	h = r
	goto h
}
func Fn23671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, o, e, p, q, f, g, h, i, j, k, l, n int32
	_ = o
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = base.B2i32(c < d)
	if c < d {
		goto c
	}
	e = d
d:
	if e <= 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = q
	g = p
	h = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	j = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if uint32(i) < uint32(j) {
		n = -1
		goto b
	}
	if uint32(i) <= uint32(j) {
		goto f
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return n
a:
	if c < d {
		goto g
	}
	n = base.B2i32(d < c)
	goto b
c:
	e = c
	goto d
f:
	k = 2
	l = h - 1
	if l == 0 {
		goto a
	}
	f = f + k
	g = g + k
	h = l
	goto e
g:
	m.StepsLeft = a
	return -1
}
func Fn23691(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, p, j, q, k, e, r, f, l, s, n, t, u int32
	var o, v, g int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if i&1 != 0 {
		p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		m.StepsLeft = b
		return p & 1
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if j&1 != 0 {
		g = h
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)+8))
		k = base.I32_extend16_s(i)
		if k < 0 {
			e = q
		} else {
			e = k >> 5
		}
		r = *(*int32)(unsafe.Add(a, uint32(c)+8))
		f = base.I32_extend16_s(j)
		if f < 0 {
			l = r
		} else {
			l = f >> 5
		}
		if e != l {
			g = h
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(c)+16))
			if f&2 != 0 {
				n = c + 6
			} else {
				n = s
			}
			t = *(*int32)(unsafe.Add(a, uint32(d)+16))
			u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
			if u&2 != 0 {
				o = d + 6
			} else {
				o = t
			}
			m.StepsLeft = b - 1
			v = Fn26274(m, o, n, e<<1)
			a = m.M
			b = m.StepsLeft
			g = base.B2i32(base.B2i32(v == 0) != 0)
		}
	}
	m.StepsLeft = b
	return g
}
func Fn23710(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, i, j, f, e, k, l, n, g, o, p, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57561716
	c = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+1160))
	*(*int32)(unsafe.Add(a, uint32(c)+1160)) = 0
	if d != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	e = *(*int32)(unsafe.Add(a, uint32(f)+1164))
	*(*int32)(unsafe.Add(a, uint32(f)+1164)) = 0
	if e != 0 {
		goto f
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn23698(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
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
	goto c
	goto c
}
func Fn23711(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, h, i, j, f, e, k, l, n, g, o, p, q, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57561716
	c = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+1160))
	*(*int32)(unsafe.Add(a, uint32(c)+1160)) = 0
	if d != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	e = *(*int32)(unsafe.Add(a, uint32(f)+1164))
	*(*int32)(unsafe.Add(a, uint32(f)+1164)) = 0
	if e != 0 {
		goto f
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn23698(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn23075(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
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
	goto c
	goto c
}
func Fn23830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, k, f, l, n, g, o, p, h, q, r, d, i, s int32
	var c int32
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < k {
		c = e
	} else {
		f = 1
		l = *(*int32)(unsafe.Add(a, uint32(l0+132)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+204)))
		if l <= n {
			g = 19
		} else {
			g = f
		}
		if g == 19 {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
			if o <= 0 {
				c = f
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+84))
				c = p
			}
		} else {
			h = 0
			q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			r = *(*int32)(unsafe.Add(a, uint32(l0)+132))
			if r <= h {
				d = 5501
			} else {
				d = q
			}
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
			i = d + -5500
			*(*int32)(unsafe.Add(a, uint32(b+12))) = i
			if 1^base.B2i32(i < d) != 0 {
				*(*int32)(unsafe.Add(a, uint32(l1))) = 1
				c = h
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(b)+12))
				c = s
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn23858(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, w, x, y, z, c, l, A, B, h, e, n, C, d, i int32
	var o, D, f, E, F, G int32
	var p, q, r, s, t, u, j, k int64
	var H float64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	y = Fn24220(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	H = Fn24204(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = H
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h = A + B
	e = l + h - 1
	if 0 <= e {
		goto h
	}
	j = p
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if E&1 != 0 {
		goto j
	}
	k = j
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	if uint64(k+2147483648) <= 4294967295 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 5
	m.StepsLeft = b
	return
h:
	n = 2
	q = *(*int64)(unsafe.Add(a, uint32(c)+48))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	d = e - h
	i = e<<(uint(n)%32) - h<<(uint(n)%32)
	r = p
	s = base.I64_extend_i32_u(e) + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C&1 != 0 {
		goto n
	}
	if 15 < uint32(d) {
		f = 0
		goto a
	}
	f = base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(i))%64))) & 15
a:
	t = base.I64_extend8_s(base.I64_extend_i32_u(f)) + r*10
	u = s - 1
	if 0 < u {
		d = d - 1
		i = i - 4
		r = t
		s = u
		goto m
	}
	j = t
	goto i
n:
	o = 0
	if base.B2i32(d < o)|base.B2i32(l <= d) != 0 {
		f = o
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(q)))))
	f = D
	goto a
j:
	k = 0 - j
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	m.StepsLeft = b
	return
}
func Fn23906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, i, c, d, j, e, k, l, n, b, f, o, p, q, h, r int32
	var s int32
	g = 0
	if l1 == g {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if 0 < i {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			d = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if d <= 0 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(c)+16))
				e = d - 1
				k = *(*int32)(unsafe.Add(a, uint32(j+e<<2)))
				if e < 0 {
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(c)+4))
					if l <= e {
					} else {
						n = *(*int32)(unsafe.Add(a, uint32(c)+16))
						*(*int32)(unsafe.Add(a, uint32(n+e<<2))) = k + l1
					}
				}
				b = d - 2
				f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				if d == 1 {
					h = g
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(f)+4))
					if o <= b {
						h = g
					} else {
						p = *(*int32)(unsafe.Add(a, uint32(f)+16))
						q = *(*int32)(unsafe.Add(a, uint32(p+b<<2)))
						h = q
					}
				}
				if b < 0 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(f)+4))
					if r <= b {
					} else {
						s = *(*int32)(unsafe.Add(a, uint32(f)+16))
						*(*int32)(unsafe.Add(a, uint32(s+b<<2))) = l1 + h
					}
				}
			}
		}
	}
	return
}
func Fn23911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, d, k, l, n, o int32
	var e int64
	m.StepsLeft = a - 1
	f = Fn25378(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn21983(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn23437(m, l0, f, h, l4)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+644)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(c)+640)) = 1582
	e = -4420782155791597568
	*(*int64)(unsafe.Add(b, uint32(c)+632)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+624)) = 2299161
	*(*int64)(unsafe.Add(b, uint32(c)+616)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = 57565540
	m.StepsLeft = a - 1
	Fn23457(m, c, 0, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23457(m, c, 1, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23457(m, c, 2, l2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23457(m, c, 5, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return c
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn24037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, n, b, o, p, q, g, r, h, i, s, t, u, e, j, k int32
	var v, l, w, x, y, d int32
	f = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < o {
		d = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+224))
	m.StepsLeft = c - 1
	g = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	i = *(*int32)(unsafe.Add(a, _consts[249]))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s <= h {
		goto d
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < v {
		d = f
		goto a
	}
	l = 1
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != w {
		d = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l2 != x-1 {
		d = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = y
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
c:
	m.StepsLeft = c
	return 0
d:
	if 0 <= g {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(u+g<<2)))
	j = 255
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e & j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(e)>>8) & j
	if e == -2147483391 {
		goto h
	}
	k = e >> 16
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g < t {
		goto g
	}
	goto f
h:
	k = -1
	goto i
}
func Fn24090(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, l, g, h, d, i, n, j, o, p, e, k, q, r, s int32
	var t int32
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57572596
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
c:
	m.StepsLeft = a - 1
	Fn21835(m, c+52)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 0 < g {
		goto e
	}
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if q != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn23075(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	h = g
	d = f
	i = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = *(*int32)(unsafe.Add(b, uint32(n+d)))
	if j != 0 {
		goto i
	}
	e = h
j:
	k = i + 1
	if k < e {
		h = e
		d = d + 4
		i = k
		goto h
	}
	goto f
i:
	m.StepsLeft = a - 1
	Fn23075(m, j)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = p
	goto j
g:
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn21885(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24091(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, l, g, h, d, i, n, j, o, p, e, k, q, r, s int32
	var t, u int32
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57572596
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn23075(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn21835(m, c+52)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 0 < g {
		goto e
	}
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if q != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn23075(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	h = g
	d = f
	i = f
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = *(*int32)(unsafe.Add(b, uint32(n+d)))
	if j != 0 {
		goto i
	}
	e = h
j:
	k = i + 1
	if k < e {
		h = e
		d = d + 4
		i = k
		goto h
	}
	goto f
i:
	m.StepsLeft = a - 1
	Fn23075(m, j)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = p
	goto j
g:
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn21885(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, i, j, d, k int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g != 4 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < h {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25677868
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	m.StepsLeft = c - 1
	Fn24125(m, l0, d, d, j, d, i, b, l3, l4)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return l2
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto a
c:
	m.StepsLeft = c
	return 0
}
func Fn24196(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, c, j, k, l int32
	var d, e int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f == 1 {
		goto b
	}
c:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(c)
	if 9223372036854775809 <= uint64(l1) {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	e = l1
f:
	m.StepsLeft = b - 1
	Fn24191(m, l0, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24189(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn21885(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(i)
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	e = 0 - l1
	goto f
}
func Fn24221(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, d, i, f, g, j, k, l int32
	var n int64
	e = l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if h != 1 {
		n = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = base.I64_extend_i32_s(e) | n&-16
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c <= 0 {
		goto a
	}
b:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(e)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn21883(m, 2)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto d
	}
e:
	g = 1 - c
	if g != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn21885(m, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
		goto b
	}
c:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, d, f, c)
	goto e
f:
	base.MemoryFill(m, c+d, int32(0), g)
	goto g
}
func Fn24244(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d int64
	var e, h, f, b, i, j, g, k int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25647584
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57578212
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h <= e {
		goto a
	}
b:
	m.StepsLeft = c
	return l0
a:
	f = l0 + 8
	m.StepsLeft = c - 1
	b = Fn21883(m, 56)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto b
c:
	m.StepsLeft = c
	return 0
d:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	m.StepsLeft = c
	return l0
}
func Fn24307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, c, f, g, h, i, j int32
	var k int64
	b = l2
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if d == 1 {
		goto b
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(b < c)|base.B2i32(999 < uint32(b)) == 0 {
		goto c
	}
	if b == -1 {
		goto d
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 65810
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	return
a:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(c)
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	return
c:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(b)
	goto a
d:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	h = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(h)
	goto a
}
func Fn24313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57579668
	m.StepsLeft = a - 1
	Fn23005(m, l1)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23005(m, l1 - -64)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23005(m, l1+128)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23005(m, l1+192)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23005(m, l1+256)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23005(m, l1+320)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23005(m, l1+384)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23005(m, l1+448)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23005(m, l1+512)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23005(m, l1+576)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23005(m, l1+640)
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
func Fn24332(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, j, k, c, f, g, e, l, n, o int32
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 57579464
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57579440
	d = *(*int32)(unsafe.Add(b, uint32(l0)+432))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn24238(m, l0+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return l0
c:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	f = c - 4
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn23075(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	e = g<<6 + c + -64
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn23022(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != l {
		e = e + -64
		goto h
	}
	goto b
	goto b
}
func Fn24333(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, j, k, c, f, g, e, l, n, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 57579464
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57579440
	d = *(*int32)(unsafe.Add(b, uint32(l0)+432))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn24238(m, l0+24)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn23075(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+4))
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	f = c - 4
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn23075(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	e = g<<6 + c + -64
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	l = Fn23022(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != l {
		e = e + -64
		goto h
	}
	goto b
	goto b
}
func Fn24334(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, i, j, k, l, c, g, h, e, n, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57579464
	f = l0 - 4
	*(*int32)(unsafe.Add(b, uint32(f))) = 57579440
	d = *(*int32)(unsafe.Add(b, uint32(l0)+428))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn24238(m, l0+20)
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
	m.StepsLeft = a
	return f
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
	return 0
e:
	g = c - 4
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	Fn23075(m, g)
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
	n = Fn23022(m, e)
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
func Fn24345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn23664(m, i, d, 4, c+28)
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
	q = Fn23594(m, l0)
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
	g = Fn23592(m, l0, l1+12)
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
	n = Fn23591(m, l0, c+12, l3)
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
func Fn24383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, i, j, e, k, l, n, o, f, p, q int32
	_ = n
	g = m.G0
	c = g + -64
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn23878(m, l1, l2, l0+4, l4)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+268)))
	if i == 1 {
		goto b
	}
	f = d
c:
	m.StepsLeft = a - 1
	p = Fn23878(m, l1, l3+f, l0+136, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = c - -64
		m.StepsLeft = a
		return p + f
	}
a:
	m.StepsLeft = a
	return 0
b:
	j = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(j)
	*(*int32)(unsafe.Add(b, uint32(c))) = 25677816
	e = 0
	m.StepsLeft = a - 1
	k = Fn23877(m, l1, l2+d, l3+d, c, e, e, e, l4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn23022(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = k + d
	goto c
}
func Fn24426(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, f, k, d, e int32
	_ = h
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 57581336
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 57581292
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57581240
	m.StepsLeft = b - 1
	h = Fn23594(m, l0+44)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = b
		return 0
	}
	c = l0 - -64
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(f)
	d = 25677816
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = d
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+268)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+188)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+124)) = uint16(e)
	m.StepsLeft = b
	return l0
}
func Fn24464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, c, i, j, d, k, l, n int32
	_ = l
	e = 1536
	if l2&e == e {
		c = 384
	} else {
		if l2&1024 != 0 {
			c = 224
		} else {
			f = 768
			if l2&f == f {
				c = 368
			} else {
				if l2&512 != 0 {
					g = 376
				} else {
					g = 216
				}
				if l2&256 != 0 {
					h = 208
				} else {
					h = g
				}
				c = h
			}
		}
	}
	i = c + l1
	j = *(*int32)(unsafe.Add(b, uint32(i)+4))
	d = *(*int32)(unsafe.Add(b, uint32(i)))
	if j == d {
		k = 2
		*(*uint16)(unsafe.Add(b, uint32(l0)+4)) = uint16(k)
		*(*int32)(unsafe.Add(b, uint32(l0))) = 25677816
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a - 1
	l = Fn23020(m, l0, l1+4, d, j-d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn24515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, S, al, T, am, c, an, U, d, e, V, W, X, z, A, l int32
	var n, B, Y, C, D, o, p, E, Z, q, F, r, s, G, aa, H int32
	var ab, f, h, g, k, ao, I, t, u, J, ac, K, ad, ae, L, v int32
	var N, w, af, ag, ah, O, P, x, ai, Q, aj, ak, R, i, j int32
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if l0 == l1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = 0
	if base.B2i32(al == T)|base.B2i32(T < S) != 0 {
		goto c
	}
	am = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	m.StepsLeft = b - 1
	c = Fn21883(m, am+1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c == 0 {
		goto g
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(U)
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = U + 1
	if (c^d)&3 != 0 {
		goto h
	}
	V = 0
	W = base.B2i32(e != V)
	if d&3 == V {
		goto i
	}
	if e == 0 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(X)
	if X == 0 {
		goto k
	}
	z = 1
	A = c + z
	l = e - z
	n = 0
	B = d + z
	if base.B2i32(B&3 == n)|base.B2i32(l == n) == n {
		goto l
	}
	f = l
	h = B
	g = A
	k = base.B2i32(l != n)
b:
	if k == 0 {
		R = g
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ao == 0 {
		goto m
	}
	if uint32(f) < 4 {
		v = f
		N = h
		w = g
		goto e
	}
	I = f
	t = h
	u = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	ac = -2139062144
	if (16843008-J|J)&ac != ac {
		af = I
		ag = t
		ah = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	K = 4
	ad = u + K
	ae = t + K
	L = I - K
	if 3 < uint32(L) {
		I = L
		t = ae
		u = ad
		goto n
	}
	v = L
	N = ae
	w = ad
e:
	if v == 0 {
		R = w
		goto d
	}
	af = v
	ag = N
	ah = w
o:
	O = af
	P = ag
	x = ah
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ai)
	if ai == 0 {
		goto q
	}
	Q = 1
	aj = x + Q
	ak = O - Q
	if ak != 0 {
		O = ak
		P = P + Q
		x = aj
		goto p
	}
	R = aj
d:
	i = 0
	j = R
a:
	if i != 0 {
		goto r
	}
c:
	m.StepsLeft = b
	return l0
f:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	m.StepsLeft = b
	return l0
h:
	v = e
	N = d
	w = c
	goto e
i:
	f = e
	h = d
	g = c
	k = W
	goto b
j:
	f = e
	h = d
	g = c
	k = W
	goto b
k:
	i = e
	j = c
	goto a
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Y)
	if Y == 0 {
		i = l
		j = A
		goto a
	}
	C = 2
	D = c + C
	o = e - C
	p = 0
	E = d + C
	if base.B2i32(E&3 == p)|base.B2i32(o == p) != p {
		f = o
		h = E
		g = D
		k = base.B2i32(o != p)
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(Z)
	if Z == 0 {
		i = o
		j = D
		goto a
	}
	q = 3
	F = c + q
	r = e - q
	s = 0
	G = d + q
	if base.B2i32(G&q == s)|base.B2i32(r == s) != s {
		f = r
		h = G
		g = F
		k = base.B2i32(r != s)
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aa)
	if aa == 0 {
		i = r
		j = F
		goto a
	}
	H = 4
	ab = e - H
	f = ab
	h = d + H
	g = c + H
	k = base.B2i32(ab != 0)
	goto b
m:
	i = f
	j = g
	goto a
q:
	i = O
	j = x
	goto a
r:
	base.MemoryFill(m, j, int32(0), i)
	goto c
}
func Fn24775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, f, j, k, l, n, o, p, q, r, g, s, h, e, t int32
	var u, v, w, c int32
	var x, y int64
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
	if e != 0 {
		goto b
	}
	if h != 0 {
		c = d
		goto a
	}
c:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	c = base.B2i32(x == y)
a:
	m.StepsLeft = b
	return c
b:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto c
	}
	c = d
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn24780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, h, i, j, k, f, l, n, o, p, q, d int32
	var r, s float64
	_ = j
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	j = Fn24868(m, e, l1, l2, 0, l4, l6, l7, l8)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 1
	l = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if l == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	r = Fn23848(m, l8, c+12)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+44))
	m.StepsLeft = a - 1
	s = m.T0[p].(func(*base.Module, int32, float64, float64) float64)(m, l0, r, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn23850(m, l8, s)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	h = Fn24772(m, l0, l1, l2, l3, l4, l5, l6, l7, l8)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		d = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn24785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, f, j, k, l, n, o, p, q, r, g, s, h, e, t int32
	var u, v, w, x, y, c int32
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
	if e != 0 {
		goto b
	}
	if h != 0 {
		c = d
		goto a
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	c = base.B2i32(x == y)
a:
	m.StepsLeft = b
	return c
b:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto c
	}
	c = d
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn24790(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, f, j, k, l, n, o, p, q, r, g, s, h, e, t int32
	var u, v, w, c int32
	var x, y float64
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
	if e != 0 {
		goto b
	}
	if h != 0 {
		c = d
		goto a
	}
c:
	x = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	y = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	c = base.F64_eq(x, y)
a:
	m.StepsLeft = b
	return c
b:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto c
	}
	c = d
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn24798(m *base.Module, l0 int32, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, c, j, k, l, n, g, d, o, p, q, r, e, s, h int32
	var t, u, v, w int32
	var x, y int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+56))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		goto b
	}
	e = 1
d:
	if e != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(s)+88))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+136))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v != 1 {
		goto e
	}
a:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b
	return base.F64_floor(base.F64_div(l1, base.F64_convert_i64_s(x)))
e:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b
	return base.F64_div(l1, base.F64_convert_i64_s(y))
b:
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if d == g {
		e = g
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+56))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		e = q
		goto d
	}
c:
	m.StepsLeft = b
	return float64(0)
}
func Fn24861(m *base.Module, l0 int32) {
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
	t = Fn23022(m, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, c)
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
func Fn24889(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	b := m.M
	var C, c, i, D, p, q, E, j, k, F, l, r, d, s, t, u int32
	var e, a, G, v, H, I, J, h, w, x, y, n, z, g, A, o int32
	var K int32
	var B int64
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = C
	i = 0
e:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if p < 0 {
		goto f
	}
	q = p >> 5
g:
	if q <= c {
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if j < 0 {
		goto h
	}
	k = j >> 5
i:
	if uint32(k) <= uint32(c) {
		e = 65535
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if j&2 != 0 {
		goto j
	}
	l = F
k:
	r = l + c<<1
	d = int32(*(*uint16)(unsafe.Add(b, uint32(r))))
	if d&63488 != 55296 {
		e = d
		goto a
	}
	if d&1024 == 0 {
		goto l
	}
	if c <= 0 {
		e = d
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(r-2))))
	if u&64512 != 55296 {
		e = d
		goto a
	}
	e = d + u<<10 - 56613888
a:
	a = e
m:
	if uint32(a) <= 55295 {
		goto n
	}
	if uint32(a) <= 65535 {
		goto o
	}
	if 1114111 < uint32(a) {
		h = 4876
		goto c
	}
	I = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[250]))))
	J = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+I<<1)+uint32(_consts[251]))))
	h = a&31 + J<<2
c:
	w = 1
	x = int32(*(*uint16)(unsafe.Add(b, uint32(h<<(uint(w)%32))+uint32(_consts[251]))))
	y = int32(uint32(x)>>6) - w
	if 704 <= uint32(x) {
		goto p
	}
	n = y
q:
	if n&128 == 0 {
		g = y
		goto b
	}
	if uint32(a-97) <= 25 {
		goto r
	}
	if uint32(a-65) <= 25 {
		goto s
	}
	if uint32(a-65345) <= 25 {
		goto t
	}
	if uint32(a-65313) < 26 {
		goto u
	}
	z = n
v:
	g = z
b:
	A = base.I32_extend8_s(g)
	if 10 <= A {
		goto w
	}
	o = A
x:
	if o < 0 {
		goto d
	}
	B = base.I64_extend_i32_u(o) + base.I64_extend_i32_s(i)*10
	if B <= 2147483647 {
		c = c + 1
		i = base.I32_wrap_i64(B)
		goto e
	}
	m.StepsLeft = f
	return -1
d:
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == K {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = f
	return i
f:
	q = D
	goto g
h:
	k = E
	goto i
j:
	l = l0 + 6
	goto k
l:
	s = c + 1
	if s == k {
		e = d
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(l+s<<1))))
	if t&64512 != 56320 {
		e = d
		goto a
	}
	a = d<<10 + t - 56613888
	goto m
n:
	G = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[251]))))
	h = a&31 + G<<2
	goto c
o:
	if uint32(a) < 56320 {
		goto z
	}
	v = 0
A:
	H = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+v)+uint32(_consts[251]))))
	h = a&31 + H<<2
	goto c
z:
	v = 640
	goto A
p:
	n = -1
	goto q
r:
	g = a - 87
	goto b
s:
	g = a - 55
	goto b
t:
	g = a - 55
	goto b
u:
	z = a - 23
	goto v
w:
	o = -1
	goto x
y:
	m.StepsLeft = f
	return -1
}
func Fn24954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d <= 0 {
		goto a
	}
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = c & -769
	switch l1 + 1 {
	case 0:
		goto c
	default:
	case 17:
		goto d
	case 25:
		goto e
	case 26:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | l2&768
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c | 768
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | 512
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	return
}
func Fn25158(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, e, i, j, k, l, n, d, o, p, q, r, s int32
	var t, u, v, w, x, y int32
	_, _, _ = r, t, v
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57602560
	c = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if c != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+468))
	if e != 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+684))
	m.StepsLeft = a - 1
	Fn21885(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+692))
	if d != 0 {
		goto g
	}
b:
	m.StepsLeft = a - 1
	r = Fn21985(m, l0+476)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn23022(m, l0+404)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn23022(m, l0+340)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn23614(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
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
	return 0
e:
	m.StepsLeft = a - 1
	i = Fn23775(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
g:
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, d, e, i, j, k, f, l, g, n, o, p int32
	_, _ = j, n
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	if h <= 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l1
c:
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if c&1 != 0 {
		goto e
	}
	d = c & 30
f:
	*(*uint16)(unsafe.Add(b, uint32(l1)+4)) = uint16(d)
	e = l0 + 404
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+344)))
	if uint32(i) <= 31 {
		goto g
	}
	f = l0 + 340
	l = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+408)))
	if 32 <= uint32(l) {
		goto h
	}
a:
	m.StepsLeft = a - 1
	n = Fn23004(m, l1, f, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	m.StepsLeft = a
	return l1
e:
	d = 2
	goto f
g:
	m.StepsLeft = a - 1
	j = Fn23004(m, l1, e, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return l1
	}
b:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn23779(m, g, e, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto d
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+468))
	if g != 0 {
		goto i
	}
	goto a
	goto a
}
func Fn25174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, h, e, f, i, j, k, l, n, o, p, q int32
	c = 0
	if base.B2i32(l1 <= l4)&base.B2i32(c < l1) == c {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = h - e
	if l1 <= f {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if k == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = n - o
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b
	return p + q
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	m.StepsLeft = b
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	m.StepsLeft = b
	return l3
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	goto e
d:
	m.StepsLeft = b
	return 0
}
func Fn25227(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, b, g, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == e {
		d = -1
		goto a
	}
	f = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	b = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if e|b == 0 {
		goto b
	}
	if base.B2i32(e == f)|base.B2i32(b&64512 != 55296) != 0 {
		d = b
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if g&64512 != 56320 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 4
	d = b<<10 + g - 56613888
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	return -1
}
func Fn25240(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, d, l, n, o, e, p, q, r, f, s, t, u int32
	var g, v int32
	var h int64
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
func Fn25341(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, j, e, k, l, n, f, o, p, q, r, g int32
	c = *(*int32)(unsafe.Add(b, _consts[252]))
	if c != 0 {
		goto c
	}
d:
	g = 0
	*(*int32)(unsafe.Add(b, _consts[253])) = g
	*(*int32)(unsafe.Add(b, _consts[252])) = g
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
	Fn23075(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	h = Fn22908(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, h)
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
	k = Fn22908(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn22908(m, f)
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
	goto b
	goto b
}
func Fn25351(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, u, g, l, v, n, h, w, x, i, j, y, k, o, b int32
	var p, q, r, e, s, f, t int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if g < 0 {
		goto c
	}
	l = g >> 5
d:
	if uint32(l) <= uint32(d) {
		f = 65535
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&2 != 0 {
		goto e
	}
	n = v
f:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+n))))
	if h&64512 != 55296 {
		f = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w <= d+1 {
		f = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if i < 0 {
		goto g
	}
	j = i >> 5
h:
	if uint32(j) <= uint32(d) {
		e = 65535
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i&2 != 0 {
		goto i
	}
	k = y
j:
	o = k + d<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if b&63488 != 55296 {
		e = b
		goto a
	}
	if b&1024 == 0 {
		goto k
	}
	if d <= 0 {
		e = b
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o-2))))
	if r&64512 != 55296 {
		e = b
		goto a
	}
	e = b + r<<10 - 56613888
a:
	s = e
l:
	return s
b:
	if f&63488 == 55296 {
		goto m
	}
	t = f
n:
	return t
c:
	l = u
	goto d
e:
	n = c + 6
	goto f
g:
	j = x
	goto h
i:
	k = c + 6
	goto j
k:
	p = d + 1
	if p == j {
		e = b
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(k+p<<1))))
	if q&64512 != 56320 {
		e = b
		goto a
	}
	s = b<<10 + q - 56613888
	goto l
m:
	t = -1
	goto n
}
func Fn25514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, h, i, j, k, f, l, n, o, p, q, g, r int32
	_ = i
	d = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+24)) = uint8(d)
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == d {
		goto e
	}
	f = e
f:
	l = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < l {
		goto b
	}
	m.StepsLeft = a - 1
	Fn23378(m, f, l1, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < o {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn23378(m, p, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	c = Fn21883(m, 24)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < k {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	f = c
	goto f
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	i = Fn23369(m, c, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto h
	}
d:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	m.T0[g].(func(*base.Module, int32))(m, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25536(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, i, f, j, a, k, l, n, g, o, e int32
	var h int64
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d < i {
		e = d
		goto a
	}
	m.StepsLeft = c - 1
	f = Fn26033(m)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	a = Fn21883(m, 124)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	if a == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = 32
	n = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(n)
	*(*int32)(unsafe.Add(b, uint32(a))) = 25697720
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 25677816
	g = 0
	*(*int32)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = 57608992
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(a)+108)) = o
	e = a
a:
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
c:
	if a == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = 32
	l = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(l)
	*(*int32)(unsafe.Add(b, uint32(a))) = 25697720
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 25677816
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+108)) = h
	*(*int32)(unsafe.Add(b, uint32(a))) = 57608992
	*(*int64)(unsafe.Add(b, uint32(a)+116)) = h
	m.StepsLeft = c
	return a
}
func Fn25689(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, c, e, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	f = m.G0
	d = f - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	e = d + 12
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+96))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 5, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = i
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+96))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l0)+280)) = uint8(base.B2i32(n == 20))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+120))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+284)) = s
		m.G0 = d + 16
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn25721(m *base.Module, l0 int32) {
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
	Fn21885(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn21885(m, c)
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
	Fn21885(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn21885(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn21885(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = a - 1
	Fn21885(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn21885(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = a - 1
	Fn21885(m, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, f, d, i, j, k, l, n, b, e int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 0 {
		goto c
	}
d:
	e = 0
b:
	return e
c:
	if l0 == 0 {
		goto e
	}
	c = 3
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 944111087 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		e = l0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 944111087 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if j != 2 {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if k != 0 {
		b = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if l != 0 {
		b = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if n == 0 {
		e = l0
		goto b
	}
	b = c
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto d
e:
	b = 1
	goto a
}
func Fn25807(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, c, h, i, l, d, n, o, p, q, e, j, r, k, s int32
	var t, u, v int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57613456
	f = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if f != 0 {
		goto b
	}
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+76)) = 0
	m.StepsLeft = a - 1
	t = Fn25998(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	if 0 < g {
		goto d
	}
	k = f
e:
	m.StepsLeft = a - 1
	Fn21885(m, k)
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
	return
}
func Fn25814(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, k, d, l, n, o, e, p, q, r, f, s int32
	var t, u, v, w int32
	_ = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57613612
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn21885(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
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
	v = Fn23022(m, l0+20)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return l0
	}
a:
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto d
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
func Fn25815(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, j, k, d, l, n, o, e, p, q, r, f, s int32
	var t, u, v, w, x int32
	_ = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57613612
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn21885(m, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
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
	v = Fn23022(m, l0+20)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = b
		return
	}
a:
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
	if k != 0 {
		goto a
	}
	goto d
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
func Fn25971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, i, f, j, k, g, l, n, o, p, h, q, r, s, t int32
	var d int32
	var u int64
	_, _ = j, l
	e = 0
	m.StepsLeft = a - 1
	c = Fn25999(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 57616604
	f = 76
	m.StepsLeft = a - 1
	j = Fn23016(m, c+f, l1+f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 140
	m.StepsLeft = a - 1
	l = Fn23016(m, c+g, l1+g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(l1)+204))
	*(*int64)(unsafe.Add(b, uint32(c)+204)) = u
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+212)))
	*(*uint8)(unsafe.Add(b, uint32(c)+212)) = uint8(o)
	p = *(*int32)(unsafe.Add(b, uint32(l1)+216))
	if p == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn21883(m, 220)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 0 {
		d = e
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+216))
	m.StepsLeft = a - 1
	s = Fn25971(m, h, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
b:
	*(*int32)(unsafe.Add(b, uint32(c)+216)) = d
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
}
func Fn26046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, i, j, k, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d != f {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if h != i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j != l2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k == 2 {
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g
	return
b:
	c = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = b + c
	goto a
}
func Fn26106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var J, K, k, o, p, L, N, b, q, r, i, O, s, P, l, t int32
	var Q, c, u, v, j, R, w, S, n int32
	var e, T, U, V, W, x, g, y, z, A, B, C, X, Y, Z, f int64
	var aa, ab, ac, ad, D, h, E, F, G, H, I, ae, af, ag int64
	if l0 != -2 {
		goto c
	}
d:
	K = m.G0
	k = K - 16
	m.G0 = k
	m.StepsLeft = d - 1
	o = Fn26107(m, l1, k+12, 75681456, 75681460, 1)
	a = m.M
	d = m.StepsLeft
	p = -1
	if o == p {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[105]))
	N = m.G0
	b = N + -64
	m.G0 = b
	q = -1
	m.StepsLeft = d - 1
	r = Fn26096(m, o, (l3^q)&1, L, b)
	a = m.M
	d = m.StepsLeft
	if r != 0 {
		goto f
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = e
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = e
	W = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = e
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	g = 1000000000
	y = base.I64_div_u_s(x, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	A = base.I64_div_u_s(z, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+40))
	C = base.I64_div_u_s(B, g)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = C
	X = B - C*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(X)
	Y = z - A*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(Y)
	Z = x - y*g
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(Z)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = i
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = e
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	s = (O - 2) & 255
	if 5 < uint32(s) {
		l = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = P
	l = i
a:
	m.G0 = b - -64
	t = l
g:
	m.G0 = k + 16
	m.StepsLeft = d
	return t
h:
	Q = m.G0
	c = Q + -64
	m.G0 = c
	u = -1
	m.StepsLeft = d - 1
	v = Fn26096(m, l0, (l3^u)&1, l1, c)
	a = m.M
	d = m.StepsLeft
	if v != 0 {
		goto i
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = f
	ad = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = f
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = j
	D = *(*int64)(unsafe.Add(a, uint32(c)+56))
	h = 1000000000
	E = base.I64_div_u_s(D, h)
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+48))
	G = base.I64_div_u_s(F, h)
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+40))
	I = base.I64_div_u_s(H, h)
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = I
	ae = H - I*h
	*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(ae)
	af = F - G*h
	*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(af)
	ag = D - E*h
	*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(ag)
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = j
	*(*int64)(unsafe.Add(a, uint32(l2)+132)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+124)) = f
	*(*int64)(unsafe.Add(a, uint32(l2)+116)) = f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	w = (R - 2) & 255
	if 5 < uint32(w) {
		n = j
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = S
	n = j
b:
	m.G0 = c - -64
	m.StepsLeft = d
	return n
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J != 47 {
		goto h
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[41])) = 44
	t = p
	goto g
f:
	*(*int32)(unsafe.Add(a, _consts[41])) = r
	l = q
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[41])) = v
	n = u
	goto b
}
func Fn26157(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0) <= 250 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, _consts[41])) = 28
	return -1
c:
	if -2 < a {
		goto d
	}
	switch a&255 - 1 {
	case 0:
		b = 200809
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	case 5, 6:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
d:
	b = a
e:
	return b
a:
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[255]))))
	if a != 0 {
		goto c
	}
	goto b
i:
	return 0
h:
	return 1
j:
	return 2147483647
g:
	return 65536
f:
	return 131072
}
func Fn26202(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c, d, e int64
	var f, g float64
	if base.F64_eq(l0, l0)&base.F64_eq(l1, l1) == 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	b = base.I64_reinterpret_f64(l1)
	if a != b {
		goto b
	}
	g = l1
c:
	return g
a:
	return base.F64_add(l0, l1)
b:
	c = 9223372036854775807
	d = b & c
	e = a & c
	if e == 0 {
		goto d
	}
	if base.B2i32(0 <= a^b)&base.B2i32(uint64(e) <= uint64(d)) == 0 {
		goto e
	}
	g = base.F64_reinterpret_i64(a + 1)
	goto c
d:
	if d == 0 {
		goto f
	}
	f = base.F64_copysign(float64(5e-324), l1)
g:
	return f
f:
	f = l1
	goto g
e:
	return base.F64_reinterpret_i64(a - 1)
}
func Fn26210(m *base.Module, l0 float64) float64 {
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
			ab = Fn26183(m, l0, g)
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
func Fn26226(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, e, i, j, k, c, l, n, f int32
	_ = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d - 1 | d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != h {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&4 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = l + n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return c << 27 >> 31
a:
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c | 32
	m.StepsLeft = b
	return -1
}
func Fn26247(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, e, f, q, g, h, i, j, r int32
	var c, d, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n&128 != 0 {
		goto b
	}
	f = 1
c:
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32, int64, int32) int64)(m, l0, 0, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if c < 0 {
		k = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		d = c
		goto f
	}
	i = h
	j = 20
g:
	r = *(*int32)(unsafe.Add(a, uint32(j+l0)))
	d = c + base.I64_extend_i32_s(r-i)
f:
	if d < 2147483648 {
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 61
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return base.I32_wrap_i64(k)
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == p {
		goto h
	}
	e = 2
i:
	f = e
	goto c
h:
	e = 1
	goto i
d:
	m.StepsLeft = b
	return 0
e:
	i = g
	j = 4
	goto g
}
func Fn26288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var l, n, g, c, h, a, d, o, p, q, i, r, s, t, j, e int32
	var u, k, v int32
	if l2 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if l != 0 {
		goto c
	}
	t = l1
d:
	j = t
	e = 0
a:
	if uint32(e-65) < 26 {
		goto e
	}
	u = e
f:
	k = int32(*(*uint8)(unsafe.Add(f, uint32(j))))
	if uint32(k-65) < 26 {
		goto g
	}
	v = k
h:
	m.StepsLeft = b
	return u - v
b:
	m.StepsLeft = b
	return 0
c:
	n = 1
	g = l0 + n
	c = l1
	h = l2 - n
	a = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint8)(unsafe.Add(f, uint32(c))))
	o = 0
	if base.B2i32(d == o)|base.B2i32(h == o) != 0 {
		j = c
		e = a
		goto a
	}
	if a != d {
		goto j
	}
k:
	i = 1
	r = c + i
	s = int32(*(*uint8)(unsafe.Add(f, uint32(g))))
	if s != 0 {
		g = g + i
		c = r
		h = h - i
		a = s
		goto i
	}
	t = r
	goto d
j:
	if uint32(a-65) < 26 {
		goto l
	}
	p = a
m:
	if uint32(d-65) < 26 {
		goto n
	}
	q = d
o:
	if p != q {
		j = c
		e = a
		goto a
	}
	goto k
l:
	p = a | 32
	goto m
n:
	q = d | 32
	goto o
e:
	u = e | 32
	goto f
g:
	v = k | 32
	goto h
}
func Fn26291(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26312(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, h, i, e, c int32
	var d, j, k, f, g, q, l, r, n, o int64
	p = m.G0
	a = p - 16
	m.G0 = a
	if l1 != 0 {
		h = l1 >> 31
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		j = 0
		e = base.I32_clz(i)
		c = e + 81
		if c&64 != 0 {
			f = 0
			g = d << (uint(base.I64_extend_i32_u(e+17)) % 64)
		} else {
			if c == 0 {
				f = d
				g = j
			} else {
				k = base.I64_extend_i32_u(c)
				f = d << (uint(k) % 64)
				g = j<<(uint(k)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = f
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
		q = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			l = int64(-9223372036854775807 - 1)
		} else {
			l = 0
		}
		r = *(*int64)(unsafe.Add(b, uint32(a)))
		n = q ^ 281474976710656 + base.I64_extend_i32_u(16414-e)<<48 | l
		o = r
	} else {
		n = 0
		o = 0
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	m.G0 = a + 16
	return
}
func Fn26326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, d, i, j, k, l, n, e, o int32
	_ = j
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, _consts[256]))
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12108(m, 1, l3, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = *(*int32)(unsafe.Add(b, _consts[257]))
	m.StepsLeft = a - 1
	d = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	j = Fn11470(m, l4, d, c)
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
}
func Fn26384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l, n, o int32
	if l1 != 0 {
		goto c
	}
	c = 0
d:
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 1 {
		goto f
	}
b:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn17013(m, l, n, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l3
	m.StepsLeft = a
	return 1
c:
	c = l0
	goto d
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, l4)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16185(m, 15, 786690, d, d)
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
f:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17013(m, i, j, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, d int32
	var i, j, k, l, n int64
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	i = *(*int64)(unsafe.Add(a, _consts[258]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, _consts[259]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, _consts[260]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, _consts[261]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[262]))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	m.StepsLeft = c - 1
	f = Fn17113(m, l0, l1, b+44, b, l2, l3)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		m.StepsLeft = c
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.G0 = b + 48
	if f != 0 {
		d = h
	} else {
		d = -1
	}
	m.StepsLeft = c
	return d
}
func Fn26447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, d, i, j, e int32
	m.StepsLeft = a - 1
	c = Fn17008(m, 104, 9104388, 0)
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
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l1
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 786688, d, d)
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
func Fn26455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, h, i, d, j, k, l, n, o, p, q, r, c int32
	if l1 == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, l7)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16185(m, 57, 122, 8495359, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	if l2 == 0 {
		goto e
	}
c:
	d = 0
	m.StepsLeft = a - 1
	j = Fn20293(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(b, uint32(l)+76))
	if n != l6 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+268)) = l5
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	p = o & l4
	*(*uint8)(unsafe.Add(b, uint32(l0)+272)) = uint8(p)
f:
	m.StepsLeft = a - 1
	q = Fn20294(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
d:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i != 0 {
		goto f
	}
	goto c
	goto c
}
func Fn26510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, c, h, i, j, k, f, l, n, o, p, q, r, e int32
	_ = p
	d = 0
	g = m.G0
	c = g - 224
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d < h {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	m.StepsLeft = a - 1
	i = Fn23408(m, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < k {
		e = d
		goto b
	}
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(f)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	l = Fn21990(m, c+20, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23442(m, i, c+8, 0, c+4, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	p = Fn21985(m, l)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = r
b:
	m.G0 = c + 224
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn26548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, k, l, e, n, o, p, q, f, r, s, g int32
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn4267(m, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = b - 1
	n = Fn9653(m, j, e, 8882372, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	e = l0 + 16
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	f = Fn4270(m, q-l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s&64 != 0 {
		goto f
	}
	g = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto e
f:
	g = 6
	goto g
}
func Fn26609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	Fn7957(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8798743
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l7
	m.StepsLeft = a - 1
	Fn7960(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = l6
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l5
	m.StepsLeft = a - 1
	Fn7960(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	m.StepsLeft = a - 1
	Fn7960(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn7960(m, 2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7959(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9214(m, l0)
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
func Fn26627(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, f, p, g, c, q, h, r, i, j, k, l, s int32
	var t, d, n float64
	e = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != e {
		goto c
	}
	c = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 5 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	d = Fn9642(m, c, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.F64_eq(d, d) != 0 {
		n = d
		goto b
	}
	i = h
	j = c
	k = 9
	l = 20
e:
	m.StepsLeft = a - 1
	Fn9615(m, k, i, 0, l, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_mul(base.F64_div(n, l3), l2)
	m.StepsLeft = a
	return
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9614(m, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		g = 0
		i = g
		j = 0
		k = e
		l = g
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*float64)(unsafe.Add(b, uint32(c)))
	n = t
	goto b
}
