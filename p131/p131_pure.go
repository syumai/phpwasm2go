package p131

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p125"
	"math"
	"unsafe"
)

func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, w, x, y, z, j, A, c, g, e, B, k, C, l, n int32
	var o, D, p, q, E, r, F, s, t, u, G, h, v, H, d int32
	i = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		d = i
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 7 {
		d = i
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	y = Fn11482(m, x, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if uint32(j) <= 6 {
		goto e
	}
	if j != 10 {
		goto f
	}
g:
	r = l0 + 20
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 2
	t = 4
	u = r + F<<(uint(s)%32) - t
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G - 1
	h = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(r+v<<(uint(s)%32)-t)))
	if h < H {
		d = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v - 1
	d = h
a:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	c = A
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 1024 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		c = e
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B != 0 {
		c = e
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = g - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
c:
	k = l0 + 20
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 2
	n = 4
	o = k + C<<(uint(l)%32) - n
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D - 1
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(k+q<<(uint(l)%32)-n)))
	if p < E {
		d = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q - 1
	m.StepsLeft = b
	return 0
h:
	if g != 0 {
		goto i
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	goto g
}
func Fn206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, b, k, l, e, n, o, c, p, f, q, d, r, g, s int32
	var t, h, u int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = i + j<<5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = k + (l-1)&l3<<2
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if f&65280 != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	} else {
	}
	if l2 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		if g&65280 == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t + h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + h
	return b
}
func Fn312(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, f, c, g, h, r, d, i, s, j, t, u int32
	var v, w, e, k, x, y, z, A int32
	_, _ = u, z
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o-8)))
	q = m.G0
	f = 16
	c = q - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = h + f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = d - 16
	if uint32(i) < uint32(h+r<<5) {
		goto e
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if s == 0 {
		goto b
	}
	j = d + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t&254 == 4 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if k&65280 != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn11845(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn11867(m, l1, l1, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	d = d + 32
	goto d
f:
	m.StepsLeft = b - 1
	u = Fn11867(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	goto h
}
func Fn345(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, e, s, c, f, j, k, t, u, g, h, v, l, d int32
	var w, x, y, i, z, n, A, B, C, D, o int32
	_, _ = x, C
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(r-8)))
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f < j {
		goto c
	}
	k = f
d:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = k
	h = u
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto f
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn9609(m)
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
	k = j
	goto d
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 4
	d = v + h&(t-1)<<(uint(l)%32)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w&254 == l {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if n&65280 != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn11845(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn11867(m, l1, l1, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	o = 1
	g = g - o
	h = h + o
	goto e
g:
	m.StepsLeft = b - 1
	x = Fn11867(m, l1, l1, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
h:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	goto i
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, e, o, p, q, c, r, s, f, i, d, g, t, h, u int32
	var j, v, w, x, y, z, A, B, C, D, E, F, G, H, I, k int32
	var J, K, L int32
	m.StepsLeft = a - 1
	l = Fn178(m, 8)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn211(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	m.StepsLeft = a - 1
	r = Fn8397(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
	f = l2 + l3
	i = l2
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != f {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8398(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
e:
	m.G0 = c + 16
	if k == -1 {
		goto f
	}
	m.StepsLeft = a - 1
	K = Fn450(m, e)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 776
		*(*int32)(unsafe.Add(b, uint32(l0))) = K
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn8398(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, _consts[1]))
	m.StepsLeft = a - 1
	Fn166(m, H, 8831136, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = -1
	goto e
d:
	d = c + 12
	m.StepsLeft = a - 1
	g = Fn8404(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn8404(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = c + 8
	m.StepsLeft = a - 1
	v = Fn8405(m, g, j, f, d)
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
	Fn8403(m, d, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn8405(m, h, j, f, d)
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
	Fn8403(m, d, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn207(m, p, g, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+8))
	i = C
	goto c
f:
	m.StepsLeft = a - 1
	Fn227(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, f, j, k, l, n, o, p, q, r, d, s, e, t, g int32
	var u, v, w, x, y int32
	var h, z, A int64
	_ = x
	i = m.G0
	b = i - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[2])))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+166)))
	*(*uint8)(unsafe.Add(a, uint32(f)+166)) = uint8(k)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[3])))
	if l == 42 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
e:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q)+128)))
	if r != 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[5])))
	m.StepsLeft = c - 1
	x = Fn11482(m, w, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[4])))
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = c - 1
	o = Fn649(m, b, f, z, n)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto e
	}
	goto d
a:
	m.StepsLeft = c
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s != 10 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if g&65280 != 0 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	Fn12033(m, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	A = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	goto i
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, q, r, e, f, i, s, g, t, u, v, w, x int32
	var y, j, z, k, l, A, h int32
	var n, B int64
	o = m.G0
	c = o - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = q
	f = r
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	h = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
d:
	i = e + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s != 0 {
		goto e
	}
f:
	e = e + (p<<1&8 ^ 24)
	f = f - 1
	goto c
e:
	m.StepsLeft = b - 1
	g = Fn609(m, l0, c+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		h = -1
		goto b
	}
	j = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if z == j {
		h = j
		goto b
	}
	k = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	l = k
h:
	B = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn616(m, l0, g, u, c+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = x
	goto h
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, o, f, p, q, r, s, g, t, h, u int32
	var v, w, x, y, z, A, B, C, d int32
	var i, D int64
	_ = B
	j = m.G0
	c = j - 32
	m.G0 = c
	m.StepsLeft = b - 1
	k = Fn601(m, l2, c+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 <= k {
		goto d
	}
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if n == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9675(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
g:
	f = c + 16
	i = base.I64_extend_i32_u(e)
	m.StepsLeft = b - 1
	Fn602(m, f, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q = Fn673(m, l2, f, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if y == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	B = Fn11483(m, A, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	d = 0
	goto b
a:
	m.StepsLeft = b
	return 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < e {
		goto g
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = -1
	goto b
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12032(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+128)))
	if w == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9675(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = -1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = -1
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	goto j
}
func Fn763(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, f, d, o, g, h, p, q, c, r, s, i, t, e int32
	var u, j, v int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if n == 8 {
		goto d
	}
	f = 0
e:
	m.StepsLeft = b - 1
	d = Fn728(m, f, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+128)))
	if g&1 != 0 {
		goto g
	}
	if g == 0 {
		goto h
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if r != 10 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if j&65280 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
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
	f = l0 + 16
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
g:
	h = 0
	m.StepsLeft = b - 1
	Fn9110(m, h, 1, 9052956, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
h:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+128)) = uint16(q)
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if i&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	m.StepsLeft = b
	return
}
func Fn1092(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, g, n, c, d, o, f, p, q, r, s, t, h, u, i int32
	var v, w, x, j, y, k, z, A int32
	_ = r
	m.StepsLeft = b - 1
	e = Fn1060(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
f:
	n = m.G0
	c = n - 32
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn9546(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(f)
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(d)+19)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	r = Fn10203(m, g, c+16, c, f, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn12032(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if x == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12032(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1316(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, h, k, l, f, n, o, p, e, g, q, d, r, s, t int32
	var u, v, w, i, x, y, z, A, B, C, D, E int32
	_ = D
	j = m.G0
	c = j - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	f = *(*int32)(unsafe.Add(a, uint32(h-17756)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e = o
	g = p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if q == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r == 0 {
		goto f
	}
d:
	m.StepsLeft = b - 1
	u = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	Fn9679(m, c, i+16, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	Fn9673(m, c, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	D = Fn11482(m, C, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	e = e + (n<<1&8 ^ 24)
	g = g - 1
	goto e
a:
	m.StepsLeft = b
	return
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	goto g
f:
	s = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	t = *(*int32)(unsafe.Add(a, uint32(h-83292+s<<2)))
	if t != d {
		goto c
	}
	goto d
	goto d
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, u, h, v, e, w, x, i, y, z, f, A, j, k int32
	var B, C, D, l, E, F, G, n, o, p, q, r, g, H, s int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	y = Fn9635(m, e, c+12, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		n = e
		o = i
		goto b
	}
f:
	f = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto g
	}
	k = 2
	m.StepsLeft = b - 1
	B = Fn9635(m, f, c+8, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		n = f
		o = k
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = D
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	m.StepsLeft = b - 1
	F = Fn1418(m, l2, l3, l4, 8632933, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = F
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
c:
	g = 0
	m.StepsLeft = b - 1
	Fn9611(m, r, q, g, g, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = g
	goto i
d:
	h = 2
	m.StepsLeft = b - 1
	Fn9610(m, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		p = d
		q = d
		r = 1
		goto c
	}
a:
	m.StepsLeft = b
	return 0
b:
	p = n
	q = o
	r = 9
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	l = j
	goto h
}
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, s, h, t, i, j, u, k, l, n, o, v, d, w, e, x int32
	var y, z, A, c, f, p, B, q, C, D, r, E, F int32
	g = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != g {
		goto c
	}
	j = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 7 {
		goto d
	}
	k = 9
	l = 1
	n = j
	o = 6
e:
	m.StepsLeft = a - 1
	Fn9611(m, k, l, 0, o, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	w = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if w == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	e = Fn1402(m, l2, 8853762, 4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+8))
	z = *(*int32)(unsafe.Add(b, uint32(d)+16))
	A = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = z
	f = A
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if p == 0 {
		goto b
	}
	if p == 10 {
		goto i
	}
	q = c
j:
	m.StepsLeft = a - 1
	C = Fn1409(m, e, q)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	Fn9110(m, r, 2, 9051808, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1404(m, e, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	h = 1
	m.StepsLeft = a - 1
	Fn9610(m, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		i = 0
		k = g
		l = i
		n = 0
		o = i
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a
	return e
b:
	c = c + (y<<1&8 ^ 24)
	f = f - 1
	goto g
i:
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	q = B + 8
	goto j
}
func Fn1527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, h, n, d, o, c, p, q, r, s, t, e, u, v, w, x int32
	var f, g, y, z, A, i, B, C, j, D, E, k int32
	_ = s
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn1402(m, l2, 8849279, 7)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch q - 6 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	j = 0
	m.StepsLeft = a - 1
	Fn9110(m, j, 2, 8662593, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	Fn592(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	k = 0
h:
	m.StepsLeft = a
	return k
c:
	h = 1
	m.StepsLeft = a - 1
	Fn9610(m, h, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn9611(m, 1, d, d, d, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	u = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if u == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+8))
	w = *(*int32)(unsafe.Add(b, uint32(e)+16))
	x = *(*int32)(unsafe.Add(b, uint32(e)+20))
	f = w
	g = x
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		k = c
		goto h
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(f+8))))
	if y == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn1409(m, c, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	Fn9110(m, i, 2, 9051808, i)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1404(m, c, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	s = Fn1410(m, c, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return c
b:
	f = f + (v<<1&8 ^ 24)
	g = g - 1
	goto i
}
func Fn1535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, w, c, h, x, f, y, z, i, j, A, k, g, B, C, l int32
	var D, E, n, o, p, q, r, s, t, u, F, d, G, H, I, J int32
	var K, L, v int32
	_ = H
	e = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h&-2 != 2 {
		goto d
	}
	f = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn9628(m, f, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto c
	}
	n = f
	o = i
	p = 4
f:
	q = n
	r = p
	s = o
	t = 9
g:
	u = 0
	m.StepsLeft = a - 1
	Fn9611(m, t, s, u, r, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = u
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return v
b:
	m.StepsLeft = a - 1
	d = Fn1402(m, l2, 8888246, 4)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn1410(m, d, k)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1406(m, d, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1415(m, d, l0 - -64)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = d
	goto h
d:
	m.StepsLeft = a - 1
	Fn9610(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		q = 0
		r = e
		s = e
		t = 1
		goto g
	}
a:
	m.StepsLeft = a
	return 0
c:
	if h == 2 {
		goto b
	}
	g = l0 + 80
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if B == 4 {
		goto i
	}
	l = 3
	m.StepsLeft = a - 1
	D = Fn9635(m, g, c+12, l)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	n = g
	o = l
	p = 0
	goto f
e:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	k = z
	goto c
i:
	C = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = C
	goto b
}
func Fn1606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, s, k, e, t, u, l, n, v, o, w, p, q, r, x, f int32
	var g, h, i, y, c, d, z, A, B, C, D int32
	_ = A
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j&-2 != 2 {
		goto f
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto g
	}
	l = 1
	m.StepsLeft = a - 1
	n = Fn9628(m, e, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != 0 {
		o = n
		goto c
	}
	f = l
	g = 4
	h = e
	i = 9
d:
	m.StepsLeft = a - 1
	Fn9611(m, i, f, 0, g, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	d = Fn1402(m, l2, 8924992, 4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn1410(m, d, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1415(m, d, l0 - -64)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
e:
	m.StepsLeft = a
	return d
i:
	c = base.B2i32(r != 0)
	goto b
j:
	c = 0
	goto b
f:
	m.StepsLeft = a - 1
	Fn9610(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = 0
		f = k
		g = k
		h = 0
		i = 1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
c:
	if j == 2 {
		c = 0
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch w - 2 {
	case 0:
		goto j
	case 1:
		c = 1
		goto b
	default:
	}
	p = 3
	q = l0 + 80
	m.StepsLeft = a - 1
	r = Fn9632(m, q, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if r != 2 {
		goto i
	}
	f = p
	g = 2
	h = q
	i = 9
	goto d
g:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	o = u
	goto c
h:
	m.StepsLeft = a - 1
	Fn1403(m, d, 8845894, 3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, t, k, e, u, v, l, n, w, o, x, p, q, r, y, f int32
	var g, h, i, z, s, d, c, A, B, C, D int32
	_ = B
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j&-2 != 2 {
		goto e
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto f
	}
	l = 1
	m.StepsLeft = a - 1
	n = Fn9628(m, e, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n != 0 {
		o = n
		goto c
	}
	f = l
	g = 4
	h = e
	i = 9
d:
	m.StepsLeft = a - 1
	Fn9611(m, i, f, 0, g, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn1402(m, l2, 8870714, 8)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn1410(m, c, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1415(m, c, l0 - -64)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	m.StepsLeft = a
	return c
g:
	if r != 0 {
		goto h
	}
	s = 21
i:
	d = s
	goto b
j:
	d = 21
	goto b
e:
	m.StepsLeft = a - 1
	Fn9610(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = 0
		f = k
		g = k
		h = 0
		i = 1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
c:
	if j == 2 {
		d = 21
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch x - 2 {
	case 0:
		goto j
	case 1:
		d = 0
		goto b
	default:
	}
	p = 3
	q = l0 + 80
	m.StepsLeft = a - 1
	r = Fn9632(m, q, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if r != 2 {
		goto g
	}
	f = p
	g = 2
	h = q
	i = 9
	goto d
f:
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	o = v
	goto c
h:
	s = 0
	goto i
}
func Fn1917(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn9635(m, d, c+12, k)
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
	Fn9611(m, n, o, p, p, l)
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
	q = Fn1796(m, f)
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
	Fn9610(m, i, i)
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
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Fn9621(m, z, 1, 8613443, c)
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
	Fn1863(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1918(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9635(m, e, c+12, k)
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
	Fn9611(m, n, o, p, p, l)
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
	Fn9610(m, i, i)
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
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Fn9621(m, A, 1, 8613443, c)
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
	Fn1863(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1922(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, c, k, t, l, u, d, v, n, o, w, p, e, q, x int32
	var y, g, h, i, j, z, r, A, B, C, D, E, F, G, H, I int32
	var J, K int32
	_ = B
	f = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	k = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != k {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		e = p
		goto c
	}
	r = 0
g:
	A = *(*int32)(unsafe.Add(b, _consts[9]))
	m.StepsLeft = a - 1
	B = Fn9657(m, l1, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	E = Fn1923(m, D-24, r, c+12)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c))) = G
	m.StepsLeft = a - 1
	Fn9110(m, 0, 2, 8534156, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn9523(m, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12033(m, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn9611(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
e:
	l = 1
	m.StepsLeft = a - 1
	Fn9610(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = k
		h = f
		i = f
		j = f
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	q = 16
	x = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	y = Fn26283(m, e+q)
	b = m.M
	a = m.StepsLeft
	if x == y {
		r = e
		goto g
	}
	g = 9
	h = d
	i = 1
	j = q
	goto b
f:
	n = 1
	m.StepsLeft = a - 1
	o = Fn9628(m, d, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	g = 9
	h = d
	i = n
	j = 16
	goto b
}
func Fn2199(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, q, r, s, t, u, v, w, x, g, c, y, h, z int32
	var A, i, d, B, C, D, E, j, e, F, k, G, H, l, f, I int32
	var J, K int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn11434(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a - 1
	Fn9665(m, l1, 8719700, 17, 8625098)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9665(m, l1, 8419129, 21, 8912219)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9665(m, l1, 8547054, 16, 8474897)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9665(m, l1, 8419108, 20, 8874737)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9665(m, l1, 8547181, 19, 8686508)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9665(m, l1, 8836829, 25, 8628113)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = m.G0
	g = 16
	c = x - g
	m.G0 = c
	y = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(y)
	m.StepsLeft = a - 1
	h = Fn11613(m, 8719672, 14, c+15)
	b = m.M
	a = m.StepsLeft
	z = *(*int32)(unsafe.Add(b, _consts[10]))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	m.G0 = c + g
	if h != 0 {
		goto c
	}
	i = z
d:
	if A != 0 {
		goto e
	}
	d = 0
f:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if B&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn9664(m, l1, 8719661, 10, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G0
	j = 16
	e = E - j
	m.G0 = e
	F = 1
	*(*uint8)(unsafe.Add(b, uint32(e)+15)) = uint8(F)
	m.StepsLeft = a - 1
	k = Fn11613(m, 8649473, 14, e+15)
	b = m.M
	a = m.StepsLeft
	G = *(*int32)(unsafe.Add(b, _consts[10]))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	m.G0 = e + j
	if k != 0 {
		goto i
	}
	l = G
j:
	if H != 0 {
		goto k
	}
	f = 0
l:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if I&64 == 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	Fn9664(m, l1, 8649462, 10, f)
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
	Fn9609(m)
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
	i = h
	goto d
e:
	d = i
	goto f
g:
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = C + 1
	goto h
i:
	l = k
	goto j
k:
	f = l
	goto l
m:
	J = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = J + 1
	goto n
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, n, d, f, o, p, q, r, s, t, u, v, h, c, w, i int32
	var x, y, z, A, B, j, C, k, D, E, g, F, l int32
	e = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l2
	m.StepsLeft = a - 1
	f = Fn16715(m, l0, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	l = e
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return l
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	p = Fn16448(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	r = Fn16449(m, f, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		goto c
	}
	if l2 == 0 {
		goto f
	}
	h = l2
g:
	m.StepsLeft = a - 1
	c = Fn9571(m, h&-8+24)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	i = c + 16
	m.StepsLeft = a - 1
	x = Fn16450(m, f, i, d+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(i+k))) = uint8(D)
	g = c
b:
	m.StepsLeft = a - 1
	Fn16711(m, f)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = g
	goto e
c:
	m.StepsLeft = a - 1
	Fn2196(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = e
	goto b
f:
	m.StepsLeft = a - 1
	t = Fn16450(m, f, 0, d+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = v
	goto g
h:
	m.StepsLeft = a - 1
	Fn2196(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if A&64 != 0 {
		g = e
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	j = B - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn9523(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = e
	goto b
}
func Fn2449(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, g, o, f, p, d, e, q, h, r, s, t int32
	var i, u, v, w int32
	_ = u
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	l = Fn9648(m, k, 8880961, c+16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 16
	m.StepsLeft = b - 1
	f = Fn13947(m, 8567148, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	i = 0
	m.StepsLeft = b - 1
	u = Fn10176(m, t, i, 8661974, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	d = Fn26283(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(r)
	m.StepsLeft = b - 1
	Fn13929(m, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	base.MemoryCopy(m, h, f, d)
	goto f
}
func Fn2502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _ = s, u, y, A
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(g) <= uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(h) <= uint32(c) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(j) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
e:
	m.StepsLeft = b - 1
	A = Fn13975(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	if o != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn13975(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if l == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13922(m, d, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 75669648
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = t - q
	u = 75669684
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = v - 1
	goto h
}
func Fn2744(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, v, o, h, p, i, j, w, x, q, g, y, r, s, z int32
	var e, c, A, B, C, t, k, u, l, n, D int32
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch x - 9 {
	case 0, 4:
		goto g
	default:
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = z
a:
	c = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	A = Fn2742(m, l0, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if C == 1 {
		goto h
	}
i:
	k = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(k)+24))
	if u != 0 {
		c = u
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if d == l {
		goto k
	}
	if l != 0 {
		k = l
		goto j
	}
	n = 0
	m.StepsLeft = a - 1
	Fn12108(m, n, 9003651, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	c = n
	goto b
f:
	v = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if v == 1 {
		goto l
	}
m:
	h = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if p != 0 {
		e = p
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if d == i {
		goto o
	}
	if i != 0 {
		h = i
		goto n
	}
	j = 0
	m.StepsLeft = a - 1
	Fn12108(m, j, 9003651, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	e = j
	goto a
l:
	o = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if o != 0 {
		e = o
		goto a
	}
	goto m
o:
	e = 0
	goto a
c:
	m.StepsLeft = a
	return
g:
	if d == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if q == 0 {
		goto e
	}
	g = q
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if y == 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if r != 0 {
		g = r
		goto p
	}
e:
	s = 0
r:
	e = s
	goto a
q:
	s = g
	goto r
s:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = c
	m.StepsLeft = a
	return
d:
	goto s
h:
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t != 0 {
		c = t
		goto b
	}
	goto i
k:
	c = 0
	goto b
}
func Fn2784(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, o, f, p, h, d, e, q, j, k, l, r, c, s, n int32
	var t int32
	var u int64
	g = 0
	if l0 == g {
		f = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	f = o
a:
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if h != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if r != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn9547(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	u = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	m.StepsLeft = b
	return n
d:
	m.StepsLeft = b - 1
	Fn2683(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return -1
	}
c:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	d = Fn26283(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(k)
	m.StepsLeft = b
	return k
f:
	base.MemoryCopy(m, j, h, d)
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
}
func Fn2937(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, G, u, H, e, c, I, o, f, J, v, w, p, q, x, y int32
	var K, L, z, g, A, h, B, N, r, s, O, P, Q, R, t, C int32
	var S, D, E, T, i, j, k, l, n, U, F, V int32
	d = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != 2 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[19]))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	t = c
h:
	C = 1
	if t == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(b, uint32(t)+4))
	i = 0
	j = e
	k = C
	l = S + 16
	n = 3
a:
	m.StepsLeft = a - 1
	Fn9611(m, n, k, l, i, j)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2936(m, l0, O, F)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = a
	return
f:
	u = 2
	m.StepsLeft = a - 1
	Fn9610(m, u, u)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = 0
		j = d
		k = d
		l = d
		n = 1
		goto a
	}
b:
	m.StepsLeft = a
	return
j:
	D = 2
	m.StepsLeft = a - 1
	E = Fn9628(m, s, D)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if E != 0 {
		F = E
		goto d
	}
	i = 4
	j = s
	k = D
	l = d
	n = 9
	goto a
g:
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		r = o
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if f == c {
		r = o
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if J&1 != 0 {
		goto k
	}
	z = f
l:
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
		goto l
	}
	h = A
c:
	B = h
m:
	if B == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)))
	r = N
e:
	s = l0 - -64
	O = *(*int32)(unsafe.Add(b, uint32(r-8)))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if P != 6 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(b, uint32(s)))
	F = Q
	goto d
n:
	R = *(*int32)(unsafe.Add(b, _consts[19]))
	t = R
	goto h
k:
	v = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if v == 0 {
		goto o
	}
	w = v + 1
	p = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = w - 1
	x = 0
	y = base.B2i32(q != x)
	if q == x {
		h = y
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(f)+288))
	L = *(*int32)(unsafe.Add(b, uint32(K+p)))
	if L != c {
		w = q
		p = p + 4
		goto p
	}
	h = y
	goto c
o:
	B = 0
	goto m
i:
	i = 18
	j = e
	k = C
	l = d
	n = 9
	goto a
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, E, d, c, e, F, G, f, H, q, r, k, l, s, t, I int32
	var J, u, g, v, h, w, K, x, y, L, z, i, N, O, P, Q int32
	var n, R, S, T, U, V, A, B, W, C, j, X, Y, Z, aa, o int32
	var ab, D int32
	p = 0
	E = m.G0
	d = E - 48
	m.G0 = d
	c = l0
	e = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == e {
		D = p
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch F - 6 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A == 10 {
		goto k
	}
	C = c
	j = A
l:
	if j == 0 {
		goto m
	}
	if j == 8 {
		goto n
	}
	m.StepsLeft = b - 1
	aa = Fn9606(m, j)
	a = m.M
	b = m.StepsLeft
	o = aa
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	m.StepsLeft = b - 1
	Fn9617(m, e+1, 8611383, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	D = -1
h:
	m.G0 = d + 48
	m.StepsLeft = b
	return D
b:
	c = c + 16
	e = e + 1
	goto g
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if 0 <= T {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 2147483647
	m.StepsLeft = b - 1
	Fn9618(m, e+1, 8656085, d+32)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if f == l2 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if H&1 != 0 {
		goto o
	}
	u = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == l2)
	if g == l2 {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto p
	}
	h = v
c:
	w = h
q:
	if w != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x == 10 {
		goto r
	}
	z = c
	i = x
s:
	if i == 0 {
		goto t
	}
	if i == 8 {
		goto u
	}
	m.StepsLeft = b - 1
	Q = Fn9606(m, i)
	a = m.M
	b = m.StepsLeft
	n = Q
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	m.StepsLeft = b - 1
	Fn9617(m, e+1, 8611383, d+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto v
	}
	r = q + 1
	k = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = r - 1
	s = 0
	t = base.B2i32(l != s)
	if l == s {
		h = t
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+k)))
	if J != l2 {
		r = l
		k = k + 4
		goto w
	}
	h = t
	goto c
v:
	w = 0
	goto q
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	i = L
	goto s
t:
	n = 8631063
	goto f
u:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	n = P + 16
	goto f
a:
	m.StepsLeft = b
	return 0
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	j = W
	goto l
m:
	o = 8631063
	goto d
n:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	o = Z + 16
	goto d
}
func Fn3103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var B, p, q, d, c, r, s, t, f, g, h, i, j, u, v, C int32
	var w, k, l, e, n, D, o, E, x, y, z, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = l2 - B
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(p) < uint32(q) {
		d = p
	} else {
		d = q
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t != 0 {
		if uint32(d) < uint32(c) {
			f = c
		} else {
			f = d
		}
		g = t + c<<2
		h = r
		i = f - c
		j = s
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if i == 0 {
				y = h
				z = f
				A = j
				break
			}
			u = 1
			v = *(*int32)(unsafe.Add(a, uint32(g)))
			C = base.B2i32(v == 10)
			if v == 10 {
				w = u
			} else {
				w = j + u
			}
			g = g + 4
			h = h + C
			i = i - 1
			j = w
			continue
			break
		}
	} else {
		if uint32(d) < uint32(c) {
			k = c
		} else {
			k = d
		}
		l = r
		e = c
		n = s
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if e == k {
				y = l
				z = k
				A = n
				break
			}
			D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			o = int32(*(*int8)(unsafe.Add(a, uint32(D+e))))
			E = base.B2i32(o&255 == 10)
			if o&255 == 10 {
				x = 1
			} else {
				x = n + base.B2i32(-65 < o)
			}
			l = l + E
			e = e + 1
			n = x
			continue
			break
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	m.StepsLeft = b
	return
}
func Fn3568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, f, l, n, o, c, p, q, r, s, t, g, u, v int32
	var w, d, x, h, y, z, A, i, B, C, D int32
	e = 75659008
	j = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[21])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0-23))))
	if k != 0 {
		goto b
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-7))))
	if t != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (B - i) >> 4
	m.StepsLeft = b - 1
	C = Fn11747(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return C
b:
	f = *(*int32)(unsafe.Add(a, _consts[21]))
	l = *(*int32)(unsafe.Add(a, _consts[22]))
	if f == l {
		goto f
	}
	c = f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	q = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	r = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = s + 16
	goto c
f:
	m.StepsLeft = b - 1
	Fn11390(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[21]))
		c = o
		goto g
	}
a:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, _consts[21]))
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	if g == u {
		goto h
	}
	d = g
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	h = 16
	y = *(*int32)(unsafe.Add(a, uint32(l0-h)))
	z = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = A + h
	goto e
h:
	m.StepsLeft = b - 1
	Fn11390(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	d = w
	goto i
}
func Fn3884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, s, t, u, f, v, w, x, y, z, A, i, B, C, D, E int32
	var F, e, c, G, H, j, I, d, k, l, b, g, n, o, h, p int32
	var q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if l2 < r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if s < l2 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if l1 < t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if u < l1 {
		goto a
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if l2 < v {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if w < l2 {
		e = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if l1 < x {
		e = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if y < l1 {
		e = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	if z != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D+l2<<2)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+l1))))
	e = F
b:
	c = e
e:
	if c == l3 {
		goto a
	}
	if l4 != 0 {
		goto f
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	j = 2
	I = *(*int32)(unsafe.Add(a, uint32(H+l2<<(uint(j)%32))))
	d = 255
	k = l3 & d
	l = (c&d - k) * l4
	b = 8
	g = 128
	n = int32(uint32(l3)>>(uint(b)%32)) & d
	o = (int32(uint32(c)>>(uint(b)%32))&d - n) * l4
	h = 16
	p = int32(uint32(l3)>>(uint(h)%32)) & d
	q = (int32(uint32(c)>>(uint(h)%32))&d - p) * l4
	*(*int32)(unsafe.Add(a, uint32(I+l1<<(uint(j)%32)))) = (l+l>>(uint(b)%32)+g)>>(uint(b)%32) + k + (o+n<<(uint(b)%32)+o>>(uint(b)%32)+g)&-256 + (int32(uint32(q+int32(uint32(q)>>(uint(b)%32))+g)>>(uint(b)%32))+p)<<(uint(h)%32)
a:
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	i = 2
	B = *(*int32)(unsafe.Add(a, uint32(A+l2<<(uint(i)%32))))
	C = *(*int32)(unsafe.Add(a, uint32(B+l1<<(uint(i)%32))))
	c = C
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	if c == G {
		goto a
	}
	goto c
	goto c
}
func Fn3893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, at, u, au, v, w, av, aw, ax, ay, az, aA, V, aB, aC, aD int32
	var aE, aF, k, d, aG, aH, W, aI, x, X, aJ, aK, aL, aM, F, G int32
	var H, I, J, Y, aN, l, Z, aa, ab, ac, e, f, i, n, o, aO int32
	var aP, aQ, ad, aR, ae, aS, af, aT, ag, K, L, p, ah, y, z, A int32
	var N, B, O, P, Q, R, ai, aU, q, aj, ak, al, am, g, h, j int32
	var r, s, aV, aW, aX, an, aY, ao, aZ, ap, a0, aq, S, T, t, ar int32
	var C, D, E, U, as int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if b == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = base.I32_rem_s(l1, at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = base.I32_rem_s(l2, au)
	w = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if v < av {
		k = w
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if aw < v {
		k = w
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if u < ax {
		k = w
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if ay < u {
		k = w
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if az != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+v<<2)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+u))))
	k = aF
a:
	d = k
h:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if d == aG {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	if aI != 0 {
		goto j
	}
	if W != 0 {
		goto k
	}
	B = b + d<<2
	O = *(*int32)(unsafe.Add(a, uint32(B+16)))
	P = *(*int32)(unsafe.Add(a, uint32(B+1040)))
	Q = *(*int32)(unsafe.Add(a, uint32(B+2064)))
	R = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	ai = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	if aU == ai {
		goto l
	}
	U = P<<8 + O<<16 + Q + R<<24
d:
	as = U
m:
	m.StepsLeft = c
	return as
f:
	m.StepsLeft = c
	return -1
g:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	V = 2
	aB = *(*int32)(unsafe.Add(a, uint32(aA+v<<(uint(V)%32))))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+u<<(uint(V)%32))))
	d = aC
	goto h
i:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	m.StepsLeft = c
	return aH
j:
	if W != 0 {
		as = d
		goto m
	}
	x = b + d<<2
	X = 16
	aJ = *(*int32)(unsafe.Add(a, uint32(x+X)))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	aL = *(*int32)(unsafe.Add(a, uint32(x+1040)))
	aM = *(*int32)(unsafe.Add(a, uint32(x+2064)))
	m.StepsLeft = c
	return aJ<<(uint(X)%32) + aK<<24 + aL<<8 + aM
k:
	F = 255
	G = int32(uint32(d)>>16) & F
	H = int32(uint32(d)>>8) & F
	I = d & F
	J = int32(uint32(d)>>24) & 127
	Y = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	if aN == Y {
		goto n
	}
	N = H<<8 + G<<16 + I + J<<24
e:
	m.StepsLeft = c
	return N
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = 0
	if Z < l {
		goto o
	}
	aa = Z
p:
	ab = -1
	ac = l0 + 6200
	e = ac
	f = Y
	i = ab
	n = ab
	o = 260100
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f != aa {
		goto r
	}
	if i == -1 {
		goto s
	}
	L = i
t:
	p = L << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+p))) = H
	*(*int32)(unsafe.Add(a, uint32(p+(l0+16)))) = G
	*(*int32)(unsafe.Add(a, uint32(p+(l0+2064)))) = I
	*(*int32)(unsafe.Add(a, uint32(p+ac))) = J
	*(*int32)(unsafe.Add(a, uint32(p+(l0+3088)))) = 0
	ah = L
u:
	N = ah
	goto e
o:
	aa = l
	goto p
b:
	e = e + 4
	f = f + 1
	i = y
	n = z
	o = A
	goto q
r:
	aO = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if aO != 0 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	if f == aP {
		y = i
		z = n
		A = o
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	ad = aQ - H
	aR = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	ae = aR - G
	aS = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	af = aS - I
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = aT - J
	K = ad*ad + ae*ae + af*af + ag*ag
	if o <= K {
		y = i
		z = n
		A = o
		goto b
	}
	if K != 0 {
		y = i
		z = f
		A = K
		goto b
	}
	N = f
	goto e
v:
	y = f
	z = n
	A = o
	goto b
s:
	if l == 256 {
		ah = n
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	L = l
	goto t
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = 0
	if aj < q {
		goto w
	}
	ak = aj
x:
	al = -1
	am = l0 + 6200
	g = am
	h = ai
	j = al
	r = al
	s = 260100
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h != ak {
		goto z
	}
	if j == -1 {
		goto A
	}
	T = j
B:
	t = T << 2
	*(*int32)(unsafe.Add(a, uint32(l0+1040+t))) = P
	*(*int32)(unsafe.Add(a, uint32(t+(l0+16)))) = O
	*(*int32)(unsafe.Add(a, uint32(t+(l0+2064)))) = Q
	*(*int32)(unsafe.Add(a, uint32(t+am))) = R
	*(*int32)(unsafe.Add(a, uint32(t+(l0+3088)))) = 0
	ar = T
C:
	U = ar
	goto d
w:
	ak = q
	goto x
c:
	g = g + 4
	h = h + 1
	j = C
	r = D
	s = E
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(g-3112)))
	if aV != 0 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	if h == aW {
		C = j
		D = r
		E = s
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g-5160)))
	an = aX - P
	aY = *(*int32)(unsafe.Add(a, uint32(g-6184)))
	ao = aY - O
	aZ = *(*int32)(unsafe.Add(a, uint32(g-4136)))
	ap = aZ - Q
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = a0 - R
	S = an*an + ao*ao + ap*ap + aq*aq
	if s <= S {
		C = j
		D = r
		E = s
		goto c
	}
	if S != 0 {
		C = j
		D = h
		E = S
		goto c
	}
	U = h
	goto d
D:
	C = h
	D = r
	E = s
	goto c
A:
	if q == 256 {
		ar = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + 1
	T = q
	goto B
}
func Fn3910(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, i, d, j, f, k, l, n, c, t, u, v, w, x, y int32
	var z, A, e, B, C, p, D, E, F, q, r, s, G, H, I, g int32
	var J int32
	h = 0
	i = l0
	j = h
	k = h
	n = h
	o = i
	d = j
	f = k
	l = n
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	i = c
	j = c
	k = f + 1
	n = d
	o = i
	d = j
	f = k
	l = n
	goto c
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0+8, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < C {
		goto f
	}
	if l != 0 {
		goto g
	}
	q = l0
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == r {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = d
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
e:
	if f != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b
	return z
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto l
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	p = Fn9583(m, 8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	q = l
	goto h
i:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4026(m *base.Module, l0 int32, l1 int32) {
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
					t = int32(*(*uint8)(unsafe.Add(b, uint32(i&255)+uint32(_consts[32]))))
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
			y = int32(*(*uint8)(unsafe.Add(b, uint32(x^p&255)+uint32(_consts[32]))))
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
func Fn4078(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
				Fn4080(m, l0)
				b = m.M
				a = m.StepsLeft
				w = 32
				m.StepsLeft = a - 1
				Fn26268(m, l0+w, w)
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
func Fn4129(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, l, h, i, j, n int32
	var d, k int64
	e = 0
	base.MemoryFill(m, l0, e, int32(88))
	if l1 == e {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn11430(m, l1, 8801889, 4)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if f == 10 {
		goto b
	}
	h = c
	i = f
c:
	if i == 4 {
		goto d
	}
	j = 0
	m.StepsLeft = b - 1
	Fn9110(m, j, 8192, 8996252, j)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
a:
	base.MemoryFill(m, l0, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6983438078262162902
	k = 7046029288634856825
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
	m.StepsLeft = b
	return
d:
	d = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	base.MemoryFill(m, l0, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d - 4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d + 6983438078262162902
	k = d + 7046029288634856825
	goto f
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = l
	goto c
e:
	m.StepsLeft = b
	return
}
func Fn4217(m *base.Module, l0 int32) int32 {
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
	c = Fn4216(m, q)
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
	Fn11815(m, c, l0)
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
	j = Fn4191(m, h)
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
	n = Fn9579(m, 1, J)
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
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	u = Fn10155(m, t, 8424381, 0)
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
	Fn4192(m, l, H)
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
func Fn4337(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, t, c, u, v, h, w, i, x, j, y, k, z int32
	var A, e, f, l, B, C, D, n, E, g, F, o, G, p, H int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, _consts[34]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+252))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11815(m, c, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 20
	w = *(*int32)(unsafe.Add(a, uint32(l0-h)))
	*(*int32)(unsafe.Add(a, uint32(c-h))) = w
	i = 16
	x = *(*int32)(unsafe.Add(a, uint32(l0-i)))
	*(*int32)(unsafe.Add(a, uint32(c-i))) = x
	j = 12
	y = *(*int32)(unsafe.Add(a, uint32(l0-j)))
	*(*int32)(unsafe.Add(a, uint32(c-j))) = y
	k = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if k != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if e != 0 {
		goto f
	}
	p = 0
	m.StepsLeft = b - 1
	Fn12108(m, p, 8549266, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	z = Fn9580(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-8))) = z
	goto e
f:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	l = d + 12
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if f < B {
		g = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	m.StepsLeft = b - 1
	n = m.T0[D].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		g = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
	g = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c-24))) = g
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F <= 0 {
		goto b
	}
	o = 0
	m.StepsLeft = b - 1
	Fn12108(m, o, 8549232, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4342(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, s, c, t, k, u, d, v, w, l, x, y, n, z, e, A int32
	var B, o, C, D, p, q, r, f, g, h, i, E, F, G int32
	j = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 4 {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 4 {
		goto f
	}
	l = 1
	m.StepsLeft = a - 1
	x = Fn9635(m, d, c+12, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	p = d
	q = 9
	r = l
g:
	f = p
	g = q
	h = r
	i = 0
c:
	m.StepsLeft = a - 1
	Fn9611(m, g, h, 0, i, f)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4340(m, l1, l0+16, F, l0+96)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
e:
	k = 4
	m.StepsLeft = a - 1
	Fn9610(m, k, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		f = j
		g = 1
		h = j
		i = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	n = 9
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z != 7 {
		goto i
	}
	e = l0 + 80
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if A == 4 {
		goto j
	}
	o = 3
	m.StepsLeft = a - 1
	C = Fn9635(m, e, c+8, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	p = e
	q = n
	r = o
	goto g
f:
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	goto b
i:
	f = l0 - -64
	g = n
	h = 2
	i = 6
	goto c
j:
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = B
	goto d
}
func Fn4466(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, c, q, g, r, h, s, e, t, u, i, j, v, k, l int32
	var n, o, w, f, x, y, z, A, B, C, D, E, F, G, H int32
	_ = G
	d = 0
	p = m.G0
	c = p - 80
	m.G0 = c
	m.StepsLeft = a - 1
	Fn4263(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != g {
		goto c
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn9628(m, e, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		f = j
		goto b
	}
	k = e
	l = 9
	n = i
	o = 4
e:
	m.StepsLeft = a - 1
	Fn9611(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = c + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = 0
	y = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+16)) = uint16(y)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 25677624
	m.StepsLeft = a - 1
	z = Fn4386(m, c+12, f+16, x, c+76)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto g
	}
	m.StepsLeft = a - 1
	D = Fn25369(m, c+12)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4456(m, D, l1, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
h:
	m.StepsLeft = a - 1
	G = Fn23018(m, c+12)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto f
c:
	h = 1
	m.StepsLeft = a - 1
	Fn9610(m, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = d
	l = g
	n = d
	o = 0
	goto e
d:
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	f = u
	goto b
g:
	B = *(*int32)(unsafe.Add(b, uint32(c)+76))
	m.StepsLeft = a - 1
	Fn4269(m, B, 8962765)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto h
}
func Fn4528(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, c, o, p, q, f, g, r, s, t, u, h, v, w, i int32
	var x, y, j, z, d, k, A, B, C, D, E, F, l int32
	e = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	m.StepsLeft = b - 1
	Fn4263(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if q == 8 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	r = Fn9649(m, p, g, 8881255, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = u - 8
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4263(m, j-16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if d == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	l = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = l0 + 16
	goto d
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if w == 8 {
		goto i
	}
	i = 2
j:
	m.StepsLeft = b - 1
	Fn9621(m, 0, i, 8769598, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	i = 1
	goto j
f:
	k = 0
	m.StepsLeft = b - 1
	Fn12108(m, k, 8565751, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	l = 3
	goto h
}
func Fn4609(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, c, r, s, e, t, u, g, v, h, w, i, f, j int32
	var x, k, l, y, d, z, A, n, B int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+252))
	m.StepsLeft = b - 1
	c = m.T0[q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11815(m, c, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if e != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = b - 1
	Fn12108(m, n, 8539408, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	g = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c-32))) = g
	i = 24
	f = *(*int32)(unsafe.Add(a, uint32(l0-i)))
	j = 20
	x = *(*int32)(unsafe.Add(a, uint32(l0-j)))
	k = 16
	l = *(*int32)(unsafe.Add(a, uint32(l0-k)))
	*(*int32)(unsafe.Add(a, uint32(c-k))) = l
	*(*int32)(unsafe.Add(a, uint32(c-j))) = x
	*(*int32)(unsafe.Add(a, uint32(c-i))) = f
	if l&65280 != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if d == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c-8))) = d
	m.StepsLeft = b
	return c
d:
	h = 0
	m.StepsLeft = b - 1
	Fn12108(m, h, 8539378, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	goto h
}
func Fn4635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, c, f, g, w, h, x, i, y, e, z, A, j, B, C int32
	var k, l, n, o, D, p, E, q, r, F, s, t, G, H, I, u int32
	var J, K int32
	d = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4263(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if x != h {
		goto d
	}
	e = l1 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if z == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	B = Fn9635(m, e, c+12, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	k = e
	l = 9
	n = j
f:
	o = 0
	m.StepsLeft = b - 1
	Fn9611(m, l, n, o, o, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Fn4263(m, p-40)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p-32)))
	if q == 0 {
		goto g
	}
	s = 1
	t = q + f>>(uint(s)%32)
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&s != 0 {
		goto h
	}
	u = g
i:
	m.StepsLeft = b - 1
	J = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, G)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn9610(m, i, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = d
	l = h
	n = d
	goto f
e:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto b
g:
	r = 0
	m.StepsLeft = b - 1
	Fn12108(m, r, 8539449, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
h:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	I = *(*int32)(unsafe.Add(a, uint32(H+g)))
	u = I
	goto i
}
func Fn4648(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, e, i, r, f, j, s, t, u, v, w, g int32
	var x, y, d, z, k, h, A, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	m.StepsLeft = b - 1
	Fn4263(m, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = e - 40
	m.StepsLeft = b - 1
	Fn4263(m, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-32)))
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+100))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 2147483647 <= uint32(g) {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn9571(m, g&2147483640+24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(k+h))) = uint8(A)
	l = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	j = 0
	m.StepsLeft = b - 1
	Fn12108(m, j, 8539449, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	x = *(*int32)(unsafe.Add(a, uint32(e-36)))
	m.StepsLeft = b - 1
	Fn4270(m, i, x, 8728435)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 2
	goto h
f:
	base.MemoryCopy(m, k, v, h)
	goto g
}
func Fn4794(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var j, d, k, l, n, a, o, f, p, q, r, e, g, s, t, h int32
	var i int32
	j = m.G0
	d = j - 16
	m.G0 = d
	m.StepsLeft = c - 1
	Fn4263(m, 0)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	l = Fn4769(m, l0, d+12)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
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
		e = 5364
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[37]))))
	r = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+q<<1)+uint32(_consts[38]))))
	e = a&31 + r<<2
a:
	g = 1
	s = int32(*(*uint16)(unsafe.Add(b, uint32(e<<(uint(g)%32))+uint32(_consts[38]))))
	t = *(*int32)(unsafe.Add(b, uint32(s<<2)+uint32(_consts[39])))
	if int32(uint32(t)>>8)&g != 0 {
		goto f
	}
	h = 2
g:
	i = h
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.G0 = d + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	i = 1
	goto h
d:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[38]))))
	e = a&31 + o<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	f = 0
j:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+f)+uint32(_consts[38]))))
	e = a&31 + p<<2
	goto a
i:
	f = 640
	goto j
f:
	h = 3
	goto g
}
func Fn4997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, d, k, l, n, o, g, p, q, e, h, r, s, t int32
	var u, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(f) < uint32(i) {
		c = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = j + f
	d = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if d == k {
		goto d
	}
e:
	switch d - 21 {
	case 0:
		e = 22
		goto b
	case 1, 3, 5:
		goto f
	case 2:
		goto g
	case 4:
		goto h
	case 6:
		goto c
	default:
	}
	if d != 2 {
		c = l1
		goto a
	}
g:
	e = 24
b:
	m.StepsLeft = b - 1
	h = Fn4928(m, l0, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = s + 1
	m.StepsLeft = b
	return l1
a:
	m.StepsLeft = b
	return c
c:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3270
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = u
	c = l0 + 48
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if l == 0 {
		goto c
	}
	goto e
h:
	e = 26
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if n == 0 {
		c = l1
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = o - 4
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if d != p {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = q - 1
	m.StepsLeft = b
	return l1
i:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = h
	m.StepsLeft = b
	return 0
}
func Fn5043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, d, p, q, r, f, s, t, u, v, g, h, w, x, i, b int32
	var j, y, k, l, n int32
	var e int64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if o == 2 {
		goto c
	}
	n = 0
d:
	m.StepsLeft = c
	return n
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) <= uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = r - 4
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 24 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	t = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t - 1
a:
	m.StepsLeft = c - 1
	Fn4992(m, l0)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(v) <= uint32(g+52) {
		goto e
	}
	i = g
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = b + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 3271
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3272
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	l = j
g:
	n = l
	goto d
b:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	h = Fn5044(m, l0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = h
	if h != 0 {
		l = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = x
	goto f
}
func Fn5245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = 58417536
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
	e = 58351232
	f = -15486
	goto c
i:
	e = 58349344
	f = -328
	goto c
g:
	x = j | 64
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	goto h
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, i, j, k, l, n, o, p, q, r, f, s, t, u, g int32
	var v, w, c, x, y, z, A, B, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e != 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if h != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5051(m, i, j, 13)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if q&16 == 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if s&1 != 0 {
		goto g
	}
	g = f
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), int32(48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	A = Fn5343(m, l0, 9004639, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3682
	d = l1
	goto b
d:
	if e != 45 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3683
	m.StepsLeft = b
	return l1 + 1
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn5337(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn5338(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = u
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if y != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn5610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var p, b, g, q, r, h, i, s, t, u, j, d, k, v, l, w int32
	var x, y, n, e, o, z, A, f int32
	p = m.G0
	b = p - 544
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+540)) = l1
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = 0
	g = *(*int32)(unsafe.Add(c, uint32(l2)+40))
	if g != 0 {
		goto e
	}
	h = b + 16
	i = 8
	s = *(*int32)(unsafe.Add(c, uint32(l2)+32))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+540, h, i, b+i)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = t + 1
	d = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = j - 1
	if k == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(c, uint32(d)))
	if A != -1 {
		j = k
		d = d + 4
		goto f
	}
c:
	f = 0
d:
	m.G0 = b + 544
	m.StepsLeft = a
	return f
e:
	m.StepsLeft = a - 1
	q = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = q
		goto d
	}
a:
	m.StepsLeft = a
	return 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(c, uint32(b)+540))
	if v == 0 {
		f = 1
		goto d
	}
	l = b + 16
	w = *(*int32)(unsafe.Add(c, uint32(l2)+32))
	m.StepsLeft = a - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+540, l, 128, b+8)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = x + 1
	e = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = n - 1
	if o == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(c, uint32(e)))
	if z != -1 {
		n = o
		e = e + 4
		goto g
	}
	goto c
	goto c
}
func Fn5872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, e, h, i, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, c, A int32
	f = 0
	d = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	e = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if base.B2i32(d == 63)|base.B2i32(e != 1) == f {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = 0
	switch e - 1 {
	case 0:
		goto c
	case 1:
		goto f
	case 2:
		goto g
	default:
		c = f
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = e
	A = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	*(*int32)(unsafe.Add(b, uint32(l1)+52)) = A + 1
	m.StepsLeft = a
	return c
c:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = y
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+48)) = 63
	goto c
h:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
	goto a
i:
	m.StepsLeft = a - 1
	s = Fn5873(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = s
	goto a
d:
	c = -1
	goto a
f:
	if l0 == -1 {
		goto h
	}
	m.StepsLeft = a - 1
	q = Fn5871(m, l1, 9004720)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if 0 <= q {
		goto i
	}
	goto d
g:
	if l0 != -1 {
		goto j
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = o
	goto a
j:
	m.StepsLeft = a - 1
	h = Fn5871(m, l1, 8415890)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn5873(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g < 0 {
		c = g
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn5871(m, l1, 8948086)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto a
	}
b:
	m.StepsLeft = a
	return 0
}
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, i, n, o, d, e, f, g, h, p, q, r, s int32
	var t, u, v, w int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	i = l1 << 1
	m.StepsLeft = c - 1
	n = Fn5590(m, l2, b+12, b+8, i)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	d = l0
	e = l1
	f = i - 2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = w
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
	if uint32(h) <= 65535 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	m.StepsLeft = c - 1
	Fn5877(m, h, 4057, l2)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	m.StepsLeft = c - 1
	t = Fn5590(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
f:
	d = d + 4
	e = e - 1
	f = f - 2
	goto c
e:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 2
	goto f
}
func Fn5925(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, c, r, s, t, u, v, w, e, d, g, f, x, y, z int32
	var A, B, C, i, j, k, l, n, D, o, p, E, F int32
	_ = A
	h = 0
	q = m.G0
	c = q - 48
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = h
	m.StepsLeft = a - 1
	r = Fn9580(m, 9104265)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7953(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8798651
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8433780
	m.StepsLeft = a - 1
	Fn7956(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, _consts[40]))
	w = *(*int32)(unsafe.Add(b, _consts[41]))
	e = w
	d = r
	g = v * 24
	f = h
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8487374
	if f != 0 {
		goto d
	}
	n = 9104265
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	m.StepsLeft = a - 1
	Fn7956(m, 2, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if o != 0 {
		goto f
	}
	p = d
g:
	m.StepsLeft = a - 1
	Fn9523(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7955(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.G0 = c + 48
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if x != 0 {
		goto h
	}
	j = d
	k = f
i:
	l = 24
	e = e + l
	d = j
	g = g - l
	f = k
	goto b
h:
	y = *(*int32)(unsafe.Add(b, uint32(e)))
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	A = Fn12083(m, c+44, 0, 8533218, c+16)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9523(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+44))
	j = i
	k = i
	goto i
d:
	n = f + 2
	goto e
f:
	p = o
	goto g
}
func Fn6048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, g, i, j, p, q, r, k, s, t, l, u, h, v, w int32
	var x, y, c, d, z, n, A, B, e int32
	_, _ = s, x
	f = 0
	o = m.G0
	g = o - 16
	m.G0 = g
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if 1073741822 < uint32(i) {
		e = f
		goto b
	}
	j = l1 + 16
	m.StepsLeft = a - 1
	p = Fn26283(m, j)
	b = m.M
	a = m.StepsLeft
	if p != i {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn9574(m, 2, i, 3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(g))) = j
	m.StepsLeft = a - 1
	x = Fn13948(m, w<<1+3, h, 9033542, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn26283(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn9571(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto d
	}
e:
	A = 0
	*(*uint8)(unsafe.Add(b, uint32(c+n))) = uint8(A)
	m.StepsLeft = a - 1
	Fn9523(m, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = d
b:
	m.G0 = g + 16
	m.StepsLeft = a
	return e
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	switch q - 1 {
	case 0:
	case 1:
		goto f
	default:
		e = f
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn9110(m, l, 2, 8506880, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = f
	goto b
f:
	r = *(*int32)(unsafe.Add(b, _consts[42]))
	k = 0
	m.StepsLeft = a - 1
	s = Fn10176(m, r, k, 8506880, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		e = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, n, h, c)
	goto e
}
func Fn6150(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, ag, ah, ai, C, aj, ak, o, D, al, E, am, an, F, d int32
	var G, ao, ap, p, q, aq, H, r, I, g, h, ar, J, as, at, K int32
	var s, L, t, u, au, av, N, aw, ax, O, i, f, ay, P, Q, v int32
	var w, R, S, az, aA, T, j, U, k, V, aB, W, e, X, aC, aD int32
	var x, y, aE, Y, z, Z, l, n, aF, aa, aG, aH, ab, A, ac, B int32
	var ad, ae int32
	_, _, _ = am, ao, aC
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	ah = Fn9648(m, ag, 8880961, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	o = C - ak
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == 0 {
		goto k
	}
	F = D + 36
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == 0 {
		goto l
	}
	p = G
m:
	q = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(q+(aq|p)<<2)))
	if H == -1 {
		goto d
	}
	r = H + q
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I == d {
		t = r
		goto e
	}
	g = r
	h = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ar != p) != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != as {
		goto f
	}
	m.StepsLeft = b - 1
	at = Fn26270(m, h+16, d+16, J)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		t = g
		goto e
	}
f:
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K == -1 {
		goto d
	}
	s = K + q
	L = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if L != d {
		g = s
		h = L
		goto n
	}
	t = s
e:
	u = t
o:
	if u != 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+32))
	f = *(*int32)(unsafe.Add(a, _consts[43]))
	if i == f {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ay&1 != 0 {
		goto q
	}
	T = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = base.B2i32(j == f)
	if j == f {
		k = U
		goto b
	}
	if j != 0 {
		T = j
		goto r
	}
	k = U
b:
	V = k
s:
	if V != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
k:
	al = *(*int32)(unsafe.Add(a, _consts[44]))
	E = 0
	m.StepsLeft = b - 1
	am = Fn10176(m, al, E, 8465438, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto a
l:
	m.StepsLeft = b - 1
	ao = Fn11993(m, d)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = ap
	goto m
d:
	u = 0
	goto o
p:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+106)))
	if av&4 != 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	ax = Fn6117(m, N+16, aw)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto u
	}
	O = 3
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
u:
	O = 2
	goto v
g:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	W = aB + 80
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == 0 {
		goto w
	}
	x = X
x:
	y = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(y+(aE|x)<<2)))
	if Y == -1 {
		goto h
	}
	z = Y + y
	Z = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Z == e {
		B = z
		goto i
	}
	l = z
	n = Z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(aF != x) != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != aG {
		goto j
	}
	m.StepsLeft = b - 1
	aH = Fn26270(m, n+16, e+16, aa)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		B = l
		goto i
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ab == -1 {
		goto h
	}
	A = ab + y
	ac = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ac != e {
		l = A
		n = ac
		goto y
	}
	B = A
i:
	ad = B
z:
	if ad != 0 {
		goto A
	}
	ae = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto a
q:
	P = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if P == 0 {
		goto C
	}
	Q = P + 1
	v = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = Q - 1
	R = 0
	S = base.B2i32(w != R)
	if w == R {
		k = S
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+288))
	aA = *(*int32)(unsafe.Add(a, uint32(az+v)))
	if aA != f {
		Q = w
		v = v + 4
		goto D
	}
	k = S
	goto b
C:
	V = 0
	goto s
w:
	m.StepsLeft = b - 1
	aC = Fn11993(m, e)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = aD
	goto x
h:
	ad = 0
	goto z
A:
	ae = 3
	goto B
}
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, f, n, g, o, p, q, h, r, s, t, u int32
	var v, d, w, x, y, e int32
	_ = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if i == 2 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	h = Fn9374(m, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = h
	if h == 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	d = 2
	w = v | d
	*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(w)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	y = x | d
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e
	m.StepsLeft = b
	return e
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	k = Fn9448(m, j, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto h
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
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	q = p << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(l1)+96)) = uint8(q)
	goto e
h:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	m.StepsLeft = b - 1
	s = Fn9580(m, 8720458)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	m.StepsLeft = b
	return -1
}
func Fn6344(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn9635(m, d, c+12, i)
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
	B = Fn9635(m, e, c+8, k)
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
	F = Fn6293(m, l, f, c+4)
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
	Fn9611(m, r, q, s, s, p)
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
	Fn9610(m, h, h)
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
	Fn9618(m, 1, 9006132, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6396(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn11434(m)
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
	d = Fn11462(m, x)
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
	Fn11502(m, A, g, 2447)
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
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, _consts[45]))
	if h != 0 {
		goto j
	}
k:
	i = 0
	m.StepsLeft = b - 1
	Fn12108(m, i, 8466016, i)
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
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if o == p {
		goto d
	}
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013032
	goto d
g:
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	w = *(*int32)(unsafe.Add(a, uint32(v+e)))
	f = w
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(z+j))) = d
	g = d
	goto c
}
func Fn6529(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn9648(m, B, 8870420, c)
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
	N = Fn26270(m, f+16, d+16, v)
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
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	if p != 0 {
		goto o
	}
p:
	q = 0
	m.StepsLeft = b - 1
	Fn12108(m, q, 8466016, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	F = *(*int32)(unsafe.Add(a, _consts[46]))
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
	H = Fn11993(m, d)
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
func Fn6540(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn9657(m, c, d)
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
	Fn12033(m, c)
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
	Fn9609(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[45]))
	if g != 0 {
		goto j
	}
k:
	h = 0
	m.StepsLeft = b - 1
	Fn12108(m, h, 8466016, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, _consts[46]))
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
func Fn6563(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn11434(m)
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
	y = Fn10220(m, w, x, 6)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6371(m, y, d)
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
	E = Fn11466(m, B, D, d)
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
	Fn9609(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[45]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn12108(m, h, 8466016, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if o == p {
		goto b
	}
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 24013032
	goto b
}
func Fn6637(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, h, r, i, f, s, t, g, u, v, w, x int32
	var j, k, d, e, y, l, z int32
	_ = w
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	p = Fn9648(m, o, 8870420, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = 75661516
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	t = Fn26276(m, s, r+16)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		i = f
		goto c
	}
	g = f + 8
e:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	d = Fn26283(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto g
	}
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(h-16))) = g
	*(*int64)(unsafe.Add(a, uint32(h-12))) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = 0
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	w = Fn10176(m, v, 0, 8428699, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, l, k, d)
	goto h
}
func Fn6646(m *base.Module, l0 int32, l1 int32) {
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
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	Fn8150(m, c, D)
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
	Fn8150(m, c, p+f)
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
	Fn9609(m)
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
	W = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	X = Fn10155(m, W, 8466783, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	aa = Fn6292(m, 75571881, 16, 1)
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
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(ac)
	goto h
n:
	u = 75571881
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
	Fn8150(m, c, H)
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
	Fn8150(m, c, u+g)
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
	Fn8148(m, c, 23200848, Q-P)
	a = m.M
	b = m.StepsLeft
	R = 8
	m.StepsLeft = b - 1
	Fn8148(m, c, h+R, R)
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
	Fn26268(m, c, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 16
	m.StepsLeft = b - 1
	e = Fn9548(m)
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
func Fn6697(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, e, q, f, g, r, s, h, t, i, u, v int32
	var j, w, d, x, y, z, A, B, C, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	if p != 2 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[50]))
	if f == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if s == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	d = m.T0[w].(func(*base.Module, int32) int32)(m, 75572148)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&64 != 0 {
		goto i
	}
	k = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	e = 0
	m.StepsLeft = b - 1
	Fn12108(m, e, 8676211, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = b - 1
	Fn12108(m, g, 8554810, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	h = 0
	m.StepsLeft = b - 1
	Fn9110(m, h, 2, 9026897, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6705(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v&64 != 0 {
		goto k
	}
	j = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto b
k:
	j = 6
	goto l
g:
	y = *(*int32)(unsafe.Add(a, _consts[52]))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A + 16
	m.StepsLeft = b - 1
	Fn12108(m, 0, 9010517, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
i:
	k = 6
	goto j
}
func Fn6838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, v, k, f, w, l, c, n, g, o, h, i, p, x, q int32
	var e, y, z, A, r, s, B, C, D, E, F, t, j, G int32
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v != 1 {
		goto b
	}
	k = l0 + 48
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	if f != 0 {
		goto g
	}
	if l2 == 0 {
		goto e
	}
	l = l0 + 44
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l)))
	if c == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if n == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(n)+8))
	o = 8996945
	if g == o {
		goto i
	}
	if g == 0 {
		goto j
	}
	h = g
	i = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if p != x {
		goto l
	}
	q = 1
	if p != 0 {
		h = h + q
		i = i + q
		goto k
	}
	e = 1
d:
	if e == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+36))
	z = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if z != 0 {
		goto m
	}
	r = 9104265
n:
	m.StepsLeft = a - 1
	s = Fn2154(m, c, d+15)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6836(m, l3, r, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	if D != 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	l = c + 24
	goto h
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn6835(m, l3, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		k = f
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	if l1 == 0 {
		goto b
	}
	t = l0 + 12
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(t)))
	if j == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6838(m, j, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = j + 24
	goto o
i:
	e = 1
	goto d
j:
	e = 0
	goto d
l:
	e = 0
	goto d
m:
	A = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = A
	goto n
}
func Fn7017(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, h, o, p, j, q, r, c, s, i, f, g, t, k, u int32
	var v, w, x, y, z, l, A, d int32
	e = 0
	n = m.G0
	h = n - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch p {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
		d = e
	}
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
d:
	r = 47
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(r)
	m.StepsLeft = b - 1
	c = Fn6996(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = l0 - -64
	m.StepsLeft = b - 1
	f = Fn26283(m, i)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	w = Fn12007(m, c+16, v, h+15, 1, i, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = e
	goto a
c:
	j = 0
	m.StepsLeft = b - 1
	Fn12108(m, j, 8769851, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		d = -1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	g = Fn9571(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	k = g + 16
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(u)
	d = e
	goto a
f:
	base.MemoryCopy(m, k, i, f)
	goto g
}
func Fn7042(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, c, o, p, q, r, s, g, h, i, t, u, e int32
	var f, v, j, w int32
	k = m.G0
	d = k - 4096
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-4148)))
	if o != 1 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c-4104))))
	if q == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn7017(m, c-4168)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto c
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(c-4156)))
	if g == 0 {
		goto f
	}
	i = g
g:
	m.StepsLeft = b - 1
	t = Fn12044(m, i+16, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn26283(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn9571(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(w)
c:
	m.G0 = d + 4096
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	if h == 0 {
		goto d
	}
	i = h
	goto g
h:
	base.MemoryCopy(m, j, d, e)
	goto i
}
func Fn7167(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, p, q, r, j, s, t, u, v, w, x, y, z, d, g int32
	var f, k, A, l, B, h, C, i, n, D, o, E int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn11747(m, e)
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
	v = Fn7164(m, j, u)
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
	Fn11497(m, c)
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
	Fn9609(m)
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
func Fn7446(m *base.Module, l0 int32) int32 {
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
	o = Fn7446(m, y)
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
	Fn9110(m, i, 2, 8779542, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[45]))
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
func Fn7603(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn9646(m, o, c+80, c+60, c+56)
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
	Fn9611(m, g, h, i, j, f)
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
	Fn9647(m, s)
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
	E = Fn7601(m, z, t, s, k, k, k)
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
	Fn9610(m, l, l)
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
func Fn7604(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn9646(m, n, c+80, c+60, c+56)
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
	Fn9611(m, g, h, i, j, f)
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
	Fn9647(m, r)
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
	E = Fn7601(m, z, s, r, t, t, 1)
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
	Fn9610(m, k, k)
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
func Fn7627(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9628(m, e, l)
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
	Fn9611(m, p, q, 0, r, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	t = 75658104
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
	Fn9610(m, k, k)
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
	c = Fn10130(m, s, h, 512)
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
	Fn12037(m, l1)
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
	K = Fn10202(m, l1, h)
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
func Fn7659(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9628(m, e, i)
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
	Fn9611(m, l, n, 0, o, k)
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
	A = Fn11618(m, p, c+12)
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
	Fn12102(m, 2, 8862013, c)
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
	Fn9523(m, d)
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
	Fn9610(m, h, h)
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
	Fn26296(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn7701(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(b, _consts[55]))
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
	u = Fn7702(m, e)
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
	Fn11710(m, v)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[56]))
	if v != G {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7699(m, 0)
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
	Fn9611(m, q, r, 0, t, s)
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
	Fn9610(m, h, g)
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
	n = *(*int32)(unsafe.Add(b, _consts[45]))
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
	Fn9617(m, 1, 8748640, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
h:
	z = *(*int32)(unsafe.Add(b, _consts[57]))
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
func Fn7846(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn9576(m, b, 1, f, 24)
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
	d = Fn9571(m, f&-8+24)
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
func Fn7971(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9628(m, c, h)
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
	Fn9611(m, j, l, 0, n, k)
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
	s = Fn7957(m, base.I32_extend8_s(p))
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
	Fn9618(m, 1, 8552812, 0)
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
	Fn9610(m, 0, f)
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
	o = 8837505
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
	Fn9618(m, 1, 9040624, 0)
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
func Fn7994(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	o = Fn10155(m, n, 8557517, 0)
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
	z = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	A = Fn10155(m, z, 8624686, i)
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
	w = Fn9316(m, c, d, l1, l0)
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
func Fn8058(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9638(m, k, u)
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
	Fn9611(m, x, v, 0, y, w)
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
	Fn9610(m, s, s)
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
func Fn8223(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn9641(m, e, 1)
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
	Fn9616(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	v = e
i:
	m.StepsLeft = b - 1
	Fn12033(m, v)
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
	Fn8220(m, h, J, l0)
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
	j = *(*int32)(unsafe.Add(a, _consts[60]))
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
	k = Fn10190(m, j)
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
	Fn12110(m, 8612101, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	Fn9616(m, 2, 7, l2)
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
	s = 8607164
p:
	u = s
	goto n
o:
	s = r + 16
	goto p
}
func Fn8232(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9628(m, c, j)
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
	o = Fn9628(m, e, n)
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
	r = Fn8231(m, d+16, D, p, q)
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
	Fn9611(m, v, x, 0, y, w)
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
	Fn9610(m, i, 2)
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
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn9641(m, c, 1)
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
	Fn9616(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = c
g:
	m.StepsLeft = b - 1
	Fn12033(m, j)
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
	Fn8271(m, l0, f, x)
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
	Fn9616(m, 2, 6, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto c
}
func Fn8468(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, i, v, j, w, f, x, k, l, y, z, n, o, p, q int32
	var A, B, r, s, C, g, h, d, e, D, t, E int32
	u = m.G0
	c = u - 16
	m.G0 = c
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto c
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto d
	}
	l = 1
	m.StepsLeft = b - 1
	y = Fn9635(m, f, c+12, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	n = l
	o = f
	p = 9
f:
	q = 0
	m.StepsLeft = b - 1
	Fn9611(m, p, n, q, q, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	s = r - 260
	if uint32(s) <= 151 {
		goto h
	}
	g = 0
i:
	if g != 0 {
		goto j
	}
	h = 8882321
k:
	m.StepsLeft = b - 1
	d = Fn26283(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(E)
	goto g
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = B
	goto b
c:
	j = 1
	m.StepsLeft = b - 1
	Fn9610(m, j, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		n = 0
		o = 0
		p = i
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	r = k
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[61])))
	g = C
	goto i
j:
	h = g
	goto k
l:
	base.MemoryCopy(m, t, h, d)
	goto m
}
func Fn8532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	k = Fn9628(m, c, 1)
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
	Fn9611(m, l, o, 0, p, n)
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
	Fn9738(m, C, s, l2, l3, d)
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
	Fn9734(m, y, r, l2, l3)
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
	Fn9610(m, h, h)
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
func Fn8786(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	if p == f {
		g = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	if q == 0 {
		g = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[64]))
	if r == 0 {
		g = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[65]))
	if s == 0 {
		g = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[66]))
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
	v = 23214960
	w = *(*int32)(unsafe.Add(a, _consts[62]))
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
	y = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(y)
	z = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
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
	n = Fn8765(m, l, c, c+d+4)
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
	D = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, 23214960, c)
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
	Fn8766(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn8929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, e, f, s, t, g, u int32
	var v, w, h, x, y, z, A, i int32
	j = m.G0
	b = j - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 40
	if l == 8 {
		goto d
	}
	d = 0
e:
	m.StepsLeft = c - 1
	o = Fn9649(m, k, d, 8519845, b+16)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if e == 0 {
		goto f
	}
	if l3 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = 0
	m.StepsLeft = c - 1
	u = Fn26348(m, t, g, g)
	a = m.M
	c = m.StepsLeft
	if u == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if v == 8 {
		goto g
	}
	h = 2
h:
	m.StepsLeft = c - 1
	Fn9618(m, h, 8613758, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
d:
	d = l0 + 16
	goto e
a:
	m.StepsLeft = c
	return
f:
	f = 0
	m.StepsLeft = c - 1
	Fn12108(m, f, 8465396, f)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	z = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, e, y)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto i
	}
	i = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto b
g:
	h = 1
	goto h
i:
	i = 2
	goto j
}
func Fn8955(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, b, j, k, l, f, n, o, p, q, g, h, r, s, t int32
	var u, v, w, i int32
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(c+-40))) = c + -12
	*(*int32)(unsafe.Add(a, uint32(c+-36))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -16
	if k == 8 {
		goto c
	}
	f = e
d:
	m.StepsLeft = d - 1
	n = Fn9649(m, j, f, 9052196, b)
	a = m.M
	d = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if g == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	m.StepsLeft = d - 1
	v = Fn13151(m, g, s, t, u)
	a = m.M
	d = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto f
	}
	i = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b - -64
	m.StepsLeft = d
	return
c:
	f = l0 + 16
	goto d
a:
	m.StepsLeft = d
	return
e:
	h = 0
	m.StepsLeft = d - 1
	Fn12108(m, h, 8465396, h)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	i = 2
	goto g
}
func Fn9005(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, o, p, c, q, g, r, e, s, t, u int32
	var v, w, x, y, z, h, A, B, C, D, E, f int32
	var F, G, H, I, J int64
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	k = Fn9648(m, j, 8566388, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	c = Fn11714(m, o, 8395580, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	g = 2
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		f = g
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(G) <= uint64(F) {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn9552(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	u = Fn13579(m, t, H, 0, e+8)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	h = Fn13488(m, z, I, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J + 1
	B = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	C = Fn11712(m, e, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	f = 265
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9523(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = g
	goto b
}
func Fn9021(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, q, h, g, r, s, t, i, u, v, w, x, y int32
	var z, c, A, j, f, k, B, l, C, e int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = q - 32
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	if g != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn12112(m, 8465832, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn9609(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if t == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn9015(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	y = Fn9016(m, x-32, d+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y != 0 {
		goto i
	}
	f = 2
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		e = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		e = f
		goto c
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9523(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = f
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		goto g
	}
	goto f
h:
	i = 0
	m.StepsLeft = b - 1
	Fn12108(m, i, 8663463, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto k
	}
	j = 262
l:
	e = j
	goto c
k:
	j = 6
	goto l
j:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	e = f
	goto c
}
func Fn9035(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, f, g, d, p, q, r, s, t, h, e int32
	var u, v, w, x, y int32
	var i int64
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8192
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	m.StepsLeft = b - 1
	l = Fn9648(m, k, 8627646, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = o - 32
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn12112(m, 8465832, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	m.StepsLeft = b - 1
	q = Fn9015(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = 0
	m.StepsLeft = b - 1
	e = Fn9084(m, t, h, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	i = Fn13477(m, d, v, e, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s-16))) = i
	if i == -1 {
		goto g
	}
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d != 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	m.StepsLeft = b - 1
	Fn13548(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	m.StepsLeft = b - 1
	Fn13458(m, d+8)
	a = m.M
	b = m.StepsLeft
	goto i
}
func Fn9039(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, c, p, q, r, s, i, g, t, j, k, l, u, v, f int32
	var d, e, w, n, x int32
	var y int64
	h = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	m.StepsLeft = b - 1
	q = Fn9648(m, p, 8627637, c)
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
	i = *(*int32)(unsafe.Add(a, uint32(s-32)))
	if i != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn12112(m, 8465832, 0)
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
e:
	y = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = g + 8
	m.StepsLeft = b - 1
	l = Fn13449(m, g, y, j, k)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+48))
	m.StepsLeft = b - 1
	v = Fn13586(m, u, 0, j, k)
	a = m.M
	b = m.StepsLeft
	f = v
g:
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if g != 0 {
		goto e
	}
	goto d
f:
	f = 0
	goto g
h:
	m.StepsLeft = b - 1
	d = Fn26283(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn9571(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(x)
	goto b
i:
	base.MemoryCopy(m, n, f, d)
	goto j
}
func Fn9044(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, u, v, j, k, d, w, x, y, z, A int32
	var B, C, l, e, D, f, n, E, F, h, G, H, i, o int32
	var g int64
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 16
	m.StepsLeft = b - 1
	r = Fn9648(m, q, 8486017, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = v - 32
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn12112(m, 8465832, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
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
	m.StepsLeft = b - 1
	Fn9623(m, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	x = Fn9015(m, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 65536 <= uint32(z) {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	g = Fn13506(m, d, B, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g < 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	D = m.G0
	f = D - 16
	m.G0 = f
	m.StepsLeft = b - 1
	n = Fn13478(m, d, g, f+12, 64)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E != e {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn26270(m, n, l, e)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto c
	}
	i = 1
d:
	m.G0 = f + 16
	if i != 0 {
		goto k
	}
	o = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != 0 {
		goto h
	}
	goto g
i:
	m.StepsLeft = b - 1
	Fn9618(m, 2, 8507716, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	if e != 0 {
		m.StepsLeft = b - 1
		H = Fn13483(m, d, g, l, e)
		a = m.M
		b = m.StepsLeft
		i = base.B2i32(H == 0)
		goto d
	}
	h = 0
	m.StepsLeft = b - 1
	G = Fn13483(m, d, g, h, h)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(G == h)
	goto d
k:
	o = 3
	goto l
}
func Fn9047(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, C, r, s, d, D, E, F, G, H, I, J int32
	var t, j, k, K, u, L, h, i, N, O, v, l, e, n, g, P int32
	var o, Q, w, x, p, f int32
	var q int64
	y = m.G0
	c = y - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 40
	m.StepsLeft = b - 1
	A = Fn9648(m, z, 8627612, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = C - 32
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn12112(m, 8465832, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	E = Fn9015(m, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if G == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	q = Fn13506(m, d, I, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= q {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d != 0 {
		goto h
	}
	goto g
i:
	m.StepsLeft = b - 1
	Fn9623(m, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = 0
	m.StepsLeft = b - 1
	K = Fn13449(m, d, q, k, k)
	a = m.M
	b = m.StepsLeft
	if K == k {
		p = -1
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if u&2 != 0 {
		goto m
	}
	if u&8 != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+64))
	h = L + base.I32_wrap_i64(q)<<4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+72))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	v = N
	l = O
p:
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(t == l)&base.B2i32(j == v) == 0 {
		goto q
	}
	o = 0
	if e == o {
		p = o
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	w = Q & -17
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = j
	*(*uint8)(unsafe.Add(a, uint32(e+9))) = uint8(l)
	p = o
d:
	f = p
c:
	if 0 <= f {
		goto l
	}
	goto k
m:
	m.StepsLeft = b - 1
	Fn13460(m, d+8, 25, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
n:
	m.StepsLeft = b - 1
	Fn13460(m, d+8, 34, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
o:
	v = -2118778880
	l = 3
	goto p
q:
	if e != 0 {
		g = e
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn13443(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	if n != 0 {
		g = n
		goto e
	}
	m.StepsLeft = b - 1
	Fn13460(m, d+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = j
	*(*uint8)(unsafe.Add(a, uint32(g+9))) = uint8(t)
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P | 16
	f = 0
	goto c
r:
	m.StepsLeft = b - 1
	Fn13445(m, e)
	a = m.M
	b = m.StepsLeft
	x = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	f = x
	goto c
}
func Fn9243(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, B, p, q, r, C, s, D, E, h, t, i, u, j int32
	var c, d, k, F, G, v, w, x, e, f, H, I, J, l, K, L int32
	var N, y, O, z, P, Q, R, S, T, U, A, V int32
	_ = T
	g = *(*int32)(unsafe.Add(a, _consts[72]))
	if g == 0 {
		goto a
	}
	n = 80
	m.StepsLeft = b - 1
	o = Fn26275(m, g, n)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if E != 0 {
		goto a
	}
i:
	h = *(*int32)(unsafe.Add(a, _consts[74]))
	if h == 0 {
		goto a
	}
	t = 8847404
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
	F = Fn26165(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn26165(m, k)
	a = m.M
	b = m.StepsLeft
	if F == G {
		goto d
	}
	e = c
	f = d
c:
	m.StepsLeft = b - 1
	H = Fn26165(m, f)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	J = Fn26165(m, I)
	a = m.M
	b = m.StepsLeft
	if H-J != 0 {
		goto a
	}
	l = 0
	K = *(*int32)(unsafe.Add(a, _consts[75]))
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
	T = Fn11466(m, 75657952, l0, 75655560)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[76]))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	m.StepsLeft = b
	return 0
a:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if N == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	z = O - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	Fn12032(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
e:
	m.StepsLeft = b - 1
	R = Fn11434(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 775
	*(*int32)(unsafe.Add(a, _consts[76])) = R
	goto l
f:
	p = o
	goto g
h:
	q = 112
	m.StepsLeft = b - 1
	r = Fn26275(m, g, q)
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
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
func Fn9247(m *base.Module, l0 int32) int32 {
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
	r = Fn11434(m)
	e = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(e, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(e, uint32(i))) = r
	s = *(*int32)(unsafe.Add(e, _consts[79]))
	z = *(*int32)(unsafe.Add(e, _consts[72]))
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
	A = Fn11466(m, 75657952, l0, i)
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
	Fn9250(m, r, C)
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
	n = 75655592
	o = c
	p = w
	goto b
k:
	v = 1
	if c == 0 {
		l = b
		n = 75655560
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
		n = 75655576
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
func Fn9423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, ae, af, ag, c, I, ah, ai, aj, ak, al, am, J, an, ao, ap int32
	var j, z, K, L, N, A, l, O, P, B, n, Q, R, S, C, o int32
	var T, d, e, k, f, aq, p, q, D, E, U, F, V, W, G, r int32
	var s, t, g, h, i, u, v, X, Y, H, Z, aa, ab, w, x, ar int32
	var as, y int32
	var ac int64
	_ = as
	if l2 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	af = Fn9556(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	c = af
h:
	I = 0
	base.MemoryFill(m, c+8, I, int32(136))
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(base.B2i32(l2 != I))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	ah = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if ai == 1 {
		goto i
	}
j:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn26283(m, l2)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	al = Fn11725(m, l2, aj, c, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	ad = Fn9521(m, 144)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		c = ad
		goto h
	}
c:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 4
	goto j
e:
	if l2 != 0 {
		goto k
	}
	J = 58502496
l:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	ao = Fn11712(m, c, an)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ao
	j = c + 66
	z = 15
	if (j^l3)&3 != 0 {
		goto m
	}
	K = 0
	if base.B2i32(l3&3 == K)|0 == K {
		goto n
	}
	d = l3
	e = z
	k = 1
	f = j
b:
	if k == 0 {
		w = d
		x = f
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(aq == 0)|base.B2i32(uint32(e) < 4) != 0 {
		r = d
		s = f
		t = e
		goto f
	}
	p = d
	q = f
	D = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	U = -2139062144
	if (16843008-E|E)&U != U {
		g = p
		h = q
		i = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	F = 4
	V = q + F
	W = p + F
	G = D - F
	if 3 < uint32(G) {
		p = W
		q = V
		D = G
		goto o
	}
	r = W
	s = V
	t = G
f:
	if t == 0 {
		w = r
		x = s
		goto d
	}
	g = r
	h = s
	i = t
a:
	u = g
	v = h
	X = i
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Y)
	if Y == 0 {
		w = u
		x = v
		goto d
	}
	H = 1
	Z = v + H
	aa = u + H
	ab = X - H
	if ab != 0 {
		u = aa
		v = Z
		X = ab
		goto p
	}
	w = aa
	x = Z
d:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ar)
	m.StepsLeft = b - 1
	as = Fn26283(m, w)
	a = m.M
	b = m.StepsLeft
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = y
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ac
	m.StepsLeft = b
	return c
k:
	J = 58502500
	goto l
m:
	r = l3
	s = j
	t = z
	goto f
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	if L == 0 {
		goto q
	}
	N = 14
	A = c + 67
	l = l3 + 1
	if base.B2i32(l&3 == 0)|0 != 0 {
		d = l
		e = N
		k = 1
		f = A
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(O)
	if O == 0 {
		g = l
		h = A
		i = N
		goto a
	}
	P = 13
	B = c + 68
	n = l3 + 2
	if base.B2i32(n&3 == 0)|0 != 0 {
		d = n
		e = P
		k = 1
		f = B
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Q)
	if Q == 0 {
		g = n
		h = B
		i = P
		goto a
	}
	R = 12
	S = 3
	C = c + 69
	o = l3 + S
	if base.B2i32(o&S == 0)|0 != 0 {
		d = o
		e = R
		k = 1
		f = C
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(T)
	if T == 0 {
		g = o
		h = C
		i = R
		goto a
	}
	d = l3 + 4
	e = 11
	k = 1
	f = c + 70
	goto b
q:
	g = l3
	h = j
	i = z
	goto a
}
func Fn9441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn9588(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[82]))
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
	Fn9520(m, 8777327)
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
	Fn9520(m, 8777327)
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
	Fn9525(m, c, f, 2097152)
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
func Fn9849(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9648(m, o, 8572607, c)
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
	j = 75658104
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
	Fn12108(m, l, 8485387, l)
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
	Fn12102(m, 8192, 8782484, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[45]))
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
func Fn9851(m *base.Module, l0 int32, l1 int32) {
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
	Fn9611(m, f, h, 0, g, e)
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
	Fn12102(m, 8192, 8782425, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[45]))
	if F != 0 {
		goto e
	}
	v = 75658104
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
	Fn9610(m, 0, p)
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
	t = Fn10211(m, A)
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
func Fn9907(m *base.Module, l0 int32, l1 int32) {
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
	y = *(*int32)(unsafe.Add(b, _consts[83]))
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
	w = Fn9628(m, c, v)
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
	Fn9611(m, f, d, 0, g, e)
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
	Fn9906(m, l1, l0+16, s, i, j)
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
	Fn9610(m, n, 2)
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
func Fn9991(m *base.Module, l0 int32) {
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
	Fn9991(m, j)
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
	u = int32(*(*uint8)(unsafe.Add(b, _consts[84])))
	if u != 1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, _consts[85])))
	if v&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12104(m, 64, 8389098, 0)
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
	Fn9993(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[86])) = q
	m.StepsLeft = a - 1
	Fn9992(m, 0, l0, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, _consts[86])) = s
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[86])) = l
	g = 0
	m.StepsLeft = a - 1
	n = Fn9990(m, g, l0, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		*(*int32)(unsafe.Add(b, _consts[86])) = p
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn10206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	k = Fn10204(m, a+32, a+12)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[45]))
	if n != 0 {
		goto b
	}
	e = 9104265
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
	Fn12104(m, i, 8521263, a)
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
	h = 8949107
	goto g
h:
	m.StepsLeft = c - 1
	Fn12033(m, a+80)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10525(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10520(m, g, f, l1, l0)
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
	Fn10270(m, j, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = 75657784
		goto e
	}
b:
	m.StepsLeft = b
	return 0
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[87])))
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
	Fn10270(m, l, l0)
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
func Fn10529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = Fn10266(m, l0, d, g+8, l2)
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
	O = Fn26270(m, i+16, c+16, u)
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
	P = Fn10255(m, l0, c)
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
	Y = Fn10253(m, l0, e)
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
func Fn10563(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10564(m, h, l0+t, i, l1, l0)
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
	Fn12032(m, B)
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
	Fn12032(m, G)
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
	Fn12032(m, L)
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
func Fn10657(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[88]))
	o = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(R-o) < uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = o + n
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
	r = *(*int32)(unsafe.Add(a, _consts[90]))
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
	I = Fn26270(m, g+16, d+16, v)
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
	Fn10282(m, e)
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
	K = *(*int32)(unsafe.Add(a, _consts[47]))
	L = *(*int32)(unsafe.Add(a, uint32(K+l)))
	z = L
	goto m
e:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	S = Fn10225(m, n)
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
func Fn10662(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn10659(m, l0, l1)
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
	Fn10264(m, l0)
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
	Fn11377(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn10677(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn9547(m)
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
	Fn12032(m, A)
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
func Fn11023(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[60])) = b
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
	Q = *(*int32)(unsafe.Add(a, _consts[47]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	E = R
	goto g
}
func Fn11045(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10264(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn10488(m, c, h, l1, l0)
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
	Fn11039(m, d, l, e, l1, l0)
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
	Fn10604(m, f, o, l1, l0)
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
func Fn11153(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn10268(m, e+12, g, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if j != 0 {
		goto f
	}
	k = 75657784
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
func Fn11379(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var g, h, o, p, c, q, d, i, r, e, s, t, j, k, u, v int32
	var w, x, y, f, l, z, A, n, B, C, D int32
	_, _, _, _, _ = s, u, x, z, B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g & 1023
	h = int32(uint32(g)>>10) & 1048575
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	if 524288 <= uint32(o) {
		p = *(*int32)(unsafe.Add(a, _consts[92]))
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
				r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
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
		s = 75661696
		t = *(*int32)(unsafe.Add(a, _consts[94]))
		j = 2
		k = 1
		*(*int32)(unsafe.Add(a, uint32(e))) = t<<(uint(j)%32) | k
		u = 75661712
		v = *(*int32)(unsafe.Add(a, _consts[95]))
		*(*int32)(unsafe.Add(a, _consts[95])) = v - k
		w = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, _consts[94])) = (e - w) >> (uint(j) % 32)
		m.StepsLeft = b
		return
	}
	x = 75661688
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	f = 2
	l = y + h<<(uint(f)%32)
	z = 75661696
	A = *(*int32)(unsafe.Add(a, _consts[94]))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A<<(uint(f)%32) | n
	B = 75661712
	C = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = C - n
	D = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[94])) = (l - D) >> (uint(f) % 32)
	m.StepsLeft = b
	return
}
func Fn11460(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, o, c, j, k, p, q, e, f, l, r, s, t, u, n int32
	var d, g, v int32
	h = *(*int32)(unsafe.Add(a, _consts[96]))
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
			q = *(*int32)(unsafe.Add(a, _consts[96]))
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
				Fn11460(m, c)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			t = *(*int32)(unsafe.Add(a, _consts[97]))
			if t-1 == c {
				u = *(*int32)(unsafe.Add(a, _consts[96]))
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
				*(*int32)(unsafe.Add(a, _consts[97])) = d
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
func Fn11464(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, f, h, o, p, i, j, q, c, k, r, s, t, l, d int32
	var g, u int32
	n = *(*int32)(unsafe.Add(a, _consts[96]))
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
		i = *(*int32)(unsafe.Add(a, _consts[96]))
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
				Fn11464(m, c)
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
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	if s-1 == l0 {
		t = *(*int32)(unsafe.Add(a, _consts[96]))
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
		*(*int32)(unsafe.Add(a, _consts[97])) = d
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn11692(m *base.Module, l0 int32) {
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
	c = Fn9545(m)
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
	s = Fn9581(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	d = *(*int32)(unsafe.Add(a, _consts[98]))
	e = *(*int32)(unsafe.Add(a, _consts[99]))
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
	*(*int32)(unsafe.Add(a, _consts[99])) = g
	v = 75662500
	l = *(*int32)(unsafe.Add(a, _consts[100]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if w == 1 {
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn9576(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
f:
	*(*int32)(unsafe.Add(a, _consts[100])) = h
	n = *(*int32)(unsafe.Add(a, _consts[98]))
	o = n
	i = h + n<<2
g:
	*(*int32)(unsafe.Add(a, _consts[102])) = i + 4
	*(*int32)(unsafe.Add(a, _consts[98])) = o + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	o = d
	i = u
	goto g
c:
	k = f
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn9577(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
	goto f
}
func Fn11777(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn11775(m, f)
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
	Fn10207(m, v, l0, c, l2)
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
	Fn11377(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn12033(m, c)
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
	Fn11805(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11829(m *base.Module, l0 int32) {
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
	Fn26296(m, f)
	a = m.M
	b = m.StepsLeft
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11831(m, c, 1)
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
	Fn11494(m, d)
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
	Fn9523(m, d)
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
	Fn11830(m, c)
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
	Fn26296(m, d)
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
	Fn26296(m, e)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn26296(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn11892(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn11866(m, l0)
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
	x = Fn11866(m, l1)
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
	C = Fn26270(m, z, A, B)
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
	Fn9523(m, c)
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
	Fn9523(m, d)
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
	s = Fn26270(m, p, q, r)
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
func Fn11893(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn11866(m, l0)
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
	G = Fn11866(m, l1)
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[103]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[103]))))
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
	Fn9523(m, c)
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
	Fn9523(m, d)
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[103]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[103]))))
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
func Fn12058(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12108(m, h, 8572319, h)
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
	Fn12110(m, 8466320, 0)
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
	Fn12045(m, n, d|1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn11481(m, d, f, l2)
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
	Fn12033(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, I, h, j, J, d, x, k, l, y, K, e, z, A, B, C int32
	var n, D, o, L, N, p, f, q, E, F, G, H, O, r, c, P int32
	var s, Q, R, t, i, S, T, U, V, W, u, v, w int32
	g = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == g {
		w = g
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J != 38 {
		w = g
		goto c
	}
	d = j + 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	if x&524288 != 0 {
		goto g
	}
	k = 50000
h:
	l = int32(uint32(x)>>15) & 4
	y = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	z = (y - l&1) & 58
	A = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if A < y {
		goto i
	}
	C = A & 255
	if z == C {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	n = C
j:
	D = 2
	o = int32(uint32(l)>>(uint(D)%32)) & 1
	if l&D != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	N = Fn12252(m, n, o)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		c = d
		goto a
	}
l:
	p = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(k) < uint32(p) {
		goto f
	}
	f = d + p
	q = k - p
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 <= E {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	G = Fn12633(m, f, e+12)
	b = m.M
	a = m.StepsLeft
	if G < 0 {
		c = f
		goto a
	}
	H = G
o:
	m.StepsLeft = a - 1
	O = Fn12251(m, H, o)
	b = m.M
	a = m.StepsLeft
	if O == 0 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(q) < uint32(r) {
		goto f
	}
	f = f + r
	q = q - r
	goto m
c:
	m.G0 = h + 16
	m.StepsLeft = a
	return w
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	w = v
	goto c
p:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if T != 59 {
		goto q
	}
	u = c + 1
	v = s
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(h))) = 9081198
	i = 0
	m.StepsLeft = a - 1
	Fn12319(m, l0, 1, 68, 3, i, i, i, i, 8534156, h)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	u = t
	v = g
	goto d
g:
	k = 10000000
	goto h
r:
	if c == 0 {
		goto s
	}
	if c == d {
		t = d
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn12615(m, d, c-d)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if s != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn12317(m, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	t = c
	goto e
a:
	m.G0 = e + 16
	goto r
i:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 4
	m.StepsLeft = a - 1
	B = Fn12633(m, d, e+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= B {
		n = B
		goto j
	}
	c = d
	goto a
k:
	m.StepsLeft = a - 1
	L = Fn12251(m, n, o)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		goto l
	}
	c = d
	goto a
f:
	c = 0
	goto a
n:
	F = E & 255
	if z == F {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1
	H = F
	goto o
s:
	m.StepsLeft = a - 1
	Fn12322(m, l0, 110, 8718327)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		t = d
		goto e
	}
b:
	m.StepsLeft = a
	return 0
q:
	m.StepsLeft = a - 1
	Fn12322(m, l0, 23, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	m.T0[V].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	u = c
	v = g
	goto d
}
func Fn12278(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, s, t, u, d, v int32
	var w, x, y, e, z, f, A, B, g int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if h&2 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if i != -554844497 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 1
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	p = Fn12155(m, o, 8630014, 3)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	s = Fn12155(m, r, 8496678, 5)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = s
	u = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	d = Fn12155(m, u, 8753212, 36)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if x == 0 {
		goto d
	}
	if d != 0 {
		goto g
	}
d:
	m.StepsLeft = b - 1
	Fn12317(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if z&524288 != 0 {
		goto h
	}
	f = 100000000
i:
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if B != 0 {
		goto k
	}
	g = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = A&-5 | g
	goto f
b:
	m.StepsLeft = b
	return
h:
	f = 0
	goto i
k:
	g = 4
	goto l
}
func Fn12340(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, e, g, f, q, r, h, s, i, t, u, j, k int32
	var v, l, w, x, y int32
	var d int64
	n = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = c - 1
	b = m.T0[n].(func(*base.Module, int32) int32)(m, 68)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967297
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 0
	if base.B2i32(e == g)|base.B2i32(b == g) != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + q
e:
	if l1 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = c - 1
	h = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32))(m, k)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto j
	}
c:
	x = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = c - 1
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn12587(m, l0)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c
	return b
g:
	m.StepsLeft = c
	return b
h:
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = c - 1
	m.T0[t].(func(*base.Module, int32))(m, i)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = c - 1
	Fn12587(m, l)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, b, j, e, k, f, l, g, n, o, p, q, r, s int32
	var d int64
	if l0 != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = c - 1
	b = m.T0[i].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14
	if l1 != 0 {
		goto f
	}
g:
	if l2 != 0 {
		goto h
	}
i:
	if l3 != 0 {
		goto j
	}
k:
	if l0 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	o = *(*int32)(unsafe.Add(a, _consts[106]))
	if o == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	if p == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = c
	return b
b:
	m.StepsLeft = c
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h != 0 {
		goto b
	}
	goto e
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	Fn12404(m, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = c - 1
	e = Fn12616(m, l1)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e == 0 {
		goto c
	}
	goto g
h:
	m.StepsLeft = c - 1
	f = Fn12616(m, l2)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	if f == 0 {
		goto c
	}
	goto i
j:
	m.StepsLeft = c - 1
	g = Fn12616(m, l3)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if g == 0 {
		goto c
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	goto m
n:
	m.StepsLeft = c
	return b
o:
	m.StepsLeft = c
	return b
}
func Fn12510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, R, aD, c, aE, ac, ad, S, ae, af, ag, aF, g, ah, s, ai int32
	var aG, aj, t, aH, d, aI, ak, T, aJ, aK, D, U, k, e, E, n int32
	var aL, al, F, am, u, an, aM, aN, ao, V, o, v, G, ap, aO, aP int32
	var w, x, H, aq, h, aQ, ar, aR, aS, W, aT, X, aU, as, aV, i int32
	var at, Y, aW, aX, I, Z, l, f, J, p, aY, au, K, av, y, aw int32
	var aZ, a0, ax, aa, q, z, L, ay, a1, a2, A, B, N, az, j, a3 int32
	var aA, a4, ab, aB, aC, O, P, Q, a5, a6, a7 int32
	var C int64
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	R = -1
	aD = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	c = m.T0[aD].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
	aB = r
	aC = R
t:
	O = 0
	P = aB
	Q = aC
e:
	m.StepsLeft = b - 1
	Fn12491(m, O)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 == 0 {
		m.StepsLeft = b
		return Q
	}
a:
	m.StepsLeft = b
	return 0
s:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ac
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	ad = 8998678
	if base.B2i32(l0 == ac)|0 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	S = Fn26283(m, ad)
	a = m.M
	b = m.StepsLeft
	if S <= 0 {
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ae == 0 {
		goto f
	}
	af = 0
	if af < S {
		goto v
	}
	ag = af
w:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	g = l0
	ah = ae
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah&255 != aF {
		goto i
	}
	if g == ad {
		goto y
	}
	s = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g+s))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[108]))))
	if ai != aG {
		goto i
	}
	if s == ag-1 {
		goto A
	}
	if ai != 0 {
		s = s + 1
		goto z
	}
	t = g
b:
	if t == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	as = Fn12490(m, c, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if as != 0 {
		O = c
		P = r
		Q = as
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = 0
	if i == at {
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Y != 0 {
		goto C
	}
j:
	ab = r
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	aB = ab
	aC = 0
	goto t
f:
	t = 0
	goto b
u:
	t = l0
	goto b
v:
	ag = S
	goto w
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aj != 0 {
		g = g + 1
		ah = aj
		goto x
	}
	goto f
y:
	t = g
	goto b
A:
	t = g
	goto b
B:
	aH = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	d = m.T0[aH].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if d == 0 {
		goto D
	}
	ak = 0
	if d == ak {
		goto l
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if T != 0 {
		goto E
	}
l:
	m.StepsLeft = b - 1
	aS = Fn26283(m, d)
	a = m.M
	b = m.StepsLeft
	W = aS + 1
	aT = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	X = m.T0[aT].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	if X == 0 {
		O = c
		P = d
		Q = R
		goto e
	}
	if W == 0 {
		ab = d
		goto k
	}
	base.MemoryCopy(m, X, d, W)
	ab = d
	goto k
D:
	O = c
	P = 0
	Q = R
	goto e
E:
	if T == 47 {
		goto F
	}
	D = d
	U = T
G:
	if U == 0 {
		h = D
		goto c
	}
	k = D
	e = D
	E = U
	n = ak
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch E - 46 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
n:
	V = n + 1
J:
	o = k
	v = e + 1
	G = E
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto L
	}
	w = o
	x = v - 1
	H = V
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aq != 0 {
		k = w
		e = x
		E = aq
		n = H
		goto m
	}
	h = w
c:
	if 0|base.B2i32(uint32(d) < uint32(h)) != 0 {
		goto M
	}
	aQ = 46
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aQ)
	ar = h + 1
N:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(aR)
	goto l
F:
	aJ = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	D = d + 1
	U = aK
	goto G
H:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch al - 46 {
	case 0:
		goto O
	case 1:
		ao = 2
		goto o
	default:
	}
	if al == 0 {
		h = k
		goto c
	}
	goto n
I:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	e = e + 1
	E = aL
	goto m
o:
	w = k
	x = e + ao
	H = n
	goto g
O:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if F != 0 {
		goto P
	}
	am = 0
Q:
	if am != 0 {
		goto n
	}
	if 0 < n {
		goto R
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aN != 47 {
		V = n
		goto J
	}
	if F == 0 {
		h = k
		goto c
	}
	ao = 3
	goto o
P:
	am = base.B2i32(F != 47)
	goto Q
R:
	u = k - 2
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = u + 1
	if uint32(d) < uint32(an) {
		goto T
	}
U:
	if F == 0 {
		goto V
	}
	w = an
	x = e + 3
	H = n - 1
	goto g
T:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aM != 47 {
		u = u - 1
		goto S
	}
	goto U
V:
	h = u + 1
	goto c
W:
	aP = 47
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aP)
	w = o + 1
	x = v
	H = V
	goto g
L:
	if G == 47 {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(G)
	ap = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	o = o + ap
	v = v + ap
	G = aO
	goto K
M:
	ar = h
	goto N
C:
	if Y == 47 {
		goto X
	}
	I = i
	Z = Y
Y:
	if Z == 0 {
		j = I
		goto d
	}
	l = I
	f = I
	J = Z
	p = at
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch J - 46 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
q:
	aa = p + 1
ab:
	q = l
	z = f + 1
	L = J
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != 0 {
		goto ad
	}
	A = q
	B = z - 1
	N = aa
h:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if az != 0 {
		l = A
		f = B
		J = az
		p = N
		goto p
	}
	j = A
d:
	if 1|base.B2i32(uint32(i) < uint32(j)) != 0 {
		goto ae
	}
	a3 = 46
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(a3)
	aA = j + 1
af:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(a4)
	goto j
X:
	aW = 47
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	I = i + 1
	Z = aX
	goto Y
Z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch au - 46 {
	case 0:
		goto ag
	case 1:
		ax = 2
		goto r
	default:
	}
	if au == 0 {
		j = l
		goto d
	}
	goto q
aa:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	f = f + 1
	J = aY
	goto p
r:
	A = l
	B = f + ax
	N = p
	goto h
ag:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if K != 0 {
		goto ah
	}
	av = 0
ai:
	if av != 0 {
		goto q
	}
	if 0 < p {
		goto aj
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if a0 != 47 {
		aa = p
		goto ab
	}
	if K == 0 {
		j = l
		goto d
	}
	ax = 3
	goto r
ah:
	av = base.B2i32(K != 47)
	goto ai
aj:
	y = l - 2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = y + 1
	if uint32(i) < uint32(aw) {
		goto al
	}
am:
	if K == 0 {
		goto an
	}
	A = aw
	B = f + 3
	N = p - 1
	goto h
al:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aZ != 47 {
		y = y - 1
		goto ak
	}
	goto am
an:
	j = y + 1
	goto d
ao:
	a2 = 47
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a2)
	A = q + 1
	B = z
	N = aa
	goto h
ad:
	if L == 47 {
		goto ao
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(L)
	ay = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	q = q + ay
	z = z + ay
	L = a1
	goto ac
ae:
	aA = j
	goto af
}
func Fn12687(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, X, k, v, Y, w, s, x, y, z, Z, aa, g, A, ab int32
	var l, ac, ad, B, ae, C, e, D, t, E, F, G, af, ag, h, H int32
	var ah, n, ai, aj, I, ak, J, f, K, u, L, N, O, al, am, i int32
	var P, an, o, ao, ap, Q, aq, R, j, p, r, S, T, U, V, W int32
	var ar, as, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if q == 0 {
		c = d
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(q)+52)))
	if X&1 != 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(q)+16))
	if k == 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(q)+20))
	if v == 0 {
		c = d
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if Y != 0 {
		c = d
		goto a
	}
	w = 8846327
	if base.B2i32(k == 0)|0 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn26283(m, w)
	b = m.M
	a = m.StepsLeft
	if s <= 0 {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if x == 0 {
		goto e
	}
	y = 0
	if y < s {
		goto n
	}
	z = y
o:
	Z = int32(*(*uint8)(unsafe.Add(b, _consts[109])))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[110]))))
	g = k
	A = x
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(A&255)+uint32(_consts[110]))))
	if ab != aa {
		goto h
	}
	if g == w {
		goto q
	}
	l = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(g+l))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[110]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[109]))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[110]))))
	if ad != ae {
		goto h
	}
	if l == z-1 {
		goto s
	}
	if B != 0 {
		l = l + 1
		goto r
	}
	e = g
b:
	if e == 0 {
		c = d
		goto a
	}
	D = 8849681
	if base.B2i32(e == 0)|0 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	t = Fn26283(m, D)
	b = m.M
	a = m.StepsLeft
	if t <= 0 {
		goto t
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if E == 0 {
		goto f
	}
	F = 0
	if F < t {
		goto u
	}
	G = F
v:
	af = int32(*(*uint8)(unsafe.Add(b, _consts[111])))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[110]))))
	h = e
	H = E
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(H&255)+uint32(_consts[110]))))
	if ah != ag {
		goto i
	}
	if h == D {
		goto x
	}
	n = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(h+n))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(ai)+uint32(_consts[110]))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[111]))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(I)+uint32(_consts[110]))))
	if aj != ak {
		goto i
	}
	if n == G-1 {
		goto z
	}
	if I != 0 {
		n = n + 1
		goto y
	}
	f = h
c:
	if f == 0 {
		c = d
		goto a
	}
	K = 8947671
	if base.B2i32(f == 0)|0 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	u = Fn26283(m, K)
	b = m.M
	a = m.StepsLeft
	if u <= 0 {
		goto A
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if L == 0 {
		goto g
	}
	N = 0
	if N < u {
		goto B
	}
	O = N
C:
	al = int32(*(*uint8)(unsafe.Add(b, _consts[112])))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[110]))))
	i = f
	P = L
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(P&255)+uint32(_consts[110]))))
	if an != am {
		goto j
	}
	if i == K {
		goto E
	}
	o = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(i+o))))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao)+uint32(_consts[110]))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[112]))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[110]))))
	if ap != aq {
		goto j
	}
	if o == O-1 {
		goto G
	}
	if Q != 0 {
		o = o + 1
		goto F
	}
	j = i
d:
	if j == 0 {
		c = d
		goto a
	}
	p = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(p+(j+8)))))
	S = 255
	if base.B2i32(uint32((r-48)&S) < 10)|base.B2i32(uint32((r|32-97)&S) < 26) != 0 {
		goto k
	}
	T = r - 45
	if int32(1)<<(uint(T)%32)&8197 != 0 {
		goto I
	}
	U = 0
J:
	if base.B2i32(r == 95)|U != 0 {
		goto k
	}
	V = 0
	if p == V {
		c = V
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn12615(m, j+8, p)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto l
	}
	if W != 0 {
		c = W
		goto a
	}
	m.StepsLeft = a - 1
	Fn12317(m, l0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto l
	}
	c = 0
a:
	m.StepsLeft = a
	return c
e:
	e = 0
	goto b
m:
	e = k
	goto b
n:
	z = s
	goto o
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if C != 0 {
		g = g + 1
		A = C
		goto p
	}
	goto e
q:
	e = g
	goto b
s:
	e = g
	goto b
f:
	f = 0
	goto c
t:
	f = e
	goto c
u:
	G = t
	goto v
i:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h)+1)))
	if J != 0 {
		h = h + 1
		H = J
		goto w
	}
	goto f
x:
	f = h
	goto c
z:
	f = h
	goto c
g:
	j = 0
	goto d
A:
	j = f
	goto d
B:
	O = u
	goto C
j:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(i)+1)))
	if R != 0 {
		i = i + 1
		P = R
		goto D
	}
	goto g
E:
	j = i
	goto d
G:
	j = i
	goto d
k:
	p = p + 1
	goto H
I:
	U = base.B2i32(uint32(T) <= 13)
	goto J
l:
	m.StepsLeft = a
	return 0
}
func Fn12825(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, h, s, e, j, t, k, u, l, v, w, i, n, o, p int32
	var q, c, x, y, f, z, g int32
	r = m.G0
	d = r - 16
	m.G0 = d
	m.StepsLeft = b - 1
	h = Fn12826(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h&-1024 != 55296 {
		g = h
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if t != 92 {
		i = j
		goto c
	}
	k = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if u != 117 {
		i = k
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn12826(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l&-1024 == 56320 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = w
c:
	n = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 8453415
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = -1
	c = 0
	m.StepsLeft = b - 1
	x = Fn12206(m, c, c, c, c, c, 14, n, 3, c, p, o, c, i-o, 9074754, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 <= x {
		g = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	m.StepsLeft = b - 1
	Fn12196(m, f, f, f, 14, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = q
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	g = h<<10 + l - 56613888
	goto b
}
func Fn12900(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, o, ap, e, z, p, aq, ar, as, A, q, B, C, D, r, E int32
	var F, j, at, G, H, au, I, J, h, K, c, L, s, av, aw, ax int32
	var N, t, O, P, Q, u, R, S, k, ay, T, U, az, V, W, f int32
	var X, Y, d, Z, v, aA, aB, aC, aa, w, ab, ac, ad, x, ae, af int32
	var l, aD, ag, ah, aE, ai, aj, g, ak, n, aF, al, am, aG, an, ao int32
	var i int32
	if l0 == 0 {
		i = -1
		goto a
	}
	y = 1
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+50)))
	if o&y != 0 {
		i = y
		goto a
	}
	if o&2 != 0 {
		i = 0
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch ap + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto u
	case 1, 4:
		al = o
		goto m
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto e
	default:
		i = -1
	case 18:
		goto v
	case 19, 20, 21:
		goto w
	}
a:
	m.StepsLeft = a
	return i
n:
	*(*uint16)(unsafe.Add(b, uint32(l0)+50)) = uint16(ao)
	i = an
	goto a
e:
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+50)))
	an = 0
	ao = aG | 2
	goto n
m:
	am = 1
	an = am
	ao = al | am
	goto n
i:
	switch n {
	case 0:
		goto e
	case 1:
		goto x
	default:
		i = n
		goto a
	}
w:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if Y == 0 {
		i = 1
		goto a
	}
	d = Y
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		g = -1
		goto b
	}
	Z = 1
	v = int32(*(*uint16)(unsafe.Add(b, uint32(d)+50)))
	if v&Z != 0 {
		g = Z
		goto b
	}
	if v&2 != 0 {
		g = 0
		goto b
	}
	aA = *(*int32)(unsafe.Add(b, uint32(d)))
	switch aA + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto z
	case 1, 4:
		ag = v
		goto o
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto f
	default:
		g = -1
	case 18:
		goto A
	case 19, 20, 21:
		goto B
	}
b:
	if g != 1 {
		n = g
		goto i
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if ak != 0 {
		d = ak
		goto y
	}
	i = 1
	goto a
v:
	K = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if K == 0 {
		goto e
	}
	c = K
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		f = -1
		goto c
	}
	L = 1
	s = int32(*(*uint16)(unsafe.Add(b, uint32(c)+50)))
	if s&L != 0 {
		f = L
		goto c
	}
	if s&2 != 0 {
		f = 0
		goto c
	}
	av = *(*int32)(unsafe.Add(b, uint32(c)))
	switch av + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto D
	case 1, 4:
		T = s
		goto p
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto g
	default:
		f = -1
	case 18:
		goto E
	case 19, 20, 21:
		goto F
	}
c:
	if f != 0 {
		n = f
		goto i
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if X != 0 {
		c = X
		goto C
	}
	goto e
u:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e == 0 {
		h = -1
		goto d
	}
	z = 1
	p = int32(*(*uint16)(unsafe.Add(b, uint32(e)+50)))
	if p&z != 0 {
		h = z
		goto d
	}
	if p&2 != 0 {
		h = 0
		goto d
	}
	aq = *(*int32)(unsafe.Add(b, uint32(e)))
	switch aq + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto G
	case 1, 4:
		G = p
		goto q
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto h
	default:
		h = -1
	case 18:
		goto H
	case 19, 20, 21:
		goto I
	}
d:
	n = h
	goto i
r:
	*(*uint16)(unsafe.Add(b, uint32(e)+50)) = uint16(J)
	h = I
	goto d
h:
	au = int32(*(*uint16)(unsafe.Add(b, uint32(e)+50)))
	I = 0
	J = au | 2
	goto r
q:
	H = 1
	I = H
	J = G | H
	goto r
j:
	switch j {
	case 0:
		goto h
	case 1:
		goto J
	default:
		h = j
		goto d
	}
I:
	D = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if D == 0 {
		h = 1
		goto d
	}
	r = D
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn12900(m, r)
	b = m.M
	a = m.StepsLeft
	if E != 1 {
		j = E
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(r)+32))
	if F != 0 {
		r = F
		goto K
	}
	h = 1
	goto d
H:
	A = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if A == 0 {
		goto h
	}
	q = A
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn12900(m, q)
	b = m.M
	a = m.StepsLeft
	if B != 0 {
		j = B
		goto j
	}
	C = *(*int32)(unsafe.Add(b, uint32(q)+32))
	if C != 0 {
		q = C
		goto L
	}
	goto h
G:
	ar = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	as = Fn12900(m, ar)
	b = m.M
	a = m.StepsLeft
	j = as
	goto j
J:
	at = int32(*(*uint16)(unsafe.Add(b, uint32(e)+50)))
	G = at
	goto q
s:
	*(*uint16)(unsafe.Add(b, uint32(c)+50)) = uint16(W)
	f = V
	goto c
g:
	az = int32(*(*uint16)(unsafe.Add(b, uint32(c)+50)))
	V = 0
	W = az | 2
	goto s
p:
	U = 1
	V = U
	W = T | U
	goto s
k:
	switch k {
	case 0:
		goto g
	case 1:
		goto M
	default:
		f = k
		goto c
	}
F:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if Q == 0 {
		f = 1
		goto c
	}
	u = Q
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn12900(m, u)
	b = m.M
	a = m.StepsLeft
	if R != 1 {
		k = R
		goto k
	}
	S = *(*int32)(unsafe.Add(b, uint32(u)+32))
	if S != 0 {
		u = S
		goto N
	}
	f = 1
	goto c
E:
	N = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if N == 0 {
		goto g
	}
	t = N
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	O = Fn12900(m, t)
	b = m.M
	a = m.StepsLeft
	if O != 0 {
		k = O
		goto k
	}
	P = *(*int32)(unsafe.Add(b, uint32(t)+32))
	if P != 0 {
		t = P
		goto O
	}
	goto g
D:
	aw = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	ax = Fn12900(m, aw)
	b = m.M
	a = m.StepsLeft
	k = ax
	goto k
M:
	ay = int32(*(*uint16)(unsafe.Add(b, uint32(c)+50)))
	T = ay
	goto p
t:
	*(*uint16)(unsafe.Add(b, uint32(d)+50)) = uint16(aj)
	g = ai
	goto b
f:
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(d)+50)))
	ai = 0
	aj = aE | 2
	goto t
o:
	ah = 1
	ai = ah
	aj = ag | ah
	goto t
l:
	switch l {
	case 0:
		goto f
	case 1:
		goto P
	default:
		g = l
		goto b
	}
B:
	ad = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if ad == 0 {
		g = 1
		goto b
	}
	x = ad
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ae = Fn12900(m, x)
	b = m.M
	a = m.StepsLeft
	if ae != 1 {
		l = ae
		goto l
	}
	af = *(*int32)(unsafe.Add(b, uint32(x)+32))
	if af != 0 {
		x = af
		goto Q
	}
	g = 1
	goto b
A:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if aa == 0 {
		goto f
	}
	w = aa
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ab = Fn12900(m, w)
	b = m.M
	a = m.StepsLeft
	if ab != 0 {
		l = ab
		goto l
	}
	ac = *(*int32)(unsafe.Add(b, uint32(w)+32))
	if ac != 0 {
		w = ac
		goto R
	}
	goto f
z:
	aB = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	aC = Fn12900(m, aB)
	b = m.M
	a = m.StepsLeft
	l = aC
	goto l
P:
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(d)+50)))
	ag = aD
	goto o
x:
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+50)))
	al = aF
	goto m
}
func Fn12948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, e, q, r, h, s, t, u, f, i, g, v, w, j, k int32
	var c, x, y, z, A, B, C, l, n, o, D int32
	d = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	if l0 != 0 {
		goto c
	}
	f = d
	i = d
	g = 0
d:
	if g|f == 0 {
		goto e
	}
	j = g
	k = i
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l8
	c = 0
	m.StepsLeft = b - 1
	x = Fn12199(m, f, j, k, l0, l1, 16, l2, l3, c, c, l4, l5, l6, c, c, l7, l8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 <= x {
		goto b
	}
	if l0 != 0 {
		goto g
	}
	l = 0
	n = d
	o = 0
h:
	m.StepsLeft = b - 1
	Fn12196(m, o, n, l, 16, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 2 {
		goto b
	}
	if l3 != 1 {
		goto i
	}
	h = 12
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	f = s
	i = t
	g = u
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	h = 8
	goto j
e:
	v = *(*int32)(unsafe.Add(a, _consts[113]))
	w = *(*int32)(unsafe.Add(a, _consts[114]))
	j = w
	k = v
	goto f
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = A
	n = B
	o = C
	goto h
}
func Fn12955(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, c, r, s, d, t, j, k, l, u, v, w, x, n, y int32
	var z, A, B, C, o, D, E, e, f, g, h, F, p, G, H, I int32
	var J int32
	i = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	Fn12941(m, c+12, l0, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if j != 0 {
		goto f
	}
	if d != 0 {
		f = i
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn12630(m, 0, 9018702)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
c:
	f = e
	g = e
b:
	h = 0
	m.StepsLeft = a - 1
	Fn12932(m, l0, 2, 3035, l1, h, 9097125, t, g, h, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p != 0 {
		goto g
	}
h:
	if f != 0 {
		goto i
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	D = Fn12630(m, o, 9018702)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto c
f:
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if k == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	u = Fn12616(m, 8389528)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn12630(m, u, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn12630(m, w, 8389356)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		o = n
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn12630(m, n, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto c
j:
	l = 0
	if d != 0 {
		f = l
		g = d
		goto b
	}
	o = l
	goto e
g:
	G = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	goto h
i:
	I = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, r, s, h, t, i, e, k, u, v, w, x, l, y int32
	var z, A, n, d, B, o, C, D, f, j, E, F, G, p, H, I int32
	g = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	Fn12941(m, c+12, l0, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn12630(m, s, 9097127)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	i = 0
	if l2 == i {
		n = g
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	k = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if k == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	u = Fn12616(m, 8389528)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn12630(m, u, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn12630(m, w, 8389356)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		o = l
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn12630(m, l, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
g:
	j = 0
	m.StepsLeft = a - 1
	Fn12932(m, l0, 2, l1, i, i, h, f, j, j, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p != 0 {
		goto h
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	C = Fn12630(m, o, 9018702)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
	goto g
b:
	d = 0
	m.StepsLeft = a - 1
	Fn12932(m, l0, 2, l1, d, d, h, n, d, d, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
f:
	if e != 0 {
		n = e
		goto b
	}
	o = 0
	goto c
h:
	H = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13113(m *base.Module, l0 int32) int32 {
	c := m.M
	var f, p, g, d, a, h, i, q, e, r, s, t, u, j, k, v int32
	var b, l, w, x, y, z, n, o, A int32
	f = 1
	p = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	g = p & 15
	if uint32(g) <= uint32(f) {
		goto a
	}
	d = g
b:
	a = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if a <= 0 {
		goto c
	}
	b = a - 1
	l = 100
	w = base.I32_div_u_s(b, l)
	x = base.I32_div_u_s(b, int32(400))
	y = base.I32_rem_u_s(a, l)
	if a&3 == 0 {
		goto d
	}
e:
	z = base.I32_rem_u_s(a, int32(400))
	if z != 0 {
		goto f
	}
	n = 24151760
g:
	o = n
h:
	A = *(*int32)(unsafe.Add(c, uint32(o+d<<2-4)))
	return int32(uint32(b)>>2) - w + x + b*365 + A
a:
	d = f
	goto b
c:
	h = 0
	i = h - a
	q = base.I32_rem_u_s(i, int32(100))
	e = a + 1
	r = base.I32_div_s(e, int32(400))
	s = base.I32_div_s(e, int32(-100))
	t = base.I32_div_s(e, int32(4))
	if a&3 == h {
		goto i
	}
j:
	u = base.I32_rem_u_s(i, int32(400))
	if u != 0 {
		goto k
	}
	j = 24151760
l:
	k = j
m:
	v = *(*int32)(unsafe.Add(c, uint32(k+d<<2-4)))
	return v + (t + a*365 + s + r)
i:
	if q != 0 {
		k = 24151760
		goto m
	}
	goto j
k:
	j = 24151808
	goto l
d:
	if y != 0 {
		o = 24151760
		goto h
	}
	goto e
f:
	n = 24151808
	goto g
}
func Fn13130(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, q, r, f, s, h, t, u, n, v, i, w, j, x int32
	var y, z, A, B, o, p, C, D, E, F, G, H, I, J, K, L int32
	var d, e, g int32
	k = 0
	if l0 == k {
		goto e
	}
	c = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(l)))
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	f = r
h:
	if f == 0 {
		g = c
		goto c
	}
	if f == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)+8))
	h = s
j:
	if h == 0 {
		g = c
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	switch t - 7 {
	case 0:
		i = c
		goto d
	case 1:
		goto k
	case 2, 3:
		goto l
	case 4, 5:
		goto m
	case 6, 7, 8:
		goto n
	case 9:
		goto o
	default:
		g = c
	}
c:
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return -1
g:
	f = 0
	goto h
i:
	h = 0
	goto j
b:
	if 0 <= d {
		c = d + e
		goto f
	}
	g = -1
	goto c
o:
	m.StepsLeft = a - 1
	K = Fn13131(m, l0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
	e = c
	goto b
n:
	m.StepsLeft = a - 1
	I = Fn13136(m, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
	e = c
	goto b
m:
	m.StepsLeft = a - 1
	G = Fn13135(m, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	e = c
	goto b
l:
	m.StepsLeft = a - 1
	E = Fn13134(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	e = c
	goto b
d:
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	j = Fn12611(m, w, 8947328)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if y != 0 {
		goto p
	}
	o = j
	p = i
q:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn12521(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = o
	e = p
	goto b
k:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	n = Fn12611(m, u, 8838725)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n < 0 {
		goto r
	}
	i = n + c
	goto d
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a
	return -1
p:
	if j < 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	A = Fn12611(m, z, 9104214)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = A
	p = j + i
	goto q
s:
	m.StepsLeft = a
	return -1
}
func Fn13138(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, t, j, u, v, e, w, f, x, k, y, z, g, A, h int32
	var B, l, C, n, D, o, E, p, F, G, q, H, I, r, J, K int32
	var s, L, c int32
	i = 0
	d = -1
	if base.B2i32(l0 == i)|base.B2i32(l1 == i) != 0 {
		c = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	e = v
e:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = w
g:
	if f == 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch x - 1 {
	case 0:
		o = i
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
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn12611(m, E, 9061882)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if p < 0 {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn12611(m, G, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if q < 0 {
		c = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	r = Fn12611(m, I, 8947755)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if r < 0 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	s = Fn12582(m, K, 1, l0+28)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if s < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	c = o + p + q + r + s
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	g = z
j:
	if g == 0 {
		c = d
		goto a
	}
	if g == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = A
l:
	if h == 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if B != 2 {
		c = d
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn12582(m, C, l, l0+28)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if n < 0 {
		c = d
		goto a
	}
	o = n
	goto c
i:
	g = 0
	goto j
k:
	h = 0
	goto l
b:
	m.StepsLeft = b
	return 0
}
func Fn13189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, G, H, k, I, J, K, l, L, n, N, O, P, o, Q, R int32
	var p, q, r, d, S, s, t, u, T, U, ar, V, as, W, c, e int32
	var at, f, au, X, Y, Z, aa, ab, ac, ad, v, w, ae, af, ag, ah int32
	var g, x, ai, aj, ak, al, y, z, am, an, A, B, C, ao, ap, D int32
	var E, F, aq, av, aw, ax, h, i, ay int32
	j = 0
	if base.B2i32(l0 == j)|base.B2i32(l1 == j) != 0 {
		i = j
		goto a
	}
	if l2 != 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if G != 0 {
		goto f
	}
	l = 5
g:
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[115]))))
	if L == 255 {
		goto c
	}
	n = l
	N = L
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = N & 255 << 3
	P = *(*int32)(unsafe.Add(b, uint32(O)+uint32(_consts[116])))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if base.B2i32(o == 0)|base.B2i32(o != Q) != 0 {
		s = o
		t = Q
		goto d
	}
	R = 1
	p = P + R
	q = l1 + R
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if d == 0 {
		s = d
		t = r
		goto d
	}
	S = 1
	if d == r {
		p = p + S
		q = q + S
		goto i
	}
	s = d
	t = r
d:
	if s-t == 0 {
		goto j
	}
	if n <= 62 {
		goto k
	}
	u = 0
l:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[115]))))
	if T != 255 {
		n = u
		N = T
		goto h
	}
c:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if U != 0 {
		goto m
	}
n:
	W = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c == W {
		i = W
		goto a
	}
	e = 0
	at = m.G0
	f = at - 16
	m.G0 = f
	if base.B2i32(c == e)|base.B2i32(l1 == e) != 0 {
		h = e
		goto b
	}
	au = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if au == 0 {
		h = e
		goto b
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = base.I32_rotl(X, int32(15))
	Z = X ^ 15104
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aa != 0 {
		goto o
	}
	ag = Y
	ah = Z
p:
	g = ah * 9
	x = base.I32_rotl(ag+g, int32(7)) * 5
	if l2 == 0 {
		A = x
		B = g
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if ai == 0 {
		A = x
		B = g
		goto e
	}
	aj = ai
	ak = x
	al = g
	y = l2 + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = (al + aj&255) * 9
	am = base.I32_rotl(z+ak, int32(7)) * 5
	an = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if an != 0 {
		aj = an
		ak = am
		al = z
		y = y + 1
		goto q
	}
	A = am
	B = z
e:
	C = 0
	ao = B * 9
	ap = 5
	D = base.I32_rotl(A+ao, int32(7)) * ap
	E = D ^ ao + base.I32_rotl(D, int32(14))
	F = E ^ D + base.I32_rotl(E, int32(26))
	aq = F ^ E + base.I32_rotl(F, ap)
	m.StepsLeft = a - 1
	av = Fn12218(m, c, l1, l2, C, aq^F+base.I32_rotl(aq, int32(24)), f+12)
	b = m.M
	a = m.StepsLeft
	aw = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if aw == C {
		h = C
		goto b
	}
	ax = *(*int32)(unsafe.Add(b, uint32(av)+16))
	h = ax
b:
	m.G0 = f + 16
	i = h
a:
	m.StepsLeft = a
	return i
j:
	ay = *(*int32)(unsafe.Add(b, uint32(O)+uint32(_consts[117])))
	m.StepsLeft = a
	return ay
f:
	H = G
	k = l1 + 1
	I = 5381
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = I*33 + H&255
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if K != 0 {
		H = K
		k = k + 1
		I = J
		goto r
	}
	l = J & 63
	goto g
k:
	u = n + 1
	goto l
m:
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	m.StepsLeft = a - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, ar, l1, l2)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto s
	}
	if V != 0 {
		i = V
		goto a
	}
	goto n
s:
	m.StepsLeft = a
	return 0
o:
	ab = aa
	ac = Y
	ad = Z
	v = l1 + 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = (ad + ab&255) * 9
	ae = base.I32_rotl(w+ac, int32(7)) * 5
	af = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if af != 0 {
		ab = af
		ac = ae
		ad = w
		v = v + 1
		goto t
	}
	ag = ae
	ah = w
	goto p
}
func Fn13191(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, i, j, k, f, l, n, g, o, p, q, r, d, s int32
	var t int32
	var u, v, w, x, y, z int64
	e = 0
	if l0 == e {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch j - 1 {
	case 0, 8:
		goto e
	case 1, 2:
		d = c
		goto b
	case 3:
		goto f
	default:
	case 7:
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
b:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return 0
c:
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	m.StepsLeft = b
	return c
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	g = Fn13185(m, 0, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b
	return c
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	f = Fn12616(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	if f == 0 {
		goto c
	}
	m.StepsLeft = b
	return c
}
func Fn13475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, c, e, u, j, k, l, n, o, d, f, v, p, q, r int32
	var s, t, g int32
	h = 0
	if l3&256 == h {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto a
	}
	c = i
	e = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if l2 == u {
		goto e
	}
	j = e
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		c = k
		e = j
		goto d
	}
a:
	if l3&512 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto b
	}
	d = o
	f = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if l2 == v {
		goto h
	}
	p = f
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		d = q
		f = p
		goto g
	}
b:
	t = 0
	if l4 != 0 {
		goto j
	}
k:
	g = t
c:
	m.StepsLeft = b
	return g
l:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if l1 != 0 {
		goto m
	}
n:
	if l == 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		g = n
		goto c
	}
	goto a
e:
	if e&65535 == 0 {
		goto l
	}
	j = e + 1
	goto f
m:
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(l)
	goto n
o:
	m.StepsLeft = b
	return 24153660
p:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if l1 != 0 {
		goto q
	}
r:
	if r == 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		g = s
		goto c
	}
	goto b
h:
	if f&65535 == 0 {
		goto p
	}
	p = f + 1
	goto i
q:
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(r)
	goto r
s:
	m.StepsLeft = b
	return 24153660
j:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto k
}
func Fn13566(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, g, c, h, l, i, e, n, o, p, d int64
	var q, r, j, s, t, u, v, w, x, y, z int32
	k = -1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if q != 0 {
		d = k
		goto a
	}
	if l2 < 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if r == 0 {
		goto b
	}
	if l1|base.B2i32(l2 == 0) != 0 {
		goto d
	}
b:
	j = l0 + 12
	if j != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return d
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if s != 0 {
		d = k
		goto a
	}
	f = 0
	if l2 == f {
		d = f
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if t&1 != 0 {
		d = f
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if u == 1 {
		goto g
	}
	g = 0
h:
	if uint64(l2) <= uint64(g) {
		e = 1
		goto c
	}
	c = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn13521(m, l0, l1+base.I32_wrap_i64(c), l2-c, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto j
	}
	if h < 0 {
		goto k
	}
	if base.B2i32(h == 0) == 0 {
		goto l
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(z)
	e = c
c:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	o = n + e
	if uint64(o) < uint64(n) {
		goto m
	}
	p = o
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = p
	d = e
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 18
	goto f
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(v)
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(w)
	g = 1
	goto h
j:
	m.StepsLeft = b
	return 0
k:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+53)) = uint8(y)
	if c == 0 {
		goto o
	}
	l = c
p:
	m.StepsLeft = b
	return l
o:
	l = -1
	goto p
l:
	i = c + h
	if uint64(l2) <= uint64(i) {
		e = i
		goto c
	}
	c = i
	goto i
m:
	p = -1
	goto n
}
func Fn13639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, d, c, f, g, l, n, s, h, t, u, v, w, e, i int32
	var o, p, q, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 4 <= uint32(l3) {
		goto a
	}
	q = j
	r = -2
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	m.StepsLeft = b
	return r
c:
	if 0 <= e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b
	return g
a:
	k = 4
	d = k
	c = j
	f = l3 - k
	g = -1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = d - 4
	n = l + l2
	if c != 0 {
		goto f
	}
	h = l2 + d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h-3))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	e = t<<16 | u<<24 | v<<8 | w
g:
	if e != 65279 {
		goto h
	}
	i = c
i:
	o = g - 8
	if 4 <= uint32(f) {
		goto j
	}
k:
	q = i
	r = o - 1
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	e = s
	goto g
h:
	if e != -131072 {
		goto c
	}
	i = c ^ 1
	goto i
j:
	p = 4
	if uint32(l) < 1073741819 {
		d = d + p
		c = i
		f = f - p
		g = o
		goto e
	}
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b
	return d
}
func Fn13793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var g, h, c, i, b, d, e, j, a int32
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l2))))
	if 62 <= uint32((g-48)&255) {
		goto c
	}
d:
	if uint32(l3) < 2 {
		a = -2
		goto a
	}
	c = -1
	i = int32(*(*uint8)(unsafe.Add(f, uint32(l2)+1)))
	if 93 < uint32((i-33)&255) {
		a = c
		goto a
	}
	b = g*94 + i
	if uint32(b) <= 3604 {
		goto e
	}
	if uint32(b) <= 3886 {
		goto f
	}
	if uint32(b) <= 4544 {
		goto g
	}
	if 10345 < uint32(b) {
		a = c
		goto a
	}
	d = -9090
	e = 24230352
b:
	j = int32(*(*uint16)(unsafe.Add(f, uint32(e+b<<1+d))))
	if j == 65533 {
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = j
	a = 2
a:
	return a
c:
	h = g - 34
	if base.B2i32(9 < uint32(h))|base.B2i32(int32(1)<<(uint(h)%32)&945 == 0) != 0 {
		a = -1
		goto a
	}
	goto d
e:
	if 3310 <= uint32(b) {
		a = c
		goto a
	}
	d = -6458
	e = 24229232
	goto b
f:
	if 3793 <= uint32(b) {
		a = c
		goto a
	}
	d = -7210
	e = 24229408
	goto b
g:
	if 4162 <= uint32(b) {
		a = c
		goto a
	}
	d = -7774
	e = 24229792
	goto b
}
func Fn13820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, f, c, g, h, d, i, j, k, l, n, e int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	if 0 <= a {
		goto b
	}
	if 93 < uint32((a+95)&255) {
		goto c
	}
	if uint32(l3) < 2 {
		e = -2
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	if 93 < uint32((f+95)&255) {
		goto d
	}
	c = a & 127
	g = 255
	if base.B2i32(8 < uint32((c-33)&g))&base.B2i32(71 < uint32((c-48)&g)) != 0 {
		goto e
	}
	h = f & 127
	if 93 < uint32((h-33)&255) {
		goto f
	}
	d = c*94 + h
	if 4544 < uint32(d) {
		goto g
	}
	if 3965 < uint32(d) {
		goto h
	}
	i = 24259680
	j = -6270
i:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i+d<<1+j))))
	if k == 65533 {
		e = -1
		goto a
	}
	l = k
	n = 2
j:
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	e = n
a:
	return e
b:
	l = a
	n = 1
	goto j
c:
	return -1
d:
	return -1
e:
	return -1
f:
	return -1
g:
	i = 24261344
	j = -9090
	goto i
h:
	return -1
}
func Fn13850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, f, c, g, h, b, i, j, k, l, e int32
	a = int32(*(*int8)(unsafe.Add(d, uint32(l2))))
	f = a & 255
	if 0 <= a {
		goto b
	}
	if 93 < uint32((a+95)&255) {
		goto c
	}
	if uint32(l3) < 2 {
		e = -2
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(d, uint32(l2)+1)))
	g = 255
	if base.B2i32(uint32((c+-64)&g) < 63)|base.B2i32(uint32((c+95)&g) <= 93) == 0 {
		goto d
	}
	if base.B2i32(uint32(a) < 4294967240)|base.B2i32(uint32((a+55)&255) <= 48) == 0 {
		goto e
	}
	if 160 < uint32(c) {
		goto f
	}
	h = -64
g:
	b = f*157 + c + h - 25277
	if uint32(b) <= 6279 {
		goto h
	}
	if 13931 < uint32(b) {
		goto i
	}
	i = b<<1 + 24726624
j:
	j = int32(*(*uint16)(unsafe.Add(d, uint32(i))))
	if j == 65533 {
		e = -1
		goto a
	}
	k = j
	l = 2
k:
	*(*int32)(unsafe.Add(d, uint32(l1))) = k
	e = l
a:
	return e
b:
	k = f
	l = 1
	goto k
c:
	return -1
d:
	return -1
e:
	return -1
f:
	h = -98
	goto g
h:
	if !(6120 < uint32(b)) {
		i = b<<1 + 24726928
		goto j
	}
	return -1
i:
	return -1
}
func Fn13864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, n, l, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	f = e - 135
	if 6 < uint32(f) {
		goto b
	}
	if int32(1)<<(uint(f)%32)&97 == 0 {
		goto c
	}
	if uint32(l2) < 2 {
		d = -2
		goto a
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	g = 255
	if base.B2i32(uint32((b+-64)&g) < 63)|base.B2i32(uint32((b+95)&g) <= 93) == 0 {
		goto d
	}
	if 160 < uint32(b) {
		goto e
	}
	h = -64
f:
	c = e*157 + b + h - 20096
	if uint32(c) <= 1883 {
		goto g
	}
	if 2072 < uint32(c) {
		goto h
	}
	i = 24836880
	j = -3768
i:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+(i+c<<1)))))
	n = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&1020)+uint32(_consts[118])))
	l = k&255 | n
	if l == 65533 {
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	d = 2
a:
	return d
b:
	return -1
c:
	return -1
d:
	return -1
e:
	h = -98
	goto f
g:
	if !(1157 <= uint32(c)) {
		i = 24836432
		j = -2198
		goto i
	}
	return -1
h:
	return -1
}
func Fn13926(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, g, h, f, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z int32
	_, _ = u, w
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	c = l2 * 20
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + c
	e = int32(*(*int8)(unsafe.Add(a, uint32(d-19))))
	if e <= -7 {
		goto f
	}
g:
	f = c - 20
	if f != 0 {
		c = f
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(l1) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(l) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(d-4)))
	m.StepsLeft = b - 1
	Fn14125(m, l0, e, g)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if o != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	if q != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn13922(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 75669648
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = v - s
	w = 75669684
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = x - 1
	goto k
}
func Fn13957(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y int32
	var d, z, A int64
	e = m.G0
	c = e - 352
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if f&128 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, g, c - -64)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		goto d
	}
	d = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if uint64(d) <= 1 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	m.StepsLeft = b - 1
	Fn13917(m, 28, 8530850, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = c + 352
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	m.StepsLeft = b - 1
	Fn13917(m, 28, 8527895, c+48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, c+208)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		goto g
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	m.StepsLeft = b - 1
	Fn13917(m, 28, 8530132, c+32)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	if base.I32_wrap_i64(d) == 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn13917(m, 28, 8530160, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
g:
	z = *(*int64)(unsafe.Add(a, uint32(c)+216))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if z == A {
		goto a
	}
	goto c
	goto c
}
func Fn13978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, g, k, l, n, o, p, q, r, s, t, u int32
	var v, e, h, w int64
	var x, f float64
	_, _, _ = k, o, t
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j < 2 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if g == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = m.T0[g].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	h = v
e:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = (h - w) * 1000000
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+90)))
	if q&2 != 0 {
		goto f
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+136)) = 0
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, d, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	f = base.F64_mul(x, float64(8.64e+07))
	if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
		e = int64(-9223372036854775807 - 1)
		goto d
	}
	if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
		e = 9223372036854775807
		goto d
	}
	e = base.I64_trunc_sat_f64_s(f)
d:
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	h = e
	goto e
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, r, l1, c+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13990(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, r, h, i, s, t, j, f, b, u, k, l, v, w, x, y int32
	var g, z, n, A, o, B, p, C, q, e int32
	d = 0
	if l1 < d {
		e = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+153)))
	h = r & 3
	if h != 0 {
		goto d
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(t) <= uint32(l1) {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = j + l1*40
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if j == 0 {
		g = d
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	l = 514
	if k&l != l {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if v != 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = w
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if uint32(z) <= uint32(u) {
		e = g
		goto a
	}
	n = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if A != 0 {
		e = n
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(o)
	B = *(*int32)(unsafe.Add(a, uint32(b)+312))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	if p != 0 {
		goto e
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+318)))
	q = C
f:
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(q)
	e = n
a:
	m.StepsLeft = c
	return e
d:
	if h == 1 {
		goto g
	}
	i = 4
h:
	if uint32(i) <= uint32(l1) {
		e = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1<<2+h<<5)+uint32(_consts[121])))
	m.StepsLeft = c
	return s
g:
	i = 8
	goto h
c:
	if k&1 != 0 {
		g = d
		goto b
	}
	m.StepsLeft = c - 1
	x = Fn13935(m, f, 1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = x
		goto b
	}
	m.StepsLeft = c
	return 0
e:
	q = 0
	goto f
}
func Fn14171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, j, k, d, l, n, o, e, p, z, A, q, r, s, t, u int32
	var v, c, B, C, f, g, h, w, D, E, F, x, y, G int32
	i = 0
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if j != 0 {
		goto b
	}
	e = i
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if p != 0 {
		goto d
	}
	r = l0 + 4
	s = l0 + 8
e:
	t = *(*int32)(unsafe.Add(b, uint32(r)))
	if t != 0 {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(b, _consts[122]))
	m.StepsLeft = a
	return G
b:
	k = j
	d = l1 + 1
	l = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = (l + k&223) * -1640531535
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if o != 0 {
		k = o
		d = d + 1
		l = n
		goto h
	}
	e = n
	goto c
d:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = base.I32_rem_u_s(e, z)
	q = p + A<<3
	r = q
	s = q + 4
	goto e
f:
	u = s
	v = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(u)))
	B = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if e != B {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = C
	g = l1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if h == w {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[123]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[123]))))
	if E != F {
		goto a
	}
l:
	x = 1
	f = f + x
	g = g + x
	goto j
a:
	y = v - 1
	if y != 0 {
		u = c
		v = y
		goto i
	}
	goto g
k:
	if h != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a
	return D
}
func Fn14181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var X, Y, Z, aa, n, ab, r, ac, s, ad, t, ae, af, ag, ah int64
	var aG, aH, u, ai, k, v, aI, w, x, y, z, aj, aJ, ak, al, aK int32
	var aL, aM, g, A, aN, B, C, am, aO, an, ao, ap, D, E, aP, F int32
	var aq, G, H, ar, aQ, I, as, aR, J, at, d, e, h, au, aS, K int32
	var L, i, f, o, aT, N, c, p, aU, O, P, Q, av, aw, ax, ay int32
	var l, R, az, aV, aW, aA, j, aB, q, S, T, U, aX, aY, V, aC int32
	var aD, W, aE, aF int32
	_ = aL
	X = 0
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aG != 48 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if aH|32 != 120 {
		goto b
	}
	u = 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = 1
	k = u + ai
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0+u+ai))))
	if v == 48 {
		u = k
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[124]))))
	if aI&8 == 0 {
		goto l
	}
	w = k
	x = v
	Y = X
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	Z = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(x<<(uint(y)%32)))>>7)&9+x)&15) | Y<<4
	z = w + y
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l0+w+y))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aj)+uint32(_consts[124]))))
	if aJ&8 != 0 {
		w = z
		x = aj
		Y = Z
		goto m
	}
	ak = z
	aa = Z
	al = l0 + z
n:
	*(*int64)(unsafe.Add(b, uint32(l1))) = aa
	if 16 < ak-k {
		aF = 2
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	m.StepsLeft = a
	return base.B2i32(aK != 0)
c:
	m.StepsLeft = a
	return aF
b:
	aL = 8949505
	aM = m.G0
	g = aM - 32
	n = 0
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = n
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(g))) = n
	A = int32(*(*uint8)(unsafe.Add(b, _consts[125])))
	if A == 0 {
		goto o
	}
	aN = int32(*(*uint8)(unsafe.Add(b, _consts[126])))
	if aN != 0 {
		goto p
	}
	H = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = H + 1
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H))))
	if aQ == A {
		H = ar
		goto q
	}
	I = ar - 1
d:
	as = I & 1073741823
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(l0+as))))
	J = 0
	at = 1
	ab = 0
	d = 1
	e = l0 + (as + base.B2i32(aR != J))
	if uint32(e) <= uint32(l0) {
		i = l0
		f = at
		goto e
	}
	h = l0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(au)+uint32(_consts[124]))))
	if aS&1 != 0 {
		goto s
	}
	switch au - 43 {
	case 0:
		goto t
	default:
		L = h
	case 2:
		goto u
	}
f:
	i = L
	f = at
e:
	if uint32(e) <= uint32(i) {
		c = i
		goto g
	}
	o = i
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aT != 48 {
		c = o
		goto g
	}
	N = o + d
	if uint32(N) < uint32(e) {
		o = N
		goto v
	}
	c = N
g:
	if uint32(e) <= uint32(c) {
		goto w
	}
	p = 0
	r = ab
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*int8)(unsafe.Add(b, uint32(p+c))))
	O = aU - 48
	if uint32(O) <= 9 {
		goto y
	}
	Q = p
	s = r
z:
	av = base.B2i32(uint32(O) < 10)
	if 0 <= s {
		aw = av
		ax = Q
		t = s
		goto h
	}
	if f != 0 {
		goto A
	}
	ad = int64(-9223372036854775807 - 1)
B:
	ay = av
	l = Q
	af = ad
C:
	*(*int64)(unsafe.Add(b, uint32(l1))) = af
	if l|base.B2i32(i != c) == 0 {
		goto D
	}
	if ay|J != 0 {
		j = J
		goto a
	}
	R = l + c
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = 1
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aV)+uint32(_consts[124]))))
	if aW&az == 0 {
		j = az
		goto a
	}
	aA = R + d
	if uint32(aA) < uint32(e) {
		R = aA
		goto E
	}
	j = 0
a:
	aB = 19
	if uint32(l) < uint32(aB) {
		W = j
		goto i
	}
	if uint32(aB) < uint32(l) {
		goto F
	}
	q = 0
	S = c
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[127]))))
	aX = base.B2i32(T != U)
	if aX == 0 {
		goto H
	}
I:
	if T != U {
		goto J
	}
	aY = int32(*(*int8)(unsafe.Add(b, uint32(c+18))))
	V = aY - 56
K:
	if V < 0 {
		W = j
		goto i
	}
	if f != 0 {
		goto L
	}
	ag = int64(-9223372036854775807 - 1)
M:
	*(*int64)(unsafe.Add(b, uint32(l1))) = ag
	if f != 0 {
		goto N
	}
	aC = j
O:
	if V != 0 {
		goto P
	}
	aD = aC
Q:
	W = aD
i:
	aE = W
R:
	aF = aE
	goto c
l:
	ak = k
	aa = X
	al = l0 + k
	goto n
o:
	I = 0
	goto d
p:
	B = 8949506
	C = A
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = g + int32(uint32(C)>>3)&28
	aO = *(*int32)(unsafe.Add(b, uint32(am)))
	an = 1
	*(*int32)(unsafe.Add(b, uint32(am))) = int32(int64(aO) | int64(an<<(uint(C)%32)))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ao != 0 {
		B = B + an
		C = ao
		goto S
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ap == 0 {
		G = l0
		goto j
	}
	D = l0
	E = ap
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = *(*int32)(unsafe.Add(b, uint32(g+int32(uint32(E)>>3)&28)))
	if int32(uint32(aP)>>(uint(E)%32))&1 == 0 {
		G = D
		goto j
	}
	F = D + 1
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aq != 0 {
		D = F
		E = aq
		goto T
	}
	G = F
j:
	I = G - l0
	goto d
s:
	K = h + d
	if uint32(K) < uint32(e) {
		h = K
		goto r
	}
	L = K
	goto f
t:
	L = h + d
	goto f
u:
	i = h + d
	f = 0
	goto e
h:
	if f != 0 {
		goto U
	}
	ae = 0 - t
V:
	ay = aw
	l = ax
	af = ae
	goto C
w:
	aw = 1
	ax = 0
	t = ab
	goto h
y:
	ac = base.I64_extend_i32_u(O) + r*10
	P = p + d
	if uint32(c+P) < uint32(e) {
		p = P
		r = ac
		goto x
	}
	Q = P
	s = ac
	goto z
A:
	ad = 9223372036854775807
	goto B
U:
	ae = t
	goto V
D:
	j = -1
	goto a
F:
	if f != 0 {
		goto W
	}
	ah = int64(-9223372036854775807 - 1)
X:
	*(*int64)(unsafe.Add(b, uint32(l1))) = ah
	aE = 2
	goto R
H:
	if uint32(q) < 17 {
		q = q + 1
		S = S + d
		goto G
	}
	goto I
J:
	V = (base.I32_extend8_s(T) - base.I32_extend8_s(U)) * 10
	goto K
L:
	ag = 9223372036854775807
	goto M
N:
	aC = 3
	goto O
P:
	aD = 2
	goto Q
W:
	ah = 9223372036854775807
	goto X
}
func Fn14186(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, f, g, d, h, q, r, s, t, i, e, j, k, l, n int32
	var u, v, w, o, x, y, z, A, B, C, D, E, F, G, H int32
	_, _ = C, E
	p = m.G0
	c = p - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if g != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	d = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	if y != 0 {
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto d
	}
	goto c
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, _consts[129]))
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	if j == 0 {
		goto i
	}
	l = j
j:
	if uint32(e) <= 76 {
		goto k
	}
	n = 0
l:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[131]))))
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	w = Fn26167(m, u+57619832, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	if i != 0 {
		goto m
	}
	o = 9104265
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8693454
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 43395
	m.StepsLeft = b - 1
	Fn13917(m, 4106, 8533135, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
i:
	k = 75681572
	*(*int32)(unsafe.Add(a, _consts[130])) = k
	l = k
	goto j
k:
	n = e
	goto l
m:
	o = i
	goto n
g:
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 75669648
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = D - A
	E = 75669684
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = F - 1
	goto h
}
func Fn14231(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var c, j, f, d, g, k, l, n, o, p, h, q, r, s, t, u int32
	var v, w, x, y, z, A, B, i, C, D, b int32
	c = 0
	m.StepsLeft = e - 1
	j = Fn26283(m, l0)
	a = m.M
	e = m.StepsLeft
	f = j & 1073741823
	if uint32(f) < 12 {
		b = c
	} else {
		d = l0 + f
		g = d - 12
		k = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
		if k^27949|(l^106) != 0 {
			b = c
		} else {
			n = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
			if n != 57 {
				b = c
			} else {
				o = int32(*(*uint8)(unsafe.Add(a, uint32(d-9))))
				p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[124]))))
				if p&8 == 0 {
					b = c
				} else {
					h = 8
					q = int32(*(*uint8)(unsafe.Add(a, uint32(d-h))))
					r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[124]))))
					if r&h == 0 {
						b = c
					} else {
						s = int32(*(*uint8)(unsafe.Add(a, uint32(d-7))))
						t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[124]))))
						if t&8 == 0 {
							b = c
						} else {
							u = int32(*(*uint8)(unsafe.Add(a, uint32(d-6))))
							v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[124]))))
							if v&8 == 0 {
								b = c
							} else {
								w = int32(*(*uint8)(unsafe.Add(a, uint32(d-5))))
								x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[124]))))
								if x&8 == 0 {
									b = c
								} else {
									y = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
									z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[124]))))
									if z&8 == 0 {
										b = c
									} else {
										A = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
										B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[124]))))
										if B&8 == 0 {
											b = c
										} else {
											i = 1
											C = int32(*(*uint8)(unsafe.Add(a, uint32(d-i))))
											D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[124]))))
											b = int32(uint32(D)>>3) & i
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	m.StepsLeft = e
	return b
}
func Fn14362(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, e, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z int32
	_, _ = u, w
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < f {
		goto f
	}
g:
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(l1) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(l) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
f:
	c = l1 + 12
	d = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn14361(m, l0, c)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = d + 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < h {
		c = c + 24
		d = e
		goto i
	}
	goto g
a:
	m.StepsLeft = b
	return
b:
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	if q != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13922(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
j:
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 75669648
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = v - s
	w = 75669684
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = x - 1
	goto k
}
func Fn14401(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, h, r, i, s, t, j, k, u, d, l, e, f, v int32
	var w, x, n, y, o, z, A, B, g, C int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+77)))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(r)
	i = l0 + 4
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+78)))
	if t&1 == 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 2 <= d {
		goto f
	}
g:
	if s&1 == 0 {
		goto h
	}
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B | 16
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C + 1
	m.StepsLeft = b
	return g
d:
	j = 0
	m.StepsLeft = b - 1
	k = Fn14114(m, c, j, i, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if k != 0 {
		g = k
		goto b
	}
	goto e
c:
	m.StepsLeft = b
	return 0
f:
	l = 4
	e = d + 1
	f = d<<(uint(l)%32) - l
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v+f)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+78)))
	if x&1 == 0 {
		goto k
	}
l:
	o = e - 1
	if 2 < uint32(o) {
		e = o
		f = f - 16
		goto j
	}
	goto g
k:
	m.StepsLeft = b - 1
	n = Fn14114(m, c, e-2, i, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if n != 0 {
		g = n
		goto b
	}
	goto l
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z & -2
	goto i
}
func Fn14457(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, d, f, i, j, g, k, c, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	_, _ = x, z
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e < h {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(l) <= uint32(l0) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(n) <= uint32(l0) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(l0) < uint32(p) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = l0
	m.StepsLeft = b
	return
d:
	d = l0 + 8
	f = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn14458(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	g = f + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g < k {
		d = d + 4
		f = g
		goto g
	}
	goto e
a:
	m.StepsLeft = b
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	if t != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if r == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13922(m, c, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = l0
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 75669648
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = y - v
	z = 75669684
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = A - 1
	goto i
}
func Fn14478(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, r, d, s, c, g, k, h, e, i, t, f, u, v, l, w int32
	var n, x, o, y, p, z, A, q, B int32
	j = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if s == j {
		goto a
	}
	g = l1
	h = j
	i = 1
	c = g
	k = h
	e = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t | 256
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if f == 0 {
		p = e
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if u != 0 {
		l = 8842735
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if v == 0 {
		g = f
		h = c
		i = e + 1
		c = g
		k = h
		e = i
		goto c
	}
	l = 8852677
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = (w + 120) & 255
	if uint32(n) <= 2 {
		goto f
	}
	o = 8885110
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn13981(m, l0, 8699520, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	p = e + 1
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if z&6 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(A)+144))
	if base.B2i32(q <= 0)|base.B2i32(p <= q) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13981(m, l0, 8854174, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[132])))
	o = x
	goto g
b:
	m.StepsLeft = b
	return
}
func Fn14559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, l, h, n, e, o, p, q, r, s, t, u, i int32
	var f, v, w int32
	var g, x int64
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != 0 {
		goto c
	}
	d = 1
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+10)))
	if k&4 != 0 {
		goto e
	}
	h = d
f:
	if l2 != 0 {
		goto g
	}
	e = 1
h:
	g = base.I64_extend_i32_u(h) + base.I64_extend_i32_u(e)
	if c == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+364))
	if uint32(q) <= uint32(c) {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+356))
	if uint32(r) <= uint32(c) {
		goto j
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	if uint32(c) < uint32(s) {
		goto a
	}
	x = int64(*(*uint16)(unsafe.Add(b, uint32(l0)+318)))
	if uint64(g) <= uint64(x) {
		f = c
		goto b
	}
a:
	m.StepsLeft = a - 1
	t = Fn13943(m, l0, c, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto k
	}
	i = t
l:
	if i == 0 {
		goto m
	}
	f = i
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	if e != 0 {
		goto n
	}
o:
	v = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+10)))
	w = v | 512
	*(*uint16)(unsafe.Add(b, uint32(l1)+10)) = uint16(w)
m:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	j = Fn26283(m, c)
	b = m.M
	a = m.StepsLeft
	d = j&1073741823 + 1
	goto d
e:
	m.StepsLeft = a - 1
	l = Fn26283(m, c+d)
	b = m.M
	a = m.StepsLeft
	h = d + l&1073741823 + 1
	goto f
g:
	m.StepsLeft = a - 1
	n = Fn26283(m, l2)
	b = m.M
	a = m.StepsLeft
	e = n&1073741823 + 1
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn13942(m, l0, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = o
		goto l
	}
k:
	m.StepsLeft = a
	return
j:
	if 129 <= uint64(g) {
		goto a
	}
	f = c
	goto b
n:
	base.MemoryCopy(m, f+h, l2, e)
	goto o
}
func Fn14570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t, u int32
	_, _, _, _ = k, n, q, t
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if h&128 != 0 {
		goto a
	}
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8650
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if j&4 != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8618
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8652
	d = b + 4
	m.StepsLeft = c - 1
	n = Fn14398(m, d, l1)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8645
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8646
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	m.StepsLeft = c - 1
	q = Fn14398(m, d, l1)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8653
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8627
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8650
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	m.StepsLeft = c - 1
	t = Fn14398(m, d, l1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8651
	m.StepsLeft = c - 1
	k = Fn14398(m, b+4, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
b:
	m.StepsLeft = c
	return
}
func Fn14673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, g, f, c, n, o, h, p, q, e, r, s, i, t, u int32
	var j, v, w, x, y, z, A, d, B int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = 25 - g
	m.StepsLeft = b - 1
	c = Fn14277(m, k, l, base.I64_extend_i32_u(f<<2))
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	if c == 0 {
		goto d
	}
	if -75 < g {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = 100
	p = base.I32_div_s(o, h)
	q = base.I32_div_u_s(f, h)
	if q <= p {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+304))
	if r != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+380))
	if i == 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 9 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	j = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = j
	v = *(*int32)(unsafe.Add(a, uint32(e)+388))
	if uint32(j) < uint32(v) {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+384))
	m.StepsLeft = b - 1
	x = m.T0[i].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = A
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(d+l2<<2))) = B
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s + 1
	goto f
}
func Fn14748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, c, k, q, r, h, s, t, l, f, g, n, i, o, u int32
	var v, w, x, j, d int32
	e = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	if l2 == e {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if q != 0 {
		d = e
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if 1 < uint32(r) {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(k)+136))
	if s < h {
		goto c
	}
	if h <= 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = l2 + 20
	g = 1
	n = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if i != 0 {
		goto e
	}
	j = n
f:
	if g < j {
		f = f + 16
		g = g + 1
		n = j
		goto d
	}
	d = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn13981(m, l0, 8692022, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = 1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o < i {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(f-12)))
	m.StepsLeft = b - 1
	Fn14738(m, l0, l, i-1, v, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = x
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn13981(m, l0, 8817178, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = 1
	goto a
}
func Fn14793(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, g, e, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, f int32
	_, _ = u, w
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	c = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
i:
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(c) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(c) {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(l) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		c = f
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn13923(m, l0, e)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto i
	}
b:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	if q != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13922(m, l0, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto a
k:
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = 75669648
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = v - s
	w = 75669684
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = x - 1
	goto l
}
func Fn14847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, c, u, d, v, e, w, h, x, i, y, z, f, j, A int32
	var B, k, C, D int32
	var E, l, n, o, p, q, r, s int64
	g = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	d = Fn14043(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+32))
	h = 100
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w*h + h
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if x != 0 {
		goto b
	}
	i = 16
c:
	E = *(*int64)(unsafe.Add(a, uint32(d+i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	m.StepsLeft = b - 1
	Fn13937(m, c+24, 8420913, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 0 < z {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn14068(m, l0, c+24, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.G0 = c + 48
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	i = 8
	goto c
d:
	f = g
	j = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 1
	n = *(*int64)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(d)+40))
	o = *(*int64)(unsafe.Add(a, uint32(A+f)))
	p = o + l
	if uint64(p*11) < uint64(n*10) {
		goto g
	}
	q = l
h:
	r = base.I64_div_u_s(n+o, p)
	if r == 2 {
		goto i
	}
	s = r
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn13937(m, c+24, 8420912, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = j + 1
	C = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if k < C {
		f = f + 8
		j = k
		goto f
	}
	goto e
g:
	q = 2
	goto h
i:
	s = q
	goto j
}
func Fn14862(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, w, x, y, z, d, e, k, l, h, n, o, p, q int32
	var f, r, s, t, u, g, A, B, C int32
	var v int64
	c = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c == 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(c)+16)))
	j = 514
	if i&j != j {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+18)))
	if w != 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	d = x
c:
	if d == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if e == 0 {
		goto a
	}
	if 192 <= uint32(e) {
		goto d
	}
	u = e
e:
	v = base.I64_extend_i32_s(u)
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g)+17)))
	if A&144 != 0 {
		goto f
	}
	C = 4
	*(*uint16)(unsafe.Add(b, uint32(g)+16)) = uint16(C)
	*(*int64)(unsafe.Add(b, uint32(g))) = v
a:
	m.StepsLeft = a
	return
b:
	if i&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn13935(m, c, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		d = y
		goto c
	}
g:
	m.StepsLeft = a
	return
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[133]))))
	l = int32(*(*int8)(unsafe.Add(b, uint32(d)+1)))
	if l <= -65 {
		goto h
	}
	f = k
i:
	r = 65533
	if f&-2048 == 55296 {
		goto j
	}
	s = f
k:
	if uint32(f) < 128 {
		goto l
	}
	t = s
m:
	u = t
	goto e
h:
	h = d + 2
	n = l
	o = k
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = n&63 | o<<6
	q = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if q < -64 {
		h = h + 1
		n = q
		o = p
		goto n
	}
	f = p
	goto i
j:
	s = r
	goto k
l:
	t = r
	goto m
f:
	m.StepsLeft = a - 1
	Fn13984(m, g, v)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	m.StepsLeft = a
	return
}
func Fn14874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, q, c, k, f, r int64
	var d, g, s, t, l, e, u, v, w, x, n, y, z, A, h, B int32
	var C, o, D, E int32
	var i float64
	_, _ = x, z
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if g&36 != 0 {
		goto c
	}
	if g&8 != 0 {
		goto d
	}
	if g&18 == 0 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		c = j
		goto a
	}
	t = m.G0
	l = 16
	e = t - l
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	m.StepsLeft = b - 1
	x = Fn14101(m, u, e+8, v, w)
	a = m.M
	b = m.StepsLeft
	q = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + l
	c = q
a:
	k = 1
	if c <= k {
		goto e
	}
	f = c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	r = int64(*(*int32)(unsafe.Add(a, uint32(y)+128)))
	if r < f {
		goto g
	}
	m.StepsLeft = b - 1
	h = Fn13928(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if h == 0 {
		goto h
	}
	o = base.I32_wrap_i64(f)
	m.StepsLeft = b - 1
	Fn13949(m, o, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14055(m, l0, h, o, 0, 8579)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	c = p
	goto a
d:
	i = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(i, float64(-9.223372036854775e+18)) != 0 {
		goto i
	}
	if base.F64_gt(i, float64(9.223372036854775e+18)) != 0 {
		goto j
	}
	c = base.I64_trunc_sat_f64_s(i)
	goto a
i:
	c = int64(-9223372036854775807 - 1)
	goto a
j:
	c = 9223372036854775807
	goto a
e:
	f = k
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	m.StepsLeft = b - 1
	z = Fn13985(m, n, 8669297, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn14057(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn14911(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, f, n, d, t, e, j, o, u, k, p, g, v, l, h, w int32
	var i, q, x, y, z, A, c, r, B int32
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	if s&1056 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < n {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn14752(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b
	return 2
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = n
	j = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = f + 8 + j*48
	u = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if u != t {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(o)))
	if k == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(p)+300))
	if g == 0 {
		c = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == v {
		goto h
	}
	l = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if h == 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != k {
		l = h
		goto i
	}
	i = h
	q = l + 12
j:
	if d == 0 {
		c = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = A
a:
	r = j + 1
	if r < c {
		e = c
		j = r
		goto g
	}
	goto e
h:
	i = g
	q = p + 300
	goto j
f:
	m.StepsLeft = b
	return 0
}
func Fn14958(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, h, r, s, i, j, d, t, k, u int32
	var v, w, e, x, y, z, A, B, C, D, E, F, G, f int32
	_, _, _ = v, B, D
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+104))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = o + p*20
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != 66 {
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if h&8 != 0 {
		goto d
	}
	i = 8413288
e:
	if h&4 != 0 {
		goto f
	}
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	d = Fn13947(m, 8526967, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn13985(m, u, d, -1, k, -1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	if d == e {
		f = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	if x != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
c:
	f = 1
	goto b
d:
	i = 8605960
	goto e
f:
	j = 8441922
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 75669648
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = C - z
	D = 75669684
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = E - 1
	goto i
}
func Fn14996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, e, b, k, l, c, n, o, f, p, g, h, q, i, r, s int32
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	e = j*52 + 68
	m.StepsLeft = d - 1
	b = Fn13928(m, base.I64_extend_i32_u(e))
	a = m.M
	d = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	m.StepsLeft = d
	return 0
a:
	m.StepsLeft = d
	return 0
b:
	if e != 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[134]))
	if l != 0 {
		goto f
	}
	c = 75669928
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if n == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = base.B2i32(l2 != 0)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + l1 + 32
	m.StepsLeft = d - 1
	Fn14997(m, b)
	a = m.M
	d = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
	i = b + 40
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r != 0 {
		goto l
	}
	m.StepsLeft = d - 1
	Fn14998(m, b)
	a = m.M
	d = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	base.MemoryFill(m, b, int32(0), e)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 10
	c = b + 68
	goto g
h:
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(o)
	f = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	goto i
j:
	g = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + g
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q - h
	i = c + 16
	goto k
l:
	m.StepsLeft = d
	return b
}
func Fn15006(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, i, j, k, l, n, d, s, e, c, t, u, v, h, o int32
	var p, w, x, q, y, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(l1) <= uint32(f) {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(f-l1) < uint32(g) {
		goto c
	}
	j = 1
	k = int32(uint32(g) >> (uint(j) % 32))
	l = k
	n = k - j
d:
	d = l
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = s + d<<2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto g
	}
	if d != n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1 - 1
	goto b
c:
	i = g - 1
	l = l1 & i
	n = f & i
	goto d
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l1) <= uint32(t) {
		goto i
	}
	q = c + 16
j:
	e = q
	goto f
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v - 1
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn15004(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto m
	}
	q = e
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = w - 1
	goto l
m:
	m.StepsLeft = b
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = 1
	d = (y - r) & (d + r)
	goto e
}
func Fn15014(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+800))
	d = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+800)) = c - d
	if d < c {
		goto b
	}
	m.StepsLeft = a - 1
	Fn16837(m, 2, l0, l0+728)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, l0+72, 512)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17010(m, l0+588, 32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+672))
	m.StepsLeft = a - 1
	Fn18212(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+668))
	m.StepsLeft = a - 1
	Fn16629(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+676))
	m.StepsLeft = a - 1
	Fn17754(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+736))
	m.StepsLeft = a - 1
	Fn17007(m, o, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+740))
	m.StepsLeft = a - 1
	Fn17007(m, q, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+656))
	m.StepsLeft = a - 1
	Fn17007(m, s, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+660))
	m.StepsLeft = a - 1
	Fn17007(m, u, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+772))
	m.StepsLeft = a - 1
	Fn17007(m, w, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	m.StepsLeft = a - 1
	Fn17007(m, y, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+776))
	m.StepsLeft = a - 1
	Fn17007(m, A, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17009(m, l0, 808, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn15042(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.M
	var k, d, l, f, a, n, o, b, t, p, q, g, h, i, c, r int32
	var e, s int32
	k = 2147483647
	if uint32(k) <= uint32(l0) {
		goto c
	}
	d = l0
d:
	l = *(*int32)(unsafe.Add(j, uint32(l1)))
	f = l & 10519
	if f == l {
		goto e
	}
	a = f | 8192
f:
	if a&1 != 0 {
		goto g
	}
	b = a
h:
	if b&2 != 0 {
		goto i
	}
	g = b
j:
	if uint32(l0) < 128 {
		goto k
	}
	h = g & 16367
l:
	if 255 < uint32(l0) {
		goto m
	}
	i = h
n:
	if 65535 < uint32(l0) {
		goto o
	}
	c = i
p:
	if c&8192 == 0 {
		goto q
	}
	r = c & 8191
	if 1114111 < uint32(l0) {
		e = r
		goto a
	}
	if l0&2095104 != 55296 {
		s = c
		goto b
	}
	e = r
a:
	if e != 0 {
		s = e
		goto b
	}
	return -1
c:
	d = k
	goto d
e:
	a = f
	goto f
g:
	if uint32(d-48) < 10 {
		goto r
	}
	n = a & 10518
s:
	if l0 == 32 {
		goto t
	}
	o = n
u:
	b = o
	goto h
r:
	n = a
	goto s
t:
	o = a
	goto u
i:
	if uint32(d) <= 127 {
		goto v
	}
	p = 0
w:
	if p != 0 {
		goto x
	}
	q = b & 16381
y:
	g = q
	goto j
v:
	t = int32(*(*uint16)(unsafe.Add(j, uint32(d<<1)+uint32(_consts[135]))))
	p = base.B2i32(2048&t != 0)
	goto w
x:
	q = b
	goto y
b:
	*(*int32)(unsafe.Add(j, uint32(l1))) = s
	return 1
k:
	h = g
	goto l
m:
	i = h & 16379
	goto n
o:
	c = i & 14335
	goto p
q:
	e = c
	goto a
}
func Fn15055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, j, r, s, e, t, g, h, u, v, w, i, x int32
	var y, d, f, z, A, B, k, C, D, E, F, G, H, I, l, J int32
	var n int32
	_ = p
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	p = Fn16977(m, 64)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	j = *(*int32)(unsafe.Add(a, _consts[136]))
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17717(m, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	e = Fn17707(m, s, c+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[136]))
	h = 0
	if base.B2i32(g == h)|base.B2i32(e < h) != 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u <= e {
		i = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+e<<2)))
	i = w
c:
	d = i
d:
	if l0 != 0 {
		goto e
	}
	f = c + 8
f:
	if d != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	H = Fn15040(m, f, l1, l2, l3, G&10246)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = H
h:
	if l <= 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	n = J
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	x = Fn17279(m, c+12, 25019824, 28, 20, 8946)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto d
e:
	f = l0
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, _consts[137]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&2 != 0 {
		goto k
	}
	k = A
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	E = Fn15041(m, f, l1, l2, l3, z&k, C, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = E
	goto h
k:
	k = -1
	goto l
i:
	n = 0
	goto j
}
func Fn15394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, L, t, u, i, v, j, k, w, l, n, x, o, p, y, z int32
	var c, N, O, d, A, P, e, B, C, D, E, F, G, f, H, I int32
	var g, Q, R, J, q, r, K, h int32
	s = -1
	if l1 == 0 {
		h = s
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if L == 0 {
		goto c
	}
	t = 0
	u = 16
	i = int32(uint32(l1) >> (uint(u) % 32))
	if i != 0 {
		goto d
	}
	v = t
e:
	if i != 0 {
		goto f
	}
	j = l1
g:
	k = int32(uint32(j) >> 8)
	if k != 0 {
		goto h
	}
	w = 0
i:
	if k != 0 {
		goto j
	}
	l = j
k:
	n = int32(uint32(l) >> 4)
	if n != 0 {
		goto l
	}
	x = 0
m:
	if n != 0 {
		goto n
	}
	o = l
o:
	p = int32(uint32(o) >> 2)
	if p != 0 {
		goto p
	}
	y = 0
q:
	if p != 0 {
		goto r
	}
	z = o
s:
	c = 32 - (base.B2i32(l1 != t) | v | w | x | y + base.B2i32(1 < uint32(z)))
	m.StepsLeft = a - 1
	N = Fn15385(m, l0, l0, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto t
	}
	if N == 0 {
		h = s
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d <= 0 {
		goto u
	}
	A = l1 << (uint(c) % 32)
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = d<<2 - 4
	B = 0
	C = P
	D = d + 1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(e+C)))
	m.StepsLeft = a - 1
	F = Fn15292(m, B, E, A)
	b = m.M
	a = m.StepsLeft
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(G+e))) = F
	f = E - F*A
	H = 1
	I = D - H
	if uint32(H) < uint32(I) {
		e = e - 4
		B = f
		C = G
		D = I
		goto v
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g <= 0 {
		q = f
		r = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)))
	R = *(*int32)(unsafe.Add(b, uint32(Q+g<<2-4)))
	if R != 0 {
		goto w
	}
	J = g - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = J
	q = f
	r = J
b:
	K = int32(uint32(q) >> (uint(c) % 32))
	if r != 0 {
		h = K
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	h = K
a:
	m.StepsLeft = a
	return h
c:
	m.StepsLeft = a
	return 0
d:
	v = u
	goto e
f:
	j = i
	goto g
h:
	w = 8
	goto i
j:
	l = k
	goto k
l:
	x = 4
	goto m
n:
	o = n
	goto o
p:
	y = 2
	goto q
r:
	z = p
	goto s
t:
	m.StepsLeft = a
	return 0
u:
	q = 0
	r = d
	goto b
w:
	m.StepsLeft = a
	return int32(uint32(f) >> (uint(c) % 32))
}
func Fn15440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, h, f, l, d, n, o, p, i, q, g, r, j, s int32
	var t, u, v, w, x int32
	if l1 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch l0 - 3 {
	case 0:
		goto e
	default:
	case 7:
		goto f
	case 8, 10:
		goto g
	case 9:
		goto c
	}
b:
	m.StepsLeft = a
	return 1
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn17007(m, w, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	m.StepsLeft = a - 1
	u = Fn15513(m, c, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 < u {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	r = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	j = Fn15512(m, c, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+4)) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	e = Fn15510(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		g = 0
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if h == 0 {
		goto h
	}
	d = h
i:
	*(*int32)(unsafe.Add(b, uint32(l3+8))) = d + 8
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = n&-49 | 16
	g = 1
d:
	if 0 < g {
		goto c
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8626517)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 524334, i, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	goto d
h:
	m.StepsLeft = a - 1
	f = Fn15079(m, 4)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	if f == 0 {
		goto j
	}
	d = f
	goto i
}
func Fn15487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, f, o, p, i, g, q, r, j, d, k, h, l, s, t int32
	var u, v, w, x, y, z, c int32
	n = m.G0
	e = n - 16
	m.G0 = e
	if 21 <= l1 {
		goto d
	}
	g = l1
e:
	m.StepsLeft = a - 1
	q = Fn15228(m, l0, 25034368, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != g {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(l4)))
	d = 0
	k = base.B2i32(j&64 == d) & base.B2i32(l2 != d)
	h = base.B2i32(j&256 == d) & base.B2i32(l3 != d)
	if k|h == d {
		goto g
	}
	if k != 0 {
		goto h
	}
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	w = Fn15232(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto c
	}
	c = 0
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
d:
	f = l1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn15228(m, l0, 25034368, 20)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 20 {
		goto j
	}
	i = f - 20
	if 40 < f {
		f = i
		goto i
	}
	g = i
	goto e
a:
	m.StepsLeft = a
	return 0
j:
	c = 0
	goto b
f:
	c = 0
	goto b
g:
	c = 1
	goto b
c:
	m.StepsLeft = a - 1
	y = Fn15228(m, l0, 9061182, 2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = base.B2i32(y == 2)
	goto b
h:
	l = 0
	m.StepsLeft = a - 1
	s = Fn15232(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		c = l
		goto b
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = l3
	m.StepsLeft = a - 1
	u = Fn15247(m, l0, 9010156, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 < u {
		goto c
	}
	c = l
	goto b
}
func Fn15519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, k, u, v, w, l, h, n, x, f, o, y, c, i, j int32
	var z, A, B, g, C, D, E, F, G, H, I, p, q, r, d, J int32
	var K, s, L int32
	e = 0
	if l1 == e {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	k = Fn17277(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch k - 22 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if k != 1059 {
		goto h
	}
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(w)+4))
	if l == 0 {
		d = e
		goto b
	}
	h = l
i:
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	if n == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(n)))
	f = x
k:
	m.StepsLeft = a - 1
	o = Fn17700(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	if o == 0 {
		d = e
		goto b
	}
	if f <= 0 {
		d = 1
		goto b
	}
	c = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	j = 0
	if base.B2i32(i == j)|base.B2i32(c < j) != 0 {
		g = j
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(i)))
	if z <= c {
		g = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(i)+4))
	B = *(*int32)(unsafe.Add(b, uint32(A+c<<2)))
	g = B
c:
	C = *(*int32)(unsafe.Add(b, uint32(g)))
	if C != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	E = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	F = Fn18046(m, D, E, 1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn17754(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a
	return p
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8517091)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn16181(m, 46, 152, s, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return d
f:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = v + 12
	goto i
a:
	m.StepsLeft = a
	return 0
j:
	f = -1
	goto k
e:
	d = q
	goto b
d:
	q = 1
	r = c + q
	if f != r {
		c = r
		goto l
	}
	goto e
	goto e
}
func Fn15662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bx, by, aj, bz, bA, bB, bC, bD, ak, bE, z, A, B, bF, al, bG int32
	var C, l, am, an, ao, D, ap, aq, E, F, ar, as, G, H, at, I int32
	var J, au, K, L, av, aw, ax, ay, az, aA, aB, aC, bH, N, aD, aE int32
	var O, aF, P, Q, aG, R, S, aH, T, U, aI, aJ, e, aK, bI, aL int32
	var V, bJ, bK, aM, bL, bM, aN, bN, n, bO, aO, bP, aP, bQ, aQ, W int32
	var aR, aS, bR, c, o, p, bS, bT, f, g, d, X, Y, aT, aU, h int32
	var i, aV, aW, Z, aX, aY, aa, aZ, a0, a1, a2, a3, ab, bU, a4, a5 int32
	var ac, a6, ad, a7, a8, a9, ba, bb, q, bc, bV, r, bd, be, ae, af int32
	var s, bf, bg, bW, t, bh, bi, bX, u, bj, bk, bl, bm, j, bn, bY int32
	var v, bo, ag, ah, w, bp, bq, bZ, x, br, bs, b0, y, bt, bu, bv int32
	var k, ai, bw int32
	if l0 == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bA == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8568764)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn16181(m, 3, 115, ak, ak)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8568764)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn16181(m, 3, 786690, aj, aj)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
j:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = A - 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bF&4 != 0 {
		goto k
	}
	if A == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(bH+B<<2)))
	aD = 0
	aE = 16
	O = int32(uint32(N) >> (uint(aE) % 32))
	if O != 0 {
		goto m
	}
	aF = aD
n:
	if O != 0 {
		goto o
	}
	P = N
p:
	Q = int32(uint32(P) >> 8)
	if Q != 0 {
		goto q
	}
	aG = 0
r:
	if Q != 0 {
		goto s
	}
	R = P
t:
	S = int32(uint32(R) >> 4)
	if S != 0 {
		goto u
	}
	aH = 0
v:
	if S != 0 {
		goto w
	}
	T = R
x:
	U = int32(uint32(T) >> 2)
	if U != 0 {
		goto y
	}
	aI = 0
z:
	if U != 0 {
		goto A
	}
	aJ = T
B:
	e = B<<5 | base.B2i32(N != aD) | aF | aG | aH | aI + base.B2i32(1 < uint32(aJ))
d:
	if e == 1 {
		goto C
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bI | 4
	aL = -100
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 0
	m.StepsLeft = b - 1
	bJ = Fn15659(m, 2, l0, e+1, V, V, l2)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		bw = V
		goto E
	}
	aM = aL + 1
	if aM == 0 {
		goto F
	}
	if e < 0 {
		goto c
	}
	n = int32(uint32(e) >> 5)
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bO <= n {
		goto c
	}
	aO = e & 31
	if aO == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = bP + n<<2
	bQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bQ & int32(int64(aQ<<(uint(aO)%32))^int64(aQ))
c:
	W = 0
	if l1 != 0 {
		goto H
	}
	aR = W
I:
	if aR == 0 {
		goto J
	}
	bR = m.G0
	c = bR - 16
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bS&4 == 0 {
		goto K
	}
L:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f < g {
		goto M
	}
	d = g
N:
	if d <= 0 {
		q = W
		goto O
	}
	X = p
	Y = o
	aT = d
	aU = W
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = h ^ i
	aW = 31
	Z = (h - i ^ i | aV ^ h) >> (uint(aW) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	aX = -1
	aY = Z ^ aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	aa = (i ^ (h ^ (i - h) | aV)) >> (uint(aW) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	aZ = aa ^ aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	a0 = 1
	a1 = aZ&(Z|aU&aY) | aa&a0
	a2 = 4
	a3 = aT - a0
	if a3 != 0 {
		X = X + a2
		Y = Y + a2
		aT = a3
		aU = a1
		goto P
	}
	q = a1
O:
	if f <= g {
		j = q
		goto e
	}
	bc = f - d
	if bc&1 != 0 {
		goto Q
	}
	ae = q
	af = d
R:
	if bc == 1 {
		j = ae
		goto e
	}
	s = p + af<<2
	bf = f - af
	bg = ae
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if bW != 0 {
		goto T
	}
	t = -1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	bh = -1
	bi = t ^ bh
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	bX = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bX != 0 {
		goto V
	}
	u = bh
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	bj = u ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	bk = 1
	bl = bj&bk | u&(bi&bk|bg&t)
	bm = bf - 2
	if bm != 0 {
		s = s + 8
		bf = bm
		bg = bl
		goto S
	}
	j = bl
e:
	if g <= f {
		k = j
		goto b
	}
	bn = g - d
	if bn&1 != 0 {
		goto X
	}
	ag = d
	ah = j
Y:
	if bn == 1 {
		k = ah
		goto b
	}
	w = o + ag<<2
	bp = g - ag
	bq = ah
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if bZ != 0 {
		goto aa
	}
	x = -1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	br = -1
	bs = x ^ br
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	b0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if b0 != 0 {
		goto ac
	}
	y = br
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	bt = y ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	bu = bt | y&(bs|bq&x)
	bv = bp - 2
	if bv != 0 {
		w = w + 8
		bp = bv
		bq = bu
		goto Z
	}
	k = bu
b:
	ai = k
f:
	if 0 <= ai {
		aL = aM
		goto D
	}
	bw = 1
E:
	m.StepsLeft = b
	return bw
h:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(bB == 0) == 0 {
		goto j
	}
	goto i
k:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < al {
		goto ae
	}
	aB = z
af:
	if A != 0 {
		goto ag
	}
	aC = 0
ah:
	e = aC
	goto d
ae:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = bG
	l = B
	am = z
	an = al
	ao = z
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto aj
	}
	D = -1
ak:
	ap = 0
	aq = 16
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	F = int32(uint32(E) >> (uint(aq) % 32))
	if F != 0 {
		goto al
	}
	ar = ap
am:
	as = 0
	if F != 0 {
		goto an
	}
	G = E
ao:
	H = int32(uint32(G) >> 8)
	if H != 0 {
		goto ap
	}
	at = as
aq:
	if H != 0 {
		goto ar
	}
	I = G
as:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto at
	}
	au = 0
au:
	if J != 0 {
		goto av
	}
	K = I
aw:
	L = int32(uint32(K) >> 2)
	if L != 0 {
		goto ax
	}
	av = 0
ay:
	if L != 0 {
		goto az
	}
	aw = K
aA:
	if l != 0 {
		goto aB
	}
	ax = ar | base.B2i32(E != as) | at | au | av + base.B2i32(1 < uint32(aw))
aC:
	ay = (D^-1)&32 + am + ax
	az = 1
	aA = an - az
	if aA != 0 {
		C = C + 4
		l = l - az
		am = ay
		an = aA
		ao = D
		goto ai
	}
	aB = ay
	goto af
aj:
	D = ao
	goto ak
al:
	ar = aq
	goto am
an:
	G = F
	goto ao
ap:
	at = 8
	goto aq
ar:
	I = H
	goto as
at:
	au = 4
	goto au
av:
	K = J
	goto aw
ax:
	av = 2
	goto ay
az:
	aw = L
	goto aA
aB:
	ax = ap
	goto aC
ag:
	aC = aB
	goto ah
l:
	e = 0
	goto d
m:
	aF = aE
	goto n
o:
	P = O
	goto p
q:
	aG = 8
	goto r
s:
	R = Q
	goto t
u:
	aH = 4
	goto v
w:
	T = S
	goto x
y:
	aI = 2
	goto z
A:
	aJ = U
	goto B
C:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK
	m.StepsLeft = b
	return 1
F:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8568764)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aN = 0
	m.StepsLeft = b - 1
	Fn16181(m, 3, 113, aN, aN)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto c
H:
	aR = l0
	goto I
J:
	aS = 0
	ai = base.B2i32(l1 == aS) - base.B2i32(l0 == aS)
	goto f
aD:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = ab - bU
	if a4 != 0 {
		k = a4
		goto b
	}
	a5 = ab<<2 - 4
	ac = a5 + o
	a6 = ab + 1
	ad = p + a5
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = a6 - 1
	if a7 <= 0 {
		goto aF
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ba = 4
	if a9 == a8 {
		ac = ac - ba
		a6 = a7
		ad = ad - ba
		goto aE
	}
	if uint32(a8) < uint32(a9) {
		goto aG
	}
	bb = -1
aH:
	k = bb
	goto b
K:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bT&4 == 0 {
		goto aD
	}
	goto L
M:
	d = f
	goto N
aF:
	ai = 0
	goto f
aG:
	bb = 1
	goto aH
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(p+d<<2)))
	if bV != 0 {
		goto aI
	}
	r = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	bd = r ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	be = 1
	ae = bd&be | r&q
	af = d + be
	goto R
aI:
	r = 0
	goto aJ
T:
	t = 0
	goto U
V:
	u = 0
	goto W
X:
	bY = *(*int32)(unsafe.Add(a, uint32(o+d<<2)))
	if bY != 0 {
		goto aK
	}
	v = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	bo = v ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo
	ag = d + 1
	ah = bo | v&j
	goto Y
aK:
	v = 0
	goto aL
aa:
	x = 0
	goto ab
ac:
	y = 0
	goto ad
}
func Fn15765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, c, f, r, s, t, u, i, v, j, w, d, x, k, y int32
	var g, z, A, B, l, C, D, E, n, o, F, G, p, H, h int32
	e = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	m.StepsLeft = a - 1
	r = Fn15766(m, c+8, c+12, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn15804(m, f, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j <= 0 {
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn17003(m, j, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	m.StepsLeft = a - 1
	k = Fn15804(m, f, c+4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < k {
		goto f
	}
	g = d
b:
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	n = z
	o = g
g:
	if n == 16 {
		goto h
	}
c:
	p = 0
	m.StepsLeft = a - 1
	Fn17007(m, o, 9104265, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = p
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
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
	Fn16180(m, 9104265, 0, 8745751)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 524304, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = e
	goto d
f:
	m.StepsLeft = a - 1
	A = Fn17267(m, 408)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	D = Fn18195(m, l0, A, l, C, d, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		h = 1
		goto d
	}
	n = l
	o = d
	goto g
h:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn15077(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, n, f, o, p, g, d, q, r, h, s, t, i, u, c int32
	var v, j, w, x, y, z, k, A int32
	if l2 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8701412)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 124, f, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	p = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if p == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn17267(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8701412)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 167, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	e = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if e != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	c = Fn15076(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	j = Fn15802(m, l2, c+8)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 16
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return 1
j:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	m.StepsLeft = a
	return 1
f:
	if d == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = r
l:
	if h != 0 {
		goto j
	}
	goto g
k:
	h = 0
	goto l
h:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn15077(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8701412)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 524304, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn15832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, C, c, D, E, F, e, G, H, I, J, j, t, k, l int32
	var K, L, n, o, N, f, u, v, O, P, p, w, q, Q, x, y int32
	var z, d, R, g, r, S, A, s, B int32
	_ = C
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = base.B2i32(h < i)
	if h < i {
		goto a
	}
	c = l1
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	E = Fn15312(m, l0, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		goto d
	}
	if h < i {
		goto e
	}
	e = l2
f:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G <= 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	j = H
	t = 0
	k = I
	l = J
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K ^ L
	n = 4
	o = t + 1
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o < N {
		j = j + n
		t = o
		k = k + n
		l = l + n
		goto h
	}
	f = o
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f < u {
		goto j
	}
	d = u
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if 0 < d {
		goto l
	}
	B = d
m:
	if B == 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return 1
a:
	c = l2
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
e:
	e = l1
	goto f
g:
	f = 0
	goto i
j:
	v = f << 2
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = v + O
	w = f
	q = P + v
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	x = 4
	y = w + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y < z {
		p = p + x
		w = y
		q = q + x
		goto p
	}
	d = z
	goto k
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = d
	r = R + d<<2 - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if S != 0 {
		s = g
		goto r
	}
	A = 1
	if A < g {
		g = g - A
		r = r - 4
		goto q
	}
	s = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	B = s
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto o
}
func Fn15858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, e, G, t, H, u, j, I, c, v, J, w, K, d, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, f, x, aj, y, k, ak, g, l, h, n int32
	var z, o, A, al, am, p, q, B, r, an, ao, s, ap, aq, C, D int32
	var ar, i int32
	m.StepsLeft = b - 1
	E = Fn15922(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		i = 1
		goto c
	}
	e = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if G == 0 {
		i = e
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(t)+132))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if l2 == 0 {
		goto g
	}
	c = l2
	v = 0
h:
	m.StepsLeft = b - 1
	Fn15286(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn15288(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn15288(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	P = Fn15832(m, d, N, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		f = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	S = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, d, R, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		f = e
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	V = Fn15832(m, d, d, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		f = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Y = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, d, X, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		f = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	ab = Fn15832(m, d, d, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = e
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ae = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, w, ad, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	ag = Fn15832(m, d, d, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		f = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = base.B2i32(ai == 0)
b:
	if c != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn15285(m, v)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = f
c:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	j = Fn15282(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		i = e
		goto c
	}
	c = j
	v = j
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x != 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = aj - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(ak+y<<2)))
	if uint32(k) <= uint32(g) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = k - g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l - h
	n = 1
	z = (l - n) & 15
	if h&n == 0 {
		p = h
		q = z
		goto f
	}
	o = 1
	A = h - o
	if l&15 != o {
		p = A
		q = z - o
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	p = A
	q = 15
f:
	if k == g+n {
		goto e
	}
	B = p
	r = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto l
	}
	s = r - 1
m:
	if s != 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	C = 15
o:
	D = B - 2
	if D != 0 {
		B = D
		r = C
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x - 1
	goto d
l:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	s = 15
	goto m
n:
	C = s - 1
	goto o
}
func Fn16016(m *base.Module, l0 int32, l1 int32) {
	k := m.StepsLeft
	a := m.M
	var Y, aS, d, h, Z, aa, ab, ac, ad, f, j, n, ae, af, ag, ah int32
	var ai, aT, aU, aV, aW, aX, aY, aZ, a0, aj, c, ak, al, b, am, o int64
	var an, g, ao, e, ap, aq, p, q, ar, as, at, r, s, au, av, aw int64
	var t, u, ax, ay, a1, az, v, aA, w, aB, aC, aD, x, y, aE, aF int64
	var aG, z, A, aH, aI, B, C, D, i, E, aJ, F, G, aK, H, I int64
	var aL, J, K, aM, L, N, aN, O, P, aO, Q, R, S, T, l, aP int64
	var aQ, U, V, a2, a3, W, X, aR int64
	Y = 0
	ai = 0
	aS = m.G0
	d = aS - 80
	m.G0 = d
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a0
	h = d + 16
	aj = *(*int64)(unsafe.Add(a, uint32(h)+56))
	c = 56
	ak = int64(uint64(aj) >> (uint(c) % 64))
	al = *(*int64)(unsafe.Add(a, uint32(h)))
	b = 72057594037927935
	am = ak + al&b
	o = am - b
	an = o & b
	g = 1
	ao = base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(am))) - g
	e = 8
	ap = ao<<(uint(e)%64) | int64(uint64(o)>>(uint(c)%64))
	Z = d + 24
	aq = *(*int64)(unsafe.Add(a, uint32(Z)))
	p = ap + (aq&b + int64(uint64(al)>>(uint(c)%64)))
	q = p - b
	ar = ao + base.I64_extend_i32_u(base.B2i32(uint64(p) < uint64(ap))) + base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(p))) - g
	as = ar<<(uint(e)%64) | int64(uint64(q)>>(uint(c)%64))
	aa = d + 32
	at = *(*int64)(unsafe.Add(a, uint32(aa)))
	r = as + (at&b + int64(uint64(aq)>>(uint(c)%64)))
	s = r - b
	au = ar>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(r) < uint64(as))) + base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(r))) - g
	av = au<<(uint(e)%64) | int64(uint64(s)>>(uint(c)%64))
	ab = d + 40
	aw = *(*int64)(unsafe.Add(a, uint32(ab)))
	t = av + (aw&b + int64(uint64(at)>>(uint(c)%64)))
	u = t - b
	ax = au>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(av))) + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(t))) - g
	ay = ax<<(uint(e)%64) | int64(uint64(u)>>(uint(c)%64))
	a1 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	az = a1 + ak
	v = ay + (az&b + int64(uint64(aw)>>(uint(c)%64)))
	aA = 72057594037927934
	w = v - aA
	aB = ax>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(ay))) + base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(v))) - g
	aC = aB<<(uint(e)%64) | int64(uint64(w)>>(uint(c)%64))
	ac = d + 56
	aD = *(*int64)(unsafe.Add(a, uint32(ac)))
	x = aC + (aD&b + int64(uint64(az)>>(uint(c)%64)))
	y = x - b
	aE = aB>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(aC))) + base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(x))) - g
	aF = aE<<(uint(e)%64) | int64(uint64(y)>>(uint(c)%64))
	ad = d + 64
	aG = *(*int64)(unsafe.Add(a, uint32(ad)))
	z = aF + (aG&b + int64(uint64(aD)>>(uint(c)%64)))
	A = z - b
	aH = aE>>(uint(c)%64) + base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(aF))) + base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(z))) - g
	aI = aH<<(uint(e)%64) | int64(uint64(A)>>(uint(c)%64))
	B = aI + (aj&b + int64(uint64(aG)>>(uint(c)%64)))
	C = B - b
	D = (aH>>(uint(c)%64)+base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(aI)))+base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(B))))<<(uint(e)%64) | int64(uint64(C)>>(uint(c)%64)) - 256
	i = D & b
	E = an + i
	*(*int64)(unsafe.Add(a, uint32(h))) = E & b
	aJ = base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(an)))<<(uint(e)%64) | int64(uint64(E)>>(uint(c)%64))
	F = aJ + q&b
	G = F + i
	*(*int64)(unsafe.Add(a, uint32(Z))) = G & b
	aK = (base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(aJ)))+base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(F))))<<(uint(e)%64) | int64(uint64(G)>>(uint(c)%64))
	H = aK + s&b
	I = H + i
	*(*int64)(unsafe.Add(a, uint32(aa))) = I & b
	aL = (base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(aK)))+base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(H))))<<(uint(e)%64) | int64(uint64(I)>>(uint(c)%64))
	J = aL + u&b
	K = J + i
	*(*int64)(unsafe.Add(a, uint32(ab))) = K & b
	aM = (base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(aL)))+base.I64_extend_i32_u(base.B2i32(uint64(K) < uint64(J))))<<(uint(e)%64) | int64(uint64(K)>>(uint(c)%64))
	L = aM + w&b
	N = L + D&aA
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = N & b
	aN = (base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(aM)))+base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(L))))<<(uint(e)%64) | int64(uint64(N)>>(uint(c)%64))
	O = aN + y&b
	P = O + i
	*(*int64)(unsafe.Add(a, uint32(ac))) = P & b
	aO = (base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(aN)))+base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(O))))<<(uint(e)%64) | int64(uint64(P)>>(uint(c)%64))
	Q = aO + A&b
	R = i + Q
	*(*int64)(unsafe.Add(a, uint32(ad))) = R & b
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(aO)))+base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(Q))))<<(uint(e)%64) | int64(uint64(R)>>(uint(c)%64)) + C + D) & b
	f = 0
	j = Y
	n = Y
	S = ai
	T = ai
	for {
		k--
		if k < 0 {
			k = base.StepsOut(m, k)
		}
		ae = 7
		if base.B2i32(uint32(ae) < uint32(f))|base.B2i32(uint32(ae) < uint32(j)) == 0 {
			l = *(*int64)(unsafe.Add(a, uint32(d+16+j<<3)))
			aP = 0
			if f&64 != 0 {
				U = 0
				V = l << (uint(base.I64_extend_i32_u(f+-64)) % 64)
			} else {
				if f == 0 {
					U = l
					V = aP
				} else {
					aQ = base.I64_extend_i32_u(f)
					U = l << (uint(aQ) % 64)
					V = aP<<(uint(aQ)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(64-f))%64))
				}
			}
			*(*int64)(unsafe.Add(a, uint32(d))) = U
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = V
			a2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
			a3 = *(*int64)(unsafe.Add(a, uint32(d)))
			af = f | 56
			ag = j + 1
			W = a2 | S
			X = a3 | T
		} else {
			af = f
			ag = j
			W = S
			X = T
		}
		*(*uint8)(unsafe.Add(a, uint32(l0+n))) = uint8(X)
		aR = 8
		ah = n + 1
		if ah != 56 {
			f = af - 8
			j = ag
			n = ah
			S = int64(uint64(W) >> (uint(aR) % 64))
			T = W<<56 | int64(uint64(X)>>(uint(aR)%64))
			continue
		}
		break
		break
	}
	m.G0 = d + 80
	m.StepsLeft = k
	return
}
func Fn16048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, j, k, e, l, n, o, f, p, q, r, g, s, h, t int32
	var u, v, w, x, y, i, z int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(l0 == c) == c {
		goto d
	}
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
	Fn16180(m, 9104265, 0, 8403817)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 128, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	if base.B2i32(l2 == 32)|base.B2i32(l2 == 56) == 0 {
		goto g
	}
	if l3 == 0 {
		goto b
	}
	if uint32(l5) < uint32(l2) {
		goto h
	}
	h = l0 + 9
	if l2 == 32 {
		goto i
	}
	m.StepsLeft = a - 1
	v = Fn16038(m, l3, d, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8403817)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 164, i, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	if d != 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8403817)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 105, f, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l4))) = l2
	m.StepsLeft = a
	return 1
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8403817)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 106, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	t = Fn16010(m, l3, d, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn16050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, w, d, k, h, l, x, n, o, f, p, i, q, y, r, s int32
	var t, g, j, z, A, B, u, C, D, E, F, G, H, I, J, K int32
	var v, L, N, e int32
	c = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	if l0 == c {
		e = c
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k == 0 {
		goto c
	}
	h = l1
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn26276(m, 8825497, l)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto g
	}
	n = h + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		h = n
		l = o
		goto f
	}
c:
	f = 0
h:
	if l2 != 0 {
		goto i
	}
	g = c
j:
	if f|g == 0 {
		e = c
		goto a
	}
	if g == 0 {
		goto d
	}
	j = l0 + 68
	z = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	A = Fn17086(m, g, j, z, d+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+12))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if u == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn17014(m, D, u, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	e = c
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
g:
	f = h
	goto h
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	i = l1
	q = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn26276(m, 8419352, q)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		goto l
	}
	r = i + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		i = r
		q = s
		goto k
	}
e:
	t = 0
m:
	g = t
	goto j
l:
	t = i
	goto m
d:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l0 + 9
	if f != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	J = Fn16049(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		e = c
		goto a
	}
o:
	v = 1
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	N = L | v
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(N)
	e = v
	goto a
b:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	F = Fn17086(m, f, d+4, 57, d+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		e = c
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+8))
	I = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if H == I {
		goto o
	}
	e = c
	goto a
}
func Fn16229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, r, s, h, d, e, t, i, u, v int32
	var w, j, x, f int32
	var k, y, z int64
	l = m.G0
	c = l - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l1
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8641237)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 147, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = -2
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(h == 920)|base.B2i32(h == 28) != 0 {
		goto d
	}
	f = -1
	goto c
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if n&8 != 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = b
	return 0
d:
	if l1 <= 0 {
		goto b
	}
	d = c + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8615511
	e = c + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	y = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = z
	m.StepsLeft = b - 1
	i = Fn16721(m, l0, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != -2 {
		f = i
		goto c
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8615480)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 147, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, f, i, j, y, ar, as, J, k, K, L, N, at, au, d int32
	var av, O, z, A, P, l, Q, aw, ax, R, n, S, T, B, C, U int32
	var o, V, ay, W, az, p, X, Y, Z, aA, aB, q, aa, ab, ac, D int32
	var E, g, aC, aD, r, ad, ae, h, af, aE, aF, e, aG, s, F, G int32
	var ag, t, ah, aH, aI, ai, u, aj, ak, H, I, al, v, am, aJ, an int32
	var aK, w, ao, ap, x, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU int64
	aq = m.G0
	c = aq - 16
	m.G0 = c
	if 1073741824 <= uint32(l3) {
		goto c
	}
	D = l1
	E = l2
	g = l3
d:
	if g != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
c:
	f = l0 + 32
	i = l1
	j = l2
	y = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ar = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	J = 1073741824
	k = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	K = k + 128
	L = k + 256
	N = c + 12
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = m.G0
	d = au - 16
	m.G0 = d
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	O = av & 7
	if at != 0 {
		goto h
	}
	B = j
	C = i
	U = J
	o = O
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto j
	}
k:
	V = f + o
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	az = W ^ ay
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(az)
	p = 1
	X = (o + p) & 7
	Y = U - p
	if Y != 0 {
		B = B + p
		C = C + p
		U = Y
		o = X
		goto i
	}
	Z = X
l:
	*(*int32)(unsafe.Add(a, uint32(N))) = Z
	m.G0 = d + 16
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn16394(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 1073741824
	aa = i + q
	ab = j + q
	ac = y - q
	if y < q {
		i = aa
		j = ab
		y = ac
		goto g
	}
	D = aa
	E = ab
	g = ac
	goto d
a:
	m.StepsLeft = b
	return 0
h:
	z = j
	A = i
	P = J
	l = O
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto n
	}
o:
	Q = f + l
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	R = aw ^ ax
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	n = 1
	S = (l + n) & 7
	T = P - n
	if T != 0 {
		z = z + n
		A = A + n
		P = T
		l = S
		goto m
	}
	Z = S
	goto l
n:
	aN = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
	m.StepsLeft = b - 1
	Fn16294(m, d+8, k, K, L)
	a = m.M
	b = m.StepsLeft
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aO
	goto o
j:
	aP = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aP
	m.StepsLeft = b - 1
	Fn16294(m, d+8, k, K, L)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aQ
	goto k
e:
	m.StepsLeft = b - 1
	aC = Fn16393(m, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ad = r + 128
	ae = r + 256
	h = l0 + 32
	af = c + 8
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = m.G0
	e = aF - 16
	m.G0 = e
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	s = aG & 7
	if aE != 0 {
		goto p
	}
	if g == 0 {
		x = s
		goto b
	}
	H = E
	I = D
	al = g
	v = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto r
	}
s:
	am = h + v
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	aK = an ^ aJ
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aK)
	w = 1
	ao = (v + w) & 7
	ap = al - w
	if ap != 0 {
		H = H + w
		I = I + w
		al = ap
		v = ao
		goto q
	}
	x = ao
b:
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	m.G0 = e + 16
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn16394(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
p:
	if g == 0 {
		x = s
		goto b
	}
	F = E
	G = D
	ag = g
	t = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto u
	}
v:
	ah = h + t
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ai = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	u = 1
	aj = (t + u) & 7
	ak = ag - u
	if ak != 0 {
		F = F + u
		G = G + u
		ag = ak
		t = aj
		goto t
	}
	x = aj
	goto b
u:
	aR = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aR
	m.StepsLeft = b - 1
	Fn16294(m, e+8, r, ad, ae)
	a = m.M
	b = m.StepsLeft
	aS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aS
	goto v
r:
	aT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aT
	m.StepsLeft = b - 1
	Fn16294(m, e+8, r, ad, ae)
	a = m.M
	b = m.StepsLeft
	aU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = aU
	goto s
}
func Fn16315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, r, h, s, d, e, t, i, u, v int32
	var w, j, x, f int32
	var k, y, z int64
	l = m.G0
	c = l - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l1
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8501621)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 147, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = -2
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 408 {
		goto c
	}
	f = -1
	goto d
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if n&8 != 0 {
		goto g
	}
	goto f
a:
	m.StepsLeft = b
	return 0
c:
	if l1 <= 0 {
		goto b
	}
	d = c + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8615511
	e = c + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	y = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = z
	m.StepsLeft = b - 1
	i = Fn16721(m, l0, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != -2 {
		f = i
		goto d
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8615447)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn16181(m, 6, 147, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16321(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, a, d, b int32
	c = 0
	switch l0 - 713 {
	case 0:
		goto c
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		b = c
		goto b
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	case 10:
		a = 58546528
		goto a
	case 13:
		goto g
	case 14:
		goto h
	case 16:
		goto i
	case 17:
		goto j
	case 18:
		goto k
	case 19:
		goto l
	case 20:
		goto m
	case 21:
		goto n
	default:
	}
	switch l0 - 409 {
	case 0:
		goto o
	default:
		b = c
	case 6:
		goto p
	}
b:
	return b
a:
	d = *(*int32)(unsafe.Add(e, uint32(a)))
	b = d
	goto b
e:
	a = 58546640
	goto a
d:
	a = 58546632
	goto a
p:
	a = 58546624
	goto a
c:
	a = 58546616
	goto a
o:
	a = 58546608
	goto a
m:
	a = 58546600
	goto a
k:
	a = 58546592
	goto a
i:
	a = 58546584
	goto a
g:
	a = 58546576
	goto a
f:
	a = 58546568
	goto a
n:
	a = 58546560
	goto a
l:
	a = 58546552
	goto a
j:
	a = 58546544
	goto a
h:
	a = 58546536
	goto a
}
func Fn16334(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, e, f, o, c, p, g, h, q, r, s, t, i, u, v int32
	var j, w, k, x, y, l, z int32
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if n != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	u = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
c:
	base.MemoryFill(m, l0, int32(0), int32(156))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	goto g
e:
	m.StepsLeft = b - 1
	Fn17007(m, l, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	l = y
	goto e
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e != 0 {
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g - h
	if h < g {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn17007(m, q, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn17129(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = c
	goto e
i:
	f = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if f != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto j
k:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto l
	}
b:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if j == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if k == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17010(m, j, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn16409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, f, j, y, k, z, p, q, A, r, s, B, g, l, C int32
	var n, D, t, u, E, v, w, o, h, F, x, d, G, H, I, J int32
	var K, L, N, O, P int32
	var e int64
	_ = L
	i = m.G0
	c = i + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	f = l2
	j = 8927084
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	k = Fn16829(m, y)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	p = Fn16829(m, z)
	a = m.M
	b = m.StepsLeft
	if k != p {
		r = p
		goto e
	}
	q = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A != 0 {
		f = f + q
		j = j + q
		goto d
	}
	r = k
e:
	if k-r == 0 {
		goto f
	}
	g = l2
	l = 8923092
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b - 1
	n = Fn16829(m, C)
	a = m.M
	b = m.StepsLeft
	D = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	t = Fn16829(m, D)
	a = m.M
	b = m.StepsLeft
	if n != t {
		v = t
		goto h
	}
	u = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E != 0 {
		g = g + u
		l = l + u
		goto g
	}
	v = n
h:
	if n-v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w + 4
	o = *(*int32)(unsafe.Add(a, uint32(w)))
	h = 0
	if base.B2i32(o == h)|h == h {
		goto i
	}
	x = h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8567663
c:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	d = Fn16709(m, l0, l2, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn16661(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn16718(m, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn16662(m, d, i+-4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn16711(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.G0 = c - -64
	m.StepsLeft = b
	return P
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s + 4
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + -12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8480396
	goto c
i:
	m.StepsLeft = b - 1
	F = Fn26283(m, o)
	a = m.M
	b = m.StepsLeft
	x = F
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn16558(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, q, r, f, j, s, t, g, k, l, d, n, o, O, u int32
	var v, P, Q, R, w, x, S, y, T, z, U, V, A, W, X, Y int32
	var B, C, D, E, Z, F, aa, G, p, e, H, I, ab, ac, J, ad int32
	var K, L, h int32
	var i int64
	N = m.G0
	c = N - 144
	m.G0 = c
	q = 1
	if l1 == 0 {
		h = q
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		h = q
		goto b
	}
	f = c + 4
	j = l1
	s = r
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = c + 40
	g = 0
	base.MemoryFill(m, t, g, int32(104))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	i = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	k = 58553440
	l = g
	d = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	o = -1
	O = base.B2i32(n == o)
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	if O == base.B2i32(u != o) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	if v != -1 {
		goto l
	}
m:
	if n == o {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q == n {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != u {
		goto a
	}
f:
	w = k + l*40
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x != 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if y != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	if E != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	if F == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aa = Fn17028(m, D, F)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		p = w
		goto c
	}
a:
	G = d + 40
	if 1640 != G {
		l = l + 1
		d = G
		goto k
	}
	e = 0
d:
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	if H != 1 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if I == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ab = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, 0, e, t)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if J != 0 {
		goto t
	}
h:
	K = j + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		j = K
		s = L
		goto j
	}
	h = ab
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return h
u:
	h = -2
	goto b
e:
	goto u
c:
	e = p
	goto d
s:
	p = k + d
	goto c
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P&v == 0 {
		goto a
	}
	goto m
n:
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	if x != S {
		goto a
	}
	p = w
	goto c
o:
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	switch T {
	case 0, 2:
	default:
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	if z == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	U = Fn17028(m, y, z)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = 0
	C = V
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	e = k + d
	goto d
i:
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	if A == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	X = Fn17028(m, W, A)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = Y
	C = 0
	goto v
p:
	e = 0
	goto d
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z != E {
		goto a
	}
	goto r
g:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn17007(m, J, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	goto h
	goto h
}
func Fn16567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, B, C, D, g, E, c, h, v, i, j, k, d, w, l, n int32
	var x, F, G, o, y, p, q, r, e, z, s, t, H, I, A, J int32
	var f int32
	m.StepsLeft = a - 1
	u = Fn16556(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if u <= 0 {
		f = u
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if C != 2 {
		f = 0
		goto b
	}
	if l0 == 1 {
		goto g
	}
	m.StepsLeft = a - 1
	g = Fn16555(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if base.B2i32(l0 != 7)|base.B2i32(g <= 0) != 0 {
		f = g
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	v = int32(*(*uint8)(unsafe.Add(b, _consts[146])))
	if base.B2i32(h == 0)|base.B2i32(h != v) != 0 {
		l = h
		n = v
		goto c
	}
	i = c + 1
	j = 8455583
h:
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
	w = 1
	if d == k {
		i = i + w
		j = j + w
		goto h
	}
	l = d
	n = k
c:
	if l-n != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 0
j:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 0
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8819899)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 147, A, A)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = -2
	goto b
k:
	*(*int64)(unsafe.Add(b, uint32(l2)+20)) = 4294967294
	goto d
i:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(b, _consts[147])))
	if base.B2i32(o == 0)|base.B2i32(o != y) != 0 {
		s = o
		t = y
		goto e
	}
	p = c + 1
	q = 8675746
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
	z = 1
	if e == r {
		p = p + z
		q = q + z
		goto l
	}
	s = e
	t = r
e:
	if s-t != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 1
	goto j
f:
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = x
	m.StepsLeft = a - 1
	F = Fn16555(m, 1, l1, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return F
m:
	x = 8675745
	goto f
g:
	D = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	switch D {
	case 0:
		x = 8455582
		goto f
	case 1:
		goto m
	default:
		goto d
	}
}
func Fn16640(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p int32
	if l0 <= 1033 {
		goto b
	}
	switch l0 - 1034 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	switch l0 - 1087 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if l0 == 1172 {
		goto g
	}
a:
	m.StepsLeft = a - 1
	o = Fn17269(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	m.StepsLeft = a
	return o
i:
	n = *(*int32)(unsafe.Add(b, _consts[152]))
	m.StepsLeft = a
	return n
j:
	l = *(*int32)(unsafe.Add(b, _consts[149]))
	m.StepsLeft = a
	return l
g:
	k = *(*int32)(unsafe.Add(b, _consts[153]))
	m.StepsLeft = a
	return k
d:
	j = *(*int32)(unsafe.Add(b, _consts[154]))
	m.StepsLeft = a
	return j
c:
	i = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a
	return i
f:
	h = *(*int32)(unsafe.Add(b, _consts[156]))
	m.StepsLeft = a
	return h
e:
	g = *(*int32)(unsafe.Add(b, _consts[157]))
	m.StepsLeft = a
	return g
k:
	if l0 != 408 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[158]))
	m.StepsLeft = a
	return f
l:
	e = *(*int32)(unsafe.Add(b, _consts[151]))
	m.StepsLeft = a
	return e
b:
	if l0 <= 407 {
		goto m
	}
	switch l0 - 912 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7:
		goto a
	case 8:
		goto i
	default:
		goto k
	}
m:
	if l0 == 6 {
		goto n
	}
	if l0 == 28 {
		goto j
	}
	if l0 != 116 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[150]))
	m.StepsLeft = a
	return d
n:
	c = *(*int32)(unsafe.Add(b, _consts[148]))
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return 0
}
func Fn16655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, q, c, r, s, t, f, u, v, l, w, n, x, y, z, o int32
	var A, B, C, g, d, D, E, F, G, p, H, I, J, K, L, h int32
	var i, j, N, k int32
	e = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if r&512 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	f = Fn16236(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn16251(m, f, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	o = l0
i:
	m.StepsLeft = a - 1
	A = Fn16246(m, o, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16237(m, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	k = 0
d:
	m.G0 = c + 80
	m.StepsLeft = a
	return k
b:
	m.StepsLeft = a - 1
	Fn16711(m, j)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = i
	goto d
c:
	g = -1
	m.StepsLeft = a - 1
	d = Fn16712(m, l4, l3, l5)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		i = g
		j = e
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn16734(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		h = g
		goto e
	}
	if l0 == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = G
k:
	m.StepsLeft = a - 1
	H = Fn16727(m, d, p)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		h = g
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	K = Fn16735(m, d, l1, l2, c+16, J)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
e:
	i = h
	j = d
	goto b
f:
	m.StepsLeft = a - 1
	s = Fn16246(m, l0, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	i = e
	j = e
	goto b
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, l, 8414561)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 524294, n, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = l
	goto d
h:
	o = f
	goto i
j:
	p = 0
	goto k
}
func Fn16695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, g, o, i, p, h, q, e, f, r, j, d, s, t, u int32
	var v, w, x, k, y int32
	var z, A, B, C, l, D, E int64
	n = m.G0
	b = n - 112
	m.G0 = b
	m.StepsLeft = c - 1
	g = Fn16398(m, l6)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	i = Fn16455(m, l7, 8904965, l8)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	h = Fn16451(m, i)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	k = 0
c:
	m.StepsLeft = c - 1
	Fn16457(m, i)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 112
		m.StepsLeft = c
		return k
	}
a:
	m.StepsLeft = c
	return 0
b:
	e = b + 32
	f = 0
	if base.B2i32(g == f)|f == f {
		goto d
	}
	j = f
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8432509
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8406913
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	z = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8575928
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	B = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	D = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = E
	m.StepsLeft = c - 1
	v = Fn16453(m, h, l0, l1, e)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn16452(m, h)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = base.B2i32(0 < v)
	goto c
d:
	m.StepsLeft = c - 1
	r = Fn26283(m, g)
	a = m.M
	c = m.StepsLeft
	j = r
	goto e
}
func Fn16702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, r, e, s, f, t, u, v, h, w, i, x, j, y int32
	var k, z, l, n, A, B, C, D, o, E, g, F, d int32
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	e = Fn16553(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn15805(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f <= 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(u) < uint32(f) {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if j != 0 {
		goto f
	}
	k = 64
g:
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	l = *(*int32)(unsafe.Add(b, uint32(z)+40))
	if l != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8414363)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 152, o, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
i:
	if g <= 0 {
		d = g
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = F
j:
	d = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	goto j
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, h, 8607924)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 16, 100, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = h
	goto b
f:
	y = *(*int32)(unsafe.Add(b, uint32(j)))
	k = y
	goto g
h:
	n = 0
	m.StepsLeft = a - 1
	A = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, k, l3, l4, l1, c+12, n, n, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto i
}
func Fn16770(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, p, q, r, s, t, u, e, v, f, w, x, g, y, h int32
	var z, i, A, B, C, D, E, F, G, j, d, k, H, l, I, n int32
	var J, K, L, N, O int32
	m.StepsLeft = a - 1
	c = Fn17004(m, 20, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn16233(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16233(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn16233(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if v == e {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if x == 0 {
		goto h
	}
i:
	h = 1
	z = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if z != 0 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn16236(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = i
	if i != 0 {
		d = h
		goto b
	}
c:
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn16233(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16233(m, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn16233(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	d = j
b:
	if d != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn16233(m, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn16233(m, l)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn16233(m, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	m.StepsLeft = a - 1
	Fn16237(m, k)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16237(m, l)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16237(m, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	f = Fn16236(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	if f == 0 {
		goto c
	}
	goto g
h:
	m.StepsLeft = a - 1
	g = Fn16236(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	if g == 0 {
		goto c
	}
	goto i
j:
	m.StepsLeft = a
	return c
}
func Fn16850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, z, d, p, q, h, i, j, k, r, l, c, n, e, s, A int32
	var t, o, f, u, B, C, D, v, E, F, G, w, g, x int32
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(b, uint32(d)+14)) = uint8(y)
	if l3 != 0 {
		p = 134217728
		if uint32(p) <= uint32(l3) {
			q = p
		} else {
			q = l3
		}
		i = l1
		k = l2
		l = l3
		n = q
		h = i
		j = k
		r = l
		c = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if c != 0 {
				e = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					s = int32(uint32(e) >> 3)
					A = int32(*(*uint8)(unsafe.Add(b, uint32(j+s))))
					t = 7
					o = e & t
					f = 1
					u = 128
					B = (0 - int32(uint32(A)>>(uint(o^t)%32))&f) & u
					*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(B)
					C = *(*int32)(unsafe.Add(b, uint32(l0)+100))
					D = *(*int32)(unsafe.Add(b, uint32(l0)+8))
					m.StepsLeft = a - 1
					Fn16843(m, d+15, d+14, f, f, C, l0+32, D)
					b = m.M
					a = m.StepsLeft
					v = h + s
					E = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
					F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+14)))
					G = E&(int32(-129)>>(uint(o)%32)) | int32(uint32(F&u)>>(uint(o)%32))
					*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(G)
					w = e + f
					if c<<3 != w {
						e = w
						continue
					}
					break
					break
				}
			} else {
			}
			g = r - c
			if uint32(g) < uint32(c) {
				x = g
			} else {
				x = c
			}
			if g != 0 {
				i = h + c
				k = j + c
				l = g
				n = x
				h = i
				j = k
				r = l
				c = n
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
}
func Fn17024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, e, g, k, l, u, v, n, w, o, x, h, p, y int32
	var i, z, A, q, B, r, j, s, C, D, t, E, F int32
	c = l0
	f = l3
	d = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if g == 0 {
		goto d
	}
	k = e + 1
	if g == 58 {
		e = k
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if l == 0 {
		goto e
	}
	o = (l - 48) & 255
	if uint32(o) <= 54 {
		goto f
	}
	h = -1
g:
	p = (g - 48) & 255
	if uint32(p) <= 54 {
		goto h
	}
	i = -1
i:
	if h|i < 0 {
		goto j
	}
	r = e + 2
	j = d + 1
	s = 0
	if c == s {
		c = s
		f = r
		d = j
		goto b
	}
	if uint32(l1) < uint32(j) {
		goto k
	}
	F = i<<4 | h
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(F)
	c = c + 1
	f = r
	d = j
	goto b
d:
	if l2 != 0 {
		goto l
	}
m:
	m.StepsLeft = a
	return 1
e:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8571092)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn16181(m, 15, 103, n, n)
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
f:
	x = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[159])))
	h = x
	goto g
h:
	y = *(*int32)(unsafe.Add(b, uint32(p<<2)+uint32(_consts[159])))
	i = y
	goto i
j:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8571092)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn16181(m, 15, 102, q, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8571092)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn16181(m, 15, 116, t, t)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	goto m
}
func Fn17034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, u, v, l, e, f, g, n, o, p, w, x, q, h, r, s int32
	var i, y, z, A, B, j, t, C, k, b int32
	d = 0
	if l1 == d {
		b = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		b = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(v-l) < uint32(l1) {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(l1) <= uint32(f-l) {
		goto b
	}
	if uint32(f) < uint32(l1) {
		goto d
	}
	g = f
e:
	n = g << 1
	if uint32(n) <= 256 {
		goto f
	}
	o = n
g:
	if g < 0 {
		goto h
	}
	p = o
i:
	m.StepsLeft = c - 1
	w = Fn15400(m, e, p)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto j
	}
	if w == 0 {
		b = d
		goto a
	}
b:
	if l2 == 0 {
		b = 1
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto k
	}
	i = q
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if y&1 != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = i + B
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	t = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if C&t == 0 {
		b = t
		goto a
	}
	k = j - l1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	b = 1
a:
	m.StepsLeft = c
	return b
d:
	g = l1
	goto e
f:
	o = 256
	goto g
h:
	p = -1
	goto i
j:
	m.StepsLeft = c
	return 0
k:
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == h {
		k = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		k = h
		goto c
	}
	i = s
	goto l
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = i + z - A
	goto n
}
func Fn17146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, e, s, R, t, u, f, S, T, v, g, w, U, x, y, h int32
	var V, W, X, z, i, A, Y, B, C, j, D, Z, aa, E, ab, ac int32
	var F, ad, ae, k, af, G, c, l, n, ag, ah, ai, d, H, I, J int32
	var o, K, aj, L, N, p, ak, al, am, O, P, an, Q, q int32
	_, _, _ = S, W, ad
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto b
	}
	e = l1
	s = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn26276(m, 8602794, s)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto i
	}
	t = e + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		e = t
		s = u
		goto h
	}
b:
	f = 0
j:
	if f != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto c
	}
	g = l1
	w = v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn26276(m, 8715016, w)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto n
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto m
	}
c:
	h = 0
o:
	if h != 0 {
		goto p
	}
q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto d
	}
	i = l1
	A = z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn26276(m, 8714084, A)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto s
	}
	B = i + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		i = B
		A = C
		goto r
	}
d:
	j = 0
t:
	if j != 0 {
		goto u
	}
v:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if k == 0 {
		q = 1
		goto e
	}
	if k == 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(b, uint32(k)))
	G = af
x:
	if 0 < G {
		goto y
	}
z:
	q = 1
e:
	m.StepsLeft = a
	return q
i:
	f = e
	goto j
k:
	m.StepsLeft = a - 1
	S = Fn17094(m, f, 8993497)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto l
	}
a:
	m.StepsLeft = a
	return 0
n:
	h = g
	goto o
p:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	W = Fn17094(m, h, V)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
s:
	j = i
	goto t
u:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(b, uint32(D)+32))
	F = ac
B:
	m.StepsLeft = a - 1
	ad = Fn17094(m, j, F)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
A:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8713968)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn16181(m, 37, 786690, E, E)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = 0
	goto B
w:
	G = -1
	goto x
y:
	c = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	n = 0
	if base.B2i32(l == n)|base.B2i32(c < n) != 0 {
		d = n
		goto f
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l)))
	if ag <= c {
		d = 0
		goto f
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(b, uint32(ah+c<<2)))
	d = ai
f:
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	I = 0
	if base.B2i32(l1 == I)|base.B2i32(H == I) != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)))
	if J == 0 {
		goto g
	}
	o = l1
	K = J
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aj = Fn26276(m, H, K)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto E
	}
	L = o + 20
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	if N != 0 {
		o = L
		K = N
		goto D
	}
g:
	p = 0
F:
	if p == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	al = Fn17094(m, p, ak)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		q = 0
		goto e
	}
G:
	O = c + 1
	P = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if P == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(b, uint32(P)))
	Q = an
I:
	if O < Q {
		c = O
		goto C
	}
	goto z
E:
	p = o
	goto F
H:
	Q = -1
	goto I
}
func Fn17216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, c, d, e, v, f, g, h, w, i, j, k, x, l, n int32
	var y, o, p, z, q, r, A, s, t, B, C int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	b = u + l1&255
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b)
	c = 8
	d = int32(uint32(l1) >> (uint(c) % 32))
	e = int32(uint32(b) >> (uint(c) % 32))
	if d|e == 0 {
	} else {
		v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
		f = v + (e + d&255)
		*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(f)
		g = int32(uint32(l1) >> 16)
		h = int32(uint32(f) >> 8)
		if g|h == 0 {
		} else {
			w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
			i = w + (h + g&255)
			*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(i)
			j = int32(uint32(l1) >> 24)
			k = int32(uint32(i) >> 8)
			if j|k == 0 {
			} else {
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
				l = x + (j + k)
				*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(l)
				n = int32(uint32(l) >> 8)
				if n == 0 {
				} else {
					y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
					o = n + y
					*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(o)
					p = int32(uint32(o) >> 8)
					if p == 0 {
					} else {
						z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
						q = p + z
						*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(q)
						r = int32(uint32(q) >> 8)
						if r == 0 {
						} else {
							A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
							s = r + A
							*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(s)
							t = int32(uint32(s) >> 8)
							if t == 0 {
							} else {
								B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
								C = B + t
								*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(C)
							}
						}
					}
				}
			}
		}
	}
	return
}
func Fn17220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, d, i, x, y, j, k, l, g, z, n, o, e, p, h int32
	var A, f, q, r, B, s, C, D, t, u, E, F, v int32
	var G, H int64
	w = m.G0
	c = w - 48
	m.G0 = c
	if l2 != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(uint32(d) >> 3)
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0+i))))
	G = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(c))) = H
	m.StepsLeft = a - 1
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	j = 7
	k = d & j
	l = int32(1) << (uint(k^j) % 32)
	if x&l != 0 {
		goto e
	}
	g = 0
f:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	n = g ^ z
	if l5 != 0 {
		goto g
	}
	o = g
h:
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(o)
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = l4 + e
	h = e + c
	A = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	f = 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h+f))))
	r = 7
	B = A<<(uint(f)%32) | int32(uint32(q)>>(uint(r)%32))
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(B)
	s = 2
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h+s))))
	D = q<<(uint(f)%32) | int32(uint32(C)>>(uint(r)%32))
	*(*uint8)(unsafe.Add(b, uint32(p+f))) = uint8(D)
	t = e + s
	if t != 16 {
		e = t
		goto i
	}
	u = l1 + i
	E = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	F = E&int32(int64(l)^int64(int32(-1))) | int32(uint32(n&128)>>(uint(k)%32))
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(F)
	v = d + 1
	if v != l2 {
		d = v
		goto c
	}
	goto b
d:
	m.StepsLeft = a
	return
e:
	g = -128
	goto f
g:
	o = n
	goto h
}
func Fn17262(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, n, o, d, p, q, r, s, t, u, c, v, f, w, l int32
	var e, g, h, x, y, z, i, A, B, C, D, E, F int32
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[160]))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(0 <= j)&base.B2i32(j != k) != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = m.G0
	d = o - 16
	m.G0 = d
	m.StepsLeft = b - 1
	p = Fn17183(m, 75673448, 9920)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[161]))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[162]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == 1) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = k & -32769
	u = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	c = Fn16779(m, u, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
b:
	m.G0 = d + 16
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, _consts[164]))
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	l = w
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= e {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[164]))
	h = 0
	if base.B2i32(g == h)|base.B2i32(e < h) != 0 {
		i = h
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x <= e {
		i = 0
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+e<<2)))
	i = z
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, A, B, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn17007(m, c, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	l = -1
	goto h
}
func Fn17271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, e, u, R, v, S, w, T, U, V, W, x, X, y, Y, g int32
	var c, Z, z, A, B, C, D, l, E, i, j, aa, n, o, ab, h int32
	var F, p, G, H, d, I, ac, J, q, r, K, s, L, N, t, k int32
	var O, P, ad, ae, af, ag, ah, ai, f int32
	_ = ae
	Q = m.G0
	e = Q - 16
	m.G0 = e
	if l1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	u = Fn17272(m, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	w = u
f:
	m.StepsLeft = a - 1
	T = Fn17267(m, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = T
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return f
c:
	g = 0
	m.StepsLeft = a - 1
	c = Fn15033(m, g, g, l0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c <= 0 {
		f = g
		goto b
	}
	if c < 0 {
		goto g
	}
	z = 2
	if uint32(c) < 128 {
		l = z
		goto h
	}
	A = z
	B = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = A + 1
	D = int32(uint32(B) >> 8)
	if D != 0 {
		A = C
		B = D
		goto i
	}
	l = C
h:
	if c^2147483647 <= l {
		goto j
	}
	E = c + l
k:
	i = E
l:
	if i < 0 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn17003(m, i, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = j
	n = e + 12
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	ab = 6
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(ab)
	h = o + 1
	if 128 <= c {
		goto m
	}
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(n))) = o + 2
n:
	ad = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	ae = Fn15033(m, ad, c, l0)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = j
	m.StepsLeft = a - 1
	ag = Fn15036(m, 0, e+8, i)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, j, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = ag
	goto b
o:
	V = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	if uint32(V-48) < 10 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, x, 8642948)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn16181(m, 8, 103, y, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		f = x
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	v = Fn17273(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v == 0 {
		goto o
	}
	w = v
	goto f
g:
	i = -1
	goto l
j:
	E = -1
	goto k
m:
	F = 0
	p = 1
	G = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	d = F + H
	I = int32(uint32(G) >> 8)
	if I != 0 {
		F = d
		p = p + H
		G = I
		goto p
	}
	ac = d | 128
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(ac)
	if d&3 != 0 {
		goto q
	}
	L = c
	N = d
r:
	if 3 <= uint32(d-1) {
		goto s
	}
d:
	*(*int32)(unsafe.Add(b, uint32(n))) = d + h + 1
	goto n
q:
	J = 0
	q = c
	r = J
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(r+(d+h)))) = uint8(q)
	K = int32(uint32(q) >> 8)
	s = r - 1
	if J-p&3 != s {
		q = K
		r = s
		goto t
	}
	L = K
	N = d + s
	goto r
s:
	t = L
	k = N - 3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 16711935
	*(*int32)(unsafe.Add(b, uint32(k+h))) = base.I32_rotr(t, int32(24))&O | base.I32_rotr(t&O, int32(8))
	P = 4
	if P < k+3 {
		t = 0
		k = k - P
		goto u
	}
	goto d
	goto d
}
func Fn17442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, n, e, o, c, p, q, r, s, t, f, g, u, h, v int32
	var i, j, w, x, y, z, k, A, B, C, D, E int32
	d = 0
	if l0 == d {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn17004(m, 20, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8418221)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 218, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 1
	if l1 != 0 {
		goto e
	}
	f = d
	g = 0
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)+108))
	i = v
h:
	m.StepsLeft = a - 1
	j = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, g, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	if j != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8418221)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16181(m, 6, 524294, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17443(m, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = q + 1
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+20))
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	f = s
	g = t
	goto f
g:
	i = 0
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = x + 1
	m.StepsLeft = a
	return c
}
func Fn17610(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, n, g, h, d, o, p, q, i, j, k, r, s, t, u int32
	var v, w, x, l, y, z, f int32
	var A, B int64
	e = 0
	m.StepsLeft = c - 1
	b = Fn17004(m, 56, 9104265, e)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 2048
	g = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 912 {
		goto c
	}
	i = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto e
	}
f:
	A = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	s = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if t != 0 {
		goto g
	}
h:
	f = 1
b:
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
c:
	i = 6
	goto d
e:
	m.StepsLeft = c - 1
	k = Fn15310(m, j)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k == 0 {
		f = e
		goto b
	}
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	Fn17007(m, u, 9104265, 0)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+44))
	x = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = c - 1
	l = Fn17020(m, w, x)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	if l == 0 {
		f = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	goto h
}
func Fn17756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, c, l, n, o, p, q, r, s, t, f, u, v, w, x int32
	var g, y, h, z, A, i, B, j, C, D, d int32
	e = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 9104265
	m.StepsLeft = a - 1
	l = Fn15247(m, l0, 9060210, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		d = e
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	p = Fn15035(m, l0, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		d = e
		goto b
	}
	if l2 != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	f = Fn17277(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn17286(m, f, c+24, c+28)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	g = Fn15065(m, 0, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+84))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	z = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, 8, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 9104265
	m.StepsLeft = a - 1
	r = Fn15247(m, l0, 8948727, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		d = e
		goto b
	}
	goto e
c:
	m.StepsLeft = a - 1
	i = Fn15228(m, l0, 9104214, 1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 1
	if base.B2i32(l2 == 0)|base.B2i32(i != j) != 0 {
		d = base.B2i32(i == j)
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn17757(m, l0, l2, 8)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto b
}
func Fn17809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, p, A, B, i, f, q, j, d, r, C, s, D, g, k int32
	var t, l, n, e, u, E, v, F, h, o, w, G, H, I, J, x int32
	var y, K, L int32
	_, _, _, _ = A, G, I, K
	z = m.G0
	c = z - 32
	m.G0 = c
	p = 9104265
	*(*int32)(unsafe.Add(b, uint32(c+16))) = p
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3 + 2
	m.StepsLeft = a - 1
	A = Fn15247(m, l0, 8520912, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	f = 58627888
	q = 8785837
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(f)))
	d = 0
	if base.B2i32(l2 == d)|base.B2i32(j < d) != 0 {
		g = d
		goto b
	}
	r = int32(uint32(j) >> 3)
	C = *(*int32)(unsafe.Add(b, uint32(l2)))
	if C <= r {
		g = d
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if s == 0 {
		g = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(s+r))))
	g = int32(uint32(D)>>(uint((j^-1)&7)%32)) & 1
b:
	if g == 0 {
		goto f
	}
	o = f
	w = q
g:
	if i&1 != 0 {
		goto h
	}
d:
	m.StepsLeft = a - 1
	I = Fn15232(m, l0, w)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(o)+16))
	if x != 0 {
		i = 1
		f = o + 12
		q = x
		goto e
	}
i:
	y = 9104214
j:
	m.StepsLeft = a - 1
	K = Fn15232(m, l0, y)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
k:
	if i&1 != 0 {
		goto i
	}
	y = 9093790
	goto j
f:
	k = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(k+16)))
	if t == 0 {
		goto k
	}
	l = k + 12
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	e = 0
	if base.B2i32(l2 == e)|base.B2i32(n < e) != 0 {
		h = e
		goto c
	}
	u = int32(uint32(n) >> 3)
	E = *(*int32)(unsafe.Add(b, uint32(l2)))
	if E <= u {
		h = e
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if v == 0 {
		h = e
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(v+u))))
	h = int32(uint32(F)>>(uint((n^-1)&7)%32)) & 1
c:
	if h == 0 {
		k = l
		goto l
	}
	o = l
	w = t
	goto g
h:
	m.StepsLeft = a - 1
	G = Fn15232(m, l0, 9061476)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn18052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, n, o, p, e, q, r, s, f, t, g, u, v, w, h int32
	var x, y, z, i, A, B, C, j, D, k, c int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8404008)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 108, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	if d == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	g = Fn16630(m, d, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	switch g + 2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		k = g
		goto j
	default:
	}
k:
	k = 0
j:
	c = k
b:
	m.StepsLeft = a
	return c
c:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	d = Fn18191(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8403949)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	goto b
g:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8403949)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 117, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto k
h:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8403949)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 115, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	goto b
i:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8403949)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 11, 116, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn18145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, z, d, j, k, A, B, C, l, D, t, u, n, o, E int32
	var F, G, p, H, f, g, h, I, J, K, L, N, v, O, P, w int32
	var Q, q, e, r, R, S, T, i, U, x, y int32
	s = 0
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return 0
i:
	if f == 0 {
		goto c
	}
	w = d + 1
	if c == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q
k:
	if q <= w {
		goto c
	}
	e = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 0
	if base.B2i32(c == r)|base.B2i32(e < r) != 0 {
		i = r
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= e {
		i = 0
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S+e<<2)))
	i = T
d:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U + x
	y = e + x
	if q != y {
		e = y
		goto l
	}
c:
	m.StepsLeft = b
	return 1
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = z
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	if l2 == -1 {
		goto o
	}
	t = 0
	u = base.B2i32(l2 == t)
	if d == t {
		f = u
		g = s
		goto b
	}
	n = d - 1
	o = 0
	if base.B2i32(c == o)|base.B2i32(n < o) != 0 {
		p = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= n {
		p = 0
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	p = G
e:
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	f = u
	g = H + 1
b:
	m.StepsLeft = b - 1
	h = Fn15161(m, 58639564, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn18169(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
m:
	d = -1
	goto n
o:
	if d == 0 {
		f = 1
		g = s
		goto b
	}
	j = d - 1
	k = 0
	if base.B2i32(c == k)|base.B2i32(j < k) != 0 {
		l = k
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A <= j {
		l = 0
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+j<<2)))
	l = C
f:
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = 0
	g = D
	goto b
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	m.StepsLeft = b - 1
	J = Fn17704(m, c, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn16179(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16180(m, 9104265, 0, 8393974)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn16181(m, 11, 524303, v, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto q
j:
	q = -1
	goto k
}
func Fn18200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, d, l, n, e, o, p, q, f, g, r, s, t, u int32
	var v, w, x, y, z, A, B, C, h, D, i int32
	m.StepsLeft = a - 1
	c = Fn17004(m, 24, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	if k == 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if n == 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn17007(m, p, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	if l3 == f {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn17017(m, l3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	if g != 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn15165(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn15077(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn16629(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn17007(m, y, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17007(m, c, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8413752)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn16181(m, 13, 524299, h, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	i = 1
	goto f
g:
	m.StepsLeft = a - 1
	d = Fn15124(m, 58523784)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d == 0 {
		goto d
	}
	goto h
i:
	m.StepsLeft = a - 1
	e = Fn15079(m, 3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn18355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, j, k, c, l, n, o, e, p, q, r, f, s, t int32
	var u, v, w, x, y, z, g int32
	var A int64
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+408)))
	h = l6 | d&254
	*(*uint8)(unsafe.Add(b, uint32(l0)+408)) = uint8(h)
	if d&24|(l1|l3) == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn17009(m, i, j, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	if l1 == c {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if l != l2 {
		goto d
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+28, l1, l2)
c:
	if l3 == 0 {
		goto b
	}
	if l4 != 12 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+148)) = t
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0)+140)) = A
b:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	g = 0
g:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8453838)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 105, e, e)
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
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8453838)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 109, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	y = Fn18362(m, l0, l5)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto g
}
func Fn18896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, x, y, d, e, j, f, k, l, n, g, o, p, h, q int32
	var i, r, s, t, u, z, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	m.StepsLeft = a - 1
	x = Fn17033(m, l1, 128, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		m.StepsLeft = a
		return 0
	}
	if x != 0 {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = 4
			j = l0 + d
			f = *(*int32)(unsafe.Add(b, uint32(j)))
			k = e - f
			l = 8380422
			n = 31
			g = k & (f - l) >> (uint(n) % 32)
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
			o = -1
			p = g ^ o
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = p
			h = *(*int32)(unsafe.Add(b, uint32(j+e)))
			q = e - h
			i = q & (h - l) >> (uint(n) % 32)
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
			r = i ^ o
			*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
			s = 1
			t = *(*int32)(unsafe.Add(b, uint32(c)+8))
			*(*int32)(unsafe.Add(b, uint32(c)+8)) = t + s
			u = 5
			z = p&k | g&(u-f) | (q&r|i&(u-h))<<(uint(e)%32)
			*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(z)
			if uint32(d) < 1016 {
				d = d + 8
				continue
			}
			break
			break
		}
		v = s
	} else {
		v = 0
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return v
}
func Fn19454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, h, r, s, t, i, u, j, v, w, e, x, k, y int32
	var l, z, A, n, B, o, p, C, D, E, F, f, d int32
	g = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, 0, 8678197)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 128, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = g
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	j = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if j == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn15305(m, j)
	b = m.M
	a = m.StepsLeft
	w = base.I32_div_s(v+7, int32(8))
	e = w
g:
	if l1 == 0 {
		goto h
	}
	if uint32(l3) < uint32(e) {
		goto i
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = c + 12
	if n != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l4 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	E = Fn15679(m, l1, p, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = E
m:
	if f <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	d = 1
	goto b
c:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r != 0 {
		goto e
	}
	goto d
a:
	m.StepsLeft = a
	return 0
f:
	e = -1
	goto g
h:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	d = 1
	goto b
i:
	m.StepsLeft = a - 1
	Fn16179(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn16180(m, 9104265, k, 8678197)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn16181(m, 57, 106, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = k
	goto b
j:
	B = *(*int32)(unsafe.Add(b, uint32(A)+68))
	*(*int32)(unsafe.Add(b, uint32(n))) = B
	goto k
l:
	m.StepsLeft = a - 1
	C = Fn15680(m, l1, p, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
	goto m
n:
	d = 0
	goto b
}
func Fn19470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, e, q, P, r, s, f, t, Q, R, u, S, T, v, g int32
	var w, U, x, y, h, V, z, W, X, A, i, B, Y, C, D, j int32
	var E, Z, aa, F, ab, ac, G, k, H, ad, I, J, l, ae, af, ag int32
	var K, n, L, ah, N, O, o, ai, aj, ak, al, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto c
	}
	e = l1
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn26276(m, 8734081, q)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto j
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto i
	}
c:
	f = 0
k:
	if f != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto d
	}
	g = l1
	w = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn26276(m, 8701528, w)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto o
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto n
	}
d:
	h = 0
p:
	if h != 0 {
		goto q
	}
r:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto e
	}
	i = l1
	B = A
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn26276(m, 8432195, B)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto t
	}
	C = i + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		i = C
		B = D
		goto s
	}
e:
	j = 0
u:
	if j != 0 {
		goto v
	}
w:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto f
	}
	k = l1
	H = G
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = Fn26276(m, 8615511, H)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto y
	}
	I = k + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		k = I
		H = J
		goto x
	}
f:
	l = 0
z:
	if l != 0 {
		goto A
	}
B:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if K == 0 {
		goto g
	}
	n = l1
	L = K
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn26276(m, 8622114, L)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto D
	}
	N = n + 20
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 0 {
		n = N
		L = O
		goto C
	}
g:
	o = 0
E:
	if o != 0 {
		goto F
	}
h:
	d = 1
a:
	m.StepsLeft = a
	return d
j:
	f = e
	goto k
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if t == -1 {
		goto G
	}
	u = t
H:
	m.StepsLeft = a - 1
	S = Fn17068(m, f, u)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		d = c
		goto a
	}
	goto m
G:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+36))
	u = int32(uint32(R)>>12) & 1
	goto H
b:
	m.StepsLeft = a
	return 0
o:
	h = g
	goto p
q:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	switch V {
	case 0:
		z = 9104265
	case 1:
		goto I
	default:
		d = c
		goto a
	}
J:
	m.StepsLeft = a - 1
	W = Fn17087(m, h, z)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		d = c
		goto a
	}
	goto r
I:
	z = 8904965
	goto J
t:
	j = i
	goto u
v:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if E != 0 {
		goto K
	}
	F = 9104265
L:
	m.StepsLeft = a - 1
	ab = Fn17087(m, j, F)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		d = c
		goto a
	}
	goto w
K:
	m.StepsLeft = a - 1
	Z = Fn16398(m, E)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	F = Z
	goto L
y:
	l = k
	goto z
A:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	af = Fn17074(m, l, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		d = c
		goto a
	}
	goto B
D:
	o = n
	goto E
F:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	ak = Fn17095(m, o, ai, aj)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == 0 {
		d = c
		goto a
	}
	goto h
	goto h
}
func Fn19554(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, g, f, e, h, v int32
	var w, i, x, y, j, z, A, B, C, D, E, F, G int32
	var H, d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn17004(m, 48, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn18261(m, n, o, c+12, c+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	t = Fn18261(m, r, s, c+4, c+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	g = 32
	f = c + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	j = 1
g:
	if j != 0 {
		H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
		z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn18254(m, c+32)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn17007(m, B, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn17009(m, D, E, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn17007(m, c, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn16241(m, h)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = w
		goto f
	}
	j = 0
	goto g
}
func Fn19562(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, g, f, e, h, v int32
	var w, i, x, y, j, z, A, B, C, D, E, F, G int32
	var H, d int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn17004(m, 48, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	p = Fn18261(m, n, o, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	t = Fn18261(m, r, s, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	g = 4
	f = c + g
	e = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	j = 1
g:
	if j != 0 {
		H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
		z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
		m.StepsLeft = b
		return c
	}
b:
	m.StepsLeft = b - 1
	Fn18254(m, c+4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn17007(m, B, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn17009(m, D, E, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn17007(m, c, 9104265, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	v = Fn16241(m, h)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = w
		goto f
	}
	j = 0
	goto g
}
func Fn19732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, d, e, q, i, r, j, k, l, s, t, n, u, v, o int32
	var w, x, g, y, z, A, B, f, C, h int32
	c = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	if base.B2i32(l1&7 == c)|base.B2i32(l0 == c) != 0 {
		h = c
		goto d
	}
	m.StepsLeft = a - 1
	e = Fn17048(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		h = c
		goto d
	}
	if l1&132 != 0 {
		goto f
	}
	if l1&3 == 0 {
		goto b
	}
g:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = j
	k = d + 8
	l = d + 12
	if k != 0 {
		goto h
	}
i:
	if l != 0 {
		goto j
	}
k:
	if l1&1 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if n == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn17062(m, e, 0, 8419352, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto l
	}
e:
	o = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn17062(m, e, 0, 8825497, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
l:
	f = c
c:
	m.StepsLeft = a - 1
	Fn17049(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = f
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	g = Fn17058(m, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		f = c
		goto c
	}
	m.StepsLeft = a - 1
	z = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, g, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17104(m, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = z
	goto c
f:
	m.StepsLeft = a - 1
	i = Fn16757(m, l0+8, e, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l1&3 != 0 {
		goto m
	}
	if i == 0 {
		f = c
		goto c
	}
	goto b
m:
	if i == 0 {
		f = c
		goto c
	}
	goto g
h:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	*(*int32)(unsafe.Add(b, uint32(k))) = s
	goto i
j:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(l))) = t
	goto k
}
func Fn19758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, e, k, f, l, n, o, g, h, p, i, q, r, s, t int32
	var u, v, w, x, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	switch j - 2 {
	case 0:
		goto f
	default:
		f = c
	case 2:
		e = 58533408
		goto c
	case 4:
		goto g
	}
h:
	if f != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	g = o & 24576
	if g == 0 {
		h = 58533376
		goto d
	}
	if g != 16384 {
		goto k
	}
	h = 58533392
d:
	p = *(*int32)(unsafe.Add(b, uint32(h)+4))
	i = p
l:
	if i != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if s&2 != 0 {
		goto o
	}
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	w = Fn17059(m, l1, l2, 8670005, int32(uint32(v)>>12)&1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = w
a:
	m.StepsLeft = a
	return d
c:
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	f = k
	goto h
g:
	e = 58533424
	goto c
f:
	e = 58533416
	goto c
i:
	m.StepsLeft = a - 1
	l = Fn17060(m, l1, l2, 8468930, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = c
		goto a
	}
	goto j
b:
	m.StepsLeft = a
	return 0
k:
	if g != 8192 {
		i = 0
		goto l
	}
	h = 58533384
	goto d
m:
	m.StepsLeft = a - 1
	q = Fn17060(m, l1, l2, 8641502, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		d = c
		goto a
	}
	goto n
o:
	m.StepsLeft = a - 1
	t = Fn17059(m, l1, l2, 8820767, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		d = c
		goto a
	}
	goto e
	goto e
}
func Fn19776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, g, w, j, h, k, x, l, n, e, y, z, A, B, C int32
	var D, E, F, G, o, i, p, H, q, r, f, I, s, J, K, t int32
	var u, L, c int32
	v = m.G0
	d = v - 16
	m.G0 = d
	g = 1
	if l1 == 0 {
		c = g
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		c = g
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	if j == 0 {
		goto c
	}
	h = l1
	k = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn26276(m, 8404269, k)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto g
	}
	l = h + 20
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n != 0 {
		h = l
		k = n
		goto f
	}
c:
	e = 0
h:
	if e != 0 {
		goto i
	}
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == 0 {
		goto d
	}
	i = l1
	p = o
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn26276(m, 8514593, p)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto l
	}
	q = i + 20
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r != 0 {
		i = q
		p = r
		goto k
	}
d:
	f = 0
m:
	if f == 0 {
		c = g
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if I != 4 {
		c = 0
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)+8))
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17007(m, J, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = t
	if s == t {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn17017(m, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = u
	c = base.B2i32(u != 0)
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	c = 0
	goto a
g:
	e = h
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0 + 9
	y = *(*int32)(unsafe.Add(b, uint32(e)+12))
	z = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if y != z {
		goto e
	}
	m.StepsLeft = a - 1
	A = Fn17086(m, e, d+12, 57, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn17014(m, C, D, 9104265, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 0
		F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
		G = F | 1
		*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(G)
		goto j
	}
b:
	m.StepsLeft = a
	return 0
l:
	f = i
	goto m
}
func Fn19935(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, l, i, d, n, o, p, f, q, r, g, s, j, k, t int32
	var u, v, w, x, y, e int32
	h = 0
	if l0 == h {
		e = h
		goto a
	}
	m.StepsLeft = c - 1
	b = Fn17004(m, 168, 9104265, 0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b != 0 {
		goto d
	}
e:
	e = 0
a:
	m.StepsLeft = c
	return e
b:
	m.StepsLeft = c
	return 0
d:
	base.MemoryCopy(m, b, l0, int32(168))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if d == i {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if d == n {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o == 0 {
		goto f
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if g != 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto k
	}
l:
	if l1&3 == 0 {
		e = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if u != 0 {
		goto m
	}
n:
	if l1&1 == 0 {
		e = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	e = b
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = p + 1
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q == 0 {
		goto o
	}
p:
	goto h
o:
	r = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = r + 1
	goto p
i:
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s + 1
	goto j
q:
	m.StepsLeft = c - 1
	Fn18860(m, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto e
k:
	m.StepsLeft = c - 1
	k = Fn17017(m, j)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	if k == 0 {
		goto q
	}
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+144))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + w<<1
	goto n
}
func Fn19943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, u, d, D, E, e, f, v, g, F, G, h, H, c, l, n int32
	var o, w, I, J, K, L, N, x, O, P, Q, R, S, T, U, p int32
	var q, r, y, z, A, s, B, t, C, V, i, j int32
	k = 0
	if l0 == k {
		j = k
		goto b
	}
	u = l1 & 3
	if u == 0 {
		goto f
	}
	d = 0
	if l1&3 == d {
		e = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if D == 0 {
		e = d
		goto c
	}
	if l1&1 != 0 {
		goto g
	}
h:
	e = 1
c:
	if e == 0 {
		j = k
		goto b
	}
	if u != 3 {
		j = 1
		goto b
	}
	f = 0
	v = m.G0
	g = v + -64
	m.G0 = g
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if F == f {
		i = f
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if G == 0 {
		i = f
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn18854(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		i = f
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+144))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = v + -32
	w = *(*int32)(unsafe.Add(a, uint32(c)+148))
	I = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+20))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, o, K-1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = 0
	O = *(*int32)(unsafe.Add(a, uint32(l)+24))
	P = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	R = Fn18857(m, h, c, x, O, c+Q<<1, o, g, n)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto i
	}
	C = x
j:
	m.StepsLeft = b - 1
	Fn18855(m, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = C
d:
	m.G0 = g - -64
	j = i
b:
	m.StepsLeft = b
	return j
f:
	m.StepsLeft = b
	return 1
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if E == 0 {
		e = d
		goto c
	}
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	p = 0
	if n == p {
		t = p
		goto e
	}
	q = g
	r = l0 + U*3
	y = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z == A {
		goto l
	}
	t = z - A
e:
	C = base.B2i32(t == 0)
	goto j
l:
	s = 1
	B = y - s
	if B != 0 {
		q = q + s
		r = r + s
		y = B
		goto k
	}
	t = p
	goto e
}
func Fn20108(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, e, l, q, f, g, r, s, t, n, h, i, u, v, w, o int32
	var j, k, x, y, z, p, c, A int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == d {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l)))
	if q != 1 {
		m.StepsLeft = a
		return 0
	}
c:
	f = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = f + e
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g+20))))
	if r != 0 {
		c = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g+21))))
	if s != 0 {
		c = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g+22))))
	if t != 0 {
		c = d
		goto a
	}
	n = f + 3
	if n != 111 {
		f = n
		goto d
	}
	h = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = h + e
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i+131))))
	if u != 0 {
		c = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i+132))))
	if v != 0 {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(i+133))))
	if w != 0 {
		c = d
		goto a
	}
	o = h + 3
	if o != 111 {
		h = o
		goto e
	}
	j = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = j + e
	x = int32(*(*uint8)(unsafe.Add(b, uint32(k+242))))
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(k+243))))
	if y != 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(k+244))))
	if z != 0 {
		goto b
	}
	p = j + 3
	if p != 111 {
		j = p
		goto f
	}
	c = 1
a:
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	if A == 0 {
	}
g:
	m.StepsLeft = a
	return c
h:
	c = 0
	goto a
b:
	goto h
	goto g
}
func Fn20112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, n, f, d, g, o, p, q, h, r, s, t, u, v, i int32
	var w, x, j, y, z, k, A, B, C, D, E, F, G, H, I, J int32
	var K, L, e int32
	l = l1
	c = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	*(*uint8)(unsafe.Add(b, uint32(f)+15)) = uint8(l)
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = l0 + 20
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	p = Fn16524(m, d, g, o, c)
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
	h = l0 + 84
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	s = Fn16525(m, d, h, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn16525(m, d, f+15, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		e = c
		goto b
	}
	i = 0
	if base.B2i32(l2 == i)|base.B2i32(l3 == i) == i {
		goto d
	}
e:
	j = 0
	if base.B2i32(l4 == j)|base.B2i32(l5 == j) == j {
		goto f
	}
g:
	k = 0
	if base.B2i32(l6 == k)|base.B2i32(l7 == k) == k {
		goto h
	}
c:
	m.StepsLeft = a - 1
	C = Fn16526(m, d, g, 0, 64)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = c
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	F = Fn16524(m, d, g, E, 0)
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
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	I = Fn16525(m, d, h, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = c
		goto b
	}
	m.StepsLeft = a - 1
	K = Fn16526(m, d, h, 0, 64)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = base.B2i32(K != 0)
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	w = Fn16525(m, d, l2, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		e = c
		goto b
	}
	goto e
f:
	m.StepsLeft = a - 1
	y = Fn16525(m, d, l4, l5)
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
	goto g
h:
	m.StepsLeft = a - 1
	A = Fn16525(m, d, l6, l7)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = c
		goto b
	}
	goto c
	goto c
}
func Fn20706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, i, d, e, j, u, v, k, w, x, f, l, n, g int32
	var o, p, h, y, z, q, A, B, C, r, D, E, F int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+80)))
	if 0 <= i {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	r = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn17220(m, l2, l1, l3, C, l0+32, int32(uint32(i)>>(uint(r)%32))&r, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = F
	m.G0 = c + 16
	m.StepsLeft = b
	return 1
c:
	if 268435456 <= uint32(l3) {
		goto d
	}
	o = l1
	p = l2
	h = l3
e:
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	q = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn17220(m, p, o, h<<3, y, l0+32, int32(uint32(z)>>(uint(q)%32))&q, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
d:
	d = l1
	e = l2
	j = l3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	k = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn17220(m, e, d, -2147483648, u, l0+32, int32(uint32(v)>>(uint(k)%32))&k, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 268435456
	l = e + f
	n = d + f
	g = j - f
	if 268435455 < uint32(g) {
		d = n
		e = l
		j = g
		goto f
	}
	o = n
	p = l
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn21049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, E, v, c, i, w, j, k, x, y, d, F, z, A, G, l int32
	var f, g, h, n, B, H, o, p, C, D, q, r, s, t, u int32
	e = 0
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	v = E + 1
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	w = v&255 - i
	if e < w {
		goto b
	}
	j = e
c:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	x = int32(uint32(v)>>8) - k
	y = 0
	if y < x {
		goto d
	}
	d = y
e:
	F = int32(*(*uint16)(unsafe.Add(b, uint32(c)+6)))
	z = F - k
	A = z + 1
	if uint32(A) <= uint32(d) {
		s = d
		t = j
		u = e
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(b, uint32(c)+2)))
	l = 1
	f = G - i + l
	g = d
	h = j
	n = d * f << (uint(l) % 32)
	B = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) < uint32(f) {
		goto g
	}
	q = B
h:
	r = 0
	if base.B2i32(g == z) == r {
		g = g + 1
		h = r
		n = n + f<<(uint(l)%32)
		B = q
		goto f
	}
	s = A
	t = r
	u = q
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = t + i | (s+k)<<8
	m.StepsLeft = a
	return u
b:
	j = w
	goto c
d:
	d = x
	goto e
g:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = H + (n + h<<1)
	p = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	if C != 65535 {
		s = g
		t = p
		u = C
		goto a
	}
	D = p + 1
	if f != D {
		o = o + 2
		p = D
		goto i
	}
	q = 65535
	goto h
}
func Fn21052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, j, u, v, k, d, e, l, n, f, w, g, b, o, i, p int32
	var q, r, x, y, s, t int32
	_ = w
	h = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(c, uint32(l1)))
	k = v
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = k + 1
	e = int32(uint32(h) >> 1)
	l = 0
	n = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(c, uint32(u+e<<4)))
	if f == d {
		goto d
	}
	w = base.B2i32(uint32(f) < uint32(d))
	if uint32(f) < uint32(d) {
		goto e
	}
	g = e
f:
	if uint32(f) < uint32(d) {
		goto g
	}
	b = l
h:
	o = int32(uint32(g-b)>>1) + b
	i = d - f + e
	if uint32(i) < uint32(b) {
		goto i
	}
	p = i
j:
	if uint32(g) <= uint32(i) {
		goto k
	}
	q = p
l:
	if uint32(b) < uint32(g) {
		e = q
		l = b
		n = g
		goto c
	}
	if uint32(h) <= uint32(b) {
		goto m
	}
	if b != 0 {
		goto n
	}
	s = 0
	t = 0
o:
	*(*int32)(unsafe.Add(c, uint32(l1))) = t
	m.StepsLeft = a
	return s
a:
	j = 0
	*(*int32)(unsafe.Add(c, uint32(l1))) = j
	m.StepsLeft = a
	return j
d:
	if e == 0 {
		k = d
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = d
	m.StepsLeft = a
	return e + 1
e:
	g = n
	goto f
g:
	b = e + 1
	goto h
i:
	p = o
	goto j
k:
	q = o
	goto l
m:
	r = 0
	*(*int32)(unsafe.Add(c, uint32(l1))) = r
	m.StepsLeft = a
	return r
n:
	x = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(c, uint32(x+b<<4)))
	s = b + 1
	t = y
	goto o
}
func Fn21085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	c := m.M
	var n, g, r, s, h, d, b, a, o, t, u, v, i, j, w, k int32
	var l, e, y, p, q, x int32
	n = 0
	g = *(*int32)(unsafe.Add(c, uint32(l0)))
	if uint32(g) < uint32(l1) {
		goto d
	}
	x = n
e:
	m.StepsLeft = f
	return x
d:
	r = l3 << 1
	s = l1 - g
	if uint32(r) < uint32(s) {
		goto f
	}
	h = s
g:
	if h == 0 {
		goto h
	}
	d = 0
	b = 1
	a = n
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(d+g))))
	switch o {
	case 0, 9, 10, 12, 13, 32:
		i = b
		j = a
		goto a
	default:
	}
	if base.I32_extend8_s(o) < 0 {
		k = d
		l = b
		e = a
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(c, uint32(o)+uint32(_consts[165]))))
	if 15 < uint32(t) {
		k = d
		l = b
		e = a
		goto b
	}
	u = b<<4 | t
	if b&16 == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(c, uint32(l2+a))) = uint8(u)
	v = 1
	i = v
	j = a + v
a:
	w = d + 1
	if h != w {
		d = w
		b = i
		a = j
		goto i
	}
	k = h
	l = i
	e = j
b:
	if l == 1 {
		p = k
		q = e
		goto c
	}
	y = l << 4
	*(*uint8)(unsafe.Add(c, uint32(l2+e))) = uint8(y)
	p = k
	q = e + 1
c:
	*(*int32)(unsafe.Add(c, uint32(l0))) = p + g
	x = q
	goto e
f:
	h = r
	goto g
h:
	p = 0
	q = n
	goto c
j:
	i = u
	j = a
	goto a
}
func Fn21153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, j, u, v, e, f, w, x, y, z, A, k, B, g, i int32
	var C, l, D, n, o, E, p, F, h, q, G, r, c int32
	var s int64
	t = m.G0
	d = t - 16
	m.G0 = d
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l2))) = s
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(j)+128))
	v = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if v != 0 {
		goto c
	}
	e = 18
	if 255 < uint32(l1) {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	w = *(*int32)(unsafe.Add(a, uint32(f)+1188))
	if w == 0 {
		c = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+3084))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k == 0 {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+1188))
	g = 0
	i = B
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if z != C {
		goto e
	}
	if g < 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = g
	o = D
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	m.StepsLeft = b - 1
	p = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, n, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if p != 0 {
		c = p
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = h
	q = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 0 {
		goto g
	}
	r = q
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r
	c = q
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
c:
	n = l1
	o = j
	goto f
b:
	m.StepsLeft = b
	return 0
e:
	l = g + 1
	if k != l {
		g = l
		i = i + 2
		goto d
	}
	c = e
	goto a
g:
	r = h + G
	goto h
}
func Fn21344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, d, p, w, q, h, x, f, i, j, k, y, z, r, l, n int32
	var g, s, t, o, u, v, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+928))
	if d == c {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if p == 0 {
		b = c
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if w == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if q == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x != 0 {
		b = c
		goto a
	}
	f = 0
	i = q
b:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	j = int32(uint32(i-f)>>1) + f
	k = h + j*6
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	r = y<<8 | z
	if uint32(r) < uint32(l1) {
		goto c
	}
	if uint32(r) <= uint32(l1) {
		goto d
	}
	l = f
	n = j
e:
	if uint32(l) < uint32(n) {
		f = l
		i = n
		goto b
	}
	b = 0
a:
	m.StepsLeft = e
	return b
d:
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(k)+6))
	t = 16711935
	o = base.I32_rotr(s&t, int32(8)) | base.I32_rotr(s, int32(24))&t
	if o == g {
		b = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if uint32(u) < uint32(o) {
		b = g
		goto a
	}
	v = o + h
	if uint32(u+p) <= uint32(v) {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(base.B2i32(l2 == 0))
	b = 1
	goto a
c:
	l = j + 1
	n = i
	goto e
}
func Fn21457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	d := m.M
	var G, ai, e, b, H, c, h, aj, a, s, j, ak, t, u, I, v int32
	var J, K, w, x, y, k, l, al, z, A, L, B, N, O, C, n int32
	var o, am, D, E, P, F, Q, R, f, S, an, i int32
	var T, p, U, V, W, X, ao, Y, q, Z, aa, ab, ac, ap, ad, r int64
	var ae, af, ag, ah, aq int64
	_, _, _ = ak, al, am
	G = 0
	ai = *(*int32)(unsafe.Add(d, uint32(l0)))
	if ai == G {
		goto c
	}
	e = 0
	b = 65536
	H = G
d:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	c = *(*int32)(unsafe.Add(d, uint32(e+l2)))
	if c == 0 {
		f = b
		goto a
	}
	h = 0
	aj = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	a = *(*int32)(unsafe.Add(d, uint32(aj+e)))
	if a == h {
		i = h
		goto b
	}
	if a == c {
		f = b
		goto a
	}
	if l1&16384 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(d, uint32(e+l3)))
	if a <= w {
		i = h
		goto b
	}
	x = *(*int32)(unsafe.Add(d, uint32(e+l4)))
	if x <= a {
		i = h
		goto b
	}
	if a < c {
		goto f
	}
	C = x - a
	n = x - c
	o = 0
	ad = base.I64_extend_i32_s(n)
	am = base.B2i32(n < o)
	if n < o {
		goto g
	}
	r = ad
h:
	if r == 0 {
		goto i
	}
	ae = base.I64_extend_i32_s(C)
	if C < 0 {
		goto j
	}
	af = ae
k:
	ag = base.I64_extend_i32_s(b)
	if b < 0 {
		goto l
	}
	ah = ag
m:
	aq = base.I64_div_u_s(af*ah+int64(uint64(r)>>1), r)
	D = base.I32_wrap_i64(aq)
n:
	E = 0
	P = b>>31 | 1
	if C < E {
		goto o
	}
	F = P
p:
	if n < o {
		goto q
	}
	Q = F
r:
	if Q < 0 {
		goto s
	}
	R = D
t:
	f = R
a:
	S = H + 1
	an = *(*int32)(unsafe.Add(d, uint32(l0)))
	if uint32(S) < uint32(an) {
		e = e + 4
		b = f
		H = S
		goto d
	}
	i = f
b:
	m.StepsLeft = g
	return i
c:
	m.StepsLeft = g
	return 65536
e:
	s = 0
	if base.B2i32(base.B2i32(a < c)&base.B2i32(s < a) == s)&(base.B2i32(a <= c)|base.B2i32(s <= a)) != 0 {
		i = h
		goto b
	}
	j = 0
	T = base.I64_extend_i32_s(c)
	ak = base.B2i32(c < j)
	if c < j {
		goto u
	}
	p = T
v:
	if p == 0 {
		goto w
	}
	U = base.I64_extend_i32_s(a)
	if a < 0 {
		goto x
	}
	V = U
y:
	W = base.I64_extend_i32_s(b)
	if b < 0 {
		goto z
	}
	X = W
A:
	ao = base.I64_div_u_s(V*X+int64(uint64(p)>>1), p)
	t = base.I32_wrap_i64(ao)
B:
	u = 0
	I = b>>31 | 1
	if a < u {
		goto C
	}
	v = I
D:
	if c < j {
		goto E
	}
	J = v
F:
	if J < 0 {
		goto G
	}
	K = t
H:
	f = K
	goto a
u:
	p = 0 - T
	goto v
w:
	t = 2147483647
	goto B
x:
	V = 0 - U
	goto y
z:
	X = 0 - W
	goto A
C:
	v = u - I
	goto D
E:
	J = u - v
	goto F
G:
	K = j - t
	goto H
f:
	y = a - w
	k = c - w
	l = 0
	Y = base.I64_extend_i32_s(k)
	al = base.B2i32(k < l)
	if k < l {
		goto I
	}
	q = Y
J:
	if q == 0 {
		goto K
	}
	Z = base.I64_extend_i32_s(y)
	if y < 0 {
		goto L
	}
	aa = Z
M:
	ab = base.I64_extend_i32_s(b)
	if b < 0 {
		goto N
	}
	ac = ab
O:
	ap = base.I64_div_u_s(aa*ac+int64(uint64(q)>>1), q)
	z = base.I32_wrap_i64(ap)
P:
	A = 0
	L = b>>31 | 1
	if y < A {
		goto Q
	}
	B = L
R:
	if k < l {
		goto S
	}
	N = B
T:
	if N < 0 {
		goto U
	}
	O = z
V:
	f = O
	goto a
I:
	q = 0 - Y
	goto J
K:
	z = 2147483647
	goto P
L:
	aa = 0 - Z
	goto M
N:
	ac = 0 - ab
	goto O
Q:
	B = A - L
	goto R
S:
	N = A - B
	goto T
U:
	O = l - z
	goto V
g:
	r = 0 - ad
	goto h
i:
	D = 2147483647
	goto n
j:
	af = 0 - ae
	goto k
l:
	ah = 0 - ag
	goto m
o:
	F = E - P
	goto p
q:
	Q = E - F
	goto r
s:
	R = o - D
	goto t
}
func Fn21571(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, k, g, b, e, l, n, h, o, i, p, q, r, s, t int32
	var u, f int32
	var v, w, x, y, z, A int64
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if k != 1398163232 {
		f = 18
		goto a
	}
	g = 37
	b = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if b == 0 {
		f = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		f = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	h = Fn20765(m, n, e, d+12)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != 0 {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = x
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+38))
	*(*int32)(unsafe.Add(a, uint32(l0)+62)) = r
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(s)
	y = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = A
	if e != 0 {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = u
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return f
b:
	m.StepsLeft = c
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, h, t, e)
	goto d
}
func Fn21762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, n, f, o, p, q, g, h, r, s, t, u, i, j, v, w int32
	var d, x, e, y, z, A, B, C, D, E, F, G, k, l int32
	c = 32 - l3
	n = l2 << 2
	f = l0 + n
	o = l1 + n
	p = o - 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = q << (uint(l3) % 32)
	h = l2 - 1
	if h == 0 {
		k = g
		l = f
	} else {
		if h&1 != 0 {
			r = f - 4
			s = o - 8
			t = *(*int32)(unsafe.Add(a, uint32(s)))
			*(*int32)(unsafe.Add(a, uint32(r))) = int32(int64(g)|int64(int32(uint32(t)>>(uint(c)%32)))) ^ -1
			u = s
			i = t << (uint(l3) % 32)
			j = r
			v = l2 - 2
		} else {
			u = p
			i = g
			j = f
			v = h
		}
		if l2 == 2 {
			k = i
			l = j
		} else {
			w = 8
			d = u - w
			x = i
			e = j - w
			y = v
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				z = 4
				A = *(*int32)(unsafe.Add(a, uint32(d+z)))
				B = -1
				*(*int32)(unsafe.Add(a, uint32(e+z))) = x | int32(uint32(A)>>(uint(c)%32)) ^ B
				C = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(e))) = int32(int64(A<<(uint(l3)%32))|int64(int32(uint32(C)>>(uint(c)%32)))) ^ B
				D = 8
				E = e - D
				F = C << (uint(l3) % 32)
				G = y - 2
				if G != 0 {
					d = d - D
					x = F
					e = E
					y = G
					continue
				}
				break
				break
			}
			k = F
			l = E + 8
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l-4))) = k ^ -1
	m.StepsLeft = b
	return int32(uint32(q) >> (uint(c) % 32))
}
func Fn22070(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, G, e, H, I, s, J, K, L, t, N, u, O, P, Q, v int32
	var w, R, b, S, T, U, x, y, f, V, W, X, Y, Z, aa, ab int32
	var n, j, ac, q, ad, g, ae, af, z, h, ag, ah, i, ai, aj, ak int32
	var al, am, an, o, ao, d, A, ap, aq, ar, as, B, C, D, E, F int32
	var at, k, r, p int32
	_ = I
	l = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	H = *(*int32)(unsafe.Add(a, _consts[166]))
	if H == 2 {
		goto g
	}
	I = 75676192
	s = 0
	J = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if J == s {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, _consts[166]))
	if L == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[166]))
	if N != 1 {
		u = s
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = *(*int32)(unsafe.Add(a, _consts[168]))
	if w != 0 {
		goto m
	}
	b = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < S {
		p = l
		goto d
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if l0 < T {
		p = l
		goto d
	}
	if uint32(l0) <= 65535 {
		goto o
	}
p:
	if l0&-1024 != 55296 {
		goto q
	}
	q = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(q) < uint32(ad) {
		d = q
		goto b
	}
	g = q
r:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(ae) <= uint32(g) {
		k = 0
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(af) <= uint32(g) {
		d = g
		goto b
	}
	z = g & 6
	if 3 <= uint32(z) {
		goto s
	}
	r = int32(uint32(z) >> 1)
i:
	p = r
d:
	m.G0 = e + 16
	m.StepsLeft = c
	return p
g:
	v = *(*int32)(unsafe.Add(a, _consts[167]))
	if v <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	goto c
t:
	if u == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	O = Fn22064(m, e+12)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = O
	m.StepsLeft = c - 1
	Fn22869(m, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[170])) = 14357
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, _consts[167])) = Q
	*(*int32)(unsafe.Add(a, _consts[166])) = 2
	goto c
j:
	m.StepsLeft = c - 1
	Fn22546(m, 28, 14842)
	a = m.M
	c = m.StepsLeft
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(K)
	goto k
h:
	goto t
l:
	t = 1
	*(*int32)(unsafe.Add(a, _consts[166])) = t
	u = t
	goto h
u:
	m.StepsLeft = c
	return 0
m:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	b = R
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(l0)>>8)))))
	y = 0
	if base.B2i32(x == y)|base.B2i32(int32(1)<<(uint(int32(uint32(l0)>>5)&7)%32)&x == y) != 0 {
		p = l
		goto d
	}
	goto p
a:
	r = k
	goto i
b:
	A = 0
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(d) <= uint32(ap) {
		k = A
		goto a
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if d == aq|1 {
		k = A
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(d) < uint32(B) {
		goto v
	}
	C = as + (d - B)
w:
	D = ar + C&65534
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	F = int32(uint32(E) >> 8)
	if E&128 == 0 {
		k = F
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(D-1))))
	k = at<<8 | F
	goto a
q:
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(l0) <= 65535 {
		goto x
	}
	if uint32(l0) <= 1114111 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = ab - 1
e:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(V+n<<1))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(j) < uint32(ac) {
		d = j
		goto b
	}
	if uint32(j) < 64512 {
		g = j
		goto r
	}
	r = int32(uint32(j)>>1) & 255 * 257
	goto i
x:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W+int32(uint32(l0)>>5)&134217726))))
	n = X + l0&63
	goto e
y:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if !(Y <= l0) {
		m.StepsLeft = c - 1
		aa = Fn22737(m, f, l0)
		a = m.M
		c = m.StepsLeft
		n = aa
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = Z - 2
	goto e
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	i = l0 + int32(uint32(g)>>3) - ah
	if uint32(i) <= 65535 {
		goto z
	}
	if uint32(i) <= 1114111 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = an - 1
f:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(ag+o<<1))))
	d = ao
	goto b
z:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+int32(uint32(i)>>5)&134217726))))
	o = aj + i&63
	goto f
A:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if !(ak <= i) {
		m.StepsLeft = c - 1
		am = Fn22737(m, h, i)
		a = m.M
		c = m.StepsLeft
		o = am
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = al - 2
	goto f
v:
	C = d
	goto w
}
func Fn22228(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, j, k, l, n, h, o, d, p, q, r, i, s, t, u int32
	var e, v, w, x, f, y, z, A, B, C int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25436116
	c = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if base.B2i32(c == l0+632)|base.B2i32(c == g) == g {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = 0
	m.StepsLeft = b - 1
	Fn23302(m, l0+480)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if h != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	if f != 0 {
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+620)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	m.StepsLeft = b - 1
	Fn21881(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = 0
	m.StepsLeft = b
	return l0
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn22268(m, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+592)) = 0
	goto f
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
	goto h
i:
	m.StepsLeft = b - 1
	s = Fn22256(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22450(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, h, i, b, j, c int32
	d = 1
	if uint32(l0) <= 55295 {
		goto c
	}
	if uint32(l0) <= 65535 {
		goto d
	}
	if 1114111 < uint32(l0) {
		b = 4876
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[172]))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[171]))))
	b = l0&31 + i<<2
a:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[171]))))
	if d<<(uint(j)%32)&28672 != 0 {
		goto e
	}
	if 22 < uint32(l0-9) {
		c = 0
		goto b
	}
	c = base.B2i32(uint32(l0-28) < 4294967282)
b:
	return c
c:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[171]))))
	b = l0&31 + f<<2
	goto a
d:
	if uint32(l0) < 56320 {
		goto f
	}
	e = 0
g:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[171]))))
	b = l0&31 + g<<2
	goto a
f:
	e = 640
	goto g
e:
	if base.B2i32(base.B2i32(l0 == 160)|base.B2i32(l0 == 8239) == 0)&base.B2i32(l0 != 8199) != 0 {
		c = d
		goto b
	}
	return 0
}
func Fn22458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, l, c, n, o, i, j, d, p, b int32
	e = -1
	if l1 == 0 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < k {
		b = e
		goto a
	}
	if 1114112 <= uint32(l0) {
		goto c
	}
	f = int32(uint32(l0) >> 4)
	g = f & 268435454
	if uint32(l0) <= 55295 {
		c = g + 25574960
		goto b
	}
	if uint32(l0) < 56320 {
		goto d
	}
	h = 0
e:
	if uint32(l0) <= 65535 {
		c = h + g + 25574960
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[37]))))
	c = f&126 + l<<1 + 25574960
b:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<3+l0&31<<1)+uint32(_consts[38]))))
	i = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[173])))
	j = i & 1023
	d = i & 4095
	if uint32(d) < 1024 {
		b = j
		goto a
	}
	if uint32(d) < 2048 {
		goto f
	}
	if uint32(d) < 3072 {
		goto g
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[174]))))
	b = p
a:
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return -1
d:
	h = 640
	goto e
f:
	return 0
g:
	return 1
}
func Fn22687(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, o, p, d, g, h, e, q, f, i, r, j, s, k int32
	var t int32
	var u, v int64
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c - 1
	b = Fn21879(m, 48)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
a:
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = 65534
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = p & 15
	if uint32(d) <= 8 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn21881(m, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = c
	return
e:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	u = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = u
	v = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+33)) = v
	h = d * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[178]))))
	f = q << 7
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(f)
	i = b + 26
	m.StepsLeft = c - 1
	r = Fn26283(m, i)
	a = m.M
	c = m.StepsLeft
	j = r + i
	s = d | 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(s)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(j+g))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	m.StepsLeft = c
	return
}
func Fn22745(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, f, g, h, i, j, d, k, l, n, o, p, q, r, s int32
	var t, u int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e <= 0 {
		goto c
	}
d:
	m.StepsLeft = c
	return
b:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + u
	m.StepsLeft = c
	return
c:
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if f != 218 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if g != 39 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	d = j - 67
	if d != 0 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if k != 109 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if l != 110 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if n != 68 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if o == 1 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 25668172
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	m.StepsLeft = c - 1
	Fn22764(m, l0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	goto d
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if p != 111 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if q != 67 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if r != 80 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if s != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25668180
	goto b
e:
	if d == 17 {
		goto g
	}
	goto a
f:
	m.StepsLeft = c
	return
}
func Fn22803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var h, f, g, i, w, j, k, l, n, o, p, q, b, c, r, x int32
	var s, y, t, z, u, A, e, B, C, D, E, v int32
	if l2 <= 0 {
	} else {
		h = l2 & 7
		if h == 0 {
			o = l0
			p = l1
			q = l2
		} else {
			f = l0
			g = l1
			i = h
			for {
				d--
				if d < 0 {
					d = base.StepsOut(m, d)
				}
				w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(w)
				j = g + 2
				k = 1
				l = f + k
				n = i - k
				if n != 0 {
					f = l
					g = j
					i = n
					continue
				}
				break
				break
			}
			o = l
			p = j
			q = l2 & -8
		}
		if uint32(l2) < 8 {
		} else {
			b = o
			c = p
			r = q + 8
			for {
				d--
				if d < 0 {
					d = base.StepsOut(m, d)
				}
				x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(x)
				s = 2
				y = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
				*(*uint16)(unsafe.Add(a, uint32(c+s))) = uint16(y)
				t = 4
				z = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
				*(*uint16)(unsafe.Add(a, uint32(c+t))) = uint16(z)
				u = 6
				A = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
				*(*uint16)(unsafe.Add(a, uint32(c+u))) = uint16(A)
				e = 8
				B = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
				*(*uint16)(unsafe.Add(a, uint32(c+e))) = uint16(B)
				C = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
				*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(C)
				D = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
				*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(D)
				E = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
				*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(E)
				v = r - e
				if e < v {
					b = b + e
					c = c + 16
					r = v
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = d
	return
}
func Fn22845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, h, f, g, j, n, o, i, k, d, p, q, r, s, t int32
	var u, v, c int32
	if 0 <= l1 {
		h = l1
		f = l1
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn26283(m, l0)
	b = m.M
	a = m.StepsLeft
	if 0 <= e {
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn26283(m, l0)
	b = m.M
	a = m.StepsLeft
	h = e
	f = l
b:
	if 3 < uint32(f-5) {
		goto c
	}
	g = l0
	j = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(uint32((n&223-65)&255) < 26) == 0 {
		goto g
	}
h:
	i = 1
	k = j - i
	if k != 0 {
		g = g + i
		j = k
		goto f
	}
	c = i
a:
	m.StepsLeft = a
	return c
c:
	d = 0
	if h != 4 {
		c = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 9 < uint32((p-48)&255) {
		c = d
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(l0)+1)))
	if base.B2i32(uint32((q&223-65)&255) < 26) == 0 {
		goto i
	}
j:
	s = int32(*(*int8)(unsafe.Add(b, uint32(l0)+2)))
	if base.B2i32(uint32((s&223-65)&255) < 26) == 0 {
		goto k
	}
l:
	u = int32(*(*int8)(unsafe.Add(b, uint32(l0)+3)))
	if base.B2i32(uint32((u&223-65)&255) < 26) == 0 {
		goto m
	}
d:
	c = 1
	goto a
e:
	h = e
	f = e
	goto b
g:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if 9 < uint32((o-48)&255) {
		goto c
	}
	goto h
i:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if 9 < uint32((r-48)&255) {
		c = d
		goto a
	}
	goto j
k:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if 9 < uint32((t-48)&255) {
		c = d
		goto a
	}
	goto l
m:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	if 9 < uint32((v-48)&255) {
		c = d
		goto a
	}
	goto d
	goto d
}
func Fn22853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, p, e, f, q, j, g, k, l, r, s, t, u, v, c int32
	var w, x, n, y, z, A, B, C, o, D, h int32
	_ = B
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == p {
		goto e
	}
f:
	m.StepsLeft = b - 1
	c = Fn21879(m, 56)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(D+o<<2))) = c
	h = c
c:
	m.StepsLeft = b
	return h
e:
	if d == 8 {
		goto h
	}
	e = d << 1
i:
	if e <= 0 {
		h = i
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn21879(m, e<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto c
	}
	if d <= 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < j {
		goto j
	}
	g = j
k:
	if g < e {
		goto l
	}
	k = e
m:
	l = k << 2
	if l == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, r, l)
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if s != 0 {
		goto n
	}
o:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto f
h:
	e = 32
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	g = d
	goto k
l:
	k = g
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn21881(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto o
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(n)
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	m.StepsLeft = b - 1
	B = Fn21875(m, c, z, A, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22912(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, j, k, f, l, n, o, b, p, q, A, B, C, r, D, E int32
	var F, G, H, g, h, s, t, e, u, v, I, J, w, x, i, y int32
	var K, z int32
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 2
	f = base.I32_div_s(j, k)
	if j < k {
		i = d
		goto a
	}
	l = 3
	n = f & l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l) <= uint32(f-1) {
		goto b
	}
	s = d
	t = d
c:
	e = o + t<<3
	u = s
	v = n
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	w = I + u - J
	x = v - 1
	if x != 0 {
		e = e + 8
		u = w
		v = x
		goto d
	}
	i = w
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		goto e
	}
	z = 0
f:
	m.StepsLeft = c
	return z + i
b:
	b = o
	p = d
	q = d
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+28)))
	B = *(*int32)(unsafe.Add(a, uint32(b+20)))
	C = *(*int32)(unsafe.Add(a, uint32(b+12)))
	r = 4
	D = *(*int32)(unsafe.Add(a, uint32(b+r)))
	E = *(*int32)(unsafe.Add(a, uint32(b+24)))
	F = *(*int32)(unsafe.Add(a, uint32(b+16)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = A + (B + (C + (D + p))) - (E + (F + (G + H)))
	h = q + r
	if f&1073741820 != h {
		b = b + 32
		p = g
		q = h
		goto g
	}
	if n == 0 {
		i = g
		goto a
	}
	s = g
	t = h
	goto c
e:
	K = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = K
	goto f
}
func Fn23051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, e, f, o, p, q, r, g, h, i, s, t, u, v int32
	var j, k, l, w, x, y int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c&16 == 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	if l1 == 0 {
		goto g
	}
	if l2 < 0 {
		goto h
	}
	if c&4 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = v - 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k - l
	if k != l {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn21881(m, w-4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	goto f
g:
	if c&4 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = n - 4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e - f
	if e != f {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn21881(m, o-4)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(q)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	if c&4 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = r - 4
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h - i
	if h != i {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn21881(m, s-4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
}
func Fn23318(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, Y, j, Z, b, u, aa, k, v, h, e, ab, l, w, ac, x int32
	var y, ad, ae, z, n, c, f, af, o, A, ag, B, C, ah, ai, D int32
	var p, E, d, F, g, aj, G, H, ak, I, i, J, K, q, L, N int32
	var O, P, r, Q, R, S, T, U, V, W, s int32
	var X int64
	t = 0
	Y = m.G0
	j = Y - 16
	m.G0 = j
	Z = *(*int32)(unsafe.Add(a, uint32(l5)))
	if t < Z {
		s = t
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	u = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = 0
	if l3|base.B2i32(l4 == k) != 0 {
		goto f
	}
	v = k
g:
	if v == 0 {
		goto h
	}
i:
	if base.B2i32(l1 <= l2)&base.B2i32(0 <= l1) == 0 {
		goto j
	}
	if u < 0 {
		goto k
	}
	h = u >> 5
l:
	X = base.I64_extend_i32_s(h)
	if l1 < X {
		goto m
	}
	c = h
n:
	if l2 < X {
		goto o
	}
	E = h
p:
	d = E - c
	F = 0
	if base.B2i32(l3 == F)|base.B2i32(l4 <= F) != 0 {
		goto q
	}
	if d < l4 {
		goto r
	}
	g = l4
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if G&2 != 0 {
		goto t
	}
	H = aj
u:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = base.I32_extend16_s(G)
	if I < 0 {
		goto v
	}
	i = I >> 5
w:
	if c < i {
		goto x
	}
	J = i
y:
	K = 0
	if K <= c {
		goto z
	}
	q = K
A:
	L = H + q<<1
	if l3 == L {
		goto a
	}
	N = i - q
	if g < N {
		goto B
	}
	O = N
C:
	P = 0
	if P <= g {
		goto D
	}
	r = P
E:
	if r <= 0 {
		goto a
	}
	Q = r << 1
	if Q == 0 {
		goto a
	}
	base.MemoryCopy(m, l3, L, Q)
a:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	R = g + c
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	S = 0
	if base.B2i32(l5 == S)|base.B2i32(d < S) != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < T {
		goto b
	}
	if d < l4 {
		goto G
	}
	if l4 == d {
		goto H
	}
	V = 15
I:
	W = V
J:
	*(*int32)(unsafe.Add(a, uint32(l5))) = W
b:
	s = d
c:
	m.G0 = j + 16
	return s
f:
	v = base.B2i32(k <= l4)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	s = 0
	goto c
k:
	h = aa
	goto l
m:
	e = base.I32_wrap_i64(l1)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if l < 0 {
		goto K
	}
	w = l >> 5
L:
	if uint32(e) < uint32(w) {
		goto M
	}
	z = 0
N:
	n = z
d:
	c = n
	goto n
K:
	w = ab
	goto L
M:
	if e <= 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l&2 != 0 {
		goto P
	}
	x = ac
Q:
	y = e<<1 + x
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if ad&-1024 != 56320 {
		goto R
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	z = e - base.B2i32(ae&64512 == 55296)
	goto N
O:
	n = e
	goto d
P:
	x = b + 6
	goto Q
R:
	n = e
	goto d
o:
	f = base.I32_wrap_i64(l2)
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if o < 0 {
		goto S
	}
	A = o >> 5
T:
	if uint32(f) < uint32(A) {
		goto U
	}
	D = 0
V:
	p = D
e:
	E = p
	goto p
S:
	A = af
	goto T
U:
	if f <= 0 {
		goto W
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o&2 != 0 {
		goto X
	}
	B = ag
Y:
	C = f<<1 + B
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if ah&-1024 != 56320 {
		goto Z
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	D = f - base.B2i32(ai&64512 == 55296)
	goto V
W:
	p = f
	goto e
X:
	B = b + 6
	goto Y
Z:
	p = f
	goto e
q:
	R = c
	goto F
r:
	g = d
	goto s
t:
	H = b + 6
	goto u
v:
	i = ak
	goto w
x:
	J = c
	goto y
z:
	q = J
	goto A
B:
	O = g
	goto C
D:
	r = O
	goto E
G:
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+d<<1))) = uint16(U)
	if T == -124 {
		W = U
		goto J
	}
	goto b
H:
	V = -124
	goto I
}
func Fn23406(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, J, r, g, s, e, t, u, K, i, v, j, w, x, y, L int32
	var k, z, A, N, l, B, n, C, D, E, O, o, f, p, F, P int32
	var Q, R, S, T, d, U, V, W, h, G, X, Y, Z, aa, ab, c int32
	var H, I int32
	q = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if r <= q {
		goto d
	}
	g = l0 + 8
	s = r
	e = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(t)+28))
	i = u * 12
	v = u
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = v + 1
	if K <= j {
		k = 0
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	x = 12
	y = i + x
	L = *(*int32)(unsafe.Add(a, uint32(w+i+x)))
	if L < 0 {
		i = y
		v = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	k = y + w
g:
	if k == 0 {
		goto h
	}
	f = k
i:
	if l1 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if P == 0 {
		goto j
	}
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if R == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if S != 1 {
		c = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if T != 0 {
		c = e
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn22793(m, U, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = 1
	G = W - h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	if G != 0 {
		c = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X - 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Y == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	c = h
a:
	H = s - 1
	if H != 0 {
		s = H
		e = c
		goto e
	}
	I = c
m:
	m.StepsLeft = b
	return base.I32_extend8_s(I)
d:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(z)+28))
	l = A * 12
	B = A
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = B + 1
	if N <= n {
		o = 0
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(z)))
	D = 12
	E = l + D
	O = *(*int32)(unsafe.Add(a, uint32(C+l+D)))
	if O < 0 {
		l = E
		B = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	o = E + C
o:
	if o == 0 {
		I = e
		goto m
	}
	f = o
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p == Q {
		c = e
		goto a
	}
	goto k
c:
	m.StepsLeft = b
	return 0
l:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	c = h
	goto a
}
func Fn23474(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, c, o, p, q, r, g, s, t, u, v, w, e int32
	var x, y, z, h int32
	var i, j, f float64
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k <= d {
		goto d
	}
	h = d
e:
	m.StepsLeft = b
	return h
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		e = d
		goto a
	}
	i = float64(1.838821689216e+17)
	if base.F64_gt(l1, i) != 0 {
		goto g
	}
	j = float64(-1.84303902528e+17)
	if base.F64_lt(l1, j) != 0 {
		goto h
	}
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807)) == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = d
a:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		h = e
		goto e
	}
c:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
b:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	g = 0
	base.MemoryFill(m, c+8, g, int32(216))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < s {
		e = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+108))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	e = v
	goto a
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if q != 0 {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = d
	goto a
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if r != 0 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = d
	goto a
}
func Fn23575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, v, k, w, e, x, y, z, g, h, l, A int32
	var i, n, o, B, d, f, j, C, p, D, q, E int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+224))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		m.StepsLeft = b
		return
	}
	k = 12
	w = m.G0
	e = w - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	m.StepsLeft = b - 1
	x = Fn22163(m, l1, 0-u, e+k)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		z = Fn23935(m, y, 1461, e+8)
		a = m.M
		b = m.StepsLeft
		g = *(*int32)(unsafe.Add(a, uint32(e)+8))
		h = 365
		l = base.I32_div_s(g, h)
		A = base.I32_div_s(g, int32(-1460))
		*(*int32)(unsafe.Add(a, uint32(c+k))) = l + z<<2 + A
		if g == 1460 {
			i = h
		} else {
			i = g - l*h
		}
		n = 30
		o = base.I32_div_s(base.I32_extend16_s(i), n)
		*(*int32)(unsafe.Add(a, uint32(c+8))) = base.I32_extend16_s(o)
		*(*int32)(unsafe.Add(a, uint32(c+4))) = base.I32_extend16_s(i - o*n + 1)
	}
	m.G0 = e + 16
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B <= 0 {
		d = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = d
		f = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = d
		*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(d)
		*(*int64)(unsafe.Add(a, uint32(l0)+132)) = 4294967297
		j = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
		C = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(C)
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = j
		*(*uint8)(unsafe.Add(a, uint32(l0)+127)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = d
		p = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
		D = base.B2i32(0 < f)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
		if 0 < f {
			q = f
		} else {
			q = d - f
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p + j*30
		E = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+109)) = uint16(E)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 1
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn23809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, g, s, t, u, v, w, x, y, z, A, j, B, C, D int32
	var E, F, G, H, I, k, c, e, h, J, l, n, K, L, N, O int32
	var f, i, o, P, p, q, Q, R, S, T, U, V int32
	_, _, _ = C, S, U
	r = m.G0
	d = r - 144
	m.G0 = d
	m.StepsLeft = b - 1
	g = Fn23010(m, d+72, l1, -1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179])))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	w = Fn22783(m, v, g)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	U = Fn23018(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.G0 = d + 144
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[179])))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	j = Fn21879(m, 64)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn22788(m, A, j, 1, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+140, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = H
	k = 8
	c = d + k
	e = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	h = *(*int32)(unsafe.Add(a, uint32(d+136)))
	if h == 0 {
		goto i
	}
	l = -1
	n = base.B2i32(e == l)
	if n&0|base.B2i32(e < l) != 0 {
		goto b
	}
	if n|0 != 0 {
		goto j
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h+e<<1))))
	if K != 0 {
		goto b
	}
	f = e
	i = 8
c:
	if f <= 1023 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	o = i | -32
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
d:
	P = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if p&1 != 0 {
		goto m
	}
	q = p & 30
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(q)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn23785(m, Q, c, g, 1, l0+8, l4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	C = Fn23012(m, j, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(J)
	goto d
j:
	if e != -1 {
		f = e
		i = 8
		goto c
	}
	m.StepsLeft = b - 1
	N = Fn23267(m, h)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = N
	i = O
	goto c
b:
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
k:
	o = i&31 | f<<5
	goto l
m:
	q = 2
	goto n
}
func Fn23817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, v, k, w, d, x, y, z, g, h, l, A int32
	var i, n, o, B, e, f, j, C, p, D, q, E int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+224))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		m.StepsLeft = b
		return
	}
	k = 12
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	m.StepsLeft = b - 1
	x = Fn22163(m, l1, 0-u, d+k)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(d)+12))
		m.StepsLeft = b - 1
		z = Fn23935(m, y, 1461, d+8)
		a = m.M
		b = m.StepsLeft
		g = *(*int32)(unsafe.Add(a, uint32(d)+8))
		h = 365
		l = base.I32_div_s(g, h)
		A = base.I32_div_s(g, int32(-1460))
		*(*int32)(unsafe.Add(a, uint32(c+k))) = l + z<<2 + A
		if g == 1460 {
			i = h
		} else {
			i = g - l*h
		}
		n = 30
		o = base.I32_div_s(base.I32_extend16_s(i), n)
		*(*int32)(unsafe.Add(a, uint32(c+8))) = base.I32_extend16_s(o)
		*(*int32)(unsafe.Add(a, uint32(c+4))) = base.I32_extend16_s(i - o*n + 1)
	}
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B <= 0 {
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+204)) = e
		f = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = e
		*(*uint8)(unsafe.Add(a, uint32(l0)+104)) = uint8(e)
		*(*int64)(unsafe.Add(a, uint32(l0)+132)) = 4294967297
		j = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
		C = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(C)
		*(*int32)(unsafe.Add(a, uint32(l0)+220)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = j
		*(*uint8)(unsafe.Add(a, uint32(l0)+127)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = e
		p = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
		D = base.B2i32(0 < f)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
		if 0 < f {
			q = f
		} else {
			q = f + 5500
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p + j*30
		E = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+109)) = uint16(E)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 1
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn23890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, h, q, d, r, i, j, f, g, k, l, s, t, u, v int32
	var n, o, e, w int32
	p = *(*int32)(unsafe.Add(a, uint32(l5)))
	if p <= 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if c != h {
		goto f
	}
	if c <= 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn21879(m, c<<5)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if c < j {
		goto g
	}
	f = j
h:
	g = c << 1
	if f < g {
		goto i
	}
	k = g
j:
	l = k << 4
	if l != 0 {
		goto k
	}
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	if s != 0 {
		goto m
	}
c:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+148)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	n = v
	o = d
n:
	e = o + n<<4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = w + 1
	goto e
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	n = h
	o = q
	goto n
b:
	m.StepsLeft = b
	return
g:
	f = c
	goto h
i:
	k = f
	goto j
k:
	base.MemoryCopy(m, d, i, l)
	goto l
m:
	m.StepsLeft = b - 1
	Fn21881(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, c, d, f, o, p, g, q, r, s, h, i, t, u, v int32
	var w, x, y, z, j, A, k, B, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n <= 0 {
		goto b
	}
	l = 0
c:
	m.StepsLeft = b
	return l
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if e < c {
		goto d
	}
	d = 19
e:
	f = l0 + 128
	o = *(*int32)(unsafe.Add(a, uint32(f+d<<2)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if o < p {
		goto f
	}
	g = d
g:
	switch g - 2 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16:
		goto h
	case 15:
		goto i
	case 17:
		goto j
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q <= 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch r {
	case 0:
		goto k
	case 1:
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b
	return 0
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = B
	goto c
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+176))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, u, v, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto m
	}
	j = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A <= j {
		goto n
	}
	k = j
o:
	m.StepsLeft = b
	return k
j:
	if 0 < e {
		goto l
	}
	m.StepsLeft = b
	return 1970
d:
	d = 1
	goto e
f:
	g = 17
	goto g
a:
	if c <= 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b
	return t
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 0
	if h < c {
		goto q
	}
	i = h
r:
	m.StepsLeft = b
	return i
q:
	i = 1 - s
	goto r
p:
	m.StepsLeft = b
	return 1970
m:
	m.StepsLeft = b
	return 0
n:
	k = y
	goto o
}
func Fn23931(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, e, k, y, z, A, d, c, B, C, D, o, f, E, F int32
	var G, H, I, J, K, L, N, p, g, O, P, Q, R, S, T, U int32
	var V, W, X, Y int32
	var q, Z, aa, r, ab, ac, ad, s, ae int64
	var i, t, u, l, j, v, w, n, af float64
	_, _, _, _ = E, J, O, X
	h = 0
	x = m.G0
	e = x - 864
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+860)) = h
	m.StepsLeft = b - 1
	k = Fn21985(m, e+4, 8397464, h, h, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn25375(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e + 860
	m.StepsLeft = b - 1
	c = Fn23433(m, e+208, z, k, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+644)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = 1582
	q = -4420782155791597568
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 2299161
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = 57565348
	D = m.G0
	o = 16
	f = D - o
	m.G0 = f
	m.StepsLeft = b - 1
	E = Fn26075(m, f)
	a = m.M
	b = m.StepsLeft
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + o
	r = 1000
	ab = base.I64_div_s(aa, r)
	i = base.F64_convert_i64_s(Z*r + ab)
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F <= 0 {
		goto h
	}
f:
	m.StepsLeft = b - 1
	J = Fn21981(m, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+860))
	if L <= 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	X = Fn23435(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = e + 864
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto f
h:
	t = float64(1.838821689216e+17)
	if base.F64_gt(i, t) != 0 {
		goto k
	}
	u = float64(-1.84303902528e+17)
	if base.F64_lt(i, u) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	I = Fn22159(m, i)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		l = i
		goto d
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto f
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if G != 0 {
		l = t
		goto d
	}
	goto c
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if H != 0 {
		l = u
		goto d
	}
	goto c
i:
	N = m.G0
	p = 16
	g = N - p
	m.G0 = g
	m.StepsLeft = b - 1
	O = Fn26075(m, g)
	a = m.M
	b = m.StepsLeft
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + p
	s = 1000
	ae = base.I64_div_s(ad, s)
	j = base.F64_convert_i64_s(ac*s + ae)
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P <= 0 {
		goto m
	}
g:
	m.StepsLeft = b - 1
	Fn23467(m, c, 1, -80, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn23447(m, c, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[180])) = af
	m.StepsLeft = b - 1
	V = Fn23451(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = V
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto g
m:
	v = float64(1.838821689216e+17)
	if base.F64_gt(j, v) != 0 {
		goto n
	}
	w = float64(-1.84303902528e+17)
	if base.F64_lt(j, w) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	S = Fn22159(m, j)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		n = j
		goto e
	}
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto g
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if Q != 0 {
		n = v
		goto e
	}
	goto b
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if R != 0 {
		n = w
		goto e
	}
	goto b
	goto b
}
func Fn24114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, j, d, g, k, l, h, i, n, u, o, e, p, v int32
	var q, r, w, s, x, y, z, A int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l1 < f {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+600))
	d = f
	g = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto e
	}
	h = 0
f:
	i = j + 16 + h<<4
	n = h
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(i)))
	o = 1
	e = n + o
	switch u - o {
	case 0:
		goto b
	default:
		i = i + 16
		n = e
		goto g
	case 4:
		goto h
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	if l2 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	z = *(*int32)(unsafe.Add(b, uint32(y)+4))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32))(m, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	p = c + 12
	m.StepsLeft = a - 1
	Fn24109(m, l0, e, l2, p)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+660))
	if q == 0 {
		goto j
	}
	s = q
k:
	m.StepsLeft = a - 1
	Fn22789(m, s, e, 1, c+12)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
e:
	k = *(*int32)(unsafe.Add(b, uint32(j+d<<4)+12))
	if d < k {
		goto l
	}
	l = d
m:
	h = l
	goto f
l:
	l = k
	goto m
h:
	if e-1 < -1 {
		goto b
	}
	if l1 != g {
		d = e
		g = g + 1
		goto d
	}
	goto i
a:
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	r = Fn22773(m, 15182, 14309, 0, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+660)) = r
	s = r
	goto k
}
func Fn24211(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, t, d, u, v, f, c, g, h, i, j, k, l, n int32
	var w int32
	var e, o, p int64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 1 {
		goto a
	}
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(d)
	if l1 == -2147483648 {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	f = l1
f:
	c = f
	g = 0
	h = 64
	o = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 10
	j = base.I32_div_u_s(c, i)
	p = base.I64_extend_i32_u(c-j*i)<<60 | int64(uint64(o)>>4)
	k = h - 4
	l = g + 1
	if 9 < uint32(c) {
		c = j
		g = l
		h = k
		o = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = int64(uint64(p) >> (uint(base.I64_extend_i32_u(k)) % 64))
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	m.StepsLeft = b - 1
	Fn24185(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto i
	}
e:
	m.StepsLeft = b
	return
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn21881(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(t)
		goto b
	}
i:
	m.StepsLeft = b
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 142929835592
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(u)
	n = 10
	goto h
d:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(v)
	f = 0 - l1
	goto f
}
func Fn24222(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, g, h, e, b, c, i int32
	_ = g
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	m.StepsLeft = d - 1
	g = Fn23590(m, l0+12)
	a = m.M
	d = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+720)) = uint8(e)
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+652)) = uint16(b)
	c = 25677624
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+588)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+524)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+460)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+440)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+376)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+304)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+176)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	m.StepsLeft = d - 1
	Fn24223(m, l0)
	a = m.M
	d = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = d
		return
	}
a:
	m.StepsLeft = d
	return
}
func Fn24268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, i, d, j, y, k, l, n, z, f, A, e, B, o, C int32
	var D, E, F, p, G, H, q, r, g, s, t, I, u, J, K, h int32
	var v, L, N, O, P, Q, w int32
	var R int64
	_ = P
	x = m.G0
	c = x - 160
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto d
	}
	w = i
e:
	m.G0 = c + 160
	m.StepsLeft = b
	return w
d:
	d = c + 12
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto f
	}
	k = -1
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if l < 0 {
		f = k
		goto b
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if n < 0 {
		f = k
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[182])))
	f = z + n
b:
	A = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[183])))
	e = A
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	B = Fn26283(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
i:
	R = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	o = c + 20
	m.StepsLeft = b - 1
	Fn24269(m, o, c, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24270(m, c+52, o, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	m.StepsLeft = b - 1
	Fn24271(m, l1+4, c+56)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = c + 104
	m.StepsLeft = b - 1
	Fn21866(m, l1+52, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21831(m, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 0 < q {
		goto j
	}
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if L != 0 {
		goto l
	}
c:
	m.StepsLeft = b - 1
	P = Fn21966(m, c+32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = l1
	goto e
f:
	y = *(*int32)(unsafe.Add(a, uint32(j+52)))
	e = y
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	r = 0
	g = r
	s = q
	t = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = *(*int32)(unsafe.Add(a, uint32(I+g)))
	if u != 0 {
		goto n
	}
	h = s
o:
	v = t + 1
	if v < h {
		g = g + 4
		s = h
		t = v
		goto m
	}
	goto k
n:
	m.StepsLeft = b - 1
	Fn23071(m, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = K
	goto o
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn21881(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24403(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, c, k, f, e, l, g, n, h, o, p, q, r, i, s int32
	var t, u, v, w, x, y, z int32
	j = m.G0
	d = j - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	c = Fn21879(m, 88)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 0 {
		goto f
	}
c:
	m.StepsLeft = b - 1
	Fn23071(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	e = c + 60
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	m.StepsLeft = b - 1
	Fn24542(m, c, l1, d+12)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	m.StepsLeft = b - 1
	Fn24543(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o != 1 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if p != 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if int32(uint32(r)>>7) != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn23071(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn21881(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn21881(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, f, r, ad, ae, af, s, ag, ah, t, c, ai, aj, ak, al, u int32
	var g, am, an, v, ao, ap, h, aq, e, ar, i, w, x, as, y, z int32
	var A, B, j, C, D, at, E, au, F, G, H, av, k, I, J, aw int32
	var K, ax, L, N, O, P, ay, Q, az, R, S, T, aA, l, n, U int32
	var aB, o, aC, V, W, X, aD, p, Y, Z, aE, d, aa, aF, aG, q int32
	var aH, aI, ab, aJ, aK int32
	_, _ = aF, aH
	ac = m.G0
	f = ac - 128
	m.G0 = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32, int32, int32))(m, r, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = l2 + 96
	m.StepsLeft = b - 1
	Fn24487(m, s, l1, l3)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if ah == 0 {
		goto e
	}
f:
	m.G0 = f + 128
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = f - -64
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, t, -8, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto g
	}
	ab = 8
h:
	m.StepsLeft = b - 1
	aJ = Fn24208(m, l1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = l0 + 4
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	m.StepsLeft = b - 1
	g = Fn24178(m, f, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn24487(m, s, g, l3)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = 5
	if u == 0 {
		q = v
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		q = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn24902(m, c, u, g)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	h = 5
	aq = m.G0
	e = aq - 32
	m.G0 = e
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if i < 0 {
		goto i
	}
	w = i >> (uint(h) % 32)
j:
	switch w - 1 {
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
	}
c:
	d = -1
b:
	m.G0 = e + 32
	if d < 0 {
		goto p
	}
	aa = d
q:
	m.StepsLeft = b - 1
	aF = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = aa
d:
	m.StepsLeft = b - 1
	aH = Fn24176(m, g)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ab = q
	goto h
o:
	p = 0
	Y = 5
	Z = 57606840
	m.StepsLeft = b - 1
	aE = Fn23032(m, c, p, Y, Z, p, Y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Z
	if aE == p {
		d = h
		goto b
	}
	goto c
n:
	l = 4
	n = 0
	U = 57606820
	m.StepsLeft = b - 1
	aB = Fn23032(m, c, n, l, U, n, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = U
	if aB == n {
		d = l
		goto b
	}
	o = 0
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if V < o {
		goto r
	}
	W = V >> 5
s:
	X = 57606830
	m.StepsLeft = b - 1
	aD = Fn23032(m, c, o, W, X, 0, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = X
	if aD != 0 {
		goto c
	}
	d = o
	goto b
m:
	k = 0
	I = 3
	J = 57606796
	m.StepsLeft = b - 1
	aw = Fn23032(m, c, k, I, J, k, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	if aw == k {
		goto t
	}
	K = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if L < K {
		goto u
	}
	N = L >> 5
v:
	O = 57606804
	P = 0
	m.StepsLeft = b - 1
	ay = Fn23032(m, c, K, N, O, P, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	if ay == P {
		goto w
	}
	Q = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if R < Q {
		goto x
	}
	S = R >> 5
y:
	T = 57606812
	m.StepsLeft = b - 1
	aA = Fn23032(m, c, Q, S, T, 0, 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	if aA != 0 {
		goto c
	}
	d = 3
	goto b
l:
	j = 0
	C = 2
	D = 57606784
	m.StepsLeft = b - 1
	at = Fn23032(m, c, j, C, D, j, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	if at == j {
		goto z
	}
	E = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if F < E {
		goto A
	}
	G = F >> 5
B:
	H = 57606790
	m.StepsLeft = b - 1
	av = Fn23032(m, c, E, G, H, 0, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if av != 0 {
		goto c
	}
	d = 7
	goto b
k:
	x = 6
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i&2 != 0 {
		goto C
	}
	y = as
D:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if z == 49 {
		goto E
	}
	A = -1
F:
	if z == 48 {
		goto G
	}
	B = A
H:
	d = B
	goto b
i:
	w = ar
	goto j
C:
	y = c + x
	goto D
E:
	A = 7
	goto F
G:
	B = x
	goto H
z:
	d = 6
	goto b
A:
	G = au
	goto B
t:
	d = 1
	goto b
u:
	N = ax
	goto v
w:
	d = 2
	goto b
x:
	S = az
	goto y
r:
	W = aC
	goto s
p:
	aa = h
	goto q
}
func Fn24613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, e, c, A, i, B, f, n, o, C, D, E, j, F int32
	var g, p, q, G, r, H, s, t, I, u, k, J, l, v, K, w int32
	var L, N, x, O, h, P, Q, R, S int32
	_, _ = P, R
	y = m.G0
	d = y - 144
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	e = d + 76
	c = d + 12
	A = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25677624
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn23267(m, i)
	a = m.M
	b = m.StepsLeft
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if f <= 1023 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	o = n | -32
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 1
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = D
	E = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	j = *(*int32)(unsafe.Add(a, uint32(d+140)))
	if j == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn23267(m, j)
	a = m.M
	b = m.StepsLeft
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if g <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	q = p | -32
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 1
j:
	G = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if r&1 != 0 {
		goto k
	}
	s = 0
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if t&1 != 0 {
		h = s
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = base.I32_extend16_s(r)
	if u < 0 {
		goto l
	}
	k = u >> 5
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = base.I32_extend16_s(t)
	if l < 0 {
		goto n
	}
	v = l >> 5
o:
	if k != v {
		h = s
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l&2 != 0 {
		goto p
	}
	w = K
q:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if N&2 != 0 {
		goto r
	}
	x = L
s:
	m.StepsLeft = b - 1
	O = Fn26270(m, x, w, k<<1)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(base.B2i32(O == 0) != 0)
a:
	m.StepsLeft = b - 1
	P = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	R = Fn23018(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.G0 = d + 144
	m.StepsLeft = b
	return h
c:
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(B)
	goto f
d:
	o = n&31 | f<<5
	goto e
g:
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
	goto j
h:
	q = p&31 | g<<5
	goto i
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = H & 1
	goto a
l:
	k = I
	goto m
n:
	v = J
	goto o
p:
	w = d + 18
	goto q
r:
	x = d + 82
	goto s
b:
	m.StepsLeft = b
	return 0
}
func Fn24710(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, t, u, d, v, w, x, e, y, z, A, f, B, C, D int32
	var k, l, g, n, o, E, h, F, G, H, I, i, p, J, q, K int32
	var r int32
	var j int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if k != 0 {
		goto j
	}
k:
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+140)) = uint16(r)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = j
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(r)
	m.StepsLeft = b
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if 0 < l {
		goto l
	}
	q = k
m:
	m.StepsLeft = b - 1
	Fn21881(m, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
l:
	g = 0
	n = l
	o = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	h = *(*int32)(unsafe.Add(a, uint32(E+g)))
	if h != 0 {
		goto o
	}
	i = n
p:
	p = o + 1
	if p < base.I32_extend16_s(i) {
		g = g + 4
		n = i
		o = p
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	q = J
	goto m
o:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+140)))
	i = I
	goto p
}
func Fn24765(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, e, f, o, p, q, r, g, s, t, u, h, v, w, d int32
	var x, y, z, A, i, j, B, k, l, C, D, E, F, G, H, I int32
	var J, K, L int32
	_, _, _, _, _, _ = s, v, z, C, I, K
	n = m.G0
	c = n - 80
	m.G0 = c
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if e&1 != 0 {
		goto c
	}
	f = e & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(f)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(q)
	g = c + 12
	m.StepsLeft = b - 1
	s = Fn22999(m, l1, g, 0, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25677624
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+272))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	i = c + 12
	j = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if k < j {
		goto f
	}
	l = k >> 5
g:
	m.StepsLeft = b - 1
	C = Fn23056(m, l1, i, j, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+52))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(G)
	m.StepsLeft = b - 1
	I = Fn22999(m, l1, c+78, 0, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn23018(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return
c:
	f = 2
	goto d
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	v = Fn23000(m, g, h+4, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	l = B
	goto g
}
func Fn24823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, b, j, k, d, l, n, o, p, f, q, r, s, g, t int32
	var u, e, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	m.StepsLeft = c - 1
	b = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if b < 0 {
		m.StepsLeft = c
		return 192
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(b) <= 55295 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		o = int32(*(*uint16)(unsafe.Add(a, uint32(n+int32(uint32(b)>>4)&268435454))))
		e = b&31 + o<<2
	} else {
		if uint32(b) <= 65535 {
			p = *(*int32)(unsafe.Add(a, uint32(d)))
			if uint32(b) < 56320 {
				f = 640
			} else {
				f = 0
			}
			q = int32(*(*uint16)(unsafe.Add(a, uint32(p+f+int32(uint32(b)>>4)&268435454))))
			e = b&31 + q<<2
		} else {
			if 1114111 < uint32(b) {
				e = 128
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(d)+32))
				if r <= b {
					s = *(*int32)(unsafe.Add(a, uint32(d)+36))
					e = s
				} else {
					g = *(*int32)(unsafe.Add(a, uint32(d)))
					t = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(b)>>10)&4194302)+uint32(_consts[184]))))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(g+int32(uint32(b)>>4)&126+t<<1))))
					e = b&31 + u<<2
				}
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l+e<<2)))
	m.StepsLeft = c
	return v
}
func Fn24905(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, T, k, U, u, g, h, v, V, l, i, n, w, x, y, d int32
	var W, z, X, o, p, A, B, q, C, r, D, E, F, G, H, e int32
	var I, c, J, K, Y, L, Z, N, s, aa, t, O, P, ab, Q, ac int32
	var ad, R, ae, S, j int32
	f = 0
	T = m.G0
	k = T - 16
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if u < f {
		goto e
	}
	g = u >> 5
f:
	h = 5
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if v&1 != 0 {
		e = 255
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = base.I32_extend16_s(v)
	if l < 0 {
		goto g
	}
	i = l >> 5
h:
	if f < i {
		goto i
	}
	n = i
j:
	w = i - n
	if g < w {
		goto k
	}
	x = w
l:
	y = 0
	if y <= g {
		goto m
	}
	d = y
n:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = 57596786
	X = base.B2i32(d < h)
	o = base.B2i32(h < d) - X
	if d < h {
		goto o
	}
	p = h
p:
	if p <= 0 {
		e = o
		goto a
	}
	if l&2 != 0 {
		goto q
	}
	A = W
r:
	B = n<<1 + A
	if B == z {
		e = o
		goto a
	}
	q = B
	C = p + 1
	r = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if D == E {
		goto t
	}
	e = int32(uint32(D-E)>>15) | 1
a:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 57596786
	if base.I32_extend8_s(e) == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 0 {
		j = f
		goto b
	}
	c = I
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if J&1 != 0 {
		goto v
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if L&1 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = base.I32_extend16_s(J)
	if N < 0 {
		goto w
	}
	s = N >> 5
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = base.I32_extend16_s(L)
	if t < 0 {
		goto y
	}
	O = t >> 5
z:
	if s != O {
		goto c
	}
	P = c + 4
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&2 != 0 {
		goto A
	}
	Q = ab
B:
	ac = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if ad&2 != 0 {
		goto C
	}
	R = ac
D:
	m.StepsLeft = b - 1
	ae = Fn26270(m, R, Q, s<<1)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto d
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if S != 0 {
		c = S
		goto u
	}
	j = 0
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return j
e:
	g = U
	goto f
g:
	i = V
	goto h
i:
	n = f
	goto j
k:
	x = g
	goto l
m:
	d = x
	goto n
o:
	p = d
	goto p
q:
	A = l1 + 6
	goto r
t:
	F = 2
	G = 1
	H = C - G
	if G < H {
		q = q + F
		C = H
		r = r + F
		goto s
	}
	e = o
	goto a
d:
	j = 1
	goto b
v:
	K = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if Y&K != 0 {
		j = K
		goto b
	}
	goto c
w:
	s = Z
	goto x
y:
	O = aa
	goto z
A:
	Q = l1 + 6
	goto B
C:
	R = c + 10
	goto D
}
func Fn25056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var D, s, t, f, k, u, b, d, v, g, l, w, x, n, o, y int32
	var z, A, p, q, B, C, h, e, E, i, r, j int32
	_ = E
	D = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	s = 1
	t = D - s
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	k = *(*int32)(unsafe.Add(c, uint32(f)+8))
	if t <= k+s {
		j = k
		goto a
	}
	u = 4
	b = k
	d = t
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 2
	g = base.I32_div_s(b+d, v)
	l = g << (uint(v) % 32)
	w = *(*int32)(unsafe.Add(c, uint32(f+l)))
	if w&128 == 0 {
		h = g
		e = w
		goto b
	}
	x = g + 1
	if x == d {
		goto c
	}
	n = l + (f + u)
	o = x
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(c, uint32(n)))
	if y&128 != 0 {
		goto f
	}
	h = o
	e = y
b:
	E = base.B2i32(uint32(l1) < uint32(e&-256))
	if uint32(l1) < uint32(e&-256) {
		goto g
	}
	i = h
h:
	if uint32(l1) < uint32(e&-256) {
		goto i
	}
	r = d
j:
	if i+1 < r {
		b = i
		d = r
		goto d
	}
	j = i
a:
	m.StepsLeft = a
	return j
c:
	A = g - 1
	if A == b {
		j = b
		goto a
	}
	p = l + (f - u)
	q = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(c, uint32(p)))
	if B&128 == 0 {
		h = q
		e = B
		goto b
	}
	C = q - 1
	if C != b {
		p = p - 4
		q = C
		goto k
	}
	j = b
	goto a
f:
	z = o + 1
	if z != d {
		n = n + 4
		o = z
		goto e
	}
	goto c
g:
	i = b
	goto h
i:
	r = h
	goto j
}
func Fn25085(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, c, s, g, t, e, h, i, u, v, f, w, j int32
	var x, k, l, y, z, A, B, n, C, D, o, E, F, G, H, I int32
	var J, K int32
	_, _, _ = y, A, J
	p = m.G0
	d = p - 144
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 57601960
	c = d + 80
	s = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	g = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn23267(m, g)
	a = m.M
	b = m.StepsLeft
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	i = h | -32
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	m.StepsLeft = b - 1
	f = Fn23012(m, d+12, v+900)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if k < j {
		goto h
	}
	l = k >> 5
i:
	m.StepsLeft = b - 1
	y = Fn23056(m, c, f, j, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn23018(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn21879(m, 96)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn24850(m, n, l0, c, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F <= 0 {
		goto k
	}
	m.StepsLeft = b - 1
	G = Fn24854(m, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	J = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = d + 144
	m.StepsLeft = b
	return
d:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	goto g
e:
	i = h&31 | e<<5
	goto f
a:
	m.StepsLeft = b
	return
h:
	l = x
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = o
	goto b
}
func Fn25086(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, c, s, g, t, e, h, i, u, v, f, w, j int32
	var x, k, l, y, z, A, B, n, C, D, o, E, F, G, H, I int32
	var J, K int32
	_, _, _ = y, A, J
	p = m.G0
	d = p - 144
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 57601972
	c = d + 80
	s = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677624
	g = *(*int32)(unsafe.Add(a, uint32(d+76)))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn23267(m, g)
	a = m.M
	b = m.StepsLeft
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if e <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	i = h | -32
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	m.StepsLeft = b - 1
	f = Fn23012(m, d+12, v+964)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if k < j {
		goto h
	}
	l = k >> 5
i:
	m.StepsLeft = b - 1
	y = Fn23056(m, c, f, j, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn23018(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn21879(m, 96)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	o = Fn24850(m, n, l0, c, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F <= 0 {
		goto k
	}
	m.StepsLeft = b - 1
	G = Fn24854(m, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	J = Fn23018(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = d + 144
	m.StepsLeft = b
	return
d:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	goto g
e:
	i = h&31 | e<<5
	goto f
a:
	m.StepsLeft = b
	return
h:
	l = x
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	goto b
}
func Fn25144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	a := m.M
	var h, B, C, u, v, j, w, k, d, x, l, D, E, F, n, e int32
	var o, i, b, y, z, p, f, A, q, G, H, I, r, s, t, J int32
	var g int32
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B <= h {
		goto e
	}
f:
	m.StepsLeft = c
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	v = 0
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(u == v)|base.B2i32(j <= v) != 0 {
		i = j
		b = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if w <= 0 {
		i = j
		b = h
		goto b
	}
	k = l2
	d = h
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = 0
	if d < l {
		n = l
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if D <= d {
		n = l
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(x)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+d<<2)))
	n = F
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	e = d + 1
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o <= e {
		i = o
		b = e
		goto b
	}
	if e < w {
		k = k + 4
		d = e
		goto g
	}
	i = o
	b = e
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y == 0 {
		goto h
	}
	if i <= b {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z <= 0 {
		goto j
	}
	p = l2 + b<<2
	f = 0
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = 0
	if f < q {
		r = q
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if G <= f {
		r = q
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(A)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
	r = I
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	s = f + 1
	t = s + b
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J <= t {
		g = t
		goto a
	}
	if s < z {
		p = p + 4
		f = s
		goto k
	}
	g = t
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto f
h:
	g = b
	goto a
i:
	g = b
	goto a
j:
	g = b
	goto a
}
func Fn25501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, o, f, p, g, q, h, r, d, s, t int32
	var u, v, w, x, y, z, i, A int32
	_, _ = n, x
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn21879(m, 76)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn23375(m, i, c, l4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	x = Fn23018(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23071(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	h = Fn21879(m, 24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn23368(m, h, 16605, 0, l4)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t <= 0 {
		i = d
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25677624
	e = c + 4
	m.StepsLeft = b - 1
	n = Fn23000(m, e, l3, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(f)
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < p {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto f
	}
	i = g
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto c
}
func Fn25742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, j, s, t, f, g, k, h, u, e, v, d, i, l, w int32
	var x, y, n, o, z, A, B, p, q, C, D int32
	_, _, _ = w, z, C
	r = m.G0
	c = r - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+16))
	f = 0
	g = t
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = 2
	h = base.I32_div_s(f+g, k)
	u = *(*int32)(unsafe.Add(b, uint32(j+h<<(uint(k)%32))))
	e = u & 16777215
	v = base.B2i32(l1 < e)
	if l1 < e {
		goto d
	}
	d = h
e:
	if v|base.B2i32(uint32(e) < uint32(l1)) == 0 {
		goto f
	}
	if l1 < e {
		goto g
	}
	i = g
h:
	if 1 < i-d {
		f = d
		g = i
		goto c
	}
f:
	l = *(*int32)(unsafe.Add(b, uint32(j+d<<2)))
	if l1 != l&16777215 {
		goto i
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	n = int32(*(*uint16)(unsafe.Add(b, uint32(y+d<<1))))
	o = int32(uint32(l) >> 24)
	if o == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	p = 1
	q = B + n<<(uint(p)%32)
	m.StepsLeft = a - 1
	C = Fn22999(m, l2, q, 0, o+p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = q
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	d = f
	goto e
g:
	i = h
	goto h
i:
	m.StepsLeft = a - 1
	w = Fn23029(m, l2, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
j:
	*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(n)
	m.StepsLeft = a - 1
	z = Fn22999(m, l2, c+14, 0, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn26023(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, g, l, h, n, c, o, p, q, i, d, r, s, t, e int32
	var u, v, w, j int32
	f = *(*int32)(unsafe.Add(a, _consts[185]))
	if f != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[186])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[187]))
	if g != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[188])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[189]))
	if h != 0 {
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, _consts[190]))
	if c != 0 {
		goto i
	}
j:
	i = 0
	*(*int32)(unsafe.Add(a, _consts[191])) = i
	*(*int32)(unsafe.Add(a, _consts[190])) = i
	d = *(*int32)(unsafe.Add(a, _consts[192]))
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[192])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[193]))
	if e != 0 {
		goto m
	}
b:
	j = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = j
	*(*int32)(unsafe.Add(a, _consts[193])) = j
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	Fn22778(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[185])) = 0
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn22778(m, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[187])) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn22778(m, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 0
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto l
m:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	a := m.M
	var f, t, E, F, G, c, u, g, v, w, h, i, j, d, x, k int32
	var l, H, I, y, z, n, A, B, o, p, q, e, C, r, s, J int32
	var K, L, D, N, O, P int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l4 == 0 {
		goto h
	}
	if l0 == f {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if base.B2i32(g == 0)|base.B2i32(g != v) != 0 {
		k = g
		l = v
		goto d
	}
	w = 1
	h = c + w
	i = u + w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		k = d
		l = j
		goto d
	}
	x = 1
	if d == j {
		h = h + x
		i = i + x
		goto i
	}
	k = d
	l = j
d:
	if k-l != 0 {
		goto j
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if I != 1 {
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if J != l2 {
		goto k
	}
e:
	if l3 != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	m.StepsLeft = b
	return
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(n == 0)|base.B2i32(n != A) != 0 {
		r = n
		s = A
		goto f
	}
	B = 1
	o = c + B
	p = z + B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e == 0 {
		r = e
		s = q
		goto f
	}
	C = 1
	if e == q {
		o = o + C
		p = p + C
		goto l
	}
	r = e
	s = q
f:
	if r-s != 0 {
		goto a
	}
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if t == E {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if t == G {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l3
	L = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = L + D
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if N != D {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if O != 2 {
		goto g
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(P)
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 4
	goto a
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != K {
		goto m
	}
	goto e
	goto e
}
func Fn26049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, w, k, l, e, n, o, f, g, h, c, p, i, j, x int32
	var y, z, q, r, A, s, t, B, C, D, u, E, F, G int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto f
	}
	if l0 == d {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(e == 0)|base.B2i32(e != n) != 0 {
		i = e
		j = n
		goto c
	}
	o = 1
	f = k + o
	g = l + o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c == 0 {
		i = c
		j = h
		goto c
	}
	p = 1
	if c == h {
		f = f + p
		g = g + p
		goto g
	}
	i = c
	j = h
c:
	if i-j != 0 {
		goto d
	}
b:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != y {
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(z)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q == 0 {
		goto h
	}
	if q == l2 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = C + 1
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(D)
a:
	m.StepsLeft = b
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, u, l1, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	m.StepsLeft = b
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v == w {
		goto b
	}
	goto d
h:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != r {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if A == 1 {
		goto e
	}
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s == 2 {
		goto k
	}
	t = s
l:
	if t != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if B == 1 {
		goto e
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	t = l4
	goto l
j:
	m.StepsLeft = b
	return
}
func Fn26164(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-48) < 10) | base.B2i32(uint32(l0|32-97) < 6)
}
func Fn26168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var t, k, l, c, f, n, o, d, g, i, p, u, q, r, s, j int32
	var h, v, w, x, b int32
	if l0 == 14 {
		goto d
	}
	l = 65535
	c = l0 & l
	f = l0 >> 16
	if base.B2i32(c != l)|base.B2i32(5 < f) == 0 {
		goto e
	}
	d = 9104265
	switch f - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		b = d
	case 3:
		goto h
	case 4:
		goto i
	}
a:
	m.StepsLeft = a
	return b
d:
	t = *(*int32)(unsafe.Add(e, uint32(l1)))
	if t != 0 {
		goto j
	}
	k = 8896745
k:
	m.StepsLeft = a
	return k
j:
	k = 8954686
	goto k
e:
	n = *(*int32)(unsafe.Add(e, uint32(l1+f<<2)))
	if n != 0 {
		goto l
	}
	o = 8924347
m:
	m.StepsLeft = a
	return o
l:
	o = n + 8
	goto m
c:
	v = int32(*(*uint8)(unsafe.Add(e, uint32(h))))
	if v == 0 {
		b = h
		goto a
	}
	w = *(*int32)(unsafe.Add(e, uint32(l1+f<<2)))
	m.StepsLeft = a - 1
	x = Fn26170(m, h, w)
	e = m.M
	a = m.StepsLeft
	b = x
	goto a
b:
	if c != 0 {
		goto n
	}
	j = g
o:
	if f == 1 {
		b = j
		goto a
	}
	h = j
	goto c
i:
	if 3 < uint32(c) {
		b = d
		goto a
	}
	g = 57622544
	goto b
h:
	if c == 0 {
		h = d
		goto c
	}
	b = d
	goto a
g:
	if 49 < uint32(c) {
		b = d
		goto a
	}
	g = 57622224
	goto b
f:
	if 1 < uint32(c) {
		b = d
		goto a
	}
	g = 57622208
	goto b
n:
	i = g
	p = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	u = Fn26283(m, i)
	e = m.M
	a = m.StepsLeft
	q = 1
	r = u + i + q
	s = p - q
	if s != 0 {
		i = r
		p = s
		goto p
	}
	j = r
	goto o
}
func Fn26532(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = 21708432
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
		Fn4005(m, l1, F)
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
			Fn4005(m, l1, o+g)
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
		Fn4005(m, l1, K)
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
			Fn4005(m, l1, s+h)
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
func Fn26551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var i, e, j, k, l, a, n, f, o, p, q, d, r, g, h int32
	i = m.G0
	e = i - 16
	m.G0 = e
	m.StepsLeft = b - 1
	Fn4263(m, 0)
	c = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn4769(m, l0, e+12)
	c = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(c, uint32(e)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 3596
		goto a
	}
	if 919551 < uint32(a) {
		d = 13368
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[195]))))
	q = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[196]))))
	d = a&31 + q<<2
a:
	r = int32(*(*uint16)(unsafe.Add(c, uint32(d<<1)+uint32(_consts[196]))))
	if r&3 == l2 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = h
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[196]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	f = 0
j:
	o = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454+f)+uint32(_consts[196]))))
	d = a&31 + o<<2
	goto a
i:
	f = 640
	goto j
f:
	g = 3
	goto g
}
func Fn26558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
