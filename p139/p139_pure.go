package p139

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p133"
	"math"
	"unsafe"
)

func Fn111(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, d, j, k, l, n, o, p, f, q, r, s int32
	var t int64
	_, _ = o, q
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if i != 0 {
		goto b
	}
	e = 2
c:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	m.StepsLeft = b - 1
	d = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(k)
	t = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	o = Fn9661(m, l1, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = c + 16
	m.StepsLeft = b - 1
	q = Fn10207(m, l1, f, c, 1, c+32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	e = 3
	goto c
a:
	m.StepsLeft = b
	return
}
func Fn112(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var h, b, i, c, j, k, l, n, o, d, e int32
	var g int64
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	k = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	m.StepsLeft = f - 1
	l = Fn9652(m, j, 8824740, b)
	a = m.M
	f = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = f
		return
	}
	if l != -1 {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
		*(*uint8)(unsafe.Add(a, uint32(c-12))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(c-16))) = o
		d = 0
		*(*int32)(unsafe.Add(a, uint32(c-8))) = d
		*(*uint8)(unsafe.Add(a, uint32(c-11))) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(c-20552))) = d
		g = 0
		*(*int64)(unsafe.Add(a, uint32(c-20576))) = g
		e = c - 20548
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))) = d
		*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = g
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = g
		*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = g
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = d
	} else {
	}
	m.G0 = b + 16
	m.StepsLeft = f
	return
}
func Fn200(m *base.Module, l0 int32) {
	d := m.StepsLeft
	a := m.M
	var f, j, g, h, k, i, e, c, b, l, n, o int32
	var p, q, r, s int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != j {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = 5
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		i = g + k<<(uint(h)%32)
		e = i
		c = i
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			b = e + 32
			if g+f<<(uint(h)%32) != b {
				l = int32(*(*uint8)(unsafe.Add(a, uint32(e+40))))
				if l == 0 {
					e = b
					continue
				}
				if b != c {
					p = *(*int64)(unsafe.Add(a, uint32(b)+24))
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
					q = *(*int64)(unsafe.Add(a, uint32(b)+16))
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
					r = *(*int64)(unsafe.Add(a, uint32(b)+8))
					*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
					s = *(*int64)(unsafe.Add(a, uint32(b)))
					*(*int64)(unsafe.Add(a, uint32(c))) = s
				} else {
				}
				e = b
				c = c + 32
				continue
				continue
			}
			break
			break
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
		o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	} else {
	}
	m.StepsLeft = d
	return
}
func Fn251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, c, h, l, f, n, o, g, i, p, q, d, r, s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn240(m, l0, j+l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return
	}
	e = l1
	c = l2
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			h = 4
			l = *(*int32)(unsafe.Add(a, uint32(c+h)))
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			n = *(*int32)(unsafe.Add(a, uint32(l0)))
			o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			g = n + o<<(uint(h)%32)
			i = *(*int32)(unsafe.Add(a, uint32(c+8)))
			*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
			*(*int32)(unsafe.Add(a, uint32(g))) = f
			if i&65280 != 0 {
				p = *(*int32)(unsafe.Add(a, uint32(f)))
				*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
			} else {
			}
			q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q + d
			r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (r - d) & (s + d)
			e = e - d
			c = c + 16
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn263(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, j, k, c, e, f, l, g, n, o, p, q, r, s int32
	_ = p
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h == 7 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn26379(m, l1, 75662168)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	Fn170(m, r, 8466744, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(d)+8))
	j = *(*int32)(unsafe.Add(b, uint32(d)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = j
	e = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if f != 0 {
		goto f
	}
g:
	c = c + (i<<1&8 ^ 24)
	e = e - 1
	goto e
f:
	if f == 10 {
		goto h
	}
	g = c
i:
	m.StepsLeft = a - 1
	Fn261(m, l0, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto g
h:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l + 8
	goto i
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	p = Fn7370(m, l1, 58, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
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
	var o, c, p, q, r, f, s, t, u, v, w, g, h, d, i, j int32
	var k, l, n, e, x, y int32
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	q = Fn9652(m, p, 8638088, c+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f < 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn173(m, u-80)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(w-80)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 8 <= uint32(h) {
		goto d
	}
	e = 8
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(x) < uint32(e) {
		goto f
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	Fn170(m, s, 8612598, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	d = 1
	i = h - d
	j = int32(uint32(i)>>(uint(d)%32)) | i
	k = int32(uint32(j)>>2) | j
	l = int32(uint32(k)>>4) | k
	n = int32(uint32(l)>>8) | l
	e = int32(uint32(n)>>16) | n + d
	goto e
f:
	m.StepsLeft = b - 1
	Fn175(m, g, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn271(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, g, h, n, o, p, q, r, e, f, s int32
	var t, u, v int32
	var w, x int64
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = j - 80
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	if k == 1 {
		goto c
	}
	g = 278
d:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	o = Fn9652(m, n, 9005160, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn173(m, q-80)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s <= e {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn177(m, t, u+f, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = e + 1
	f = f + 16
	goto e
c:
	base.MemoryCopy(m, int32(75552032), d+8, int32(48))
	l = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, _consts[12])) = l
	w = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, _consts[13])) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, _consts[14])) = x
	g = 279
	goto d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn292(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, o, p, e, f, q, d, r, s, t, g int32
	var h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn9652(m, j, 8389961, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(o-8)))
	e = *(*int32)(unsafe.Add(b, uint32(p)))
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	q = *(*int32)(unsafe.Add(b, uint32(e)+8))
	d = f
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f+q<<5) <= uint32(d) {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if r != 0 {
		goto g
	}
h:
	d = d + 32
	goto e
i:
	if g != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto d
b:
	goto i
f:
	g = 0
	goto b
g:
	m.StepsLeft = a - 1
	s = Fn11907(m, n, d+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		g = d
		goto b
	}
	goto h
j:
	h = 3
	goto k
}
func Fn301(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, n, d, o, p, f, q, r, s, t, e int32
	var u, v, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	j = Fn9652(m, i, 8389961, c)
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
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l-8)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(o == 7) == 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	f = Fn216(m, n)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn225(m, f, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = f
f:
	if e != 0 {
		goto g
	}
	g = 1
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto c
i:
	s = *(*int32)(unsafe.Add(b, _consts[10]))
	m.StepsLeft = a - 1
	Fn170(m, s, 8466744, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	goto f
d:
	m.StepsLeft = a - 1
	p = Fn26379(m, d, 75662168)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto i
	}
	goto e
g:
	m.StepsLeft = a - 1
	u = Fn454(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	g = 776
	goto h
}
func Fn345(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, d, k, l, n, o, p, f, q, c, e, r, g, s int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-8)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = o + (p-f)&(q-f)<<4
d:
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn170(m, l, 8687185, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	c = 0
	goto d
}
func Fn347(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, p, c, f, g, h, q, r, d, e, i, s, j int32
	var t, u, v int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn236(m, n-8)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(p-8)))
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	g = 0
	if g < f {
		goto d
	}
	h = g
e:
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = h
	e = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn12037(m, i+e&(q-1)<<4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 1
	d = d - j
	e = e + j
	goto f
c:
	m.StepsLeft = a - 1
	Fn9613(m)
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
d:
	h = f
	goto e
b:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	u = Fn162(m, i, 8, t, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = 8
	m.StepsLeft = a
	return
	goto b
}
func Fn348(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, i, c, j, k, l, n, o, p, q, d, g, e, r, s, h int32
	f = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	m.StepsLeft = a - 1
	k = Fn9652(m, j, 9005160, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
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
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(b, uint32(n-8)))
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = p
	g = q + 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = g - 1
	if 0 < e {
		goto e
	}
f:
	if e <= 0 {
		goto g
	}
	h = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto c
e:
	m.StepsLeft = a - 1
	r = Fn253(m, o, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != -1 {
		d = d + 16
		g = e
		goto d
	}
	goto f
g:
	h = 3
	goto h
}
func Fn369(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, c, k, l, n, o, p, q, r, s, f, g, d, h, t int32
	var u, i int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	m.StepsLeft = a - 1
	l = Fn9652(m, k, 9005160, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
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
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(o-8)))
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	s = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = s + 1
	g = r - 16
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = f - 1
	if 0 < d {
		goto e
	}
f:
	if d <= 0 {
		goto g
	}
	i = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	goto c
e:
	h = g + 16
	m.StepsLeft = a - 1
	t = Fn197(m, q, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		f = d
		g = h
		goto d
	}
	goto f
g:
	i = 3
	goto h
}
func Fn413(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, f, o, g, h, i, p, d, j, k, q, r, s, e, t int32
	var l, u, v int32
	n = m.G0
	c = n - 16
	m.G0 = c
	f = l0 - 8
	m.StepsLeft = b - 1
	Fn236(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 10 {
		goto c
	}
	d = l1
	j = h
d:
	if j == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn9639(m, d, c+12, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = s
f:
	if 0 <= e {
		goto g
	}
	l = 0
h:
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn248(m, g, u, 0)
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
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	d = i + 8
	j = p
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	e = k
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = base.B2i32(e < t)
	goto h
}
func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, e, n, f, g, o, p, h, q, r, s, t int32
	var u, v, w, x, y, z, A, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	k = Fn8401(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	d = c + 12
	m.StepsLeft = a - 1
	e = Fn8408(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = c + 8
	g = l2 + l3
	m.StepsLeft = a - 1
	o = Fn8409(m, e, f, g, d)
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
	h = Fn8408(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn8409(m, h, f, g, d)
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
	t = Fn460(m, e, h)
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
	Fn8402(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
b:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8402(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	Fn170(m, z, 8831228, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = -1
	goto c
}
func Fn510(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, j, k, l, n, o, p, q, r, s, t, g, h int32
	var u, i int32
	d = l0 + 20
	e = l0 + 65560
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = 0
		*(*uint16)(unsafe.Add(a, uint32(u)+128)) = uint16(i)
		m.StepsLeft = b
		return i
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = *(*int32)(unsafe.Add(a, uint32(d+f<<2)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+128)))
	if l == 1 {
		goto c
	}
d:
	e = c + 16
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+base.I32_extend16_s(f)&65535<<2)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	p = Fn493(m, o, 9103959, 17)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	t = *(*int32)(unsafe.Add(a, uint32(d+s<<2)))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+128)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(g)+77)) = uint8(h)
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn506(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
}
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, h, c, e, l, n, o, i, p, q, r, s, t, j, f int32
	var g int64
	k = m.G0
	d = k - 32
	m.G0 = d
	h = -1
	if base.I32_wrap_i64(l2)&1 != 0 {
		f = h
		goto b
	}
	c = 0
	g = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == g {
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn613(m, l0, d+28)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	if base.I32_wrap_i64(g)&1 != 0 {
		goto f
	}
	j = e
g:
	c = j
	g = g + 1
	goto c
b:
	m.G0 = d + 32
	m.StepsLeft = a
	return f
d:
	f = 0
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if c == 0 {
		f = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = h
	goto b
f:
	o = *(*int32)(unsafe.Add(b, uint32(d)+28))
	i = d + 8
	m.StepsLeft = a - 1
	Fn620(m, l0, e, o, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn26287(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn9671(m, l1, c, q, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	goto g
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, e, c, n, i, f, j, k, l, o, p, q int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 4294967271 < uint32(d) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(-25-d) < uint32(h) {
		goto a
	}
	e = d + h
	m.StepsLeft = b - 1
	c = Fn9575(m, e+1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if f != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 0
	l = base.B2i32(j == k)
	if l|l == k {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(p)
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn12108(m, 1, 8647582, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, c, i+16, f)
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, f+c, o, j)
	goto g
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, g, k, e, f, l, h, n int32
	m.StepsLeft = b - 1
	c = Fn11434(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if h&65280 != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	if g&65280 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	goto a
}
func Fn1321(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, d, h, i, l, n, o, p, e, q, r, s, f, t, j int32
	var g int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	h = 1
	i = d - 268
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l == 0 {
		g = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if n == 0 {
		g = h
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d-6))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = c - 1
	Fn11969(m, b+8, 8814352, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto c
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if t&64 != 0 {
		goto e
	}
	j = 262
f:
	g = j
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e+q)+16)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = s
	goto d
e:
	j = 6
	goto f
}
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, c, r, f, s, d, t, u, g, h, v, i, j, k, l int32
	var n, w, o, x, y, p int32
	e = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != 2 {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn9632(m, d, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h != 0 {
		o = h
		goto b
	}
	i = 9
	j = d
	k = g
	l = 4
e:
	n = 0
	m.StepsLeft = a - 1
	Fn9615(m, i, k, n, l, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = n
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return p
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0 - -64
	m.StepsLeft = a - 1
	x = Fn1422(m, l2, l3, l4, 8419666, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = x
	goto f
c:
	f = 2
	m.StepsLeft = a - 1
	Fn9614(m, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = 1
		j = e
		k = e
		l = 0
		goto e
	}
a:
	m.StepsLeft = a
	return 0
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	o = u
	goto b
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, e, s, f, t, g, d, u, v, h, i, w, j, k, l int32
	var n, o, x, p, y, z, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	e = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != e {
		goto c
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9632(m, d, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		p = i
		goto b
	}
	j = d
	k = 9
	l = h
	n = 4
e:
	o = 0
	m.StepsLeft = a - 1
	Fn9615(m, k, l, o, n, j)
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
	*(*int32)(unsafe.Add(b, uint32(c))) = p
	m.StepsLeft = a - 1
	y = Fn1422(m, l2, l3, l4, 8895549, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = y
	goto f
c:
	f = 1
	m.StepsLeft = a - 1
	Fn9614(m, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = 0
		j = g
		k = e
		l = 0
		n = g
		goto e
	}
a:
	m.StepsLeft = a
	return 0
d:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	p = v
	goto b
}
func Fn1494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, k, l, g, f, n, c, o, p, q, d int32
	var r float64
	h = m.G0
	e = h - 16
	m.G0 = e
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch i - 4 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		d = -1
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < n {
		goto g
	}
	c = 0
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	p = Fn11850(m, f+16, o, l1, e+8, c, c, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	switch p - 4 {
	case 0:
		d = c
		goto a
	case 1:
		goto h
	default:
	}
g:
	d = -1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	d = 0
	goto a
e:
	m.StepsLeft = b - 1
	k = Fn11857(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = k
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = j
	goto c
b:
	m.StepsLeft = b
	return 0
h:
	r = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(r)
	d = c
	goto a
}
func Fn1657(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, g, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, k, l)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, p, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, t, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, x, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn1701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, k, l, h, d, e, b, n, o, p, i, q, r, j, s int32
	var f int32
	c = 0
	if l1 == c {
		f = c
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		if g == 15 {
			f = c
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			h = k + l
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
			d = 2
			e = l0 + g<<(uint(d)%32)
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
			*(*int32)(unsafe.Add(a, uint32(e+140))) = h
			b = 1
			n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			i = l1 + b<<(uint(n)%32)<<(uint(d)%32) + b<<(uint(o)%32)<<(uint(b)%32) + p<<(uint(d)%32) + 24
			q = *(*int32)(unsafe.Add(a, uint32(l1)))
			if q != -558043680 {
				r = *(*int32)(unsafe.Add(a, uint32(i)))
				j = r
			} else {
				j = i
			}
			*(*int32)(unsafe.Add(a, uint32(e)+72)) = j
			s = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
			f = b
		}
	}
	return f
}
func Fn1733(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, k, l, n, g, o, h, e, f, i, j, p, q, r int32
	c = l1 + 208
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+204))
	if uint32(d) < uint32(k) {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+600))
	switch g {
	case 0:
		goto b
	case 1:
		goto f
	default:
	}
	h = 0
	e = h
	f = h
	i = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+712))
	if uint32(i) <= uint32(f) {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1734(m, l0, e+j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+600))
	e = e + 104
	f = f + 1
	i = q
	goto g
e:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn1700(m, l0, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = c + 4
		d = d + 1
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn1734(m, l0, l1+608)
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
	Fn1744(m, l0, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto c
}
func Fn1773(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, c, k, l, d, n, o, e, p, q, r, s int32
	_ = q
	f = *(*int32)(unsafe.Add(b, _consts[17]))
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	if g != 7 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	c = Fn11434(m, j, 8902848, 20)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if k != 6 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	n = Fn26296(m, d+16, 8563838)
	b = m.M
	a = m.StepsLeft
	if n != 0 {
		goto g
	}
	e = d
h:
	m.StepsLeft = a - 1
	p = Fn26296(m, e+16, 8827727)
	b = m.M
	a = m.StepsLeft
	if p == 0 {
		goto a
	}
	q = 75553312
	r = *(*int32)(unsafe.Add(b, _consts[17]))
	*(*int32)(unsafe.Add(b, _consts[17])) = r | 2
a:
	s = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a
	return s
c:
	m.StepsLeft = a - 1
	h = Fn9962(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	goto d
b:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11862(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto f
g:
	*(*int32)(unsafe.Add(b, _consts[17])) = 1
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	e = o
	goto h
}
func Fn1804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, i, j, c, k, l, n, o, p, q, r, s, f, t, g int32
	var u, v, d int32
	h = m.G0
	e = h - 16
	m.G0 = e
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto c
	default:
	}
	m.StepsLeft = a - 1
	p = Fn11805(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = p
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	r = Fn11751(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn11466(m, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = l0 - 24
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if u != 1 {
		d = f
		goto a
	}
	m.StepsLeft = a - 1
	Fn1933(m, g, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = f
	goto a
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(b, uint32(i)+228))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	m.StepsLeft = a - 1
	c = Fn11754(m, l0, e+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if l != 0 {
		d = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o + 1
	d = c
	goto a
b:
	m.StepsLeft = a
	return 0
}
func Fn1894(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, r, h, s, c, t, u, i, j, v, k, l, n, o, w int32
	var d, p, q, x, y, z, e, A int32
	f = 0
	g = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != g {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn9632(m, c, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
	k = 9
	l = c
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn9615(m, k, n, 0, o, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
b:
	p = 16
	q = l0 + p
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	y = Fn1893(m, q, d+p, x, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(q)))
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = A + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn9614(m, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	d = u
	goto b
}
func Fn1896(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn9653(m, g, e, 8881378, b)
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1897(m, n, o)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1905(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn9653(m, g, e, 8881378, b)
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1906(m, n, o)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1929(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, f, g, q, h, i, j, k, r, s, t int32
	var u, v, w, x, y, l, z int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	d = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != d {
		goto c
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto d
	}
	h = 6
	i = 9
	j = g
	k = 1
e:
	m.StepsLeft = a - 1
	Fn9615(m, i, k, 0, h, j)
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
d:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, _consts[22]))
	m.StepsLeft = a - 1
	u = Fn9661(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w - 24
	m.StepsLeft = a - 1
	x = Fn1930(m, c+12, s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn12112(m, l, 8466480, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	e = 1
	m.StepsLeft = a - 1
	Fn9614(m, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn2033(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, o, p, q, r, h, s, f, i, d, t, j, u, k int32
	var l, v, n, w, x int32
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
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966529
	m.StepsLeft = b - 1
	q = Fn9584(m, 8790441)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(h)+8))
		f = h
		i = s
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
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(n)
	m.StepsLeft = b - 1
	w = Fn9584(m, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = j - u
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = v
	goto i
}
func Fn2103(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, h, e, g, k, l int32
	var f, i, n int64
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 246 <= uint32((d-58)&255) {
		goto a
	}
	switch d - 43 {
	case 0, 2:
		goto a
	case 1:
		goto c
	default:
	}
	if d == 0 {
		goto d
	}
c:
	h = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	c = h
	goto b
a:
	e = c + 1
	g = d
	f = 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 43 {
	case 0, 2:
		goto f
	default:
	}
	m.StepsLeft = a - 1
	n = Fn2104(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	m.StepsLeft = a
	return n * f
d:
	m.StepsLeft = a
	return -9999999
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if g == 45 {
		goto h
	}
	i = f
i:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	e = e + 1
	g = k
	f = i
	goto e
h:
	i = 0 - f
	goto i
g:
	m.StepsLeft = a
	return 0
}
func Fn2119(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, i, e, j, f, k, l, n, o int32
	g = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if g == 0 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[31]))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn12201(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = 8064
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
	goto d
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn11733(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn9527(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	goto h
}
func Fn2146(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, g, r, s, t, h, d, i, e, u, v, w, x int32
	var y, z, j, k, f, l, n int32
	_ = x
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013224
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	s = Fn11441(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	h = *(*int32)(unsafe.Add(a, _consts[33]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = d
	if d != 0 {
		goto e
	}
	i = 0
f:
	e = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[34]))
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2145(m, c, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn11486(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[33]))
	j = z + 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if f != 0 {
		goto i
	}
	l = 0
j:
	n = l
k:
	e = n
	goto g
e:
	i = d + 8
	goto f
h:
	n = 0
	goto k
i:
	l = f + 8
	goto j
}
func Fn2148(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, p, d, q, h, i, r, j, k, l, n, s, c, t int32
	var u, o int32
	_ = t
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto c
	}
	d = 1
	if e == 0 {
		c = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch q - 2 {
	case 0:
		goto d
	case 1:
		c = d
		goto a
	default:
	}
	h = l0 + 48
	m.StepsLeft = a - 1
	i = Fn9636(m, h, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if i != 2 {
		goto e
	}
	j = h
	k = 9
	l = 2
	n = d
f:
	m.StepsLeft = a - 1
	Fn9615(m, k, n, 0, l, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	t = 75554232
	u = int32(*(*uint8)(unsafe.Add(b, _consts[35])))
	*(*uint8)(unsafe.Add(b, _consts[35])) = uint8(c)
	if u != 0 {
		goto g
	}
	o = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	m.StepsLeft = a
	return
e:
	c = base.B2i32(i != 0)
	goto a
d:
	c = 0
	goto a
c:
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn9614(m, g, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		j = g
		k = f
		l = 0
		n = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	o = 3
	goto h
}
func Fn2156(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l, n, o, p, q, r int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch c - 9 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		goto d
	default:
	}
	if c != 5 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn2124(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f != 0 {
		goto b
	}
f:
	m.StepsLeft = a - 1
	Fn2125(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	if c != 18 {
		goto g
	}
h:
	if c != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if h != 2 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12556(m, d, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn2122(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l == 1 {
		goto i
	}
e:
	m.StepsLeft = a - 1
	Fn2124(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn2124(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto j
	}
	goto h
i:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn2122(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, z, d, e, k, l, n, f, o, p, g, h, q, r, s int32
	var i, t, u, v, w, A, x, B, j int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch z - 6 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
a:
	v = -1
	if l5 == 8 {
		j = v
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if l5 == 16 {
		goto f
	}
	w = 1
g:
	m.StepsLeft = a - 1
	Fn9114(m, 0, w, 8759542, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	j = v
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return j
c:
	B = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, _consts[36])) = B
	j = 0
	goto b
d:
	g = l1 + 16
	h = 8621482
	q = 6
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if r == s {
		goto j
	}
	u = r - s
k:
	if u != 0 {
		goto a
	}
	x = 75554344
	goto c
e:
	d = l1 + 16
	e = 8452772
	k = 7
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if l == n {
		goto m
	}
	p = l - n
n:
	if p != 0 {
		goto a
	}
	x = 75554340
	goto c
m:
	f = 1
	o = k - f
	if o != 0 {
		d = d + f
		e = e + f
		k = o
		goto l
	}
	p = 0
	goto n
j:
	i = 1
	t = q - i
	if t != 0 {
		g = g + i
		h = h + i
		q = t
		goto i
	}
	u = 0
	goto k
f:
	w = 2
	goto g
h:
	m.StepsLeft = a
	return 0
}
func Fn2405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, l, i, b, n, g, j, e, o, k, f int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if h == c {
		f = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.B2i32(h != 123) | base.B2i32(l != 36)
	if i != 0 {
		goto b
	}
	b = d + 1
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	g = (n - 48) & 255
	if 9 < uint32(g) {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 9 < uint32((j-48)&255) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g*10 + j - 48
	e = b + 3
e:
	if i != 0 {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 125 {
		f = c
		goto a
	}
	k = e + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	f = 1
a:
	return f
b:
	b = d
	goto c
d:
	e = b + 2
	goto e
f:
	k = e
	goto g
}
func Fn2428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, d, k, e, g, l, n, h, o, p, q, r, f int32
	i = *(*int32)(unsafe.Add(b, _consts[37]))
	j = *(*int32)(unsafe.Add(b, _consts[38]))
	c = j
	d = i * 24
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	Fn2328(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[39])) = 0
	m.StepsLeft = a - 1
	Fn12037(m, 75559032)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12037(m, 75559048)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, _consts[40])) = f
	*(*int32)(unsafe.Add(b, _consts[41])) = f
	m.StepsLeft = a
	return f
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if k == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if g == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	Fn2429(m, g, l+1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
b:
	h = 24
	c = c + h
	d = d - h
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn2489(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, n, h, i, e, f, o, p, j, q, c, d, r, k, s int32
	var t int32
	g = 0
	m.StepsLeft = a - 1
	l = Fn9578(m, l1, 4, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l
	h = 0
	if h < l1 {
		goto b
	}
	i = h
c:
	e = 0
	f = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != i {
		goto e
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	i = l1
	goto c
e:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	j = Fn14090(m, p, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn26287(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9575(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto f
	}
g:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(c+k))) = uint8(s)
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(t+f))) = d
	e = e + 1
	f = f + 4
	goto d
f:
	base.MemoryCopy(m, k, j, c)
	goto g
}
func Fn2580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, z, e, d, A, o, f, g, h, p, q, r, i, s, j int32
	var k, l, t, u, v, n, w, x, B, C, D, E int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, _consts[42]))
	e = *(*int32)(unsafe.Add(b, uint32(z)+92))
	if l1 == e {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if d == A {
		goto e
	}
f:
	if d != 5 {
		goto b
	}
	k = l1 + 16
	l = 8726684
	t = 5
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if u == v {
		goto h
	}
	x = u - v
i:
	if x != 0 {
		goto b
	}
a:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(b, uint32(B)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	m.StepsLeft = a - 1
	Fn12112(m, 0, 8856485, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
j:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn11784(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto j
e:
	o = 16
	f = 0
	if d == f {
		j = f
		goto d
	}
	g = l1 + o
	h = e + o
	p = d
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if q == r {
		goto l
	}
	j = q - r
d:
	if j == 0 {
		goto a
	}
	goto f
l:
	i = 1
	s = p - i
	if s != 0 {
		g = g + i
		h = h + i
		p = s
		goto k
	}
	j = f
	goto d
h:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto g
	}
	x = 0
	goto i
c:
	m.StepsLeft = a
	return
}
func Fn2630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, c, u, k, l, g, h, n, o, v, w, p, e, q int32
	var f, r, x, s, y, t, z, A, B, C int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if i == 8 {
		goto b
	}
	t = i
c:
	switch t&255 - 1 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 5:
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn9639(m, l0, l3, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	m.StepsLeft = a
	return B - 1
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	m.StepsLeft = a
	return -1
f:
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = A
	m.StepsLeft = a
	return 0
e:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = z
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(j)+16))
	c = *(*int32)(unsafe.Add(b, _consts[43]))
	if d != c {
		goto h
	}
	s = j
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	m.StepsLeft = a
	return 0
j:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	t = y
	goto c
h:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if u&1 != 0 {
		goto k
	}
	p = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(p)+8))
	q = base.B2i32(e == c)
	if e == c {
		f = q
		goto a
	}
	if e != 0 {
		p = e
		goto l
	}
	f = q
a:
	r = f
m:
	if r == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = x
	goto i
k:
	k = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if k == 0 {
		goto n
	}
	l = k + 1
	g = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l - 1
	n = 0
	o = base.B2i32(h != n)
	if h == n {
		f = o
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+288))
	w = *(*int32)(unsafe.Add(b, uint32(v+g)))
	if w != c {
		l = h
		g = g + 4
		goto o
	}
	f = o
	goto a
n:
	r = 0
	goto m
g:
	m.StepsLeft = a
	return 0
}
func Fn2676(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, p, j, q int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 1 {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 6 {
		goto c
	}
	j = 0
	m.StepsLeft = a - 1
	Fn2675(m, f, l1, 1737, j, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn9614(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn9615(m, 1, c, c, c, c)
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
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((p|32-97)&255) < 26 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn2745(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, v, d, w, o, g, x, p, q, y, r, c, e, z int32
	var A, h, B, s, i, t, j, k, C, u int32
	f = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == f {
		d = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n == 0 {
		d = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	d = v
b:
	if d == 0 {
		u = f
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch w - 9 {
	case 0, 4:
		goto f
	default:
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	r = y
g:
	c = r
	e = f
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		u = e
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn2746(m, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	h = z + e
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B == 1 {
		goto h
	}
i:
	i = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if t != 0 {
		c = t
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if d == j {
		goto k
	}
	if j != 0 {
		i = j
		goto j
	}
	k = 0
	m.StepsLeft = a - 1
	Fn12112(m, k, 9003774, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	c = k
	e = h
	goto a
c:
	m.StepsLeft = a
	return u
f:
	if d == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o == 0 {
		goto e
	}
	g = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if x == 1 {
		goto m
	}
	p = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if p != 0 {
		g = p
		goto l
	}
e:
	q = 0
n:
	r = q
	goto g
m:
	q = g
	goto n
d:
	m.StepsLeft = a
	return 0
h:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if s != 0 {
		c = s
		e = h
		goto a
	}
	goto i
k:
	c = 0
	e = h
	goto a
}
func Fn2795(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, d, e, f, l, n, o, p, q, g, r, s int32
	var t int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 24
	m.StepsLeft = a - 1
	j = Fn9652(m, i, 8534238, c+16)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	g = Fn12436(m, p, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3184(m, g, l1, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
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
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn12112(m, 0, 8860102, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn2687(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2827(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, f, l, n, o, p, q, g, r int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	j = Fn9652(m, i, 8627731, c+16)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	g = Fn2828(m, p, e, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
}
func Fn2830(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, f, l, n, o, p, q, g, r, s int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	j = Fn9652(m, i, 8627731, c+16)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	g = Fn2828(m, p, e, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn2687(m, 13, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2884(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, k, l, n, o, c, e, p, h, i, q, r, d, s, t int32
	var f, u int32
	_ = l
	g = l0 - -64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if j == 0 {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b
	return 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	l = Fn9661(m, g, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = o - 72
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p + h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q + h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r
	m.StepsLeft = b - 1
	Fn11437(m, c, d, d, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3271(m, c, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn2896(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, f, n, o, p, g, q, r, h, s int32
	var t, u, v int32
	_ = u
	i = m.G0
	c = i - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	k = Fn9652(m, j, 8534238, c+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	h = Fn2889(m, e, g, q, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d-12)))
	m.StepsLeft = b - 1
	u = Fn2895(m, g, h, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2939(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, d, j, k, z, A, f, l, B, C, g, n int32
	var D, E, o, p, q, F, e, h, i, G, H, I, J, r, s, t int32
	var u, K, L, N, O, P int32
	v = m.G0
	c = v - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	x = Fn9652(m, w, 8864191, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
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
	F = Fn11894(m, d+16, q, 8761260, q)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		h = p
		goto d
	}
	e = 4
c:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = e
	h = 0
d:
	if h != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn2940(m, l0, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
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
	z = Fn11894(m, d+16, k, 8606675, k)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		e = 1
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = A
	goto g
h:
	l = 10
	m.StepsLeft = b - 1
	B = Fn11894(m, d+16, l, 8606664, l)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		e = 2
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = C
	goto i
j:
	n = 9
	m.StepsLeft = b - 1
	D = Fn11894(m, d+16, n, 8761586, n)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		e = 3
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = E
	goto k
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if G == 0 {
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	m.StepsLeft = b - 1
	Fn2687(m, r, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
m:
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn12112(m, 0, 8860102, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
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
func Fn3004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, j, c, k, l, f, n, d, e, o, i, p, q, r int32
	g = 0
	if l0 == g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	c = j
b:
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	f = Fn12471(m, l, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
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
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	d = Fn26287(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn9575(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(d+i))) = uint8(p)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	q = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, i, f, d)
	goto f
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, e, k, l, n, c, o, f, p, q, r, s int32
	var t, u, v, w int32
	d = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn11753(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return v
c:
	h = 75659200
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[47])) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	k = *(*int32)(unsafe.Add(a, _consts[48]))
	if e == k {
		goto d
	}
	c = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 16
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = o + 16
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (p - f) >> 4
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if s != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn11394(m, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[47]))
		c = n
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	t = Fn11751(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn3291(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, q, k, r, c, s, l, n, t, o, d, p, u, v, e int32
	var f, g, h, w, x, y int32
	i = 0
	j = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != j {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 6 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o == 0 {
		goto b
	}
	d = o
f:
	p = 16
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	v = Fn26287(m, d+p)
	b = m.M
	a = m.StepsLeft
	if u == v {
		goto b
	}
	e = c
	f = 9
	g = 1
	h = p
c:
	m.StepsLeft = a - 1
	Fn9615(m, f, g, 0, h, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	Fn12112(m, x, 8496850, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	k = 1
	m.StepsLeft = a - 1
	Fn9614(m, k, k)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		e = 0
		f = j
		g = i
		h = i
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	l = 1
	m.StepsLeft = a - 1
	n = Fn9632(m, c, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto f
	}
	e = c
	f = 9
	g = l
	h = 16
	goto c
}
func Fn3322(m *base.Module, l0 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var s, e, b, t, d, j, f, h, i, u, v, w, n, x, k, y int32
	var o, z, A, p, B, q, C, l, c, D, r int32
	s = m.G0
	e = s - 16
	m.G0 = e
	b = l0
g:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 0 {
		r = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	d = e + 12
	j = 0
	if base.B2i32(b == j)|base.B2i32(d == j) == j {
		goto h
	}
	if d == 0 {
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
i:
	l = -1
f:
	c = l
c:
	if c < 0 {
		goto b
	}
	if uint32(c) <= 255 {
		goto j
	}
	if base.B2i32(uint32(c) < 55296)|base.B2i32(uint32(c-57344) < 8190) != 0 {
		goto d
	}
	if 1048575 < uint32(c-65536) {
		goto b
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = b + D
	goto g
e:
	m.G0 = e + 16
	m.StepsLeft = g
	return r
k:
	r = -1
	goto e
b:
	goto k
h:
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = f & 255
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= f {
		goto l
	}
	if i < 2 {
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < u {
		goto a
	}
	if uint32(f) <= 4294967263 {
		goto m
	}
	if i == 2 {
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < w {
		goto a
	}
	if uint32(f) <= 4294967279 {
		goto n
	}
	if uint32(i) < 4 {
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < z {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	p = h<<18&1835008 | A&63<<12
	if uint32(p-1114112) < 4293918720 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	q = 63
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	c = B&q | C&q<<6 | p
	goto c
l:
	if i <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	c = h
	goto c
m:
	if uint32(f) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	c = h<<6&1984 | v&63
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	n = h << 12 & 61440
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	k = n | x&63<<6
	if uint32(k) < 2048 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	o = k | y&63
	if uint32(k) < 55296 {
		l = o
		goto f
	}
	if uint32(n) < 57344 {
		goto a
	}
	l = o
	goto f
j:
	if 31 < uint32(c) {
		goto d
	}
	if 13 < uint32(c) {
		goto b
	}
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn3326(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, f, j, k, l, n, e, o, g, p, q, r, s int32
	var h int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11381(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn9651(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11381(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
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
	Fn11809(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn11809(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, d, e, p, i, j, f, k, l, g, q, r, h int32
	_ = q
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	d = o
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = (p - 48) & 255
	if 9 < uint32(i) {
		goto c
	}
	j = d + 1
	f = e*10 + i
	if f < 1025 {
		d = j
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = j
	l = f
d:
	g = 0
	if l0 == g {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	q = Fn9305(m, l0, 1024, 8818397, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	h = g
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	k = 1024
	if e < k {
		h = 1
		goto a
	}
	l = k
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, e, h, i, j int32
	var d int64
	_ = i
	f = m.G0
	a = f - 256
	m.G0 = a
	base.MemoryFill(m, a+32, int32(0), int32(224))
	m.StepsLeft = c - 1
	Fn3541(m, l0, l1)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+62)) = uint8(e)
	h = 257
	*(*uint16)(unsafe.Add(b, uint32(a)+38)) = uint16(h)
	*(*uint8)(unsafe.Add(b, uint32(a)+60)) = uint8(e)
	*(*uint8)(unsafe.Add(b, uint32(a)+34)) = uint8(e)
	d = 72340172838076673
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	if l1&32 != 0 {
		goto b
	}
c:
	m.StepsLeft = c - 1
	i = Fn3542(m, l0, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 256
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
b:
	base.MemoryFill(m, a+127, int32(1), int32(129))
	goto c
}
func Fn3563(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, p, d, j, F, q, c, r, G, H, I, J, K, L, s, t int32
	var u, N, g, k, O, v, w, x, y, l, z, n, e, f, h, A int32
	var P, B, C, D, Q, E, o int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	p = l0 + 16
	d = p
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = d - p
	F = base.B2i32(uint32(i) <= uint32(j))
	if uint32(i) <= uint32(j) {
		goto a
	}
	q = 1
	c = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	r = 255
	if base.B2i32(uint32((c-48)&r) < 10)|base.B2i32(uint32((c|32-97)&r) < 26) != 0 {
		o = q
		goto c
	}
	G = 8949213
	H = int32(*(*uint8)(unsafe.Add(b, _consts[50])))
	if H == c&255 {
		goto e
	}
	I = 8949214
	J = int32(*(*uint8)(unsafe.Add(b, _consts[51])))
	if J == c&255 {
		e = I
		f = 16
		goto b
	}
	K = 8949215
	L = int32(*(*uint8)(unsafe.Add(b, _consts[52])))
	if L == c&255 {
		e = K
		f = 15
		goto b
	}
	s = 14
	t = 8949216
	u = c & 255
	N = int32(*(*uint8)(unsafe.Add(b, _consts[53])))
	if base.B2i32(u == N)|0 == 0 {
		goto f
	}
	z = t
	n = s
g:
	if n == 0 {
		goto h
	}
	e = z
	f = n
b:
	h = e
	A = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if c&255 == P {
		goto j
	}
	B = 1
	C = A - B
	if C != 0 {
		h = h + B
		A = C
		goto i
	}
h:
	D = 0
k:
	if D != 0 {
		o = q
		goto c
	}
	if base.B2i32(c != 37)|base.B2i32(uint32(i-3) < uint32(j)) != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if 9 < uint32((Q-48)&255) {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if base.B2i32(uint32(E-48) < 10)|base.B2i32(uint32(E|32-97) < 6) == 0 {
		goto a
	}
	o = 3
c:
	d = d + o
	goto d
l:
	m.StepsLeft = a
	return F
a:
	goto l
e:
	e = G
	f = 17
	goto b
f:
	g = t
	k = s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(g)))
	v = O ^ u*16843009
	w = -2139062144
	if (16843008-v|v)&w != w {
		e = g
		f = k
		goto b
	}
	x = 4
	y = g + x
	l = k - x
	if 3 < uint32(l) {
		g = y
		k = l
		goto m
	}
	z = y
	n = l
	goto g
j:
	D = h
	goto k
}
func Fn3871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var e, j, f, g, h, a, d, k, l, n, o, p, i int32
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[54])))
	if j == e {
		goto b
	}
	i = l2<<8 + l1<<16 + l3 + l4<<24
c:
	m.StepsLeft = c
	return i
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = 0
	if g < f {
		goto d
	}
	h = g
e:
	a = l0 + 6200
	d = e
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d == h {
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(a-3112)))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a-6184)))
	if l != l1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(a-5160)))
	if n != l2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a-4136)))
	if o != l3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(a)))
	if p == l4 {
		i = d
		goto c
	}
a:
	a = a + 4
	d = d + 1
	goto f
d:
	h = f
	goto e
g:
	m.StepsLeft = c
	return -1
}
func Fn3934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, d, Q, R, S, q, r, T, s, i, U, V, W, X, t int32
	var g, Y, Z, aa, ab, u, v, ac, w, j, ad, ae, af, ag, x, h int32
	var ah, y, z, e, A, B, C, D, k, E, ai, aj, l, n, F, G int32
	var H, I, J, K, o, L, N, p, O, f int32
	P = m.G0
	c = P - 32
	m.G0 = c
	d = 1
	m.StepsLeft = b - 1
	Q = Fn3947(m, l0, c+28, d, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Z = Fn3947(m, l1, c+24, 2, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if e != A {
		goto i
	}
	C = 0
	D = C - e
	if D < e {
		goto j
	}
	k = D
k:
	E = k<<2 - 4
	ai = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	l = aj + E
	n = E + ai
	F = k + 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F - 1
	if G <= 0 {
		o = C
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = 4
	if H == I {
		l = l - J
		n = n - J
		F = G
		goto l
	}
	if uint32(H) < uint32(I) {
		goto n
	}
	K = -1
o:
	o = K
m:
	L = 0
	if e < L {
		goto p
	}
	N = o
q:
	p = N
r:
	O = 0
	f = base.B2i32(O < p) - base.B2i32(p < O)
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
g:
	S = *(*int32)(unsafe.Add(a, _consts[55]))
	if S != 0 {
		f = d
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if q == 10 {
		goto s
	}
	s = l0
	i = q
t:
	switch i {
	case 0:
		t = 8631125
		goto e
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	X = Fn9610(m, i)
	a = m.M
	b = m.StepsLeft
	g = X
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn12114(m, 8609147, c+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = d
	goto b
s:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	i = T
	goto t
e:
	g = t
	goto c
v:
	t = 8679773
	goto e
u:
	g = 8694171
	goto c
w:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g = W + 16
	goto c
h:
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	if ab != 0 {
		f = d
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u == 10 {
		goto x
	}
	w = l1
	j = u
y:
	switch j {
	case 0:
		x = 8631125
		goto f
	default:
	case 2:
		goto z
	case 3:
		goto A
	case 8:
		goto B
	}
	m.StepsLeft = b - 1
	ag = Fn9610(m, j)
	a = m.M
	b = m.StepsLeft
	h = ag
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn12114(m, 8609147, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = d
	goto b
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	j = ac
	goto y
f:
	h = x
	goto d
A:
	x = 8679773
	goto f
z:
	h = 8694171
	goto d
B:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	h = af + 16
	goto d
i:
	if A < e {
		goto C
	}
	B = -1
D:
	p = B
	goto r
C:
	B = 1
	goto D
j:
	k = e
	goto k
n:
	K = 1
	goto o
p:
	N = L - o
	goto q
}
func Fn3991(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, i, v, j, d, w, x, k, y, l, n, z, o, f int32
	var A, B, C, D, p, e, E, g, h, q, F, G, r, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto e
	}
	d = l0 + 48
	m.StepsLeft = b - 1
	w = Fn3954(m, d, c+12, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	k = 1
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	if y != 0 {
		g = d
		h = k
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 10 {
		goto g
	}
	o = d
	f = l
h:
	switch f {
	case 0:
		p = 8631125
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
	D = Fn9610(m, f)
	a = m.M
	b = m.StepsLeft
	e = D
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8609154, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = d
	h = k
c:
	q = 0
	m.StepsLeft = b - 1
	Fn9615(m, 1, h, q, q, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(s < r) - base.B2i32(r < s)
	goto l
e:
	i = 1
	m.StepsLeft = b - 1
	Fn9614(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		j = 0
		g = j
		h = j
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	f = z
	goto h
d:
	e = p
	goto b
j:
	p = 8679773
	goto d
i:
	e = 8694171
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e = C + 16
	goto b
}
func Fn4204(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, d, e, o, f, g, p, q, r, s int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	m.StepsLeft = b - 1
	k = Fn9652(m, i, 8865383, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = 16
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = *(*int32)(unsafe.Add(a, uint32(d-g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, e, f+g, p)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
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
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8424344, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4208(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, f int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[56]))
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
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if n == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	s = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if s != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8651082, f)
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
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9621(m, 1, 8424344, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4210(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, c, e, n, o, p, d, q, r, s, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn11438(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	k = *(*int32)(unsafe.Add(b, _consts[57]))
	l = *(*int32)(unsafe.Add(b, _consts[58]))
	c = l
	e = k * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o)+44)))
	if p&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c+20)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if q&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn9681(m, l1, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	f = 24
	c = c + f
	e = e - f
	goto e
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9613(m)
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
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r + 1
	goto g
}
func Fn4312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, i, j, k, l, n, o, p, q, f, d int32
	var g float64
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[55]))
	if i != 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[59]))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if 0 < k {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, c, l0, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		d = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if p == 5 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11856(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f < 0 {
		goto c
	}
	d = base.B2i32(f != 0)
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	d = -1
	goto a
d:
	g = *(*float64)(unsafe.Add(b, uint32(c)))
	if base.F64_lt(g, float64(0)) != 0 {
		goto c
	}
	d = base.F64_gt(g, float64(0))
	goto a
}
func Fn4331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, j, k, l, e, n, o, p, c, q, f, r, g, h, s int32
	var t, u, v, w int32
	d = l0 - 8
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = g
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	j = 75659200
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[47])) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	n = *(*int32)(unsafe.Add(a, _consts[48]))
	if e == n {
		goto d
	}
	c = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = q + 16
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	r = *(*int32)(unsafe.Add(a, _consts[47]))
	h = (r - f) >> 4
	goto c
d:
	m.StepsLeft = b - 1
	Fn11394(m, j)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[47]))
		c = p
		goto e
	}
f:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	v = Fn11751(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	m.StepsLeft = b
	return v
}
func Fn4388(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, c, k, l, n, o, e, p, q, r, f, s, g, h, t int32
	var u, v, i int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	m.StepsLeft = a - 1
	Fn4267(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(b, _consts[61]))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	if n == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = a - 1
	p = Fn9653(m, l, e, 8882372, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	Fn4267(m, f-32)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(f-24)))
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn22427(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	i = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = a - 1
	Fn12112(m, h, 8549373, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	i = 3
	goto g
}
func Fn4408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, c, n, o, d, g, h, p, i, j, k, q, r, s, t int32
	var u, v, w, e int32
	_ = q
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if f < n {
		e = f
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn26287(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn11434(m, l0, l1, o)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		e = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if g == 10 {
		goto c
	}
	i = d
	j = g
d:
	if j&255 != 4 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	e = w
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	i = h + 8
	j = p
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	k = 0
	m.StepsLeft = a - 1
	q = Fn12087(m, c+12, k, 9030899, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4274(m, l2, 1, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn9527(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = k
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn4533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, k, l, n, o, e, p, q, r, f, s, g, h, t int32
	var u, i int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	Fn4267(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if n == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	p = Fn9653(m, l, e, 8882372, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4267(m, f-16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(g)+240)))
	if u != 0 {
		goto f
	}
	i = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = c + 16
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
	Fn12112(m, h, 8565813, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	i = 3
	goto g
}
func Fn4616(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, g, q, d, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
	m.StepsLeft = b - 1
	Fn4267(m, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4267(m, g-16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if d == 0 {
		goto d
	}
	e = d + 48
	i = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if i&65280 == 0 {
		c = e
		goto b
	}
	if i&255 == 10 {
		goto e
	}
	f = e
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	c = f
b:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	h = 0
	m.StepsLeft = b - 1
	Fn12112(m, h, 8539246, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto b
	}
	f = k
	goto f
}
func Fn4667(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, o, g, h, p, i, q, j, c, k, r, s, t, u int32
	var l int32
	var v, w, n int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	e = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if e <= 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+48))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f+e<<1-2))))
	if 55295 < uint32(o) {
		goto a
	}
	g = 1
	h = e - g
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f+h<<(uint(g)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = p
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if k <= r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	m.StepsLeft = b - 1
	w = m.T0[t].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	n = w
e:
	l = base.I32_wrap_i64(n)
f:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b - 1
	i = Fn23295(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = i
	j = -1
	if i == j {
		l = j
		goto f
	}
	goto c
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	n = v + base.I64_extend_i32_u(k)
	goto e
}
func Fn4668(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, l, n, f, o, p, g, q, h, d, i, r, s, t, u int32
	var j int32
	var v, w, k int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l <= e {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f = n + e<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 55295 < uint32(o) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e + 1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = p
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	i = *(*int32)(unsafe.Add(a, uint32(d)+40))
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if i <= r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+52))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	m.StepsLeft = b - 1
	w = m.T0[t].(func(*base.Module, int32) int64)(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	k = w
e:
	j = base.I32_wrap_i64(k)
f:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b - 1
	g = Fn23294(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = g
	h = -1
	if g == h {
		j = h
		goto f
	}
	goto c
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+32))
	k = v + base.I64_extend_i32_u(i)
	goto e
}
func Fn4758(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, f, u, i, n, o, v, d, w, p, g, x, y, z, A int32
	var B, c, h, C, D, E, j, F, k, q, r, G, H, s, l, I int32
	var J, K, L int32
	m.StepsLeft = b - 1
	Fn11815(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = l0 - 16
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	Fn4267(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto f
g:
	u = m.G0
	i = u - 16
	m.G0 = i
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	o = i + 12
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v <= n {
		goto k
	}
l:
	h = 0
c:
	if h != 0 {
		goto m
	}
n:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto h
k:
	if f == 0 {
		goto o
	}
	d = 3
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w != 944111087 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p == 0 {
		h = f
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 944111087 {
		c = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if y != 2 {
		c = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if z != 0 {
		c = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if A != 0 {
		c = d
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if B == 0 {
		h = f
		goto c
	}
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	goto l
o:
	c = 1
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto n
i:
	F = m.G0
	k = F - 16
	m.G0 = k
	q = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	r = k + 12
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G <= q {
		goto p
	}
q:
	l = 0
r:
	if l != 0 {
		goto s
	}
d:
	m.G0 = k + 16
	goto j
p:
	if j != 0 {
		goto t
	}
	s = 1
u:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	goto q
t:
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if H == 657779934 {
		l = j
		goto r
	}
	s = 3
	goto u
s:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn4782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, d, i, k, e, l, n, f, o, p, g, q, r, h, s int32
	var t int32
	j = m.G0
	b = j - 48
	m.G0 = b
	d = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if k&d == 0 {
		g = i
		goto a
	}
	m.StepsLeft = c - 1
	e = Fn9560(m)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, e, n, int32(156))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if o&64 != 0 {
		g = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	g = e
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	m.StepsLeft = c - 1
	Fn10210(m, g, q, r, h, 3, b, h, h)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[55]))
		m.G0 = b + 48
		m.StepsLeft = c
		return base.B2i32(t == 0)
	}
b:
	m.StepsLeft = c
	return 0
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, o, e, p, q, k, l, n, f, g, h, r, s, i int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-l3) < uint32(c) {
		goto a
	}
	j = l3 + c + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if uint32(o) < uint32(j) {
		goto b
	}
	k = c
	l = d
c:
	n = k + l
	f = l3
	g = l2
	h = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto e
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+n))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + l3
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	e = Fn4908(m, l1, d, j)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = q
	l = e
	goto c
f:
	m.StepsLeft = b
	return
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(s)
	i = 1
	f = f - i
	g = g + i
	h = h + i
	goto d
}
func Fn4931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, i, e, n, f, o, g, c, h, p int32
	j = l4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = k + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l) <= uint32(d) {
		goto b
	}
	c = d
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	h = c
d:
	if h != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	h = 0
	goto d
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = d - i
	n = base.I32_div_s(e, int32(12))
	if 4294966271 < uint32(n) {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn5526(m, i, e+12288)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	g = e + f
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g + 12288
	c = g
	goto c
g:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	goto f
}
func Fn5064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, p, d, q, e, c, f, r, g, s, t, u, h int32
	var v, i, w, x, j, y, z int32
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	p = base.I32_rem_u_s(l, o)
	d = p << 2
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(d+q)))
	if e != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn5065(m, l0, x, l2, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		*(*int32)(unsafe.Add(b, uint32(z+d))) = j
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
d:
	c = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if 17 <= uint32(f) {
		goto f
	}
	g = c
g:
	if l3 != f {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, g, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
c:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	i = Fn5065(m, l0, v, l2, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i
	m.StepsLeft = a
	return i
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	g = r
	goto g
b:
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if h != 0 {
		c = h
		goto e
	}
	goto c
	goto c
}
func Fn5072(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, e, j, k, l, n, d, f, g int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+80))
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e != 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if l0 == l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if n != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	j = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g
	goto h
}
func Fn5421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[64])))
	if e != 255 {
		goto a
	}
	if c == 35 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
c:
	d = l1
d:
	m.StepsLeft = b
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 22001230
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3725
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f + (g ^ -1)
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = h + (i ^ -1)
	m.StepsLeft = b - 1
	j = Fn5347(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if j != 0 {
		d = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3726
	m.StepsLeft = b
	return l1 + 1
e:
	m.StepsLeft = b
	return 0
}
func Fn5469(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var f, g, h, d, e, p, q, a, i, j, k, l, n, o int32
	f = 0
	g = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(c, uint32(g)+8))
	d = f
	e = f
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == h {
			break
		}
		p = *(*int32)(unsafe.Add(c, uint32(g)))
		q = *(*int32)(unsafe.Add(c, uint32(p+e)))
		a = *(*int32)(unsafe.Add(c, uint32(q)+4))
		i = a - 142
		if int32(1)<<(uint(i)%32)&61451 != 0 {
			j = base.B2i32(uint32(i) <= 15)
		} else {
			j = 0
		}
		if j != 0 {
			break
		}
		k = a - 179
		if int32(1)<<(uint(k)%32)&1251 != 0 {
			l = base.B2i32(uint32(k) <= 10)
		} else {
			l = 0
		}
		if l != 0 {
			break
		}
		n = a - 31
		if int32(1)<<(uint(n)%32)&4202497 != 0 {
			o = base.B2i32(uint32(n) <= 22)
		} else {
			o = 0
		}
		if base.B2i32(a == 101)|base.B2i32(a == 113)|o != 0 {
			break
		}
		d = d + 1
		e = e + 4
		continue
		break
	}
	m.StepsLeft = b
	return base.B2i32(uint32(d) < uint32(h))
}
func Fn5473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, d, j, e, c, f, u, v, k, w, g, h, i, l, n int32
	var o, x, p, y, z, q, A, B, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(b, uint32(s)+96))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d != 37 {
		goto d
	}
	j = 0
e:
	if 36 < uint32(d) {
		goto f
	}
	e = d*40 + 21818224
g:
	c = -696
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+20))
	u = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[65])))
	if f != u {
		goto b
	}
	if 17 <= uint32(f) {
		goto i
	}
	k = e
j:
	w = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[66])))
	g = k
	h = w
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	l = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(i == l)|base.B2i32(i != n) == l {
		goto l
	}
	if base.B2i32(i == n) == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[67])))
	m.StepsLeft = a - 1
	p = Fn5068(m, t, x, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if p != 0 {
		goto m
	}
	q = 1
n:
	if q != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	A = Fn5457(m, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	r = A
p:
	m.StepsLeft = a
	return r
d:
	j = d
	goto e
f:
	e = j
	goto g
a:
	q = 0
	goto n
m:
	z = *(*int32)(unsafe.Add(b, uint32(p)+28))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = z
	goto a
b:
	c = c + 12
	goto h
i:
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	k = v
	goto j
l:
	o = 1
	g = g + o
	h = h + o
	goto k
c:
	m.StepsLeft = a
	return 0
o:
	r = 1
	goto p
}
func Fn5549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, j, k, e, d, f, g, l, n, h, o, p, q, r, s int32
	var t, B, u, v, C, w, D, E, x, F, y, z, G, H, i int32
	_ = G
	A = m.G0
	c = A - 16
	m.G0 = c
	if l1 != 4 {
		goto a
	}
	j = 8484095
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if k == 0 {
		goto d
	}
	e = l0 + 1
	d = j
	f = 3
	g = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(f == l)|(base.B2i32(g != n)|base.B2i32(n == l)) != 0 {
		q = d
		r = g
		goto f
	}
	h = 1
	o = d + h
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if p != 0 {
		e = e + h
		d = o
		f = f - h
		g = p
		goto e
	}
	q = o
	r = 0
f:
	s = q
	t = r
g:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if t-B != 0 {
		goto a
	}
	u = 1
	m.StepsLeft = a - 1
	v = Fn9604(m, u, 4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(v))) = 22940228
	y = v
	z = u
h:
	G = 75567876
	H = *(*int32)(unsafe.Add(b, _consts[68]))
	m.StepsLeft = a - 1
	Fn26301(m, H)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[69])) = z
	*(*int32)(unsafe.Add(b, _consts[68])) = y
	i = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	w = -1
	m.StepsLeft = a - 1
	D = Fn5560(m, l0, l1, c+12, c+8, 1, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		i = w
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if x == 0 {
		i = w
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	y = F
	z = x
	goto h
d:
	s = j
	t = 0
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn5552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, e, h, p, D, E, q, r, s, i, f, F, t, d, j int32
	var g, u, v, G, H, w, x, y, k, l, z, A, B, C, n int32
	o = 0
	if l2 != -1 {
		goto g
	}
	d = l0
	j = 0
	g = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u == 0 {
		n = g
		goto a
	}
	if j == 0 {
		goto i
	}
	A = j
	B = g
j:
	C = 1
	d = d + C
	j = A - C
	g = B
	goto h
a:
	m.StepsLeft = b
	return n
b:
	n = 0
	goto a
g:
	c = l0
	e = l2
	h = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		n = h
		goto a
	}
	if l3 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if p != 0 {
		goto l
	}
	q = 2
	r = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if r&q != 0 {
		i = q
		goto d
	}
	s = 4
	if r&s != 0 {
		i = s
		goto d
	}
c:
	i = 1
d:
	f = i
m:
	if uint32(e) < uint32(f) {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if F == l1&255 {
		goto n
	}
	t = h
o:
	c = c + f
	e = e - f
	h = t
	goto k
l:
	if c == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+D))))
	f = E
	goto m
n:
	t = c
	goto o
i:
	if l3 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if v != 0 {
		goto p
	}
	w = 2
	x = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if x&w != 0 {
		k = w
		goto f
	}
	y = 4
	if x&y != 0 {
		k = y
		goto f
	}
e:
	k = 1
f:
	l = k
q:
	if l == 0 {
		goto b
	}
	if l1&255 == u {
		goto r
	}
	z = g
s:
	A = l
	B = z
	goto j
p:
	if d == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v+G))))
	l = H
	goto q
r:
	z = d
	goto s
}
func Fn5591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, s, b, n, o, d, t, p, u, e, f, g, h, i, j, k int32
	var q, v, w, r, x int32
	l = 0
	s = m.G0
	b = s - 528
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0 + 16
	n = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l
	o = n
	d = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto e
	}
	m.G0 = b + 528
	m.StepsLeft = a
	return d
f:
	x = *(*int32)(unsafe.Add(c, uint32(b)+8))
	o = x
	d = g
	goto d
e:
	t = *(*int32)(unsafe.Add(c, uint32(l1)+32))
	m.StepsLeft = a - 1
	p = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+8, b+16, 128, b+4)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	e = p
	f = b + 12 + p<<2
	g = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(c, uint32(f)))
	if uint32(h) < 4352 {
		goto a
	}
	i = 126
	j = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(j) {
		goto a
	}
	k = int32(uint32(i+j) >> 1)
	q = k << 3
	v = *(*int32)(unsafe.Add(c, uint32(q)+uint32(_consts[70])))
	if uint32(h) < uint32(v) {
		i = k
		goto b
	}
	w = *(*int32)(unsafe.Add(c, uint32(q)+uint32(_consts[71])))
	if uint32(h) <= uint32(w) {
		goto i
	}
	j = k + 1
	goto b
g:
	m.StepsLeft = a
	return 0
c:
	e = e - 1
	f = f - 4
	g = r + g
	goto h
a:
	r = 1
	goto c
i:
	r = 2
	goto c
}
func Fn5757(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, l, n, o, p, q, r, s, t, e, c int32
	var u, v, w, x, f, y, z, A int32
	_, _, _, _, _ = i, n, r, w, z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d&65280 != 0 {
		goto d
	}
	e = d
e:
	if e&255 != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(c != 35)&base.B2i32(9 < uint32(c-48)) != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto f
	}
c:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, 27, g)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 40, k)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, 66, p)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
		e = t
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	z = m.T0[f].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5763(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, s, e, b, f, g, i, k, l, n, h, t, u, v, w, x int32
	var y, j, z, A, B, C, D, o, E, F, c, p, q, G, H, I int32
	var J, K, L, N, O, P, Q int32
	_, _, _ = G, K, P
	r = 0
	s = m.G0
	e = s - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if b != 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
b:
	m.G0 = e + 16
	m.StepsLeft = d
	return 0
f:
	f = e + 15
	g = 0
	i = 1
	k = 92
	if base.B2i32(i|(base.B2i32(b == k)|base.B2i32(b == 39)|(base.B2i32(b == 34)|base.B2i32(uint32(k) < uint32(b-33)))) == g)|(base.B2i32(i|base.B2i32(25 < uint32(b&-33-65)) == g)|base.B2i32(i|base.B2i32(9 < uint32(b-48)) == g)) == g {
		goto h
	}
	c = b + 65248
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3888
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if p != 0 {
		goto i
	}
	q = l0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q
	m.StepsLeft = d - 1
	G = Fn5764(m, c, l1)
	a = m.M
	d = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3889
	if l0|p != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = d - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 0, I)
	a = m.M
	d = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto b
h:
	if 1|base.B2i32(b != 32) == 0 {
		goto k
	}
	l = b - 65377
	n = base.B2i32(62 < uint32(l))
	if n|0 == 0 {
		goto l
	}
	if n|1 == 0 {
		goto m
	}
	o = base.B2i32(62 < uint32(l))
	if o|0 == 0 {
		goto n
	}
	if o|1 != 0 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))))
	c = F | 12288
	goto a
k:
	c = 12288
	goto a
o:
	c = b
	goto a
l:
	h = b - 65376
	if 62 < uint32(l0-65377) {
		goto d
	}
	if l0 == 65438 {
		goto p
	}
	if base.B2i32(l0 != 65439)|base.B2i32(4 < uint32(b-65418)) == 0 {
		w = 1
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
		x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))))
		c = x + 12290
		goto a
	}
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))))
	c = y | 12288
	goto a
p:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) == 0 {
		goto q
	}
	if h != 19 {
		goto d
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	c = 12532
	goto a
q:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))))
	c = u + 12289
	goto a
m:
	j = b - 65376
	if 62 < uint32(l0-65377) {
		goto e
	}
	if l0 == 65438 {
		goto r
	}
	if base.B2i32(l0 != 65439)|base.B2i32(4 < uint32(b-65418)) == 0 {
		B = 1
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(B)
		C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
		c = C + 12290
		goto a
	}
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
	c = D | 12288
	goto a
r:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) != 0 {
		goto e
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
	c = A + 12289
	goto a
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))))
	c = E | 12288
	goto a
i:
	q = 0
	goto j
c:
	m.StepsLeft = d
	return 0
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = d - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 0, N)
	a = m.M
	d = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn5767(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, j, k, l, e, n, o, p, q, r, s, t, u, v int32
	var w, x, y, d, g, z, A, B, c int32
	_ = A
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	f = h << 8
	if f == 0 {
		goto c
	}
	if f == 1280 {
		goto d
	}
	e = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 27, n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		c = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 40, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		c = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 66, v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		c = e
		goto b
	}
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == d {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	A = m.T0[g].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = d
b:
	m.StepsLeft = b
	return c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, 15, i)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 <= k {
		goto c
	}
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
}
func Fn5897(m *base.Module, l0 int32) int32 {
	var b, c, d, e, f, g, h, a int32
	b = l0 - 65
	if uint32(b&255) < 26 {
		a = b
		goto a
	}
	if uint32((l0-97)&255) <= 25 {
		goto c
	}
	if uint32((l0-48)&255) <= 9 {
		goto d
	}
	switch l0 - 43 {
	case 0:
		a = 62
		goto a
	default:
	case 2:
		goto e
	case 4:
		goto f
	}
	c = 253
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(l0))%64)))&base.B2i32(uint32(l0) < 64) != 0 {
		a = c
		goto a
	}
	d = l0 - 33
	if int32(1)<<(uint(d)%32)&-1140850113 != 0 {
		goto g
	}
	e = 0
h:
	if e != 0 {
		goto b
	}
	f = l0 - 91
	if base.B2i32(uint32(f) <= 5)&base.B2i32(f != 1)|base.B2i32(uint32(l0-123) < 3) != 0 {
		goto b
	}
	g = 0
i:
	if g|base.B2i32(l0 == 0) != 0 {
		a = c
		goto a
	}
	if 0 <= base.I32_extend8_s(l0) {
		goto j
	}
	h = -1
k:
	a = h
a:
	return a & 255
c:
	a = l0 - 71
	goto a
d:
	a = l0 + 4
	goto a
e:
	a = 252
	goto a
f:
	a = 63
	goto a
b:
	g = 1
	goto i
g:
	e = base.B2i32(uint32(d) <= 31)
	goto h
j:
	h = -2
	goto k
}
func Fn5956(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, i, j, f, k, g, l, c, n, o, h, p, q, r, s int32
	var t int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if e == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if i&64 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	f = j - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	if f != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9527(m, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if g != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if c == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	h = o - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11498(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if q&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11835(m, d, 0)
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
	if t == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9527(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn26301(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, k, f, l, n, o, d, p, q, g, h, r, i, s int32
	var t, u int32
	var v int64
	c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	e = 75659200
	j = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[47])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if k != 0 {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (s - i) >> 4
	m.StepsLeft = b - 1
	t = Fn11751(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	l = *(*int32)(unsafe.Add(a, _consts[48]))
	if f == l {
		goto e
	}
	d = f
f:
	v = *(*int64)(unsafe.Add(a, uint32(c)+72))
	p = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = q + 16
	goto d
e:
	m.StepsLeft = b - 1
	Fn11394(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[47]))
		d = o
		goto f
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn6103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, f, g, h, j, d, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_, _, _, _, _ = l, o, q, s, u
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if base.B2i32(l0 == e)|base.B2i32(l2 == e) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if f == 0 {
		goto b
	}
	g = l2 + 16
	m.StepsLeft = a - 1
	h = Fn6278(m, l0, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = 0
	k = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	m.StepsLeft = a - 1
	l = Fn6104(m, l0, h, 8630179, d, g, k, l1, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1735166787606
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8760981
	m.StepsLeft = a - 1
	o = Fn9287(m, 0, c+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn9291(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn9169(m, 9057162, 81)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn9169(m, 8931877, 31)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn6108(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, e, f, p, q, r, s int32
	var t int32
	_ = q
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	m.StepsLeft = c - 1
	i = Fn9652(m, h, 8638073, b+16)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn6214(m)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	n = Fn6220(m, l, b+40)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	e = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = c - 1
	q = Fn10180(m, p, 0, 8534218, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	Fn9527(m, s)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 2
	goto d
}
func Fn6131(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, f, l, n, e, o, g, p, q, h, c, d, r, i, s int32
	_ = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(f-n)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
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
c:
	o = *(*int32)(unsafe.Add(a, _consts[77]))
	g = 0
	m.StepsLeft = b - 1
	p = Fn10180(m, o, g, 8465444, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	d = Fn9575(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(s)
	goto e
f:
	base.MemoryCopy(m, i, h, c)
	goto g
}
func Fn6134(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, l, n, f, o, g, p, q, h, c, d, r, i, s int32
	_ = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(e-n)))
	if f == 0 {
		goto c
	}
	h = f + 20
	m.StepsLeft = b - 1
	c = Fn26287(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn9575(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(s)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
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
c:
	o = *(*int32)(unsafe.Add(a, _consts[77]))
	g = 0
	m.StepsLeft = b - 1
	p = Fn10180(m, o, g, 8465444, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn6172(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, f, k, l, e, c, g, d, n, o, h, p, q, r, s int32
	var t int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = f - l
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto b
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	if g&32 != 0 {
		goto e
	}
	if g&256 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = r - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn6195(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9613(m)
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
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b
	return
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto g
}
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var R, h, F, c, G, q, r, d, s, S, H, i, t, T, U, j int32
	var u, V, W, k, X, I, J, Y, v, e, f, w, Z, K, l, x int32
	var aa, ab, n, y, ac, ad, g, z, A, L, ae, af, B, C, N, ag int32
	var ah, D, E, ai, O, P, Q, o, aj, p int32
	R = m.G0
	h = R - 16
	m.G0 = h
	if l2 != 4097 {
		p = -1
		goto a
	}
	F = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = h + 8
	q = c + 32
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(d) < uint32(r) {
		goto j
	}
	s = d
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = S & 4
	if H != 0 {
		goto l
	}
	j = d
	u = d*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+u))))
	if W != 0 {
		k = j
		goto e
	}
	j = j + 1
	u = u + 24
	goto m
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
c:
	if v == 3 {
		p = F
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(f) < uint32(e) {
		goto n
	}
	w = f
o:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = Z & 4
	if K != 0 {
		goto p
	}
	n = f
	y = f*24 + 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == w {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+y))))
	if ad != 0 {
		g = n
		goto f
	}
	n = n + 1
	y = y + 24
	goto q
j:
	s = r
	goto k
b:
	v = 3
	goto c
e:
	if uint32(r) <= uint32(k) {
		goto b
	}
	if H != 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = X + k*24
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if J != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
t:
	v = 2
	goto c
l:
	i = d
	t = d<<4 | 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+t))))
	if U != 0 {
		k = i
		goto e
	}
	i = i + 1
	t = t + 16
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = J
	v = 1
	goto c
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if 4095 < uint32(ai) {
		p = F
		goto a
	}
	O = 4097
	base.MemoryFill(m, l1, int32(0), O)
	P = 4095
	Q = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(P) <= uint32(Q) {
		goto v
	}
	o = Q
w:
	if o != 0 {
		goto x
	}
y:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+o))) = uint8(aj)
	p = O
	goto a
n:
	w = e
	goto o
d:
	goto g
f:
	if uint32(e) <= uint32(g) {
		goto d
	}
	if K != 0 {
		goto z
	}
	B = g
	C = g*24 + 32
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == e-1 {
		goto h
	}
	N = B + 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+C))))
	if ah == 0 {
		B = N
		C = C + 24
		goto A
	}
	D = N
i:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	goto g
p:
	l = f
	x = f<<4 | 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == w {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+x))))
	if ab != 0 {
		g = l
		goto f
	}
	l = l + 1
	x = x + 16
	goto B
h:
	D = e
	goto i
z:
	z = g
	A = g<<4 + 24
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == e-1 {
		goto h
	}
	L = z + 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+A))))
	if af == 0 {
		z = L
		A = A + 16
		goto C
	}
	D = L
	goto i
v:
	o = P
	goto w
x:
	base.MemoryCopy(m, l1, E+16, o)
	goto y
}
func Fn6251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, k, l, d, n, o, p, q, r, s, t, u, v, w int32
	var x, f, g, y, z, A, B, C, h, D, E, i, F int32
	_ = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if j != 0 {
		goto b
	}
	d = e
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	if n&4 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	t = Fn9448(m, q, r+s, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = w - x
	if uint32(l2) < uint32(f) {
		goto e
	}
	g = f
f:
	m.StepsLeft = b - 1
	y = Fn9435(m, v, l1, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+104))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = B - C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == E {
		goto g
	}
	i = 0
h:
	F = D&65527 | i
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(F)
	m.StepsLeft = b
	return y
b:
	m.StepsLeft = b - 1
	k = Fn6263(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = k
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	p = o | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(p)
	m.StepsLeft = b
	return -1
e:
	g = l2
	goto f
g:
	i = 8
	goto h
}
func Fn6307(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, e, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, f, y, z int32
	_, _, _ = k, q, y
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 24013224
	m.StepsLeft = b - 1
	k = Fn11486(m, e, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	q = Fn11486(m, p, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-4)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(d-8)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, s, t)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	y = Fn10159(m, f, 8795932, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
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
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn6369(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, n, e, o, f, g, p, h, i, j, k, q, r, s int32
	var t, u, v int32
	var w int64
	l = m.G0
	c = l - 16
	m.G0 = c
	d = 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != d {
		goto b
	}
	g = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == 7 {
		goto c
	}
	h = 6
	i = 9
	j = g
	k = 1
d:
	m.StepsLeft = a - 1
	Fn9615(m, i, k, 0, h, j)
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
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	t = Fn11466(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	w = *(*int64)(unsafe.Add(b, uint32(r-16)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = w
	m.StepsLeft = a - 1
	Fn7529(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
b:
	e = 1
	m.StepsLeft = a - 1
	Fn9614(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn6411(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, f, g, n, o, p, e, q, r int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn9652(m, i, 8882372, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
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
	f = d - 32
	g = d - 12
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 2
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(d-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	r = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	goto d
e:
	m.StepsLeft = b - 1
	Fn12037(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6481(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, l, n, f, o, p, g, q, r int32
	var s int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if p&32 != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	if l == n {
		goto a
	}
	goto h
i:
	s = *(*int64)(unsafe.Add(a, uint32(g-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	Fn6435(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g-9))))
	if q&32 == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn6483(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, l, n, f, o, p, g, q, r int32
	var s int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if p&32 != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[79]))
	if l == n {
		goto a
	}
	goto h
i:
	s = *(*int64)(unsafe.Add(a, uint32(g-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	Fn6435(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g-9))))
	if q&32 != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn6529(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, g, t, u, h, v, w, x, y, i int32
	var z, A, j, e, B, k, C, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	q = Fn9652(m, p, 8870543, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if d == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	x = Fn11435(m, d+44, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, _consts[80]))
	if d != z {
		f = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	j = *(*int32)(unsafe.Add(a, uint32(A)+100))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e != B {
		f = 0
		goto c
	}
	k = 16
	m.StepsLeft = b - 1
	C = Fn11894(m, i+k, e, j+k, e)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(C == 0)
c:
	if f != 0 {
		goto f
	}
	l = 2
g:
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[55]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn12112(m, h, 8466022, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	if t == u {
		goto b
	}
	goto j
e:
	n = 3
	goto h
f:
	l = 3
	goto g
}
func Fn6540(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, l, e, n, o, f, g, p, c, q, r, h int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	j = Fn9661(m, l2, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(d-16))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d-12))) = l
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n&64 != 0 {
		f = 6
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
		f = 262
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		h = 6
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
		h = 262
	}
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = h
	m.StepsLeft = b
	return
}
func Fn6552(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, y, d, j, z, A, k, B, C, D, e, E int32
	var l, n, h, i, o, p, F, G, q, f, r, g, s, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	w = Fn9652(m, v, 8579647, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(y-16)))
	if d == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if d != e {
		goto e
	}
f:
	t = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, _consts[55]))
	if j != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn12112(m, k, 8466022, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = *(*int32)(unsafe.Add(a, _consts[79]))
	if z == A {
		goto a
	}
	goto i
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if E&1 != 0 {
		goto j
	}
	q = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(f == d)
	if f == d {
		g = r
		goto b
	}
	if f != 0 {
		q = f
		goto k
	}
	g = r
b:
	s = g
l:
	if s == 0 {
		t = 2
		goto g
	}
	goto f
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if l == 0 {
		goto m
	}
	n = l + 1
	h = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = n - 1
	o = 0
	p = base.B2i32(i != o)
	if i == o {
		g = p
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+288))
	G = *(*int32)(unsafe.Add(a, uint32(F+h)))
	if G != d {
		n = i
		h = h + 4
		goto n
	}
	g = p
	goto b
m:
	s = 0
	goto l
}
func Fn6611(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, d, e, k, l, f, n, g, c, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8466022, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	if k == l {
		goto b
	}
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn6739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, f, j, k, l, d, n, o, g, p, q, r, e int32
	_, _ = j, p
	h = m.G0
	c = h - 288
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[82]))
	if i == 2 {
		goto d
	}
	d = 1
	n = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	if n != d {
		e = d
		goto b
	}
	if l1 != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	g = c + 32
	m.StepsLeft = a - 1
	p = Fn9305(m, g, 256, 8444733, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6724(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	e = 0
b:
	m.G0 = c + 288
	m.StepsLeft = a
	return e
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	f = c + 32
	m.StepsLeft = a - 1
	j = Fn9305(m, f, 256, 8676542, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6726(m, 2, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return 0
e:
	o = int32(*(*uint8)(unsafe.Add(b, _consts[84])))
	if o&1 == 0 {
		e = d
		goto b
	}
	goto c
	goto c
}
func Fn6743(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, d, q int32
	var r, s int64
	_ = k
	e = *(*int32)(unsafe.Add(a, _consts[42]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+140))
	m.StepsLeft = c - 1
	b = Fn9552(m)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(i)
	r = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	j = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	m.StepsLeft = c - 1
	k = Fn11612(m, b, f)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn9527(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn6755(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, d, k, c, l, f, n, o, p, q, e, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	if i != 2 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if j != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[90]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if k != 7 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(l) < 2 {
		goto f
	}
	m.StepsLeft = b - 1
	f = Fn11466(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		e = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p - 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = q
c:
	m.StepsLeft = b - 1
	Fn11501(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9613(m)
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
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
f:
	e = c
	goto c
}
func Fn6790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, n, o, p, q, r, s, f, g, t, u, c, h, v, w int32
	var i, j, x, d, k, y int32
	if l5 != 16 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	if l&1 == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn12112(m, e, 8617988, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	o = *(*int32)(unsafe.Add(b, _consts[82]))
	if o == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	if q&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6724(m, 8444657)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn6726(m, 2, 8676478)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	if l1 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if s == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 6 {
		goto h
	}
	c = f
i:
	if c == 3 {
		goto j
	}
	i = c
k:
	if i != 4 {
		goto l
	}
	j = 4
	m.StepsLeft = a - 1
	x = Fn11894(m, l1+16, j, 8709958, j)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(x == 0)
e:
	if d != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	Fn9114(m, k, 2, 9051736, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	m.StepsLeft = a
	return 0
f:
	d = 1
	goto e
h:
	g = 6
	m.StepsLeft = a - 1
	t = Fn11894(m, l1+16, g, 8463693, g)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = u
	goto i
j:
	h = 3
	m.StepsLeft = a - 1
	v = Fn11894(m, l1+16, h, 8415618, h)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = w
	goto k
l:
	d = 0
	goto e
}
func Fn6859(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, d, l, n, o, f, g, e, p, q, h, c, r, i, s int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d-32))))
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(d-40)))
	f = *(*int32)(unsafe.Add(b, uint32(o-72)))
	if f != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn12112(m, e, 8769707, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	h = e
h:
	c = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto j
	}
	i = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.StepsLeft = a
	return
b:
	n = *(*int32)(unsafe.Add(b, uint32(d-44)))
	if n != 3 {
		goto e
	}
	goto c
l:
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = q
	goto h
f:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g != 0 {
		goto l
	}
	goto g
m:
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = s
	goto i
j:
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != 1 {
		goto m
	}
	i = 3
	goto k
}
func Fn6954(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, r, f, k, s, t, l, u, v, i, c, d, n, w, x int32
	var g, o, p, y, z, A, h, B, q int32
	j = 0
	m.StepsLeft = a - 1
	e = Fn6926(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	f = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if k&33554432 != 0 {
		goto e
	}
	if k&16777216 != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	l = base.B2i32(t == 8)
g:
	if l != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+24))
	q = B
i:
	m.StepsLeft = a
	return q
c:
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	f = s - 56
	goto d
f:
	l = 1
	goto g
h:
	u = *(*int32)(unsafe.Add(b, uint32(e)+20))
	v = *(*int32)(unsafe.Add(b, uint32(e)+16))
	i = u
	c = j
	d = v
	n = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		q = c
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if w&4 != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+20))
	g = x
	o = d + 24
l:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if p != 12 {
		goto m
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y)+8)))
	if z == 0 {
		h = c
		goto a
	}
	if g == 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if A == 0 {
		h = c
		goto a
	}
b:
	h = c + 1
a:
	i = i - 1
	c = h
	d = o
	n = g
	goto j
k:
	g = n
	o = d + 16
	goto l
m:
	if p != 0 {
		goto b
	}
	h = c
	goto a
}
func Fn7105(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, d, k, f, l, g, h, n, o, p, c, q, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if k == 0 {
		goto c
	}
	g = d - 4096
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	c = h
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8769943, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	n = Fn7070(m, e, d-4168)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	c = p
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn7119(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, e, l, n, g, o, p, q, r, f, h, d, i, s, j int32
	var t, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k + 1
	e = c - -64
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn7005(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l&4096 == 0 {
		goto e
	}
	g = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 46 {
		f = g
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if p == 0 {
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if q != 46 {
		f = g
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	f = base.B2i32(r == 0)
c:
	h = f
g:
	if h != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d != 0 {
		goto h
	}
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if u != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	h = 1
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto i
l:
	m.StepsLeft = b - 1
	Fn26301(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	m.StepsLeft = b - 1
	Fn12037(m, l0+72)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto k
}
func Fn7262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, u, d, v, w, x, y, z, l, A, e, c, B, n, o, j int32
	var k, p, q, C, D, r, f, s, g, t, E, F, G, H, I, h int32
	_, _ = w, G
	i = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(b, uint32(l1)+244))
	m.StepsLeft = a - 1
	w = Fn11635(m, l2, l1, v, 8538304, 11, l0, i, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[55]))
	if y != 0 {
		h = -1
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if z == 8 {
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(d))) = E
	F = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	G = Fn10180(m, F, 0, 8723825, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12037(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = -1
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
d:
	l = 0
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(A)+16))
	c = *(*int32)(unsafe.Add(b, _consts[94]))
	if e == c {
		h = l
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if B&1 != 0 {
		goto f
	}
	r = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(f == c)
	if f == c {
		g = s
		goto c
	}
	if f != 0 {
		r = f
		goto g
	}
	g = s
c:
	t = g
h:
	if t != 0 {
		h = l
		goto b
	}
	goto e
f:
	n = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if n == 0 {
		goto i
	}
	o = n + 1
	j = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = o - 1
	p = 0
	q = base.B2i32(k != p)
	if k == p {
		g = q
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+288))
	D = *(*int32)(unsafe.Add(b, uint32(C+j)))
	if D != c {
		o = k
		j = j + 4
		goto j
	}
	g = q
	goto c
i:
	t = 0
	goto h
}
func Fn7284(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, f, d, g, o, h, p, e, q, r int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn9652(m, k, 8870543, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = j - 8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn9527(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto d
e:
	m.StepsLeft = b - 1
	Fn26301(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	goto g
}
func Fn7312(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, f, l, n, o, e, p, q, r, g, s int32
	var t, u, v, w, x, y int32
	_, _ = p, v
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if k == -1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(d-120)))
	o = *(*int32)(unsafe.Add(b, uint32(d-104)))
	e = 0
	m.StepsLeft = a - 1
	p = Fn11635(m, n, o, e, 8614574, 11, c, e, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if r == 0 {
		goto b
	}
	g = c + 16
	m.StepsLeft = a - 1
	Fn9719(m, d-40, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	m.StepsLeft = a - 1
	v = Fn9662(m, l1, u, 2, c, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12037(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12037(m, g)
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
c:
	m.StepsLeft = a - 1
	Fn9613(m)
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
	f = 0
	m.StepsLeft = a - 1
	Fn12112(m, f, 8793079, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7361(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, f, l, n, o, p, q, r, g, s, e, t int32
	var u, h, v, w, x int32
	_, _ = q, t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = d - 48
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	g = d - 40
	s = *(*int32)(unsafe.Add(a, _consts[96]))
	e = 0
	m.StepsLeft = b - 1
	t = Fn9662(m, g, s, e, e, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	v = *(*int32)(unsafe.Add(a, uint32(h)+256))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, h, g, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-24))) = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[95]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	q = Fn10180(m, p, 0, 8751592, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7372(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, l, f, n, o, g, p, q, r, s, t, u int32
	var v, h, w, x, y, z, e int32
	_, _ = s, y
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	d = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 2
	n = *(*int32)(unsafe.Add(a, _consts[55]))
	if n|base.B2i32(d == 0) != 0 {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if g != 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn11486(m, x, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	e = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[55]))
	if q != 0 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn9684(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	goto e
}
func Fn7670(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, n, f, o, g, h, p, i, q, r, j, s, c, k, l int32
	var t int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(d-3) <= 4294967293 {
		goto d
	}
	f = l0 + 48
	if d == 1 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch o - 2 {
	case 0:
		goto b
	case 1:
		goto e
	default:
	}
	g = l0 - -64
	m.StepsLeft = a - 1
	h = Fn9636(m, g, 2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch h {
	case 0:
		goto b
	default:
	case 2:
		c = h
		k = 9
		l = g
		goto c
	}
e:
	m.StepsLeft = a - 1
	i = Fn12090(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	r = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if r&64 != 0 {
		goto f
	}
	j = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = j
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9615(m, k, c, 0, c, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	e = 1
	m.StepsLeft = a - 1
	Fn9614(m, e, 2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = 0
		k = e
		l = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn12093(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
f:
	j = 6
	goto g
}
func Fn7712(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, g, n, f, o, p, c, d, q, h, r, i int32
	j = m.G0
	e = j - 4112
	m.G0 = e
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn7708(m, l0+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = e + 15
	m.StepsLeft = a - 1
	o = Fn9468(m, g, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	i = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
b:
	m.G0 = e + 4112
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	c = Fn26287(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9575(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(r)
	i = 262
	goto e
f:
	base.MemoryCopy(m, h, f, c)
	goto g
}
func Fn7779(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var n, a, c, e, i, o, B, p, q, r, s, t, u, C, v, j int32
	var w, x, y, z, D, E, f, g, F, k, h, l, A int32
	n = 0
	a = l0
	c = l1
	e = n
	i = n
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c == 0 {
		goto c
	}
	o = 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if B == 0 {
		goto h
	}
	p = 0
	if a == p {
		g = p
		goto d
	}
	if c == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	r = base.I32_extend8_s(q)
	if 0 <= r {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, _consts[98]))
	if s != 0 {
		goto j
	}
	t = 75681764
	*(*int32)(unsafe.Add(b, _consts[98])) = t
	u = t
k:
	C = *(*int32)(unsafe.Add(b, uint32(u)))
	if C == 0 {
		f = 1
		goto b
	}
	v = q - 194
	if 50 < uint32(v) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(v<<2)+uint32(_consts[99])))
	w = 6
	if base.B2i32(j<<(uint(c*w-w)%32) < 0)&base.B2i32(uint32(c) <= 3) != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	y = int32(uint32(x) >> 3)
	if 7 < uint32(y-16|(y+j>>26)) {
		goto a
	}
	z = x - 128 | j<<6
	if 0 <= z {
		f = 2
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if 63 < uint32(D-128) {
		goto a
	}
	if 0 <= z<<6 {
		f = 3
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if 63 < uint32(E-128) {
		goto a
	}
	f = 4
b:
	g = f
d:
	switch g + 2 {
	case 0, 1:
		goto l
	case 2:
		goto c
	default:
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	k = F
	h = g
	l = e
e:
	a = a + h
	c = c - h
	e = k
	i = l
	goto g
m:
	switch e - 10 {
	case 0:
		goto n
	default:
		A = a
	case 3:
		goto f
	}
o:
	m.StepsLeft = d
	return A
c:
	goto m
h:
	k = 0
	h = o
	l = e
	goto e
l:
	k = e
	h = o
	l = i
	goto e
a:
	*(*int32)(unsafe.Add(b, _consts[97])) = 25
	f = -1
	goto b
i:
	g = base.B2i32(r != 0)
	goto d
j:
	u = s
	goto k
f:
	A = a - 1
	goto o
n:
	if i&255 != 13 {
		goto f
	}
	m.StepsLeft = d
	return a - 2
}
func Fn7823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, k, l, g, n, c, f, o, p, q, h, i, r, s, t int32
	var j, u int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	m.StepsLeft = b - 1
	e = Fn11434(m, l0, 8491881, 16)
	a = m.M
	b = m.StepsLeft
	if e == d {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 6 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn11870(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = g
	f = g
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	p = Fn9575(m, o+1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	i = h + 1
	if i != 0 {
		goto e
	}
f:
	if c == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	c = d
	f = l
	goto d
b:
	m.StepsLeft = b
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, r, f+16, i)
	goto f
}
func Fn8177(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, h, o, i, j, c, p, k, q, d, e, f, g, r, s, l int32
	var t, u, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 2 {
		goto c
	}
	j = l0 + 48
	c = 9
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p != c {
		goto d
	}
	k = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if q == 7 {
		goto e
	}
	d = 2
	e = k
	f = c
	g = 6
b:
	m.StepsLeft = a - 1
	Fn9615(m, f, d, 0, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	l = Fn8174(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn8176(m, l, s)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto g
	}
h:
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn9614(m, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		i = 0
		d = i
		e = 0
		f = 1
		g = i
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	d = 1
	e = j
	f = c
	g = 14
	goto b
f:
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8422912, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto h
}
func Fn8178(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, h, o, i, j, c, p, k, q, d, e, f, g, r, s, l int32
	var t, u, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 2 {
		goto c
	}
	j = l0 + 48
	c = 9
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p != c {
		goto d
	}
	k = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if q == 7 {
		goto e
	}
	d = 2
	e = k
	f = c
	g = 6
b:
	m.StepsLeft = a - 1
	Fn9615(m, f, d, 0, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	l = Fn8174(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn8179(m, l, s)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto g
	}
h:
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn9614(m, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		i = 0
		d = i
		e = 0
		f = 1
		g = i
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	d = 1
	e = j
	f = c
	g = 14
	goto b
f:
	m.StepsLeft = a - 1
	Fn9621(m, 1, 8422912, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto h
}
func Fn8181(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, f, j, k, l, n, e, o, g, p, q, r, s, t int32
	var h int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11381(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn9651(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11381(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn9527(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn11809(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn11809(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8285(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, q, g, r, c, s, t, h, i, u, j, k, l, n, v int32
	var d, w, x, o, y, z, p int32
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
	i = Fn9632(m, c, h)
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
	Fn9615(m, k, l, 0, n, j)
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
	if w == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	o = Fn8286(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	z = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if z&64 != 0 {
		goto g
	}
	p = 262
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn9614(m, g, g)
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	x = *(*int32)(unsafe.Add(b, _consts[92]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	m.StepsLeft = a
	return
g:
	p = 6
	goto h
}
func Fn8312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	f := m.M
	var g, a, l, d, i, b, j, k, e, n, h int32
	g = *(*int32)(unsafe.Add(f, uint32(l0)+12))
	a = l0 + g + 16
	if l3 == 1 {
		if l1 == 0 {
			h = g
		} else {
			l = int32(*(*uint8)(unsafe.Add(f, uint32(l2))))
			base.MemoryFill(m, a, l, l1)
			h = g
		}
	} else {
		if uint32(l3) < uint32(l1) {
			d = l3
		} else {
			d = l1
		}
		if d != 0 {
			base.MemoryCopy(m, a, l2, d)
		} else {
		}
		i = l1 + a
		b = d + a
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if uint32(b) < uint32(i) {
				j = b - a
				k = i - b
				if j < k {
					e = j
				} else {
					e = k
				}
				if e != 0 {
					base.MemoryCopy(m, b, a, e)
				} else {
				}
				b = b + e
				continue
			}
			break
			break
		}
		n = *(*int32)(unsafe.Add(f, uint32(l0)+12))
		h = n
	}
	*(*int32)(unsafe.Add(f, uint32(l0)+12)) = l1 + h
	m.StepsLeft = c
	return
}
func Fn8372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, p, k, l, n, q, r, s, t, u, i int32
	var j, o, v int32
	c = l1
	d = l2
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + e
	if d == 0 {
		goto d
	}
	g = d - 1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h == 43 {
		goto e
	}
	if base.B2i32(h != 37)|base.B2i32(uint32(g) < 2) != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if base.B2i32(uint32(k-48) < 10)|base.B2i32(uint32(k|32-97) < 6) == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if base.B2i32(uint32(l-48) < 10)|base.B2i32(uint32(l|32-97) < 6) == 0 {
		goto a
	}
	n = c + 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	r = Fn8374(m, q)
	b = m.M
	a = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
	m.StepsLeft = a - 1
	t = Fn8374(m, s)
	b = m.M
	a = m.StepsLeft
	u = t + r<<4
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(u)
	i = c + 2
	j = d - 3
b:
	o = 1
	c = i + o
	d = j
	e = e + o
	goto c
d:
	v = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(v)
	m.StepsLeft = a
	return e
e:
	p = 32
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(p)
	i = c
	j = g
	goto b
a:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(h)
	i = c
	j = g
	goto b
}
func Fn8401(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, e, b, k, f, l, n, o, g, h, i int32
	var d int64
	j = *(*int32)(unsafe.Add(a, _consts[100]))
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	b = Fn9567(m, 4112)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int32)(unsafe.Add(a, _consts[100]))
	if n != 0 {
		i = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = b
	g = b
	h = 1
e:
	*(*int32)(unsafe.Add(a, _consts[101])) = h
	i = g
d:
	m.StepsLeft = c
	return i
f:
	o = *(*int32)(unsafe.Add(a, _consts[102]))
	g = o
	h = e + 1
	goto e
a:
	e = *(*int32)(unsafe.Add(a, _consts[101]))
	if e != 0 {
		goto f
	}
	goto b
c:
	m.StepsLeft = c
	return 0
}
func Fn8430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, t, F, G, k, l, H, u, n, v, h, i, I, w, J int32
	var K, x, o, y, p, c, L, d, N, e, O, P, Q, R, z, S int32
	var q, r, T, A, B, j, U, V, C, W, s, X, D, Y, f int32
	_ = F
	E = m.G0
	g = E - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	k = t
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l+(H|k)<<2)))
	if u == -1 {
		goto b
	}
	n = u + l
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == l2 {
		p = n
		goto c
	}
	h = n
	i = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(I != k) != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if w != J {
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn26274(m, i+16, l2+16, w)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		p = h
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == -1 {
		goto b
	}
	o = x + l
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l2 {
		h = o
		i = y
		goto i
	}
	p = o
c:
	c = p
j:
	if c == 0 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L != 12 {
		j = c
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 0 {
		j = d
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if O&64 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+184))
	z = *(*int32)(unsafe.Add(a, uint32(R+(d-e-32)>>2)))
	if z != 0 {
		r = z
		goto m
	}
	m.StepsLeft = b - 1
	S = Fn11810(m, e, d)
	a = m.M
	b = m.StepsLeft
	q = S
n:
	if q == 0 {
		goto o
	}
	r = q
m:
	T = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if T&33554431 != 0 {
		A = r
		goto p
	}
o:
	A = 0
p:
	if A != 0 {
		goto q
	}
	B = -1
r:
	f = B
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
g:
	m.StepsLeft = b - 1
	F = Fn11997(m, l2)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = G
	goto h
b:
	c = 0
	goto j
k:
	f = -1
	goto a
e:
	m.StepsLeft = b - 1
	U = Fn11469(m, l0, l2, j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U == 0 {
		goto s
	}
	s = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if X == s {
		f = s
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
	f = s
	goto a
l:
	m.StepsLeft = b - 1
	P = Fn11711(m, e, d)
	a = m.M
	b = m.StepsLeft
	q = P
	goto n
q:
	B = 0
	goto r
f:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l3
	C = 0
	m.StepsLeft = b - 1
	Fn9114(m, C, 2, 8511870, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	f = C
	goto a
}
func Fn8436(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, q, r, h, i, j, s, k, l, n, o, t, c int32
	var u, p, v int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto c
	}
	if e == 0 {
		c = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch r - 2 {
	case 0:
		goto d
	case 1:
		c = 1
		goto a
	default:
	}
	h = 1
	i = l0 + 48
	m.StepsLeft = a - 1
	j = Fn9636(m, i, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j != 2 {
		goto e
	}
	k = i
	l = 9
	n = 2
	o = h
f:
	m.StepsLeft = a - 1
	Fn9615(m, l, o, 0, n, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	u = *(*int32)(unsafe.Add(b, _consts[104]))
	if c != 0 {
		goto g
	}
	p = 8
h:
	v = *(*int32)(unsafe.Add(b, uint32(u+p)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return
e:
	c = base.B2i32(j != 0)
	goto a
d:
	c = 0
	goto a
c:
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn9614(m, g, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		k = g
		l = f
		n = d
		o = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	p = 140
	goto h
}
func Fn8489(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, d, i, j, k, l, n, o, p, q, r, s, e, t int32
	var u, v, w, x, c, y int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h-4)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	l = Fn10148(m, k, 4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9613(m)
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
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	r = Fn10148(m, q, 3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto b
d:
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	t = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	w = Fn10148(m, e, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto b
f:
	m.StepsLeft = b - 1
	u = Fn10148(m, e, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto b
}
func Fn8570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, c, g, r, h, s, d, t, u, i, j, v, k, l, n int32
	var o, w, e, x, p, y int32
	f = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != g {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn9632(m, d, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	k = 9
	l = d
	n = i
	o = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, k, n, 0, o, l)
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
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	x = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if x&64 != 0 {
		goto g
	}
	p = 262
h:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = p
	m.StepsLeft = a - 1
	Fn8571(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
c:
	h = 1
	m.StepsLeft = a - 1
	Fn9614(m, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	e = u
	goto b
g:
	p = 6
	goto h
}
func Fn8588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, h, l, n, i, j, o, p, q, c, f, r, s, d, e, t int32
	var u, v, g int32
	_ = u
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = i + 16
	o = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	p = Fn8785(m, l0, j, j+o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
e:
	f = 75654256
	switch c {
	case 0:
		g = c
		goto c
	case 1:
		goto f
	default:
	}
	switch c - 14 {
	case 0:
		goto g
	case 1:
		d = f
		e = 8434732
		goto b
	default:
	}
	m.StepsLeft = a - 1
	r = Fn8576(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		g = -1
		goto c
	}
	d = 75654232
	e = 8426920
b:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	u = Fn10159(m, t, e, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = -1
c:
	m.StepsLeft = a
	return g
d:
	h = 0
	m.StepsLeft = a - 1
	l = Fn8785(m, l0, h, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	d = f
	e = 8792537
	goto b
g:
	d = f
	e = 8575312
	goto b
}
func Fn8617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var k, d, l, n, e, b, h, i, j, o, f, p, q, g int32
	k = m.G0
	d = k - 16384
	m.G0 = d
	l = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	e = n
	b = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(l) {
		goto e
	}
	if b == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, b>>2, l2)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
b:
	m.G0 = d + 16384
	m.StepsLeft = a
	return g
e:
	h = *(*int32)(unsafe.Add(c, uint32(e)))
	if h == 2097151 {
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b+d))) = h
	i = b + 4
	if b < 16380 {
		goto g
	}
	m.StepsLeft = a - 1
	j = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, int32(uint32(i)>>2), l2)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto b
	}
	f = 0
c:
	e = e + 8
	b = f
	goto d
g:
	f = i
	goto c
a:
	m.StepsLeft = a
	return 0
f:
	g = 0
	goto b
}
func Fn8620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, f, d, k, g, h, c, l, n, i, o int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(j) <= uint32(e+l3<<3) {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 3
	h = l3 + (k-d)>>(uint(g)%32) + 1024
	m.StepsLeft = b - 1
	c = Fn5526(m, d, h<<(uint(g)%32))
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + h<<3
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - d + c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto b
c:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return
e:
	if f != 0 {
		goto g
	}
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + i<<3
	goto f
g:
	i = (f - d) >> 3
	goto h
}
func Fn8676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, d, e, n, f, o, g, p, q int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	j = Fn8649(m, l0, l0+l1, c+8, i, 75654512, l2, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	g = 0
c:
	p = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	Fn4912(m, c+8, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return g
	}
a:
	m.StepsLeft = b
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = Fn9575(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto d
	}
e:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(o)
	g = e
	goto c
d:
	base.MemoryCopy(m, f, l, d)
	goto e
}
func Fn8696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, f, g, h, d, i, q, j, r, c, s, k, l, n, t, u int32
	var e, v, o int32
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if p == 6 {
		goto c
	}
	d = 9104388
	i = 0
d:
	m.StepsLeft = a - 1
	Fn8636(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(j)
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if s != 0 {
		e = j
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+56)) = 0
	if d != 0 {
		goto e
	}
	k = c + 11
f:
	if d != 0 {
		goto g
	}
	l = 0
h:
	m.StepsLeft = a - 1
	n = Fn8644(m, l0, 0, k, l, 17, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 75654472 {
		e = n
		goto b
	}
	m.StepsLeft = a - 1
	Fn8637(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = n
b:
	m.G0 = c + 32
	if e != 0 {
		goto i
	}
	o = 0
j:
	m.StepsLeft = a
	return o
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != 0 {
		goto k
	}
	h = 9104388
l:
	d = h
	i = g
	goto d
k:
	h = f + 16
	goto l
a:
	m.StepsLeft = a
	return 0
e:
	k = d
	goto f
g:
	l = i
	goto h
i:
	m.StepsLeft = a - 1
	Fn8686(m, l2, 8650116)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = -1
	goto j
}
func Fn8772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch d - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
	case 4:
		goto d
	}
	m.StepsLeft = a - 1
	Fn8768(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn8768(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l1 + 1
d:
	m.StepsLeft = a - 1
	e = Fn8759(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
}
func Fn8777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, f, c, g, d int32
	b = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(b) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	switch f - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
		d = b
	case 14, 30:
		goto d
	}
e:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return l2
d:
	b = b + 1
	goto a
c:
	m.StepsLeft = a - 1
	c = Fn8778(m, l0, b, l2)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	if c != 0 {
		b = c
		goto a
	}
	d = 0
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn8778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch d - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
	case 4:
		goto d
	}
	m.StepsLeft = a - 1
	Fn8768(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn8768(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l1 + 1
d:
	m.StepsLeft = a - 1
	e = Fn8759(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, g, k, h, l, e, i, n, f, o, p, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	g = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k == 0 {
		d = g
		goto a
	}
	if l1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	i = Fn11435(m, e+44, l2)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	d = g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	h = 0
	m.StepsLeft = b - 1
	Fn9622(m, l0, 8757585, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = h
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	f = 0
	if l0 == f {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn9622(m, l0, 8428487, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = f
	goto a
}
func Fn8846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, g, h, p, q, i, j, r, k, s, t, u, c, v int32
	var l, d, w, e, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+360))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+271)))
	if g != 0 {
		h = 524288
	} else {
		h = 0
	}
	*(*int32)(unsafe.Add(a, uint32(f)+360)) = o&-524289 | h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = *(*int32)(unsafe.Add(a, uint32(q)+296))
	if g != 0 {
		j = 0
	} else {
		j = 100000000
	}
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+270)) = uint8(r)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	t = Fn12303(m, s, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		m.StepsLeft = b
		return 0
	}
	if t != 0 {
		e = 0
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(k)+12))
		if c != 0 {
			v = *(*int32)(unsafe.Add(a, uint32(c)+388))
			if v != 0 {
				l = c + 384
			} else {
				l = 0
			}
			d = l
		} else {
			d = 0
		}
		if d == 0 {
			e = 1
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(d)+12))
			e = base.B2i32(uint32(w) < 2)
		}
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+270)) = uint8(x)
	m.StepsLeft = b
	return e
}
func Fn8867(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, g, k, h, c, d, l, n, e, o, p, q, r, s, t int32
	var u, v, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(b, uint32(j)+36))
	k = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	c = h
	d = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(c) {
		goto d
	}
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if n == 47 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, u, c, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
g:
	i = 1
	c = c - i
	d = d + i
	goto c
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l != 60 {
		goto g
	}
	goto e
f:
	m.StepsLeft = a - 1
	e = Fn9585(m, c, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 62
	*(*uint8)(unsafe.Add(b, uint32(e+d-1))) = uint8(p)
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, q, e, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, e)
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
func Fn9023(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, h, i, d, u, v, w, x, e, f, y int32
	var z, j, A, k, l, g, n, o int32
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	r = Fn9652(m, q, 8534238, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = t - 32
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn12116(m, 8465838, 0)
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
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	v = Fn9019(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		g = -1
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if f != 0 {
		goto i
	}
	j = 0
j:
	m.StepsLeft = b - 1
	Fn26301(m, j)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	k = Fn26283(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	if k != 0 {
		g = 0
		goto c
	}
	m.StepsLeft = b - 1
	Fn13464(m, d+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	n = -1
k:
	if n != 0 {
		goto l
	}
	o = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
c:
	n = g
	goto k
i:
	m.StepsLeft = b - 1
	y = Fn26287(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn26272(m, f, y)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j = z
	goto j
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	g = l
	goto c
l:
	o = 2
	goto m
}
func Fn9047(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, k, d, e, l, n, o, f, p int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	m.StepsLeft = c - 1
	i = Fn9652(m, h, 8627699, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-32)))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	Fn12116(m, 8465838, 0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o&8 != 0 {
		goto f
	}
	f = 24
g:
	p = *(*int32)(unsafe.Add(a, uint32(e+f)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(n&p != 0)
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
f:
	f = 20
	goto g
}
func Fn9062(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, C, k, l, d, D, E, F, G, e, H, I int32
	var J, n, K, o, p, L, g, i, N, q, O, P, r, j, f, s int32
	var Q, t, h, u, v int32
	var w, x, R int64
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	m.StepsLeft = b - 1
	A = Fn9652(m, z, 8627687, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A == -1 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = C - 32
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn12116(m, 8465838, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	E = Fn9019(m, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 0 {
		goto d
	}
	w = int64(*(*int32)(unsafe.Add(a, uint32(c)+28)))
	x = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	m.StepsLeft = b - 1
	H = Fn13454(m, x, e+4, d+8)
	a = m.M
	b = m.StepsLeft
	if H < 0 {
		goto i
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	n = 0
	m.StepsLeft = b - 1
	K = Fn13453(m, d, w, n, n)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto j
	}
	t = -1
k:
	h = t
a:
	u = h
l:
	m.G0 = e + 16
	if u != 0 {
		goto m
	}
	v = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto d
f:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d != 0 {
		goto h
	}
	goto g
i:
	u = -1
	goto l
j:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o&2 != 0 {
		goto o
	}
	if o&8 != 0 {
		goto p
	}
	p = e + 8
	L = *(*int32)(unsafe.Add(a, uint32(d)+64))
	g = L + base.I32_wrap_i64(w)<<4
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(i)+92)))
	if N != 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q != 0 {
		goto q
	}
r:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13464(m, d+8, 28, 0)
	a = m.M
	b = m.StepsLeft
	h = -1
	goto a
o:
	m.StepsLeft = b - 1
	Fn13464(m, d+8, 25, 0)
	a = m.M
	b = m.StepsLeft
	h = -1
	goto a
p:
	m.StepsLeft = b - 1
	Fn13464(m, d+8, 34, 0)
	a = m.M
	b = m.StepsLeft
	h = -1
	goto a
b:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r != 0 {
		f = r
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn13447(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	if j != 0 {
		f = j
		goto e
	}
	m.StepsLeft = b - 1
	Fn13464(m, d+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	h = -1
	goto a
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if O&64 != 0 {
		goto b
	}
	goto r
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(I)
	if p != 0 {
		goto s
	}
	s = 0
t:
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(s)
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q | 32
	t = 0
	goto k
s:
	R = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = R
	s = 1
	goto t
m:
	v = 2
	goto n
}
func Fn9091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, h, k, c, g, l, n, o, p, q, r, i, s, t int32
	var u, f int32
	var v int64
	j = m.G0
	d = j - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn13494(m, h, l1, base.I64_extend_i32_u(l2))
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = base.I32_wrap_i64(v)
	if c < 0 {
		goto d
	}
	if l2 <= c {
		goto e
	}
	i = 0
f:
	if i == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u + c
	f = c
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	f = 0
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	n = l | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(n)
	m.StepsLeft = b - 1
	o = Fn13469(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	Fn9114(m, 0, 2, 8529565, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn26301(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	f = -1
	goto b
e:
	i = c
	goto f
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	t = s | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(t)
	f = c
	goto b
}
func Fn9129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, h, e, g, k, l, n, o, p, f, q, r, i, s, t int32
	var d int32
	_ = o
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	j = m.G0
	h = 16
	e = j - h
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	g = Fn9469(m, l0+h, 8825884, 65705, l1, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn9331(m, g, -1073741824, e+12, 8)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	d = t
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	o = Fn9429(m, g, 3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if l1 == 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		d = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if q&64 != 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	i = r - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = i
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = c
	goto a
}
func Fn9226(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, k, c, d, l, n, o, h, e, f, i, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		k = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = g + j<<2
		d = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d != 0 {
				l = *(*int32)(unsafe.Add(b, uint32(c)))
				m.StepsLeft = a - 1
				Fn26301(m, l)
				b = m.M
				a = m.StepsLeft
				c = c + 4
				d = d - 1
				continue
			}
			break
			break
		}
		n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		m.StepsLeft = a - 1
		Fn26301(m, n)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	} else {
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o != 0 {
		h = 0
		e = h
		f = h
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
			p = *(*int32)(unsafe.Add(b, uint32(l0)))
			if uint32(p) <= uint32(f) {
				break
			}
			q = *(*int32)(unsafe.Add(b, uint32(e+i)))
			m.StepsLeft = a - 1
			Fn26301(m, q)
			b = m.M
			a = m.StepsLeft
			e = e + 4
			f = f + 1
			continue
			break
		}
		m.StepsLeft = a - 1
		Fn26301(m, i)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, k, g, l, h, n, f, d, o, p, q, r, s, t int32
	var c int32
	if l2 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	e = 9000919
h:
	if l0 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if i == 0 {
		goto c
	}
	if l3&4 != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	g = Fn9230(m, l0, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != -1 {
		c = g
		goto b
	}
	if l3&2 != 0 {
		goto c
	}
	h = 0
	m.StepsLeft = a - 1
	Fn9114(m, h, 8, 8394588, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	f = -1
	m.StepsLeft = a - 1
	d = Fn9228(m)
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
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if p == 0 {
		c = f
		goto b
	}
	if l3&1 != 0 {
		goto k
	}
d:
	m.StepsLeft = a - 1
	s = Fn9230(m, d, e, l2, l3)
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
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto f
g:
	e = l1
	goto h
i:
	m.StepsLeft = a - 1
	j = Fn9100(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = -1
		goto b
	}
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	q = Fn9100(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = f
		goto b
	}
	goto d
	goto d
}
func Fn9298(m *base.Module) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, f, o, p, q, d, r, s int32
	var g, t, h, e float64
	var i, j, k, l, u, v int64
	_ = r
	n = m.G0
	b = n - 16
	m.G0 = b
	g = *(*float64)(unsafe.Add(a, _consts[107]))
	if base.F64_ne(g, float64(0)) != 0 {
		e = g
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[108]))
	if f == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	o = m.T0[f].(func(*base.Module, int32) int32)(m, 75656728)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == -1 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, _consts[107]))
	e = t
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	q = m.G0
	d = q - 16
	m.G0 = d
	if b != 0 {
		goto d
	}
e:
	m.G0 = d + 16
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	h = base.F64_add(base.F64_div(base.F64_convert_i64_s(u), float64(1e+06)), base.F64_convert_i64_s(v))
	*(*float64)(unsafe.Add(a, _consts[107])) = h
	e = h
	goto a
c:
	m.StepsLeft = c
	return float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = c - 1
	r = Fn26091(m, 0, 1000, d+8)
	a = m.M
	c = m.StepsLeft
	j = *(*int64)(unsafe.Add(a, uint32(d)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	s = base.I32_div_u_s(base.I32_wrap_i64(j-l*k), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(s)
	goto e
}
func Fn9377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, k, l, s, n, e, o, p, t, q, r int32
	var f int32
	g = -1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch h - 114 {
	case 0:
		i = 1
		d = 0
		goto b
	case 1, 2, 3, 4:
		f = g
		goto c
	case 5:
		goto d
	case 6:
		goto e
	default:
	}
	switch h - 97 {
	case 0:
		goto f
	default:
		f = g
	case 2:
		goto g
	}
c:
	m.StepsLeft = a
	return f
b:
	if i != 0 {
		goto h
	}
	j = d | 268435456
i:
	k = 43
	m.StepsLeft = a - 1
	l = Fn26279(m, l0, k)
	b = m.M
	a = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if s == k {
		goto j
	}
	n = 0
k:
	if n != 0 {
		goto l
	}
	e = j
m:
	o = 110
	m.StepsLeft = a - 1
	p = Fn26279(m, l0, o)
	b = m.M
	a = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if t == o {
		goto n
	}
	q = 0
o:
	if q != 0 {
		goto p
	}
	r = e
q:
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	f = 0
	goto c
a:
	i = 0
	d = c
	goto b
g:
	c = 4096
	goto a
e:
	c = 20480
	goto a
f:
	c = 4097
	goto a
d:
	c = 36864
	goto a
h:
	j = 67108864
	goto i
j:
	n = l
	goto k
l:
	e = d | 335544320
	goto m
n:
	q = p
	goto o
p:
	r = e | 4
	goto q
}
func Fn9378(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, k, c, e, l, d, n, h, i, o, p, q, r, s, j, t int32
	var f int32
	_ = s
	g = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	e = Fn9229(m, l0, 8571082, c+12, 8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == -1 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn9379(m, e, 8827970, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn26090(m, e)
	b = m.M
	a = m.StepsLeft
	j = 0
	m.StepsLeft = a - 1
	Fn9114(m, j, 2, 8627025, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = 58502632
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	p = Fn9585(m, i+16, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = p
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 8
	f = d
	goto b
}
func Fn9426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, k, i, e, f, b, g, l, n, h, j, o int32
	m.StepsLeft = a - 1
	d = Fn9578(m, l1, 2, 24)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(c, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(c, uint32(d))) = 94489280513
	i = d + 16
	e = l0
	f = l1
	b = i
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if f != 0 {
			g = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
			if g != 92 {
				if g != 0 {
					*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(g)
					h = b + 1
				} else {
					l = 12380
					*(*uint16)(unsafe.Add(c, uint32(b))) = uint16(l)
					h = b + 2
				}
			} else {
				n = 23644
				*(*uint16)(unsafe.Add(c, uint32(b))) = uint16(n)
				h = b + 2
			}
			j = 1
			e = e + j
			f = f - j
			b = h
			continue
		}
		break
		break
	}
	o = 0
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(o)
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = b - i
	m.StepsLeft = a
	return d
}
func Fn9548(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = q ^ (r ^ (d + 4))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9549(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = q ^ (r ^ (d + 12))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9550(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = q ^ (r ^ (d + 20))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9551(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = q ^ (r ^ (d + 28))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9552(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+36))
	i = q ^ (r ^ (d + 36))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9553(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 48
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 5)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	i = q ^ (r ^ (d + 44))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9554(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 6)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+52))
	i = q ^ (r ^ (d + 52))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9555(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p - -64
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn9537(m, c, 7)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn9524(m, 8777419)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+60))
	i = q ^ (r ^ (d + 60))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn9655(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, f, i, j, g, b, l, d, n, o, p int32
	var k int64
	e = *(*int32)(unsafe.Add(a, _consts[109]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 16 <= uint32(h-f) {
		goto a
	}
	i = 32
	j = h - e
	if uint32(j) <= uint32(i) {
		goto b
	}
	g = j
c:
	m.StepsLeft = c - 1
	b = Fn9575(m, g)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[109])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	d = b + 16
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	o = *(*int32)(unsafe.Add(a, _consts[110]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = d
	m.StepsLeft = c
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	d = f
	goto e
b:
	g = i
	goto c
d:
	m.StepsLeft = c
	return 0
}
func Fn9702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, e, f, i, j, k, l, n, o int32
	var p int64
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	e = h + l0*20
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(f&33554431 == d)|l4&f == d {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	m.StepsLeft = c - 1
	l = Fn9958(m, b+32)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = c - 1
	Fn12106(m, l3, 8789695, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return
}
func Fn9737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, d, e, j, k, l, n, o, p, f, q int32
	_, _ = g, l
	g = 75658300
	h = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = l0
	m.StepsLeft = b - 1
	c = Fn9575(m, l3&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+d))) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, c, l4, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[111])) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn9739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, d, e, j, k, l, n, o, f, p int32
	_ = g
	g = 75658300
	h = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = l0
	m.StepsLeft = b - 1
	c = Fn9575(m, l3&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+d))) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+44))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l1, c, e)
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
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[111])) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn9793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, i, g, o, h, p, q, j, r, k, l, n, s int32
	var t, u, v int32
	_ = p
	c = 0
	d = l1 + 12
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == l5 {
		m.StepsLeft = a
		return
	}
	e = 0
	if base.B2i32(l2 == e)|base.B2i32(c == e) == e {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn9783(m, l0, u, l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = c + 1
	d = d + 4
	goto b
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = i + 2
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) < uint32(o) {
		k = f
		l = g
		n = i
		goto f
	}
	h = g
g:
	m.StepsLeft = a - 1
	p = Fn11966(m, l0, h, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(j)+12))
	k = j
	l = h
	n = r
f:
	s = 8236
	*(*uint16)(unsafe.Add(b, uint32(k+n)+16)) = uint16(s)
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = l
	goto d
e:
	h = 2
	goto g
a:
	m.StepsLeft = a
	return
}
func Fn9794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, o, d, f, i, g, p, h, q, r, j, s, k, l, n int32
	var t, u, v int32
	_ = q
	e = l1 + 12
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if !(uint32(c) < uint32(o)) {
		m.StepsLeft = a
		return
	}
	if c != 0 {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn9796(m, l0, u, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = e + 4
	c = c + 1
	goto b
c:
	m.StepsLeft = a - 1
	d = Fn26287(m, l3)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != 0 {
		goto e
	}
	h = d
f:
	m.StepsLeft = a - 1
	q = Fn11966(m, l0, h, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(j)+12))
	k = h
	l = j
	n = s
g:
	if d != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = k
	goto d
e:
	i = *(*int32)(unsafe.Add(b, uint32(f)+12))
	g = i + d
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) < uint32(p) {
		k = g
		l = f
		n = i
		goto g
	}
	h = g
	goto f
a:
	m.StepsLeft = a
	return
h:
	base.MemoryCopy(m, l+n+16, l3, d)
	goto i
}
func Fn9806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, c, k, f, g, h, l, n, i, o, p, q, r, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(j) <= uint32(l2) {
		d = -1
		goto a
	}
	e = l1 + l2*24
	c = *(*int32)(unsafe.Add(a, uint32(e)+40))
	k = *(*int32)(unsafe.Add(a, uint32(e)+44))
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if f&65280 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&15 != 8 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12041(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	i = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o != 11 {
		d = i
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn10206(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		d = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = -1
a:
	m.StepsLeft = b
	return d
d:
	h = g & 128
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn9875(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, r, g, s, d, t, u, h, i, v, j, k, l, n, w int32
	var c, o, x, y, z, A, B, C, p, q int32
	e = 0
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn9632(m, d, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto b
	}
	j = d
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn9615(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	o = *(*int32)(unsafe.Add(b, _consts[112]))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if x == 92 {
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn11435(m, o, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = B
g:
	if p != 0 {
		goto h
	}
	q = 2
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a
	return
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
		n = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	c = u
	goto b
f:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	z = Fn11433(m, o, c+17, y-1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
	goto g
h:
	q = 3
	goto i
}
func Fn9877(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, k, l, n, h, d, e, f, o, c, p, q, r, g int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn11438(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(b, _consts[113]))
	h = *(*int32)(unsafe.Add(b, _consts[114]))
	d = n * 24
	e = h
	f = h + 20
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	if o == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if p&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn9681(m, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 24
	d = d - g
	e = e + g
	f = f + g
	goto e
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn9613(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q + 1
	goto g
}
func Fn9940(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, l, d, n, o, p, e, q, r, s int32
	m.StepsLeft = a - 1
	Fn9941(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11981(m, 75657536)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11981(m, 75657828)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11981(m, 75657896)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[115]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[116]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, _consts[117]))
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, _consts[118])) = 0
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn11498(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a - 1
	Fn9572(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[115])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn11498(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	Fn9572(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[116])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn11498(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[117]))
	m.StepsLeft = a - 1
	Fn9572(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[117])) = 0
	goto g
}
func Fn9968(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, f, j, k, l, g, h, n, o, p, q, r int32
	i = m.G0
	c = i - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[119]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e&16785408 == 8192 {
		goto b
	}
c:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	if l0 != 0 {
		goto d
	}
	g = 1
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	if e&4096 != 0 {
		goto f
	}
	h = 62
g:
	m.StepsLeft = b - 1
	n = Fn9970(m, 0, h, c+8, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	p = Fn9971(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 201
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(r)
	goto h
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f-10))))
	if j&2 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn9969(m, 0, f-20, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = 4
	goto e
f:
	h = 111
	goto g
}
func Fn10069(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, g, d, e, p, h, q, f int32
	_ = n
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn9960(m, l0, c+12, c+8, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn26287(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9575(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto d
	}
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(q)
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if k&64 != 0 {
		f = l0
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	f = l0
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	base.MemoryCopy(m, h, g, d)
	goto e
}
func Fn10160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, d, h, i, j, e, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_ = h
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[120]))
	if l0 != 0 {
		goto c
	}
	d = g
d:
	m.StepsLeft = c - 1
	h = Fn9661(m, b+16, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn10153(m, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + 32
	m.StepsLeft = c
	return v
c:
	d = l0
	goto d
a:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j&64 != 0 {
		goto h
	}
	e = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+112))
	m.StepsLeft = c - 1
	Fn9736(m, d, k, n, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
h:
	e = 6
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+108))
	m.StepsLeft = c - 1
	Fn9736(m, d, p, r, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10169(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+108))
	m.StepsLeft = b - 1
	c = Fn9745(m, j, v, x, 0, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn11916(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 75659920
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 75659796
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn10170(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	m.StepsLeft = b - 1
	c = Fn9745(m, j, v, x, 0, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn11916(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 75659920
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 75659796
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn10171(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+116))
	m.StepsLeft = b - 1
	c = Fn9745(m, j, v, x, 0, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn11916(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 75659920
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 75659796
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn10176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+104))
	m.StepsLeft = b - 1
	c = Fn9745(m, j, v, x, 1, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9613(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn11916(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 75659920
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 75659796
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn10203(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, c, e, k, d, l, n, o, p, i, f, q, j int32
	g = *(*int32)(unsafe.Add(a, _consts[121]))
	if g == -1 {
		goto c
	}
	j = g
d:
	m.StepsLeft = b
	return j
c:
	h = 75658296
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto g
	}
h:
	h = c + 32
	goto e
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, _consts[55]))
	if n == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if o != 149 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	if i != 0 {
		f = i
		goto b
	}
a:
	f = d
b:
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = q
	goto d
f:
	m.StepsLeft = b
	return 0
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 1 {
		goto i
	}
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)+68))
	f = l
	goto b
}
func Fn10245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, d, x, e, y, z, l, A, n, o, B, p, C, c, D int32
	var q, r, i, j, s, t, E, F, u, f, v, g, w int32
	h = l0 + 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = base.B2i32(uint32(h+k<<3) <= uint32(d))
	if uint32(h+k<<3) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&32 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	p = Fn10221(m, e, 388)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if p == 0 {
		goto a
	}
	c = p
d:
	if c != l1 {
		goto g
	}
h:
	d = d + 8
	goto e
i:
	m.StepsLeft = a
	return x
a:
	goto i
f:
	z = *(*int32)(unsafe.Add(b, _consts[123]))
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(int32(uint32(l-1)>>2)) < uint32(z) {
		goto j
	}
k:
	m.StepsLeft = a - 1
	o = Fn10214(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if o != 0 {
		c = o
		goto d
	}
	goto a
j:
	A = *(*int32)(unsafe.Add(b, _consts[110]))
	n = *(*int32)(unsafe.Add(b, uint32(A+l)))
	if n != 0 {
		c = n
		goto d
	}
	goto k
c:
	m.StepsLeft = a
	return 0
g:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if D&1 != 0 {
		goto l
	}
	u = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(u)+8))
	v = base.B2i32(f == c)
	if f == c {
		g = v
		goto b
	}
	if f != 0 {
		u = f
		goto m
	}
	g = v
b:
	w = g
n:
	if w == 0 {
		goto a
	}
	goto h
l:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if q == 0 {
		goto o
	}
	r = q + 1
	i = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = r - 1
	s = 0
	t = base.B2i32(j != s)
	if j == s {
		g = t
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	F = *(*int32)(unsafe.Add(b, uint32(E+i)))
	if F != c {
		r = j
		i = i + 4
		goto p
	}
	g = t
	goto b
o:
	w = 0
	goto n
}
func Fn10255(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, d, e, n, f, o, g, p int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	j = Fn10252(m, i, 0, c+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if l&-256 == 2147483392 {
		goto c
	}
	e = 8192
d:
	m.StepsLeft = a - 1
	Fn12106(m, e, 8855583, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	g = o - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn9527(m, d)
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
	e = 16384
	goto d
e:
	m.StepsLeft = a - 1
	Fn26301(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn10556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, e, j, d, f, k, l int32
	var n int64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != 10 {
		goto a
	}
	if l0 == l1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	d = e
	f = j + 1
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if k != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	c = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
		i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
		d = c
		f = 2
		goto c
	}
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto e
}
func Fn10562(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, e, k, l, f, n, g, o, p, q, h, r int32
	var s, t int64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 10 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = e
a:
	m.StepsLeft = b
	return l1 + 28
b:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn9571(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn10563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, c, o, p, q, g, h, i, r, f, j, s, d, t int32
	var k int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&65280 == 0 {
		d = c
		goto a
	}
	if g&255 == 10 {
		goto c
	}
	f = c
d:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
	d = f
a:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	k = l1
e:
	m.StepsLeft = b
	return k + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn10268(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = q
		goto e
	}
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if r == 0 {
		d = i
		goto a
	}
	f = i
	goto d
}
func Fn10922(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, i, j, c, k, l, d, n, o, f, p, q, g int32
	var r, s int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = i + j
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 10 {
		goto a
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	d = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn12106(m, 8, 8750656, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = q
		goto b
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn10938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, i, c, j, f, k, g, l, n, d, o, p, q, r, s int32
	var t int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn12106(m, 8, 8750701, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	if e == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = d
b:
	m.StepsLeft = b - 1
	Fn10936(m, l0, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn10663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return r
	}
a:
	m.StepsLeft = b
	return 0
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = k - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12036(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10943(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, f, o, p, c, q, g, r, h, s, t, u, d, v int32
	var i, w, j, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n != 6 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn10942(m, s, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	k = d
d:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn12036(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	f = 0
	m.StepsLeft = b - 1
	Fn12112(m, f, 8662963, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if q == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		k = c
		goto d
	}
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn10991(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, c, f, p, q, h, i, r, g, j, s, d, t int32
	var k int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l + n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto b
	}
	if f&65280 == 0 {
		d = c
		goto a
	}
	if f&255 == 10 {
		goto c
	}
	g = c
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
	d = g
a:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	k = l1
e:
	m.StepsLeft = b
	return k + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn10268(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = q
		goto e
	}
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if r == 0 {
		d = i
		goto a
	}
	g = i
	goto d
}
func Fn11036(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, g, k, l, d, n, o, e, p, q, r, s, f, t, h int32
	var i, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = k + l
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+36))
	m.StepsLeft = b - 1
	e = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, g, 2, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn11033(m, c, g, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
a:
	m.StepsLeft = b
	return 0
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 15 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = b - 1
	Fn10606(m, e, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 1
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if t&33554431 != 0 {
		goto g
	}
	h = 0
h:
	i = h
	goto f
g:
	h = f
	goto h
}
func Fn11054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, e, f, k, l, n, c, o, g, p, q, r, s, t int32
	var u, v, h, w, x int32
	_, _ = l, q
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn11870(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10268(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e+16, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c+16, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, e, k, f, l, g, n, d, h, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(b, _consts[55]))
	if i != 0 {
		d = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = j & 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if e != 18 {
		goto b
	}
	if c != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	l = int32(*(*uint8)(unsafe.Add(b, _consts[125])))
	if l != 1 {
		d = f
		goto a
	}
	h = f
d:
	m.StepsLeft = a - 1
	o = Fn10297(m, l0, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return d
f:
	if c == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	n = int32(*(*uint8)(unsafe.Add(b, _consts[125])))
	if n == 1 {
		h = g
		goto d
	}
	d = g
	goto a
b:
	if e == 34 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+k)+8)) = c | 2
	m.StepsLeft = a
	return l1 + 28
c:
	m.StepsLeft = a
	return l1 + 56
g:
	m.StepsLeft = a
	return l1 + 56
e:
	m.StepsLeft = a
	return 0
}
func Fn11103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, e, j, k, f, l, n, g, o, c, p, h, q, r, s int32
	var t int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + i
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+68))
	f = k + e*28
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if l&6 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = l0 + n
	m.StepsLeft = b - 1
	Fn12037(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t + 28
a:
	m.StepsLeft = b
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	h = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11381(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto e
f:
	m.StepsLeft = b - 1
	Fn11809(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, o, p, E, q, r, s, F, t, c, u, G, H, g, h int32
	var I, v, i, w, e, f, J, x, K, L, y, j, z, k, l, N int32
	var A, O, P, B, Q, C, R, S, n int32
	_ = G
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + D
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch o - 6 {
	case 0:
		s = d
		goto a
	default:
		q = d
		r = o
	case 4:
		goto f
	}
g:
	if r == 6 {
		s = q
		goto a
	}
	m.StepsLeft = b
	return l1 + 28
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(F)))
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto h
	}
	g = u
i:
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if v == -1 {
		goto b
	}
	i = v + h
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if w == c {
		k = i
		goto c
	}
	e = i
	f = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(J != g) != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != K {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn26274(m, f+16, c+16, x)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == -1 {
		goto b
	}
	j = y + h
	z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if z != c {
		e = j
		f = z
		goto j
	}
	k = j
c:
	l = k
k:
	if l != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = l1 + P
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if Q != 1 {
		n = B
		goto e
	}
	C = B
m:
	m.StepsLeft = b - 1
	R = Fn10297(m, l0, C)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto n
	}
	n = R
e:
	m.StepsLeft = b
	return n
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	r = E
	goto g
h:
	m.StepsLeft = b - 1
	G = Fn11997(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
	goto i
b:
	l = 0
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	A = l1 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if O == 1 {
		C = A
		goto m
	}
	n = A
	goto e
n:
	m.StepsLeft = b
	return 0
}
func Fn11186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, d, i, j, k, l, e, n, o, c, p, q, f, r, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12106(m, 8192, 8782576, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if p&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	f = 262
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	if r == 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
e:
	m.StepsLeft = b
	return l1 + 28
a:
	d = 0
	m.StepsLeft = b - 1
	Fn12112(m, d, 8485438, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+j)+8)) = 0
		goto f
	}
b:
	m.StepsLeft = b
	return 0
c:
	f = 6
	goto d
}
func Fn11203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, d, H, e, j, r, I, s, k, t, f, g, J, u int32
	var K, L, v, l, w, n, x, N, h, O, P, Q, y, R, z, S int32
	var A, B, i, T, U, o, p, V, C, W, X, D, Y, E, Z, aa int32
	var q int32
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	d = F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch H - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 6:
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = l1 + X
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if Y != 1 {
		q = D
		goto c
	}
	E = D
m:
	m.StepsLeft = b - 1
	Z = Fn10297(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
	q = Z
c:
	m.StepsLeft = b
	return q
d:
	if p == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	C = l1 + V
	W = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if W != 0 {
		E = C
		goto m
	}
	q = C
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O&4 != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = z + (S|h)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto a
	}
	i = B + z
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == T {
		goto q
	}
r:
	A = i + 12
	goto p
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	d = N + 8
	goto h
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j+(r|I)<<2)))
	if s == -1 {
		goto e
	}
	k = s + j
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t == e {
		n = k
		goto f
	}
	f = k
	g = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(J != r) != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != K {
		goto g
	}
	m.StepsLeft = b - 1
	L = Fn26274(m, g+16, e+16, u)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		n = f
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == -1 {
		goto e
	}
	l = v + j
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != e {
		f = l
		g = w
		goto s
	}
	n = l
f:
	x = n
t:
	p = x
	goto d
e:
	x = 0
	goto t
u:
	p = o
	goto d
b:
	goto u
a:
	o = 0
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(P) <= uint32(h) {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = Q + h<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if R != 0 {
		o = y
		goto b
	}
	goto a
q:
	U = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if U == 0 {
		o = i
		goto b
	}
	goto r
n:
	m.StepsLeft = b
	return 0
}
func Fn11353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, d, w, e, x, y, n, z, o, A, B, C, D, i, c int32
	var E, p, q, j, k, r, s, F, G, t, f, u, g, v int32
	h = l1 + 4
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = base.B2i32(uint32(h+l<<3) <= uint32(d))
	if uint32(h+l<<3) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if x&32 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	C = Fn11354(m, e, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	i = C
f:
	if i == 0 {
		goto a
	}
	c = i
g:
	if c != l2 {
		goto h
	}
i:
	d = d + 8
	goto d
j:
	m.StepsLeft = a
	return w
a:
	goto j
e:
	y = *(*int32)(unsafe.Add(b, _consts[123]))
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(int32(uint32(n-1)>>2)) < uint32(y) {
		goto k
	}
l:
	m.StepsLeft = a - 1
	A = Fn10214(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	i = A
	goto f
k:
	z = *(*int32)(unsafe.Add(b, _consts[110]))
	o = *(*int32)(unsafe.Add(b, uint32(z+n)))
	if o != 0 {
		c = o
		goto g
	}
	goto l
c:
	m.StepsLeft = a
	return 0
h:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if E&1 != 0 {
		goto m
	}
	t = l2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(t)+8))
	u = base.B2i32(f == c)
	if f == c {
		g = u
		goto b
	}
	if f != 0 {
		t = f
		goto n
	}
	g = u
b:
	v = g
o:
	if v == 0 {
		goto a
	}
	goto i
m:
	p = *(*int32)(unsafe.Add(b, uint32(l2)+272))
	if p == 0 {
		goto p
	}
	q = p + 1
	j = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		g = s
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+288))
	G = *(*int32)(unsafe.Add(b, uint32(F+j)))
	if G != c {
		q = k
		j = j + 4
		goto q
	}
	g = s
	goto b
p:
	v = 0
	goto o
}
func Fn11406(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, j, k, h, l, n, o, e, d, p, q, r, s, t int32
	var f int32
	_ = j
	g = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == g {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	j = Fn11497(m, c, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 2 {
		f = h
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	o = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = o
	d = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn11498(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9527(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = t
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f - 1
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	f = g
	goto b
a:
	m.StepsLeft = a
	return
g:
	e = e - 1
	d = d + (l<<1&8 ^ 24)
	goto d
e:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if p == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = q
	goto f
}
func Fn11408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, d, e, l, f, g, n, o, p int32
	_ = k
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if h&1 != 0 {
		goto c
	}
	k = 75658296
	d = *(*int32)(unsafe.Add(a, _consts[126]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[126])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
	if l1 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[126]))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if n == 149 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = g
	*(*int32)(unsafe.Add(a, uint32(f))) = 75658664
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[126])) = d
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn12037(m, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = b - 1
	Fn12112(m, c, 8540205, c)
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
d:
	m.StepsLeft = b - 1
	Fn10183(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn12037(m, l0+112)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto f
}
func Fn11424(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, e, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	m.StepsLeft = a - 1
	Fn11398(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	if c == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	if g&64 == 0 {
		goto b
	}
	d = c - 48
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c-44)))
	if j&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11381(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn12037(m, l0+56)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12037(m, l0+72)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+96)))
	if o != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if 2 <= uint32(q) {
		goto g
	}
c:
	m.StepsLeft = a - 1
	Fn11815(m, l0)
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
d:
	m.StepsLeft = a - 1
	Fn11809(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn12037(m, l0+88)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn11498(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn9527(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11449(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, e, l, n, o, p, f, g, d, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if i&128 != 0 {
		goto b
	}
	if c == 8 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn9575(m, c<<5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
d:
	g = 0 - c<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	d = c << 3
	h = f + d
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = h
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	j = Fn9525(m, c<<5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = j
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	e = Fn9563(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	n = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(n)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e - -64
	base.MemoryFill(m, e, int32(255), int32(64))
	m.StepsLeft = a
	return
e:
	base.MemoryFill(m, h+g<<2, int32(255), d)
	goto f
}
func Fn11648(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, p, q, g, r, s, c, t, h, i, j, u, f int32
	var k, v, d, w int32
	var x int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn11649(m, l0+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn11650(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+48))
	r = *(*int32)(unsafe.Add(a, uint32(g)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	c = m.T0[s].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h&65280 == 0 {
		d = c
		goto c
	}
	if h&255 == 10 {
		goto e
	}
	f = c
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	d = f
c:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9613(m)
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
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if u == 0 {
		d = j
		goto c
	}
	f = j
	goto f
}
func Fn11698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, f, d, h, i, j, k, e, l, n, o, p, q int32
	_, _ = l, p
	g = m.G0
	b = g - 304
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = l0
	f = b + 48
	m.StepsLeft = a - 1
	d = Fn26252(m, f, 256, 9038086, b+32)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(c, _consts[127]))
	if i != l1 {
		goto c
	}
	e = d
d:
	if l2 != 0 {
		goto e
	}
b:
	o = *(*int32)(unsafe.Add(c, _consts[128]))
	m.StepsLeft = a - 1
	p = Fn10159(m, o, b+48, 0)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 304
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l1
	m.StepsLeft = a - 1
	j = Fn26252(m, d+f, 256-d, 8817017, b+16)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j + d
	goto d
e:
	*(*int32)(unsafe.Add(c, uint32(b))) = l2
	m.StepsLeft = a - 1
	l = Fn26252(m, b+48+e, 256-e, 9038007, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11813(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, e, r, d, s, t, u, v, c, w, f int32
	var x, g, y, h, z, i, j, A int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if k == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 10 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+184))
	e = *(*int32)(unsafe.Add(a, uint32(q+(l1-l0-32)>>2)))
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn11810(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s&33554431 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn10281(m, t+24, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if v == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	f = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 26 {
		goto g
	}
	i = c
	j = g
h:
	if j&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11381(m, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	d = e
	goto e
c:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn12036(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	m.StepsLeft = b
	return
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if y&2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	j = z
	goto h
}
func Fn11827(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, q, r, d, s, e, t, i, u, j, k, l, f, n, g int32
	var v, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if c&1 != 0 {
		goto b
	}
	d = c
c:
	s = *(*int32)(unsafe.Add(b, _consts[129]))
	e = s << 2
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t == 1 {
		goto d
	}
	i = 75663112
e:
	u = *(*int32)(unsafe.Add(b, uint32(i)))
	j = u << 2
	k = *(*int32)(unsafe.Add(b, uint32(e+(d+j))))
	switch k {
	case 0, 2:
		goto a
	default:
	}
	l = 4
	f = e - l
	n = k
	g = j + e + d + l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	if f == 0 {
		goto a
	}
	o = 4
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	if p != 0 {
		f = f - o
		n = p
		g = g + o
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, _consts[110]))
	r = *(*int32)(unsafe.Add(b, uint32(q+c)))
	d = r
	goto c
d:
	i = 75663116
	goto e
g:
	m.StepsLeft = a
	return
}
func Fn11864(m *base.Module, l0 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, f, g, h, l, n, e, c, o, i, p, q, r, j int32
	_ = l
	k = m.G0
	d = k - 1088
	m.G0 = d
	f = 1
	g = *(*int32)(unsafe.Add(b, _consts[130]))
	if uint32(g) <= uint32(f) {
		goto b
	}
	h = g
c:
	m.StepsLeft = a - 1
	l = Fn12034(m, l0, h, 46, 69, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn26287(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn9575(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	i = c + 16
	if e != 0 {
		goto d
	}
e:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(e+i))) = uint8(p)
	if base.F64_ne(l0, l0) != 0 {
		goto f
	}
	j = 534
g:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.G0 = d + 1088
	m.StepsLeft = a
	return c
b:
	h = f
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, i, d, e)
	goto e
f:
	m.StepsLeft = a - 1
	Fn11860(m, 6)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = r | 512
	goto g
}
func Fn12007(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, j, d, f, k, l, n, o, g, c, h, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&64 == 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = d&-8 + 24
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn9575(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	g = 22
	c = n
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	h = c + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g | e&512
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(p)
	m.StepsLeft = b
	return c
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i - 1
	goto b
c:
	m.StepsLeft = b - 1
	k = Fn9525(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = 150
		c = k
		goto e
	}
d:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, h, l0+16, d)
	goto g
}
func Fn12041(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, h, e, o, c, d, p, i, q, f, g int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j == 7 {
		goto b
	}
	h = 262
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn9575(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(q)
	f = d
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	l = Fn11466(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = l
		g = 775
		goto a
	}
d:
	m.StepsLeft = b
	return
c:
	f = e
	g = h
	goto a
e:
	base.MemoryCopy(m, i, e+16, c)
	goto f
}
func Fn12312(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, c, f, l, g, h int32
	if l0 == 0 {
		m.StepsLeft = b
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		if l0 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
			d = l1 & 256
			*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(d)>>8) == 0)
			j = *(*int32)(unsafe.Add(a, uint32(l0)+360))
			*(*int32)(unsafe.Add(a, uint32(l0)+360)) = j&6889572 | l1&74000869
			if d != 0 {
				k = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(k)+72)) = 8100
			} else {
			}
			if l1&524288 == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
				if e == 0 {
				} else {
					m.StepsLeft = b - 1
					Fn12156(m, e, 0)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
		}
		m.StepsLeft = b
		return
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l1 & c
	f = int32(uint32(l1) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f & c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l1)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l1)>>4) & c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l&8087648 | l1&133921791
	g = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = f&6 | int32(uint32(l1)>>24)&g
	h = l1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(h)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(h)>>(uint(g)%32)) & c
	m.StepsLeft = b
	return
}
func Fn12326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var n, c, j, h, k, a, o, l, e, f, g, p, i, q int32
	n = m.G0
	c = n - 32
	m.G0 = c
	j = 3
	h = 1
	switch l1 - h {
	case 0:
		goto d
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		k = 8681942
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 17:
		goto l
	case 18:
		goto m
	case 19:
		goto n
	case 20:
		goto o
	case 22:
		goto p
	case 23:
		goto q
	case 24:
		goto r
	case 31:
		goto s
	case 32:
		goto t
	case 33:
		goto u
	case 35, 36:
		goto v
	case 37:
		goto w
	case 38:
		goto x
	case 42:
		goto y
	case 43:
		goto z
	case 45:
		goto A
	case 47:
		goto B
	case 48:
		goto C
	case 49:
		goto D
	case 50:
		goto E
	case 51:
		goto F
	case 53:
		goto G
	case 54:
		goto H
	case 55:
		goto I
	case 56:
		goto J
	case 58:
		goto K
	case 59:
		goto L
	case 60:
		goto M
	case 61:
		goto N
	case 63:
		goto O
	case 66:
		goto P
	case 68:
		goto Q
	case 69:
		goto R
	case 70:
		goto S
	case 72:
		goto T
	case 73:
		goto U
	case 74:
		goto V
	case 77:
		goto W
	case 78:
		goto X
	case 79:
		goto Y
	case 80:
		goto Z
	case 81:
		goto aa
	case 82:
		goto ab
	case 83:
		goto ac
	case 84:
		goto ad
	case 85:
		goto ae
	case 87:
		goto af
	case 88:
		goto ag
	case 91:
		goto ah
	case 94:
		goto ai
	case 95:
		goto aj
	case 109:
		goto ak
	case 113:
		goto al
	case 114:
		goto b
	case 115:
		goto am
	case 116:
		goto an
	case 117:
		goto ao
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	case 6:
		goto av
	case 7:
		goto aw
	case 8:
		goto ax
	case 9:
		goto ay
	case 10:
		goto az
	case 11:
		goto aA
	case 12:
		goto aB
	case 13:
		goto aC
	case 14:
		goto aD
	case 15:
		goto b
	case 16:
		goto aE
	case 17:
		goto aF
	case 18:
		goto aG
	case 19:
		goto aH
	case 20:
		goto aI
	case 21:
		goto aJ
	case 22:
		goto aK
	case 23:
		goto aL
	case 24:
		goto aM
	case 25:
		goto aN
	case 26:
		goto aO
	case 27:
		goto aP
	case 28:
		goto aQ
	case 29:
		goto aR
	case 30:
		goto aS
	case 31:
		goto aT
	case 32:
		goto aU
	case 33:
		goto aV
	case 34:
		goto aW
	case 35:
		goto aX
	case 36:
		goto aY
	case 37:
		goto aZ
	case 38:
		goto a0
	case 39:
		goto a1
	case 40:
		goto a2
	case 41:
		goto a3
	case 42:
		goto a4
	case 43:
		goto a5
	case 44:
		goto a6
	case 45:
		goto a7
	case 46:
		goto a8
	case 47:
		goto a9
	case 48:
		goto ba
	case 49:
		goto bb
	case 50:
		goto bc
	case 51:
		goto bd
	case 52:
		goto be
	case 53:
		goto bf
	case 54:
		goto bg
	case 55:
		goto bh
	case 56:
		goto bi
	case 57:
		goto bj
	default:
	}
e:
	k = 8731345
h:
	a = k
a:
	if l0 == 0 {
		e = j
		f = h
		goto c
	}
	o = *(*int32)(unsafe.Add(d, uint32(l0)+32))
	if o == 0 {
		e = j
		f = h
		goto c
	}
	if l1 == 32 {
		goto bk
	}
	l = 3
bl:
	e = l
	f = 5
c:
	if l2 == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(d, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(d, uint32(c)+16)) = a
	i = 0
	m.StepsLeft = b - 1
	Fn12323(m, l0, f, l1, e, l2, i, i, i, 9074503, c+16)
	d = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto bn
	}
bo:
	m.G0 = c + 32
	m.StepsLeft = b
	return
bj:
	a = 8629644
	goto a
bi:
	a = 8401239
	goto a
bh:
	a = 8692800
	goto a
bg:
	a = 8692829
	goto a
bf:
	a = 8638609
	goto a
be:
	a = 8785936
	goto a
bd:
	a = 8780576
	goto a
bc:
	a = 8461219
	goto a
bb:
	a = 8544162
	goto a
ba:
	a = 8631165
	goto a
a9:
	a = 8425707
	goto a
a8:
	a = 8544240
	goto a
a7:
	a = 8543967
	goto a
a6:
	a = 8542598
	goto a
a5:
	a = 8392027
	goto a
a4:
	a = 8639732
	goto a
a3:
	a = 8426329
	goto a
a2:
	a = 8483731
	goto a
a1:
	a = 8640427
	goto a
a0:
	a = 8624791
	goto a
aZ:
	a = 8728108
	goto a
aY:
	a = 8708779
	goto a
aX:
	a = 8773039
	goto a
aW:
	a = 8482815
	goto a
aV:
	a = 8595345
	goto a
aU:
	a = 8776508
	goto a
aT:
	a = 8390682
	goto a
aS:
	a = 8394906
	goto a
aR:
	a = 8777938
	goto a
aQ:
	a = 8752556
	goto a
aP:
	a = 8753998
	goto a
aO:
	a = 8724777
	goto a
aN:
	a = 8542193
	goto a
aM:
	a = 8394637
	goto a
aL:
	a = 8752580
	goto a
aK:
	a = 8624718
	goto a
aJ:
	a = 8657400
	goto a
aI:
	a = 8648207
	goto a
aH:
	a = 8501561
	goto a
aG:
	a = 8513014
	goto a
aF:
	a = 8395032
	goto a
aE:
	a = 8541830
	goto a
aD:
	a = 8632425
	goto a
aC:
	a = 8482748
	goto a
aB:
	a = 8728551
	goto a
aA:
	a = 8482936
	goto a
az:
	a = 8474501
	goto a
ay:
	a = 8543429
	goto a
ax:
	a = 8802958
	goto a
aw:
	a = 8509274
	goto a
av:
	a = 8797621
	goto a
au:
	a = 8393635
	goto a
at:
	a = 8731536
	goto a
as:
	a = 8536403
	goto a
ar:
	a = 8724398
	goto a
aq:
	a = 8799195
	goto a
ap:
	a = 8545328
	goto a
k:
	a = 8552926
	goto a
s:
	a = 8667416
	goto a
an:
	a = 8392058
	goto a
am:
	a = 8516641
	goto a
b:
	a = 8446483
	goto a
al:
	a = 8803223
	goto a
Z:
	a = 8667077
	goto a
ak:
	a = 8657499
	goto a
aj:
	a = 8603303
	goto a
ae:
	a = 8639328
	goto a
ad:
	a = 8804144
	goto a
g:
	a = 8446752
	goto a
f:
	a = 8390758
	goto a
W:
	a = 9036474
	goto a
X:
	a = 8716543
	goto a
t:
	a = 9051838
	goto a
u:
	a = 9040023
	goto a
V:
	a = 9038888
	goto a
U:
	a = 8758864
	goto a
M:
	a = 8780768
	goto a
p:
	a = 9038905
	goto a
aa:
	a = 8709579
	goto a
J:
	a = 8780292
	goto a
I:
	a = 8788888
	goto a
K:
	a = 8787634
	goto a
ai:
	a = 8779924
	goto a
L:
	a = 8459358
	goto a
ao:
	a = 8459498
	goto a
ab:
	a = 8780217
	goto a
T:
	a = 9038875
	goto a
o:
	a = 8459437
	goto a
H:
	a = 8780371
	goto a
G:
	a = 8780409
	goto a
Q:
	a = 8780254
	goto a
F:
	a = 8780331
	goto a
E:
	a = 8596045
	goto a
P:
	a = 8596005
	goto a
D:
	a = 8595963
	goto a
ah:
	a = 8770943
	goto a
ac:
	a = 8788772
	goto a
C:
	a = 8596506
	goto a
B:
	a = 8700026
	goto a
O:
	a = 8717098
	goto a
A:
	a = 8715786
	goto a
Y:
	a = 9011724
	goto a
S:
	a = 8659349
	goto a
R:
	a = 8659500
	goto a
N:
	a = 8443253
	goto a
z:
	a = 8780474
	goto a
y:
	a = 8780444
	goto a
w:
	a = 8505900
	goto a
x:
	a = 8780550
	goto a
af:
	a = 8459395
	goto a
v:
	a = 8780521
	goto a
ag:
	a = 8569017
	goto a
r:
	a = 9038930
	goto a
q:
	a = 8716201
	goto a
n:
	a = 8655637
	goto a
m:
	a = 8655607
	goto a
l:
	a = 8446697
	goto a
d:
	a = 8543765
	goto a
j:
	a = 8682903
	goto a
i:
	a = 8681977
	goto a
bk:
	l = 2
	goto bl
bm:
	*(*int32)(unsafe.Add(d, uint32(c))) = a
	g = 0
	m.StepsLeft = b - 1
	Fn12323(m, l0, f, l1, e, g, g, g, g, 9075588, c)
	d = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto bo
	}
bn:
	m.StepsLeft = b
	return
}
func Fn12336(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var j, e, k, c, l, n, h, g, i, a, f, o int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(d, uint32(l0)+36))
	m.StepsLeft = b - 1
	c = Fn12335(m, k, l1)
	d = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	switch c - 1524 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto d
	case 19:
		g = 2
		goto e
	default:
	}
	if c == 0 {
		goto b
	}
	if c != 1500 {
		goto d
	}
g:
	n = *(*int32)(unsafe.Add(d, uint32(l0)+104))
	if n != 0 {
		goto h
	}
	h = 1
i:
	g = h
e:
	switch c - 1 {
	case 0:
		goto j
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		i = 8681942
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
		goto f
	case 115:
		goto as
	case 116:
		goto at
	case 117:
		goto au
	default:
	}
	switch c - 1500 {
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
		goto f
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
	i = 8731345
n:
	a = i
a:
	f = 0
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(d, uint32(e))) = a
	m.StepsLeft = b - 1
	Fn12323(m, l0, 8, c, g, f, f, f, f, 9075588, e)
	d = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	g = 3
	goto e
c:
	m.StepsLeft = b
	return
h:
	h = 2
	goto i
bp:
	a = 8629644
	goto a
bo:
	a = 8401239
	goto a
bn:
	a = 8692800
	goto a
bm:
	a = 8692829
	goto a
bl:
	a = 8638609
	goto a
bk:
	a = 8785936
	goto a
bj:
	a = 8780576
	goto a
bi:
	a = 8461219
	goto a
bh:
	a = 8544162
	goto a
bg:
	a = 8631165
	goto a
bf:
	a = 8425707
	goto a
be:
	a = 8544240
	goto a
bd:
	a = 8543967
	goto a
bc:
	a = 8542598
	goto a
bb:
	a = 8392027
	goto a
ba:
	a = 8639732
	goto a
a9:
	a = 8426329
	goto a
a8:
	a = 8483731
	goto a
a7:
	a = 8640427
	goto a
a6:
	a = 8624791
	goto a
a5:
	a = 8728108
	goto a
a4:
	a = 8708779
	goto a
a3:
	a = 8773039
	goto a
a2:
	a = 8482815
	goto a
a1:
	a = 8595345
	goto a
a0:
	a = 8776508
	goto a
aZ:
	a = 8390682
	goto a
aY:
	a = 8394906
	goto a
aX:
	a = 8777938
	goto a
aW:
	a = 8752556
	goto a
aV:
	a = 8753998
	goto a
aU:
	a = 8724777
	goto a
aT:
	a = 8542193
	goto a
aS:
	a = 8394637
	goto a
aR:
	a = 8752580
	goto a
aQ:
	a = 8624718
	goto a
aP:
	a = 8657400
	goto a
aO:
	a = 8648207
	goto a
aN:
	a = 8501561
	goto a
aM:
	a = 8513014
	goto a
aL:
	a = 8395032
	goto a
aK:
	a = 8541830
	goto a
aJ:
	a = 8632425
	goto a
aI:
	a = 8482748
	goto a
aH:
	a = 8728551
	goto a
aG:
	a = 8482936
	goto a
aF:
	a = 8474501
	goto a
aE:
	a = 8543429
	goto a
aD:
	a = 8802958
	goto a
aC:
	a = 8509274
	goto a
aB:
	a = 8797621
	goto a
aA:
	a = 8393635
	goto a
az:
	a = 8731536
	goto a
ay:
	a = 8536403
	goto a
ax:
	a = 8724398
	goto a
aw:
	a = 8799195
	goto a
av:
	a = 8545328
	goto a
q:
	a = 8552926
	goto a
y:
	a = 8667416
	goto a
at:
	a = 8392058
	goto a
as:
	a = 8516641
	goto a
f:
	a = 8446483
	goto a
ar:
	a = 8803223
	goto a
af:
	a = 8667077
	goto a
aq:
	a = 8657499
	goto a
ap:
	a = 8603303
	goto a
ak:
	a = 8639328
	goto a
aj:
	a = 8804144
	goto a
m:
	a = 8446752
	goto a
l:
	a = 8390758
	goto a
ac:
	a = 9036474
	goto a
ad:
	a = 8716543
	goto a
z:
	a = 9051838
	goto a
A:
	a = 9040023
	goto a
ab:
	a = 9038888
	goto a
aa:
	a = 8758864
	goto a
S:
	a = 8780768
	goto a
v:
	a = 9038905
	goto a
ag:
	a = 8709579
	goto a
P:
	a = 8780292
	goto a
O:
	a = 8788888
	goto a
Q:
	a = 8787634
	goto a
ao:
	a = 8779924
	goto a
R:
	a = 8459358
	goto a
au:
	a = 8459498
	goto a
ah:
	a = 8780217
	goto a
Z:
	a = 9038875
	goto a
u:
	a = 8459437
	goto a
N:
	a = 8780371
	goto a
M:
	a = 8780409
	goto a
W:
	a = 8780254
	goto a
L:
	a = 8780331
	goto a
K:
	a = 8596045
	goto a
V:
	a = 8596005
	goto a
J:
	a = 8595963
	goto a
an:
	a = 8770943
	goto a
ai:
	a = 8788772
	goto a
I:
	a = 8596506
	goto a
H:
	a = 8700026
	goto a
U:
	a = 8717098
	goto a
G:
	a = 8715786
	goto a
ae:
	a = 9011724
	goto a
Y:
	a = 8659349
	goto a
X:
	a = 8659500
	goto a
T:
	a = 8443253
	goto a
F:
	a = 8780474
	goto a
E:
	a = 8780444
	goto a
C:
	a = 8505900
	goto a
D:
	a = 8780550
	goto a
al:
	a = 8459395
	goto a
B:
	a = 8780521
	goto a
am:
	a = 8569017
	goto a
x:
	a = 9038930
	goto a
w:
	a = 8716201
	goto a
t:
	a = 8655637
	goto a
s:
	a = 8655607
	goto a
r:
	a = 8446697
	goto a
j:
	a = 8543765
	goto a
p:
	a = 8682903
	goto a
o:
	a = 8681977
	goto a
}
func Fn12397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, f, e, o, j, p, k, q, l, r, g, n, s, t int32
	var c int32
	d = 0
	if l1 == d {
		c = d
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	if l0 == h {
		c = d
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if i == 58 {
		c = d
		goto a
	}
	f = i
	e = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		c = d
		goto a
	}
	if f != 58 {
		goto d
	}
	j = l0 + e
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn12619(m, l0, e-1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	if k == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn12620(m, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l != 0 {
		c = l
		goto a
	}
	g = 0
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == g {
		c = g
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	c = g
a:
	m.StepsLeft = a
	return c
d:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0+e))))
	f = o
	e = e + 1
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn12460(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, f, l, g, n, o, h, p, q, r, s int32
	var d int64
	i = *(*int32)(unsafe.Add(b, _consts[131]))
	m.StepsLeft = a - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 24)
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
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 18
	m.StepsLeft = a - 1
	e = Fn12620(m, 8753304)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	f = Fn12620(m, 8630076)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
}
func Fn12644(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, f, j, k, l, g, n, h, o, p, q, r, s, t int32
	var u int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto f
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	r = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = i << 2
	if f != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
h:
	base.MemoryFill(m, e, int32(0), f)
	goto i
a:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = n << 2
	if h != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
j:
	base.MemoryFill(m, g, int32(0), h)
	goto k
}
func Fn12724(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, e, l, i, j, f, n, d, g, o, h, k int32
	if l0 == 0 {
		goto b
	}
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+16))
	l = *(*int32)(unsafe.Add(c, uint32(b)+28))
	if e == l {
		goto d
	}
e:
	if e == 0 {
		goto f
	}
	i = e - 1
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = i
	j = i
g:
	f = *(*int32)(unsafe.Add(c, uint32(b)+8))
	if f <= 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+20))
	d = f - 1
	g = n + f<<3 - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(c, uint32(g)))
	if o <= j {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	h = 1
	if uint32(h) < uint32(d+h) {
		d = d - h
		g = g - 8
		goto h
	}
a:
	k = *(*int32)(unsafe.Add(c, uint32(b)))
	if k != 0 {
		b = k
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
d:
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = -1
	goto e
f:
	j = 0
	goto g
}
func Fn12742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, f, k, l, c, n, d, o, g, p, e, q, r, h, s int32
	var t int32
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	switch i - 9 {
	case 0, 4:
		goto c
	default:
	case 6, 7, 8:
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	m.StepsLeft = a - 1
	c = Fn12462(m, l2, l, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+32))
	h = 0
	m.StepsLeft = a - 1
	Fn12720(m, l1, r, c, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12409(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	f = 0
	m.StepsLeft = a - 1
	Fn12720(m, l1, j, l2, f, f)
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
e:
	if l0 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto g
	}
	e = 0
	m.StepsLeft = a - 1
	Fn12200(m, e, e, e, 1, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return
f:
	d = 0
	m.StepsLeft = a - 1
	Fn12200(m, d, d, d, 1, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn12321(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	var f, c, F, o, p, q, g, d, G, r, s, t, H, u, I, J int32
	var v, w, i, j, K, x, h, e, L, y, z, A, N, B, O, P int32
	var C, D, k, l, E, n int32
	if l1 != 0 {
		goto g
	}
h:
	n = 0
d:
	m.StepsLeft = b
	return n
g:
	f = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	switch F - 6 {
	case 0, 1, 2:
		goto j
	default:
	case 11:
		goto k
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != 0 {
		f = E
		goto i
	}
	goto h
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto l
	}
m:
	k = 0
e:
	l = k
n:
	if l != 0 {
		n = l
		goto d
	}
	goto a
k:
	if l0 == c {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o&1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o | 1
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != 0 {
		goto p
	}
q:
	i = 0
f:
	j = i
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K ^ 1
	if j == 0 {
		goto a
	}
	n = j
	goto d
o:
	m.StepsLeft = b
	return f
p:
	g = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	switch G - 6 {
	case 0, 1, 2:
		goto t
	default:
	case 11:
		goto u
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w != 0 {
		g = w
		goto s
	}
	goto q
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	v = Fn12985(m, l0, J)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		i = v
		goto f
	}
	goto b
u:
	if l0 == d {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if r&1 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == 0 {
		goto b
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r | t
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	u = Fn12985(m, l0, H)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I ^ t
	if u == 0 {
		goto b
	}
	i = u
	goto f
v:
	j = g
	goto r
l:
	h = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	switch L - 6 {
	case 0, 1, 2:
		goto x
	default:
	case 11:
		goto y
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if D != 0 {
		h = D
		goto w
	}
	goto m
x:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	C = Fn12985(m, l0, P)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		k = C
		goto e
	}
	goto c
y:
	if l0 == e {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if y&1 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == 0 {
		goto c
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y | A
	N = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	B = Fn12985(m, l0, N)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O ^ A
	if B == 0 {
		goto c
	}
	k = B
	goto e
z:
	l = h
	goto n
}
func Fn13064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, e, n, f, o, d, p, g, q, r int32
	_ = j
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.StepsLeft = b - 1
	j = Fn12944(m, c+12, l2, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = n - 1000
	if uint32(f) <= 11 {
		goto c
	}
	d = 8546023
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn12952(m, l0, l, l1, 2, e, d, 0, 9097212, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[132])))
	d = o
	goto d
e:
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13130(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, n, f, o, g, p, c, h, q, r, i, d, s, j, t int32
	var k, u, v, w, x int32
	_ = l
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if c != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if j != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if k != 0 {
		goto p
	}
b:
	w = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	l = Fn12593(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn12521(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn12521(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto k
l:
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h == 0 {
		d = c
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn12416(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	d = i
c:
	m.StepsLeft = a - 1
	Fn12352(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn12416(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
p:
	u = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13140(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, p, q, e, r, f, s, t, i, u, j, v, k, w int32
	var l, x, y, n, z, o, A, B, c int32
	g = 0
	d = -1
	if l0 == g {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
e:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = r
g:
	if f == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch s - 13 {
	case 0, 2:
		j = g
		goto c
	case 1:
		goto h
	default:
		c = d
	}
a:
	m.StepsLeft = b
	return c
d:
	e = 0
	goto e
f:
	f = 0
	goto g
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn12615(m, v, 8947451)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if k < 0 {
		c = d
		goto a
	}
	l = k + j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		goto i
	}
	o = l
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn12525(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = o
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn12586(m, t, 1, l0+28)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i < 0 {
		c = d
		goto a
	}
	j = i
	goto c
b:
	m.StepsLeft = b
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn12615(m, y, 9104337)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if n < 0 {
		c = d
		goto a
	}
	o = l + n
	goto j
}
func Fn13441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, e, f, F, g, q, G, r, h, s, H, I, i, t, J, j int64
	var u, K, k, v, L, N, w int64
	var l, d, O, x, b, n, y, P, Q, z, R, S, T, A, U, V int32
	var B, W, X, C, Y, Z, D, aa, ab, ac, E, ad, o, ae, af, ag int32
	var ah, ai, aj, ak, al int32
	p = 24
	m.StepsLeft = c - 1
	l = Fn26300(m, base.I32_wrap_i64(p))
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		x = 0
		goto b
	}
	m.StepsLeft = c - 1
	d = Fn26300(m, 24)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn26301(m, l)
	a = m.M
	c = m.StepsLeft
	b = 0
o:
	if b == 0 {
		goto p
	}
	y = 4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P != 1 {
		goto c
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	f = e + base.I64_extend_i32_u(y)
	if uint64(f) < uint64(e) {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(f) <= uint64(F) {
		goto q
	}
c:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
d:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if S != 1 {
		goto e
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(g) {
		goto e
	}
	q = g + 4
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(q) <= uint64(G) {
		goto r
	}
e:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
f:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if l2 != 0 {
		goto s
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 1 {
		goto g
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(j) {
		goto g
	}
	u = j + 4
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(u) <= uint64(K) {
		goto t
	}
g:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab != 1 {
		goto i
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(k) {
		goto i
	}
	v = k + 4
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(v) <= uint64(L) {
		goto u
	}
i:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
a:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ad == 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ah == 1 {
		goto w
	}
	w = 0
x:
	m.StepsLeft = c - 1
	ai = Fn13508(m, l0, ag, w)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto y
	}
	if b != 0 {
		goto z
	}
A:
	m.StepsLeft = c
	return ai
b:
	b = x
	goto o
n:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(int32(1))
	x = d
	goto b
p:
	n = l0 + 8
	if n != 0 {
		goto B
	}
C:
	m.StepsLeft = c
	return -1
B:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 14
	goto C
q:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	base.MemoryCopy(m, z+base.I32_wrap_i64(e), int32(9104342), y)
	goto d
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(g)))) = R
	goto f
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U != 1 {
		goto j
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(h) {
		goto j
	}
	s = h + 8
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(s) <= uint64(H) {
		goto D
	}
j:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(V)
k:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if W != 1 {
		goto l
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(i) {
		goto l
	}
	t = i + 8
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(t) <= uint64(J) {
		goto E
	}
l:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(X)
m:
	goto a
D:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(B+base.I32_wrap_i64(h)))) = r
	goto k
E:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(C+base.I32_wrap_i64(i)))) = I
	goto m
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(D+base.I32_wrap_i64(j)))) = base.I32_wrap_i64(r)
	goto h
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(E+base.I32_wrap_i64(k)))) = aa
	goto a
v:
	o = l0 + 8
	if o != 0 {
		goto F
	}
G:
	if b != 0 {
		goto H
	}
I:
	m.StepsLeft = c
	return -1
F:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = 20
	goto G
H:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ae == 1 {
		goto J
	}
K:
	m.StepsLeft = c - 1
	Fn26301(m, b)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn26301(m, af)
	a = m.M
	c = m.StepsLeft
	goto K
w:
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	w = N
	goto x
y:
	m.StepsLeft = c
	return 0
z:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ak == 1 {
		goto L
	}
M:
	m.StepsLeft = c - 1
	Fn26301(m, b)
	a = m.M
	c = m.StepsLeft
	goto A
L:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn26301(m, al)
	a = m.M
	c = m.StepsLeft
	goto M
}
func Fn13485(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, o, e, f, h, i, p, q, c, r, j, s, t, u, k int32
	var v, w, l, g int32
	var x int64
	if l2 != 0 {
		goto b
	}
	d = 0
c:
	x = *(*int64)(unsafe.Add(b, uint32(l0)+48))
	if base.B2i32(uint32(d) < 65536)&base.B2i32(uint64(l1) < uint64(x)) == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if o&2 != 0 {
		goto d
	}
	f = 0
	h = l0 + 8
	m.StepsLeft = a - 1
	i = Fn13453(m, l0, l1, f, h)
	b = m.M
	a = m.StepsLeft
	if i == f {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(i)+48))
	m.StepsLeft = a - 1
	q = Fn13590(m, p, 0, f, h)
	b = m.M
	a = m.StepsLeft
	c = q
f:
	if c != 0 {
		goto g
	}
	l = -1
h:
	m.StepsLeft = a
	return l
a:
	g = l0 + 8
	if g != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a - 1
	n = Fn26287(m, l2)
	b = m.M
	a = m.StepsLeft
	d = n
	goto c
d:
	e = l0 + 8
	if e != 0 {
		goto k
	}
l:
	m.StepsLeft = a
	return -1
k:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(e))) = 25
	goto l
e:
	c = 0
	goto f
g:
	if d != 0 {
		goto m
	}
	j = 0
n:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if s != 0 {
		goto o
	}
	k = 0
p:
	if k != j {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn13521(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto q
	}
	l = v
	goto h
m:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l2+d-1))))
	j = base.B2i32(r == 47)
	goto n
o:
	m.StepsLeft = a - 1
	t = Fn26287(m, c)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t+c-1))))
	k = base.B2i32(u == 47)
	goto p
q:
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(g))) = 18
	goto j
}
func Fn13534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g int64
	var h, i, k, l, n, o, p, q, c, r, s, d, j int32
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	e = 4294967295
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(e) <= uint64(f) {
		goto a
	}
	g = f
b:
	h = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	i = l0 + 20
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if k == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	p = Fn13897(m, i, 2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	c = p
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h - r)
	switch c + 5 {
	case 0:
		goto f
	default:
	case 5, 6:
		j = c
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto i
	}
j:
	j = 2
g:
	m.StepsLeft = b
	return j
a:
	g = e
	goto b
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	m.StepsLeft = b - 1
	n = Fn13889(m, i, l<<2&4)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = n
		goto e
	}
d:
	m.StepsLeft = b
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s != 0 {
		goto h
	}
	m.StepsLeft = b
	return 3
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 13
	goto j
}
func Fn13599(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, c int32
	var y, z, d, e, g, A, f, B, C int32
	var h int64
	_, _ = o, B
	i = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.StepsLeft = b - 1
	j = Fn26232(m, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.StepsLeft = b - 1
	r = Fn26229(m, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r < 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	w = Fn26124(m, u, v)
	a = m.M
	b = m.StepsLeft
	if 0 <= w {
		h = 0
		goto h
	}
	x = *(*int32)(unsafe.Add(a, _consts[97]))
	if l0 != 0 {
		goto i
	}
j:
	c = l0 + 168
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = m.G0
	d = z - 16
	m.G0 = d
	m.StepsLeft = b - 1
	e = Fn26107(m, y, d+12, 75681456, 75681460, 1)
	a = m.M
	b = m.StepsLeft
	if e != -1 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, _consts[97])) = 44
a:
	m.G0 = d + 16
	h = -1
h:
	m.StepsLeft = b
	return h
b:
	m.StepsLeft = b
	return 0
f:
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	if l0 != 0 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.StepsLeft = b - 1
	o = Fn26229(m, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = l0 + 168
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	goto m
g:
	t = *(*int32)(unsafe.Add(a, _consts[97]))
	if l0 != 0 {
		goto n
	}
o:
	c = l0 + 168
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto j
k:
	g = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	A = Fn26104(m, e, g)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[97]))
	switch f - 44 {
	case 0, 19:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto a
	default:
	}
	if f == 31 {
		goto e
	}
	if f != 2 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	B = Fn26105(m, e, g)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	if C != 54 {
		goto a
	}
	goto d
	goto d
}
func Fn13654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, d, e, f, g, h, n, i, j, k, l, c int32
	a = l2
	d = -1
	if a&-2048 == 55296 {
		c = d
		goto a
	}
	if uint32(a) <= 65535 {
		goto b
	}
	if 1114111 < uint32(a) {
		c = d
		goto a
	}
	f = 4
	if uint32(l3) < uint32(f) {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(a)
	g = int32(uint32(a-65536) >> 10)
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(g)
	h = 8
	n = int32(uint32(g+55296) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(b, uint32(l1)+1)) = uint8(n)
	i = 3
	j = f
	k = i
	l = int32(uint32(a)>>(uint(h)%32))&i | -36
d:
	*(*uint8)(unsafe.Add(b, uint32(l1+k))) = uint8(l)
	c = j
a:
	return c
b:
	e = 2
	if !(uint32(l3) < uint32(e)) {
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(a)
		j = e
		k = 1
		l = int32(uint32(a) >> 8)
		goto d
	}
	return -2
c:
	return -2
}
func Fn13689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var e, a, b, g, c, d int32
	if uint32(l2) <= 159 {
		goto c
	}
	if uint32(l2) < 192 {
		goto d
	}
	if uint32(l2-888) < 88 {
		goto e
	}
	if l2&-16 == 8208 {
		goto f
	}
	if l2 == 8364 {
		d = 164
		goto a
	}
	if l2 == 8367 {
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
	a = -160
	b = 24170624
	goto b
e:
	a = -888
	b = 24170656
	goto b
f:
	a = -8208
	b = 24170752
	goto b
g:
	e = -91
	goto h
}
func Fn13701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if uint32(l2) <= 159 {
		d = l2
		goto b
	}
	if uint32(l2) < 256 {
		goto c
	}
	if uint32(l2-264) < 32 {
		a = -264
		b = 24172416
		goto a
	}
	if l2&-16 == 368 {
		goto d
	}
	if uint32(l2-7680) < 136 {
		a = -7680
		b = 24172464
		goto a
	}
	if l2&-8 != 7920 {
		goto e
	}
	a = -7920
	b = 24172600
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
	b = 24172320
	goto a
d:
	a = -368
	b = 24172448
	goto a
e:
	return -1
}
func Fn13736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l2) <= 127 {
		goto c
	}
	if uint32(l2-160) < 24 {
		a = -160
		b = 24182496
		goto a
	}
	if uint32(l2-1024) < 96 {
		a = -1024
		b = 24182528
		goto a
	}
	if l2 == 8470 {
		c = 252
		goto b
	}
	if l2&-8 == 8728 {
		goto d
	}
	if 167 < uint32(l2-9472) {
		goto e
	}
	a = -9472
	b = 24182640
a:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+b+a))))
	if d != 0 {
		c = d
		goto b
	}
e:
	return -1
b:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(c)
	return 1
c:
	c = l2
	goto b
d:
	a = -8728
	b = 24182624
	goto a
}
func Fn13758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l2) <= 127 {
		goto c
	}
	if uint32(l2-160) < 96 {
		a = -160
		b = 24188752
		goto a
	}
	if uint32(l2-1456) < 64 {
		a = -1456
		b = 24188848
		goto a
	}
	if uint32(l2-8208) < 24 {
		a = -8208
		b = 24188912
		goto a
	}
	if l2 == 8362 {
		c = 166
		goto b
	}
	if 55 < uint32(l2-64280) {
		goto d
	}
	a = -64280
	b = 24188944
a:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+b+a))))
	if d != 0 {
		c = d
		goto b
	}
d:
	return -1
b:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(c)
	return 1
c:
	c = l2
	goto b
}
func Fn13778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l2) <= 127 {
		goto c
	}
	if l2&-32 == 160 {
		goto d
	}
	if uint32(l2-1024) < 240 {
		a = -1024
		b = 24192912
		goto a
	}
	if uint32(l2-8208) < 48 {
		a = -8208
		b = 24193152
		goto a
	}
	if l2 == 8364 {
		c = 136
		goto b
	}
	if 23 < uint32(l2-8464) {
		goto e
	}
	a = -8464
	b = 24193200
a:
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l2+b+a))))
	if d != 0 {
		c = d
		goto b
	}
e:
	return -1
b:
	*(*uint8)(unsafe.Add(e, uint32(l1))) = uint8(c)
	return 1
c:
	c = l2
	goto b
d:
	a = -160
	b = 24192880
	goto a
}
func Fn14095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, n, i, o, c, j, p, q, e, r, s, t, u, d, k int32
	var v, w, x, y, l, f int32
	g = l1 - 1
	m.StepsLeft = a - 1
	h = Fn14092(m, l0, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	l = h
e:
	f = l
c:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	i = 0
	if l2 == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	c = o + g*40
	m.StepsLeft = a - 1
	j = Fn14060(m, c, l2, base.I64_extend_i32_s(l3), -1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	d = j
g:
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(k)+64)) = d
	m.StepsLeft = a - 1
	Fn13993(m, k, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	x = Fn13984(m, w, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto c
b:
	l = i
	goto e
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(q)+80)))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if r&2 == 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+18)))
	if s == e {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn14062(m, c, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto g
h:
	*(*uint8)(unsafe.Add(b, uint32(c)+18)) = uint8(e)
	f = 0
	goto c
}
func Fn14167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, h, f, c, i, j, r, k, d, l, s, t, n, o, p, g int32
	var q int32
	if l2 != 0 {
		goto b
	}
	if l4 != 0 {
		goto c
	}
	p = 0
d:
	g = p
e:
	if g != 0 {
		goto f
	}
	q = l1 - l3
g:
	m.StepsLeft = a
	return q
b:
	if l4 == 0 {
		goto h
	}
	if l1 < l3 {
		goto i
	}
	e = l3
j:
	if 0 < e {
		goto k
	}
l:
	m.StepsLeft = a
	return l1 - l3
h:
	m.StepsLeft = a
	return 1
a:
	g = n - o
	goto e
m:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[134]))))
	n = 0
	o = t
	goto a
i:
	e = l1
	goto j
k:
	h = e + 1
	f = l2
	c = l4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if i == 0 {
		goto m
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[134]))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[134]))))
	if j != k {
		n = j
		o = k
		goto a
	}
	d = 1
	l = h - d
	if uint32(d) < uint32(l) {
		h = l
		f = f + d
		c = c + d
		goto n
	}
	goto l
c:
	p = -1
	goto d
f:
	q = g
	goto g
}
func Fn14184(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	v := m.M
	var i, j, k, c, l, n, o, p, d, u, q int32
	var e, r, b, f, s, g, t, h int64
	if 8 <= uint64(l0) {
		goto b
	}
	if uint64(l0) < 2 {
		q = 0
		goto c
	}
	g = l0
	o = 40
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = g << 1
	p = o - 10
	if uint64(g) < 4 {
		g = t
		o = p
		goto d
	}
	h = t
	d = p
a:
	u = int32(*(*uint16)(unsafe.Add(v, uint32(base.I32_wrap_i64(h)&7<<1)+uint32(_consts[135]))))
	q = d + u - 10
c:
	m.StepsLeft = a
	return base.I32_extend16_s(q)
b:
	i = 40
	if 256 <= uint64(l0) {
		goto e
	}
	b = l0
	c = i
f:
	if uint64(b) < 16 {
		h = b
		d = c
		goto a
	}
	f = b
	l = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int64(uint64(f) >> 1)
	n = l + 10
	if 31 < uint64(f) {
		f = s
		l = n
		goto g
	}
	h = s
	d = n
	goto a
e:
	e = l0
	j = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int64(uint64(e) >> 4)
	k = j + 40
	if 4095 < uint64(e) {
		e = r
		j = k
		goto h
	}
	b = r
	c = k
	goto f
}
func Fn14198(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, e, f, k, l, g, n, o, p, q, r, s, t, d, h int32
	var i int32
	j = m.G0
	b = j - 48
	m.G0 = b
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if uint32(e) < uint32(k) {
		d = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	if l != 0 {
		d = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	n = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(n + g)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	p = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, 12, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	d = base.B2i32(t != 2)
a:
	h = d
	i = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	m.G0 = b + 48
	m.StepsLeft = c
	return i
b:
	m.StepsLeft = c
	return 0
c:
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	h = 0
	i = 3594
	goto d
}
func Fn14714(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, D, i, E, j, r, s, t, u, k, e, d, l, F int32
	var n, G, o, v, w, x, y, p, f, z, A, B, C, q int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 1 < uint32((g-43)&255) {
		q = l0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((h-43)&255) {
		k = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	i = Fn14714(m, D)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	j = Fn14714(m, E)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if r&268435457 != 268435456 {
		goto d
	}
e:
	if h == 44 {
		goto f
	}
	t = j
g:
	e = t
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 1 < uint32((l-43)&255) {
		p = d
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	n = Fn14714(m, F)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	o = Fn14714(m, G)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if v&268435457 != 268435456 {
		goto i
	}
j:
	if l == 44 {
		goto k
	}
	x = o
l:
	f = x
m:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z&268435457 != 268435456 {
		goto n
	}
o:
	if g == 44 {
		goto p
	}
	B = f
q:
	m.StepsLeft = b
	return B
a:
	m.StepsLeft = b
	return q
b:
	e = k
	goto h
r:
	if base.B2i32(r&536870913 != 536870912)&base.B2i32(s&268435457 != 268435456) != 0 {
		k = c
		goto b
	}
	if h == 44 {
		goto s
	}
	u = i
t:
	k = u
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s&536870913 != 536870912 {
		goto r
	}
	goto e
f:
	t = i
	goto g
s:
	u = j
	goto t
u:
	if base.B2i32(z&536870913 != 536870912)&base.B2i32(A&268435457 != 268435456) != 0 {
		q = l0
		goto a
	}
	if g == 44 {
		goto v
	}
	C = e
w:
	q = C
	goto a
c:
	f = p
	goto m
x:
	if base.B2i32(v&536870913 != 536870912)&base.B2i32(w&268435457 != 268435456) != 0 {
		p = d
		goto c
	}
	if l == 44 {
		goto y
	}
	y = n
z:
	p = y
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if w&536870913 != 536870912 {
		goto x
	}
	goto j
k:
	x = n
	goto l
y:
	y = o
	goto z
n:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&536870913 != 536870912 {
		goto u
	}
	goto o
p:
	B = e
	goto q
v:
	C = f
	goto w
}
func Fn14762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, l, n, g, h, i, j, o, p, q, r, k int32
	_ = o
	d = l2
	if l1 == 0 {
		goto a
	}
	e = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = e
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&532480 == 0 {
		goto e
	}
	if f&524288 != 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g != 114 {
		j = g
		goto b
	}
	h = c + 12
g:
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if i != 0 {
		c = i
		goto d
	}
a:
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(d)
	m.StepsLeft = a
	return
h:
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(d)
	if d != j {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn14762(m, l0, q, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if k != 0 {
		e = k
		goto c
	}
	goto a
b:
	goto h
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = l
	goto b
f:
	n = *(*int32)(unsafe.Add(b, uint32(c)+20))
	h = n + 8
	goto g
i:
	m.StepsLeft = a - 1
	o = Fn14763(m, l0, e, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
j:
	m.StepsLeft = a
	return
}
func Fn14916(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var k, l, b, n, o, h, d, i, p, g, e, q, f, j, r, s int32
	var t int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 168 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if l&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if n != o {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+300))
	if d == 0 {
		goto a
	}
	i = l1 + 44
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == p {
		goto b
	}
	g = d
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != i {
		g = e
		goto c
	}
	if b == 0 {
		goto a
	}
	f = e
	j = g + 12
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
b:
	f = d
	j = h + 300
	goto d
}
func Fn14977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, e, l, n, o, p, f, q, r, s, g int32
	var t, u, v, w, x int32
	_, _ = r, u
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	c = Fn14967(m, l0, h, 1)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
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
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	m.StepsLeft = a - 1
	d = Fn14967(m, l0, j, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn14462(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	e = 0
	m.StepsLeft = a - 1
	l = Fn14978(m, c, e, d, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	switch l {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 4:
		goto i
	}
	g = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = g
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	u = Fn13989(m, t, 8883079, -1, g, -1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn14462(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
i:
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = f
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	r = Fn13989(m, q, 8571403, -1, f, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn14061(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn14968(m, l0, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, b, j, k, l, n, e, o, f, p, g, q, r, h, s, t int32
	var d int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = j
	m.StepsLeft = a - 1
	k = Fn15072(m, b+12, b+8, b+4, b, l2)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if n == 6 {
		goto d
	}
	e = 116
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, f, 8854349)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 13, e, g, g)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 16
	m.StepsLeft = a
	return d
d:
	r = *(*int32)(unsafe.Add(c, uint32(b)+8))
	m.StepsLeft = a - 1
	h = Fn15041(m, l0, b+12, r)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(c, uint32(b)+12))
	*(*int32)(unsafe.Add(c, uint32(l1))) = t
	d = h
	goto b
a:
	m.StepsLeft = a
	return 0
c:
	e = 102
	goto e
f:
	d = 0
	goto b
}
func Fn15171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, c, g, h, i, j, k, l, e, n, o, p, q, r, s int32
	m.StepsLeft = a - 1
	d = Fn17271(m, l0)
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
	c = Fn15128(m, 58523976)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn15123(m, c, 58523976)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	if l1 == -1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l == 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn15042(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if l1 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn15063(m, q, l1, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
f:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn15042(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn15153(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	m.StepsLeft = a
	return c
j:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto e
g:
	m.StepsLeft = a - 1
	e = Fn15128(m, 58523656)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e == 0 {
		goto j
	}
	goto h
i:
	m.StepsLeft = a
	return c
}
func Fn15206(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, e, k, f, g, l, n, o, h, i, p int32
	m.StepsLeft = a - 1
	c = Fn17008(m, 32, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	i = 0
d:
	m.StepsLeft = a
	return i
b:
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
c:
	d = 4096
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	e = Fn17007(m, d, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e == 0 {
		goto b
	}
	f = 4096
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	m.StepsLeft = a - 1
	g = Fn17007(m, f, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = g
	if g != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+40)) = c
		h = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = h
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = 0
		i = h
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn17011(m, n, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, f, k, l, e, c, n, g, d, h, o int32
	var p, q int64
	if l0 == 0 {
		goto b
	}
	if l1 < 0 {
		goto c
	}
	e = l1
d:
	m.StepsLeft = b - 1
	c = Fn15221(m, 58524676)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o | 512
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8670724)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn16185(m, 32, 786690, f, f)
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
	m.StepsLeft = b - 1
	l = Fn26287(m, l0)
	a = m.M
	b = m.StepsLeft
	e = l
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn15448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, f, c, r, d, s, t, u, j, v, k, g, l, n, h int32
	var o, w, p, x, i int32
	_ = t
	e = 0
	q = m.G0
	f = q - 16
	m.G0 = f
	m.StepsLeft = a - 1
	c = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l2, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c <= 0 {
		i = e
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn17007(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = d
	m.StepsLeft = a - 1
	t = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l2, f+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn15232(m, l1, d, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c != j {
		goto d
	}
c:
	p = 1
e:
	m.StepsLeft = a - 1
	Fn17011(m, d, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = p
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	k = 0
	g = j
	l = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g <= 0 {
		p = e
		goto e
	}
	n = k + g
	h = l - g
	m.StepsLeft = a - 1
	o = Fn15232(m, l1, d+n, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != h {
		k = n
		g = o
		l = h
		goto f
	}
	goto c
	goto c
}
func Fn15494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, e, j, k, d, l, n, o, f, p, q, c int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l1 != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	switch l {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		c = 0
	}
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, 0, 8768877)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	e = 0
	m.StepsLeft = b - 1
	Fn16185(m, 46, 181, e, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return 0
	}
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto g
j:
	if l1 != 0 {
		goto k
	}
l:
	f = 1
	if l2 == 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	c = f
	goto a
i:
	c = 1
	goto a
h:
	c = 1
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto l
}
func Fn15504(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var i, d, f, j, k, l, n, o, p, q, r, e, s, t, g, h int32
	var u, v, w, b int32
	i = m.G0
	d = i - 16
	m.G0 = d
	f = 1
	m.StepsLeft = a - 1
	j = Fn16645(m, l0, 8900074)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		b = f
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn16645(m, l0, 8843979)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		b = f
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn16645(m, l0, 8927255)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		b = -1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn16645(m, l0, 8923215)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		b = 1
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	s = Fn16645(m, l0, 8927207)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if g == 0 {
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(g)+92))
	if h == 0 {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	u = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 8, 0, d+12)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u <= 0 {
		b = e
		goto a
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	b = w
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
}
func Fn15519(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, d, r, s int32
	var t int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn17281(m, e)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c <= 204 {
		goto d
	}
	if c == 205 {
		goto e
	}
	if c == 786 {
		goto b
	}
	if c != 1059 {
		goto c
	}
b:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(b, uint32(s)+12))
	m.StepsLeft = a
	return t
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8700911)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16185(m, 46, 152, d, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n)+20))
	m.StepsLeft = a
	return o
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a
	return l
g:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a
	return j
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
d:
	switch c - 22 {
	case 0:
		goto h
	case 1:
		goto b
	default:
		goto c
	case 3:
		goto g
	case 4:
		goto f
	}
}
func Fn15803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, k, e, l, n, o, p, q, r, s, f int32
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	m.StepsLeft = a - 1
	d = Fn15109(m, g, c+12, l2, 58532744)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn15802(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	if o == 1 {
		goto e
	}
f:
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn15123(m, d, 58532744)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn15123(m, 0, 58532744)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = g
	goto b
d:
	m.StepsLeft = a - 1
	Fn15123(m, d, 58532744)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = 1
	goto f
g:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn15906(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	goto h
}
func Fn15822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, y, d, z, A, B, o, h, i, f, j, C, k, D, p, q int32
	var E, r, g, l, F, n, G, s, t, H, u, v, w, x, e int32
	c = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch z - 4 {
	case 0:
		goto d
	default:
		e = c
	case 2:
		goto e
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	e = 1
	goto a
c:
	f = i
	j = 8455588
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	k = Fn16833(m, C)
	b = m.M
	a = m.StepsLeft
	D = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	p = Fn16833(m, D)
	b = m.M
	a = m.StepsLeft
	if k != p {
		r = p
		goto g
	}
	q = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if E != 0 {
		f = f + q
		j = j + q
		goto f
	}
	r = k
g:
	if k-r != 0 {
		goto h
	}
	v = 58533552
i:
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w < 0 {
		e = c
		goto a
	}
	x = w
	goto b
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	if h == 0 {
		e = c
		goto a
	}
	i = h
	goto c
e:
	m.StepsLeft = a - 1
	A = Fn17096(m, l0, d+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	if A == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o != 0 {
		i = o
		goto c
	}
	x = 1
	goto b
j:
	m.StepsLeft = a
	return 0
h:
	g = i
	l = 8675837
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	n = Fn16833(m, F)
	b = m.M
	a = m.StepsLeft
	G = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	s = Fn16833(m, G)
	b = m.M
	a = m.StepsLeft
	if n != s {
		u = s
		goto l
	}
	t = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H != 0 {
		g = g + t
		l = l + t
		goto k
	}
	u = n
l:
	if n-u != 0 {
		e = c
		goto a
	}
	v = 58533560
	goto i
}
func Fn15857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, u, v, w, j, x, c, y, k, h, d, z, e, l, f, n int32
	var o, A, p, B, q, r, g, i, C, D, s, E, F, G, H, I int32
	var J, K int32
	_ = y
	m.StepsLeft = a - 1
	t = Fn15926(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	y = 58525484
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h != 0 {
		goto f
	}
	d = 1
g:
	z = *(*int32)(unsafe.Add(b, _consts[138]))
	if h != z {
		g = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = *(*int32)(unsafe.Add(b, _consts[139]))
	if l < e {
		g = d
		goto b
	}
	if l <= e {
		goto h
	}
i:
	if h != 0 {
		goto j
	}
	r = -1
k:
	g = r
b:
	i = g
c:
	if i != 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
n:
	if l3 != 0 {
		goto o
	}
p:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8508823)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 106, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if c != 0 {
		goto q
	}
	k = 1
r:
	i = k
	goto c
q:
	k = -1
	goto r
f:
	d = -1
	goto g
h:
	f = e<<2 - 4
	n = e + 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n - 1
	if o <= 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(A+f)))
	B = *(*int32)(unsafe.Add(b, _consts[140]))
	q = *(*int32)(unsafe.Add(b, uint32(B+f)))
	if uint32(q) < uint32(p) {
		g = d
		goto b
	}
	if uint32(q) <= uint32(p) {
		f = f - 4
		n = o
		goto s
	}
	goto i
t:
	i = 0
	goto c
j:
	r = 1
	goto k
l:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8508823)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 786689, s, s)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
m:
	F = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	G = Fn15315(m, l2, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		*(*int32)(unsafe.Add(b, uint32(l2)+12)) = 0
		goto n
	}
	m.StepsLeft = a
	return 0
o:
	I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	J = Fn15315(m, l3, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		*(*int32)(unsafe.Add(b, uint32(l3)+12)) = 0
		goto p
	}
	m.StepsLeft = a
	return 0
}
func Fn15864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, F, G, e, h, H, c, u, I, v, J, i, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, w, d, x, X, y, j, Y int32
	var f, k, g, l, z, n, A, Z, aa, o, p, B, q, ab, ac, r int32
	var ad, ae, C, D, af, s int32
	t = 1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if E != 0 {
		s = t
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn15926(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		s = t
		goto c
	}
	e = 0
	if l2 != 0 {
		c = l2
		u = 0
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn15286(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h != 0 {
		c = h
		u = h
		goto d
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return s
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn15290(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn15292(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn15292(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn15925(m, l0, l1, v, i, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		d = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	P = Fn15315(m, O, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	S = Fn15315(m, R, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	V = Fn15319(m, U, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = e
		goto b
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = w
	d = w
b:
	if c != 0 {
		goto h
	}
e:
	m.StepsLeft = b - 1
	Fn15289(m, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = d
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = X - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(Y+y<<2)))
	if uint32(j) <= uint32(f) {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = j - f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - g
	l = 1
	z = (k - l) & 15
	if g&l == 0 {
		o = g
		p = z
		goto g
	}
	n = 1
	A = g - n
	if k&15 != n {
		o = A
		p = z - n
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	o = A
	p = 15
g:
	if j == f+l {
		goto f
	}
	B = o
	q = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto k
	}
	r = q - 1
l:
	if r != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	C = 15
n:
	D = B - 2
	if D != 0 {
		B = D
		q = C
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x - 1
	goto e
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	r = 15
	goto l
m:
	C = r - 1
	goto n
}
func Fn15910(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, l, n, e, o, c, p, f, q, r, s int32
	var t, u int32
	if l0 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+44))
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn17008(m, 24, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8418254)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 786690, d, d)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8418254)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 786689, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = q
	r = *(*int32)(unsafe.Add(b, uint32(f)+44))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return c
}
func Fn16045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, j, c, k, g, l, n, o, p, q, r, s, t, u, i int32
	var e, v, h int32
	var w int64
	f = l4
	d = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(b, _consts[141])))
	*(*uint8)(unsafe.Add(b, uint32(c)+24)) = uint8(k)
	w = *(*int64)(unsafe.Add(b, _consts[142]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = w
	if 255 < uint32(f) {
		h = d
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(f)
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(base.B2i32(l2 != 0))
	m.StepsLeft = a - 1
	g = Fn16258(m, l0, 8957657, l5)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		h = d
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn16247(m, l1, g, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn16248(m, l1, c+16, 8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = d
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn16248(m, l1, c+14, 2)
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
	m.StepsLeft = a - 1
	t = Fn16248(m, l1, l3, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	i = 0
e:
	e = i
b:
	m.StepsLeft = a - 1
	Fn16236(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = e
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
d:
	i = -1
	goto e
}
func Fn16048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ai, h, k, aj, ak, al, am, an, ao, ap, b, aq, q, ar, as, l int32
	var i, n, at, r, au, s, t, d, av, e, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, aw, ax, o, j, p, ay, H, az, I int32
	var J, f, aA, g, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var aB, aC, aD, aE, aF, aG, X int32
	var Y, aH, Z, aI, aa, ab, ac, ad, aJ, ae, aK, af, ag, ah int64
	ai = m.G0
	h = ai - 384
	m.G0 = h
	k = h + 320
	m.StepsLeft = c - 1
	aj = Fn16044(m, l0, k, 57, l2, l3)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	X = 0
c:
	m.G0 = h + 384
	m.StepsLeft = c
	return base.B2i32(X == -1)
a:
	m.StepsLeft = c
	return 0
b:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+376)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+320)))
	an = am & 252
	*(*uint8)(unsafe.Add(a, uint32(h)+320)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+375)))
	ap = ao | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+375)) = uint8(ap)
	b = h + 256
	m.StepsLeft = c - 1
	Fn16032(m, b, k, 57)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = 0
	ar = m.G0
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	l = q - as&1
	*(*int32)(unsafe.Add(a, uint32(ar-16)+12)) = l
	i = q
	Y = 0
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = b + i
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	Z = base.I64_extend_i32_u(at&l) + (Y + aH)
	*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(Z)
	r = n + 4
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	aa = 32
	ab = base.I64_extend_i32_u(au&l) + (aI + int64(uint64(Z)>>(uint(aa)%64)))
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(ab)
	ac = int64(uint64(ab) >> (uint(aa) % 64))
	s = i + 8
	if s != 56 {
		i = s
		Y = ac
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = 31
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = t<<(uint(d)%32) | int32(uint32(av)>>(uint(e)%32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u<<(uint(d)%32) | int32(uint32(v)>>(uint(e)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v<<(uint(d)%32) | int32(uint32(t)>>(uint(e)%32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w<<(uint(d)%32) | int32(uint32(u)>>(uint(e)%32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x<<(uint(d)%32) | int32(uint32(w)>>(uint(e)%32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y<<(uint(d)%32) | int32(uint32(x)>>(uint(e)%32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z<<(uint(d)%32) | int32(uint32(y)>>(uint(e)%32))
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A<<(uint(d)%32) | int32(uint32(z)>>(uint(e)%32))
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B<<(uint(d)%32) | int32(uint32(A)>>(uint(e)%32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C<<(uint(d)%32) | int32(uint32(B)>>(uint(e)%32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D<<(uint(d)%32) | int32(uint32(C)>>(uint(e)%32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E<<(uint(d)%32) | int32(uint32(D)>>(uint(e)%32))
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_wrap_i64(ac)<<(uint(d)%32) | int32(uint32(F)>>(uint(e)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F<<(uint(d)%32) | int32(uint32(E)>>(uint(e)%32))
	G = 0
	aw = m.G0
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	o = G - ax&1
	*(*int32)(unsafe.Add(a, uint32(aw-16)+12)) = o
	j = G
	ad = 0
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = b + j
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	ae = base.I64_extend_i32_u(ay&o) + (ad + aJ)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(ae)
	H = p + 4
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	af = 32
	ag = base.I64_extend_i32_u(az&o) + (aK + int64(uint64(ae)>>(uint(af)%64)))
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(ag)
	ah = int64(uint64(ag) >> (uint(af) % 64))
	I = j + 8
	if I != 56 {
		j = I
		ad = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = 31
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = J<<(uint(f)%32) | int32(uint32(aA)>>(uint(g)%32))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K<<(uint(f)%32) | int32(uint32(L)>>(uint(g)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L<<(uint(f)%32) | int32(uint32(J)>>(uint(g)%32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N<<(uint(f)%32) | int32(uint32(K)>>(uint(g)%32))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O<<(uint(f)%32) | int32(uint32(N)>>(uint(g)%32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P<<(uint(f)%32) | int32(uint32(O)>>(uint(g)%32))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q<<(uint(f)%32) | int32(uint32(P)>>(uint(g)%32))
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R<<(uint(f)%32) | int32(uint32(Q)>>(uint(g)%32))
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S<<(uint(f)%32) | int32(uint32(R)>>(uint(g)%32))
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T<<(uint(f)%32) | int32(uint32(S)>>(uint(g)%32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U<<(uint(f)%32) | int32(uint32(T)>>(uint(g)%32))
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V<<(uint(f)%32) | int32(uint32(U)>>(uint(g)%32))
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_wrap_i64(ah)<<(uint(f)%32) | int32(uint32(W)>>(uint(g)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W<<(uint(f)%32) | int32(uint32(V)>>(uint(g)%32))
	aB = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = c - 1
	Fn16035(m, h, aB, b)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn16037(m, l1, h)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn16031(m, b)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn16038(m, h)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn17014(m, k, 57)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	X = -1
	goto c
}
func Fn16076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, d, k, c, l, n, o, f, p, g, q, r, s, t int32
	var u, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	switch l2 - 1034 {
	case 0:
		goto d
	case 1:
		d = 1
		goto b
	default:
	}
	if l2 != 1087 {
		goto e
	}
d:
	if l2 != 1034 {
		goto f
	}
	e = 0
g:
	d = e
b:
	k = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	c = Fn16049(m, j, d, 0, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	g = 1
	m.StepsLeft = a - 1
	q = Fn16054(m, c, l0, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto i
	}
c:
	m.StepsLeft = a - 1
	Fn16050(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
j:
	m.StepsLeft = a
	return h
e:
	d = 3
	goto b
f:
	e = 2
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8621595)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 5, 524304, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	s = Fn16635(m, i, l2, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		h = g
		goto j
	}
	goto c
	goto c
}
func Fn16100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, d, j, k, l, e, n, o, p, q, f, r, s, c, t int32
	var u, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+72))
	m.StepsLeft = a - 1
	d = Fn16637(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 64
	g = 1
e:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8949997)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 116, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(o) <= 63 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+68))
	c = 0
	m.StepsLeft = a - 1
	t = Fn15997(m, l1, l3, l4, d+9, s, c, c, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		g = 0
		goto e
	}
	goto d
f:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8949997)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 100, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn16102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, c, j, k, l, e, n, o, p, q, f, r, s, t, d int32
	var u, v, w, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(b, uint32(h)+72))
	m.StepsLeft = a - 1
	c = Fn16637(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 114
	g = 1
e:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8953006)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 116, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	o = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(o) <= 113 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(c)+68))
	d = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	v = Fn16046(m, s, l1, l3, l4, c+9, t, d, d, d, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		g = 0
		goto e
	}
	goto d
f:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8953006)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16185(m, 16, 100, f, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn16283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, g, k, l, h, n, i, j, o, p, q, r, e int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	f = *(*int32)(unsafe.Add(b, uint32(d)+496))
	if base.B2i32(f == c)|base.B2i32(uint32(l3) < 16)|(base.B2i32(l2 == c)|base.B2i32(l1 == c)) != 0 {
		e = c
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+500))
	if g == 0 {
		e = c
		goto b
	}
	if 16777217 <= uint32(l3) {
		goto d
	}
	i = l0 + 32
	j = *(*int32)(unsafe.Add(b, uint32(d)+512))
	if j != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	q = Fn17255(m, d+496, i, l2, l1, l3, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		e = c
		goto b
	}
c:
	e = 1
b:
	m.StepsLeft = a
	return e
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
	Fn16184(m, 9104388, 0, 8557178)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 191, h, h)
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
	m.StepsLeft = a - 1
	m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, l1, l3, f, g, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16294(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(e)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(r)
	return
}
func Fn16378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, o, e, p, f, q, j, r, g, s, k, t, l, u int32
	var n, v, w, x, y, d int32
	c = 0
	if l3 == c {
		f = c
		goto c
	}
	h = 58
	m.StepsLeft = a - 1
	i = Fn26279(m, l3, h)
	b = m.M
	a = m.StepsLeft
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if o == h {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
	f = e - l3
c:
	q = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	j = Fn16820(m, q)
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
	m.StepsLeft = a - 1
	g = Fn16824(m, j, l3, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.B2i32(g == 0)|base.B2i32(8388607 < uint32(g)) != 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l5)+4))
	if uint32(k-256) < 4294967041 {
		d = c
		goto b
	}
	if l0 == 0 {
		goto g
	}
	n = l0
h:
	v = *(*int32)(unsafe.Add(b, uint32(l5)+32))
	w = *(*int32)(unsafe.Add(b, uint32(l5)+36))
	m.StepsLeft = a - 1
	x = Fn17409(m, n, l2, k+g<<8, l4, l1, v, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
b:
	m.StepsLeft = a
	return d
d:
	e = i
	goto e
f:
	m.StepsLeft = a - 1
	p = Fn26287(m, l3)
	b = m.M
	a = m.StepsLeft
	f = p
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	t = *(*int32)(unsafe.Add(b, uint32(l5)))
	m.StepsLeft = a - 1
	l = Fn16799(m, t, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l == 0 {
		d = c
		goto b
	}
	n = l
	goto h
}
func Fn16661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, l, d, n, e, o, p, q, f, r, s, g, h, t, u int32
	var v, w, i, x, j int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn16662(m, l0, 2, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == -1 {
		goto d
	}
	j = e
e:
	m.StepsLeft = a
	return j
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
	Fn16184(m, 9104388, 0, 8792042)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 154, d, d)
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
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	f = *(*int32)(unsafe.Add(b, uint32(q)+120))
	if f != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+120))
	if h == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return t
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8792042)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16185(m, 6, 150, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = -2
	goto e
f:
	m.StepsLeft = a - 1
	r = m.T0[f].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return r
}
func Fn16840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, k, d, l, e, h, n, o, p, i, q, r, s, f, t int32
	var u, j, v int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g != 0 {
		d = g
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn17706(m, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
	if c != 0 {
		d = c
		goto c
	}
	f = 524303
d:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8829349)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16185(m, 15, f, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 1
c:
	if d == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	e = l
g:
	if l1 < e {
		goto b
	}
	h = l1 - e + 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	o = Fn17714(m, n, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	f = 524303
	goto d
a:
	m.StepsLeft = a
	return 0
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	r = Fn17720(m, q, l1, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == l2 {
		goto e
	}
	f = 524550
	goto d
f:
	e = -1
	goto g
i:
	i = h - 1
	if i != 0 {
		h = i
		goto h
	}
	goto b
	goto b
}
func Fn16870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dk, o, b, ax, c, p, ay, az, d, aA, dl, aB, aC, aD, aE, q int32
	var aF, aG, r, dm, aH, aI, s, aJ, aK, t, aL, aM, u, aN, aO, v int32
	var aP, aQ, aR, w, aS, aT, e, aU, dn, aV, aW, aX, x, aY, aZ, y int32
	var do, a0, a1, z, a2, a3, A, a4, a5, B, a6, a7, C, a8, a9, ba int32
	var D, bb, bc, f, bd, dp, be, bf, bg, E, bh, bi, F, dq, bj, bk int32
	var G, bl, bm, H, bn, bo, I, bp, bq, J, br, bs, bt, K, bu, bv int32
	var g, bw, dr, bx, by, bz, L, bA, bB, N, ds, bC, bD, O, bE, bF int32
	var P, bG, bH, Q, bI, bJ, R, bK, bL, bM, S, bN, bO, h, bP, dt int32
	var bQ, bR, bS, T, bT, bU, U, du, bV, bW, V, bX, bY, W, bZ, b0 int32
	var X, b1, b2, Y, b3, b4, b5, Z, b6, b7, i, b8, dv, b9, ca, cb int32
	var aa, cc, cd, ab, dw, ce, cf, ac, cg, ch, ad, ci, cj, ae, ck, cl int32
	var af, cm, cn, co, ag, cp, cq, j, cr, dx, cs, ct, cu, ah, cv, cw int32
	var ai, dy, cx, cy, aj, cz, cA, ak, cB, cC, al, cD, cE, am, cF, cG int32
	var cH, an, cI, cJ, k, cK, dz, cL, cM, cN, ao, cO, cP, ap, dA, cQ int32
	var cR, aq, cS, cT, ar, cU, cV, as, cW, cX, at, cY, cZ, c0, au, c1 int32
	var c2, l, c3, c4, c5, av, c6, c7, c8, dB, dC, c9, da, aw, db, dc int32
	var dd, de, df, dg, n, dh, di, dj int32
	dk = m.G0
	o = 16
	b = dk - o
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 16711935
	p = 8
	ay = 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_rotr(ax&c, p) | base.I32_rotr(ax, ay)&c
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_rotr(az&c, p) | base.I32_rotr(az, ay)&c
	d = b + p
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = int32(uint32(aD) >> (uint(o) % 32))
	q = aC * aE
	if q != 0 {
		aF = 16
		aG = q&65535 - int32(uint32(q)>>(uint(aF)%32))
		r = aG - int32(uint32(aG)>>(uint(aF)%32))
	} else {
		r = 1 - (aE + aC)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aH = dm + int32(uint32(aA)>>(uint(o)%32))
	aI = (r ^ aH) & 65535
	s = aB * aI
	if s != 0 {
		aJ = 16
		aK = s&65535 - int32(uint32(s)>>(uint(aJ)%32))
		t = aK - int32(uint32(aK)>>(uint(aJ)%32))
	} else {
		t = 1 - (aI + aB)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aM = aA & 65535
	u = aL * aM
	if u != 0 {
		aN = 16
		aO = u&65535 - int32(uint32(u)>>(uint(aN)%32))
		v = aO - int32(uint32(aO)>>(uint(aN)%32))
	} else {
		v = 1 - (aL + aM)
	}
	aP = aD + dl
	aQ = (t + (v ^ aP)) & 65535
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	w = aQ * aR
	if w != 0 {
		aS = 16
		aT = w&65535 - int32(uint32(w)>>(uint(aS)%32))
		e = aT - int32(uint32(aT)>>(uint(aS)%32))
	} else {
		e = 1 - (aR + aQ)
	}
	aU = e + t
	dn = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	aW = (e ^ r) & 65535
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = aW * aX
	if x != 0 {
		aY = 16
		aZ = x&65535 - int32(uint32(x)>>(uint(aY)%32))
		y = aZ - int32(uint32(aZ)>>(uint(aY)%32))
	} else {
		y = 1 - (aX + aW)
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	a0 = do + (aP ^ aU)
	a1 = (y ^ a0) & 65535
	z = aV * a1
	if z != 0 {
		a2 = 16
		a3 = z&65535 - int32(uint32(z)>>(uint(a2)%32))
		A = a3 - int32(uint32(a3)>>(uint(a2)%32))
	} else {
		A = 1 - (a1 + aV)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	a5 = (v ^ aU) & 65535
	B = a4 * a5
	if B != 0 {
		a6 = 16
		a7 = B&65535 - int32(uint32(B)>>(uint(a6)%32))
		C = a7 - int32(uint32(a7)>>(uint(a6)%32))
	} else {
		C = 1 - (a4 + a5)
	}
	a8 = dn + (e ^ aH)
	a9 = (A + (C ^ a8)) & 65535
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	D = a9 * ba
	if D != 0 {
		bb = 16
		bc = D&65535 - int32(uint32(D)>>(uint(bb)%32))
		f = bc - int32(uint32(bc)>>(uint(bb)%32))
	} else {
		f = 1 - (ba + a9)
	}
	bd = f + A
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	be = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	bf = (f ^ y) & 65535
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	E = bf * bg
	if E != 0 {
		bh = 16
		bi = E&65535 - int32(uint32(E)>>(uint(bh)%32))
		F = bi - int32(uint32(bi)>>(uint(bh)%32))
	} else {
		F = 1 - (bg + bf)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	bj = dq + (a8 ^ bd)
	bk = (F ^ bj) & 65535
	G = be * bk
	if G != 0 {
		bl = 16
		bm = G&65535 - int32(uint32(G)>>(uint(bl)%32))
		H = bm - int32(uint32(bm)>>(uint(bl)%32))
	} else {
		H = 1 - (bk + be)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	bo = (C ^ bd) & 65535
	I = bn * bo
	if I != 0 {
		bp = 16
		bq = I&65535 - int32(uint32(I)>>(uint(bp)%32))
		J = bq - int32(uint32(bq)>>(uint(bp)%32))
	} else {
		J = 1 - (bn + bo)
	}
	br = dp + (f ^ a0)
	bs = (H + (J ^ br)) & 65535
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	K = bs * bt
	if K != 0 {
		bu = 16
		bv = K&65535 - int32(uint32(K)>>(uint(bu)%32))
		g = bv - int32(uint32(bv)>>(uint(bu)%32))
	} else {
		g = 1 - (bt + bs)
	}
	bw = g + H
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	by = (g ^ F) & 65535
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	L = by * bz
	if L != 0 {
		bA = 16
		bB = L&65535 - int32(uint32(L)>>(uint(bA)%32))
		N = bB - int32(uint32(bB)>>(uint(bA)%32))
	} else {
		N = 1 - (bz + by)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	bC = ds + (br ^ bw)
	bD = (N ^ bC) & 65535
	O = bx * bD
	if O != 0 {
		bE = 16
		bF = O&65535 - int32(uint32(O)>>(uint(bE)%32))
		P = bF - int32(uint32(bF)>>(uint(bE)%32))
	} else {
		P = 1 - (bD + bx)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	bH = (J ^ bw) & 65535
	Q = bG * bH
	if Q != 0 {
		bI = 16
		bJ = Q&65535 - int32(uint32(Q)>>(uint(bI)%32))
		R = bJ - int32(uint32(bJ)>>(uint(bI)%32))
	} else {
		R = 1 - (bG + bH)
	}
	bK = dr + (g ^ bj)
	bL = (P + (R ^ bK)) & 65535
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	S = bL * bM
	if S != 0 {
		bN = 16
		bO = S&65535 - int32(uint32(S)>>(uint(bN)%32))
		h = bO - int32(uint32(bO)>>(uint(bN)%32))
	} else {
		h = 1 - (bM + bL)
	}
	bP = h + P
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	bR = (h ^ N) & 65535
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	T = bR * bS
	if T != 0 {
		bT = 16
		bU = T&65535 - int32(uint32(T)>>(uint(bT)%32))
		U = bU - int32(uint32(bU)>>(uint(bT)%32))
	} else {
		U = 1 - (bS + bR)
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	bV = du + (bK ^ bP)
	bW = (U ^ bV) & 65535
	V = bQ * bW
	if V != 0 {
		bX = 16
		bY = V&65535 - int32(uint32(V)>>(uint(bX)%32))
		W = bY - int32(uint32(bY)>>(uint(bX)%32))
	} else {
		W = 1 - (bW + bQ)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	b0 = (R ^ bP) & 65535
	X = bZ * b0
	if X != 0 {
		b1 = 16
		b2 = X&65535 - int32(uint32(X)>>(uint(b1)%32))
		Y = b2 - int32(uint32(b2)>>(uint(b1)%32))
	} else {
		Y = 1 - (bZ + b0)
	}
	b3 = dt + (h ^ bC)
	b4 = (W + (Y ^ b3)) & 65535
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	Z = b4 * b5
	if Z != 0 {
		b6 = 16
		b7 = Z&65535 - int32(uint32(Z)>>(uint(b6)%32))
		i = b7 - int32(uint32(b7)>>(uint(b6)%32))
	} else {
		i = 1 - (b5 + b4)
	}
	b8 = i + W
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	ca = (i ^ U) & 65535
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	aa = ca * cb
	if aa != 0 {
		cc = 16
		cd = aa&65535 - int32(uint32(aa)>>(uint(cc)%32))
		ab = cd - int32(uint32(cd)>>(uint(cc)%32))
	} else {
		ab = 1 - (cb + ca)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+128))
	ce = dw + (b3 ^ b8)
	cf = (ab ^ ce) & 65535
	ac = b9 * cf
	if ac != 0 {
		cg = 16
		ch = ac&65535 - int32(uint32(ac)>>(uint(cg)%32))
		ad = ch - int32(uint32(ch)>>(uint(cg)%32))
	} else {
		ad = 1 - (cf + b9)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	cj = (Y ^ b8) & 65535
	ae = ci * cj
	if ae != 0 {
		ck = 16
		cl = ae&65535 - int32(uint32(ae)>>(uint(ck)%32))
		af = cl - int32(uint32(cl)>>(uint(ck)%32))
	} else {
		af = 1 - (ci + cj)
	}
	cm = dv + (i ^ bV)
	cn = (ad + (af ^ cm)) & 65535
	co = *(*int32)(unsafe.Add(a, uint32(l2)+140))
	ag = cn * co
	if ag != 0 {
		cp = 16
		cq = ag&65535 - int32(uint32(ag)>>(uint(cp)%32))
		j = cq - int32(uint32(cq)>>(uint(cp)%32))
	} else {
		j = 1 - (co + cn)
	}
	cr = j + ad
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+160))
	ct = (j ^ ab) & 65535
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	ah = ct * cu
	if ah != 0 {
		cv = 16
		cw = ah&65535 - int32(uint32(ah)>>(uint(cv)%32))
		ai = cw - int32(uint32(cw)>>(uint(cv)%32))
	} else {
		ai = 1 - (cu + ct)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	cx = dy + (cm ^ cr)
	cy = (ai ^ cx) & 65535
	aj = cs * cy
	if aj != 0 {
		cz = 16
		cA = aj&65535 - int32(uint32(aj)>>(uint(cz)%32))
		ak = cA - int32(uint32(cA)>>(uint(cz)%32))
	} else {
		ak = 1 - (cy + cs)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+156))
	cC = (af ^ cr) & 65535
	al = cB * cC
	if al != 0 {
		cD = 16
		cE = al&65535 - int32(uint32(al)>>(uint(cD)%32))
		am = cE - int32(uint32(cE)>>(uint(cD)%32))
	} else {
		am = 1 - (cB + cC)
	}
	cF = dx + (j ^ ce)
	cG = (ak + (am ^ cF)) & 65535
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	an = cG * cH
	if an != 0 {
		cI = 16
		cJ = an&65535 - int32(uint32(an)>>(uint(cI)%32))
		k = cJ - int32(uint32(cJ)>>(uint(cI)%32))
	} else {
		k = 1 - (cH + cG)
	}
	cK = k + ak
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+172))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	cM = (k ^ ai) & 65535
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+168))
	ao = cM * cN
	if ao != 0 {
		cO = 16
		cP = ao&65535 - int32(uint32(ao)>>(uint(cO)%32))
		ap = cP - int32(uint32(cP)>>(uint(cO)%32))
	} else {
		ap = 1 - (cN + cM)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	cQ = dA + (cF ^ cK)
	cR = (ap ^ cQ) & 65535
	aq = cL * cR
	if aq != 0 {
		cS = 16
		cT = aq&65535 - int32(uint32(aq)>>(uint(cS)%32))
		ar = cT - int32(uint32(cT)>>(uint(cS)%32))
	} else {
		ar = 1 - (cR + cL)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	cV = (am ^ cK) & 65535
	as = cU * cV
	if as != 0 {
		cW = 16
		cX = as&65535 - int32(uint32(as)>>(uint(cW)%32))
		at = cX - int32(uint32(cX)>>(uint(cW)%32))
	} else {
		at = 1 - (cU + cV)
	}
	cY = dz + (k ^ cx)
	cZ = (ar + (at ^ cY)) & 65535
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+188))
	au = cZ * c0
	if au != 0 {
		c1 = 16
		c2 = au&65535 - int32(uint32(au)>>(uint(c1)%32))
		l = c2 - int32(uint32(c2)>>(uint(c1)%32))
	} else {
		l = 1 - (c0 + cZ)
	}
	c3 = l + ar
	c4 = (l ^ ap) & 65535
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+192))
	av = c4 * c5
	if av != 0 {
		c6 = 16
		c7 = av&65535 - int32(uint32(av)>>(uint(c6)%32))
		c8 = c7 - int32(uint32(c7)>>(uint(c6)%32))
	} else {
		c8 = 1 - (c5 + c4)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+196))
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+204))
	da = (at ^ c3) & 65535
	aw = c9 * da
	if aw != 0 {
		db = 16
		dc = aw&65535 - int32(uint32(aw)>>(uint(db)%32))
		dd = dc - int32(uint32(dc)>>(uint(db)%32))
	} else {
		dd = 1 - (da + c9)
	}
	de = 65535
	df = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dd&de | (dB+(l^cQ))<<(uint(df)%32)
	*(*int32)(unsafe.Add(a, uint32(d))) = (dC+(c3^cY))&de | c8<<(uint(df)%32)
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = 16711935
	dh = 8
	di = 24
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(dg&n, dh) | base.I32_rotr(dg, di)&n
	dj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(dj&n, dh) | base.I32_rotr(dj, di)&n
	m.G0 = b + 16
	return
}
func Fn16984(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, h, i, d, b, o, j, p, q, k, e, l, n int32
	_ = p
	f = *(*int32)(unsafe.Add(a, _consts[147]))
	if f == 0 {
		goto b
	}
	h = f
c:
	i = *(*int32)(unsafe.Add(a, _consts[148]))
	if i == 32 {
		goto d
	}
	k = h
	e = i
e:
	*(*int32)(unsafe.Add(a, _consts[148])) = e + 1
	l = k + e<<2
	*(*int32)(unsafe.Add(a, uint32(l+132))) = 9840
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 17052
	n = 0
f:
	*(*int32)(unsafe.Add(a, _consts[149])) = base.B2i32(n == 0)
	m.StepsLeft = c
	return
b:
	g = 75681500
	*(*int32)(unsafe.Add(a, _consts[147])) = g
	h = g
	goto c
d:
	d = base.I32_wrap_i64(base.I64_extend_i32_u(int32(260)) * base.I64_extend_i32_u(int32(1)))
	m.StepsLeft = c - 1
	b = Fn26300(m, d)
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
	if b == 0 {
		n = -1
		goto f
	}
	p = 75681492
	q = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, _consts[147])) = b
	k = b
	e = 0
	goto e
}
func Fn17002(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, k, l, n, f, o, g, h, p, q, r, s, i, t int32
	var u, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn17008(m, 8, 9104388, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[150])) = e
	if e == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn17706(m, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[150]))
	*(*int32)(unsafe.Add(b, uint32(n))) = k
	m.StepsLeft = a - 1
	f = Fn17184(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[150]))
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = f
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto d
	}
c:
	m.StepsLeft = a - 1
	Fn15248(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[150]))
	r = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	Fn17186(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	t = *(*int32)(unsafe.Add(b, _consts[150]))
	m.StepsLeft = a - 1
	Fn17011(m, t, 9104388, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[150])) = 0
	c = i
b:
	*(*int32)(unsafe.Add(b, _consts[151])) = c
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	if f != 0 {
		c = 1
		goto b
	}
	goto c
	goto c
}
func Fn17009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, h, e, l, n, o, i, p, f, q, j, r, c, k int32
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	d = l0 - -64
	h = *(*int32)(unsafe.Add(b, _consts[152]))
	if h != 9844 {
		goto c
	}
	if d == 0 {
		c = g
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[153])))
	if n == 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	i = Fn26300(m, d)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		c = i
		goto a
	}
f:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16185(m, 15, 786688, j, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = f
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c != 0 {
		goto g
	}
	k = 0
h:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	e = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d == 0 {
		c = e
		goto a
	}
	if e == 0 {
		goto f
	}
	c = e
	goto a
b:
	m.StepsLeft = a
	return 0
d:
	o = 1
	*(*uint8)(unsafe.Add(b, _consts[153])) = uint8(o)
	goto e
g:
	k = (c + 63) & -64
	goto h
}
func Fn17055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p int32
	m.StepsLeft = a - 1
	c = Fn17008(m, 40, 9104388, 0)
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
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8618490)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 15, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c+32))) = p
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 4
	d = 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = d + g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	i = Fn17714(m, h, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 < i {
		goto d
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, c, i, d, j, k, l, e, n, o, p, q int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l3 != f {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l2
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(j) < uint32(l2) {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	if l3 != 4 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(o) <= uint32(l2) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(p+l2))) = uint8(q)
b:
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8636331)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn16185(m, 15, 129, c, c)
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
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8636331)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 15, 116, e, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, d, l1, l2)
	goto f
}
func Fn17162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, f, g, s, t, u, v, d, h, w, e, x int32
	var y, z, i, j, k, A, B, l, C, D, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	c = Fn17470(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+92))
	if base.B2i32(r != 0) == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if g != 0 {
		goto d
	}
	d = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if h == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = 0
	m.StepsLeft = b - 1
	x = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, w, l1, l2, l3, l4, e, e, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = x
	j = z
g:
	k = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if k != 0 {
		goto h
	}
c:
	l = i
i:
	n = l
j:
	m.StepsLeft = b
	return n
b:
	m.StepsLeft = b - 1
	C = Fn17453(m, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		n = C
		goto j
	}
a:
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	t = m.T0[g].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		l = 0
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	d = v
	goto e
f:
	i = 0
	j = d
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17169(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, t, u, v, k, w, x, y, l, z, g, c, h, i, A int32
	var B, C, f, D, e, n, j, E, o, p, F, q, G, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	d = Fn16799(m, s, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+16))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y == 1 {
		goto f
	}
g:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8699307)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16185(m, 15, 786691, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if l == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(l)))
	g = z
i:
	if g <= 0 {
		goto b
	}
	c = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+8))
	i = 0
	if base.B2i32(h == i)|base.B2i32(c < i) != 0 {
		f = i
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(h)))
	if A <= c {
		f = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+c<<2)))
	f = C
c:
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	if l0 == D {
		goto k
	}
	r = c + 1
	if g != r {
		c = r
		goto j
	}
b:
	goto g
h:
	g = -1
	goto i
k:
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	n = 0
	if base.B2i32(e == n)|base.B2i32(c < n) != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if j <= c {
		goto d
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+4))
	o = E + c<<2
	if j-1 != c {
		goto l
	}
	q = c
m:
	*(*int32)(unsafe.Add(b, uint32(e))) = q
d:
	m.StepsLeft = a - 1
	Fn17011(m, f, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
l:
	p = (j + (c ^ -1)) << 2
	if p != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	q = F - 1
	goto m
n:
	base.MemoryCopy(m, o, o+4, p)
	goto o
}
func Fn17256(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, k, c, l, n, o, h, d, p, e, q, i, j int32
	f = 0
	*(*int32)(unsafe.Add(a, _consts[154])) = f
	m.StepsLeft = b - 1
	g = Fn17184(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = g
	if g != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	h = o
	d = f
c:
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn17186(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[155])) = e
	q = *(*int32)(unsafe.Add(a, _consts[154]))
	i = base.B2i32(q != e)
	j = e
e:
	*(*int32)(unsafe.Add(a, _consts[156])) = base.B2i32(j != 0) & i
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	c = Fn16778(m, 9916, 9917)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[154])) = c
	n = *(*int32)(unsafe.Add(a, _consts[155]))
	h = c
	d = n
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9921
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9920
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 9918
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9919
	goto g
d:
	i = 1
	j = d
	goto e
}
func Fn17447(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, k, l, n, o, h, d, i, j, p, q, r, s int32
	var t, u int32
	if l0 == 0 {
		goto b
	}
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e - f
	if f < e {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+28))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	if d == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+16))
	j = 1
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = i - j
	if j < i {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn17011(m, p, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn17133(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17011(m, d, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto d
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn17451(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, n, o, p, q, h, r, s, t, u, v, i int32
	var w, x, y, j, k int32
	var l int64
	d = m.G0
	c = d + -64
	m.G0 = c
	e = d + -48
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + -52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8687708
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if g != 0 {
		goto b
	}
	h = f
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)+80))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, d+-48)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if i != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		goto f
	}
	j = 2
g:
	k = j
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return k
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	o = m.T0[g].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		k = 2
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = q
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	j = y
	goto g
}
func Fn17461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, f, g, o, p, q, r, h, s, i, d, t, j, u, v int32
	var k, w, l, x, y, e int32
	m.StepsLeft = a - 1
	c = Fn17457(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(c == 58621248) == f {
		goto c
	}
	i = 0
	m.StepsLeft = a - 1
	d = Fn16799(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if j != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn17462(m, l0, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		e = i
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	x = Fn17449(m, k, l1, l2, l3, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto e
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
	Fn16184(m, 9104388, 0, 8414174)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16185(m, 36, 101, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a - 1
	o = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
d:
	m.StepsLeft = a - 1
	u = Fn17147(m, j, 1, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
}
func Fn17466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, f, g, o, p, q, r, h, s, i, d, t, j, u, v int32
	var k, w, l, x, y, e int32
	m.StepsLeft = a - 1
	c = Fn17457(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	if base.B2i32(c == f)|base.B2i32(c == 58621248) == f {
		goto c
	}
	i = 0
	m.StepsLeft = a - 1
	d = Fn16799(m, l0, 5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if j != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn17467(m, l0, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		e = i
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	x = Fn17449(m, k, l1, l2, l3, l, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
c:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g != 0 {
		goto e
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
	Fn16184(m, 9104388, 0, 8414193)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16185(m, 36, 101, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a - 1
	o = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return o
d:
	m.StepsLeft = a - 1
	u = Fn17147(m, j, 0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
}
func Fn17476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, i, d, f, g, e, k, l, n, o, h, p int32
	m.StepsLeft = a - 1
	c = Fn17008(m, 36, 9104388, 0)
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
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	i = 12288
	if uint32(i) <= uint32(l3) {
		goto d
	}
	d = l3
e:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	if l1 != 0 {
		goto f
	}
	f = 48
g:
	if uint32(f) < uint32(l2) {
		goto h
	}
	g = f
i:
	if uint32(g) < uint32(d) {
		goto j
	}
	e = d
k:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = e
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	n = Fn17008(m, e, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = n
m:
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn17011(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	d = i
	goto e
f:
	f = 16
	goto g
h:
	g = l2
	goto i
j:
	e = g
	goto k
l:
	m.StepsLeft = a - 1
	k = Fn17016(m, e, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = k
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	m.StepsLeft = a
	return c
}
func Fn17483(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, X, y, aU, z, Y, A, B, aV, Z, aW, aa, j, c, aX int32
	var o, p, ab, C, aY, D, ac, E, F, aZ, ad, a0, ae, k, d, a1 int32
	var a2, a3, af, ag, ah, G, ai, aj, ak, H, al, I, am, J, an, ao int32
	var f, h, q, ap, aq, ar, K, as, at, L, r, au, N, s, t, O int32
	var av, aw, ax, ay, a4, a5, a6, az, a7, a8, a9, ba, aA, aB, aC, P int32
	var aD, aE, aF, Q, aG, R, aH, S, aI, aJ, g, i, u, aK, aL, aM int32
	var T, aN, aO, U, v, aP, V, w, x, W, aQ, aR, aS, aT, l int32
	e = 0
	n = 8912396
	m.StepsLeft = b - 1
	Fn26108(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn26279(m, n, 61)
	a = m.M
	b = m.StepsLeft
	if n == X {
		goto j
	}
	y = X - n
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[157]))))
	if aU != 0 {
		j = e
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[158]))
	if z == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y == 0 {
		j = e
		goto d
	}
	A = Y
	B = z + 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aV = Fn26289(m, n, A, y)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa != 0 {
		A = aa
		B = B + 4
		goto k
	}
	j = e
d:
	c = j
n:
	if c != 0 {
		goto o
	}
p:
	o = 8910588
	p = 0
	m.StepsLeft = b - 1
	Fn26108(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ab = Fn26279(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == ab {
		goto q
	}
	C = ab - o
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[159]))))
	if aY != 0 {
		k = p
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[158]))
	if D == 0 {
		k = p
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac == 0 {
		k = p
		goto e
	}
	E = ac
	F = D + 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aZ = Fn26289(m, o, E, C)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if ae != 0 {
		E = ae
		F = F + 4
		goto r
	}
	k = p
e:
	d = k
u:
	if d == 0 {
		l = e
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 0 {
		l = e
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn26287(m, d)
	a = m.M
	b = m.StepsLeft
	if 4096 <= uint32(a2+6) {
		l = e
		goto a
	}
	if (d^l0)&3 != 0 {
		goto v
	}
	if d&3 == 0 {
		f = d
		h = l0
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	if af == 0 {
		goto b
	}
	ag = 1
	ah = l0 + ag
	G = d + ag
	if G&3 == 0 {
		goto w
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto b
	}
	aj = 2
	ak = l0 + aj
	H = d + aj
	if H&3 == 0 {
		goto x
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
	if al == 0 {
		goto b
	}
	I = 3
	am = l0 + I
	J = d + I
	if J&I == 0 {
		goto y
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto b
	}
	ao = 4
	f = d + ao
	h = l0 + ao
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = -2139062144
	if (16843008-q|q)&ap != ap {
		N = f
		s = q
		t = h
		goto h
	}
	aq = f
	ar = q
	K = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	as = 4
	at = K + as
	L = aq + as
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	au = -2139062144
	if (16843008-r|r)&au == au {
		aq = L
		ar = r
		K = at
		goto z
	}
	N = L
	s = r
	t = at
h:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(s)
	if s&255 == 0 {
		goto b
	}
	O = N + 1
	av = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 1
	ax = av + aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	if ay != 0 {
		O = O + aw
		av = ax
		goto A
	}
b:
	m.StepsLeft = b - 1
	a4 = Fn26287(m, l0)
	a = m.M
	b = m.StepsLeft
	a5 = 47
	*(*uint16)(unsafe.Add(a, uint32(a4+l0))) = uint16(a5)
	m.StepsLeft = b - 1
	a6 = Fn26287(m, l0)
	a = m.M
	b = m.StepsLeft
	az = a6 + l0
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, uint32(az))) = a8
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return l
B:
	m.StepsLeft = b - 1
	a9 = Fn26287(m, c)
	a = m.M
	b = m.StepsLeft
	if 4096 <= uint32(a9+1) {
		l = e
		goto a
	}
	if (c^l0)&3 != 0 {
		goto C
	}
	if c&3 == 0 {
		g = c
		i = l0
		goto g
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	if aA == 0 {
		goto c
	}
	aB = 1
	aC = l0 + aB
	P = c + aB
	if P&3 == 0 {
		goto D
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
	if aD == 0 {
		goto c
	}
	aE = 2
	aF = l0 + aE
	Q = c + aE
	if Q&3 == 0 {
		goto E
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aG)
	if aG == 0 {
		goto c
	}
	R = 3
	aH = l0 + R
	S = c + R
	if S&R == 0 {
		goto F
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	if aI == 0 {
		goto c
	}
	aJ = 4
	g = c + aJ
	i = l0 + aJ
g:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = -2139062144
	if (16843008-u|u)&aK != aK {
		V = g
		w = u
		x = i
		goto i
	}
	aL = g
	aM = u
	T = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM
	aN = 4
	aO = T + aN
	U = aL + aN
	v = *(*int32)(unsafe.Add(a, uint32(U)))
	aP = -2139062144
	if (16843008-v|v)&aP == aP {
		aL = U
		aM = v
		T = aO
		goto G
	}
	V = U
	w = v
	x = aO
i:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(w)
	if w&255 == 0 {
		goto c
	}
	W = V + 1
	aQ = x
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	if aT != 0 {
		W = W + aR
		aQ = aS
		goto H
	}
c:
	l = l0
	goto a
j:
	c = 0
	goto n
I:
	j = Z + 1
	goto d
l:
	Z = A + y
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aW == 61 {
		goto I
	}
	goto m
o:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aX != 0 {
		goto B
	}
	goto p
q:
	d = 0
	goto u
J:
	k = ad + 1
	goto e
s:
	ad = E + C
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a0 == 61 {
		goto J
	}
	goto t
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = d
	s = a3
	t = l0
	goto h
w:
	f = G
	h = ah
	goto f
x:
	f = H
	h = ak
	goto f
y:
	f = J
	h = am
	goto f
C:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	V = c
	w = ba
	x = l0
	goto i
D:
	g = P
	i = aC
	goto g
E:
	g = Q
	i = aF
	goto g
F:
	g = S
	i = aH
	goto g
}
func Fn17500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, g, h, l, n, o, p, c, q, r, s, t, u, v int32
	var i, j, w, x, y, z, A, B, f int32
	k = m.G0
	d = k - 16
	m.G0 = d
	e = d + 12
	g = d + 4
	if e != 0 {
		goto c
	}
d:
	if g != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn17532(m, 0, e, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		f = 0
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	s = Fn17545(m, c, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn17564(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = n
	goto d
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = u & -61441
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if i == 6 {
		goto i
	}
	if i != 912 {
		goto j
	}
	j = 4096
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w | j
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	z = Fn16635(m, l0, y, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		f = 1
		goto b
	}
	goto h
i:
	j = 0
	goto k
}
func Fn17583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, l, n, o, p, q, r, s, t, u, v, w, x, y, i int32
	var z, e, c, f, g, A, B, C, d, D, E, F, G, H, I, J int32
	var K, L, j int32
	_, _, _, _, _, _, _, _ = k, o, r, u, x, E, H, K
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if h == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	k = Fn17714(m, l1, h)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	o = Fn17714(m, l1, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	r = Fn17714(m, l2, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	u = Fn17714(m, l2, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	x = Fn17714(m, l3, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if i == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(i)))
	e = z
g:
	if 0 < e {
		goto h
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	e = -1
	goto g
h:
	c = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	g = 0
	if base.B2i32(f == g)|base.B2i32(c < g) != 0 {
		d = g
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	if A <= c {
		d = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(f)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+c<<2)))
	d = C
c:
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	E = Fn17714(m, l1, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	H = Fn17714(m, l2, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	K = Fn17714(m, l3, J)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = c + 1
	if e != j {
		c = j
		goto i
	}
	goto b
	goto b
}
func Fn17595(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, w, f, c, x, n, o, d, y, z, g, h, A, B, C int32
	var e, p, q, i, D, r, E, F, s, t, j, u, v, G int32
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if l == k {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l)))
	f = w
f:
	if f <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn15286(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = l0 + 32
	o = l0 + 36
	d = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = *(*int32)(unsafe.Add(b, uint32(n)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	h = 0
	if base.B2i32(g == h)|base.B2i32(d < h) != 0 {
		e = h
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(g)))
	if A <= d {
		e = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(g)+4))
	C = *(*int32)(unsafe.Add(b, uint32(B+d<<2)))
	e = C
d:
	p = e + 12
	q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if q == 0 {
		goto h
	}
	r = q
i:
	m.StepsLeft = a - 1
	E = Fn15383(m, r, z, y, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		j = c
		goto b
	}
	s = 1
	t = d + s
	if t != f {
		n = p
		o = e
		d = t
		goto g
	}
	u = s
	v = c
j:
	m.StepsLeft = a - 1
	Fn15289(m, v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
b:
	u = 0
	v = j
	goto j
c:
	j = 0
	goto b
e:
	f = -1
	goto f
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	i = Fn17706(m, 9)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = i
	if i == 0 {
		j = c
		goto b
	}
	r = i
	goto i
}
func Fn17639(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, p, q, r, s, t, c int32
	var u, e int32
	d = 0
	if l0 == d {
		e = d
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn16401(m, l0, 8988589)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 58623632
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn16401(m, l0, 8970318)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		c = 58623640
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn16401(m, l0, 8961334)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = 58623648
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn16401(m, l0, 8969271)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = 58623656
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn16401(m, l0, 8980960)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = 58623664
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn16401(m, l0, 8970134)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = 58623672
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn16401(m, l0, 8961074)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = d
		goto c
	}
	c = 58623680
b:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	e = u
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn17946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, n, o, j, k, c, p, g, h, q, r, s, i, e, t int32
	var u, v, f int32
	l = m.G0
	d = l - 32
	m.G0 = d
	m.StepsLeft = a - 1
	n = Fn17947(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		f = -1
		goto b
	}
	if l1 == -1 {
		f = 1
		goto b
	}
	j = l1 - 1
	if 10 <= uint32(j) {
		goto f
	}
	e = j*28 + 58634128
c:
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, e, l0, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	m.G0 = d + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
g:
	if 2147483637 < uint32(c) {
		e = 0
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[162]))
	h = 0
	if base.B2i32(g == h)|base.B2i32(c < h) != 0 {
		i = h
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	if q <= c {
		i = 0
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+c<<2)))
	i = s
d:
	e = i
	goto c
f:
	k = *(*int32)(unsafe.Add(b, _consts[162]))
	if k != 0 {
		goto h
	}
e:
	f = -1
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l1
	m.StepsLeft = a - 1
	c = Fn17711(m, k, d+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= c {
		goto g
	}
	goto e
	goto e
}
func Fn18010(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, aH, V, aI, q, j, W, X, Y, r, Z, aa, s, t int32
	var ab, ac, u, v, ad, w, x, ae, y, z, af, ag, ah, ai, aj, ak int32
	var al, am, aJ, A, an, ao, B, ap, C, D, aq, E, F, ar, G, H int32
	var as, at, I, aK, aL, e, aM, aN, c, d, aO, aP, aQ, J, f, au int32
	var av, K, L, N, aR, aw, aS, O, g, ax, ay, P, Q, R, aT, az int32
	var aU, h, aA, i, aB, aV, aC, aD, k, aE, aF, aG, l, S, T, aW int32
	var U, aX, aY int32
	_, _, _ = aS, aU, aX
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = o - 1
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if aH&4 != 0 {
		goto g
	}
	if o == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(aJ+p<<2)))
	an = 0
	ao = 16
	B = int32(uint32(A) >> (uint(ao) % 32))
	if B != 0 {
		goto i
	}
	ap = an
j:
	if B != 0 {
		goto k
	}
	C = A
l:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto m
	}
	aq = 0
n:
	if D != 0 {
		goto o
	}
	E = C
p:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto q
	}
	ar = 0
r:
	if F != 0 {
		goto s
	}
	G = E
t:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto u
	}
	as = 0
v:
	if H != 0 {
		goto w
	}
	at = G
x:
	I = p<<5 | base.B2i32(A != an) | ap | aq | ar | as + base.B2i32(1 < uint32(at))
b:
	if I <= 127 {
		goto y
	}
	m.StepsLeft = a - 1
	e = Fn15280(m, l0)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aN = Fn26287(m, e)
	b = m.M
	a = m.StepsLeft
	c = aN + 3
	m.StepsLeft = a - 1
	d = Fn17007(m, c, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d == 0 {
		goto A
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aQ == 45 {
		goto B
	}
	O = 8415788
	if 2 <= uint32(c) {
		goto C
	}
	if c == 0 {
		az = O
		goto D
	}
	Q = d
	R = O
c:
	aT = 0
	*(*uint8)(unsafe.Add(b, uint32(Q))) = uint8(aT)
	az = R
D:
	m.StepsLeft = a - 1
	aU = Fn26287(m, az)
	b = m.M
	a = m.StepsLeft
	h = e
E:
	aA = 0
	if c == aA {
		goto F
	}
	i = aA
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = d + i
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if aV == 0 {
		goto H
	}
	aC = i + 1
	if c != aC {
		i = aC
		goto G
	}
	U = h
d:
	m.StepsLeft = a - 1
	aX = Fn26287(m, U)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn17011(m, e, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
g:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 0 < V {
		goto I
	}
	al = n
J:
	if o != 0 {
		goto K
	}
	am = 0
L:
	I = am
	goto b
I:
	aI = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = aI
	j = p
	W = n
	X = V
	Y = n
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto N
	}
	r = -1
O:
	Z = 0
	aa = 16
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	t = int32(uint32(s) >> (uint(aa) % 32))
	if t != 0 {
		goto P
	}
	ab = Z
Q:
	ac = 0
	if t != 0 {
		goto R
	}
	u = s
S:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto T
	}
	ad = ac
U:
	if v != 0 {
		goto V
	}
	w = u
W:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto X
	}
	ae = 0
Y:
	if x != 0 {
		goto Z
	}
	y = w
aa:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto ab
	}
	af = 0
ac:
	if z != 0 {
		goto ad
	}
	ag = y
ae:
	if j != 0 {
		goto af
	}
	ah = ab | base.B2i32(s != ac) | ad | ae | af + base.B2i32(1 < uint32(ag))
ag:
	ai = (r^-1)&32 + W + ah
	aj = 1
	ak = X - aj
	if ak != 0 {
		q = q + 4
		j = j - aj
		W = ai
		X = ak
		Y = r
		goto M
	}
	al = ai
	goto J
N:
	r = Y
	goto O
P:
	ab = aa
	goto Q
R:
	u = t
	goto S
T:
	ad = 8
	goto U
V:
	w = v
	goto W
X:
	ae = 4
	goto Y
Z:
	y = x
	goto aa
ab:
	af = 2
	goto ac
ad:
	ag = z
	goto ae
af:
	ah = Z
	goto ag
K:
	am = al
	goto L
h:
	I = 0
	goto b
i:
	ap = ao
	goto j
k:
	C = B
	goto l
m:
	aq = 8
	goto n
o:
	E = D
	goto p
q:
	ar = 4
	goto r
s:
	G = F
	goto t
u:
	as = 2
	goto v
w:
	at = H
	goto x
y:
	m.StepsLeft = a - 1
	aK = Fn15281(m, l0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		m.StepsLeft = a
		return aK
	}
a:
	m.StepsLeft = a
	return 0
z:
	m.StepsLeft = a
	return 0
A:
	m.StepsLeft = a - 1
	Fn17011(m, e, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
B:
	J = 8415731
	if 2 <= uint32(c) {
		goto ah
	}
	if c == 0 {
		aw = J
		goto ai
	}
	L = d
	N = J
e:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(aR)
	aw = N
ai:
	m.StepsLeft = a - 1
	aS = Fn26287(m, aw)
	b = m.M
	a = m.StepsLeft
	h = e + 1
	goto E
ah:
	f = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = d + f
	av = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[163]))))
	if av == 0 {
		goto ak
	}
	*(*uint8)(unsafe.Add(b, uint32(au))) = uint8(av)
	K = f + 1
	if c-1 != K {
		f = K
		goto aj
	}
	L = d + K
	N = f + 8415732
	goto e
ak:
	L = au
	N = J + f
	goto e
C:
	g = 0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = d + g
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[164]))))
	if ay == 0 {
		goto am
	}
	*(*uint8)(unsafe.Add(b, uint32(ax))) = uint8(ay)
	P = g + 1
	if c-1 != P {
		g = P
		goto al
	}
	Q = d + P
	R = g + 8415789
	goto c
am:
	Q = ax
	R = O + g
	goto c
F:
	U = h
	goto d
H:
	if i == c-1 {
		goto an
	}
	aD = d + i
	k = 0
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = k + aD
	aF = h + k
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	if aG == 0 {
		goto ap
	}
	*(*uint8)(unsafe.Add(b, uint32(aE))) = uint8(aG)
	l = k + 1
	if i^-1+c != l {
		k = l
		goto ao
	}
	S = h + l
	T = l + aD
f:
	aW = 0
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(aW)
	U = S
	goto d
an:
	S = h
	T = aB
	goto f
ap:
	S = aF
	T = aE
	goto f
}
func Fn18052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, r, d, e, f, c, g, s, t, u, h, n, i, v, w, x int32
	var o, y, p, z, A, j, q, k int32
	l = 0
	if l1 == l {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = r
f:
	if d <= 0 {
		k = 1
		goto b
	}
	e = d - 1
	f = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2&2 != 0 {
		goto h
	}
	c = f
i:
	g = 0
	if base.B2i32(l1 == g)|base.B2i32(c < g) != 0 {
		h = g
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s <= c {
		h = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t+c<<2)))
	h = u
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n != 0 {
		p = n
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn17706(m, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	if i != 0 {
		p = i
		goto d
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8417881)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16185(m, 11, 524303, o, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
e:
	d = -1
	goto f
j:
	k = 0
	goto b
h:
	c = e
	goto i
d:
	m.StepsLeft = a - 1
	z = Fn18050(m, p, h, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto k
	}
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	j = 1
	q = e - j
	if q == -1 {
		k = j
		goto b
	}
	e = q
	f = f + j
	goto g
}
func Fn18129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, c, j, k, l, n, o, p, q, f, r, s, t, g, u int32
	var v, h, w, x, y, d int32
	i = m.G0
	e = 16
	c = i - e
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if k&e != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+73)))
	if l&2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 36
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = 0
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	f = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if f != 0 {
		goto e
	}
	g = 0
f:
	if g != 0 {
		goto g
	}
d:
	d = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	s = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, c+12, l2+4, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if v == 8 {
		d = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 23
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, h, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = h
		goto b
	}
	goto d
	goto d
}
func Fn18148(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var s, t, u, B, v, b, f, j, C, k, D, w, E, x, c, F int32
	var g, l, n, G, H, I, o, J, K, y, p, L, N, O, q, P int32
	var e, r, Q, R, S, h, T, z, A, i int32
	s = 0
	if l0 == s {
		m.StepsLeft = d
		return 0
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == t {
		v = -1
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(u)))
		v = B
	}
	if base.B2i32(l1 < t)|base.B2i32(v <= l1) != 0 {
		i = s
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = 0
		if base.B2i32(b == f)|base.B2i32(l1 < f) != 0 {
			c = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			if j <= l1 {
				c = f
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(b)+4))
				k = C + l1<<2
				D = *(*int32)(unsafe.Add(a, uint32(k)))
				if j-1 != l1 {
					w = (j + (l1 ^ -1)) << 2
					if w != 0 {
						base.MemoryCopy(m, k, k+4, w)
					} else {
					}
					E = *(*int32)(unsafe.Add(a, uint32(b)))
					x = E - 1
				} else {
					x = l1
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = x
				c = D
			}
		}
		if b == 0 {
			g = -1
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(b)))
			g = F
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
		if l1 == g {
			i = c
		} else {
			if l1 != 0 {
				l = l1 - 1
				n = 0
				if base.B2i32(b == n)|base.B2i32(l < n) != 0 {
					o = n
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(b)))
					if G <= l {
						o = 0
					} else {
						H = *(*int32)(unsafe.Add(a, uint32(b)+4))
						I = *(*int32)(unsafe.Add(a, uint32(H+l<<2)))
						o = I
					}
				}
				J = *(*int32)(unsafe.Add(a, uint32(o)+8))
				y = J + 1
			} else {
				K = *(*int32)(unsafe.Add(a, uint32(c)+8))
				y = K
			}
			p = 0
			if base.B2i32(b == p)|base.B2i32(l1 < p) != 0 {
				q = p
			} else {
				L = *(*int32)(unsafe.Add(a, uint32(b)))
				if L <= l1 {
					q = 0
				} else {
					N = *(*int32)(unsafe.Add(a, uint32(b)+4))
					O = *(*int32)(unsafe.Add(a, uint32(N+l1<<2)))
					q = O
				}
			}
			P = *(*int32)(unsafe.Add(a, uint32(q)+8))
			if base.B2i32(P <= y)|base.B2i32(g <= l1) != 0 {
				i = c
			} else {
				e = l1
				for {
					d--
					if d < 0 {
						d = base.StepsOut(m, d)
					}
					r = 0
					if base.B2i32(b == r)|base.B2i32(e < r) != 0 {
						h = r
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(b)))
						if Q <= e {
							h = 0
						} else {
							R = *(*int32)(unsafe.Add(a, uint32(b)+4))
							S = *(*int32)(unsafe.Add(a, uint32(R+e<<2)))
							h = S
						}
					}
					T = *(*int32)(unsafe.Add(a, uint32(h)+8))
					z = 1
					*(*int32)(unsafe.Add(a, uint32(h)+8)) = T - z
					A = e + z
					if g != A {
						e = A
						continue
					}
					break
					break
				}
				i = c
			}
		}
	}
	m.StepsLeft = d
	return i
}
func Fn18269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, i, j, f, k, l, n, o, p, q, r, g, s, d int32
	c = 0
	h = m.G0
	e = h - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	if base.B2i32(l1 == c)|base.B2i32(l0 == c) != 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn18266(m, l1, l3, e+12)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+88))
	*(*int32)(unsafe.Add(b, uint32(l1)+88)) = f + 1
	if base.B2i32(0 < f) == 0 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17564(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l1
	n = *(*int32)(unsafe.Add(b, uint32(l1)+92))
	if n&61440 == 0 {
		goto c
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
	Fn16184(m, 9104388, 0, 8454757)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 786691, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = c
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 1
	m.StepsLeft = a - 1
	o = Fn18277(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
	goto b
}
func Fn18619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, j, g, k, t, l, n, h, f, o, u, c, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, d int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var e, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, p, av, q, aw, i int32
	m.StepsLeft = b - 1
	r = Fn18670(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto c
	}
	g = l1
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	t = Fn26280(m, 8403187, k)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto g
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto f
	}
c:
	h = 0
h:
	if h == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f == 0 {
		goto d
	}
	o = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	v = Fn17461(m, u, c, f, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(N)
	if uint32(f) < 16 {
		i = o
		goto b
	}
	d = c + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ad)
	if uint32(f) < 24 {
		i = o
		goto b
	}
	e = c + 16
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(at)
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return 0
g:
	h = g
	goto h
i:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b - 1
	Fn16183(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	Fn16184(m, 9104388, p, 8498899)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn16185(m, 57, 121, q, q)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = p
	goto b
}
func Fn18654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, e, d, q, r, s, h, f, i, t, j, k, g, u, v, l int32
	var w, x, y, z, n, A, o, B, c int32
	p = m.G0
	e = p - 16
	m.G0 = e
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn18655(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto d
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
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn26280(m, 8615489, i)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto f
	}
	j = f + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		f = j
		i = k
		goto e
	}
c:
	g = 0
g:
	if g == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn17075(m, g, e+12)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, n, 8498059)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 103, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = n
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
d:
	c = 0
	goto a
f:
	g = f
	goto g
h:
	l = *(*int32)(unsafe.Add(b, uint32(e)+12))
	w = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if l == w {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = l
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	y = x & 247
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(y)
	c = d
	goto a
}
func Fn19135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, e, l, f, n, o, p, q, d, r, s, g, t int32
	var u, h int32
	m.StepsLeft = a - 1
	c = Fn15080(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = c + 8
	if l1 == 920 {
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn15651(m, l0, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d <= 0 {
		goto e
	}
	h = 16
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	*(*int32)(unsafe.Add(b, uint32(l4))) = h
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8499867)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524301, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	n = Fn15653(m, l0, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto d
e:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8499867)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524301, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn15081(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn19389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, g, n, c, e, o, p, q, r, s, h, t, i, u, f int32
	var v, w, x, y, z, A, d, B, j int32
	_ = z
	if l3 != 0 {
		goto c
	}
	c = 0
	if l4&1 != 0 {
		goto d
	}
	j = c
e:
	m.StepsLeft = a
	return j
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
	Fn16184(m, 9104388, 0, 8745725)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524550, g, g)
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
d:
	m.StepsLeft = a - 1
	e = Fn16629(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn16639(m, e, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = c
		goto b
	}
	if l5 != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	i = t
i:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn18253(m, u, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	x = Fn19052(m, f, e, w, l0+8, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn15222(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = x
b:
	m.StepsLeft = a - 1
	Fn16633(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = d
	goto e
f:
	m.StepsLeft = a - 1
	r = Fn17111(m, l0+8, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto b
	}
	goto g
h:
	i = 0
	goto i
}
func Fn19392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, g, n, c, e, o, p, q, r, s, h, t, i, u, f int32
	var v, w, x, y, z, A, d, B, j int32
	_ = z
	if l3 != 0 {
		goto c
	}
	c = 0
	if l4&1 != 0 {
		goto d
	}
	j = c
e:
	m.StepsLeft = a
	return j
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
	Fn16184(m, 9104388, 0, 8745710)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 524550, g, g)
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
d:
	m.StepsLeft = a - 1
	e = Fn16629(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn16555(m, e, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = c
		goto b
	}
	if l5 != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	i = t
i:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn18253(m, u, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	x = Fn19052(m, f, e, w, l0+8, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn15222(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = x
b:
	m.StepsLeft = a - 1
	Fn16633(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = d
	goto e
f:
	m.StepsLeft = a - 1
	r = Fn17111(m, l0+8, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto b
	}
	goto g
h:
	i = 0
	goto i
}
func Fn19592(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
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
	Fn16456(m, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18258(m, l0+8)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn17013(m, h, i, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn17013(m, k, l, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn17013(m, o, p, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.StepsLeft = b - 1
	Fn17011(m, l0, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto c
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
	var d, j, e, k, l, n, o, f, p, g, q, r, h, s, i, t int32
	var u, v, w, x, y, c int32
	d = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	if d <= l1 {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn17049(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		c = d
		goto a
	}
	c = 1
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
	k = Fn17047(m, l0)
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
	m.StepsLeft = a - 1
	n = Fn17049(m, l0, l2, l3)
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
	f = e + 12
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(f))) = p
	g = 1
e:
	if g == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn17040(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		c = d
		goto a
	}
	h = e + 8
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(h))) = s
	i = 1
g:
	if i == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	u = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if t == u {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn17048(m, l0, base.I64_extend_i32_u(l1|160), 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		c = base.B2i32(v != 0)
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	g = 0
	goto e
f:
	i = 0
	goto g
}
func Fn19849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, i, e, j, w, k, l, f, n, x, y, o, p, g, q int32
	var z, r, s, h, t, A, B, u, C, D, d int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 == 0 {
		goto g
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
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn26280(m, 8801981, j)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto i
	}
	k = e + 20
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	if l != 0 {
		e = k
		j = l
		goto h
	}
c:
	f = 0
j:
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0 + 8
	n = l0 + 40
	m.StepsLeft = a - 1
	x = Fn17090(m, f, c+12, 32, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	o = 0
	*(*int32)(unsafe.Add(b, uint32(n))) = o
	d = o
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
g:
	d = 0
	goto b
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	g = l1
	q = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn26280(m, 8514644, q)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto l
	}
	r = g + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		g = r
		q = s
		goto k
	}
e:
	h = 0
m:
	if h != 0 {
		goto n
	}
f:
	d = 1
	goto b
i:
	f = e
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	h = g
	goto m
n:
	t = 0
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17011(m, A, 9104388, t)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = u
	m.StepsLeft = a - 1
	C = Fn17088(m, h, l0+4, u)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = t
		goto b
	}
	goto f
	goto f
}
func Fn19949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, v, e, j, g, k, w, l, n, h, o, p, x, y, q, i int32
	var r, z, s, t, f, A, B, C, D, u, E, d int32
	c = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	if l0 == c {
		d = c
		goto a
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
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn26280(m, 8801981, k)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto h
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto g
	}
c:
	h = 0
i:
	if h == 0 {
		goto d
	}
	o = 12
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = l0 + o
	p = l0 + 108
	m.StepsLeft = a - 1
	x = Fn17090(m, h, e+o, 96, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
	d = c
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto e
	}
	i = l1
	r = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn26280(m, 8514644, r)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto k
	}
	s = i + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		i = s
		r = t
		goto j
	}
e:
	f = 0
l:
	if f != 0 {
		goto m
	}
f:
	d = 1
	goto a
h:
	h = g
	goto i
b:
	m.StepsLeft = a
	return 0
k:
	f = i
	goto l
m:
	A = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if A != 4 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn17011(m, B, 9104388, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	u = Fn17021(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = u
	if u == 0 {
		d = c
		goto a
	}
	goto f
	goto f
}
func Fn20166(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, g, p, q, r, s, h, i, j, t, k, l, f, n int32
	var u, v, w, e int32
	d = 0
	o = m.G0
	c = o - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	if l0 == d {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if g == 0 {
		e = d
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn16250(m, g, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		e = d
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+348))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+344))
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if i != 0 {
		goto c
	}
	f = 0
d:
	if f != h {
		goto e
	}
	n = 0
f:
	if n != 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	v = Fn15763(m, c+16, h, s, r, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
a:
	m.G0 = c + 80
	m.StepsLeft = a
	return e
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	j = Fn16404(m, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = 0
	if k < j {
		goto g
	}
	l = k
h:
	f = l
	goto d
g:
	l = j
	goto h
e:
	n = f
	goto f
}
func Fn20168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, s, c, e, t, f, u, i, j, v, k, w, x, y int32
	var z, l, g, A, n, B, C, D, E, o, F, p, d int32
	h = 0
	m.StepsLeft = a - 1
	q = Fn20160(m, l0, l2, 13005, l3, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	w = Fn20177(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = h
		goto b
	}
c:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	z = y & 253
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(z)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	if l != 0 {
		n = l
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn16240(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = g
	if g != 0 {
		n = g
		goto d
	}
	o = 0
g:
	m.StepsLeft = a - 1
	Fn16241(m, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = p
	d = p
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	c = l0 + 284
	e = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	f = Fn16833(m, t)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn16833(m, u)
	b = m.M
	a = m.StepsLeft
	if f != i {
		k = i
		goto i
	}
	j = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		c = c + j
		e = e + j
		goto h
	}
	k = f
i:
	if f-k == 0 {
		goto c
	}
	goto f
d:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	m.StepsLeft = a - 1
	C = Fn16242(m, n, B, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	o = E
	goto g
}
func Fn20235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, s, c, e, t, f, u, i, j, v, k, w, x, y int32
	var z, l, g, A, n, B, C, D, E, o, F, p, d int32
	h = 0
	m.StepsLeft = a - 1
	q = Fn20227(m, l0, l2, 13067, l3, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	w = Fn20244(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = h
		goto b
	}
c:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	z = y & 253
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(z)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if l != 0 {
		n = l
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn16240(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = g
	if g != 0 {
		n = g
		goto d
	}
	o = 0
g:
	m.StepsLeft = a - 1
	Fn16241(m, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+336)) = p
	d = p
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	c = l0 + 280
	e = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	f = Fn16833(m, t)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn16833(m, u)
	b = m.M
	a = m.StepsLeft
	if f != i {
		k = i
		goto i
	}
	j = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		c = c + j
		e = e + j
		goto h
	}
	k = f
i:
	if f-k == 0 {
		goto c
	}
	goto f
d:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	C = Fn16242(m, n, B, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	o = E
	goto g
}
func Fn20359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, f, k, l, n, g, o, h, p, q, r, s, t, i int32
	var u, v, e int32
	c = 0
	j = m.G0
	d = j - 80
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	if l0 == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if f == 0 {
		e = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if k&16 == 0 {
		goto c
	}
	h = d + 16
	if l1 != 0 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = a - 1
	u = Fn20360(m, l0, l1, l2, l3, h, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = u
a:
	m.G0 = d + 80
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, 8636861)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 237, g, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		e = c
		goto a
	}
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	p = Fn16250(m, f, h, d+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		e = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	s = r & 199
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(s)
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	i = t
	goto e
}
func Fn20369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, s, c, e, t, f, u, i, j, v, k, w, x, y int32
	var z, A, l, g, B, n, C, D, E, F, o, G, p, d int32
	h = 0
	m.StepsLeft = a - 1
	q = Fn20357(m, l0, l2, 13190, l3, l4)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s != 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	x = Fn20379(m, l0, l1, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = h
		goto b
	}
c:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	A = z & 253
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(A)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if l != 0 {
		n = l
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn16240(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = g
	if g != 0 {
		n = g
		goto d
	}
	o = 0
g:
	m.StepsLeft = a - 1
	Fn16241(m, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = p
	d = p
b:
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	c = l0 + 32
	e = l1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	m.StepsLeft = a - 1
	f = Fn16833(m, t)
	b = m.M
	a = m.StepsLeft
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	i = Fn16833(m, u)
	b = m.M
	a = m.StepsLeft
	if f != i {
		k = i
		goto i
	}
	j = 1
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if v != 0 {
		c = c + j
		e = e + j
		goto h
	}
	k = f
i:
	if f-k == 0 {
		goto c
	}
	goto f
d:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	D = Fn16242(m, n, C, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = 1
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	o = F
	goto g
}
func Fn20380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, g, e, k, l, n, o, p, q, r, f, s, h, t, i int32
	var u, c int32
	d = 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	switch j - 3 {
	case 0:
		goto e
	default:
		c = d
	case 2:
		goto f
	case 3:
		goto g
	}
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, h, 8668320)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, f, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = h
	goto a
g:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if k == -1 {
		c = d
		goto a
	}
	if l1 != 0 {
		goto h
	}
i:
	if l2 == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	q = Fn16401(m, p, l2)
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
j:
	f = 174
	goto c
f:
	switch l3 - 672 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	if l3 != 64 {
		goto n
	}
	g = 51
o:
	e = g
d:
	if e != -1 {
		c = d
		goto a
	}
	f = 170
	goto c
e:
	if l1|l3 != 0 {
		f = 168
		goto c
	}
	c = d
	goto a
m:
	e = 53
	goto d
l:
	e = 54
	goto d
k:
	e = 52
	goto d
n:
	g = -1
	goto o
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	n = Fn16401(m, l, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	goto i
b:
	m.StepsLeft = a
	return 0
}
func Fn20501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, c, l, B, n, o, d, p, q, C, D, r, e, s, E int32
	var t, u, f, F, G, H, v, g, w, I, x, y, h, z, J, K int32
	var A, L, N, i int32
	j = 0
	if l0 == j {
		goto g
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
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn26280(m, 8769138, l)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto i
	}
	n = c + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		c = n
		l = o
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
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto d
	}
	e = l1
	s = r
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn26280(m, 8674247, s)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto n
	}
	t = e + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		e = t
		s = u
		goto m
	}
d:
	f = 0
o:
	if f == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	G = Fn17078(m, f, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return i
i:
	d = c
	goto j
k:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	if p != 0 {
		goto p
	}
	q = 0
q:
	m.StepsLeft = a - 1
	C = Fn17093(m, d, q, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		i = j
		goto b
	}
	goto l
p:
	q = l0 + 63
	goto q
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
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	I = Fn26280(m, 8432515, w)
	b = m.M
	a = m.StepsLeft
	if I == 0 {
		goto s
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto r
	}
f:
	h = 0
t:
	if h != 0 {
		goto u
	}
v:
	i = 1
	goto b
n:
	f = e
	goto o
s:
	h = g
	goto t
u:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	if z != 0 {
		goto w
	}
	A = l0 + 13
x:
	m.StepsLeft = a - 1
	L = Fn17091(m, h, A)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		i = 0
		goto b
	}
	goto v
w:
	m.StepsLeft = a - 1
	J = Fn16402(m, z)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	A = J
	goto x
}
func Fn20547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, h, E, F, G, H, d, k, w, l, x, I, y, e, z, J int32
	var ah, K, ai, c, aj, n, A, B, L, o, N, f, i, p, O, P int32
	var Q, R, ak, al, S, q, T, U, C, D, V, r, W, g, j, s int32
	var X, Y, Z, aa, am, ab, an, t, ac, ad, u, v, ae, ao, af int32
	ag = m.G0
	h = ag - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	if l3 != 0 {
		F = l0 + 128
		G = 1073741824
		if uint32(G) <= uint32(l3) {
			H = G
		} else {
			H = l3
		}
		d = l0 + 32
		w = l1
		x = l2
		y = l3
		z = H
		k = w
		l = x
		I = y
		e = z
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = h + 12
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			K = 1
			ai = m.G0
			c = ai - 16
			m.G0 = c
			aj = *(*int32)(unsafe.Add(a, uint32(J)))
			n = aj & 7
			if int32(uint32(ah)>>(uint(K)%32))&K != 0 {
				if e == 0 {
					u = n
				} else {
					A = l
					B = k
					L = e
					o = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if o == 0 {
							N = *(*int32)(unsafe.Add(a, uint32(d)))
							f = 16711935
							i = 8
							p = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(N&f, i) | base.I32_rotr(N, p)&f
							O = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, p)&f
							m.StepsLeft = b - 1
							Fn16895(m, c+i, F)
							a = m.M
							b = m.StepsLeft
							P = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(P&f, i) | base.I32_rotr(P, p)&f
							Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Q&f, i) | base.I32_rotr(Q, p)&f
						} else {
						}
						R = d + o
						ak = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
						al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
						S = ak ^ al
						*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(S)
						*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
						q = 1
						T = (o + q) & 7
						U = L - q
						if U != 0 {
							A = A + q
							B = B + q
							L = U
							o = T
							continue
						}
						break
						break
					}
					u = T
				}
			} else {
				if e == 0 {
					u = n
				} else {
					C = l
					D = k
					V = e
					r = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if r == 0 {
							W = *(*int32)(unsafe.Add(a, uint32(d)))
							g = 16711935
							j = 8
							s = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(W&g, j) | base.I32_rotr(W, s)&g
							X = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, s)&g
							m.StepsLeft = b - 1
							Fn16895(m, c+j, F)
							a = m.M
							b = m.StepsLeft
							Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Y&g, j) | base.I32_rotr(Y, s)&g
							Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Z&g, j) | base.I32_rotr(Z, s)&g
						} else {
						}
						aa = d + r
						am = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
						ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
						*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
						an = ab ^ am
						*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
						t = 1
						ac = (r + t) & 7
						ad = V - t
						if ad != 0 {
							C = C + t
							D = D + t
							V = ad
							r = ac
							continue
						}
						break
						break
					}
					u = ac
				}
			}
			*(*int32)(unsafe.Add(a, uint32(J))) = u
			m.G0 = c + 16
			v = I - e
			if uint32(v) < uint32(e) {
				ae = v
			} else {
				ae = e
			}
			if v != 0 {
				w = k + e
				x = l + e
				y = v
				z = ae
				k = w
				l = x
				I = y
				e = z
				continue
			}
			break
			break
		}
		ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
		af = ao
	} else {
		af = E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
}
func Fn20558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, h, E, F, G, H, d, k, w, l, x, I, y, e, z, J int32
	var ah, K, ai, c, aj, n, A, B, L, o, N, f, i, p, O, P int32
	var Q, R, ak, al, S, q, T, U, C, D, V, r, W, g, j, s int32
	var X, Y, Z, aa, am, ab, an, t, ac, ad, u, v, ae, ao, af int32
	ag = m.G0
	h = ag - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	if l3 != 0 {
		F = l0 + 128
		G = 1073741824
		if uint32(G) <= uint32(l3) {
			H = G
		} else {
			H = l3
		}
		d = l0 + 32
		w = l1
		x = l2
		y = l3
		z = H
		k = w
		l = x
		I = y
		e = z
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = h + 12
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			K = 1
			ai = m.G0
			c = ai - 16
			m.G0 = c
			aj = *(*int32)(unsafe.Add(a, uint32(J)))
			n = aj & 7
			if int32(uint32(ah)>>(uint(K)%32))&K != 0 {
				if e == 0 {
					u = n
				} else {
					A = l
					B = k
					L = e
					o = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if o == 0 {
							N = *(*int32)(unsafe.Add(a, uint32(d)))
							f = 16711935
							i = 8
							p = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(N&f, i) | base.I32_rotr(N, p)&f
							O = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, p)&f
							m.StepsLeft = b - 1
							Fn16908(m, c+i, F)
							a = m.M
							b = m.StepsLeft
							P = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(P&f, i) | base.I32_rotr(P, p)&f
							Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Q&f, i) | base.I32_rotr(Q, p)&f
						} else {
						}
						R = d + o
						ak = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
						al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
						S = ak ^ al
						*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(S)
						*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
						q = 1
						T = (o + q) & 7
						U = L - q
						if U != 0 {
							A = A + q
							B = B + q
							L = U
							o = T
							continue
						}
						break
						break
					}
					u = T
				}
			} else {
				if e == 0 {
					u = n
				} else {
					C = l
					D = k
					V = e
					r = n
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if r == 0 {
							W = *(*int32)(unsafe.Add(a, uint32(d)))
							g = 16711935
							j = 8
							s = 24
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(W&g, j) | base.I32_rotr(W, s)&g
							X = *(*int32)(unsafe.Add(a, uint32(d)+4))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, s)&g
							m.StepsLeft = b - 1
							Fn16908(m, c+j, F)
							a = m.M
							b = m.StepsLeft
							Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
							*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Y&g, j) | base.I32_rotr(Y, s)&g
							Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(Z&g, j) | base.I32_rotr(Z, s)&g
						} else {
						}
						aa = d + r
						am = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
						ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
						*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
						an = ab ^ am
						*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
						t = 1
						ac = (r + t) & 7
						ad = V - t
						if ad != 0 {
							C = C + t
							D = D + t
							V = ad
							r = ac
							continue
						}
						break
						break
					}
					u = ac
				}
			}
			*(*int32)(unsafe.Add(a, uint32(J))) = u
			m.G0 = c + 16
			v = I - e
			if uint32(v) < uint32(e) {
				ae = v
			} else {
				ae = e
			}
			if v != 0 {
				w = k + e
				x = l + e
				y = v
				z = ae
				k = w
				l = x
				I = y
				e = z
				continue
			}
			break
			break
		}
		ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
		af = ao
	} else {
		af = E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
}
func Fn20580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, y, z, A, B, e, g, q, h, r, C, s, c, t, D int32
	var T, E, U, d, V, i, u, v, F, j, G, W, X, H, k, I int32
	var J, w, x, K, l, L, Y, N, Z, n, O, P, o, p, Q, aa int32
	var R int32
	var ab, ac, ad, ae int64
	S = m.G0
	f = S - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	if l3 != 0 {
		z = l0 + 128
		A = 1073741824
		if uint32(A) <= uint32(l3) {
			B = A
		} else {
			B = l3
		}
		e = l0 + 32
		q = l1
		r = l2
		s = l3
		t = B
		g = q
		h = r
		C = s
		c = t
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = f + 12
			T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			E = 1
			U = m.G0
			d = U - 16
			m.G0 = d
			V = *(*int32)(unsafe.Add(a, uint32(D)))
			i = V & 7
			if int32(uint32(T)>>(uint(E)%32))&E != 0 {
				if c == 0 {
					o = i
				} else {
					u = h
					v = g
					F = c
					j = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if j == 0 {
							ab = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
							m.StepsLeft = b - 1
							Fn16296(m, d+8, z, 1)
							a = m.M
							b = m.StepsLeft
							ac = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ac
						} else {
						}
						G = e + j
						W = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
						X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
						H = W ^ X
						*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(H)
						*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
						k = 1
						I = (j + k) & 7
						J = F - k
						if J != 0 {
							u = u + k
							v = v + k
							F = J
							j = I
							continue
						}
						break
						break
					}
					o = I
				}
			} else {
				if c == 0 {
					o = i
				} else {
					w = h
					x = g
					K = c
					l = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if l == 0 {
							ad = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
							m.StepsLeft = b - 1
							Fn16296(m, d+8, z, 1)
							a = m.M
							b = m.StepsLeft
							ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ae
						} else {
						}
						L = e + l
						Y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
						N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
						*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
						Z = N ^ Y
						*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Z)
						n = 1
						O = (l + n) & 7
						P = K - n
						if P != 0 {
							w = w + n
							x = x + n
							K = P
							l = O
							continue
						}
						break
						break
					}
					o = O
				}
			}
			*(*int32)(unsafe.Add(a, uint32(D))) = o
			m.G0 = d + 16
			p = C - c
			if uint32(p) < uint32(c) {
				Q = p
			} else {
				Q = c
			}
			if p != 0 {
				q = g + c
				r = h + c
				s = p
				t = Q
				g = q
				h = r
				C = s
				c = t
				continue
			}
			break
			break
		}
		aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
		R = aa
	} else {
		R = y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = R
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
}
func Fn20599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, h, E, F, G, H, d, l, w, n, x, I, y, e, z, J int32
	var ai, K, aj, c, L, o, A, B, N, p, O, f, i, q, P, Q int32
	var R, S, ak, al, T, r, U, V, C, D, W, s, X, g, j, t int32
	var Y, Z, aa, ab, am, ac, an, u, ad, ae, k, v, af, ao, ag int32
	ah = m.G0
	h = ah - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	if l3 != 0 {
		F = l0 + 128
		G = 1073741824
		if uint32(G) <= uint32(l3) {
			H = G
		} else {
			H = l3
		}
		d = l0 + 32
		w = l1
		x = l2
		y = l3
		z = H
		l = w
		n = x
		I = y
		e = z
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = h + 12
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			K = 1
			aj = m.G0
			c = aj - 16
			m.G0 = c
			L = *(*int32)(unsafe.Add(a, uint32(J)))
			if L < 0 {
				k = -1
			} else {
				o = L & 7
				if int32(uint32(ai)>>(uint(K)%32))&K != 0 {
					if e == 0 {
						k = o
					} else {
						A = n
						B = l
						N = e
						p = o
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							if p == 0 {
								O = *(*int32)(unsafe.Add(a, uint32(d)))
								f = 16711935
								i = 8
								q = 24
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(O&f, i) | base.I32_rotr(O, q)&f
								P = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(P&f, i) | base.I32_rotr(P, q)&f
								m.StepsLeft = b - 1
								Fn16867(m, c+i, F)
								a = m.M
								b = m.StepsLeft
								Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
								*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Q&f, i) | base.I32_rotr(Q, q)&f
								R = *(*int32)(unsafe.Add(a, uint32(c)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(R&f, i) | base.I32_rotr(R, q)&f
							} else {
							}
							S = d + p
							ak = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
							al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
							T = ak ^ al
							*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(T)
							*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(T)
							r = 1
							U = (p + r) & 7
							V = N - r
							if V != 0 {
								A = A + r
								B = B + r
								N = V
								p = U
								continue
							}
							break
							break
						}
						k = U
					}
				} else {
					if e == 0 {
						k = o
					} else {
						C = n
						D = l
						W = e
						s = o
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							if s == 0 {
								X = *(*int32)(unsafe.Add(a, uint32(d)))
								g = 16711935
								j = 8
								t = 24
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(X&g, j) | base.I32_rotr(X, t)&g
								Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(Y&g, j) | base.I32_rotr(Y, t)&g
								m.StepsLeft = b - 1
								Fn16867(m, c+j, F)
								a = m.M
								b = m.StepsLeft
								Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
								*(*int32)(unsafe.Add(a, uint32(d))) = base.I32_rotr(Z&g, j) | base.I32_rotr(Z, t)&g
								aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_rotr(aa&g, j) | base.I32_rotr(aa, t)&g
							} else {
							}
							ab = d + s
							am = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
							ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
							*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ac)
							an = ac ^ am
							*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
							u = 1
							ad = (s + u) & 7
							ae = W - u
							if ae != 0 {
								C = C + u
								D = D + u
								W = ae
								s = ad
								continue
							}
							break
							break
						}
						k = ad
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(J))) = k
			m.G0 = c + 16
			v = I - e
			if uint32(v) < uint32(e) {
				af = v
			} else {
				af = e
			}
			if v != 0 {
				w = l + e
				x = n + e
				y = v
				z = af
				l = w
				n = x
				I = y
				e = z
				continue
			}
			break
			break
		}
		ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
		ag = ao
	} else {
		ag = E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ag
	m.G0 = h + 16
	m.StepsLeft = b
	return 1
}
func Fn20621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, y, z, A, B, e, g, q, h, r, C, s, c, t, D int32
	var T, E, U, d, V, i, u, v, F, j, G, W, X, H, k, I int32
	var J, w, x, K, l, L, Y, N, Z, n, O, P, o, p, Q, aa int32
	var R int32
	var ab, ac, ad, ae int64
	S = m.G0
	f = S - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	if l3 != 0 {
		z = l0 + 128
		A = 1073741824
		if uint32(A) <= uint32(l3) {
			B = A
		} else {
			B = l3
		}
		e = l0 + 32
		q = l1
		r = l2
		s = l3
		t = B
		g = q
		h = r
		C = s
		c = t
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = f + 12
			T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			E = 1
			U = m.G0
			d = U - 16
			m.G0 = d
			V = *(*int32)(unsafe.Add(a, uint32(D)))
			i = V & 7
			if int32(uint32(T)>>(uint(E)%32))&E != 0 {
				if c == 0 {
					o = i
				} else {
					u = h
					v = g
					F = c
					j = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if j == 0 {
							ab = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
							m.StepsLeft = b - 1
							Fn17485(m, d+8, z)
							a = m.M
							b = m.StepsLeft
							ac = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ac
						} else {
						}
						G = e + j
						W = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
						X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
						H = W ^ X
						*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(H)
						*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
						k = 1
						I = (j + k) & 7
						J = F - k
						if J != 0 {
							u = u + k
							v = v + k
							F = J
							j = I
							continue
						}
						break
						break
					}
					o = I
				}
			} else {
				if c == 0 {
					o = i
				} else {
					w = h
					x = g
					K = c
					l = i
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						if l == 0 {
							ad = *(*int64)(unsafe.Add(a, uint32(e)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = ad
							m.StepsLeft = b - 1
							Fn17485(m, d+8, z)
							a = m.M
							b = m.StepsLeft
							ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(e))) = ae
						} else {
						}
						L = e + l
						Y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
						N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
						*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
						Z = N ^ Y
						*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Z)
						n = 1
						O = (l + n) & 7
						P = K - n
						if P != 0 {
							w = w + n
							x = x + n
							K = P
							l = O
							continue
						}
						break
						break
					}
					o = O
				}
			}
			*(*int32)(unsafe.Add(a, uint32(D))) = o
			m.G0 = d + 16
			p = C - c
			if uint32(p) < uint32(c) {
				Q = p
			} else {
				Q = c
			}
			if p != 0 {
				q = g + c
				r = h + c
				s = p
				t = Q
				g = q
				h = r
				C = s
				c = t
				continue
			}
			break
			break
		}
		aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
		R = aa
	} else {
		R = y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = R
	m.G0 = f + 16
	m.StepsLeft = b
	return 1
}
func Fn20652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var t, d, l, n, o, f, g, h, i, p, j, b, k, u, q, v int32
	var e, r, w, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(c, uint32(l0)+108))
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = l
	if l3 != 0 {
		goto a
	}
	s = l
b:
	*(*int32)(unsafe.Add(c, uint32(l0)+108)) = s
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
a:
	n = 1073741824
	if uint32(n) <= uint32(l3) {
		goto c
	}
	o = l3
d:
	g = l1
	i = l2
	j = l3
	k = o
	f = g
	h = i
	p = j
	b = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+80)))
	q = 1
	m.StepsLeft = a - 1
	Fn17656(m, h, f, b, l0+128, l0+32, d+12, int32(uint32(u)>>(uint(q)%32))&q)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	e = p - b
	if uint32(e) < uint32(b) {
		goto g
	}
	r = b
h:
	if e != 0 {
		g = f + b
		i = h + b
		j = e
		k = r
		f = g
		h = i
		p = j
		b = k
		goto e
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	s = w
	goto b
c:
	o = n
	goto d
f:
	m.StepsLeft = a
	return 0
g:
	r = e
	goto h
}
func Fn20681(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, e, j, k, l, n, o, p, q, r, f, g, s, t int32
	var u, v int32
	var h int64
	i = m.G0
	c = i - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = l0 + 20
	m.StepsLeft = b - 1
	Fn18258(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn17011(m, k, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn17013(m, n, o, 9104388, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17014(m, l0, 32)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = r
d:
	g = 8988589
	m.StepsLeft = b - 1
	s = Fn26287(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8432515
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = h
	m.StepsLeft = b - 1
	t = Fn18261(m, e, c, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn18258(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, o, p, v, f, g, h, i, j, k, c, l, q, n, w int32
	var x, r, y, z, s, e, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	if l3 != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
a:
	o = 1073741824
	if uint32(o) <= uint32(l3) {
		goto c
	}
	p = l3
d:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	g = l1
	i = l2
	k = l3
	l = p
	n = v
	f = g
	h = i
	j = k
	c = l
	q = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = q
	w = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	r = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn17223(m, h, f, j, w, l0+32, d+12, int32(uint32(x)>>(uint(r)%32))&r, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = s
	e = j - c
	if uint32(e) < uint32(c) {
		goto g
	}
	t = c
h:
	if e != 0 {
		g = f + c
		i = h + c
		k = e
		l = t
		n = s
		f = g
		h = i
		j = k
		c = l
		q = n
		goto e
	}
	goto b
c:
	p = o
	goto d
f:
	m.StepsLeft = a
	return 0
g:
	t = e
	goto h
}
func Fn20796(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, d, h, t, c, i, j, u, v, w, k, l, n, o, p int32
	var q, r, e, f int32
	g = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	h = 85
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(c+1) {
		e = h
		f = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	l = c
	n = k + c
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	p = 8
	q = l
	r = o<<(uint(p)%32) | int32(uint32(o)>>(uint(p)%32))
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + 2
	e = 0
	f = r
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.G0 = d + 16
	m.StepsLeft = b
	return f & 65535
c:
	q = c
	r = 0
	goto e
b:
	j = d + 14
	m.StepsLeft = b - 1
	u = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, j, 2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	if u != 2 {
		e = h
		f = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = w
	n = j
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn20922(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn20921(m, d)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	m.StepsLeft = b - 1
	Fn20724(m, c, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	m.StepsLeft = b - 1
	Fn20724(m, c, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	m.StepsLeft = b - 1
	Fn20724(m, c, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn20724(m, c, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn20724(m, c, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn20724(m, c, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn20724(m, c, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
}
func Fn20933(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, i, p, j, e, q, k, f, g, r, l, h, n, s, c, o int32
	d = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = base.B2i32(i == 45)
	j = l0 + p
	e = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e&248)>>3))+uint32(_consts[165]))))
	if int32(uint32(q)>>(uint(e&7)%32))&1 == d {
		c = d
		goto a
	}
	k = e
	f = j + 1
	g = d
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 3274 < base.I32_extend16_s(g) {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[166]))))
	l = r + g*10
	h = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	n = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h&248)>>3))+uint32(_consts[165]))))
	if int32(uint32(s)>>(uint(h&7)%32))&n != 0 {
		k = h
		f = f + n
		g = l
		goto b
	}
	c = l
a:
	if i == 45 {
		goto d
	}
	o = c
e:
	m.StepsLeft = b
	return base.I32_extend16_s(o)
c:
	c = 32767
	goto a
d:
	o = 0 - c
	goto e
}
func Fn20953(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, b, h, l, i, j, n, o, f, g, p, q, r, s, t int32
	var u, v, d int32
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == e {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+28))
	i = l0 + 36
	m.StepsLeft = c - 1
	j = Fn20964(m, i, l1, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j != 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	g = Fn20769(m, l, f+1, b+4)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	Fn20806(m, u, b+12)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = g
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return d
b:
	m.StepsLeft = c
	return 0
c:
	if f != 0 {
		goto e
	}
f:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f+g))) = uint8(s)
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, g, r, f)
	goto f
}
func Fn21050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, g, i, j, e, k, l, n, d, o, p, q, r, s, t int32
	var u, v, w, f int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if uint32(l1) <= 255 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn20817(m, l0, 25238448, c+11)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		f = e
		goto b
	}
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	d = 128
	o = n - d
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	q = p - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	s = r - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	u = t - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	w = v - d
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(w)
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
c:
	if l1&4 != 0 {
		goto d
	}
	g = 25238416
e:
	m.StepsLeft = b - 1
	i = Fn20817(m, l0, g, l2)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = i
	goto b
d:
	g = 25238384
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn21074(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, f, d, g, p, q, h, i, e, j, r, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn20727(m, n, 1, o, f, d, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		if base.B2i32(d == 0)|base.B2i32(g == d) != 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			if h <= 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				e = i
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					j = *(*int32)(unsafe.Add(a, uint32(e)))
					if j != 0 {
						r = *(*int32)(unsafe.Add(a, uint32(l0)))
						*(*int32)(unsafe.Add(a, uint32(e))) = r + (j - d)
					} else {
					}
					k = e + 4
					if uint32(k) < uint32(i+h<<2) {
						e = k
						continue
					}
					break
					break
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn21079(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	d := m.M
	var e, b, j, c, i, k, f, g, h int32
	e = *(*int32)(unsafe.Add(d, uint32(l0)))
	if uint32(l1) <= uint32(e) {
		h = e
		goto b
	}
	b = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	switch j {
	case 0, 9, 10, 12, 13, 32:
		f = b
		goto a
	default:
		h = b
	case 37:
		goto d
	}
b:
	*(*int32)(unsafe.Add(d, uint32(l0))) = h
	m.StepsLeft = a
	return
e:
	h = g
	goto b
a:
	g = f + 1
	if uint32(g) < uint32(l1) {
		b = g
		goto c
	}
	goto e
d:
	c = b + 1
	i = 37
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch i - 10 {
	case 0, 3:
		goto g
	default:
	}
	if l1 != c {
		goto h
	}
	f = l1
	goto a
g:
	f = c - 1
	goto a
h:
	k = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	c = c + 1
	i = k
	goto f
}
func Fn21118(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var i, d, g, h, e, f, j, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < i {
		goto b
	}
	d = 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) <= uint32(g) {
		b = d
		goto a
	}
	e = g
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch j - 9 {
	case 0, 23:
		goto d
	case 1, 4:
		goto e
	default:
	case 17:
		b = d
		goto a
	case 50:
		goto f
	}
b:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	goto b
f:
	b = 1
	goto a
e:
	b = 2
	goto a
d:
	if f != h {
		e = f
		goto c
	}
	b = d
	goto a
}
func Fn21119(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, r, f, k, l, g, h, s, c, t, n, o, u, d, p, q int32
	var v, e, i int32
	j = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j < r {
		goto d
	}
	f = 3
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l) <= uint32(k) {
		c = f
		goto a
	}
	g = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch s - 9 {
	case 0, 23:
		goto g
	case 1, 4:
		goto h
	default:
	case 17:
		c = f
		goto a
	case 50:
		goto i
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < t {
		i = j
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = n - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 3
	if uint32(u) <= uint32(d) {
		e = p
		goto b
	}
	q = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch v - 9 {
	case 0, 23:
		i = o
		goto c
	case 1, 4:
		goto e
	default:
		d = q
		goto j
	case 17:
		e = p
		goto b
	case 50:
		goto k
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto d
i:
	c = 1
	goto a
h:
	c = 2
	goto a
g:
	if h != l {
		g = h
		goto f
	}
	c = f
	goto a
c:
	m.StepsLeft = b
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	i = o
	goto c
k:
	e = 1
	goto b
e:
	e = 2
	goto b
	goto e
}
func Fn21132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, q, c, r, y, z, A, f, B, s, C, g, h, d, D, E int32
	var i, t, u, j, k, l, e, v, n, o, w, p int32
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = x
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = q + 1
	if 255 < uint32(c) {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = int32(*(*uint16)(unsafe.Add(b, uint32(y+c<<1))))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	f = m.T0[A].(func(*base.Module, int32) int32)(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if s != 0 {
		goto g
	}
a:
	p = 0
h:
	if p == 0 {
		q = c
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return p
e:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	m.StepsLeft = a
	return r
f:
	m.StepsLeft = a
	return 0
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	g = 0
	h = C
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(h)))
	if d == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if D != E {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(i == 0)|base.B2i32(i != t) != 0 {
		n = i
		o = t
		goto c
	}
	u = 1
	j = d + u
	k = f + u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if e == 0 {
		n = e
		o = l
		goto c
	}
	v = 1
	if e == l {
		j = j + v
		k = k + v
		goto j
	}
	n = e
	o = l
c:
	if n-o == 0 {
		p = g
		goto h
	}
b:
	w = g + 1
	if s != w {
		g = w
		h = h + 4
		goto i
	}
	goto a
	goto a
}
func Fn21162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, e, g, q, r, s, t, h, u, v, i, w, x int32
	var j, k, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+128))
	e = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = c + 8
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	i = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, l1, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if i != 0 {
		n = i
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = h
	k = x
d:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = f
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f + k
	n = l
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
a:
	g = l1 << 2
	q = *(*int32)(unsafe.Add(a, uint32(d)+428))
	r = *(*int32)(unsafe.Add(a, uint32(d)+432))
	s = *(*int32)(unsafe.Add(a, uint32(r+g)))
	j = g + q
	k = s
	goto d
b:
	m.StepsLeft = b
	return 0
}
func Fn21261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, l, n, o, p, g, h, q, r, d, s, t, e, i, c int32
	var u, v, w, x, j int32
	f = l0 + 10
	k = *(*int32)(unsafe.Add(b, uint32(l1)+168))
	if uint32(k) < uint32(f) {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+168))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	g = 8
	h = o | p<<(uint(g)%32)
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+9)))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	d = q | r<<(uint(g)%32)
	if base.B2i32(uint32(l0+h) <= uint32(n))&base.B2i32(uint32(d<<1+10) <= uint32(h)) == 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+172))
	e = 0
	if base.B2i32(t == e)|base.B2i32(d == e) == e {
		goto g
	}
h:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn20741(m, l1, 8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn20741(m, l1, 8)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	i = d
	c = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+180))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32(u) <= uint32(v|w<<8) {
		goto j
	}
b:
	j = i - 1
	if j != 0 {
		i = j
		c = c + 2
		goto i
	}
	goto h
j:
	m.StepsLeft = a - 1
	Fn20741(m, l1, 16)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, f, n, o, g, p, c, q, d, r, h, i, s, j, t int32
	var k int32
	e = l0 + 528
	l = *(*int32)(unsafe.Add(b, uint32(l0)+556))
	m.StepsLeft = a - 1
	f = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1668112752, l1, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	k = f
c:
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
b:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+528))
	m.StepsLeft = a - 1
	g = Fn20804(m, l1, o, l0+524)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	c = l0 + 536
	q = *(*int32)(unsafe.Add(b, uint32(l0)+556))
	m.StepsLeft = a - 1
	d = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 1145913680, l1, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+536))
	m.StepsLeft = a - 1
	j = Fn20804(m, l1, s, l0+532)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	k = j
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	m.StepsLeft = a
	return g
e:
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if d&255 != 142 {
		goto g
	}
	i = h
h:
	m.StepsLeft = a
	return i
g:
	i = d
	goto h
f:
	m.StepsLeft = a
	return 0
}
func Fn21482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, r, s, t, f, c, u, d, g int32
	var v, h, i, w, j, k, l, n, x, o, p int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	v = int64(*(*int32)(unsafe.Add(a, uint32(q+l1<<2))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if e == 0 {
		h = int64(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
		if h == 0 {
			r = *(*int32)(unsafe.Add(a, uint32(l0)+212))
			d = r
		} else {
			i = int64(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
			if i == 0 {
				s = *(*int32)(unsafe.Add(a, uint32(l0)+216))
				d = s
			} else {
				w = int64(*(*int32)(unsafe.Add(a, uint32(l0)+212)))
				j = w * i
				k = 63
				l = -8192
				n = 14
				x = int64(*(*int32)(unsafe.Add(a, uint32(l0)+216)))
				o = x * h
				t = m.G0
				f = 16
				c = t - f
				m.G0 = c
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(o+o>>(uint(k)%64)-l) >> (uint(n) % 64)))
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(int64(uint64(j+j>>(uint(k)%64)-l) >> (uint(n) % 64)))
				m.StepsLeft = b - 1
				u = Fn20819(m, c+8)
				a = m.M
				b = m.StepsLeft
				m.G0 = c + f
				d = u
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d
		g = d
	} else {
		g = e
	}
	p = base.I64_extend_i32_s(g) * v
	m.StepsLeft = b
	return base.I32_wrap_i64(int64(uint64(p+p>>63+32768) >> 16))
}
func Fn21501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, j, x, k, l, y, n, z, A, o, p, B, q, C, D int32
	var e, f, g, r, s, t, h, u, i, E, v, c int32
	_ = z
	w = m.G0
	d = w - 16
	m.G0 = d
	m.StepsLeft = a - 1
	j = Fn20797(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto b
	}
	k = d + 12
	m.StepsLeft = a - 1
	l = Fn20796(m, l0, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if n != 0 {
		c = n
		goto b
	}
	if uint32((l+32767)&65535) < 2 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	p = Fn20797(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p != 0 {
		c = p
		goto b
	}
f:
	m.StepsLeft = a - 1
	q = Fn20805(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	e = 0
	if l2 == e {
		i = e
		goto c
	}
	f = D
	g = l1
	r = l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if s == t {
		goto h
	}
	i = s - t
c:
	m.StepsLeft = a - 1
	Fn20807(m, l0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
	v = 0
j:
	c = v
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	z = Fn20816(m, l0, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o != 0 {
		c = o
		goto b
	}
	if l == 32769 {
		goto f
	}
	goto e
h:
	h = 1
	u = r - h
	if u != 0 {
		f = f + h
		g = g + h
		r = u
		goto g
	}
	i = e
	goto c
i:
	v = 2
	goto j
}
func Fn21552(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, f, l, n, o, g, p, q, r, e, h, i, s, t int32
	var u, v, w, x, j, y int32
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+504))
	l = *(*int32)(unsafe.Add(a, uint32(d)+100))
	n = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn20750(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = r
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e
	h = e
	i = 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)+156))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn20725(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	w = *(*int32)(unsafe.Add(a, uint32(v)+156))
	m.StepsLeft = b - 1
	Fn20724(m, l, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = y
	m.G0 = c + 16
	m.StepsLeft = b
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+84))
	e = o
	goto d
a:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	h = q
	i = g
	goto e
}
func Fn21699(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var g, h, e, i, j, a, k, l, o, f, c, p, n int32
	g = l0 + 4
	h = *(*int32)(unsafe.Add(d, uint32(l0)))
	if h == 0 {
		e = g
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = e + 4
			j = *(*int32)(unsafe.Add(d, uint32(e)))
			if j == 0 {
				e = i
				continue
			}
			break
			break
		}
		a = j
		k = i
	} else {
		a = h
		k = g
	}
	l = 0
	if a&255 == l {
		if a&65280 == 0 {
			if a&16711680 != 0 {
				f = 14
				c = int32(uint32(a) >> 16)
			} else {
				f = 22
				c = int32(uint32(a) >> 24)
			}
		} else {
			f = 6
			c = int32(uint32(a) >> 8)
		}
		p = int32(*(*uint8)(unsafe.Add(d, uint32((l-c)&c)+uint32(_consts[167]))))
		n = p + f
	} else {
		o = int32(*(*uint8)(unsafe.Add(d, uint32(a&(0-a))+uint32(_consts[167]))))
		n = o - 2
	}
	m.StepsLeft = b
	return n + (k-l0)<<3 - 32
}
func Fn21812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	x := m.M
	var g, h, i, c, d, j, e, k, b, l, n, o, p, q, f, r int32
	var s, t, u, v, w int32
	g = 0
	if g < l2 {
		h = int32(uint32(l3) >> 16)
		i = l3 & 65535
		c = l0
		d = l1
		j = l2
		e = g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			k = *(*int32)(unsafe.Add(x, uint32(d)))
			b = 16
			l = int32(uint32(k) >> (uint(b) % 32))
			n = l * i
			o = 65535
			p = k & o
			q = i * p
			f = n + p*h + int32(uint32(q)>>(uint(b)%32))
			r = f<<(uint(b)%32) | q&o
			s = e - r
			*(*int32)(unsafe.Add(x, uint32(c))) = s
			t = l * h
			if uint32(f) < uint32(n) {
				u = t + 65536
			} else {
				u = t
			}
			v = 4
			w = j - 1
			if w != 0 {
				c = c + v
				d = d + v
				j = w
				e = s - (int32(uint32(f)>>(uint(b)%32)) + u) - base.B2i32(uint32(e) < uint32(r))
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
func Fn21829(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, f, p, g, c, d, h, e, q, i, r, j, s, k, t int32
	var l, u int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, _consts[168]))
	m.StepsLeft = b - 1
	f = m.T0[o].(func(*base.Module, int32) int32)(m, 2500)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 625
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = -2496
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		d = c + f
		h = 2496
		e = c + g
		q = *(*int32)(unsafe.Add(a, uint32(e+h)))
		*(*int32)(unsafe.Add(a, uint32(d+h))) = q
		i = 2500
		r = *(*int32)(unsafe.Add(a, uint32(e+i)))
		*(*int32)(unsafe.Add(a, uint32(d+i))) = r
		j = 2504
		s = *(*int32)(unsafe.Add(a, uint32(e+j)))
		*(*int32)(unsafe.Add(a, uint32(d+j))) = s
		k = 2508
		t = *(*int32)(unsafe.Add(a, uint32(e+k)))
		*(*int32)(unsafe.Add(a, uint32(d+k))) = t
		l = c + 16
		if l != 0 {
			c = l
			continue
		}
		break
		break
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+2496))
	*(*int32)(unsafe.Add(a, uint32(f)+2496)) = u
	m.StepsLeft = b
	return
}
func Fn21884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, i, j, k, e, l, n, f, o, p, q, r, g int32
	c = 25347424
	if l0 == c {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, _consts[172]))
	if f != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn26303(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = r
e:
	m.StepsLeft = a
	return g
b:
	if l1 == 0 {
		g = c
		goto e
	}
	d = *(*int32)(unsafe.Add(b, _consts[169]))
	if d == 0 {
		m.StepsLeft = a - 1
		k = Fn26300(m, l1)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return k
	}
	h = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	i = m.T0[d].(func(*base.Module, int32, int32) int32)(m, h, l1)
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
c:
	e = *(*int32)(unsafe.Add(b, _consts[171]))
	if e == 0 {
		m.StepsLeft = a - 1
		Fn26301(m, l0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return 25347424
	}
	l = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	m.T0[e].(func(*base.Module, int32, int32))(m, l, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 25347424
d:
	o = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	p = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, o, l0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
}
func Fn21928(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, d, e, l, n, o, f, g, p, q, r, h, s int32
	var t int32
	c = *(*int32)(unsafe.Add(b, _consts[173]))
	if c != 0 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(b, _consts[174])) = d
	*(*int32)(unsafe.Add(b, _consts[173])) = d
	e = *(*int32)(unsafe.Add(b, _consts[175]))
	if e != 0 {
		goto e
	}
f:
	f = 0
	*(*int32)(unsafe.Add(b, _consts[176])) = f
	*(*int32)(unsafe.Add(b, _consts[175])) = f
	g = *(*int32)(unsafe.Add(b, _consts[177]))
	if g != 0 {
		goto g
	}
b:
	h = 0
	*(*int32)(unsafe.Add(b, _consts[178])) = h
	*(*int32)(unsafe.Add(b, _consts[177])) = h
	s = *(*int32)(unsafe.Add(b, _consts[179]))
	m.StepsLeft = a - 1
	Fn22782(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[179])) = 0
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	i = Fn22066(m, c)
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
	if k == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	l = Fn22066(m, e)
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
	if o != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	p = Fn22066(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22045(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, c, i, f int32
	var e int64
	d = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = e
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+95)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25349888
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25677816
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h <= d {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b - 1
	c = Fn21883(m, 524)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	base.MemoryFill(m, c+8, int32(0), int32(516))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 32
	f = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	m.StepsLeft = b
	return l0
}
func Fn22093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, s, t, u, v, w, c, x, i, y, j, k, f, l, n int32
	var z, g, o, p, A, q, B, r, C, d, D, h, E, F int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+32))
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(l1) <= 65535 {
			t = *(*int32)(unsafe.Add(a, uint32(b)))
			u = int32(*(*uint16)(unsafe.Add(a, uint32(t+int32(uint32(l1)>>5)&134217726))))
			d = u + l1&63
		} else {
			if uint32(l1) <= 1114111 {
				v = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if v <= l1 {
					w = *(*int32)(unsafe.Add(a, uint32(b)+12))
					d = w - 2
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(b)))
					x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
					if x != 0 {
						i = 128
					} else {
						i = 2040
					}
					y = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>14<<1+i))))
					j = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+y<<1))))
					k = j & 65535
					f = int32(uint32(l1) >> 4)
					l = f & 31
					if 0 <= j {
						n = 1
						z = int32(*(*uint16)(unsafe.Add(a, uint32(c+l<<(uint(n)%32)+k<<(uint(n)%32)))))
						r = z
					} else {
						g = 1
						o = 2
						p = c + k&32767<<(uint(g)%32) + f&24<<(uint(g)%32) + int32(uint32(l)>>(uint(o)%32))&6
						A = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
						q = f & 7 << (uint(g) % 32)
						B = int32(*(*uint16)(unsafe.Add(a, uint32(p+q)+2)))
						r = A<<(uint(q+o)%32)&196608 | B
					}
					d = r + l1&15
				}
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(b)+12))
				d = C - 1
			}
		}
		D = int32(*(*uint16)(unsafe.Add(a, uint32(s+d<<1))))
		h = D
	} else {
		h = 1
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	return base.B2i32(uint32(E) <= uint32(h)) | base.B2i32(uint32(h) < uint32(F))
}
func Fn22097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, g, l, h, d, i, e, n, o, j, p, q, r, f int32
	_ = q
	k = m.G0
	c = k - 16
	m.G0 = c
	g = 2
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		f = g
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h&17 == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	f = g
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d < 0 {
		goto e
	}
	j = d >> 5
f:
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	q = Fn22142(m, o, e, e+j<<1, p, c+12)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = r
	goto a
c:
	d = base.I32_extend16_s(h)
	if d&2 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		e = i
		goto b
	}
	goto d
g:
	e = l1 + 6
	goto b
e:
	j = n
	goto f
}
func Fn22132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, n, o, p, q, r, s, z, A, B, C, t, d, D, g int32
	var h, E, u, e, F, f, i, G, k, l, v, j, w, H int32
	var x int64
	_ = B
	y = m.G0
	c = y - 48
	m.G0 = c
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if n&1 != 0 {
		goto d
	}
	o = n & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(o)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = x
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	q = c + 12
	if l4 < p {
		goto f
	}
	r = l4
g:
	if l2 != 0 {
		goto h
	}
	s = l4
i:
	m.StepsLeft = b - 1
	z = Fn22115(m, q, s, l5)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t != 0 {
		goto l
	}
m:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	o = 2
	goto e
f:
	r = (l2 - l1) >> 1
	goto g
h:
	s = r
	goto i
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	B = Fn22131(m, l0, l1, l2, q, l5)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
l:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = (D - t) >> 1
	if g < -1 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if h&16 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = h & 2
	if u != 0 {
		goto n
	}
	e = E
o:
	if g == -1 {
		goto p
	}
	if g < e {
		goto q
	}
	v = e
r:
	j = v
s:
	if j <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	w = h | -32
u:
	H = w & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(H)
b:
	goto m
n:
	e = 29
	goto o
p:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u != 0 {
		goto v
	}
	f = F
w:
	if e <= 0 {
		l = f
		goto c
	}
	i = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if G == 0 {
		l = i
		goto c
	}
	k = i + 2
	if uint32(k) < uint32(f+e<<1) {
		i = k
		goto x
	}
	l = k
c:
	j = (l - f) >> 1
	goto s
v:
	f = d + 6
	goto w
q:
	v = g
	goto r
t:
	w = h&31 | j<<5
	goto u
}
func Fn22153(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var g, n, h, a, k, o, l, i, b, f, p, j, c int32
	g = 0
	n = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	h = int32(*(*int16)(unsafe.Add(e, uint32(l0)+4)))
	if h < g {
		goto b
	}
	a = h >> 5
c:
	k = 0
	if base.B2i32(a <= k)|base.B2i32(a == k) != 0 {
		c = g
		goto a
	}
	o = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	if h&2 != 0 {
		goto d
	}
	l = o
e:
	i = l
	b = g
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f = int32(*(*uint16)(unsafe.Add(e, uint32(i))))
	if 256 <= uint32(f) {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(e, uint32(f)+uint32(_consts[180]))))
	if p&4 == 0 {
		c = b
		goto a
	}
h:
	j = b + 1
	if base.B2i32(j < a)&base.B2i32(uint32(j) < uint32(a)) != 0 {
		i = i + 2
		b = j
		goto f
	}
	c = a
a:
	m.StepsLeft = d
	return c
b:
	a = n
	goto c
d:
	l = l0 + 6
	goto e
g:
	if uint32((f-8234)&65535) < 65508 {
		c = b
		goto a
	}
	if 24 <= uint32((f-8208)&65535) {
		goto h
	}
	c = b
	goto a
}
func Fn22170(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, f, d, k, l, e, g, n, o, h int32
	c = *(*int32)(unsafe.Add(a, _consts[181]))
	if c == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn21885(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = f
	*(*int32)(unsafe.Add(a, _consts[181])) = f
	d = *(*int32)(unsafe.Add(a, _consts[183]))
	if d != 0 {
		goto e
	}
c:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[184])) = e
	*(*int32)(unsafe.Add(a, _consts[183])) = e
	g = *(*int32)(unsafe.Add(a, _consts[185]))
	if g == e {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	if n&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn21885(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[186])) = uint8(h)
	*(*int32)(unsafe.Add(a, _consts[185])) = h
d:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn21835(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, l, n, o, p, q, r, e, j, s, t, u, v, w, x, y int32
	var f, z, A, c, B, C, D, E, F, k int32
	var G, g, h, d int64
	_ = u
	i = 0
	l = *(*int32)(unsafe.Add(b, uint32(l6)))
	if l <= i {
		goto c
	}
	k = i
d:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	Fn23298(m, l1, base.I64_extend_i32_s(l2))
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn23297(m, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn23300(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn23297(m, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = base.I32_wrap_i64(g)
	if l3 <= e {
		c = e
		d = g
		goto b
	}
	j = l0 + 4
	m.StepsLeft = a - 1
	s = Fn22921(m, j, p)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = e
		d = g
		goto b
	}
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn23294(m, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn23300(m, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn23297(m, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = base.I32_wrap_i64(h)
	if l3 <= f {
		c = f
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn22921(m, j, w)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	c = f
	d = h
b:
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	C = *(*int32)(unsafe.Add(b, uint32(B)+24))
	m.StepsLeft = a - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, base.I32_wrap_i64(G), c, l4, l5, l6)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23298(m, l1, base.I64_extend32_s(d))
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		k = D
		goto d
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn22237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, e, f, g, p, q, d, j, i, r, h, k, s, t int32
	var u, v, w, x, y int32
	var l int64
	_, _ = p, x
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= 0 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+536)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = l
	m.StepsLeft = b - 1
	Fn23401(m, g+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn23304(m, l0+480, l1, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25436412
	d = l0 + 632
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	if j != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	h = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	k = 0
	if base.B2i32(h == d)|base.B2i32(h == k) == k {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+40))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	i = 0
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, l, n, o, e, p, f, g, q int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h <= 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return l0
d:
	m.StepsLeft = a - 1
	g = Fn22277(m, f, l1, l2+1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = g
	m.StepsLeft = a
	return l0
b:
	if 3501 <= l2 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 2 {
		goto f
	}
	if c != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f != 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 31
	m.StepsLeft = a
	return l0
f:
	m.StepsLeft = a - 1
	d = Fn22276(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	l = Fn22274(m, l0)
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
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
i:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+105)))
	*(*uint16)(unsafe.Add(b, uint32(d)+105)) = uint16(k)
	goto j
g:
	m.StepsLeft = a - 1
	e = Fn22277(m, c, l1, l2+1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	goto h
}
func Fn22421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, c, k, g, h, l, e, n, o, p, q, i, r, s, t int32
	var u, v, f int32
	_, _ = o, r
	d = 0
	j = m.G0
	c = j - 208
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if d < k {
		f = d
		goto b
	}
	g = 0
	m.StepsLeft = a - 1
	h = Fn21989(m, c, l0, g, g, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn21842(m, h, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn21985(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < q {
		f = d
		goto b
	}
	if e == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
c:
	f = e
b:
	m.G0 = c + 208
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	f = d
	goto b
e:
	i = 112
	base.MemoryFill(m, c, int32(0), i)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c))) = 878368812
	m.StepsLeft = a - 1
	r = Fn23309(m, c, l1, base.I64_extend_i32_s(l2), l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+32))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, e, c, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, e, k, l, f, n, o, p, q, c, d, r int32
	var g int64
	_ = i
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if h != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn22551(m, 8895366, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l <= 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	i = Fn22586(m, 8895366, l2)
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
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+52)) = g
	*(*int64)(unsafe.Add(b, uint32(l0)+44)) = g
	f = *(*int32)(unsafe.Add(b, _consts[169]))
	if f != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	q = Fn26300(m, 16)
	b = m.M
	a = m.StepsLeft
	c = q
f:
	if c != 0 {
		goto g
	}
	d = 0
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = d
	if d != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn22553(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	goto d
e:
	n = *(*int32)(unsafe.Add(b, _consts[170]))
	m.StepsLeft = a - 1
	o = m.T0[f].(func(*base.Module, int32, int32) int32)(m, n, 16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
	goto f
g:
	base.MemoryFill(m, c, int32(0), int32(16))
	d = c
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	m.StepsLeft = a
	return
}
func Fn22773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, f, A, c, g, B, C, D, E, F, d, G, n, r, o, e int32
	var h, H, s, t, u, v, i, j, w, k, I, x, l, J, y, p int32
	var z int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
e:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	f = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	E = Fn21883(m, c+13)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 9
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = d
	r = G
i:
	o = n + 4
	e = r + 1
	if e <= 0 {
		goto b
	}
	if e&1 != 0 {
		goto j
	}
	t = f
	u = o
	v = e
k:
	if e == 1 {
		goto b
	}
	i = t
	j = u
	w = v + 2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(k) <= 127 {
		goto m
	}
n:
	x = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(x)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	if uint32(l) <= 127 {
		goto p
	}
c:
	y = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(y)
	p = 2
	z = w - p
	if p < z {
		i = i + 4
		j = j + p
		w = z
		goto l
	}
b:
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if c < B {
		n = g
		r = c
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn21884(m, g, c+13)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto h
j:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(h) <= 127 {
		goto r
	}
s:
	s = 0
t:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(s)
	t = f + 2
	u = n + 5
	v = e - 1
	goto k
r:
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[187])))
	if int32(uint32(H)>>(uint(h)%32))&1 != 0 {
		s = h
		goto t
	}
	goto s
m:
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[187])))
	if int32(uint32(I)>>(uint(k)%32))&1 != 0 {
		x = k
		goto o
	}
	goto n
p:
	J = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[187])))
	if int32(uint32(J)>>(uint(l)%32))&1 != 0 {
		y = l
		goto q
	}
	goto c
	goto c
}
func Fn22854(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, s, f, c, g, l, t, n, u, v, h, o, p, w, i int32
	var d, q, x, y, z, r, e int32
	j = 45
	m.StepsLeft = a - 1
	k = Fn26279(m, l0, j)
	b = m.M
	a = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if s == j {
		goto c
	}
	f = 0
d:
	if f != 0 {
		goto e
	}
	d = l0
f:
	q = 0
	m.StepsLeft = a - 1
	x = Fn26287(m, d)
	b = m.M
	a = m.StepsLeft
	if x != 2 {
		e = q
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(uint32((y&223-65)&255) < 26) == 0 {
		e = q
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if uint32((z-48)&255) < 10 {
		goto g
	}
	r = 0
h:
	e = r
a:
	m.StepsLeft = a
	return e
c:
	f = k
	goto d
e:
	c = l0
	g = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = g - c
	if l < 0 {
		goto j
	}
	n = l
k:
	if n != 2 {
		goto b
	}
	u = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(uint32((u&223-65)&255) < 26) == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if uint32((v-48)&255) < 10 {
		e = c
		goto a
	}
b:
	h = g + 1
	o = 45
	m.StepsLeft = a - 1
	p = Fn26279(m, h, o)
	b = m.M
	a = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if w == o {
		goto l
	}
	i = 0
m:
	if i != 0 {
		c = h
		g = i
		goto i
	}
	d = h
	goto f
j:
	m.StepsLeft = a - 1
	t = Fn26287(m, c)
	b = m.M
	a = m.StepsLeft
	n = t
	goto k
l:
	i = p
	goto m
g:
	r = d
	goto h
}
func Fn23072(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, b, e, p, z, q, A, g, h, B, i, r, C, s, D, t int32
	var u, j, k, l, v, w, x, n, y, o, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == b {
		goto c
	}
	e = 0
	if base.B2i32(d == e)|base.B2i32(b == e) != 0 {
		f = e
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if p&1 != 0 {
		goto d
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if q&1 != 0 {
		f = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = base.I32_extend16_s(p)
	if g < 0 {
		goto e
	}
	h = g >> 5
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = base.I32_extend16_s(q)
	if i < 0 {
		goto g
	}
	r = i >> 5
h:
	if h != r {
		f = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g&2 != 0 {
		goto i
	}
	s = C
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i&2 != 0 {
		goto k
	}
	t = D
l:
	u = h << 1
	j = 0
	if u == j {
		o = j
		goto b
	}
	k = s
	l = t
	v = u
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w == x {
		goto n
	}
	o = w - x
b:
	f = base.B2i32(o == 0)
a:
	m.StepsLeft = c
	return f
c:
	m.StepsLeft = c
	return 1
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	m.StepsLeft = c
	return z & 1
e:
	h = A
	goto f
g:
	r = B
	goto h
i:
	s = d + 6
	goto j
k:
	t = b + 6
	goto l
n:
	n = 1
	y = v - n
	if y != 0 {
		k = k + n
		l = l + n
		v = y
		goto m
	}
	o = j
	goto b
}
func Fn23112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, a int32
	if l1 < 1620 {
		goto b
	}
	b = 1
	if uint32(l1) <= 1621 {
		a = b
		goto a
	}
	if uint32(l1) < 1624 {
		goto b
	}
	if l1 == 1624 {
		a = b
		goto a
	}
	if uint32(l1) < 1756 {
		goto b
	}
	if l1 == 1756 {
		a = b
		goto a
	}
	if uint32(l1) < 1763 {
		goto b
	}
	if l1 == 1763 {
		a = b
		goto a
	}
	if uint32(l1) < 1767 {
		goto b
	}
	if uint32(l1) < 1769 {
		a = b
		goto a
	}
	if uint32(l1) < 2250 {
		goto b
	}
	if uint32(l1) < 2252 {
		a = b
		goto a
	}
	if l1 == 2252 {
		goto b
	}
	if uint32(l1) < 2256 {
		a = b
		goto a
	}
	if uint32(l1) < 2259 {
		goto b
	}
	if l1 == 2259 {
		a = b
		goto a
	}
	if uint32(l1) < 2291 {
		a = 0
		goto a
	}
	return base.B2i32(l1 == 2291)
b:
	return 0
a:
	return a
}
func Fn23213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, j, f, k, l, n, g, o, e, h, p, i, b int32
	c = -1
	if l2 < 0 {
		b = c
		goto a
	}
	d = l1 & 268435455
	switch int32(uint32(l1)>>28) - 8 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		b = c
	}
a:
	return b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = n + d<<1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(o) <= uint32(l2) {
		b = c
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(g+l2<<1)+2)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h <= e {
		goto d
	}
	i = e
e:
	b = i | 1610612736
	goto a
b:
	if d == 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = j + d<<2
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k <= l2 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+l2<<2)+4))
	return l
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = p + (e - h)
	goto e
}
func Fn23303(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, e, l, n, o, f, p, q, r, g, s, t, u, v int32
	var d int32
	var w, x, h, y, z, i int64
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 878368812 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 878368812 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if e != l {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if n != o {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f <= p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+40))
	m.StepsLeft = b - 1
	x = m.T0[q].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = x
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if g <= s {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	m.StepsLeft = b - 1
	z = m.T0[u].(func(*base.Module, int32) int64)(m, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	i = z
f:
	d = base.B2i32(h == i)
a:
	m.StepsLeft = b
	return d
c:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	h = w + base.I64_extend_i32_s(f)
	goto d
b:
	m.StepsLeft = b
	return 0
e:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	i = y + base.I64_extend_i32_s(g)
	goto f
}
func Fn23306(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, e, n, o, c, f, p, q, g, r, h, i, j, s int32
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 878368812 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&4 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if e != 0 {
		goto e
	}
	c = d
f:
	f = c & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	if c&2 != 0 {
		goto g
	}
	i = f
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	if i&1 == j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b - 1
	Fn21885(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = o
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn21885(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = r & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	i = h
	goto h
i:
	m.StepsLeft = b
	return
}
func Fn23310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, h, i, b, j, k, d, e int32
	var g, l int64
	f = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < h {
		e = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < i {
		goto b
	}
	m.StepsLeft = c - 1
	b = Fn23305(m, l0, 64, l2)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 25698248
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = -1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	l = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d + 32
	e = b
a:
	m.StepsLeft = c
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c
	return 0
}
func Fn23437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, d, k int32
	var e int64
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+453)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+296)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = e
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+240)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57551852
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < g {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	d = 0
	base.MemoryFill(m, l0+4, d, int32(220))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = l1
	m.StepsLeft = b - 1
	Fn23432(m, l0, l2, d, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return l0
a:
	if l1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return l0
	}
c:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return l0
}
func Fn23476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, h, c, e, i, f, a, j, g int32
	b = 0
	h = *(*int32)(unsafe.Add(d, uint32(l2)))
	if b < h {
		a = b
		goto a
	}
	if uint32(l1-8) <= 4294967288 {
		goto d
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0)+264))
	e = *(*int32)(unsafe.Add(d, uint32(l0)+272))
	if c == e {
		goto e
	}
	if c < e {
		goto f
	}
	if c <= l1 {
		goto b
	}
	if e < l1 {
		a = b
		goto a
	}
b:
	if l1 == c {
		goto c
	}
	if l1 != e {
		a = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(d, uint32(l0)+276))
	if 86399999 < i {
		goto g
	}
	f = 3
h:
	a = f
a:
	return a
c:
	j = *(*int32)(unsafe.Add(d, uint32(l0)+268))
	if j != 0 {
		goto i
	}
	g = 1
j:
	return g
d:
	*(*int32)(unsafe.Add(d, uint32(l2))) = 1
	return 0
e:
	if l1 != c {
		a = b
		goto a
	}
	goto c
f:
	if l1 < c {
		a = b
		goto a
	}
	if l1 <= e {
		goto b
	}
	a = b
	goto a
g:
	f = 1
	goto h
i:
	g = 2
	goto j
}
func Fn23488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, e, l, n, o, p, q, r, s, t, u int32
	var v, f, w, x, y, z, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < g {
		c = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h == 0 {
		goto c
	}
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if s == 0 {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[188])))
	c = z
a:
	m.StepsLeft = b
	return c
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+124))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < l {
		c = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if n == 0 {
		goto g
	}
h:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(p)
i:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(q)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(r)
	goto d
b:
	m.StepsLeft = b
	return 0
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if o != 0 {
		goto i
	}
	goto h
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < w {
		c = f
		goto a
	}
	x = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(x)
	goto f
}
func Fn23572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, r, b, j, k, c, e, l, s, n, t, f, d, g, o, u int32
	var h, p, q int32
	i = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	j = i - l1
	k = l0 + j
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	if base.B2i32(j < i)^base.B2i32(k < l0) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = 1461
		l = b + 8
		if 0 <= c {
			s = base.I32_div_s(c, e)
			f = s
		} else {
			n = 1
			t = base.I32_div_s(c+n, e)
			f = t - n
		}
		if l != 0 {
			*(*int32)(unsafe.Add(a, uint32(l))) = c - e*f
		} else {
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = 365
		o = base.I32_div_s(d, g)
		u = base.I32_div_s(d, int32(-1460))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + f<<2 + u
		if d == 1460 {
			h = g
		} else {
			h = d - o*g
		}
		p = 30
		q = base.I32_div_s(base.I32_extend16_s(h), p)
		*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_extend16_s(q)
		*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_extend16_s(h - q*p + 1)
	}
	m.G0 = b + 16
	return
}
func Fn23668(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, n, o, p, h, q, i, j, d, k, r, s, t int32
	var l, u, v int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if 0 < f {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn21885(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if 0 < j {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn21885(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn21885(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	c = e + 12
	g = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if n&1 != 0 {
		goto h
	}
i:
	h = g - 1
	if h != 0 {
		c = c + 16
		g = h
		goto g
	}
	goto d
h:
	o = *(*int32)(unsafe.Add(b, uint32(c-8)))
	m.StepsLeft = a - 1
	Fn21885(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	d = i + 12
	k = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if r&1 != 0 {
		goto k
	}
b:
	l = k - 1
	if l != 0 {
		d = d + 16
		k = l
		goto j
	}
	goto f
k:
	s = *(*int32)(unsafe.Add(b, uint32(d-8)))
	m.StepsLeft = a - 1
	Fn21885(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, d, k, l, n, o, p, q, r int32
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
	c = Fn23437(m, l0, f, h, l7)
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
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23457(m, c, 11, l4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23457(m, c, 12, l5)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23457(m, c, 13, l6)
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
}
func Fn23921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var p, a, d, i, q, j, r, e, c, k, l, s, t, n, u, o int32
	var f, g, h, v int32
	p = m.G0
	a = p - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	if 12 <= uint32(l2) {
		goto c
	}
	c = l1
d:
	k = c & 3
	l = *(*int32)(unsafe.Add(b, uint32(l0)+640))
	if k|base.B2i32(c < l) == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if base.B2i32(l <= c)|k != 0 {
		g = o
		h = 57565860
		goto a
	}
	f = o
b:
	g = f
	h = 57565848
a:
	v = int32(*(*int8)(unsafe.Add(b, uint32(g+h))))
	m.G0 = a + 16
	return v
c:
	d = 12
	i = a + d
	if 0 <= l2 {
		goto f
	}
	j = 1
	r = base.I32_div_s(l2+j, d)
	e = r - j
g:
	if i != 0 {
		goto h
	}
i:
	c = e + l1
	goto d
f:
	q = base.I32_div_s(l2, d)
	e = q
	goto g
h:
	*(*int32)(unsafe.Add(b, uint32(i))) = l2 - d*e
	goto i
e:
	s = base.I32_rem_s(c, int32(100))
	if s != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+12))
	u = base.I32_rem_s(c, int32(400))
	if u == 0 {
		f = n
		goto b
	}
	g = n
	h = 57565860
	goto a
j:
	t = *(*int32)(unsafe.Add(b, uint32(a)+12))
	f = t
	goto b
}
func Fn24088(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, l, g, h, d, i, n, j, o, p, e, k, q, r, s int32
	var t, u, v, w int32
	f = 0
	if l0 != l1 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(v)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto d
e:
	m.StepsLeft = b - 1
	Fn21835(m, c+52)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < g {
		goto g
	}
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if q != 0 {
		goto i
	}
b:
	m.StepsLeft = b - 1
	Fn23075(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	h = g
	d = f
	i = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(n+d)))
	if j != 0 {
		goto k
	}
	e = h
l:
	k = i + 1
	if k < e {
		h = e
		d = d + 4
		i = k
		goto j
	}
	goto h
k:
	m.StepsLeft = b - 1
	Fn23075(m, j)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = p
	goto l
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn21885(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, e, c, t int32
	var u, v, d, w, x int32
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if int32(uint32(h)>>7) != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l&48 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if int32(uint32(q&64)>>6) != 0 {
		goto g
	}
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t != 0 {
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 1 {
		d = e
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = base.B2i32(v&112 == 0)
b:
	if d != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24216(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn24189(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = i | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	goto e
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	o = n | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(o)
	m.StepsLeft = b
	return
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = r | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(s)
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
}
func Fn24219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, e, d, f, o, p, q, r, s int32
	var g, h int64
	i = m.G0
	c = i - 112
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == 1 {
		goto c
	}
d:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(e)
	d = c + 24
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 36
	f = c + 84
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = e
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	m.StepsLeft = b - 1
	Fn24544(m, d, c+8, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24198(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q != 0 {
		goto e
	}
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn21885(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(n)
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn21885(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, o, p, j, c, d, e, k, q, f, l, g, h, n, r int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(b, uint32(i+l1<<3)))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(b, uint32(p)))
	c = l1
	d = o
	e = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = d >> 31
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j+(d^k-k)+l3+1))))
	f = i + 8 + c<<3
	l = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l + 1
	if l2 <= g {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	n = h >> 31
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j+(h^n-n)+l3+1))))
	if q == r {
		f = f + 8
		l = g
		goto c
	}
	c = g
	d = h
	e = e + 1
	goto b
a:
	m.StepsLeft = a
	return e + 1
	goto a
}
func Fn24327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, n, o, c, d, g, p, h, q, r, s, t, i int32
	var u, v, w, j, x, y, z int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if 0 < o {
		goto b
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v <= 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	j = *(*int32)(unsafe.Add(a, uint32(w+d)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, j, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	c = 0
	d = e
	g = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	h = p + c
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, h, l2+336)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	i = g + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if i < u {
		c = c + 12
		d = d + 4
		g = i
		goto g
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto e
}
func Fn24338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, k, r, l, n, o, g, s, p, q, z, A, B, C, D int32
	var E, F, h, G, t, H, I, J, K, L, N, u, c, e, i, O int32
	var v, w, P, Q, R, S, f, j, x, T, U, V, W, X, Y int32
	_, _ = V, X
	y = m.G0
	d = y - 80
	m.G0 = d
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if base.B2i32(k == 0)|base.B2i32(k != r) != 0 {
		p = k
		q = r
		goto e
	}
	l = l1 + 1
	n = 8695339
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if g == 0 {
		p = g
		q = o
		goto e
	}
	s = 1
	if g == o {
		l = l + s
		n = n + s
		goto i
	}
	p = g
	q = o
e:
	if p-q == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch z - 100 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	case 12:
		goto l
	}
a:
	m.StepsLeft = b - 1
	F = Fn25346(m, l1, l4)
	a = m.M
	b = m.StepsLeft
	h = F
c:
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < G {
		goto b
	}
	t = h << 6
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t+H)+4)))
	if I&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+76, l4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = L
	u = 8
	c = d + u
	e = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677816
	i = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if i == 0 {
		goto m
	}
	v = -1
	w = base.B2i32(e == v)
	if w&0|base.B2i32(e < v) != 0 {
		goto f
	}
	if w|0 != 0 {
		goto n
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i+e<<1))))
	if P != 0 {
		goto f
	}
	f = e
	j = 8
g:
	if f <= 1023 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	x = j | -32
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
h:
	T = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	V = Fn23030(m, U+t, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	X = Fn23022(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
b:
	m.G0 = d + 80
	m.StepsLeft = b
	return
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if C != 101 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if D != 114 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if E != 0 {
		goto a
	}
	h = 9
	goto c
k:
	m.StepsLeft = b - 1
	B = Fn26280(m, l1+1, 8559959)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto a
	}
	h = 10
	goto c
j:
	m.StepsLeft = b - 1
	A = Fn26280(m, l1+1, 8626308)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto a
	}
	h = 8
	goto c
d:
	m.StepsLeft = b
	return
m:
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(O)
	goto h
n:
	if e != -1 {
		f = e
		j = 8
		goto g
	}
	m.StepsLeft = b - 1
	R = Fn23271(m, i)
	a = m.M
	b = m.StepsLeft
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = R
	j = S
	goto g
f:
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto h
o:
	x = j&31 | f<<5
	goto p
}
func Fn24440(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, p, e, q, r, c, f, s, j, t, u, v, g, w, k, l int32
	var x, y, z, n, A, d, h, B, o, C, D, E, F, G, H int32
	i = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch r {
	case 0, 3:
		goto h
	case 1, 4:
		goto i
	case 2:
		j = i
		goto f
	case 5, 6:
		goto j
	case 7, 8:
		goto k
	default:
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	g = l0 + 264
	m.StepsLeft = b - 1
	Fn24478(m, q, 1, j, t, u, v, 0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = l0 + 8
	l = e + 12
	m.StepsLeft = b - 1
	x = Fn24148(m, g, k, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch A {
	case 0, 3:
		goto m
	case 1, 4:
		goto n
	case 2:
		o = n
		goto g
	case 5, 6:
		goto o
	case 7, 8:
		goto p
	default:
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto l
d:
	s = *(*int32)(unsafe.Add(a, uint32(f+c<<2)))
	j = s
	goto f
k:
	if 4 <= uint32(c) {
		goto a
	}
	f = 57581988
	goto d
j:
	if 4 <= uint32(c) {
		goto a
	}
	f = 57581972
	goto d
i:
	if 4 <= uint32(c) {
		goto a
	}
	f = 57581956
	goto d
h:
	if 4 <= uint32(c) {
		goto a
	}
	f = 57581940
	goto d
b:
	m.StepsLeft = b
	return 0
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	m.StepsLeft = b - 1
	Fn24478(m, z, n, o, C, D, E, 0, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn24148(m, g, k, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.G0 = e + 16
	m.StepsLeft = b
	return G + x
g:
	goto q
e:
	B = *(*int32)(unsafe.Add(a, uint32(h+d<<2)))
	o = B
	goto g
p:
	if 4 <= uint32(d) {
		goto c
	}
	h = 57581988
	goto e
o:
	if 4 <= uint32(d) {
		goto c
	}
	h = 57581972
	goto e
n:
	if 4 <= uint32(d) {
		goto c
	}
	h = 57581956
	goto e
m:
	if 4 <= uint32(d) {
		goto c
	}
	h = 57581940
	goto e
}
func Fn24488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, c, d, f, g, h int32
	var i, j, k, l int64
	b = l2
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 9 {
		i = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
		j = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		l = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = l
		return
	}
	if uint32(b-1) <= 998 {
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		d = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
		*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(b)
		*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4
		f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+21)) = uint16(f)
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
		*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(g)
		h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 65810
	return
}
func Fn24586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, g, j, h, k, e, l, n, o, p, c, q, r, s, t int32
	var u, f int32
	_ = n
	d = 0
	i = m.G0
	g = i - 208
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	h = Fn21989(m, g+4, j, d, d, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn24573(m, h, 1, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn21985(m, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		f = d
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn21883(m, 20)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 57585052
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 1
	f = c
b:
	m.G0 = g + 208
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	if e == 0 {
		f = d
		goto b
	}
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
	f = d
	goto b
}
func Fn24599(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_, _, _, _, _, _, _, _, _, _, _, _ = d, f, h, j, l, o, q, s, u, w, y, A
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57585704
	m.StepsLeft = a - 1
	Fn21835(m, l0+784)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn23022(m, l0+720)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn23022(m, l0+656)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn23022(m, l0+592)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn23022(m, l0+528)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn23022(m, l0+464)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn23022(m, l0+400)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn23022(m, l0+336)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn23022(m, l0+272)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn23022(m, l0+208)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn23022(m, l0+144)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn23022(m, l0+76)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn23022(m, l0+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = a
		return l0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn24600(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _, _, _, _, _, _, _, _, _ = d, f, h, j, l, o, q, s, u, w, y, A
	*(*int32)(unsafe.Add(b, uint32(l0))) = 57585704
	m.StepsLeft = a - 1
	Fn21835(m, l0+784)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn23022(m, l0+720)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn23022(m, l0+656)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn23022(m, l0+592)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn23022(m, l0+528)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn23022(m, l0+464)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn23022(m, l0+400)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn23022(m, l0+336)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn23022(m, l0+272)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn23022(m, l0+208)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn23022(m, l0+144)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn23022(m, l0+76)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn23022(m, l0+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn23075(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn24610(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, n, g, h, e, f, i, j, o, p, q, k, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(c < l)|base.B2i32(c <= 0) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn21883(m, c<<3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < h {
		goto d
	}
	e = h
e:
	f = c << 1
	if e < f {
		goto f
	}
	i = f
g:
	j = i << 2
	if j != 0 {
		goto h
	}
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if o != 0 {
		goto j
	}
c:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(r+k<<2))) = l1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	e = c
	goto e
f:
	i = e
	goto g
h:
	base.MemoryCopy(m, d, g, j)
	goto i
j:
	m.StepsLeft = b - 1
	Fn21885(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn24611(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, n, g, h, e, f, i, j, o, p, q, k, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(c < l)|base.B2i32(c <= 0) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn21883(m, c<<3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < h {
		goto d
	}
	e = h
e:
	f = c << 1
	if e < f {
		goto f
	}
	i = f
g:
	j = i << 2
	if j != 0 {
		goto h
	}
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if o != 0 {
		goto j
	}
c:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(r+k<<2))) = l1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	e = c
	goto e
f:
	i = e
	goto g
h:
	base.MemoryCopy(m, d, g, j)
	goto i
j:
	m.StepsLeft = b - 1
	Fn21885(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn24640(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, n, g, h, e, f, i, j, o, p, q, k, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(c < l)|base.B2i32(c <= 0) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn21883(m, c<<3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c < h {
		goto d
	}
	e = h
e:
	f = c << 1
	if e < f {
		goto f
	}
	i = f
g:
	j = i << 2
	if j != 0 {
		goto h
	}
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if o != 0 {
		goto j
	}
c:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(r+k<<2))) = l1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	e = c
	goto e
f:
	i = e
	goto g
h:
	base.MemoryCopy(m, d, g, j)
	goto i
j:
	m.StepsLeft = b - 1
	Fn21885(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn24648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, j, d, k, l, n, o int32
	_ = l
	c = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if c&64 != 0 {
		goto d
	}
	if c&128 != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.B2i32(h == 0) == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if base.B2i32(i&1 == 0)|l2&16 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn23850(m, l1, math.Float64frombits(uint64(0x8000000000000000)))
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
	Fn23850(m, l1, math.Float64frombits(uint64(0x7ff8000000000000)))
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
	if c&1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn23850(m, l1, math.Float64frombits(uint64(0x7ff0000000000000)))
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn23850(m, l1, math.Float64frombits(uint64(0xfff0000000000000)))
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	d = Fn21883(m, 64)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
c:
	m.StepsLeft = a - 1
	Fn23858(m, l1, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	l = Fn24182(m, d, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var g, h, r, c int64
	var s, b, t, e, i, u, j, v, d, k, w, f, l, n, o, x int32
	var y, p, q int32
	g = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		c = g
		goto a
	}
	if 12 <= uint32(l2) {
		goto b
	}
	f = l1
c:
	l = f << 3
	n = l + 21
	o = 33
	if 0 <= n {
		goto d
	}
	y = base.I32_div_s(l+22, o)
	p = y - 1
e:
	h = base.I64_extend_i32_s(p) + base.I64_extend_i32_s(f)*365 + 1947954
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		c = h
		goto a
	}
	r = int64(*(*int16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[190]))))
	c = h + r
a:
	m.G0 = b + 16
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = g
	goto a
b:
	e = 12
	i = b + 8
	if 0 <= l2 {
		goto g
	}
	j = 1
	v = base.I32_div_s(l2+j, e)
	d = v - j
h:
	if i != 0 {
		goto i
	}
j:
	k = l1 + d
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	if base.B2i32(d < 0)^base.B2i32(k < l1) != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = w
	goto c
g:
	u = base.I32_div_s(l2, e)
	d = u
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = l2 - e*d
	goto j
d:
	x = base.I32_div_s(n, o)
	p = x
	goto e
}
func Fn24748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, e, f, l, d, g, h, i, n, o, j, p int32
	m.StepsLeft = c - 1
	b = Fn21883(m, 52)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return
	}
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
		d = l1 + 12
		if e == d {
			g = 12
			h = b + g
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			i = f * g
			if i == 0 {
			} else {
				base.MemoryCopy(m, h, d, i)
			}
		} else {
			n = 0
			*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(n)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 3
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		o = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
		m.StepsLeft = c
		return
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p <= j {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	} else {
	}
	m.StepsLeft = c
	return
}
func Fn24840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, p, q, f, g, r, h, s, t, u, v, i, c int32
	var w, x, y, j, z, A, B, C, D, E, k, l int32
	_, _ = o, D
	n = m.G0
	d = n + -64
	m.G0 = d
	e = l0 + 12
	m.StepsLeft = a - 1
	o = Fn23028(m, e, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	f = int32(*(*int16)(unsafe.Add(b, uint32(l0)+16)))
	if f < 0 {
		goto c
	}
	g = f >> 5
d:
	m.StepsLeft = a - 1
	Fn23064(m, e, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 192
	if l4&h != h {
		goto e
	}
	switch l4&15 - 10 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 3:
		i = -1
		goto h
	}
e:
	i = l4
h:
	c = i
b:
	if c&207 == 201 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	j = Fn23016(m, d, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn23033(m, j, l3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn22940(m, y, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn23022(m, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if k&1 != 0 {
		goto k
	}
	l = k & 30
l:
	*(*uint16)(unsafe.Add(b, uint32(l0)+16)) = uint16(l)
	m.G0 = d - -64
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	g = q
	goto d
g:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	c = v
	goto b
f:
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(b, uint32(s+int32(uint32(l4)>>11)&2097148)))
	c = t
	goto b
i:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn24839(m, l0, l3, w+int32(uint32(c)>>12)&1048574+4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
k:
	l = 2
	goto l
}
func Fn24882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, O, s, P, Q, R, S, T, t, U, V, W, u, g, e, d int32
	var X, Y, v, Z, w, aa, x, n, ab, o, y, ac, z, ad, p, ae int32
	var af, A, ag, B, k, C, i, ah, j, ai, D, aj, ak, E, al, am int32
	var F, an, ao, G, ap, aq, H, c, l, I, J, ar, as, at, au, q int32
	var r, K, L, N, av, aw, ax, ay, f int32
	h = 0
	if l0 == l1 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 4
	P = *(*int32)(unsafe.Add(a, uint32(O-s)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R-s)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if base.B2i32(Q == T) == 0 {
		f = h
		goto b
	}
	t = 320
	U = *(*int32)(unsafe.Add(a, uint32(l1+t)+32))
	V = *(*int32)(unsafe.Add(a, uint32(l0+t)+32))
	m.StepsLeft = b - 1
	W = Fn26280(m, U, V)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(W == 0) == 0 {
		f = h
		goto b
	}
	u = 524
	g = l0 + u
	e = l1 + u
	d = 0
	if g == e {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if X != Y {
		c = d
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if v&1 != 0 {
		goto f
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if w&1 != 0 {
		c = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x = base.I32_extend16_s(v)
	if x < 0 {
		goto g
	}
	n = x >> 5
h:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = base.I32_extend16_s(w)
	if o < 0 {
		goto i
	}
	y = o >> 5
j:
	if n != y {
		c = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o&2 != 0 {
		goto k
	}
	z = ac
l:
	m.StepsLeft = b - 1
	ad = Fn23034(m, l0+532, z, n)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		c = d
		goto a
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(g)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if p != ae {
		c = d
		goto a
	}
	if p <= 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+72))
	A = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+72))
	B = *(*int32)(unsafe.Add(a, uint32(ag)))
	k = 0
	C = p
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != B {
		goto o
	}
p:
	H = C - 1
	if H != 0 {
		k = k + 16
		C = H
		goto n
	}
c:
	c = 1
a:
	if c == 0 {
		f = h
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+624))
	if base.B2i32(l == I) == base.B2i32(J != I) {
		f = h
		goto b
	}
	if l != 0 {
		goto q
	}
r:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	r = 0
	K = base.B2i32(q == r)
	L = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	N = base.B2i32(L == r)
	if K|N != 0 {
		f = base.B2i32(K^N == r)
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m.StepsLeft = b - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, q, L)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	f = ax
b:
	m.StepsLeft = b
	return f
e:
	m.StepsLeft = b
	return 1
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if Z&1 != 0 {
		goto m
	}
	c = d
	goto a
g:
	n = aa
	goto h
i:
	y = ab
	goto j
k:
	z = l1 + 538
	goto l
o:
	i = k + B
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	j = k + A
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if ah != ai {
		c = d
		goto a
	}
	D = 4
	aj = *(*int32)(unsafe.Add(a, uint32(i+D)))
	ak = *(*int32)(unsafe.Add(a, uint32(j+D)))
	if aj != ak {
		c = d
		goto a
	}
	E = 8
	al = int32(*(*uint16)(unsafe.Add(a, uint32(i+E))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j+E))))
	if al != am {
		c = d
		goto a
	}
	F = 10
	an = int32(*(*uint16)(unsafe.Add(a, uint32(i+F))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(j+F))))
	if an != ao {
		c = d
		goto a
	}
	G = 12
	ap = *(*int32)(unsafe.Add(a, uint32(i+G)))
	aq = *(*int32)(unsafe.Add(a, uint32(j+G)))
	if ap != aq {
		c = d
		goto a
	}
	goto p
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l, J)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	if at == 0 {
		f = h
		goto b
	}
	goto r
d:
	m.StepsLeft = b
	return 0
}
func Fn24946(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, f int32
	var e, l int64
	c = 0
	e = 0
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	l = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 57597936
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	m.StepsLeft = b - 1
	Fn24947(m, l0, l1, d+12)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 <= k {
		f = 56
		base.MemoryCopy(m, l0+f, l1+f, int32(768))
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return l0
}
func Fn24974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, o, p, d, q, r, s, t, u, e, v, f, w int32
	var g, x, y, z, h, A, i, B, C, j int32
	_, _ = t, B
	k = m.G0
	c = k - 208
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+24))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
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
	d = Fn21987(m, c+4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+44))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l1, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn25632(m, d, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	w = *(*int32)(unsafe.Add(b, uint32(l3)))
	if w <= f {
		goto c
	}
d:
	if e == 0 {
		i = f
		goto e
	}
	h = f
f:
	m.StepsLeft = a - 1
	Fn23404(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = h
e:
	m.StepsLeft = a - 1
	B = Fn21985(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = i
g:
	m.G0 = c + 208
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
b:
	j = 0
	goto g
h:
	m.StepsLeft = a - 1
	y = Fn25182(m, g, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto f
c:
	m.StepsLeft = a - 1
	g = Fn21883(m, 232)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	goto d
}
func Fn24976(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, k, l, c, f, g, h, e, n, o, p, i int32
	d = *(*int32)(unsafe.Add(b, _consts[191]))
	if d != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, _consts[192])) = 0
	c = *(*int32)(unsafe.Add(b, _consts[193]))
	if c != 0 {
		goto e
	}
f:
	i = 0
	*(*int32)(unsafe.Add(b, _consts[194])) = i
	*(*int32)(unsafe.Add(b, _consts[195])) = i
	m.StepsLeft = a
	return 1
c:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	m.T0[k].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(b, _consts[191])) = 0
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
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[193])) = 0
	goto f
g:
	h = 204
	e = g*h + c - h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	n = Fn21985(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != n {
		e = e - 204
		goto h
	}
	goto b
	goto b
}
func Fn25108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, h, r, s, i, j, k, t, e, f, u, g, c, l, d int32
	var n, v, w, o, x, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+132))
	m.StepsLeft = b - 1
	h = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if l1|base.B2i32(h == 256) != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if i < 0 {
		goto e
	}
	j = i >> 5
f:
	if j <= 0 {
		goto a
	}
	k = 0
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if e < k {
		goto g
	}
	f = e >> 5
h:
	if uint32(f) <= uint32(k) {
		d = 65535
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e&2 != 0 {
		goto i
	}
	g = u
j:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(g+0))))
	if c&63488 != 55296 {
		d = c
		goto b
	}
	if c&1024 == 0 {
		goto k
	}
	d = c
b:
	n = d
l:
	m.StepsLeft = b - 1
	v = Fn26474(m, n, 2)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	if o == 0 {
		goto a
	}
	switch h - 258 {
	case 0:
		goto c
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	j = s
	goto f
g:
	f = t
	goto h
i:
	g = l2 + 6
	goto j
k:
	if 1 == f {
		d = c
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if l&64512 != 56320 {
		d = c
		goto b
	}
	n = c<<10 + l - 56613888
	goto l
c:
	m.StepsLeft = b - 1
	Fn23219(m, l2, o, l0+368, 768)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto a
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+670)))
	if y == 0 {
		goto a
	}
	goto c
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+669)))
	if x != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn25330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, k, l, d, g, h, n, i, e, o, p, q, r, s int32
	var t int64
	_ = r
	f = 0
	j = m.G0
	c = j - 80
	m.G0 = c
	k = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(k)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 25677816
	l = int32(*(*uint16)(unsafe.Add(b, _consts[196])))
	if l != 0 {
		goto b
	}
	i = f
c:
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 57604320
	t = *(*int64)(unsafe.Add(b, uint32(c)+72))
	*(*int64)(unsafe.Add(b, uint32(c))) = t
	e = c + 8
	m.StepsLeft = a - 1
	Fn23061(m, e, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+732))
	m.StepsLeft = a - 1
	Fn25328(m, l0+336, l1, e, p+512, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn23022(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = a
	return l1
b:
	d = 57604322
	g = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = g + 1
	n = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if n != 0 {
		d = d + 2
		g = h
		goto d
	}
	i = h
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn25332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, c, k, l, n, d, g, h, o, i, e, p, q, r, s int32
	var t int64
	_ = r
	f = 0
	j = m.G0
	c = j - 80
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+732))
	l = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(l)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 25677816
	n = int32(*(*uint16)(unsafe.Add(b, _consts[196])))
	if n != 0 {
		goto b
	}
	i = f
c:
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 57604320
	t = *(*int64)(unsafe.Add(b, uint32(c)+72))
	*(*int64)(unsafe.Add(b, uint32(c))) = t
	e = c + 8
	m.StepsLeft = a - 1
	Fn23061(m, e, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn25328(m, l1, l0+336, k+512, e, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn23022(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = a
	return
b:
	d = 57604322
	g = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = g + 1
	o = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if o != 0 {
		d = d + 2
		g = h
		goto d
	}
	i = h
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn25350(m *base.Module, l0 int32) {
	a := m.M
	var c, d, x, g, l, y, n, h, z, A, i, j, B, k, o, b int32
	var p, q, r, e, s, C, f, t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if g < 0 {
		goto c
	}
	l = g >> 5
d:
	if uint32(l) <= uint32(c) {
		f = 65535
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g&2 != 0 {
		goto e
	}
	n = y
f:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+n))))
	if h&64512 != 55296 {
		f = h
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z <= c+1 {
		f = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if i < 0 {
		goto g
	}
	j = i >> 5
h:
	if uint32(j) <= uint32(c) {
		e = 65535
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&2 != 0 {
		goto i
	}
	k = B
j:
	o = k + c<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if b&63488 != 55296 {
		e = b
		goto a
	}
	if b&1024 == 0 {
		goto k
	}
	if c <= 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = s
	v = C
m:
	if uint32(u) < 65536 {
		goto n
	}
	w = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + v
	return
b:
	if f&63488 == 55296 {
		goto p
	}
	t = f
q:
	u = t
	v = c
	goto m
c:
	l = x
	goto d
e:
	n = d + 6
	goto f
g:
	j = A
	goto h
i:
	k = d + 6
	goto j
k:
	p = c + 1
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
p:
	t = -1
	goto q
n:
	w = 1
	goto o
}
func Fn25540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, n, o, p, q, r, s, t, e, u, f, v int32
	var g, h, w, i, x, y int32
	_ = s
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn23005(m, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(l) < 32 {
		goto a
	}
	d = 75680700
	n = *(*int32)(unsafe.Add(a, _consts[197]))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[197]))
	if o != 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	if p == 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[197]))
	if r != 0 {
		goto c
	}
	s = 75677140
	t = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[199])) = d
	*(*int32)(unsafe.Add(a, _consts[200])) = t
	*(*int32)(unsafe.Add(a, _consts[197])) = d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	e = Fn25531(m, l0, l1, c+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(e == f)|base.B2i32(f < v)|base.B2i32(base.I32_popcnt(l2) != 1) != 0 {
		goto a
	}
	g = base.I32_ctz(l2)
	if 6 < uint32(g) {
		goto a
	}
	h = 2
	w = *(*int32)(unsafe.Add(a, uint32(g<<(uint(h)%32))+uint32(_consts[201])))
	i = *(*int32)(unsafe.Add(a, uint32(e+w<<(uint(h)%32))))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	Fn23015(m, l3, 1, c+8, -1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l3
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn22550(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(q)
	goto e
}
func Fn25541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, n, o, p, q, r, s, t, e, u, f, v int32
	var g, h, w, i, x, y int32
	_ = s
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn23005(m, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(l) < 32 {
		goto a
	}
	d = 75680700
	n = *(*int32)(unsafe.Add(a, _consts[197]))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[197]))
	if o != 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	if p == 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[197]))
	if r != 0 {
		goto c
	}
	s = 75677140
	t = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[199])) = d
	*(*int32)(unsafe.Add(a, _consts[200])) = t
	*(*int32)(unsafe.Add(a, _consts[197])) = d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	e = Fn25530(m, l0, l1, c+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(e == f)|base.B2i32(f < v)|base.B2i32(base.I32_popcnt(l2) != 1) != 0 {
		goto a
	}
	g = base.I32_ctz(l2)
	if 6 < uint32(g) {
		goto a
	}
	h = 2
	w = *(*int32)(unsafe.Add(a, uint32(g<<(uint(h)%32))+uint32(_consts[201])))
	i = *(*int32)(unsafe.Add(a, uint32(e+w<<(uint(h)%32))))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	Fn23015(m, l3, 1, c+8, -1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l3
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn22550(m, 28, 14844)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[198])) = uint8(q)
	goto e
}
func Fn25763(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var b, u, l, v, w, x, y, z, f, A, B, C, D, E, F, G int32
	var H, I, g, h, i, n, o, c, p, J, j, k, q, r, K, L int32
	var N, O, P, Q, R, S, e int32
	var s, t int64
	b = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 4
	v = *(*int32)(unsafe.Add(a, uint32(u-l)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x-l)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if w != z {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f != A {
		c = b
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	if B != C {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if D != E {
		c = b
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+372)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+372)))
	if F != G {
		c = b
		goto a
	}
	if f <= 0 {
		c = 1
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = I
	h = H
	i = f - 1
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	s = *(*int64)(unsafe.Add(a, uint32(g)))
	t = *(*int64)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(s == t)
	if s != t {
		c = n
		goto a
	}
	o = 8
	if i != 0 {
		g = g + o
		h = h + o
		i = i - 1
		goto d
	}
	c = n
a:
	if c == 0 {
		e = b
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+472)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+472)))
	if p != J {
		e = b
		goto b
	}
	if p == 0 {
		goto e
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	m.StepsLeft = d
	return base.B2i32(K-L == N-O)
b:
	m.StepsLeft = d
	return e
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+388))
	if k-P != r-Q {
		e = b
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	e = base.B2i32(R-j == S-q)
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+376))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+392))
	if base.B2i32(j == k) == base.B2i32(q != r) {
		e = b
		goto b
	}
	if j != k {
		goto f
	}
	goto c
	goto c
}
func Fn25871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, p, h, q, r, i, s, t, u, j, v, k, l, n int32
	var w, e, f, o, x int32
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	d = g
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(p) <= uint32(c) {
		e = d
		f = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+16))
	m.StepsLeft = a - 1
	i = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(i)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+8))
	m.StepsLeft = a - 1
	j = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if j == 2 {
		goto d
	}
	n = 0
	if base.B2i32(l4 == n)|base.B2i32(j != 1) == n {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)))
	e = w
	f = c
a:
	o = 0
	if base.B2i32(l4 == o)|base.B2i32(l3 != e) == o {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(x) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
d:
	k = c + 1
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d != l {
		d = l
		c = k
		goto c
	}
	e = d
	f = k
	goto a
e:
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a
	return 1
g:
	m.StepsLeft = a
	return 2
}
func Fn25872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, c, p, h, q, r, i, s, t, u, j, v, k, l, n int32
	var w, e, f, o, x int32
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	d = g
	c = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(p) <= uint32(c) {
		e = d
		f = c
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+16))
	m.StepsLeft = a - 1
	i = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(i)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+8))
	m.StepsLeft = a - 1
	j = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if j == 2 {
		goto d
	}
	n = 0
	if base.B2i32(l4 == n)|base.B2i32(j != 1) == n {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)))
	e = w
	f = c
a:
	o = 0
	if base.B2i32(l4 == o)|base.B2i32(l3 != e) == o {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(x) <= uint32(f) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
d:
	k = c + 1
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d != l {
		d = l
		c = k
		goto c
	}
	e = d
	f = k
	goto a
e:
	m.StepsLeft = a
	return 1
f:
	m.StepsLeft = a
	return 1
g:
	m.StepsLeft = a
	return 2
}
func Fn25916(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, l, g, n, h, d, o, e, i, p, j, q, r, k, s int32
	var t, u, v, w int32
	_ = t
	c = l0 + 68
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if f&1 != 0 {
		goto d
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if g&1 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = base.I32_extend16_s(f)
	if h < 0 {
		goto e
	}
	d = h >> 5
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = base.I32_extend16_s(g)
	if e < 0 {
		goto g
	}
	i = e >> 5
h:
	if d != i {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e&2 != 0 {
		goto i
	}
	j = p
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if r&2 != 0 {
		goto k
	}
	k = q
l:
	m.StepsLeft = b - 1
	s = Fn26274(m, k, j, d<<1)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	t = Fn23028(m, c, l0+4)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(base.B2i32(v != 0))
	m.StepsLeft = b - 1
	Fn25917(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l&1 == 0 {
		goto a
	}
	goto b
e:
	d = n
	goto f
g:
	i = o
	goto h
i:
	j = l0 + 10
	goto j
k:
	k = l0 + 74
	goto l
c:
	m.StepsLeft = b
	return
}
func Fn25925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, f, g, l, n, e, o, p, q, r, s int32
	var t int32
	_, _ = q, s
	h = m.G0
	c = h - 144
	m.G0 = c
	i = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+84)) = uint16(i)
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 25677816
	m.StepsLeft = a - 1
	d = Fn23016(m, c+16, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(d)+4)))
	if f < 0 {
		goto b
	}
	g = f >> 5
c:
	if g == 0 {
		goto d
	}
e:
	e = c + 80
	m.StepsLeft = a - 1
	Fn25802(m, l1, l2, l3, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn25923(m, l0, e, d, l2, l3, l4, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn23022(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn23022(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.G0 = c + 144
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	g = k
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 57614948
	m.StepsLeft = a - 1
	Fn23015(m, d, 1, c+12, 3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	goto e
}
func Fn26006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, d, e, c, f, n, o, p, q, g, r, s int32
	var t int32
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+32))
	m.StepsLeft = b - 1
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < d {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c < e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f < c {
		goto a
	}
	if f <= k {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	if c != 0 {
		goto f
	}
d:
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, l2, g, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+36))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, c-1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p&64512 == 55296 {
		goto b
	}
	goto d
	goto d
}
func Fn26047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, c, i, j, k, l, n, d, e, o, p, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if f == h {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if j != k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != l2 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = i
	m.StepsLeft = b
	return
a:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c + d
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
}
func Fn26115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, f, g, l, c, n, o, h, p, i, j int32
	k = m.G0
	d = k - 16
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn26107(m, l0, d+12, 75681456, 75681460, 1)
	b = m.M
	a = m.StepsLeft
	f = -1
	if e == f {
		*(*int32)(unsafe.Add(b, _consts[97])) = 44
		j = f
	} else {
		g = *(*int32)(unsafe.Add(b, _consts[133]))
		l = m.G0
		c = l - 16
		m.G0 = c
		m.StepsLeft = a - 1
		n = Fn26287(m, g)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		o = m.Wasi_snapshot_preview1.Path_readlink(m, e, g, n, l1, l2, c+12)
		b = m.M
		a = m.StepsLeft
		h = o & 65535
		if h != 0 {
			*(*int32)(unsafe.Add(b, _consts[97])) = h
			i = -1
		} else {
			p = *(*int32)(unsafe.Add(b, uint32(c)+12))
			i = p
		}
		m.G0 = c + 16
		j = i
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return j
}
func Fn26140(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, d, e, h, i int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[202])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	b = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, uint32(l0)+65)) = b
	c = *(*int32)(unsafe.Add(a, _consts[205]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	d = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, uint32(l0)+130)) = d
	e = int32(*(*uint16)(unsafe.Add(a, _consts[207])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+134)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+195)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+199)) = uint16(e)
	h = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(l0)+263)) = h
	i = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+325)) = b
	return 0
}
func Fn26143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, c, R, q, S, y, z, f, j, A, B, h, l, r, C, T int32
	var D, E, F, s, n, U, V, W, d, t, X, u, Y, G, H, g int32
	var k, I, J, i, o, v, K, Z, L, N, O, w, p, aa, ab, ac int32
	var e, x, ad, ae, af int32
	var ag, ah, P int64
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	q = R + 131072
	if q == 14 {
		goto i
	}
	z = 65535
	f = q & z
	j = q >> 16
	if base.B2i32(f != z)|base.B2i32(5 < j) == 0 {
		goto j
	}
	h = 9104388
	switch j - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		d = h
	case 3:
		goto m
	case 4:
		goto n
	}
a:
	t = d
e:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = X + 131086
	if u == 14 {
		goto o
	}
	H = 65535
	g = u & H
	k = u >> 16
	if base.B2i32(g != H)|base.B2i32(5 < k) == 0 {
		goto p
	}
	i = 9104388
	switch k - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		e = i
	case 3:
		goto s
	case 4:
		goto t
	}
b:
	x = e
f:
	ag = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	ah = *(*int64)(unsafe.Add(b, uint32(l0)))
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c+24))) = ad + 1900
	P = 32
	*(*int64)(unsafe.Add(b, uint32(c+16))) = base.I64_rotl(ah, P)
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(b, uint32(c))) = t
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_rotl(ag, P)
	m.StepsLeft = a - 1
	ae = Fn26252(m, l1, 26, 9085192, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto u
	}
	if 26 <= ae {
		goto v
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return l1
i:
	S = *(*int32)(unsafe.Add(b, _consts[210]))
	if S != 0 {
		goto w
	}
	y = 8896868
x:
	t = y
	goto e
w:
	y = 8954809
	goto x
j:
	A = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[210])))
	if A != 0 {
		goto y
	}
	B = 8924470
z:
	t = B
	goto e
y:
	B = A + 8
	goto z
g:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U == 0 {
		d = n
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[210])))
	m.StepsLeft = a - 1
	W = Fn26171(m, n, V)
	b = m.M
	a = m.StepsLeft
	d = W
	goto a
c:
	if f != 0 {
		goto A
	}
	s = l
B:
	if j == 1 {
		d = s
		goto a
	}
	n = s
	goto g
n:
	if 3 < uint32(f) {
		d = h
		goto a
	}
	l = 57622736
	goto c
m:
	if f == 0 {
		n = h
		goto g
	}
	d = h
	goto a
l:
	if 49 < uint32(f) {
		d = h
		goto a
	}
	l = 57622416
	goto c
k:
	if 1 < uint32(f) {
		d = h
		goto a
	}
	l = 57622400
	goto c
A:
	r = l
	C = f
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn26287(m, r)
	b = m.M
	a = m.StepsLeft
	D = 1
	E = T + r + D
	F = C - D
	if F != 0 {
		r = E
		C = F
		goto C
	}
	s = E
	goto B
o:
	Y = *(*int32)(unsafe.Add(b, _consts[210]))
	if Y != 0 {
		goto D
	}
	G = 8896868
E:
	x = G
	goto f
D:
	G = 8954809
	goto E
p:
	I = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[210])))
	if I != 0 {
		goto F
	}
	J = 8924470
G:
	x = J
	goto f
F:
	J = I + 8
	goto G
h:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aa == 0 {
		e = p
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[210])))
	m.StepsLeft = a - 1
	ac = Fn26171(m, p, ab)
	b = m.M
	a = m.StepsLeft
	e = ac
	goto b
d:
	if g != 0 {
		goto H
	}
	w = o
I:
	if k == 1 {
		e = w
		goto b
	}
	p = w
	goto h
t:
	if 3 < uint32(g) {
		e = i
		goto b
	}
	o = 57622736
	goto d
s:
	if g == 0 {
		p = i
		goto h
	}
	e = i
	goto b
r:
	if 49 < uint32(g) {
		e = i
		goto b
	}
	o = 57622416
	goto d
q:
	if 1 < uint32(g) {
		e = i
		goto b
	}
	o = 57622400
	goto d
H:
	v = o
	K = g
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Z = Fn26287(m, v)
	b = m.M
	a = m.StepsLeft
	L = 1
	N = Z + v + L
	O = K - L
	if O != 0 {
		v = N
		K = O
		goto J
	}
	w = N
	goto I
u:
	m.StepsLeft = a
	return 0
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn26244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, c, l, f, g, e, o, p, q, h, r, n int32
	i = *(*int32)(unsafe.Add(b, uint32(l2)+60))
	*(*int32)(unsafe.Add(b, uint32(l2)+60)) = i - 1 | i
	d = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d == j {
		goto c
	}
	k = j - d
	if uint32(k) < uint32(l1) {
		goto d
	}
	c = l1
e:
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = c + d
	l = l0 + c
	f = l1 - c
h:
	if f != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return l1
c:
	l = l0
	f = l1
	goto h
d:
	c = k
	goto e
f:
	base.MemoryCopy(m, l0, d, c)
	goto g
i:
	g = l
	e = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn26226(m, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
b:
	m.StepsLeft = a
	return l1 - e
m:
	n = e - h
	if n != 0 {
		g = g + h
		e = n
		goto k
	}
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	q = *(*int32)(unsafe.Add(b, uint32(l2)+28))
	m.StepsLeft = a - 1
	h = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l2, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	goto b
	goto b
}
func Fn26245(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, e, i, j, k, l, n, o, p int32
	var c, q int64
	_ = j
	if 3 <= uint32(l2) {
		goto d
	}
	if l2 != 1 {
		c = l1
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		c = l1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = l1 - base.I64_extend_i32_s(d-f)
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == h {
		goto b
	}
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
d:
	*(*int32)(unsafe.Add(a, _consts[97])) = 28
	m.StepsLeft = b
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	q = m.T0[n].(func(*base.Module, int32, int64, int32) int64)(m, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if q < 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p & -17
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return -1
}
func Fn26261(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var c, b, d, h, i, j, w, k, l, n, o, p, e, q, r, s int32
	var t, x, u, f, v int32
	c = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = c + 1
	d = int32(*(*int8)(unsafe.Add(g, uint32(c))))
	h = d & 255
	if base.B2i32(h == 32)|base.B2i32(4294967290 < uint32(d-14)) != 0 {
		c = b
		goto b
	}
	i = 1
	switch h - 43 {
	case 0:
		j = i
		goto a
	default:
	case 2:
		goto c
	}
	k = b - 1
	l = d
	n = i
d:
	o = 0
	p = l - 48
	if uint32(p) <= 9 {
		goto e
	}
	f = o
f:
	if n != 0 {
		goto g
	}
	v = f
h:
	m.StepsLeft = a
	return v
a:
	w = int32(*(*int8)(unsafe.Add(g, uint32(b))))
	k = b
	l = w
	n = j
	goto d
c:
	j = 0
	goto a
e:
	e = k + 1
	q = p
	r = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 10
	t = r*s - q
	x = int32(*(*int8)(unsafe.Add(g, uint32(e))))
	u = x - 48
	if uint32(u) < uint32(s) {
		e = e + 1
		q = u
		r = t
		goto i
	}
	f = t
	goto f
g:
	v = 0 - f
	goto h
}
func Fn26262(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	g := m.M
	var h, i, j, c, k int64
	var d, b, e, l, n, o, v, p, q, r, s, f, t, w, u int32
	h = 0
	d = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = d + 1
	e = int32(*(*int8)(unsafe.Add(g, uint32(d))))
	l = e & 255
	if base.B2i32(l == 32)|base.B2i32(4294967290 < uint32(e-14)) != 0 {
		d = b
		goto b
	}
	n = 1
	switch l - 43 {
	case 0:
		o = n
		goto a
	default:
	case 2:
		goto c
	}
	p = b - 1
	q = e
	r = n
d:
	s = q - 48
	if uint32(s) <= 9 {
		goto e
	}
	c = h
f:
	if r != 0 {
		goto g
	}
	k = c
h:
	m.StepsLeft = a
	return k
a:
	v = int32(*(*int8)(unsafe.Add(g, uint32(b))))
	p = b
	q = v
	r = o
	goto d
c:
	o = 0
	goto a
e:
	f = p + 1
	t = s
	i = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i*10 - base.I64_extend_i32_u(t)
	w = int32(*(*int8)(unsafe.Add(g, uint32(f))))
	u = w - 48
	if uint32(u) < 10 {
		f = f + 1
		t = u
		i = j
		goto i
	}
	c = j
	goto f
g:
	k = 0 - c
	goto h
}
func Fn26274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn26327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, l, e, f, n, g, h, o, p, q, i, r, j, s, t int32
	var u, v, w, x, k, y int32
	_ = w
	c = *(*int32)(unsafe.Add(a, _consts[211]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn26279(m, c, l6)
	a = m.M
	b = m.StepsLeft
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == l6&255 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
g:
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[212]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, l4, h, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	w = Fn11470(m, 75658144, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	m.StepsLeft = b
	return 0
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if q == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn12036(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	u = Fn11438(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto h
d:
	e = d
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn26279(m, c, l5)
	a = m.M
	b = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == l5&255 {
		goto i
	}
	g = 0
j:
	if g == 0 {
		goto b
	}
	goto g
i:
	g = f
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn26328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, c, i, f, j, k, l, n, o, p, g, q, r, s int32
	var t int32
	var u int64
	_ = l
	h = m.G0
	d = h - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(f)
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	l = Fn10212(m, k, c, d, f, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9527(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn12037(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12037(m, e+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	Fn9527(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn26345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, c, n, f, o, g, p, q, r, s, d, t, h int32
	var u, i, v, w, x, y int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn12112(m, e, l2, e)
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
	Fn12036(m, p)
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
	Fn12036(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
a:
	m.StepsLeft = b
	return 0
}
func Fn26359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, D, i, e, r, s, E, d, t, u, v, w, k, x, l, F int32
	var G, n, f, o, y, z, A, B, H, p, c, I, q, C, J, j int32
	var K, L, N, h int32
	g = 0
	D = m.G0
	i = D - 16
	m.G0 = i
	if l0 == g {
		h = g
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		h = g
		goto b
	}
	r = 50000
	s = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	t = (s - l1&1) & 58
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if u < s {
		goto f
	}
	w = u & 255
	if t == w {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	k = w
g:
	x = 2
	l = int32(uint32(l1)>>(uint(x)%32)) & 1
	if l1&x != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	G = Fn12256(m, k, l)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		c = e
		goto a
	}
i:
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(r) < uint32(n) {
		goto c
	}
	f = e + n
	o = r - n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 <= y {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	A = Fn12637(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	if A < 0 {
		c = f
		goto a
	}
	B = A
l:
	m.StepsLeft = a - 1
	H = Fn12255(m, B, l)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(o) < uint32(p) {
		goto c
	}
	f = f + p
	o = o - p
	goto j
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return h
m:
	if c == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == q {
		h = g
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn12619(m, q, c-q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+132))
	L = *(*int32)(unsafe.Add(b, uint32(j)+128))
	m.StepsLeft = a - 1
	Fn12200(m, K, 0, L, 12, j+136)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	h = C
	goto b
a:
	m.G0 = d + 16
	goto m
f:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	v = Fn12637(m, e, d+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= v {
		k = v
		goto g
	}
	c = e
	goto a
h:
	m.StepsLeft = a - 1
	F = Fn12255(m, k, l)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto i
	}
	c = e
	goto a
c:
	c = 0
	goto a
k:
	z = y & 255
	if t == z {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	B = z
	goto l
n:
	*(*int32)(unsafe.Add(b, uint32(i))) = 8600959
	m.StepsLeft = a - 1
	Fn13176(m, l0, 7, 9075588, i)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		h = g
		goto b
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn26370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var e, a, b, g, c, d int32
	if uint32(l1) <= 127 {
		goto c
	}
	if uint32(l1-160) < 224 {
		goto d
	}
	if l1&-32 == 704 {
		goto e
	}
	if uint32(l1-8208) < 48 {
		goto f
	}
	if l1 == 8364 {
		d = 128
		goto a
	}
	if l1 == 8482 {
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
	*(*uint8)(unsafe.Add(f, uint32(l0))) = uint8(d)
	return 1
c:
	d = l1
	goto a
b:
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l1+a+b))))
	c = g
	goto i
d:
	a = l3
	b = -160
	goto b
e:
	a = l2
	b = -704
	goto b
f:
	a = 24193152
	b = -8208
	goto b
g:
	e = -103
	goto h
}
func Fn26393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, f, g, q, h, i, j, k, r, s, t int32
	var u, v, w, x, y, l, z int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	d = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != d {
		goto c
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto d
	}
	h = 6
	i = 9
	j = g
	k = 1
e:
	m.StepsLeft = a - 1
	Fn9615(m, i, k, 0, h, j)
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
d:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	u = Fn9661(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w - 8
	m.StepsLeft = a - 1
	x = Fn1874(m, c+12, s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn12112(m, l, l2, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	e = 1
	m.StepsLeft = a - 1
	Fn9614(m, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn26397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn9653(m, g, e, 8881378, b)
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1900(m, n, o, l2)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn26402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, g, s, F, t, u, c, G, h, d, i, H, j, I, v, w int32
	var J, x, e, k, K, l, L, y, z, N, A, f, n, O, o, P int32
	var B, C, Q, D, p, R, q, S, T, U, V, E, W int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto b
	}
	g = l1
	s = r
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn26280(m, 8733678, s)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto f
	}
	t = g + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		g = t
		s = u
		goto e
	}
b:
	c = 0
g:
	if c != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	S = Fn18655(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return S
c:
	m.StepsLeft = a - 1
	Fn16183(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16184(m, 9104388, 0, l2)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn16185(m, 57, 104, E, E)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	c = g
	goto g
h:
	G = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if G != 4 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = h
	i = 8988042
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	m.StepsLeft = a - 1
	j = Fn16833(m, H)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	v = Fn16833(m, I)
	b = m.M
	a = m.StepsLeft
	if j != v {
		x = v
		goto k
	}
	w = 1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if J != 0 {
		d = d + w
		i = i + w
		goto j
	}
	x = j
k:
	if j-x == 0 {
		p = 58689024
		goto d
	}
	e = h
	k = 8978266
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	l = Fn16833(m, K)
	b = m.M
	a = m.StepsLeft
	L = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	y = Fn16833(m, L)
	b = m.M
	a = m.StepsLeft
	if l != y {
		A = y
		goto m
	}
	z = 1
	N = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if N != 0 {
		e = e + z
		k = k + z
		goto l
	}
	A = l
m:
	if l-A == 0 {
		p = 58689032
		goto d
	}
	f = h
	n = 8974272
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	o = Fn16833(m, O)
	b = m.M
	a = m.StepsLeft
	P = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	B = Fn16833(m, P)
	b = m.M
	a = m.StepsLeft
	if o != B {
		D = B
		goto o
	}
	C = 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if Q != 0 {
		f = f + C
		n = n + C
		goto n
	}
	D = o
o:
	if o-D != 0 {
		q = -1
		goto p
	}
	p = 58689040
d:
	R = *(*int32)(unsafe.Add(b, uint32(p)))
	q = R
p:
	if q < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = q
	goto i
a:
	m.StepsLeft = a
	return 0
}
func Fn26508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, c, l, f, n, g, h, i, d, o, p int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 1 {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2675(m, f, l1, l4, l3, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn9614(m, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn9615(m, 1, c, c, c, c)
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((o-l6)&255) < uint32(l5) {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
