package p133

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p127"
	"unsafe"
)

func Fn39(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn24516(m, b, i, l0)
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
	Fn24516(m, b, 256, l0)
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
func Fn98(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, e, f, d, h, i, j, k, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if e != 0 {
		goto b
	}
	f = 1
c:
	m.StepsLeft = a - 1
	d = Fn5007(m)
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
	i = Fn4603(m, 57623920, f, c)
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
	Fn4519(m, 1, 8415889, 0)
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
func Fn199(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, i, d, e, f, g, j, h, k, l, n int32
	m.StepsLeft = c - 1
	b = Fn5017(m)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 73
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	m.StepsLeft = c
	return b
}
func Fn243(m *base.Module, l0 int32) int32 {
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
	J = Fn243(m, I)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		i = s
		goto b
	}
	goto c
	goto c
}
func Fn265(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn321(m *base.Module, l0 int32) int32 {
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
func Fn366(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var E, r, c, F, s, t, u, f, g, h, i, G, H, v, w, j int32
	var k, I, J, x, d, K, y, z, A, l, n, o, p, L, N, B int32
	var C, q, D, O, e int32
	E = *(*int32)(unsafe.Add(a, _consts[2]))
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[3]))))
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
	J = *(*int32)(unsafe.Add(a, _consts[2]))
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[3]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))))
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
func Fn399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, e, d, i, j, k, l, n, o int32
	f = m.G0
	c = f - 32
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if g&2 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	m.StepsLeft = a - 1
	Fn4519(m, 64, 8473170, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	e = l2
	d = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != h {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = j
	m.StepsLeft = a - 1
	Fn4519(m, 64, 8840183, c+16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i == l1 {
		goto e
	}
	e = e + 4
	d = d + 1
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn470(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn728(m, k, 8902361, c)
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
	o = Fn4558(m)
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
	h = 57623824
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
	r = Fn733(m, g)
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
	Fn471(m, f, u, 0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn471(m, f, w, 1, l1)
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
func Fn531(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, g, v int32
	var w, c, x, y, z, A, d, B, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	g = Fn816(m, j, s, u, 0, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn4725(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	q = Fn4771(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 57529428
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 57529304
	goto k
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	d = c
	goto b
g:
	k = 6
	goto h
}
func Fn533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, g, v int32
	var w, c, x, y, z, A, d, B, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+112))
	m.StepsLeft = b - 1
	g = Fn816(m, j, s, u, 0, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn4725(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	q = Fn4771(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 57529428
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 57529304
	goto k
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	d = c
	goto b
g:
	k = 6
	goto h
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, i, j, k, h, f, g, l int32
	c = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if c&128 != 0 {
		goto c
	}
	if c == 3 {
		goto d
	}
	h = 8
	f = int32(uint32(c) >> (uint(h) % 32))
	g = l0 + h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32))(m, g, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	f = f - 1
	g = g + 4
	goto e
a:
	m.StepsLeft = a
	return
c:
	d = 0
	e = l0 + 12
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(i) <= uint32(d) {
		goto a
	}
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32))(m, e, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = d + 1
		e = e + 4
		goto f
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	m.T0[l1].(func(*base.Module, int32, int32))(m, l0+16, l2)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	r = Fn5065(m, l0, f, 0)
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
	Fn625(m, l0, l1, l2, l3)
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
func Fn666(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, j, c, k, l, n, o, p, f, q, r, s, d, g int32
	var t int32
	_ = h
	e = 0
	*(*int32)(unsafe.Add(b, _consts[5])) = e
	h = 57623109
	i = int32(*(*uint8)(unsafe.Add(b, _consts[6])))
	j = 1
	*(*uint8)(unsafe.Add(b, _consts[6])) = uint8(j)
	m.StepsLeft = a - 1
	c = Fn5024(m, 32768)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, _consts[7])) = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 32768
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 16
	m.StepsLeft = a - 1
	l = Fn648(m)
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
	q = *(*int32)(unsafe.Add(b, _consts[5]))
	m.StepsLeft = a - 1
	Fn621(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[7]))
	d = s
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Fn4984(m, d)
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
	*(*uint8)(unsafe.Add(b, _consts[6])) = uint8(i)
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	o = Fn667(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
	goto c
}
func Fn740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	y = Fn4597(m, k, l1, l2, c+8)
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
	w = Fn4606(m, k, v, c+8)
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
func Fn742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	z = Fn4597(m, l, l1, l2, c+8)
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
	x = Fn4606(m, l, w, c+8)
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
func Fn743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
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
	y = Fn4597(m, k, l1, l2, c+8)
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
	w = Fn4606(m, k, v, c+8)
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
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, i, d, g, j, h, e, c, q, k, l, n, f, o, r, s int32
	var t, u, v, w int32
	_ = u
	p = *(*int32)(unsafe.Add(b, _consts[8]))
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
	e = Fn24553(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn5032(m, e&-8+24)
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
	u = Fn4612(m, i, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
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
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(b, uint32(l+f))) = uint8(s)
	f = f + 1
	goto f
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, i, c, j, d, k, l, n, o int32
	var p, q int64
	m.StepsLeft = b - 1
	e = Fn3325(m, l0, l1, l2)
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
	Fn4700(m, l1)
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
	Fn4683(m, c)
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
	Fn4699(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn870(m, p)
	b = m.M
	a = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	m.StepsLeft = a - 1
	s = Fn870(m, r)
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
func Fn923(m *base.Module, l0 int32) int32 {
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
func Fn933(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn708(m, c, h)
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
	Fn691(m, k, l, 0, n, j)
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
	o = Fn931(m, d+16, w)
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
	Fn690(m, g, g)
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
func Fn940(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn981(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64 {
	o := m.M
	var a, b, e, l, c, f, g, h, d, i, j int64
	var k, n int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 == 0 {
		goto a
	}
b:
	k = 9508304
c:
	l = int64(*(*int32)(unsafe.Add(o, uint32(k+base.I32_wrap_i64(l1)<<2))))
	c = 63
	f = a>>(uint(c)%64)&100 + a
	n = base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(c)%64)&400+b)&65535, int32(100))
	g = 7
	h = base.I64_rem_s(l+(l2+f+int64(uint64(f)>>2)-base.I64_extend_i32_u(n<<1))+6, g)
	d = h>>(uint(c)%64)&g + h
	if d == 0 {
		goto d
	}
	i = d
e:
	if l3 != 0 {
		goto f
	}
	j = d
g:
	return j
a:
	e = 0
	if base.B2i32(b == e)|base.B2i32(a != e) != 0 {
		k = 9508240
		goto c
	}
	goto b
d:
	i = 7
	goto e
f:
	j = i
	goto g
}
func Fn1010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, j, f, g, h, i, r, s, k, l, n, o, p, q int32
	m.StepsLeft = a - 1
	c = Fn24553(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	if l0 == l1 {
		goto a
	}
	if uint32(c) < uint32(d) {
		goto b
	}
	e = d
c:
	if 2 < uint32(e) {
		goto d
	}
	j = e
e:
	f = l0
	g = l1
	h = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto g
	}
	i = 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[9]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(r)+uint32(_consts[9]))))
	if k == l {
		f = f + i
		g = g + i
		h = h - i
		goto f
	}
	m.StepsLeft = a
	return k - l
a:
	m.StepsLeft = a
	return 0
b:
	e = c
	goto c
d:
	j = 2
	goto e
g:
	n = 2
	if uint32(n) < uint32(c) {
		goto h
	}
	o = c
i:
	p = 2
	if uint32(p) < uint32(d) {
		goto j
	}
	q = d
k:
	m.StepsLeft = a
	return o - q
h:
	o = n
	goto i
j:
	q = p
	goto k
}
func Fn1012(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, o, p, q, r, h, s, e, i, f, t, j, u, k int32
	var l, v, n, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 16 {
		goto b
	}
	e = c
	i = g
c:
	if i <= 16 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	d = Fn1016(m, c, c+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	m.StepsLeft = b - 1
	q = Fn5041(m, 8774727)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(h)+8))
		e = h
		i = s
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	f = Fn1016(m, e, e+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(n)
	m.StepsLeft = b - 1
	w = Fn5041(m, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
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
func Fn1049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, g, t, u, v, h, e, i, j, w, x, k, y, z, A, B int32
	var C, D, S, E, T, l, d, n, F, G, H, o, f, p, q, I int32
	var J, r, K, L, N, O, P, Q, U, R, V, s int32
	c = 9509744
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
	d = 9509744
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
func Fn1098(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, e, l, f, n, d, o, p, g, q, h, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1096(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4417(m, c, l0)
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
	r = Fn1001(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = r
	goto e
}
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, q, f, c, d, g, h, i, e, j, k, r, s, t, l, n int32
	var o int32
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch p - 1 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	case 5:
		goto e
	}
a:
	m.StepsLeft = a - 1
	s = Fn4470(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	o = s
g:
	m.StepsLeft = a
	return o
b:
	l = 0
	if l3 == l {
		o = l
		goto g
	}
	n = 0
	*(*int32)(unsafe.Add(b, uint32(l3)+8)) = n
	*(*int64)(unsafe.Add(b, uint32(l3))) = 0
	m.StepsLeft = a
	return n
d:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if r == 1937334628 {
		goto b
	}
	goto a
e:
	c = l1 + 16
	d = 8432574
	g = 6
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h == i {
		goto i
	}
	k = h - i
j:
	if k != 0 {
		goto a
	}
	goto b
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	f = q - 100
	if 21 < uint32(f) {
		goto a
	}
	if int32(1)<<(uint(f)%32)&2130485 != 0 {
		goto b
	}
	goto a
i:
	e = 1
	j = g - e
	if j != 0 {
		c = c + e
		d = d + e
		g = j
		goto h
	}
	k = 0
	goto j
f:
	m.StepsLeft = a
	return 0
}
func Fn1166(m *base.Module, l0 int64) int32 {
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
		l = 8796975
	} else {
		l = 8796987
	}
	m.StepsLeft = b - 1
	s = Fn4500(m, 0, l, a)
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
func Fn1205(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	j = Fn729(m, g, e, 8627340, b)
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
	Fn1206(m, l, n)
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
func Fn1243(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, d, c, n, o, p, q, r, s, t, e, f, u, v, g int32
	var h, w, x, y, z, i, j, A int32
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = d - 32
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d-28)))
	m.StepsLeft = b - 1
	r = Fn737(m, l1, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = t - 8
	m.StepsLeft = b - 1
	f = Fn995(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, v, int32(224))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if h != 0 {
		goto d
	}
	i = g
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if j != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
b:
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
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1154(m, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	w = Fn5041(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = w
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = z
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = j
	goto g
}
func Fn1244(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn737(m, l1, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = r - 8
	m.StepsLeft = b - 1
	f = Fn995(m)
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
	m.StepsLeft = b - 1
	u = Fn5041(m, h)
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
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[11])) = c + 8
	m.StepsLeft = a - 1
	i = Fn24553(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn1454(m, l2, 0)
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
	*(*int32)(unsafe.Add(b, _consts[12])) = l0
	*(*int32)(unsafe.Add(b, _consts[13])) = l0
	*(*int32)(unsafe.Add(b, _consts[14])) = l0 + i
	d = 0
	goto c
d:
	*(*uint8)(unsafe.Add(b, _consts[15])) = uint8(g)
	m.StepsLeft = a - 1
	l = Fn1459(m)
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
	Fn1453(m)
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
func Fn1506(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn718(m, c, h)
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
	Fn691(m, k, i, 0, l, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	if uint64(base.I64_reinterpret_f64(o)&9223372036854775807) < 9218868437227405312 {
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
	Fn690(m, f, f)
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
func Fn1541(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn1721(m, l0+d, 4)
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
	q = Fn4604(m, l1, c)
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
	i = Fn4604(m, l1, c)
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
	l = Fn4604(m, l1, c)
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
func Fn1555(m *base.Module, l0 int32, l1 int32) {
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
func Fn1566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, D, d, o, E, F, G, p, H, q, I, r, s, h, J, K int32
	var f, L, k, N, t, u, O, v, g, i, l, w, x, y, z, n int32
	var A, B, C, P, j, c int32
	var Q, R, S, T int64
	e = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D != 4 {
		c = e
		goto a
	}
	d = e
	o = l0 - 8
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 4 {
		goto f
	}
	j = 1
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	if Q != 0 {
		c = j
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if R != 0 {
		c = j
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if S != 0 {
		c = j
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if T != 0 {
		c = j
		goto a
	}
	c = 0
a:
	m.StepsLeft = b
	return c
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if E&4 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = q + (I|d)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	h = s + q
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == J {
		goto i
	}
j:
	r = h + 12
	goto h
k:
	if f == 0 {
		c = e
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if L != 6 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if N != 16 {
		c = e
		goto a
	}
	t = 1
	u = o + 8
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = int32(uint32(O) >> (uint(t) % 32))
	g = 0
	i = k + 17
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == v {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	w = l & 223
	x = w - 65 ^ (w - 71)
	y = 31
	if int32(uint32(x)>>(uint(y)%32))|(l^48-10)>>(uint(y)%32) == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	n = z & 223
	A = n - 65 ^ (n - 71)
	B = 31
	if int32(uint32(A)>>(uint(B)%32))|(z^48-10)>>(uint(B)%32) == 0 {
		goto c
	}
	C = 31
	P = n + A>>(uint(C)%32)&217 - 16 | (x>>(uint(C)%32)&9+l)<<4
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(P)
	g = g + 1
	i = i + 2
	goto l
d:
	goto k
b:
	f = 0
	goto d
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(F) <= uint32(d) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = G + d<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if H != 0 {
		f = p
		goto d
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if K == 0 {
		f = h
		goto d
	}
	goto j
m:
	if uint32(v) <= uint32(g) {
		d = d + t
		o = u
		goto e
	}
	c = e
	goto a
c:
	goto m
}
func Fn1692(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[16]))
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
func Fn1769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, g, h, v, i, w, j, k, x, y, l, n, o, p, q int32
	var r, s int32
	var t, u, z, c, d float64
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == e {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn305(m, f+16, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j == 0 {
		goto c
	}
	k = j
	u = t
d:
	m.StepsLeft = b - 1
	z = Fn305(m, k+16, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = u
	d = z
e:
	if base.F64_lt(c, d) != 0 {
		goto f
	}
	l = 1
g:
	if base.F64_ne(c, d) != 0 {
		goto h
	}
	n = 0
i:
	o = n
j:
	p = e - o
	if p != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))
l:
	m.StepsLeft = b
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = t
	d = base.F64_convert_i32_s(y)
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		k = h
		u = base.F64_convert_i32_s(g)
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v < g {
		goto m
	}
	i = -1
n:
	o = i
	goto j
m:
	i = 1
	goto n
a:
	m.StepsLeft = b
	return 0
f:
	l = -1
	goto g
h:
	n = l
	goto i
k:
	s = p
	goto l
}
func Fn1802(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4756(m, b, c)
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
func Fn2031(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, e, k, l, f, n, o, p, q, g, r, c, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		m.StepsLeft = b - 1
		Fn689(m)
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
	e = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	f = l - 2
	if f != -1 {
		if e&1 == 0 {
			c = d
		} else {
			n = *(*int32)(unsafe.Add(a, _consts[18]))
			if n == 0 {
				c = d
			} else {
				o = *(*int32)(unsafe.Add(a, _consts[19]))
				if o != f {
					c = d
				} else {
					p = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
					c = p
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[18]))
		g = 0
		if e&base.B2i32(q != g) == g {
			c = d
		} else {
			r = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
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
func Fn2043(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, y, k, e, z, l, n, o, p, A, B, f, C, D, E int32
	var c, g, d, q, r, s, t, u, F, G, v, H, w, h, I, x int32
	var J, K, L, N int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 7 {
		goto f
	}
	l = 9
	n = e
	o = 1
	p = 6
g:
	m.StepsLeft = a - 1
	Fn691(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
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
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto i
	}
	q = 8
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c+q))))
	if r != q {
		goto j
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+16))
	u = *(*int32)(unsafe.Add(b, _consts[21]))
	if t != u {
		goto k
	}
	v = s
l:
	H = *(*int32)(unsafe.Add(b, uint32(v-8)))
	w = int32(int64(d) | int64(int32(1)<<(uint(H-1)%32)))
m:
	c = c + (C<<1&8 ^ 24)
	g = g - 1
	d = w
	goto h
e:
	j = 1
	m.StepsLeft = a - 1
	Fn690(m, j, 2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		k = 0
		l = j
		n = k
		o = 0
		p = k
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if h != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn697(m, 1, 8491898, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = 0
	goto c
i:
	h = d
	goto c
j:
	if r == 0 {
		w = d
		goto m
	}
	goto b
k:
	m.StepsLeft = a - 1
	F = Fn4771(m, t, u)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	v = G
	goto l
n:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = I - 56
	m.StepsLeft = a - 1
	J = Fn2045(m, x, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J|base.B2i32(i == 1) == 0 {
		goto o
	}
d:
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	Fn2046(m, x, l0 - -64)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2110(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn5008(m)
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
	r = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(c)+21)) = s
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	k = Fn3260(m, j, c, d, e, e)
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
	Fn4984(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4700(m, d)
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
func Fn2261(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, e, k, l, c, n, g, h, i, o, j int32
	var p int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	j = 1
c:
	m.StepsLeft = b
	return j
a:
	d = 0
	e = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 9723184
	l = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32, int32) int32)(m, k, 16)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		d = c
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
e:
	m.StepsLeft = b
	return 0
f:
	g = 0
	if d == g {
		j = g
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	m.StepsLeft = b
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	goto h
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	}
d:
	m.StepsLeft = a
	return d
e:
	d = 0
	goto d
b:
	m.StepsLeft = a
	return l2
c:
	m.StepsLeft = a - 1
	c = Fn2310(m, l0, b, l2)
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
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn2329(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, n int32
	m.StepsLeft = b - 1
	Fn2268(m, l0, l1, 9723184)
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
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, 9723184, d)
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
	g = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, 9723184, c)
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
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, 9723184, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, l, n, h, i, o, p, q, c, j, r, s, d, e, t int32
	var u, v, f int32
	_ = u
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = h + 16
	o = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	p = Fn2282(m, l0, i, i+o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
e:
	j = 57618568
	switch c {
	case 0:
		f = c
		goto b
	case 1:
		goto f
	default:
	}
	if c != 12 {
		goto g
	}
	d = j
	e = 8424558
c:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	u = Fn524(m, t, e, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = -1
b:
	m.StepsLeft = a
	return f
d:
	g = 0
	m.StepsLeft = a - 1
	l = Fn2282(m, l0, g, g)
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
g:
	m.StepsLeft = a - 1
	r = Fn2333(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = -1
		goto b
	}
	d = 57618544
	e = 8567203
	goto c
f:
	d = j
	e = 8776953
	goto c
}
func Fn2335(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn24536(m, h, i, 10)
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
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn2330(m, l0, l1)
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
	d = Fn5032(m, c&-8+24)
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
func Fn2361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn2330(m, l0, l1)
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
	d = Fn5032(m, c&-8+24)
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
func Fn2362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, h, f, i, c, d, l, j, n, g int32
	m.StepsLeft = a - 1
	e = Fn2330(m, l0, l1)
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
	d = Fn5032(m, c&-8+24)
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
func Fn2372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, e, j, k, f, l, n, o, p, q, r, s int32
	var t, u, v int32
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	e = m.T0[i].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	f = *(*int32)(unsafe.Add(a, uint32(k+l2<<3+24)))
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	t = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, s, l3, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4700(m, c)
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
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[26])))
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	m.StepsLeft = b - 1
	Fn3286(m, n+16, q+16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = 9724896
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
	g = 9724928
	goto e
g:
	d = int32(uint32(d) >> 4)
	b = b + 1
	goto f
b:
	m.StepsLeft = a
	return 0
}
func Fn2428(m *base.Module, l0 int32) int32 {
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
	b = 57045648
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
	b = 56979344
	c = -15486
	goto b
d:
	b = 56977456
	c = -328
	goto b
}
func Fn2449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, f, g, h, d, e, i, j, x, y, k, z, l, n, A, o int32
	var B, C, c, p, q, D, E, r, F, s, t, G, u, H, I, J int32
	var v int32
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = w
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(f) {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(d) <= 65535 {
		goto d
	}
	if uint32(g) < uint32(h+4) {
		goto a
	}
	e = int32(uint32(d-65536)>>10) | 55296
	if l1 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + n
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l+A))) = uint8(e)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + n
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(o+B))) = uint8(C)
f:
	c = d&1023 | 56320
g:
	if l1 != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + t
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(s+G))) = uint8(c)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + t
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u+H))) = uint8(I)
i:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = J + 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	f = v
	goto b
j:
	m.StepsLeft = b
	return 15
c:
	m.StepsLeft = b
	return 0
a:
	goto j
d:
	if uint32(h+2) <= uint32(g) {
		c = d
		goto g
	}
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(y)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(k+z))) = uint8(e)
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + q
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p+D))) = uint8(E)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + q
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(c)
	goto i
}
func Fn2550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, e, i, j, k, f, g, l, h int32
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(b) {
		h = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= i {
		goto d
	}
	if uint32(d) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = k | 63232
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l+g<<2))) = f
	goto c
a:
	m.StepsLeft = c
	return h
f:
	h = 15
	goto a
b:
	goto f
d:
	if uint32(d) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = j
	goto e
}
func Fn2624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn2412(m, l1, e, h)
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
func Fn2695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, i, c, e, r, f, s, t, u, v, d, j, k, l int32
	var w, x, y, z, A, n, o, B, p int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto d
	}
	c = 9076928
	e = 0
e:
	m.StepsLeft = b - 1
	Fn2638(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch s {
	case 0, 5:
		d = f
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = base.B2i32(v == 7)
b:
	if d != 0 {
		goto h
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	k = l0 + 32
	if e != 0 {
		goto i
	}
	l = j
j:
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	z = Fn2651(m, c, c+e, k, y, 10649264, 32, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
l:
	o = n
m:
	if o != 0 {
		goto n
	}
	p = 0
o:
	m.StepsLeft = b
	return p
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto p
	}
	i = 9076928
q:
	c = i
	e = h
	goto e
p:
	i = g + 16
	goto q
a:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		d = f
		goto b
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != 0 {
		goto c
	}
	d = f
	goto b
h:
	o = 0
	goto m
i:
	l = c
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2622(m, k, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn2688(m, l2, 8700749)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = -1
	goto o
}
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, i, c, e, r, f, s, t, u, v, d, j, k, l int32
	var w, x, y, z, A, n, o, B, p int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto d
	}
	c = 9076928
	e = 0
e:
	m.StepsLeft = b - 1
	Fn2638(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch s {
	case 0, 5:
		d = f
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = base.B2i32(v == 7)
b:
	if d != 0 {
		goto h
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	k = l0 + 40
	if e != 0 {
		goto i
	}
	l = j
j:
	if l == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	z = Fn2651(m, c, c+e, k, y, 10649264, 32, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
l:
	o = n
m:
	if o != 0 {
		goto n
	}
	p = 0
o:
	m.StepsLeft = b
	return p
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto p
	}
	i = 9076928
q:
	c = i
	e = h
	goto e
p:
	i = g + 16
	goto q
a:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		d = f
		goto b
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != 0 {
		goto c
	}
	d = f
	goto b
h:
	o = 0
	goto m
i:
	l = c
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2622(m, k, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	goto l
n:
	m.StepsLeft = b - 1
	Fn2688(m, l2, 8742083)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = -1
	goto o
}
func Fn2749(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[27]))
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
	e = Fn287(m, n, d)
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
c:
	d = 4
	goto a
}
func Fn2778(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn708(m, c, g)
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
	Fn691(m, i, k, 0, l, j)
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
	Fn2725(m, l0, l1, n, w-8, o, p, q)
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
	Fn690(m, f, 2)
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
func Fn3083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn24514(m, n, l1, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	r = Fn24515(m, q)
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
	Fn3109(m, 0, e, 8, 2, 1, 6, 8616726, 0)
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
	t = Fn24357(m, f, base.I64_extend_i32_s(l1), l2)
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
func Fn3087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, g, h, p, q, r, s, i, j, k, t, e, u, f, l int32
	var n, v, c int32
	o = m.G0
	d = o - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = -1
	m.StepsLeft = a - 1
	p = Fn926(m, l0, 0, d+12, 8)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		c = h
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn3082(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	if i != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(g)+4))
	e = t
d:
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn24355(m, e)
	b = m.M
	a = m.StepsLeft
	c = v
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	j = *(*int32)(unsafe.Add(b, uint32(i)+56))
	if j < 0 {
		goto f
	}
	k = j
g:
	e = k
	goto d
f:
	*(*int32)(unsafe.Add(b, _consts[28])) = 8
	k = -1
	goto g
e:
	m.StepsLeft = a - 1
	u = m.Wasi_snapshot_preview1.Fd_datasync(m, e)
	b = m.M
	a = m.StepsLeft
	f = u & 65535
	if f != 0 {
		goto h
	}
	n = 0
i:
	c = n
	goto a
h:
	if f == 76 {
		goto j
	}
	l = f
k:
	*(*int32)(unsafe.Add(b, _consts[28])) = l
	n = -1
	goto i
j:
	l = 8
	goto k
}
func Fn3181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, g, l, h, i, j, d, e, c int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(k)+32))
	if f != 0 {
		goto b
	}
c:
	switch l1 - 2 {
	case 0:
		goto d
	default:
		c = -2
	case 3:
		goto e
	}
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a - 1
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	if g != -2 {
		c = g
		goto a
	}
	goto c
f:
	m.StepsLeft = a
	return 0
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if l2 == 0 {
		goto g
	}
	e = 0
	if d&2 == e {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = d & -3
	c = e
	goto a
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	*(*int32)(unsafe.Add(b, uint32(l0)+124)) = l2
	i = 2147483647
	if uint32(i) <= uint32(h) {
		goto h
	}
	j = h
i:
	m.StepsLeft = a
	return j
h:
	j = i
	goto i
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = d | 2
	m.StepsLeft = a
	return 0
}
func Fn3241(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, l, d, n, g, o, p, q, r, c, s, h, i, e, j int32
	var t, k int32
	b = *(*int32)(unsafe.Add(a, _consts[29]))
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
	return 9076928
b:
	k = 9076928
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
	p = *(*int32)(unsafe.Add(a, _consts[30]))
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
	j = 9076928
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto h
j:
	j = 8926907
	goto k
}
func Fn3299(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, f, d, j, k, e, l int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if h == 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[29]))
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
		e = 8476177
		goto c
	}
	e = 8476129
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8527702, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto e
a:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[31])))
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
func Fn3324(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, g, o, p, c, h, j, k, q, r, d, e, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto b
	}
	n = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.StepsLeft = b
	return
b:
	i = 1
	if f&i == 0 {
		goto d
	}
	c = f & -2
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != j {
		d = c
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h << 1
	m.StepsLeft = b - 1
	k = Fn5033(m, c, h<<3+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	d = k
	e = r
a:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e + l
	*(*int32)(unsafe.Add(a, uint32(d+e<<2)+8)) = l1
	n = d | l
	goto c
d:
	m.StepsLeft = b - 1
	g = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int64)(unsafe.Add(a, uint32(g))) = 17179869185
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
		d = g
		e = i
		goto a
	}
e:
	m.StepsLeft = b
	return
}
func Fn3573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, h, e, i, j, f, k, l, n, o, p, q, r, s int32
	var t, u int32
	var v int64
	_, _ = i, l
	g = m.G0
	c = g - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if d != 8 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if h != 6 {
		goto b
	}
	e = l0 + 8
	m.StepsLeft = a - 1
	i = Fn4748(m, e, e, l1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	f = l0 + 8
	k = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[32])))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, c, f, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	m.StepsLeft = a - 1
	q = Fn3325(m, l0, c, int32(uint32(p)>>31))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4700(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4700(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = t
	v = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = v
	goto c
}
func Fn3615(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3614(m, f, l, d, l1, l0)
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
	Fn4699(m, t)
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
func Fn3627(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3323(m, e, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 57623504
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
	Fn3625(m, l0+16, g, h, l1, l0)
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
	Fn4699(m, u)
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
func Fn3633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, f, l, n, g, o, c, p, q, h, r, s, d, t, i int32
	var u, j, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3323(m, e, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 57623504
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 12 {
		goto e
	}
	h = c
f:
	m.StepsLeft = b - 1
	Fn3617(m, k+l0, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if t == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4699(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 56
c:
	g = f
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	goto f
}
func Fn3643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, f, d, g, n, o, h, i, j, p, e, q, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 4 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		d = f + 1
		if d < f {
			g = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
			*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
			h = 1105199104
			i = 0
			j = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			h = n
			i = d
			j = o
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + p
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	q = Fn3642(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return q
}
func Fn3649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, f, d, g, n, o, h, i, j, p, e, q, r int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 4 {
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		d = f - 1
		if f <= d {
			g = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
			*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
			h = -1042284544
			i = 2097152
			j = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			o = *(*int32)(unsafe.Add(a, uint32(c)+8))
			h = n
			i = d
			j = o
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + p
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(e))) = i
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	q = Fn3648(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return q
}
func Fn3699(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4725(m, c)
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
	Fn3316(m, l0)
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
func Fn3719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, c, o, p, e, f, q, g, r, h int32
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3342(m, l0+4, k, d+12, l+n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = b
		return 0
	}
	if c == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l0)))
		h = p
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		q = *(*int32)(unsafe.Add(a, uint32(e)+4))
		g = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		if g&65280 != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
		} else {
		}
		h = l1 + 28
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn3881(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, c, n, e, o, f, p, q, r, d, s, g, t int32
	var h, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3877(m, l0+i, l0+j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4699(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4699(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
a:
	m.StepsLeft = b
	return 0
}
func Fn3975(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4523(m, j, 8476534, j)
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
	Fn548(m, c)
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
	Fn3317(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	if q != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn4101(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4725(m, d)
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
	Fn4984(m, c)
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
	j = *(*int32)(unsafe.Add(a, _consts[33]))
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
	o = *(*int32)(unsafe.Add(a, _consts[33]))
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
func Fn4140(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4683(m, i)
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
	Fn4699(m, c)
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
func Fn4168(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4700(m, c+56)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c+72)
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
	h = Fn4154(m, l0, l1)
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
func Fn4264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, d, c, j, k, f, l, g, n, h, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = a - 1
	c = Fn3246(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	if k != 0 {
		goto c
	}
	f = 8581279
d:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	m.StepsLeft = a - 1
	Fn4525(m, 8572535, d)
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
		goto e
	}
	m.StepsLeft = a - 1
	Fn4984(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return p
a:
	m.StepsLeft = a
	return 0
c:
	f = 8743856
	goto d
e:
	m.StepsLeft = a - 1
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn4435(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn4425(m, c)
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
func Fn4581(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4631(m *base.Module, l0 int32, l1 int32) {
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
func Fn4741(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn4739(m, e)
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
func Fn4782(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[3]))))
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
	e = Fn5032(m, l1+1)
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
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[3]))))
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
func Fn4786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[3]))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(p)+uint32(_consts[3]))))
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
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = 57623796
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
	B = Fn24540(m, f+16, l0+16, r)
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
	Fn4519(m, g, 8990725, c+16)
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
	Fn4519(m, g, 9003047, c)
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
	l = 57623096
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
func Fn4820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn5032(m, f)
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
	l = Fn4982(m, f)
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
func Fn4953(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b - 1
	d = Fn4830(m, e, 198, l0, e)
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
	n = *(*int32)(unsafe.Add(a, _consts[34]))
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
	t = Fn432(m, 57623424, c+12)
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
func Fn4959(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, e, s, t, u, v, i, w, h, j, x, f, d int32
	var y, k, l, n, g, o, z, A, B, C, D int32
	_, _ = u, C
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	m.StepsLeft = b - 1
	q = Fn4865(m, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	s = Fn4783(m, e, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	u = Fn4865(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = e + 16
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	h = Fn24541(m, i, 92, w)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto b
	}
c:
	if h != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
b:
	j = h + 1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = i + x - j
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	d = Fn5032(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	l = d + 16
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n + g
	if uint32(o) < uint32(n+f) {
		goto g
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l+f))) = uint8(B)
	m.StepsLeft = b - 1
	C = Fn4865(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(l+g))) = uint8(A)
	g = g + 1
	goto f
}
func Fn4961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, f, d, c, g, h, o, p, q, e, i, r, j, k int32
	l = *(*int32)(unsafe.Add(b, _consts[35]))
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if n != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 3 < uint32(d) {
		goto a
	}
	c = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if uint32(h) < uint32(d) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if uint32(d) < uint32(o) {
		goto b
	}
	if d != h {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(b, _consts[36]))
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = e + q
	if i == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	if g == r {
		goto c
	}
	e = e + 4
	goto i
d:
	m.StepsLeft = a
	return k
a:
	k = 0
	goto d
b:
	c = c + 8
	goto f
g:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if p&16384 != 0 {
		goto b
	}
	goto h
e:
	if j != -1 {
		k = c
		goto d
	}
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	goto k
c:
	j = e >> 2
	goto e
j:
	j = -1
	goto e
	goto c
}
func Fn5187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, j, k, f, l, n, o, g, p, q, h, i, r, d int32
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	if l0 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if j&7 != 0 {
		goto c
	}
	if c == 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(k-f) < uint32(c) {
		goto d
	}
	g = f
e:
	if c != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = q + c
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = h
	i = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*uint8)(unsafe.Add(b, uint32(r+h))) = uint8(i)
	d = i
a:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return -1
c:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	l = Fn5179(m, l0, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	if l < 0 {
		d = -1
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = o
	goto e
h:
	m.StepsLeft = a
	return 0
f:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	base.MemoryCopy(m, p+g, l1, c)
	goto g
}
func Fn5269(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d, h, i, j, k, e int32
	f = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = c - 1
	a = m.T0[f].(func(*base.Module, int32) int32)(m, 96)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 0
b:
	d = 0
	base.MemoryFill(m, a+16, d, int32(76))
	*(*int64)(unsafe.Add(b, uint32(a))) = 55834574848
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = 160
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a
	h = *(*int32)(unsafe.Add(b, _consts[38]))
	if h == d {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, _consts[39]))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = c - 1
	m.T0[j].(func(*base.Module, int32))(m, a)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = a
	goto c
d:
	m.StepsLeft = c
	return a
e:
	m.StepsLeft = c
	return a
}
func Fn5364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, j, k, e int32
	f = *(*int32)(unsafe.Add(a, _consts[37]))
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
	h = *(*int32)(unsafe.Add(a, _consts[37]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2892
h:
	e = c
	goto c
d:
	j = *(*int32)(unsafe.Add(a, _consts[40]))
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
func Fn5448(m *base.Module, l0 int32) {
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
func Fn5468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn5466(m, j, f, l2, l3)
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
func Fn5476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn5464(m, j, f, l2, l3)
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
func Fn5503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, f, t, n, g, c, h, i, j, o, u, p, d, q, e, v int32
	var r, s, k int32
	_ = v
	l = 0
	if l0 == l1 {
		goto d
	}
	f = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)+4))
	switch t - 1 {
	case 0:
		goto f
	default:
	case 4, 16:
		goto g
	}
c:
	e = *(*int32)(unsafe.Add(b, uint32(f)+20))
	v = base.B2i32(e != l1)
	if e != l1 {
		goto h
	}
	r = 0
i:
	if r != 0 {
		f = e
		goto e
	}
	if e != l1 {
		goto j
	}
	s = 1
k:
	m.StepsLeft = a
	return s
d:
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return k
g:
	k = -1
	goto b
f:
	n = *(*int32)(unsafe.Add(b, uint32(f)+48))
	if n == 0 {
		goto c
	}
	g = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if l2|c == 0 {
		k = l
		goto b
	}
	h = 0
	if base.B2i32(l2 == h)|base.B2i32(c == h) == h {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	if q != 0 {
		g = q
		goto l
	}
	goto c
m:
	if c == l2 {
		goto o
	}
	if c == 0 {
		goto p
	}
	if l2 == 0 {
		goto q
	}
	i = c
	j = l2
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if o != u {
		goto s
	}
	p = 1
	if o != 0 {
		i = i + p
		j = j + p
		goto r
	}
	d = 1
a:
	if d != 0 {
		k = l
		goto b
	}
	goto n
o:
	d = 1
	goto a
p:
	d = 0
	goto a
q:
	d = 0
	goto a
s:
	d = 0
	goto a
h:
	r = e
	goto i
j:
	s = -1
	goto k
}
func Fn5518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, l, f, g, h, i, n, v, o, d, p, j, q, w, r int32
	var x, s, y, t, z, k, A, e int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if u != 1 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if l != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if j == 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)+44))
	if q == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	r = Fn5411(m, q, w, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if r == 0 {
		goto g
	}
	k = r
h:
	A = *(*int32)(unsafe.Add(b, uint32(k)+48))
	if A != 0 {
		e = k
		goto a
	}
c:
	e = 0
a:
	m.StepsLeft = a
	return e
e:
	f = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if g == l1 {
		goto j
	}
	if g == 0 {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	h = g
	i = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if n != v {
		goto n
	}
	o = 1
	if n != 0 {
		h = h + o
		i = i + o
		goto m
	}
	d = 1
b:
	if d != 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if p != 0 {
		f = p
		goto i
	}
	goto f
j:
	d = 1
	goto b
k:
	d = 0
	goto b
l:
	d = 0
	goto b
n:
	d = 0
	goto b
o:
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a
	return 0
g:
	s = *(*int32)(unsafe.Add(b, uint32(j)+48))
	if s == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	t = Fn5411(m, s, y, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if t == 0 {
		goto c
	}
	k = t
	goto h
}
func Fn5549(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, f, k, l, d, n, e int32
	var g int64
	_, _ = k, l
	m.StepsLeft = b - 1
	Fn6060(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 32)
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
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	k = 57625436
	l = 57625432
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	e = d ^ n
	*(*int32)(unsafe.Add(a, _consts[42])) = base.I32_rotl(e, int32(13))
	*(*int32)(unsafe.Add(a, _consts[41])) = e<<9 ^ base.I32_rotl(d, int32(26)) ^ e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = (d*-957401248 | int32(uint32(d*-1640531525)>>27)) * 5
	goto c
}
func Fn5706(m *base.Module, l0 int32) int32 {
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
	I = Fn6119(m, v, w)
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
	z = Fn5093(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	if z < 0 {
		e = f
		goto a
	}
	A = z
i:
	m.StepsLeft = a - 1
	J = Fn6118(m, A, w)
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
	t = Fn5093(m, c, d+12)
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
	N = Fn5075(m, c, C)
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
	K = Fn5556(m, D, c, C)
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
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, j, k, v, L, w, h, l, n, x, N, y, e, z, o, p int32
	var A, O, B, i, q, r, C, P, D, f, c, Q, E, d, R, F int32
	var s, t, G, S, H, g, I, J, T, U, K, V, W int32
	u = 8651969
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
	z = 8606552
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
	c = Fn5731(m, 0, l2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = a - 1
	d = Fn5731(m, E, l5)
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
	T = *(*int32)(unsafe.Add(b, _consts[40]))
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
	V = *(*int32)(unsafe.Add(b, _consts[40]))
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
func Fn5776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, f, g, j, h, e, k, i, d int32
	if l1 != 0 {
		goto c
	}
d:
	d = 0
b:
	m.StepsLeft = a
	return d
c:
	b = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+4))
	if 20 < uint32(f) {
		d = b
		goto b
	}
	g = int32(1) << (uint(f) % 32)
	if g&1573248 != 0 {
		goto a
	}
	if g&24 == 0 {
		d = b
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+28)))
	if j&4 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+40))
	if h == 0 {
		goto a
	}
	e = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	switch k {
	case 0:
		goto a
	default:
		d = b
		goto b
	case 9, 10, 13, 32:
		goto g
	}
h:
	goto d
a:
	i = *(*int32)(unsafe.Add(c, uint32(b)+24))
	if i != 0 {
		b = i
		goto e
	}
	goto h
g:
	e = e + 1
	goto f
}
func Fn5856(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[40]))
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
	n = *(*int32)(unsafe.Add(b, _consts[40]))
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
	t = *(*int32)(unsafe.Add(b, _consts[40]))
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
	p = *(*int32)(unsafe.Add(b, _consts[40]))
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
	r = *(*int32)(unsafe.Add(b, _consts[40]))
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
func Fn5919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bS = Fn5079(m, l3, bR)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto u
	}
v:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	bV = Fn5169(m, bU)
	a = m.M
	b = m.StepsLeft
	if bV < 2 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l3 != 0 {
		goto x
	}
	br = 9014437
y:
	m.StepsLeft = b - 1
	bs = Fn5162(m, bW, br)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		ae = 0
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+40))
	m.StepsLeft = b - 1
	bZ = Fn5162(m, bY, l2)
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
	k = 9014437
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
	bF = Fn24546(m, a0, k)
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
	bN = Fn24546(m, bn, l2)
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
	bx = Fn24546(m, aB, l2)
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
	bq = Fn5162(m, bT, l2)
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
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn5870(m, l0, 8513585, 8641342)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
o:
	m.StepsLeft = b - 1
	y = Fn5939(m, l0)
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
	Fn5870(m, l0, 8513585, 9000905)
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
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, N, O, c, P, Q, R, t, u, k, l, v, S, w, e, x int32
	var n, o, y, T, z, f, A, p, q, B, U, C, g, D, E, r int32
	var s, F, V, G, h, H, I, d, W, X, Y, J, K, Z, aa, L int32
	var ab, i int32
	m.StepsLeft = a - 1
	j = Fn5521(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if j == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	c = Fn5556(m, O, j, -1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	t = 1
	u = 8667596
	if c == u {
		goto k
	}
	if c == 0 {
		goto l
	}
	k = c
	l = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if v != S {
		goto n
	}
	w = 1
	if v != 0 {
		k = k + w
		l = l + w
		goto m
	}
	e = 1
c:
	if e != 0 {
		i = t
		goto d
	}
	x = 8681743
	if c == x {
		goto o
	}
	if c == 0 {
		goto p
	}
	n = c
	o = x
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if y != T {
		goto r
	}
	z = 1
	if y != 0 {
		n = n + z
		o = o + z
		goto q
	}
	f = 1
e:
	if f != 0 {
		goto s
	}
	A = 8968713
	if c == A {
		goto t
	}
	if c == 0 {
		goto u
	}
	p = c
	q = A
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if B != U {
		goto w
	}
	C = 1
	if B != 0 {
		p = p + C
		q = q + C
		goto v
	}
	g = 1
f:
	if g != 0 {
		i = t
		goto d
	}
	D = 0
	E = 8973670
	if c == E {
		goto x
	}
	if c == 0 {
		goto y
	}
	r = c
	s = E
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if F != V {
		goto A
	}
	G = 1
	if F != 0 {
		r = r + G
		s = s + G
		goto z
	}
	h = 1
g:
	if h != 0 {
		i = D
		goto d
	}
	H = 0
	if base.B2i32(l1 == H)|base.B2i32(l2 == H) != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if I == 0 {
		goto b
	}
	d = I
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if W != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	Y = Fn5079(m, X, l2)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto h
	}
	K = d
C:
	m.StepsLeft = a - 1
	Z = Fn6033(m, 15)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn5893(m, l0, 1714, K, Z, L, c, L)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = D
d:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
k:
	e = 1
	goto c
l:
	e = 0
	goto c
n:
	e = 0
	goto c
o:
	f = 1
	goto e
p:
	f = 0
	goto e
r:
	f = 0
	goto e
s:
	m.StepsLeft = a
	return 0
t:
	g = 1
	goto f
u:
	g = 0
	goto f
w:
	g = 0
	goto f
x:
	h = 1
	goto g
y:
	h = 0
	goto g
A:
	h = 0
	goto g
b:
	K = 0
	goto C
h:
	J = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if J != 0 {
		d = J
		goto B
	}
	goto b
	goto b
}
func Fn6063(m *base.Module, l0 int32) {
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
	Fn5534(m, k, l, r, 1, l0+384)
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
	Fn5534(m, c, c, c, 1, c)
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
func Fn6064(m *base.Module, l0 int32, l1 int32) {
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
		h = 8669693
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
	h = 8718081
n:
	a = h
a:
	d = 0
	*(*int32)(unsafe.Add(e, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(e, uint32(c))) = a
	m.StepsLeft = b - 1
	Fn6065(m, l0, 8, l1, f, d, d, d, d, 9048604, c)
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
	a = 8619413
	goto a
bo:
	a = 8400753
	goto a
bn:
	a = 8680400
	goto a
bm:
	a = 8680429
	goto a
bl:
	a = 8627969
	goto a
bk:
	a = 8770411
	goto a
bj:
	a = 8765196
	goto a
bi:
	a = 8457584
	goto a
bh:
	a = 8537315
	goto a
bg:
	a = 8620842
	goto a
bf:
	a = 8423480
	goto a
be:
	a = 8537393
	goto a
bd:
	a = 8537120
	goto a
bc:
	a = 8535879
	goto a
bb:
	a = 8391907
	goto a
ba:
	a = 8629092
	goto a
a9:
	a = 8423855
	goto a
a8:
	a = 8478919
	goto a
a7:
	a = 8629725
	goto a
a6:
	a = 8614681
	goto a
a5:
	a = 8714956
	goto a
a4:
	a = 8695888
	goto a
a3:
	a = 8757966
	goto a
a2:
	a = 8478044
	goto a
a1:
	a = 8586621
	goto a
a0:
	a = 8761222
	goto a
aZ:
	a = 8390645
	goto a
aY:
	a = 8394728
	goto a
aX:
	a = 8762652
	goto a
aW:
	a = 8738460
	goto a
aV:
	a = 8739902
	goto a
aU:
	a = 8711658
	goto a
aT:
	a = 8535531
	goto a
aS:
	a = 8394459
	goto a
aR:
	a = 8738484
	goto a
aQ:
	a = 8614608
	goto a
aP:
	a = 8646240
	goto a
aO:
	a = 8637222
	goto a
aN:
	a = 8496209
	goto a
aM:
	a = 8506957
	goto a
aL:
	a = 8394854
	goto a
aK:
	a = 8535168
	goto a
aJ:
	a = 8622074
	goto a
aI:
	a = 8477992
	goto a
aH:
	a = 8715399
	goto a
aG:
	a = 8478165
	goto a
aF:
	a = 8470286
	goto a
aE:
	a = 8536582
	goto a
aD:
	a = 8786806
	goto a
aC:
	a = 8503296
	goto a
aB:
	a = 8781836
	goto a
aA:
	a = 8393506
	goto a
az:
	a = 8718272
	goto a
ay:
	a = 8529831
	goto a
ax:
	a = 8711279
	goto a
aw:
	a = 8783341
	goto a
av:
	a = 8538436
	goto a
q:
	a = 8545525
	goto a
y:
	a = 8655851
	goto a
at:
	a = 8391938
	goto a
as:
	a = 8510417
	goto a
d:
	a = 8443174
	goto a
ar:
	a = 8787071
	goto a
af:
	a = 8655512
	goto a
aq:
	a = 8646339
	goto a
ap:
	a = 8593987
	goto a
ak:
	a = 8628688
	goto a
aj:
	a = 8787893
	goto a
m:
	a = 8443443
	goto a
l:
	a = 8390665
	goto a
ac:
	a = 9011068
	goto a
ad:
	a = 8703542
	goto a
z:
	a = 9025745
	goto a
A:
	a = 9014077
	goto a
ab:
	a = 9013054
	goto a
aa:
	a = 8744502
	goto a
S:
	a = 8765374
	goto a
v:
	a = 9013071
	goto a
ag:
	a = 8696688
	goto a
P:
	a = 8764912
	goto a
O:
	a = 8773235
	goto a
Q:
	a = 8772100
	goto a
ao:
	a = 8764544
	goto a
R:
	a = 8455822
	goto a
au:
	a = 8455962
	goto a
ah:
	a = 8764837
	goto a
Z:
	a = 9013041
	goto a
u:
	a = 8455901
	goto a
N:
	a = 8764991
	goto a
M:
	a = 8765029
	goto a
W:
	a = 8764874
	goto a
L:
	a = 8764951
	goto a
K:
	a = 8587081
	goto a
V:
	a = 8587041
	goto a
J:
	a = 8586999
	goto a
an:
	a = 8755946
	goto a
ai:
	a = 8773119
	goto a
I:
	a = 8587542
	goto a
H:
	a = 8687224
	goto a
U:
	a = 8704097
	goto a
G:
	a = 8702785
	goto a
ae:
	a = 8987357
	goto a
Y:
	a = 8648070
	goto a
X:
	a = 8648221
	goto a
T:
	a = 8440136
	goto a
F:
	a = 8765094
	goto a
E:
	a = 8765064
	goto a
C:
	a = 8500195
	goto a
D:
	a = 8765170
	goto a
al:
	a = 8455859
	goto a
B:
	a = 8765141
	goto a
am:
	a = 8561123
	goto a
x:
	a = 9013096
	goto a
w:
	a = 8703200
	goto a
t:
	a = 8644477
	goto a
s:
	a = 8644447
	goto a
r:
	a = 8443388
	goto a
j:
	a = 8536918
	goto a
p:
	a = 8670654
	goto a
o:
	a = 8669728
	goto a
bq:
	m.StepsLeft = b
	return
}
func Fn6172(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, e, c, f, g, h int32
	if l0 == 0 {
		m.StepsLeft = b
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		if l0 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 74000869
			d = l1 & 256
			*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(d)>>8) == 0)
			if d != 0 {
				j = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(j)+72)) = 2862
			} else {
			}
			if l1&524288 == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
				if e == 0 {
				} else {
					m.StepsLeft = b - 1
					Fn5553(m, e, 0)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 133921791
	f = int32(uint32(l1) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f & c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l1)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l1)>>4) & c
	g = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = f&6 | int32(uint32(l1)>>24)&g
	h = l1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(h)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(h)>>(uint(g)%32)) & c
	m.StepsLeft = b
	return
}
func Fn6184(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6188(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6198(m *base.Module, l0 int32) {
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
	Fn1415(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8665296
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8431043
	m.StepsLeft = a - 1
	Fn1418(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8948801
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8594691
	m.StepsLeft = a - 1
	Fn1418(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[43]))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8594730
	m.StepsLeft = a - 1
	Fn1418(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8782889
	*(*int32)(unsafe.Add(b, uint32(c))) = 8495005
	m.StepsLeft = a - 1
	Fn1418(m, 2, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1417(m)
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
func Fn6202(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[37]))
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
	i = Fn5076(m, 8739208)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	m.StepsLeft = b - 1
	l = Fn5076(m, 8619845)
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
func Fn6208(m *base.Module, l0 int32) int32 {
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
	Fn4984(m, c)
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
	Fn5452(m, i)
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
	Fn4984(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn4616(m, j)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5029(m, s)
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
func Fn6213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var f, a, d, e, g, h, i int32
	f = m.G0
	a = f - 48
	m.G0 = a
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l1)+36))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(a)+20)) = l3
	*(*int32)(unsafe.Add(c, uint32(a)+16)) = l2
	m.StepsLeft = b - 1
	Fn24279(m, 0, l0, 8801252, a+16)
	c = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	m.G0 = a + 48
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(c, uint32(a))) = l2
	m.StepsLeft = b - 1
	Fn24279(m, 0, 2, 8527702, a)
	c = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
d:
	*(*int32)(unsafe.Add(c, uint32(a)+40)) = l3
	*(*int32)(unsafe.Add(c, uint32(a)+36)) = e
	*(*int32)(unsafe.Add(c, uint32(a)+32)) = l2
	m.StepsLeft = b - 1
	Fn24279(m, 0, l0, 8801275, a+32)
	c = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
}
func Fn6378(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn6411(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, k, c, l, n, o, h, d, p, e, q, i, j int32
	f = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = f
	m.StepsLeft = b - 1
	g = Fn11769(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = g
	if g != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	h = o
	d = f
c:
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11771(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = e
	q = *(*int32)(unsafe.Add(a, _consts[44]))
	i = base.B2i32(q != e)
	j = e
e:
	*(*int32)(unsafe.Add(a, _consts[46])) = base.B2i32(j != 0) & i
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	c = Fn6247(m, 3103, 3104)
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
	*(*int32)(unsafe.Add(a, _consts[44])) = c
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	h = c
	d = n
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3108
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 3107
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3105
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3106
	goto g
d:
	i = 1
	j = d
	goto e
}
func Fn6420(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, i, e, j, k, l, n, o, c int32
	d = *(*int32)(unsafe.Add(a, _consts[44]))
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[47])) = l0
	f = *(*int32)(unsafe.Add(a, uint32(d)+48))
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	h = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Fn6254(m, h, 3114)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	if l0 < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	goto c
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6249(m, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn6278(m, k, 3115)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	Fn11771(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = c
	*(*int32)(unsafe.Add(a, _consts[44])) = c
	*(*int32)(unsafe.Add(a, _consts[45])) = c
	m.StepsLeft = b
	return
}
func Fn6496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn6442(m, 0)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8680583)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11755(m, 3, 524291, f, f)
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
	q = Fn6495(m, l0, l1, l2, g, c+12)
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
	Fn6446(m, h)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8680583)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 3, 108, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6531(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, c, f, l, n, o, p, d, i, q, j, r, k, s, g int32
	e = 0
	if l1 < e {
		g = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = int32(uint32(l1) >> 5)
	if h <= c {
		goto c
	}
d:
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = r + c<<2
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = int32(int64(s) | int64(j<<(uint(l1)%32)))
	g = j
a:
	m.StepsLeft = b
	return g
c:
	f = c + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l <= c {
		goto e
	}
	d = h
f:
	if c < d {
		goto b
	}
	i = (f - d) << 2
	if i == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryFill(m, q+d<<2, int32(0), i)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto d
e:
	m.StepsLeft = b - 1
	n = Fn6514(m, l0, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	if n == 0 {
		g = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = p
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn6639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var q, b, i, d, j, e, f, k, l, r, s int32
	var n, g, o, h, p int64
	q = m.G0
	b = q - 16
	m.G0 = b
	n = base.I64_extend_i32_s(l1)
	if 0 <= l1 {
		i = 8
		g = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			d = i - 1
			*(*uint8)(unsafe.Add(c, uint32(d+(b+8)))) = uint8(g)
			o = int64(uint64(g) >> 8)
			if o != 0 {
				i = d
				g = o
				continue
			}
			break
			break
		}
		f = d
		k = 2
	} else {
		j = 8
		h = 0 - n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = j - 1
			*(*uint8)(unsafe.Add(c, uint32(e+(b+8)))) = uint8(h)
			p = int64(uint64(h) >> 8)
			if base.B2i32(p == 0) == 0 {
				j = e
				h = p
				continue
			}
			break
			break
		}
		f = e
		k = 258
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = k
	l = 8
	m.StepsLeft = a - 1
	r = Fn6429(m, l0, b+l+f, l-f)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return r
}
func Fn6737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, r, c, s, t, d, k, e, l, f, u, n, o, g, h, v int32
	var p, w, q, x, y, z, i int32
	j = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	m.StepsLeft = a - 1
	s = Fn6738(m, l0, l1, c+12, j, 4)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		i = j
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(k) <= uint32(d) {
		goto d
	}
	h = d
e:
	if uint32(k) <= uint32(h) {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(y+h))) = uint8(z)
	i = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d == 0 {
		g = e
		goto c
	}
	l = d
	f = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if u == 0 {
		g = f
		goto c
	}
	n = 1
	o = l - n
	if o != 0 {
		l = o
		f = f + n
		goto g
	}
	g = d + e
c:
	h = g - e
	goto e
f:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, p, 8649460)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11755(m, 15, 128, q, q)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = p
	goto b
}
func Fn6823(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, j, e, k, l, f, n, o, p int32
	m.StepsLeft = a - 1
	c = Fn11758(m, 40, 9076928, 0)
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
	d = Fn6267(m, 0)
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
	*(*int32)(unsafe.Add(b, uint32(c))) = 57158288
	f = *(*int32)(unsafe.Add(b, _consts[49]))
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
	Fn6824(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8743049)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 37, 524303, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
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
func Fn6866(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, f, e, i, j, k, g, l, n, o, d int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	f = -1
	if l1 == 0 {
		d = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(30 < uint32(e))|int32(1)<<(uint(e)%32)&706998271 != 0 {
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	i = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	g = Fn6831(m, b+12, j, k, i|4096, 8192)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g < 0 {
		d = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = o
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return d
b:
	m.StepsLeft = c
	return 0
}
func Fn6885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, l, n, e, o, f, p, q, r, g, s, t, u int32
	var v, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != 0 {
		f = c
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	d = Fn8279(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = d
	if d != 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8431647)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 524294, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	g = Fn8284(m, q, f, r, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g|c != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	u = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn8280(m, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = h
	i = h
e:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 1
d:
	i = base.B2i32(g != 0)
	goto e
}
func Fn6905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, c, j, v, k, f, l, w, n, o, g, x, y, p, h int32
	var q, z, r, s, i, A, B, t, C, D, E, F, G, d int32
	e = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	j = -1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	v = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if v == e {
		goto e
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k == 0 {
		goto c
	}
	f = l0
	l = k
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn24546(m, 8626659, l)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto g
	}
	n = f + 20
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o != 0 {
		f = n
		l = o
		goto f
	}
c:
	g = 0
h:
	if g == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn6719(m, g, c+12)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		d = e
		goto a
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p == 0 {
		goto d
	}
	h = l0
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	z = Fn24546(m, 8586541, q)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		goto j
	}
	r = h + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		h = r
		q = s
		goto i
	}
d:
	i = 0
k:
	if i == 0 {
		d = e
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn6719(m, i, c+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(t))) = C
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = D
	E = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	m.StepsLeft = a - 1
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = F
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	d = 1
	goto a
g:
	g = f
	goto h
b:
	m.StepsLeft = a
	return 0
j:
	i = h
	goto k
}
func Fn6978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = Fn6516(m, k, l2)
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
	q = Fn6516(m, p, l3)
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
	u = Fn6516(m, t, 57121464)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8502716)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786690, e, e)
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
func Fn6996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, fh, b0, fi, c, T, U, fj, fk, n, o, h, aZ, a0, b1, b2 int32
	var x, y, b3, b4, a1, b5, b6, a2, b7, b8, b9, ca, cb, a3, fl, cc int32
	var cd, a4, ce, a5, cf, cg, ch, ci, cj, V, ck, fm, W, cl, cm, a6 int32
	var a7, X, cn, co, fn, Y, cp, cq, fo, Z, cr, cs, ct, cu, z, cv int32
	var fp, aa, cw, a8, a9, ab, cx, cy, fq, ac, cz, cA, fr, ad, cB, cC int32
	var cD, A, ba, fs, bb, cE, ft, d, ae, af, fu, fv, p, q, i, bc int32
	var bd, cF, cG, B, C, cH, cI, be, cJ, cK, bf, cL, cM, cN, cO, cP int32
	var bg, fw, cQ, cR, bh, cS, bi, cT, cU, cV, cW, cX, ag, cY, fx, ah int32
	var cZ, c0, bj, bk, ai, c1, c2, fy, aj, c3, c4, fz, ak, c5, c6, c7 int32
	var c8, D, c9, fA, al, da, bl, bm, am, db, dc, fB, an, dd, de, fC int32
	var ao, df, dg, dh, E, bn, fD, bo, di, fE, e, ap, aq, fF, fG, r int32
	var s, j, bp, bq, dj, dk, F, G, dl, dm, br, dn, do, bs, dp, dq int32
	var dr, ds, dt, bt, fH, du, dv, bu, dw, bv, dx, dy, dz, dA, dB, ar int32
	var dC, fI, as, dD, dE, bw, bx, at, dF, dG, fJ, au, dH, dI, fK, av int32
	var dJ, dK, dL, dM, H, dN, fL, aw, dO, by, bz, ax, dP, dQ, fM, ay int32
	var dR, dS, fN, az, dT, dU, dV, I, bA, fO, bB, dW, fP, f, aA, aB int32
	var fQ, fR, t, u, k, bC, bD, dX, dY, J, K, dZ, d0, bE, d1, d2 int32
	var bF, d3, d4, d5, d6, d7, bG, fS, d8, d9, bH, ea, bI, eb, ec, ed int32
	var ee, ef, aC, eg, fT, aD, eh, ei, bJ, bK, aE, ej, ek, fU, aF, el int32
	var em, fV, aG, en, eo, ep, eq, L, er, fW, aH, es, bL, bM, aI, et int32
	var eu, fX, aJ, ev, ew, fY, aK, ex, ey, ez, N, bN, aL, fZ, eA, f0 int32
	var g, aM, aN, f1, f2, v, w, l, bO, bP, eB, eC, O, P, eD, eE int32
	var bQ, eF, eG, bR, eH, eI, eJ, eK, eL, bS, f3, eM, eN, bT, eO, bU int32
	var eP, eQ, eR, eS, eT, aO, eU, f4, aP, eV, eW, bV, bW, aQ, eX, eY int32
	var f5, aR, eZ, e0, f6, aS, e1, e2, e3, e4, Q, e5, f7, aT, e6, bX int32
	var bY, aU, e7, e8, f8, aV, e9, fa, f9, aW, fb, fc, fd, R, bZ, fe int32
	var S, ff, ga, fg, aX, gb, gc, gd, ge int32
	aY = 0
	fh = 57158840
	if l0 != 0 {
		goto r
	}
	b0 = aY
s:
	if b0 == 0 {
		goto t
	}
	fi = m.G0
	c = fi - 16
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, _consts[51]))
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if fj&4 == 0 {
		goto u
	}
v:
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < o {
		goto w
	}
	h = o
x:
	if h <= 0 {
		V = aY
		goto y
	}
	aZ = U
	a0 = T
	b1 = h
	b2 = aY
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aZ)))
	y = *(*int32)(unsafe.Add(a, uint32(a0)))
	b3 = x ^ y
	b4 = 31
	a1 = (x - y ^ y | b3 ^ x) >> (uint(b4) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	b5 = -1
	b6 = a1 ^ b5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b6
	a2 = (y ^ (x ^ (y - x) | b3)) >> (uint(b4) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	b7 = a2 ^ b5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	b8 = 1
	b9 = b7&(a1|b2&b6) | a2&b8
	ca = 4
	cb = b1 - b8
	if cb != 0 {
		aZ = aZ + ca
		a0 = a0 + ca
		b1 = cb
		b2 = b9
		goto z
	}
	V = b9
y:
	if n <= o {
		z = V
		goto h
	}
	ck = n - h
	if ck&1 != 0 {
		goto A
	}
	a6 = V
	a7 = h
B:
	if ck == 1 {
		z = a6
		goto h
	}
	X = U + a7<<2
	cn = n - a7
	co = a6
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(X)))
	if fn != 0 {
		goto D
	}
	Y = -1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	cp = -1
	cq = Y ^ cp
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	fo = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if fo != 0 {
		goto F
	}
	Z = cp
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	cr = Z ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cr
	cs = 1
	ct = cr&cs | Z&(cq&cs|co&Y)
	cu = cn - 2
	if cu != 0 {
		X = X + 8
		cn = cu
		co = ct
		goto C
	}
	z = ct
h:
	if o <= n {
		A = z
		goto a
	}
	cv = o - h
	if cv&1 != 0 {
		goto H
	}
	a8 = h
	a9 = z
I:
	if cv == 1 {
		A = a9
		goto a
	}
	ab = T + a8<<2
	cx = o - a8
	cy = a9
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fq != 0 {
		goto K
	}
	ac = -1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	cz = -1
	cA = ac ^ cz
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cA
	fr = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if fr != 0 {
		goto M
	}
	ad = cz
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	cB = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cB
	cC = cB | ad&(cA|cy&ac)
	cD = cx - 2
	if cD != 0 {
		ab = ab + 8
		cx = cD
		cy = cC
		goto J
	}
	A = cC
a:
	ba = A
i:
	if ba == 0 {
		S = 3226
		goto b
	}
	fs = 57158860
	bb = 0
	if l0 != 0 {
		goto O
	}
	cE = bb
P:
	if cE == 0 {
		goto Q
	}
	ft = m.G0
	d = ft - 16
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, _consts[54]))
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if fu&4 == 0 {
		goto R
	}
S:
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p < q {
		goto T
	}
	i = q
U:
	if i <= 0 {
		ag = bb
		goto V
	}
	bc = af
	bd = ae
	cF = i
	cG = bb
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(bc)))
	C = *(*int32)(unsafe.Add(a, uint32(bd)))
	cH = B ^ C
	cI = 31
	be = (B - C ^ C | cH ^ B) >> (uint(cI) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = be
	cJ = -1
	cK = be ^ cJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cK
	bf = (C ^ (B ^ (C - B) | cH)) >> (uint(cI) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	cL = bf ^ cJ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cL
	cM = 1
	cN = cL&(be|cG&cK) | bf&cM
	cO = 4
	cP = cF - cM
	if cP != 0 {
		bc = bc + cO
		bd = bd + cO
		cF = cP
		cG = cN
		goto W
	}
	ag = cN
V:
	if p <= q {
		D = ag
		goto j
	}
	cY = p - i
	if cY&1 != 0 {
		goto X
	}
	bj = ag
	bk = i
Y:
	if cY == 1 {
		D = bj
		goto j
	}
	ai = af + bk<<2
	c1 = p - bk
	c2 = bj
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fy != 0 {
		goto aa
	}
	aj = -1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	c3 = -1
	c4 = aj ^ c3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c4
	fz = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if fz != 0 {
		goto ac
	}
	ak = c3
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	c5 = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c5
	c6 = 1
	c7 = c5&c6 | ak&(c4&c6|c2&aj)
	c8 = c1 - 2
	if c8 != 0 {
		ai = ai + 8
		c1 = c8
		c2 = c7
		goto Z
	}
	D = c7
j:
	if q <= p {
		E = D
		goto c
	}
	c9 = q - i
	if c9&1 != 0 {
		goto ae
	}
	bl = i
	bm = D
af:
	if c9 == 1 {
		E = bm
		goto c
	}
	am = ae + bl<<2
	db = q - bl
	dc = bm
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(am)))
	if fB != 0 {
		goto ah
	}
	an = -1
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	dd = -1
	de = an ^ dd
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = de
	fC = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if fC != 0 {
		goto aj
	}
	ao = dd
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	df = ao ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = df
	dg = df | ao&(de|dc&an)
	dh = db - 2
	if dh != 0 {
		am = am + 8
		db = dh
		dc = dg
		goto ag
	}
	E = dg
c:
	bn = E
k:
	if bn == 0 {
		S = 3227
		goto b
	}
	fD = 57158880
	bo = 0
	if l0 != 0 {
		goto al
	}
	di = bo
am:
	if di == 0 {
		goto an
	}
	fE = m.G0
	e = fE - 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, _consts[57]))
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if fF&4 == 0 {
		goto ao
	}
ap:
	r = *(*int32)(unsafe.Add(a, _consts[59]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < s {
		goto aq
	}
	j = s
ar:
	if j <= 0 {
		ar = bo
		goto as
	}
	bp = aq
	bq = ap
	dj = j
	dk = bo
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(bp)))
	G = *(*int32)(unsafe.Add(a, uint32(bq)))
	dl = F ^ G
	dm = 31
	br = (F - G ^ G | dl ^ F) >> (uint(dm) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = br
	dn = -1
	do = br ^ dn
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = do
	bs = (G ^ (F ^ (G - F) | dl)) >> (uint(dm) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bs
	dp = bs ^ dn
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dp
	dq = 1
	dr = dp&(br|dk&do) | bs&dq
	ds = 4
	dt = dj - dq
	if dt != 0 {
		bp = bp + ds
		bq = bq + ds
		dj = dt
		dk = dr
		goto at
	}
	ar = dr
as:
	if r <= s {
		H = ar
		goto l
	}
	dC = r - j
	if dC&1 != 0 {
		goto au
	}
	bw = ar
	bx = j
av:
	if dC == 1 {
		H = bw
		goto l
	}
	at = aq + bx<<2
	dF = r - bx
	dG = bw
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if fJ != 0 {
		goto ax
	}
	au = -1
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	dH = -1
	dI = au ^ dH
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dI
	fK = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if fK != 0 {
		goto az
	}
	av = dH
aA:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	dJ = av ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dJ
	dK = 1
	dL = dJ&dK | av&(dI&dK|dG&au)
	dM = dF - 2
	if dM != 0 {
		at = at + 8
		dF = dM
		dG = dL
		goto aw
	}
	H = dL
l:
	if s <= r {
		I = H
		goto d
	}
	dN = s - j
	if dN&1 != 0 {
		goto aB
	}
	by = j
	bz = H
aC:
	if dN == 1 {
		I = bz
		goto d
	}
	ax = ap + by<<2
	dP = s - by
	dQ = bz
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fM != 0 {
		goto aE
	}
	ay = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	dR = -1
	dS = ay ^ dR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dS
	fN = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if fN != 0 {
		goto aG
	}
	az = dR
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = az
	dT = az ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dT
	dU = dT | az&(dS|dQ&ay)
	dV = dP - 2
	if dV != 0 {
		ax = ax + 8
		dP = dV
		dQ = dU
		goto aD
	}
	I = dU
d:
	bA = I
m:
	if bA == 0 {
		S = 3228
		goto b
	}
	fO = 57158900
	bB = 0
	if l0 != 0 {
		goto aI
	}
	dW = bB
aJ:
	if dW == 0 {
		goto aK
	}
	fP = m.G0
	f = fP - 16
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, _consts[60]))
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if fQ&4 == 0 {
		goto aL
	}
aM:
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t < u {
		goto aN
	}
	k = u
aO:
	if k <= 0 {
		aC = bB
		goto aP
	}
	bC = aB
	bD = aA
	dX = k
	dY = bB
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(bC)))
	K = *(*int32)(unsafe.Add(a, uint32(bD)))
	dZ = J ^ K
	d0 = 31
	bE = (J - K ^ K | dZ ^ J) >> (uint(d0) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bE
	d1 = -1
	d2 = bE ^ d1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d2
	bF = (K ^ (J ^ (K - J) | dZ)) >> (uint(d0) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bF
	d3 = bF ^ d1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d3
	d4 = 1
	d5 = d3&(bE|dY&d2) | bF&d4
	d6 = 4
	d7 = dX - d4
	if d7 != 0 {
		bC = bC + d6
		bD = bD + d6
		dX = d7
		dY = d5
		goto aQ
	}
	aC = d5
aP:
	if t <= u {
		L = aC
		goto n
	}
	eg = t - k
	if eg&1 != 0 {
		goto aR
	}
	bJ = aC
	bK = k
aS:
	if eg == 1 {
		L = bJ
		goto n
	}
	aE = aB + bK<<2
	ej = t - bK
	ek = bJ
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fU != 0 {
		goto aU
	}
	aF = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	el = -1
	em = aF ^ el
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = em
	fV = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if fV != 0 {
		goto aW
	}
	aG = el
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG
	en = aG ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = en
	eo = 1
	ep = en&eo | aG&(em&eo|ek&aF)
	eq = ej - 2
	if eq != 0 {
		aE = aE + 8
		ej = eq
		ek = ep
		goto aT
	}
	L = ep
n:
	if u <= t {
		N = L
		goto e
	}
	er = u - k
	if er&1 != 0 {
		goto aY
	}
	bL = k
	bM = L
aZ:
	if er == 1 {
		N = bM
		goto e
	}
	aI = aA + bL<<2
	et = u - bL
	eu = bM
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if fX != 0 {
		goto a1
	}
	aJ = -1
a2:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ
	ev = -1
	ew = aJ ^ ev
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ew
	fY = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if fY != 0 {
		goto a3
	}
	aK = ev
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK
	ex = aK ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ex
	ey = ex | aK&(ew|eu&aJ)
	ez = et - 2
	if ez != 0 {
		aI = aI + 8
		et = ez
		eu = ey
		goto a0
	}
	N = ey
e:
	bN = N
o:
	if bN == 0 {
		S = 3229
		goto b
	}
	aL = 0
	fZ = 57158920
	if l0 != 0 {
		goto a5
	}
	eA = aL
a6:
	if eA == 0 {
		goto a7
	}
	f0 = m.G0
	g = f0 - 16
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, _consts[63]))
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if f1&4 == 0 {
		goto a8
	}
a9:
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v < w {
		goto ba
	}
	l = w
bb:
	if l <= 0 {
		aO = aL
		goto bc
	}
	bO = aN
	bP = aM
	eB = l
	eC = aL
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(bO)))
	P = *(*int32)(unsafe.Add(a, uint32(bP)))
	eD = O ^ P
	eE = 31
	bQ = (O - P ^ P | eD ^ O) >> (uint(eE) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bQ
	eF = -1
	eG = bQ ^ eF
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eG
	bR = (P ^ (O ^ (P - O) | eD)) >> (uint(eE) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bR
	eH = bR ^ eF
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eH
	eI = 1
	eJ = eH&(bQ|eC&eG) | bR&eI
	eK = 4
	eL = eB - eI
	if eL != 0 {
		bO = bO + eK
		bP = bP + eK
		eB = eL
		eC = eJ
		goto bd
	}
	aO = eJ
bc:
	if v <= w {
		Q = aO
		goto p
	}
	eU = v - l
	if eU&1 != 0 {
		goto be
	}
	bV = aO
	bW = l
bf:
	if eU == 1 {
		Q = bV
		goto p
	}
	aQ = aN + bW<<2
	eX = v - bW
	eY = bV
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if f5 != 0 {
		goto bh
	}
	aR = -1
bi:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	eZ = -1
	e0 = aR ^ eZ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e0
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if f6 != 0 {
		goto bj
	}
	aS = eZ
bk:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aS
	e1 = aS ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e1
	e2 = 1
	e3 = e1&e2 | aS&(e0&e2|eY&aR)
	e4 = eX - 2
	if e4 != 0 {
		aQ = aQ + 8
		eX = e4
		eY = e3
		goto bg
	}
	Q = e3
p:
	if w <= v {
		R = Q
		goto f
	}
	e5 = w - l
	if e5&1 != 0 {
		goto bl
	}
	bX = l
	bY = Q
bm:
	if e5 == 1 {
		R = bY
		goto f
	}
	aU = aM + bX<<2
	e7 = w - bX
	e8 = bY
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if f8 != 0 {
		goto bo
	}
	aV = -1
bp:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aV
	e9 = -1
	fa = aV ^ e9
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fa
	f9 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if f9 != 0 {
		goto bq
	}
	aW = e9
br:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aW
	fb = aW ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fb
	fc = fb | aW&(fa|e8&aV)
	fd = e7 - 2
	if fd != 0 {
		aU = aU + 8
		e7 = fd
		e8 = fc
		goto bn
	}
	R = fc
f:
	bZ = R
q:
	if bZ != 0 {
		goto bs
	}
	fe = 3230
bt:
	S = fe
b:
	if S != 0 {
		goto bu
	}
	ff = 57159268
bv:
	if l3 == 0 {
		goto bw
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	fg = ga
bx:
	m.StepsLeft = b - 1
	aX = Fn8064(m, fg, 0, ff)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto g
	}
	if aX != 0 {
		goto by
	}
bz:
	m.StepsLeft = b
	return 0
r:
	b0 = fh
	goto s
t:
	ba = base.B2i32(l0 == 0) - 0
	goto i
bA:
	a3 = *(*int32)(unsafe.Add(a, _consts[53]))
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = a3 - fl
	if cc != 0 {
		A = cc
		goto a
	}
	cd = a3<<2 - 4
	a4 = cd + T
	ce = a3 + 1
	a5 = U + cd
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = ce - 1
	if cf <= 0 {
		goto bC
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	ch = *(*int32)(unsafe.Add(a, uint32(a5)))
	ci = 4
	if ch == cg {
		a4 = a4 - ci
		ce = cf
		a5 = a5 - ci
		goto bB
	}
	if uint32(cg) < uint32(ch) {
		goto bD
	}
	cj = -1
bE:
	A = cj
	goto a
u:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fk&4 == 0 {
		goto bA
	}
	goto v
w:
	h = n
	goto x
bC:
	ba = 0
	goto i
bD:
	cj = 1
	goto bE
A:
	fm = *(*int32)(unsafe.Add(a, uint32(U+h<<2)))
	if fm != 0 {
		goto bF
	}
	W = -1
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	cl = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	cm = 1
	a6 = cl&cm | W&V
	a7 = h + cm
	goto B
bF:
	W = 0
	goto bG
D:
	Y = 0
	goto E
F:
	Z = 0
	goto G
H:
	fp = *(*int32)(unsafe.Add(a, uint32(T+h<<2)))
	if fp != 0 {
		goto bH
	}
	aa = -1
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	cw = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	a8 = h + 1
	a9 = cw | aa&z
	goto I
bH:
	aa = 0
	goto bI
K:
	ac = 0
	goto L
M:
	ad = 0
	goto N
O:
	cE = fs
	goto P
Q:
	bn = base.B2i32(l0 == 0) - 0
	goto k
bJ:
	bg = *(*int32)(unsafe.Add(a, _consts[56]))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = bg - fw
	if cQ != 0 {
		E = cQ
		goto c
	}
	cR = bg<<2 - 4
	bh = cR + ae
	cS = bg + 1
	bi = af + cR
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = cS - 1
	if cT <= 0 {
		goto bL
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bh)))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)))
	cW = 4
	if cV == cU {
		bh = bh - cW
		cS = cT
		bi = bi - cW
		goto bK
	}
	if uint32(cU) < uint32(cV) {
		goto bM
	}
	cX = -1
bN:
	E = cX
	goto c
R:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fv&4 == 0 {
		goto bJ
	}
	goto S
T:
	i = p
	goto U
bL:
	bn = 0
	goto k
bM:
	cX = 1
	goto bN
X:
	fx = *(*int32)(unsafe.Add(a, uint32(af+i<<2)))
	if fx != 0 {
		goto bO
	}
	ah = -1
bP:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	cZ = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	c0 = 1
	bj = cZ&c0 | ah&ag
	bk = i + c0
	goto Y
bO:
	ah = 0
	goto bP
aa:
	aj = 0
	goto ab
ac:
	ak = 0
	goto ad
ae:
	fA = *(*int32)(unsafe.Add(a, uint32(ae+i<<2)))
	if fA != 0 {
		goto bQ
	}
	al = -1
bR:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = al
	da = al ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = da
	bl = i + 1
	bm = da | al&D
	goto af
bQ:
	al = 0
	goto bR
ah:
	an = 0
	goto ai
aj:
	ao = 0
	goto ak
al:
	di = fD
	goto am
an:
	bA = base.B2i32(l0 == 0) - 0
	goto m
bS:
	bt = *(*int32)(unsafe.Add(a, _consts[59]))
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	du = bt - fH
	if du != 0 {
		I = du
		goto d
	}
	dv = bt<<2 - 4
	bu = dv + ap
	dw = bt + 1
	bv = aq + dv
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = dw - 1
	if dx <= 0 {
		goto bU
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bu)))
	dz = *(*int32)(unsafe.Add(a, uint32(bv)))
	dA = 4
	if dz == dy {
		bu = bu - dA
		dw = dx
		bv = bv - dA
		goto bT
	}
	if uint32(dy) < uint32(dz) {
		goto bV
	}
	dB = -1
bW:
	I = dB
	goto d
ao:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fG&4 == 0 {
		goto bS
	}
	goto ap
aq:
	j = r
	goto ar
bU:
	bA = 0
	goto m
bV:
	dB = 1
	goto bW
au:
	fI = *(*int32)(unsafe.Add(a, uint32(aq+j<<2)))
	if fI != 0 {
		goto bX
	}
	as = -1
bY:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	dD = as ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dD
	dE = 1
	bw = dD&dE | as&ar
	bx = j + dE
	goto av
bX:
	as = 0
	goto bY
ax:
	au = 0
	goto ay
az:
	av = 0
	goto aA
aB:
	fL = *(*int32)(unsafe.Add(a, uint32(ap+j<<2)))
	if fL != 0 {
		goto bZ
	}
	aw = -1
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	dO = aw ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dO
	by = j + 1
	bz = dO | aw&H
	goto aC
bZ:
	aw = 0
	goto b0
aE:
	ay = 0
	goto aF
aG:
	az = 0
	goto aH
aI:
	dW = fO
	goto aJ
aK:
	bN = base.B2i32(l0 == 0) - 0
	goto o
b1:
	bG = *(*int32)(unsafe.Add(a, _consts[62]))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d8 = bG - fS
	if d8 != 0 {
		N = d8
		goto e
	}
	d9 = bG<<2 - 4
	bH = d9 + aA
	ea = bG + 1
	bI = aB + d9
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = ea - 1
	if eb <= 0 {
		goto b3
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bH)))
	ed = *(*int32)(unsafe.Add(a, uint32(bI)))
	ee = 4
	if ed == ec {
		bH = bH - ee
		ea = eb
		bI = bI - ee
		goto b2
	}
	if uint32(ec) < uint32(ed) {
		goto b4
	}
	ef = -1
b5:
	N = ef
	goto e
aL:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fR&4 == 0 {
		goto b1
	}
	goto aM
aN:
	k = t
	goto aO
b3:
	bN = 0
	goto o
b4:
	ef = 1
	goto b5
aR:
	fT = *(*int32)(unsafe.Add(a, uint32(aB+k<<2)))
	if fT != 0 {
		goto b6
	}
	aD = -1
b7:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	eh = aD ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eh
	ei = 1
	bJ = eh&ei | aD&aC
	bK = k + ei
	goto aS
b6:
	aD = 0
	goto b7
aU:
	aF = 0
	goto aV
aW:
	aG = 0
	goto aX
aY:
	fW = *(*int32)(unsafe.Add(a, uint32(aA+k<<2)))
	if fW != 0 {
		goto b8
	}
	aH = -1
b9:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	es = aH ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = es
	bL = k + 1
	bM = es | aH&L
	goto aZ
b8:
	aH = 0
	goto b9
a1:
	aJ = 0
	goto a2
a3:
	aK = 0
	goto a4
a5:
	eA = fZ
	goto a6
a7:
	bZ = base.B2i32(l0 == 0) - 0
	goto q
ca:
	bS = *(*int32)(unsafe.Add(a, _consts[65]))
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eM = bS - f3
	if eM != 0 {
		R = eM
		goto f
	}
	eN = bS<<2 - 4
	bT = eN + aM
	eO = bS + 1
	bU = aN + eN
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = eO - 1
	if eP <= 0 {
		goto cc
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	eR = *(*int32)(unsafe.Add(a, uint32(bU)))
	eS = 4
	if eR == eQ {
		bT = bT - eS
		eO = eP
		bU = bU - eS
		goto cb
	}
	if uint32(eQ) < uint32(eR) {
		goto cd
	}
	eT = -1
ce:
	R = eT
	goto f
a8:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f2&4 == 0 {
		goto ca
	}
	goto a9
ba:
	l = v
	goto bb
cc:
	bZ = 0
	goto q
cd:
	eT = 1
	goto ce
be:
	f4 = *(*int32)(unsafe.Add(a, uint32(aN+l<<2)))
	if f4 != 0 {
		goto cf
	}
	aP = -1
cg:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	eV = aP ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eV
	eW = 1
	bV = eV&eW | aP&aO
	bW = l + eW
	goto bf
cf:
	aP = 0
	goto cg
bh:
	aR = 0
	goto bi
bj:
	aS = 0
	goto bk
bl:
	f7 = *(*int32)(unsafe.Add(a, uint32(aM+l<<2)))
	if f7 != 0 {
		goto ch
	}
	aT = -1
ci:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aT
	e6 = aT ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e6
	bX = l + 1
	bY = e6 | aT&Q
	goto bm
ch:
	aT = 0
	goto ci
bo:
	aV = 0
	goto bp
bq:
	aW = 0
	goto br
bs:
	fe = aL
	goto bt
bu:
	ff = 57159040
	goto bv
bw:
	fg = 0
	goto bx
g:
	m.StepsLeft = b
	return 0
by:
	m.StepsLeft = b - 1
	gc = Fn8078(m, aX, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto g
	}
	if gc != 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn8065(m, aX)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto g
	}
	goto bz
cj:
	m.StepsLeft = b
	return aX
}
func Fn7143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, d, i, j, k, e, l, c, n, f int32
	if l0 == 0 {
		goto b
	}
	if base.B2i32(3 < uint32(l1))|l3 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn11758(m, 36, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	f = 0
e:
	m.StepsLeft = a
	return f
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
	Fn11754(m, 9076928, 0, 8435174)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 40, 786690, d, d)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8435174)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 40, 105, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	f = c
	goto e
}
func Fn7231(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn6279(m, q)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8494319)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11755(m, 59, 786690, p, p)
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
func Fn7372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, g, h, i, d, j, e, k, l int32
	m.StepsLeft = a - 1
	c = Fn11758(m, 84, 9076928, 0)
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
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	h = g&254 | l2&1
	*(*uint8)(unsafe.Add(b, uint32(c)+8)) = uint8(h)
	if uint32(l1) <= 3 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 1
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = l1
	if l3 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn6309(m, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d != 0 {
		goto g
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11761(m, e, 9076928, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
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
	i = *(*int32)(unsafe.Add(b, uint32(l1<<2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = i
	goto e
f:
	m.StepsLeft = a
	return c
g:
	m.StepsLeft = a
	return c
}
func Fn7445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn24536(m, l0, c+12, 10)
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
	n = Fn6592(m, l2, g)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8810458)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 13, h, i, i)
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
func Fn7538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, l, e, n, o, i, j, c, p, h, q, k, d int32
	f = 0
	m.StepsLeft = b - 1
	g = Fn7537(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if g == 0 {
		d = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		d = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	switch n {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	j = 0
	m.StepsLeft = b - 1
	c = Fn6267(m, j)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c == 0 {
		d = j
		goto a
	}
	switch l1 - 1 {
	case 0:
		h = 3496
		goto d
	case 1:
		goto g
	default:
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	d = c
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i != 0 {
		d = i
		goto a
	}
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o == 0 {
		goto c
	}
	d = f
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h != q {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	goto h
g:
	h = 3497
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto j
}
func Fn7655(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, j, k, c, d, l, n, o, p, q, r, e, s int32
	var t, u, v, w, x int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn6263(m, f)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn6278(m, h, 3567)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 0 < j {
		goto e
	}
b:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn6278(m, t, 3565)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11761(m, v, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = k
	d = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn7821(m, l)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+4)))
	m.StepsLeft = a - 1
	Fn6278(m, o, 3568)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+8)))
	m.StepsLeft = a - 1
	Fn6285(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = d + 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e < s {
		c = c + 16
		d = e
		goto f
	}
	goto b
	goto b
}
func Fn7683(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k, l, n, o, p, q int32
	_ = e
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn7655(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	Fn7698(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 0
	m.StepsLeft = a - 1
	Fn6291(m, 5, l0, l0+124)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+124)) = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	m.StepsLeft = a - 1
	Fn11761(m, o, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	e = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if g == 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	goto h
i:
	m.StepsLeft = a - 1
	Fn7593(m, d)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn6434(m, 12)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn24553(m, l2)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn6429(m, b, l2, n)
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8880927)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 524301, e, e)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6432(m, b)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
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
	Fn11754(m, 9076928, 0, 8880927)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 107, c, c)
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
	Fn11753(m)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8880927)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 34, 524301, d, d)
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
func Fn7733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn6640(m, f)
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
	i = 57174240
i:
	v = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	w = Fn8495(m, e, v, c+12)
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
		i = 57174248
		goto i
	}
	m.StepsLeft = a - 1
	Fn8502(m, 0, f, c+12)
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
func Fn7898(m *base.Module, l0 int32) int32 {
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
	f = Fn8593(m, l0, 8965518)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 57180832
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn8593(m, l0, 8947961)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		c = 57180840
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn8593(m, l0, 8939006)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = 57180848
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn8593(m, l0, 8946914)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = 57180856
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn8593(m, l0, 8957909)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = 57180864
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn8593(m, l0, 8947777)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = 57180872
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn8593(m, l0, 8938746)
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
	c = 57180880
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
func Fn7949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, h, b, i, e, j, k, f, g int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+132))
	d = a & 2
	if l2 != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(c, uint32(l1)+136))
	f = 1
	g = int32(uint32(k)>>(uint(f)%32)) & f
d:
	return g
b:
	if d == 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if h&4 == 0 {
		return 0
	}
e:
	if a&1 != 0 {
		goto f
	}
	b = 8256
	i = base.B2i32(a&b == b)
	if a&b == b {
		goto g
	}
	e = 4
h:
	if d|i != 0 {
		g = e
		goto d
	}
	if a&8 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+144)))
	if j&7 == 0 {
		goto a
	}
	return 5
f:
	return int32(uint32(a)>>4) & 1
g:
	e = 3
	goto h
a:
	return 0
c:
	return 1
}
func Fn8070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, i, j, e, k, l, f, g, n, o, h, p, q, r int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == c {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8398604)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 101, h, h)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8398604)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 16, 786689, e, e)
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
	if l0 == l1 {
		goto f
	}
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
d:
	f = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if base.B2i32(g == 0)|base.B2i32(f == g) != 0 {
		goto b
	}
	goto e
f:
	m.StepsLeft = a
	return 1
}
func Fn8093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, s, C, D, E, i, F, c, t, G, d, H, I, J, K int32
	var L, N, O, P, Q, R, f, u, S, v, j, T, g, k, h, l int32
	var w, n, x, U, V, o, p, y, q, W, X, r, Y, Z, z, A int32
	var aa int32
	e = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(B)+204))
	if s != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if E == 0 {
		goto h
	}
	if l3 != 0 {
		c = l3
		t = e
		goto c
	}
	m.StepsLeft = b - 1
	i = Fn6445(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i != 0 {
		c = i
		t = i
		goto c
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	C = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return C
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn6447(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6449(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		f = e
		goto b
	}
	m.StepsLeft = b - 1
	I = Fn6520(m, d, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		f = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	L = Fn6479(m, d, K, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Q = Fn6930(m, l1, l2, d, O, c, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = base.B2i32(Q != 0)
b:
	if c != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	Fn6446(m, t)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b
	return f
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = S - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(T+v<<2)))
	if uint32(j) <= uint32(g) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = j - g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - h
	l = 1
	w = (k - l) & 15
	if h&l == 0 {
		o = h
		p = w
		goto f
	}
	n = 1
	x = h - n
	if k&15 != n {
		o = x
		p = w - n
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	o = x
	p = 15
f:
	if j == g+l {
		goto e
	}
	y = o
	q = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto l
	}
	r = q - 1
m:
	if r != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	z = 15
o:
	A = y - 2
	if A != 0 {
		y = A
		q = z
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u - 1
	goto d
l:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	r = 15
	goto m
n:
	z = r - 1
	goto o
}
func Fn8117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, l, n, g, o, h, p, i, q, d, r, j, c, s, t int32
	var u, v, e, w, x int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k == 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	h = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(b, uint32(p)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	d = Fn6442(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	c = Fn6267(m, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if base.B2i32(d == j)|(base.B2i32(i == j)|base.B2i32(c == 0)) != 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn6475(m, 0, c, f, i, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = h
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = base.B2i32(base.B2i32(v == 0) == 0)
b:
	m.StepsLeft = a - 1
	Fn6513(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6446(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8630463)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 220, g, g)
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
d:
	m.StepsLeft = a
	return l1 ^ 1
}
func Fn8215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if n != 0 {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 2 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 3 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 4 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 5 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 6 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+68))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 7 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 8 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if n != 0 {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 2 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 3 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 4 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 5 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 6 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 7 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, x, y, z, A, B, C, e, D, E, k, l, n, f int32
	var o, F, p, g, h, i, G, q, H, I, r, s, t, j, u, J int32
	var K, L, N, d int32
	v = m.G0
	c = v - 96
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	x = Fn8255(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 6 {
		goto c
	}
d:
	C = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	e = Fn7249(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	k = Fn6279(m, E)
	b = m.M
	a = m.StepsLeft
	l = 0
	if l < k {
		goto e
	}
	n = l
f:
	if 8 <= uint32(n) {
		goto g
	}
h:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	z = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	A = Fn8255(m, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 912 {
		d = 0
		goto b
	}
	goto d
i:
	j = 0
	u = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if u == j {
		d = j
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	K = *(*int32)(unsafe.Add(b, uint32(J)+4))
	if K != 2 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = u
	m.StepsLeft = a - 1
	L = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
	goto b
e:
	n = k
	goto f
g:
	f = c + 48
	o = 0
	F = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	p = Fn6279(m, F)
	b = m.M
	a = m.StepsLeft
	if p <= o {
		goto j
	}
	if f|c != 0 {
		goto k
	}
l:
	t = 1
m:
	if t != 0 {
		goto i
	}
	goto h
j:
	t = 0
	goto m
k:
	g = f
	h = c
	i = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)+76))
	m.StepsLeft = a - 1
	q = Fn6280(m, G, i)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		goto o
	}
p:
	if c != 0 {
		goto q
	}
r:
	r = 4
	s = i + 1
	if p != s {
		g = g + r
		h = h + r
		i = s
		goto n
	}
	goto l
o:
	H = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(g))) = H
	goto p
q:
	I = *(*int32)(unsafe.Add(b, uint32(q)+8))
	*(*int32)(unsafe.Add(b, uint32(h))) = I
	goto r
}
func Fn8232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, l, e, n, f, g, o, c, p, q, h, r, s, t, i int32
	var u, v, w, x, y, j int32
	d = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	m.StepsLeft = a - 1
	k = Fn8255(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 408 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8493987)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 224, i, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	v = *(*int32)(unsafe.Add(b, uint32(l2)+32))
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if w == 1 {
		goto e
	}
	j = 0
f:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	e = Fn7250(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = -1
	if e == 0 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if g == 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)+24))
	c = o
b:
	if 0 <= c {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8493987)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 163, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+20)) = c
	m.StepsLeft = a - 1
	x = Fn8172(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = x
	goto f
}
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn8240(m, l, n, c+12, o)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, g, 8630748)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11755(m, 6, 134, h, h)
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
func Fn8330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, j, k, l, g, n, o, p, q, r, e, s, t, u int32
	var v, h, w, x, y, z, A, B, f int32
	_ = u
	c = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	d = *(*int32)(unsafe.Add(b, uint32(i)+24))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if j == c {
		goto d
	}
	if d == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	o = Fn7252(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = o
g:
	if e == 0 {
		f = c
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	m.StepsLeft = a - 1
	u = Fn8248(m, l1, t, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if h != 0 {
		goto h
	}
c:
	m.StepsLeft = a - 1
	y = Fn8254(m, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn7282(m, y)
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
e:
	m.StepsLeft = a - 1
	q = Fn7290(m, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
	goto g
d:
	if d != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8606653)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11755(m, 5, 107, g, g)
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
h:
	m.StepsLeft = a - 1
	w = Fn8235(m, l1, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = c
		goto b
	}
	goto c
	goto c
}
func Fn8425(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn8427(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11761(m, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11761(m, i, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn8274(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn11761(m, n, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	Fn8246(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	Fn8246(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	Fn6513(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, l0, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn8483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, c, v, j, k, e, h, w, x, y, d, l, z, n, i int32
	var A, o, p, q, r, B, C, D, E, s, F, t, f int32
	var G, H int64
	g = 0
	u = m.G0
	c = u - 224
	m.G0 = c
	if l0 == g {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = H
	if l0 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = v
e:
	if j <= 0 {
		f = g
		goto a
	}
	k = c + 4
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	if base.B2i32(l0 == h)|base.B2i32(e < h) != 0 {
		d = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= e {
		d = 0
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+e<<2)))
	d = y
b:
	if d == 0 {
		goto c
	}
	l = d + 4
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = 256
	i = z & n
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if i != A&n {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn6436(m, l, k)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto h
	}
	q = p
i:
	r = q
j:
	if r != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	D = Fn8473(m, B, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto k
	}
	if D == 0 {
		f = d
		goto a
	}
c:
	s = e + 1
	if l0 == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = F
m:
	if s < t {
		e = s
		goto f
	}
	f = 0
a:
	m.G0 = c + 224
	m.StepsLeft = b
	return f
d:
	j = -1
	goto e
g:
	if i != 0 {
		goto n
	}
	o = 1
o:
	r = o
	goto j
n:
	o = -1
	goto o
h:
	q = 0 - p
	goto i
k:
	m.StepsLeft = b
	return 0
l:
	t = -1
	goto m
}
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var b, d, l, n, o, p, q, e, c, f, g, h, r, s, t, i int32
	var u, j, v int32
	if l4&32768 == 0 {
		goto a
	}
	if uint32(l1) <= uint32(l3) {
		p = l0
		q = l1
		goto b
	}
	b = l0
	d = l1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(k, uint32(b))))
	if base.B2i32(l == 0)|base.B2i32(l4&16 != 0)&base.B2i32(l == 46) != 0 {
		p = b
		q = d
		goto b
	}
	n = 1
	o = d - n
	if uint32(l3) < uint32(o) {
		b = b + n
		d = o
		goto e
	}
	e = l0 + (l1 - l3)
	c = l3
c:
	f = 0
	if c == f {
		j = f
		goto d
	}
	g = e
	h = l2
	r = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(k, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(k, uint32(h))))
	if s == t {
		goto g
	}
	j = s - t
d:
	v = base.B2i32(j == 0)
h:
	m.StepsLeft = a
	return v
a:
	if l1 != l3 {
		v = 0
		goto h
	}
	e = l0
	c = l1
	goto c
b:
	if l3 != q {
		goto a
	}
	e = p
	c = l3
	goto c
g:
	i = 1
	u = r - i
	if u != 0 {
		g = g + i
		h = h + i
		r = u
		goto f
	}
	j = f
	goto d
}
func Fn8533(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, k, l, e, n, f, o, p, g, h, i, b int32
	d = 0
	m.StepsLeft = c - 1
	j = Fn11772(m, 57626376, 4008)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = c
		return 0
	}
	if j == 0 {
		b = d
	} else {
		l = *(*int32)(unsafe.Add(a, _consts[67]))
		if l == 0 {
			b = d
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[68]))
			if e == 0 {
				b = d
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(e)))
				if base.B2i32(n == 1) == 0 {
					b = d
				} else {
					f = *(*int32)(unsafe.Add(a, _consts[69]))
					if f != 0 {
						b = f
					} else {
						o = *(*int32)(unsafe.Add(a, _consts[68]))
						p = *(*int32)(unsafe.Add(a, uint32(o)))
						if base.B2i32(p == 1) == 0 {
							b = 0
						} else {
							g = *(*int32)(unsafe.Add(a, _consts[69]))
							if g == 0 {
								h = 57158168
								*(*int32)(unsafe.Add(a, _consts[69])) = h
								i = h
							} else {
								i = g
							}
							b = i
						}
					}
				}
			}
		}
	}
	m.StepsLeft = c
	return b
}
func Fn8570(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, f, b, j, h, k, d, l, n, o, p, i int32
	var e int64
	g = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = j&-257 | 256
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == g {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if k != 0 {
		goto a
	}
	i = 1
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return i
a:
	d = f + -48
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f + -52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8656759
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = c - 1
	o = Fn6757(m, l, n, d)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = base.B2i32(o != 0)
		goto b
	}
	m.StepsLeft = c
	return 0
}
func Fn8613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, g, l, n, c, o, V, p, W, X, q, h, r, d, e, s int32
	var i, t, u, v, w, x, y, z, A, B, C, D, E, j, F, G int32
	var H, I, J, K, f, L, N, O, P, Q, R, S, T, k int32
	var Y int64
	if l2 == 0 {
		k = 1
	} else {
		U = *(*int32)(unsafe.Add(b, uint32(l0)+396))
		if U&-2 == 2 {
			k = 0
		} else {
			g = l0 + 200
			l = *(*int32)(unsafe.Add(b, uint32(l0)+376))
			n = g + l
			c = *(*int32)(unsafe.Add(b, uint32(l0)+368))
			o = c - l
			if o != 0 {
				base.MemoryFill(m, n, int32(0), o)
			} else {
			}
			V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+380)))
			*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(V)
			p = c + g - 1
			W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
			X = W | 128
			*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(X)
			if uint32(c) <= uint32(c) {
				q = int32(uint32(c) >> 3)
				h = g
				r = c
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if q != 0 {
						d = h
						e = l0
						s = q
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							Y = *(*int64)(unsafe.Add(b, uint32(e)))
							i = 4
							t = *(*int32)(unsafe.Add(b, uint32(d+i)))
							u = -1431655766
							v = 3
							w = -858993460
							x = 5
							y = -252645136
							z = t & u * v & w * x & y
							A = 17
							B = *(*int32)(unsafe.Add(b, uint32(d)))
							C = 16
							D = 1431655765
							E = B & D
							j = 1
							F = 858993459
							G = (int32(uint32(E)>>(uint(j)%32)) | E) & F
							H = 2
							I = 252645135
							J = (int32(uint32(G)>>(uint(H)%32)) | G) & I
							K = int32(uint32(J)>>(uint(i)%32)) | J
							f = 8
							L = t & D
							N = (int32(uint32(L)>>(uint(j)%32)) | L) & F
							O = (int32(uint32(N)>>(uint(H)%32)) | N) & I
							P = (int32(uint32(O)>>(uint(i)%32)) | O) & 16711935
							*(*int64)(unsafe.Add(b, uint32(e))) = Y ^ (base.I64_extend_i32_u(z*A&-16777216|int32(uint32(B&u*v&w*x&y*A&-16711936*257)>>(uint(C)%32))|z*4352&16711680)<<32 | base.I64_extend_i32_u(K&255|int32(uint32(K)>>(uint(f)%32))&65280|(int32(uint32(P)>>(uint(f)%32))|P)<<(uint(C)%32)))
							Q = d + f
							R = s - j
							if R != 0 {
								d = Q
								e = e + f
								s = R
								continue
							}
							break
							break
						}
						S = Q
					} else {
						S = h
					}
					m.StepsLeft = a - 1
					Fn8607(m, l0)
					b = m.M
					a = m.StepsLeft
					T = r - c
					if uint32(c) <= uint32(T) {
						h = S
						r = T
						continue
					}
					break
					break
				}
			} else {
			}
			*(*int32)(unsafe.Add(b, uint32(l0)+396)) = 2
			m.StepsLeft = a - 1
			Fn8609(m, l0, l1, l2, c, 0)
			b = m.M
			a = m.StepsLeft
			k = 1
		}
	}
	m.StepsLeft = a
	return k
}
func Fn8701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn6511(m, e)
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
	Fn6511(m, k)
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
	Fn6511(m, o)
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
func Fn8853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, r, h, i, j, s, t, u, f, c, v, w, k, e, l int32
	var x, y, z, n, A, o, B, p, C, g int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 <= d) != 0 {
		g = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if base.B2i32(r == 1) == 0 {
		g = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = l1 - 1
	j = 0
	if base.B2i32(h == j)|base.B2i32(i < j) != 0 {
		f = j
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(h)))
	if s <= i {
		f = 0
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)+4))
	u = *(*int32)(unsafe.Add(b, uint32(t+i<<2)))
	f = u
c:
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn6262(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if c == 0 {
		g = d
		goto a
	}
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	k = w
g:
	if 0 < k {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn6263(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	g = base.B2i32(0 < k)
a:
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
f:
	k = -1
	goto g
h:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(c == l)|base.B2i32(e < l) != 0 {
		n = l
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	if x <= e {
		n = 0
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	z = *(*int32)(unsafe.Add(b, uint32(y+e<<2)))
	n = z
d:
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32, int32))(m, n, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = e + 1
	if c == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	p = B
l:
	if o < p {
		e = o
		goto j
	}
	goto i
k:
	p = -1
	goto l
}
func Fn8952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
func Fn9040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, d, o, e, p, f, F, g, G, q, H, I int32
	var r, J, K, s, L, N, h, i, j, t, k, l, u, v, O, P int32
	var w, n, x, y, z, A int32
	var Q, R, S, T, U, V, W, X, Y, Z int64
	B = m.G0
	c = B - 16
	m.G0 = c
	if 4294967280 <= uint32(l2-17) {
		goto a
	}
	A = -1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return A
a:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	S = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q ^ (R ^ S)
	T = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	U = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	V = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T ^ (U ^ V)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32))(m, c, c, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = W ^ X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y ^ Z
	d = 0
	if l2 == d {
		goto d
	}
	o = l2 & 3
	if 4 <= uint32(l2) {
		goto e
	}
	j = d
	t = d
f:
	k = c + j
	l = l1 + j
	u = t
	v = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = O ^ P | u
	n = 1
	x = v - n
	if x != 0 {
		k = k + n
		l = l + n
		u = w
		v = x
		goto g
	}
	y = w
h:
	z = y & 255
i:
	A = z
	goto b
c:
	m.StepsLeft = b
	return 0
d:
	z = 0
	goto i
e:
	e = d
	p = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = c + e
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = l1 + e
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+q))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g+q))))
	r = 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+r))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+r))))
	s = 3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g+s))))
	h = p | (F ^ G) | (H ^ I) | (J ^ K) | (L ^ N)
	i = e + 4
	if l2&-4 != i {
		e = i
		p = h
		goto j
	}
	if o == 0 {
		y = h
		goto h
	}
	j = i
	t = h
	goto f
}
func Fn9109(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, c, j, e, f, k, g, l, n, o, p, q, r, h, s int32
	var t, u int32
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == d {
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6312(m, l0, 416)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n)+8))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = r
f:
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn11763(m, h, s, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	g = Fn6312(m, f, (k+15)&-16)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if g == 0 {
		h = d
		goto f
	}
	goto d
e:
	m.StepsLeft = a
	return c
}
func Fn9261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	a := m.M
	var aQ, b, aR, x, c8, E, c9, F, aj, da, db, G, y, dc, dd, ak int32
	var de, df, z, dg, dh, al, di, dj, A, dk, dl, am, dm, dn, B, aS int32
	var H, aT, aU, an, aV, ao, aW, aX, aY, I, aZ, a0, a1, a2, a3, ap int32
	var a4, aq, ar, a5, J, l, e, do, n, o, dp, p, dq, q, dr, a6 int32
	var K, ds, dt, du, dv, a7, a8, L, dw, dx, dy, dz, a9, N, ba, O int32
	var dA, dB, dC, dD, bb, bc, P, dE, dF, dG, dH, bd, Q, dI, dJ, dK int32
	var dL, be, bf, v, R, dM, dN, dO, dP, bg, w, S, dQ, dR, dS, dT int32
	var bh, C, D, c, bi, d, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, r, bM, s, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, as, b0, b1, b2, b3, at, T, b4, b5, b6, b7, au, U int32
	var b8, b9, av, ca, cb, aw, cc, V, W, k, dU, X, f, dV, Y, dW int32
	var Z, dX, cd, ax, ce, aa, dY, dZ, d0, d1, cf, ay, ab, az, cg, ac int32
	var ch, g, ci, cj, ck, cl, ad, d2, d3, d4, d5, cm, ae, d6, d7, d8 int32
	var d9, cn, aA, aB, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, t int32
	var u, h, cz, i, cA, cB, cC, aC, cD, cE, cF, aD, cG, cH, cI, aE int32
	var cJ, cK, aF, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aG, cU, aH, cV int32
	var aI, cW, aJ, aK, af, aL, ag, aM, ah, aN, ai, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, aO, ea, eb, c6, ec, aP, ed, c7 int32
	aQ = 0
	b = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = l2 << 3
	if base.B2i32(l1 == aQ)|base.B2i32(b == aQ) != 0 {
		aO = -1
		goto a
	}
	if base.B2i32(x == 128)|base.B2i32(x == 256) == 0 {
		goto c
	}
d:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	E = 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	F = 24
	aj = c8<<(uint(E)%32) | c9<<(uint(F)%32)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	G = 8
	y = aj | (da | db<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ak = dc<<(uint(E)%32) | dd<<(uint(F)%32)
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	z = ak | (de | df<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	al = dg<<(uint(E)%32) | dh<<(uint(F)%32)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	A = al | (di | dj<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	am = dk<<(uint(E)%32) | dl<<(uint(F)%32)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	B = am | (dm | dn<<(uint(G)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	if x != 128 {
		goto e
	}
	a4 = A
	aq = y
	ar = z
	a5 = B
f:
	J = aq ^ -1600231809
	l = 6
	e = 1020
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(l)%32))&e)+uint32(_consts[70])))
	n = 255
	o = 2
	dp = *(*int32)(unsafe.Add(a, uint32(J&n<<(uint(o)%32))+uint32(_consts[71])))
	p = 14
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(p)%32))&e)+uint32(_consts[72])))
	q = 22
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(q)%32))&e)+uint32(_consts[73])))
	a6 = do ^ dp ^ dq ^ dr
	K = ar ^ 1003262091
	ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(l)%32))&e)+uint32(_consts[71])))
	dt = *(*int32)(unsafe.Add(a, uint32(K&n<<(uint(o)%32))+uint32(_consts[73])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(p)%32))&e)+uint32(_consts[70])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(q)%32))&e)+uint32(_consts[72])))
	a7 = a6 ^ (ds ^ dt ^ du ^ dv)
	a8 = a4 ^ a7
	L = a8 ^ -1233459112
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(l)%32))&e)+uint32(_consts[70])))
	dx = *(*int32)(unsafe.Add(a, uint32(L&n<<(uint(o)%32))+uint32(_consts[71])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(p)%32))&e)+uint32(_consts[72])))
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(q)%32))&e)+uint32(_consts[73])))
	a9 = dw ^ dx ^ dy ^ dz
	N = 24
	ba = base.I32_rotl(a6, N) ^ a5 ^ a7
	O = ba ^ 1286239154
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(l)%32))&e)+uint32(_consts[71])))
	dB = *(*int32)(unsafe.Add(a, uint32(O&n<<(uint(o)%32))+uint32(_consts[73])))
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(p)%32))&e)+uint32(_consts[70])))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(q)%32))&e)+uint32(_consts[72])))
	bb = a9 ^ (dA ^ dB ^ dC ^ dD)
	bc = ar ^ (z ^ base.I32_rotl(a9, N)) ^ bb
	P = bc ^ -380665154
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(l)%32))&e)+uint32(_consts[71])))
	dF = *(*int32)(unsafe.Add(a, uint32(P&n<<(uint(o)%32))+uint32(_consts[73])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(p)%32))&e)+uint32(_consts[70])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(q)%32))&e)+uint32(_consts[72])))
	bd = aq ^ y ^ bb
	Q = bd ^ -957401297
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(l)%32))&e)+uint32(_consts[70])))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q&n<<(uint(o)%32))+uint32(_consts[71])))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(p)%32))&e)+uint32(_consts[72])))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(q)%32))&e)+uint32(_consts[73])))
	be = dI ^ dJ ^ dK ^ dL
	bf = dE ^ dF ^ dG ^ dH ^ be
	v = a8 ^ A ^ bf
	R = v ^ 1426019237
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(l)%32))&e)+uint32(_consts[70])))
	dN = *(*int32)(unsafe.Add(a, uint32(R&n<<(uint(o)%32))+uint32(_consts[71])))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(p)%32))&e)+uint32(_consts[72])))
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(q)%32))&e)+uint32(_consts[73])))
	bg = dM ^ dN ^ dO ^ dP
	w = B ^ base.I32_rotl(be, N) ^ ba ^ bf
	S = w ^ -237801700
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(l)%32))&e)+uint32(_consts[71])))
	dR = *(*int32)(unsafe.Add(a, uint32(S&n<<(uint(o)%32))+uint32(_consts[73])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(p)%32))&e)+uint32(_consts[70])))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(q)%32))&e)+uint32(_consts[72])))
	bh = bg ^ (dQ ^ dR ^ dS ^ dT)
	C = base.I32_rotl(bg, N) ^ bc ^ bh
	D = bh ^ bd
	if x == 128 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cc = aw ^ D
	V = cc ^ 283453434
	W = 6
	k = 1020
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(W)%32))&k)+uint32(_consts[70])))
	X = 255
	f = 2
	dV = *(*int32)(unsafe.Add(a, uint32(V&X<<(uint(f)%32))+uint32(_consts[71])))
	Y = 14
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Y)%32))&k)+uint32(_consts[72])))
	Z = 22
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Z)%32))&k)+uint32(_consts[73])))
	cd = dU ^ dV ^ dW ^ dX
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ce = ax ^ C
	aa = ce ^ -563598051
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(W)%32))&k)+uint32(_consts[71])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aa&X<<(uint(f)%32))+uint32(_consts[73])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Y)%32))&k)+uint32(_consts[70])))
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&k)+uint32(_consts[72])))
	cf = cd ^ (dY ^ dZ ^ d0 ^ d1)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = cf ^ (ay ^ v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	az = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cg = 24
	ac = cf ^ (az ^ (w ^ base.I32_rotl(cd, cg)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ch = int32(uint32(ac) >> (uint(f) % 32))
	g = 30
	ci = ch | ab<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = int32(uint32(ci) >> (uint(f) % 32))
	ck = int32(uint32(ab) >> (uint(f) % 32))
	cl = cj | ck<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	ad = ab ^ -1336506174
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(W)%32))&k)+uint32(_consts[70])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ad&X<<(uint(f)%32))+uint32(_consts[71])))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Y)%32))&k)+uint32(_consts[72])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Z)%32))&k)+uint32(_consts[73])))
	cm = d2 ^ d3 ^ d4 ^ d5
	ae = ac ^ -1276722691
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(W)%32))&k)+uint32(_consts[71])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ae&X<<(uint(f)%32))+uint32(_consts[73])))
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Y)%32))&k)+uint32(_consts[70])))
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Z)%32))&k)+uint32(_consts[72])))
	cn = cm ^ (d6 ^ d7 ^ d8 ^ d9)
	aA = ce ^ base.I32_rotl(cm, cg) ^ cn
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = cn ^ cc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	co = int32(uint32(aB) >> (uint(f) % 32))
	cp = co | ac<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cp
	cq = aA<<(uint(g)%32) | ck
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	cr = int32(uint32(aA) >> (uint(f) % 32))
	cs = cr | aB<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = int32(uint32(cs) >> (uint(f) % 32))
	cu = ct | co<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	cv = int32(uint32(cp) >> (uint(f) % 32))
	cw = cv | ch<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = int32(uint32(cq) >> (uint(f) % 32))
	cy = cx | cr<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	t = 19
	u = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cx<<(uint(t)%32) | int32(uint32(cl)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ct<<(uint(t)%32) | int32(uint32(cy)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cv<<(uint(t)%32) | int32(uint32(cu)>>(uint(u)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cj<<(uint(t)%32) | int32(uint32(cw)>>(uint(u)%32))
	h = 15
	cz = ay << (uint(h) % 32)
	i = 17
	cA = int32(uint32(cz) >> (uint(i) % 32))
	cB = ax << (uint(h) % 32)
	cC = cB | int32(uint32(ay)>>(uint(i)%32))
	aC = cA | cC<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aC
	cD = int32(uint32(cB) >> (uint(i) % 32))
	cE = aw << (uint(h) % 32)
	cF = cE | int32(uint32(ax)>>(uint(i)%32))
	aD = cD | cF<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aD
	cG = int32(uint32(cE) >> (uint(i) % 32))
	cH = az << (uint(h) % 32)
	cI = cH | int32(uint32(aw)>>(uint(i)%32))
	aE = cG | cI<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aE
	cJ = int32(uint32(cH) >> (uint(i) % 32))
	cK = cz | int32(uint32(az)>>(uint(i)%32))
	aF = cJ | cK<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG<<(uint(g)%32) | int32(uint32(aD)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ<<(uint(g)%32) | int32(uint32(aE)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA<<(uint(g)%32) | int32(uint32(aF)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cD<<(uint(g)%32) | int32(uint32(aC)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF
	cL = int32(uint32(C) >> (uint(i) % 32))
	cM = cL | D<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = int32(uint32(v) >> (uint(i) % 32))
	cO = cN | C<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO
	cP = int32(uint32(w) >> (uint(i) % 32))
	cQ = cP | v<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = int32(uint32(D) >> (uint(i) % 32))
	cS = cR | w<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	cT = int32(uint32(cO) >> (uint(f) % 32))
	aG = cT | cL<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	cU = int32(uint32(cQ) >> (uint(f) % 32))
	aH = cU | cN<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	cV = int32(uint32(cS) >> (uint(f) % 32))
	aI = cV | cP<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	cW = int32(uint32(cM) >> (uint(f) % 32))
	aJ = cW | cR<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cU<<(uint(i)%32) | int32(uint32(aI)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cV<<(uint(i)%32) | int32(uint32(aJ)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cW<<(uint(i)%32) | int32(uint32(aG)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cT<<(uint(i)%32) | int32(uint32(aH)>>(uint(h)%32))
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
	cX = af<<(uint(f)%32) | int32(uint32(aN)>>(uint(g)%32))
	cY = ag<<(uint(f)%32) | int32(uint32(aK)>>(uint(g)%32))
	cZ = 244
	c0 = ah<<(uint(f)%32) | int32(uint32(aL)>>(uint(g)%32))
	c1 = 240
	c2 = 248
	c3 = ai<<(uint(f)%32) | int32(uint32(aM)>>(uint(g)%32))
	c4 = 252
	c5 = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b+c1))) = c0
	*(*int32)(unsafe.Add(a, uint32(b+cZ))) = cY
	*(*int32)(unsafe.Add(a, uint32(b+c2))) = cX
	*(*int32)(unsafe.Add(a, uint32(b+c4))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c5
	aO = 0
a:
	if aO < 0 {
		goto i
	}
	if aR == 2 {
		goto j
	}
	aP = 0
k:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	c7 = 0
	if base.B2i32(ed&2 == c7)&base.B2i32(4294967293 < uint32(aR-3)) == c7 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 4516
	m.StepsLeft = j
	return 1
c:
	if x != 192 {
		aO = -2
		goto a
	}
	goto d
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = 16711935
	aT = 8
	aU = 24
	an = base.I32_rotr(aS&H, aT) | base.I32_rotr(aS, aU)&H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ao = base.I32_rotr(aV&H, aT) | base.I32_rotr(aV, aU)&H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if x == 192 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = 16711935
	aZ = 8
	a0 = 24
	a1 = base.I32_rotr(aY&I, aZ) | base.I32_rotr(aY, a0)&I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a3 = a1
	ap = base.I32_rotr(a2&I, aZ) | base.I32_rotr(a2, a0)&I
n:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	a4 = a3 ^ A
	aq = an ^ y
	ar = ao ^ z
	a5 = ap ^ B
	goto f
m:
	aW = -1
	aX = an ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	a3 = aX
	ap = ao ^ aW
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	c = 15
	bi = w << (uint(c) % 32)
	d = 17
	bj = bi | int32(uint32(D)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bk = v << (uint(c) % 32)
	bl = bk | int32(uint32(w)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = C << (uint(c) % 32)
	bn = bm | int32(uint32(v)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	bo = D << (uint(c) % 32)
	bp = bo | int32(uint32(C)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = bj << (uint(c) % 32)
	br = bq | int32(uint32(bo)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	bs = bl << (uint(c) % 32)
	bt = bs | int32(uint32(bi)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = bn << (uint(c) % 32)
	bv = bu | int32(uint32(bk)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = bp << (uint(c) % 32)
	bx = bw | int32(uint32(bm)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	by = bv << (uint(c) % 32)
	bz = by | int32(uint32(bs)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	bA = bx << (uint(c) % 32)
	bB = bA | int32(uint32(bu)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = br << (uint(c) % 32)
	bD = (bC | int32(uint32(bw)>>(uint(d)%32))) << (uint(c) % 32)
	bE = bD | int32(uint32(bA)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = bt << (uint(c) % 32)
	bG = (bF | int32(uint32(bq)>>(uint(d)%32))) << (uint(c) % 32)
	bH = bG | int32(uint32(bC)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = bz << (uint(c) % 32)
	bJ = bI | int32(uint32(bF)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	bK = bB << (uint(c) % 32)
	bL = bK | int32(uint32(by)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	r = 2
	bM = bL << (uint(r) % 32)
	s = 30
	bN = bM | int32(uint32(bI)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bN
	bO = bE << (uint(r) % 32)
	bP = bO | int32(uint32(bK)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	bQ = bH << (uint(r) % 32)
	bR = bQ | int32(uint32(bD)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bR
	bS = bJ << (uint(r) % 32)
	bT = bS | int32(uint32(bG)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bN<<(uint(d)%32) | int32(uint32(bS)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bP<<(uint(d)%32) | int32(uint32(bM)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bR<<(uint(d)%32) | int32(uint32(bO)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT<<(uint(d)%32) | int32(uint32(bQ)>>(uint(c)%32))
	bU = int32(uint32(al) >> (uint(d) % 32))
	bV = bU | z<<(uint(c)%32)
	bW = int32(uint32(bV) >> (uint(r) % 32))
	bX = int32(uint32(am) >> (uint(d) % 32))
	bY = bX | A<<(uint(c)%32)
	bZ = int32(uint32(bY) >> (uint(r) % 32))
	as = bZ | bU<<(uint(s)%32)
	b0 = int32(uint32(as) >> (uint(c) % 32))
	b1 = bW<<(uint(d)%32) | b0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	b2 = int32(uint32(ak) >> (uint(d) % 32))
	b3 = b2 | y<<(uint(c)%32)
	at = int32(uint32(b3) >> (uint(r) % 32))
	T = bW | b2<<(uint(s)%32)
	b4 = int32(uint32(T) >> (uint(c) % 32))
	b5 = at<<(uint(d)%32) | b4
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b5
	b6 = int32(uint32(aj) >> (uint(d) % 32))
	b7 = b6 | B<<(uint(c)%32)
	au = int32(uint32(b7) >> (uint(r) % 32))
	U = at | b6<<(uint(s)%32)
	b8 = int32(uint32(U) >> (uint(c) % 32))
	b9 = au<<(uint(d)%32) | b8
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	av = au | bX<<(uint(s)%32)
	ca = int32(uint32(av) >> (uint(c) % 32))
	cb = ca | bZ<<(uint(d)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	cX = b4<<(uint(d)%32) | int32(uint32(b1)>>(uint(c)%32))
	cY = b8<<(uint(d)%32) | int32(uint32(b5)>>(uint(c)%32))
	cZ = 180
	c0 = ca<<(uint(d)%32) | int32(uint32(b9)>>(uint(c)%32))
	c1 = 176
	c2 = 184
	c3 = b0<<(uint(d)%32) | int32(uint32(cb)>>(uint(c)%32))
	c4 = 188
	c5 = 3
	goto h
i:
	m.StepsLeft = j - 1
	Fn11753(m)
	a = m.M
	j = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	m.StepsLeft = j - 1
	Fn11754(m, 9076928, 0, 8402346)
	a = m.M
	j = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	c6 = 0
	m.StepsLeft = j - 1
	Fn11755(m, 57, 101, c6, c6)
	a = m.M
	j = m.StepsLeft
	ec = m.ExcPending
	if ec == 0 {
		m.StepsLeft = j
		return 0
	}
b:
	m.StepsLeft = j
	return 0
j:
	aP = 4517
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 4515
	m.StepsLeft = j
	return 1
}
func Fn9606(m *base.Module, l0 int32, l1 int32) {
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
func Fn9612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, f, g, c, l, h, i, n, o, p, q, r, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e != 0 {
		goto d
	}
e:
	f = 1
	if uint32(l2) <= uint32(f) {
		goto f
	}
	g = l2
g:
	m.StepsLeft = a - 1
	c = Fn11757(m, g, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
	if c == 0 {
		d = 0
		goto b
	}
	if l2 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l2
	h = l0 + 8
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	if l1 == 0 {
		goto j
	}
c:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	q = Fn8677(m, o, l1, l2, i, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
b:
	m.StepsLeft = a
	return d
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11763(m, e, j, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	g = f
	goto g
h:
	base.MemoryCopy(m, c, l1, l2)
	goto i
j:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n|base.B2i32(i == 0) != 0 {
		d = 1
		goto b
	}
	goto c
	goto c
}
func Fn9684(m *base.Module, l0 int32) int32 {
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
	d = Fn11758(m, f, 9076928, e)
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
	h = 8965518
	m.StepsLeft = b - 1
	p = Fn24553(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8429822
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = k
	i = d + 32
	m.StepsLeft = b - 1
	q = Fn8900(m, i, c, g)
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
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	j = d
	goto d
e:
	g = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn8897(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	x = Fn6714(m, l0, l2, l3)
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
	k = Fn6712(m, l0)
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
	n = Fn6714(m, l0, l2, l3)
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
	q = Fn6705(m, l0)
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
	v = Fn6713(m, l0, base.I64_extend_i32_u(l1|160), 1)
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
func Fn9879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a = Fn11758(m, 76, 9076928, 0)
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
	h = Fn9881(m, a, l2)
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
	Fn11761(m, a, 9076928, 0)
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
func Fn9942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, j, d, o, k, p, q, l, r, s, e, t, u, n, h int32
	var v, w, x, y, f, z, i int32
	var A, B, C, D int64
	c = 0
	g = l0 + 52
	j = 0
	if base.B2i32(l1&131 == j)|base.B2i32(l0 == j) != 0 {
		i = c
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn7069(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		i = c
		goto c
	}
	k = 1
	if l1&128 == 0 {
		e = k
		goto d
	}
	if g == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	q = *(*int32)(unsafe.Add(b, _consts[75]))
	A = *(*int64)(unsafe.Add(b, uint32(g)))
	B = *(*int64)(unsafe.Add(b, _consts[76]))
	C = *(*int64)(unsafe.Add(b, _consts[77]))
	D = *(*int64)(unsafe.Add(b, uint32(l0+60)))
	l = base.B2i32(base.I64_extend_i32_u(p^q)|(A^B|(C^D)) == 0)
f:
	if l != 0 {
		e = k
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn7911(m, g, d, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = base.B2i32(r != 0)
d:
	if l1&3 != 0 {
		goto g
	}
	n = e
h:
	if n == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn7079(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	w = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, h, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6900(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = w
b:
	m.StepsLeft = a - 1
	Fn7070(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = f
c:
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
e:
	l = 1
	goto f
g:
	if e == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn7910(m, l0, d, 0, l1&1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = base.B2i32(t != 0)
	goto h
}
func Fn9965(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10053(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn10058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn11758(m, 192, 9076928, 0)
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
	i = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[78])))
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
	e = Fn8467(m, l0, 8931257, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	f = Fn8467(m, l0, 8938826, l1)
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
	Fn8445(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8445(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10059(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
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
func Fn10105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, i, o, j, k, c, p, q, r, l, s, n, t, e, u int32
	var f, v, g int32
	if l0 == 0 {
		goto d
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 0 {
		goto b
	}
	d = l1
	i = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn24546(m, 8417768, i)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto f
	}
	j = d + 20
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k != 0 {
		d = j
		i = k
		goto e
	}
b:
	c = 0
g:
	if c == 0 {
		g = 1
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p != 5 {
		goto h
	}
	n = 0
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn6438(m, t, 9076928, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	if e == 0 {
		g = n
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = f
	g = 1
c:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return 0
f:
	c = d
	goto g
h:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8494205)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	base.MemoryCopy(m, e, v, f)
	goto j
}
func Fn10112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, g, h, i, j, k, l, n, o, e, p, q, r, s int32
	var t, u int32
	if l0 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = f
c:
	m.StepsLeft = a - 1
	c = Fn11758(m, 28, 9076928, 0)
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
	m.StepsLeft = a
	return 0
b:
	d = 0
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	h = Fn10105(m, c, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6441(m, q, r, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8894(m, c+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	k = Fn8896(m, c+16, l2, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto h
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
	Fn11754(m, 9076928, 0, 8494204)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a
	return c
}
func Fn10122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, d, j, k, l, b, n, o, p, q, e, r, s, f, t, u int32
	var v, g, h, w int32
	var x, y, z, A, B, C, D, E int64
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i&3 == 2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	b = Fn10141(m, j, k, l)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o&3 == 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	e = 0
	if b == e {
		f = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r|0 != 0 {
		f = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s != 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 56
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	f = b
c:
	if f == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	t = Fn10127(m, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6422(m, d, 64)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = t
g:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h
	if g == h {
		goto d
	}
	m.StepsLeft = c
	return b
b:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c
	return b
d:
	m.StepsLeft = c - 1
	Fn10118(m, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = c - 1
	p = Fn10127(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
	goto g
}
func Fn10327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, p, g, q, h, i, r, j, k, e, l, s, t, u int32
	var v, w, x, y, n, f int32
	d = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	g = Fn7307(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+336))
	if h != 0 {
		goto c
	}
	e = d
d:
	if l1 != 0 {
		goto e
	}
	n = g
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = n
	f = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	i = Fn8596(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	if j < i {
		goto g
	}
	k = j
h:
	e = k
	goto d
g:
	k = i
	goto h
e:
	if l5 != e {
		goto i
	}
	l = 0
j:
	if base.B2i32(uint32(l3) < uint32(g))|l != 0 {
		f = d
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	w = Fn7308(m, l4, l5, l1, c+12, s, t, l0+284, u, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		f = d
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	n = y
	goto f
i:
	l = e
	goto j
}
func Fn10542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 8684841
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
	o = Fn10535(m, l0, d)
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
	q = Fn10536(m, l0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	h = q
	goto d
}
func Fn10606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn8596(m, l)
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
	p = Fn10604(m, l0)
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
	s = Fn8459(m, r, f, e+12)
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
	v = Fn10595(m, f, h, l1, l2, u)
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
func Fn10632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, o, p, e, h, q, d, r, i, s, f, j, t, u, v int32
	var k, l, w, n int32
	g = 0
	m.StepsLeft = a - 1
	c = Fn11758(m, 16, 9076928, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	n = g
d:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = p
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if l1 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	d = Fn8665(m, e, l2, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	i = Fn8668(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	if i == 0 {
		f = d
		goto b
	}
	k = d
	l = c
j:
	m.StepsLeft = a - 1
	Fn6771(m, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = l
	goto d
e:
	e = 0
	goto f
b:
	j = 0
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11761(m, t, 9076928, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, c, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = f
	l = j
	goto j
g:
	m.StepsLeft = a - 1
	h = Fn6309(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = h
	if h == 0 {
		f = 0
		goto b
	}
	goto h
i:
	f = 0
	goto b
}
func Fn10713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	n = Fn10136(m, l1, l3, l4, c)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8675678)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 128, d, d)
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
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8675678)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m, 57, 106, 8621517, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn7902(m, l0, l1)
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
	n = Fn6583(m, l)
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
	y = Fn8170(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	m.StepsLeft = b - 1
	Fn7904(m, e)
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
	t = Fn6583(m, s)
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
func Fn11212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn7902(m, l0, l1)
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
	n = Fn6583(m, l)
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
	y = Fn8158(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	m.StepsLeft = b - 1
	Fn7904(m, e)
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
	t = Fn6583(m, s)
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
func Fn11215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, e, k, g, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, i, A, B, f, C int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn7902(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	p = Fn6583(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if p != s {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = z
h:
	m.StepsLeft = b - 1
	A = Fn8063(m, e, i, l2+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
b:
	m.StepsLeft = b - 1
	Fn7904(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	v = Fn6583(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 408 {
		f = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y != 1172 {
		f = d
		goto b
	}
	goto f
g:
	i = 0
	goto h
}
func Fn11219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, e, k, g, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, h, z, i, A, B, f, C int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	m.StepsLeft = b - 1
	e = Fn7902(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	p = Fn6583(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if p != s {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = z
h:
	m.StepsLeft = b - 1
	A = Fn8375(m, e, i, l2+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
b:
	m.StepsLeft = b - 1
	Fn7904(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	v = Fn6583(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 408 {
		f = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y != 1172 {
		f = d
		goto b
	}
	goto f
g:
	i = 0
	goto h
}
func Fn11230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn7902(m, l0, l1)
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
	n = Fn6583(m, l)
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
	y = Fn7917(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
b:
	m.StepsLeft = b - 1
	Fn7904(m, e)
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
	t = Fn6583(m, s)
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
func Fn11251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, k, c, l, d, n, o, p, q, r, e, s, h, t, i, u int32
	var j, v, w, x, f int32
	_ = q
	g = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn8893(m, l, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn7843(m, d, c+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6329(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if o < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	h = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	Fn11761(m, e, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(i)+4))
	j = u
e:
	m.StepsLeft = a - 1
	v = Fn11250(m, h, s, l3, l4, l5, l6, j, l0+4)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11761(m, h, 9076928, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = v
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	f = 1
	goto b
d:
	j = 0
	goto e
}
func Fn11322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn11317(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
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
		Fn11317(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn11338(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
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
		Fn11338(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn11356(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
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
		Fn11356(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11379(m, e, d, 1073741824, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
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
	Fn11379(m, o, n, g, h, l0+32, int32(uint32(s)>>(uint(p)%32))&p)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn11393(m, e, d, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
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
		Fn11393(m, o, n, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn11451(m, e, d, 8, b, h, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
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
		Fn11451(m, o, n, 8, g, h, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
		c = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return 1
}
func Fn11531(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn11753(m)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn11626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Q = Fn8589(m, l0)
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
	Fn8590(m, l0, aa)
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
	Fn11394(m, d+8, B)
	a = m.M
	b = m.StepsLeft
	ad = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = ad
	goto p
j:
	ae = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ae
	m.StepsLeft = b - 1
	Fn11394(m, d+8, B)
	a = m.M
	b = m.StepsLeft
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	goto k
l:
	O = p
	goto m
}
func Fn11653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn8589(m, l0)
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
	Fn8950(m, h, f, b, t, l0+32, d+12, u, 4441)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(c, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn8590(m, l0, w)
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
func Fn11668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var r, d, l, n, f, g, h, i, o, j, b, k, s, t, u, p int32
	var v, w, x, y, z, e, q int32
	r = m.G0
	d = r - 16
	m.G0 = d
	if l3 != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return 1
b:
	l = 134217728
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
	s = Fn8589(m, l0)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = s
	u = *(*int32)(unsafe.Add(c, uint32(l0)+96))
	if u&8192 != 0 {
		goto g
	}
	p = b << 3
h:
	v = *(*int32)(unsafe.Add(c, uint32(l0)+100))
	w = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn8951(m, h, f, p, v, l0+32, w, 4441)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(c, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn8590(m, l0, y)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = o - b
	if uint32(e) < uint32(b) {
		goto i
	}
	q = b
j:
	if e != 0 {
		g = f + b
		i = h + b
		j = e
		k = q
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
	p = b
	goto h
i:
	q = e
	goto j
}
func Fn11686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
		i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
		j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	} else {
	}
	if l2 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
		l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
		o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	return 1
}
func Fn11798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, l, f, s, g, n, h, i, t, o, u, p, c, j, q int32
	var v, w, x, y, r, z, A, B, C, D, k int32
	if l1 != 1 {
		k = 0
		goto c
	}
	switch l3 - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = a - 1
	C = Fn11795(m, l0, l2, l3, l5, l6)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = base.B2i32(C != 0)
c:
	m.StepsLeft = a
	return k
d:
	m.StepsLeft = a - 1
	A = Fn11796(m, l0, l2, l5, l6)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(A != 0)
e:
	d = 8890664
	e = 0
	m.StepsLeft = a - 1
	Fn24378(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn24545(m, d, 61)
	b = m.M
	a = m.StepsLeft
	if d == l {
		goto f
	}
	f = l - d
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[79]))))
	if s != 0 {
		c = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[80]))
	if g == 0 {
		c = e
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	if n == 0 {
		c = e
		goto b
	}
	h = n
	i = g + 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn24555(m, d, h, f)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(b, uint32(i)))
	if p != 0 {
		h = p
		i = i + 4
		goto g
	}
	c = e
b:
	j = c
j:
	if j == 0 {
		goto k
	}
	q = j
l:
	m.StepsLeft = a - 1
	v = Fn11796(m, l0, q, l5, l6)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		k = 1
		goto c
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8413059)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11755(m, 11, 104, r, r)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	j = 0
	goto j
m:
	c = o + 1
	goto b
h:
	o = h + f
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if u == 61 {
		goto m
	}
	goto i
k:
	q = 8615001
	goto l
a:
	m.StepsLeft = a
	return 0
}
func Fn11857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, f, c, k, l, h, n, g, o, p, q, r, s, t, i int32
	var u, e int32
	_ = r
	d = 0
	j = m.G0
	f = j - 16
	m.G0 = f
	if l3 == d {
		e = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	h = Fn6594(m, k, 0, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if h < 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn11757(m, h, 9076928, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	r = Fn6594(m, p, f+12, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i - u
	e = 1
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
}
func Fn11936(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, e, f, g, o, h, c, i, j, p, q, r, s, t, u int32
	var k, v, w, l, x int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	e = n
d:
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g == f {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	h = o
f:
	c = -56
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[81])))
	j = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[82])))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	q = Fn11937(m, i, j, 1, p, base.B2i32(f < e))
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	t = Fn11937(m, i, j, 2, s, base.B2i32(0 < h))
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	k = c + 8
	if k != 0 {
		c = k
		goto g
	}
	m.StepsLeft = a
	return 1
c:
	e = -1
	goto d
e:
	h = -1
	goto f
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8502055)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 161, l, l)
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
}
func Fn11937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, f, k, l, n, g, h, o, p, q, i, c int32
	d = 0
	m.StepsLeft = a - 1
	e = Fn7450(m, l3, l0, -1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	f = Fn7481(m, l3, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	n = Fn6279(m, l)
	b = m.M
	a = m.StepsLeft
	g = n
g:
	if l1&l2 == 0 {
		goto h
	}
	if l1&32 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	h = Fn7450(m, l3, l0, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h < 0 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn7481(m, l3, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		c = d
		goto b
	}
e:
	if int32(uint32(l1)>>6)&base.B2i32(g != 1) != 0 {
		goto i
	}
	if g != 0 {
		goto c
	}
	c = d
b:
	m.StepsLeft = a
	return c
c:
	c = 1
	goto b
d:
	i = 0
	if base.B2i32(l1&l2 == i)|base.B2i32(l1&16 == i) != 0 {
		goto c
	}
	if l4 != 0 {
		c = d
		goto b
	}
	goto c
a:
	m.StepsLeft = a
	return 0
f:
	g = 0
	goto g
h:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
}
func Fn11947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, g, h, i, e, j, k, l, c, n, o, p, q, r, s, f int32
	var t, d, u int32
	_ = n
	m.StepsLeft = a - 1
	b = Fn11970(m, l0, 0)
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn11867(m, l1, b, l2)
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
	n = Fn6343(m, b, 11, c, c)
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn11971(m, l0, b)
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8626333)
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 103, f, f)
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = c
b:
	m.StepsLeft = a - 1
	Fn6354(m, b)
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
	Fn11753(m)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, 8626333)
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11755(m, 46, 104, e, e)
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
func Fn11988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, f, j, k, g, d, l, h, e, n, o, p int32
	i = m.G0
	c = i - 80
	m.G0 = c
	f = c + 16
	m.StepsLeft = a - 1
	j = Fn8265(m, l1, l2, f, 64, c+12)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < j {
		goto b
	}
c:
	m.G0 = c + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn5032(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	e = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e != 0 {
		goto d
	}
e:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(h+e))) = uint8(n)
	m.StepsLeft = a - 1
	o = Fn24553(m, l3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn744(m, l0, l3, o, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
d:
	base.MemoryCopy(m, h, f, e)
	goto e
}
func Fn12002(m *base.Module, l0 int32) int32 {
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
	p = *(*int32)(unsafe.Add(b, _consts[83]))
	q = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	j = Fn11967(m, p, q)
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
	g = Fn7844(m, 57382156, l0, e, k, l)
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
	Fn11963(m, n)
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
	w = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11965(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn6325(m)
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
func Fn12003(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = *(*int32)(unsafe.Add(b, _consts[83]))
	q = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	j = Fn11967(m, p, q)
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
	g = Fn11870(m, l0, l1, 57382156, e, k, l)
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
	Fn11963(m, n)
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
	w = Fn6324(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11965(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn6325(m)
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
func Fn12039(m *base.Module, l0 int32) {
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
	Fn1415(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8782889
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8430997
	m.StepsLeft = a - 1
	Fn1418(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8939688
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8594515
	m.StepsLeft = a - 1
	Fn1418(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8939688
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8594560
	m.StepsLeft = a - 1
	Fn1418(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 57631040
	*(*int32)(unsafe.Add(b, uint32(c))) = 8657643
	m.StepsLeft = a - 1
	Fn1418(m, 2, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1417(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1471(m, l0)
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
func Fn12140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, i, d, c, j, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto b
	}
c:
	if l2 == 0 {
		goto d
	}
	if base.B2i32(b == 0)|base.B2i32(b != l3-16) != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 255 {
		goto a
	}
	d = l3
	c = b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 - j
	e = d
	f = c
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 - (g + h)
	goto c
d:
	e = l3
	f = 0
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(l3))) = -2147090432
	d = l3 + 16
	c = l3
	goto e
}
func Fn12207(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[85]))
	if uint32(f) <= 5 {
		goto b
	}
	e = 8536127
c:
	m.StepsLeft = a - 1
	c = Fn24553(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5032(m, c&-8+24)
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
	j = *(*int32)(unsafe.Add(b, uint32(f<<2)+uint32(_consts[86])))
	e = j
	goto c
e:
	base.MemoryCopy(m, g, e, c)
	goto f
}
func Fn12275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, f, o, g, p, q, h, i, j, c, r, k, l, s, t, d int32
	var u, n, v, w, x, y int32
	if l1 == 0 {
		goto c
	}
	e = 0
	f = 57384896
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
	n = d*12 + 57384896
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
func Fn12451(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn12452(m, l0, g)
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
	s = Fn12452(m, l0, c)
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
	i = Fn12452(m, l0, f)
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
func Fn12541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, b, o, p, f, c, q, r, d, g, h int32
	var s, i, j, k int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if l1 != 0 {
		if l1 < 0 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+36))
			p = *(*int32)(unsafe.Add(a, uint32(b)+32))
			s = base.I64_div_s(0-base.I64_extend_i32_s(l1)<<10, base.I64_extend_i32_s(o+p))
			f = base.I32_wrap_i64(s)
		} else {
			f = l1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	} else {
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c < 0 {
		i = 1000000000
		q = *(*int32)(unsafe.Add(a, uint32(b)+36))
		r = *(*int32)(unsafe.Add(a, uint32(b)+32))
		j = base.I64_div_s(0-base.I64_extend_i32_s(c)<<10, base.I64_extend_i32_s(q+r))
		if i <= j {
			k = i
		} else {
			k = j
		}
		d = base.I32_wrap_i64(k)
	} else {
		d = c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g < d {
		h = d
	} else {
		h = g
	}
	return h
}
func Fn12829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn12434(m, n, l3)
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
	d = Fn12249(m, h, base.I64_extend_i32_u(c)+1)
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
	Fn12434(m, k, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12906(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, n, c, g, h, d, i, j, k, o, p, q, e, l int32
	_ = o
	f = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	if l1 == f {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g <= 0 {
		goto a
	}
	h = g
	d = l1 + 8
	i = f
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l0
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 7859
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 7860
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 7869
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k
	if j != 0 {
		goto c
	}
	e = h
d:
	l = i + 1
	if l < e {
		h = e
		d = d + 16
		i = l
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	o = Fn12414(m, c+4, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		q = *(*int32)(unsafe.Add(b, uint32(l1)))
		e = q
		goto d
	}
	m.StepsLeft = a
	return
}
func Fn12926(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
													Fn12926(m, I, l1, l2)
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
									Fn12926(m, K, l1, l2)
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
									Fn12926(m, O, l1, l2)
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
					Fn12926(m, Q, l1, l2)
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
func Fn12963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, j, b, f, k, g, l, n, c, o, p, h, q, r int32
	var i int64
	_ = q
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if f == e {
		c = e
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if k != 0 {
		c = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l < f {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+f<<4-8)))
	c = n
a:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+372))
	if p == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if c == h {
		goto b
	}
	m.StepsLeft = d - 1
	q = Fn12414(m, b+4, c)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	m.StepsLeft = d
	return c
c:
	m.StepsLeft = d
	return 0
}
func Fn12972(m *base.Module, l0 int32, l1 int32) {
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
	Fn12970(m, l0, f)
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
	e = p<<2 + 11118592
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
	n = Fn12363(m, k, l, -1, 0)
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
	u = Fn12363(m, s+d, t, -1, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12977(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn12428(m, l0, 118, f, l1, f)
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
	Fn12418(m, l0, p+h*20, l2, 0)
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
func Fn13035(m *base.Module, l0 int32) int64 {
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
				D = Fn24553(m, k)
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
						G = Fn24553(m, p)
						b = m.M
						a = m.StepsLeft
						h = G&1073741823 + f + 1
					}
				}
				w = base.I64_extend_i32_u((h + 7) & -8)
				q = *(*int32)(unsafe.Add(b, uint32(d)+12))
				if q != 0 {
					m.StepsLeft = a - 1
					H = Fn13035(m, q)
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
func Fn13090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, i, d, j, e, f, k, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h - 168 {
	case 0, 11:
		b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if i <= b {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c+b<<2+4)))
			if d <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
			}
		}
	default:
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if j&3 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		k = *(*int32)(unsafe.Add(a, uint32(f)))
		if k <= e {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f+e<<2+4)))
			if g <= 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+36)) = g
			}
		}
	}
	return 0
}
func Fn13091(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13157(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn12408(m, o, d+8, p, q)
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
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[87])))
	i = s
c:
	m.StepsLeft = b - 1
	Fn12362(m, l0, i, -1, 1, 0)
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
func Fn13203(m *base.Module, l0 int32) {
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
	Fn12375(m, l0, c, 1)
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
	k = *(*int32)(unsafe.Add(a, _consts[88]))
	if k != 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[89]))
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
	g = Fn12385(m, l0, 0)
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
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 57636660
	q = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = q - n
	r = 57636696
	s = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = s - 1
	goto f
}
func Fn13324(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, e, f, n, o, p, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	m.StepsLeft = b - 1
	k = Fn728(m, j, 8807533, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d-68)))
	if e == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d-72))))
	if o != 1 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if p != 0 {
		goto e
	}
	g = 255
f:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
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
	Fn4523(m, f, 8772025, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
e:
	g = -1
	goto f
}
func Fn13374(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, h, i, j, k, l, n, c, o, f, g, p, q, r, s int32
	d = l0 - 4
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto c
	}
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0-8))))
	if k == 1 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+72))
	f = o - 1
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = f
	g = c + 72
	if f == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4683(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4413(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4616(m, e)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5029(m, i)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(d))) = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	m.StepsLeft = a - 1
	Fn86(m, l+40, l0-16, 8161)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn4422(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13376(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, f, j, k, l, c, n, g, h, o, p, q, d, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto b
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == o {
		goto d
	}
	d = h
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 16
a:
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == j {
		goto f
	}
	c = f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 16
	goto c
f:
	m.StepsLeft = b - 1
	Fn4696(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = l
		goto g
	}
h:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4696(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = q
	goto e
}
func Fn13379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn12438(m, o, l1, l2, f)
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
	Fn13317(m, d, d, 8400189, d)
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
	Fn13317(m, e, e, 8902913, e)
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
func Fn13396(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, o, p, g, q, r, h, i, s, t, u, v, j int32
	var k, l, c, w, x, y, z, A, B, n, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if d == 16 {
		goto b
	}
	if d < 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	j = v - 8
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = j
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(k) < uint32(l) {
		goto e
	}
	c = l
f:
	if c == 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + c
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B - c
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n - c
	if n != c {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + f
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(r)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = uint16(h)
	j = h
	goto d
e:
	c = k
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, w, x, c)
	goto h
}
func Fn13487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, d, n, o, p, e, q, r, f, g, c, h, s, t, i int32
	var u, v, j int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if k == l {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn13485(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	switch p + 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		j = 0
	}
f:
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	d = Fn13481(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		*(*int32)(unsafe.Add(b, uint32(d)+16)) = o
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	i = Fn13482(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = v
	j = i
	goto f
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(g) < uint32(f) {
		goto g
	}
	c = g
h:
	if uint32(c) < uint32(l2) {
		goto i
	}
	h = c
j:
	m.StepsLeft = a - 1
	s = Fn13473(m, 1, h, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
c:
	m.StepsLeft = a - 1
	e = Fn13482(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = r
	m.StepsLeft = a
	return e
g:
	c = f
	goto h
i:
	h = l2
	goto j
}
func Fn13492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, d, n, o, p, e, q, r, f, g, c, h, s, t, i int32
	var u, v, j int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if k != l {
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn13485(m, l0, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	switch p + 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		j = 0
	}
f:
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	d = Fn13481(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		*(*int32)(unsafe.Add(b, uint32(d)+16)) = o
		m.StepsLeft = a
		return d
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	i = Fn13482(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = v
	j = i
	goto f
d:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(g) < uint32(f) {
		goto g
	}
	c = g
h:
	if uint32(c) < uint32(l2) {
		goto i
	}
	h = c
j:
	m.StepsLeft = a - 1
	s = Fn13473(m, 1, h, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return s
c:
	m.StepsLeft = a - 1
	e = Fn13482(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = base.B2i32(r == 0)
	m.StepsLeft = a
	return e
g:
	c = f
	goto h
i:
	h = l2
	goto j
}
func Fn13499(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn13590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn5010(m)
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
	g = Fn13591(m, l0, f, c)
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
	Fn4984(m, c)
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
func Fn13595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn5032(m, l2&-8+24)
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
	k = Fn13591(m, l0, c, l3)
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
	Fn4984(m, c)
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
	f = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a - 1
	g = Fn13591(m, l0, f, l3)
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
func Fn13623(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn728(m, k, 8527722, c)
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
	p = Fn24862(m, o, g, g)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	h = Fn5469(m, 0, r)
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
	Fn6233(m, d, h, d)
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
	Fn13622(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn13622(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn6237(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13657(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, c, f, q, g, r, d, s, h, i, t, u, j, k, l int32
	var n, v, w, o, x, y int32
	e = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	t = Fn715(m, d, c+12, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	j = d
	k = 9
	l = i
f:
	n = 0
	m.StepsLeft = a - 1
	Fn691(m, k, l, n, n, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn13651(m, x-72, l1, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = w
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn690(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	o = h
	goto b
}
func Fn13671(m *base.Module, l0 int32, l1 int32) {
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
	Fn13652(m, c)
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
func Fn13709(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[97]))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn13600(m, e, n)
	a = m.M
	b = m.StepsLeft
	f = o
e:
	if f != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	q = Fn13600(m, g, p)
	a = m.M
	b = m.StepsLeft
	h = q
g:
	if h != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[99]))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	s = Fn13600(m, i, r)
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
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, z, 8927027, 1)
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
func Fn13765(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn13772(m, c, l1)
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
	v = Fn13760(m, c, l1)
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
	t = Fn13769(m, c, l1)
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
	r = Fn13758(m, c, l1)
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
	p = Fn13755(m, c, l1)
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
	n = Fn13753(m, c, l1)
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
	d = Fn13744(m, c)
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
	i = Fn13745(m, d, l1)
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
	k = Fn13746(m, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13787(m *base.Module, l0 int32) int32 {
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
	w = Fn13756(m, l0)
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
	u = Fn13763(m, l0)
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
	s = Fn13762(m, l0)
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
	q = Fn13737(m, l0)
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
	n = *(*int32)(unsafe.Add(b, uint32(e<<5+l<<2)+uint32(_consts[100])))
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
	j = Fn13746(m, l0)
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
	h = Fn13763(m, l0)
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
func Fn13870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[101]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[101]))))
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
	Fn13804(m, y, l1, 18)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 8594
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
	E = Fn13817(m, l0, 8904869, 6)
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
	Fn13804(m, G, l1, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8594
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8617
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b
	return l1 + (c - D)
}
func Fn13927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13949(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, c, j, d, k, s, t, e, l, n, o, p, u, v int32
	var w, f, q, r int32
	_ = w
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(b, uint32(h)+8))
	c = base.B2i32(i == g)
	j = h
	d = g
	k = i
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
	l = *(*int32)(unsafe.Add(b, uint32(e)+4))
	n = l - 179
	if int32(1)<<(uint(n)%32)&165 != 0 {
		goto e
	}
	o = 0
f:
	p = 0
	if base.B2i32(o == p)&base.B2i32(l != 101) == p {
		goto g
	}
b:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	w = Fn2391(m, v)
	b = m.M
	a = m.StepsLeft
	f = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if r == f {
		e = f
		goto d
	}
	c = 0
	j = q
	d = f
	k = r
	goto a
c:
	s = *(*int32)(unsafe.Add(b, uint32(j)))
	t = *(*int32)(unsafe.Add(b, uint32(s+k<<2-4)))
	c = 1
	d = t
	goto a
h:
	m.StepsLeft = a
	return
e:
	o = base.B2i32(uint32(n) <= 7)
	goto f
g:
	u = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if u == 2 {
		goto h
	}
	goto b
	goto b
}
func Fn13951(m *base.Module, l0 int32) {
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
func Fn14085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, h, b, i, j, e, d, g, k, l, n, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c - 1
	b = Fn2397(m, h)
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
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8730
	m.StepsLeft = c
	return 0
}
func Fn14159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = Fn14155(m, l0, l1, l2+1, l3)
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
	K = Fn14149(m, e+12, l3)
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
	L = Fn14163(m, l2, l3)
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[102]))))
	if H == o {
		c = o
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn14163(m, k, l3)
	a = m.M
	b = m.StepsLeft
	if I|base.B2i32(n == 0) != 0 {
		c = o
		goto a
	}
	p = g
	q = l
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[102]))))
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
	N = Fn14162(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto k
	}
	m.StepsLeft = b
	return N
}
func Fn14238(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, i, j, k, d, e, f, l, n, o, p, q, r, s, t int32
	var g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	m.StepsLeft = c - 1
	j = Fn728(m, i, 8527722, b+16)
	a = m.M
	c = m.StepsLeft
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	s = Fn14209(m, e, p, q, r)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	m.StepsLeft = c - 1
	Fn4523(m, 0, 8840991, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	g = 3
	goto e
}
func Fn14260(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn5470(m, q, l2+16, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn14257(m, l1, i, f, j)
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
	Fn5445(m, j)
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
	Fn4523(m, 0, 8840991, c)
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
	Fn698(m, 2, 8645870, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14292(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, h, p, i, q, r, e, j, s, c, d, t, k, u int32
	var f, l, v, w, x int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	if o&255 == 2 {
		goto f
	}
	h = 57639216
g:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	i = p
h:
	m.StepsLeft = b - 1
	q = Fn14293(m, l1, l2, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	e = 0
	if l0 == e {
		c = e
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		c = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	c = s
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = t + 1
	if k == 0 {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = u
d:
	m.StepsLeft = b - 1
	l = Fn14282(m, f, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn14291(m, w, l, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[103]))
	i = n
	goto h
f:
	h = 57639264
	goto g
a:
	m.StepsLeft = b
	return
i:
	f = 0
	goto d
}
func Fn14365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, e, i, j, k, f, g, l, n, o, p, q int32
	h = m.G0
	c = h - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	Fn4523(m, 0, 8840991, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
}
func Fn14513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn13633(m, c+8, l1)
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
	Fn13676(m, r, s, l3)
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
	Fn4523(m, e, 8840162, c)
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
	Fn14511(m, l3, p, l0)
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
	Fn4524(m, n, l1, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn14521(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn24540(m, e+16, l1+16, w)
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
	o = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14516(m, o)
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
	P = Fn4592(m, O, l1, c)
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
	q = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.StepsLeft = b - 1
	Fn14516(m, q)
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
	s = Fn4558(m)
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
	E = Fn4538(m, l1)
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
func Fn14537(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn728(m, h, 8481206, a)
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
	p = Fn5591(m, d, n, o)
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
	Fn4523(m, e, 8422377, e)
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
func Fn14574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	H = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, _consts[105])))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J + 3
c:
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	m.StepsLeft = c - 1
	L = Fn14578(m, l0, l1, l2, o, l3+96, K, l4, l5)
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
func Fn14632(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn24553(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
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
	Fn13622(m, 11, 1)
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
func Fn14679(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, n, c, o, i, d, p, j, e, k, l, q, f, r, s int32
	var t, u, v, w int32
	g = 0
	h = l0 - 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn14683(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = l0 - 24
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		f = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		f = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	f = q
c:
	r = *(*int32)(unsafe.Add(a, uint32(e)+36))
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	t = Fn14696(m, f, r, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14693(m, h, e, c-16, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4417(m, c, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c-24))) = d
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p + 1
	goto e
}
func Fn14866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	h := m.M
	var c, d, f, a, g, e int32
	c = l0
	d = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = base.B2i32(uint32(l0+l1) <= uint32(c))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(h, uint32(l2))) = d
a:
	m.StepsLeft = b
	return f
d:
	a = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
	g = a - 48
	if uint32(g&255) < 10 {
		e = g
		goto b
	}
	if uint32((a-97)&255) <= 5 {
		goto e
	}
	if 5 < uint32((a-65)&255) {
		goto a
	}
	e = a - 55
b:
	if 268435455 < uint32(d) {
		goto a
	}
	c = c + 1
	d = e&255 + d<<4
	goto c
e:
	e = a - 87
	goto b
}
func Fn14925(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14938(m *base.Module, l0 int32) {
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
	Fn14937(m, l0)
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
func Fn14973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15002(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, d, h, r, c, i, j, s, t, u, k, l, n, v, o int32
	var p, e, f int32
	g = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	h = 85
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(c+3) {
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
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	o = l
	p = v
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o + 4
	e = 0
	f = p
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	o = c
	p = 0
	goto e
b:
	j = d + 12
	m.StepsLeft = b - 1
	s = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, j, 4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	if s != 4 {
		e = h
		f = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = u
	n = j
	goto d
f:
	m.StepsLeft = b
	return 0
}
func Fn15022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	an = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ao = Fn24553(m, l2)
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
	ar = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	x = Fn24541(m, l1, 47, ar+1)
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
	av = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aw = Fn24547(m, av+c, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ax = Fn24553(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ay = Fn24547(m, ax+c, al)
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
func Fn15023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, j, h, k, d, e, l, i int32
	var n, o int64
	m.StepsLeft = b - 1
	c = Fn24553(m, l2)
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
	l = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(l)
	n = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	o = *(*int64)(unsafe.Add(a, _consts[108]))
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
func Fn15305(m *base.Module, l0 int32) int32 {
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
	y = Fn24546(m, x, 8543231)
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
func Fn15390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, d, e, j, k, l, g, n, h, o, i, p, q, b int32
	f = 0
	d = 6
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(e == f)|base.B2i32(l1 == f) != 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if j == 0 {
		b = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k == 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+88))
	m.StepsLeft = c - 1
	g = Fn14925(m, l1, l)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if g == 0 {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if h == 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	i = h + o<<4
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch p - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		b = d
	}
a:
	m.StepsLeft = c
	return b
c:
	m.StepsLeft = c
	return 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	b = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
}
func Fn15413(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, c, n, d, i, e, j, f, k, o, l, p, g int32
	h = 0
	c = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(c&248)>>3))+uint32(_consts[109]))))
	if int32(uint32(n)>>(uint(c&7)%32))&1 == h {
		g = h
		goto a
	}
	d = 0
	i = c
	e = l0 + 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 65535
	if 6551 < uint32(d&j) {
		g = j
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	k = 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[110]))))
	l = o + d*10
	p = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(f&248)>>3))+uint32(_consts[109]))))
	if int32(uint32(p)>>(uint(f&7)%32))&k != 0 {
		d = l
		i = f
		e = e + k
		goto b
	}
	g = l
a:
	m.StepsLeft = a
	return g & 65535
}
func Fn15432(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ab, au, g, s, L, l, av, n, ac, aw, N, O, P, c, ad, t int32
	var u, o, v, ae, Q, ax, w, af, x, h, e, p, R, S, ag, y int32
	var z, ah, A, B, C, ai, aj, T, ak, d, i, ay, al, j, D, am int32
	var U, az, E, an, F, k, f, q, V, W, ao, G, H, ap, I, J int32
	var K, aq, ar, X, as, r, at, Y, Z, aa int32
	ab = 0
	au = m.G0
	g = au - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(s) <= uint32(L) {
		P = L
		goto f
	}
	l = L
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch av {
	case 0, 9, 10, 12, 13, 32:
		N = l
		goto b
	default:
		P = l
	case 37:
		goto l
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	t = g + 12
	u = 10
	o = 0
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) <= uint32(v) {
		d = o
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch ae - 43 {
	case 0, 2:
		goto m
	default:
		w = v
		af = 1
	}
n:
	x = base.I32_div_u_s(int32(2147483647), u)
	if uint32(c) <= uint32(w) {
		goto o
	}
	h = w
	e = o
	p = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch R {
	case 0, 9, 10, 12, 13, 32:
		A = h
		B = e
		C = p
		goto d
	default:
	}
	if base.I32_extend8_s(R) < 0 {
		A = h
		B = e
		C = p
		goto d
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(R)+uint32(_consts[111]))))
	if uint32(u) <= uint32(S) {
		A = h
		B = e
		C = p
		goto d
	}
	ag = 1
	if x < e {
		y = ag
		z = e
		goto g
	}
	if e == x {
		goto q
	}
r:
	y = p
	z = u*e + S
g:
	ah = h + 1
	if ah != c {
		h = ah
		e = z
		p = y
		goto p
	}
	A = c
	B = z
	C = y
d:
	if C&255 != 0 {
		goto s
	}
	ai = B
t:
	aj = A
	T = ai
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if af != 0 {
		goto v
	}
	ak = 0 - T
w:
	d = ak
c:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad == i {
		aa = ab
		goto h
	}
	if uint32(c) <= uint32(i) {
		Y = i
		Z = d
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ay != 35 {
		Y = i
		Z = d
		goto i
	}
	al = i + 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	j = 0
	if uint32(d-37) < 4294967261 {
		r = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) <= uint32(D) {
		r = j
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch am - 43 {
	case 0, 2:
		goto x
	default:
		E = D
		an = 1
	}
y:
	F = base.I32_div_u_s(int32(2147483647), d)
	if uint32(c) <= uint32(E) {
		goto z
	}
	k = E
	f = j
	q = j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch V {
	case 0, 9, 10, 12, 13, 32:
		I = k
		J = f
		K = q
		goto e
	default:
	}
	if base.I32_extend8_s(V) < 0 {
		I = k
		J = f
		K = q
		goto e
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[111]))))
	if uint32(d) <= uint32(W) {
		I = k
		J = f
		K = q
		goto e
	}
	ao = 1
	if F < f {
		G = ao
		H = f
		goto j
	}
	if f == F {
		goto B
	}
C:
	G = q
	H = d*f + W
j:
	ap = k + 1
	if ap != c {
		k = ap
		f = H
		q = G
		goto A
	}
	I = c
	J = H
	K = G
e:
	if K&255 != 0 {
		goto D
	}
	aq = J
E:
	ar = I
	X = aq
F:
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if an != 0 {
		goto G
	}
	as = 0 - X
H:
	r = as
a:
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if al == at {
		aa = ab
		goto h
	}
	Y = at
	Z = r
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	aa = Z
h:
	m.G0 = g + 16
	m.StepsLeft = b
	return aa
I:
	P = O
	goto f
b:
	O = N + 1
	if uint32(O) < uint32(s) {
		l = O
		goto k
	}
	goto I
l:
	n = l + 1
	ac = 37
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ac - 10 {
	case 0, 3:
		goto K
	default:
	}
	if s != n {
		goto L
	}
	N = s
	goto b
K:
	N = n - 1
	goto b
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	n = n + 1
	ac = aw
	goto J
m:
	Q = v + 1
	if Q == c {
		d = o
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch ax - 43 {
	case 0, 2:
		d = o
		goto c
	default:
		w = Q
		af = base.B2i32(ae != 45)
		goto n
	}
o:
	aj = w
	T = 0
	goto u
q:
	if u*x^2147483647 < S {
		y = ag
		z = x
		goto g
	}
	goto r
s:
	ai = 2147483647
	goto t
v:
	ak = T
	goto w
x:
	U = D + 1
	if U == c {
		r = j
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch az - 43 {
	case 0, 2:
		r = j
		goto a
	default:
		E = U
		an = base.B2i32(am != 45)
		goto y
	}
z:
	ar = E
	X = 0
	goto F
B:
	if d*F^2147483647 < W {
		G = ao
		H = F
		goto j
	}
	goto C
D:
	aq = 2147483647
	goto E
G:
	as = X
	goto H
}
func Fn15648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn15669(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn14966(m, l1, k, f, e+k, f, d+12)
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
func Fn15677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, g, h, i, j, k, f, l, n, o, p, d int32
	e = 6
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(b+5) {
		d = e
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(g)
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(h)
		i = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(i)
		j = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
		k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(k)
		f = b + 8
		if uint32(l2) < uint32(f) {
			d = e
		} else {
			l = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
			*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(l)
			n = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
			*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(n)
			o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
			p = 1
			*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(p)
			*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(o)
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			d = 0
		}
	}
	return d
}
func Fn15715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn15842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn15844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn15923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = 22281392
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
	c = 22281296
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
func Fn15959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = 22290928
		goto b
	}
	if 23 < uint32(l2-8208) {
		goto e
	}
	a = -8208
	b = 22291024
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
	b = 22290880
	goto b
d:
	a = -160
	b = 22290896
	goto b
e:
	return -1
}
func Fn15965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = 22291680
		goto a
	}
	if uint32(l2-8208) < 48 {
		a = -8208
		b = 22292880
		goto a
	}
	if 23 < uint32(l2-8464) {
		goto d
	}
	a = -8464
	b = 22292928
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
	b = 22291648
	goto a
d:
	return -1
}
func Fn15967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = 22292048
	goto b
d:
	a = -1024
	b = 22292080
	goto b
e:
	a = -8208
	b = 22292320
	goto b
}
func Fn16207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn16176(m, l0, e, e)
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
	Fn16169(m, l0, g, 9)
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
	u = Fn2140(m, t, g, 9)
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
func Fn16250(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn15752(m, f, 2)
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
	l = Fn16251(m, l0, e<<1)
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
func Fn16277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, h, i, j, k, d, l, e, c, n, o, p, q, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	if l2 < f {
		b = l3
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113])))
	if g < l2 {
		b = l3
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114])))
	if l1 < h {
		b = l3
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	if i < l1 {
		b = l3
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j+l2<<2)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(k+l1))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[116])))
	if d == l {
		goto b
	}
	c = l0 + d<<2
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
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
func Fn16295(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a float64
	b = float64(0)
	if base.F64_lt(l0, float64(-1)) != 0 {
		a = b
		goto a
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto b
	}
	if base.F64_lt(l0, float64(1)) == 0 {
		a = b
		goto a
	}
	a = base.F64_add(base.F64_mul(l0, base.F64_mul(l0, base.F64_mul(base.F64_add(base.F64_add(l0, l0), float64(-3)), float64(0.9200000166893005)))), float64(1))
a:
	return a
b:
	return base.F64_add(base.F64_mul(l0, base.F64_mul(l0, base.F64_mul(base.F64_sub(float64(-3), base.F64_add(l0, l0)), float64(0.9200000166893005)))), float64(1))
}
func Fn16485(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[118]))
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
	j = Fn728(m, f, 8981005, c)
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
	n = *(*int32)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[119])))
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
	Fn698(m, 2, 8474044, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16523(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn16520(m, 16)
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
	p = *(*int32)(unsafe.Add(b, _consts[121]))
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
	k = *(*int32)(unsafe.Add(b, _consts[120]))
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
func Fn16671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, p, q, r, s, c, J, K, L, N, g, O, t, u, h int32
	var i, v, j, w, x, y, z, e, A, B, k, C, D, E, l, F int32
	var G, n, H, I, o int32
	f = 0
	if l2 == f {
		o = f
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d == 0 {
		o = f
		goto a
	}
	p = 31
	q = l2 >> (uint(p) % 32)
	r = l2 ^ q - q
	s = d >> (uint(p) % 32)
	c = d ^ s - s
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	if J <= c {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = N
c:
	O = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	t = int32(uint32(r) >> 16)
	u = r & 65535
	h = g
	i = O
	v = c
	j = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	x = 65535
	y = w & x
	z = y * u
	e = 16
	A = int32(uint32(w) >> (uint(e) % 32))
	B = A * u
	k = B + y*t + int32(uint32(z)>>(uint(e)%32))
	C = z&x + j + k<<(uint(e)%32)
	*(*int32)(unsafe.Add(b, uint32(h))) = C
	D = A * t
	if uint32(k) < uint32(B) {
		goto e
	}
	E = D
f:
	l = int32(uint32(k)>>(uint(e)%32)) + E + base.B2i32(uint32(C) < uint32(j))
	F = 4
	G = v - 1
	if G != 0 {
		h = h + F
		i = i + F
		v = G
		j = l
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(g+c<<2))) = l
	n = 0
	H = c + base.B2i32(l != n)
	if l2^d < n {
		goto g
	}
	I = H
h:
	o = I
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = o
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	K = Fn16523(m, l0, c+1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		g = K
		goto c
	}
	m.StepsLeft = a
	return
e:
	E = D + 65536
	goto f
g:
	I = n - H
	goto h
}
func Fn16822(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn4558(m)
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
	Fn16760(m, c, l-d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	p = Fn4604(m, o, c)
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
	s = Fn4438(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn4647(m, s, 1)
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
	x = Fn4604(m, w, c)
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
}
func Fn17030(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn728(m, s, 8389582, c)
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
	Fn696(m, 1, 4, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn696(m, 2, 4, e)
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
func Fn17403(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, n, o, p, q, r, c, s, g, h, t, d, i int32
	var u, j, v, w, x int32
	_ = q
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 0
	if base.B2i32(d == i)|base.B2i32(d == l0+20) == i {
		goto i
	}
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if v != 19700503 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if w != 19641227 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17080(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	f = 57644584
	k = *(*int32)(unsafe.Add(a, _consts[122]))
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[122]))
	if l != 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if n == 0 {
		goto j
	}
k:
	p = *(*int32)(unsafe.Add(a, _consts[122]))
	if p != 0 {
		goto b
	}
	q = 57644176
	r = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = f
	*(*int32)(unsafe.Add(a, _consts[125])) = r
	*(*int32)(unsafe.Add(a, _consts[122])) = f
b:
	c = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = s - 1
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 0 {
		c = g
		goto l
	}
	goto f
j:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(o)
	goto k
g:
	m.StepsLeft = b - 1
	Fn17080(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto h
	}
d:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn17080(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn17407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 55052840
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
func Fn17408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 55052840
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
func Fn17426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, i, j, k, e, l, n int32
	f = m.G0
	c = f - 144
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < g {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	d = c + 32
	base.MemoryFill(m, d, int32(0), int32(112))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if h != 0 {
		goto d
	}
	e = l0
e:
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = -1
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 55052856
	m.StepsLeft = a - 1
	Fn17425(m, e, c+12, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	Fn17403(m, c+32)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	goto b
d:
	m.StepsLeft = a - 1
	i = Fn17422(m, l0, l1, d, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < k {
		goto f
	}
	e = i
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn17434(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn17459(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, d, e, f, j, g, h, k, i, l, a int32
	b = 0
	d = int32(*(*int8)(unsafe.Add(c, uint32(l0))))
	if uint32((d-48)&255) <= 9 {
		goto b
	}
	h = d - 65
	if 25 < uint32(h) {
		a = b
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(c, uint32(l0)+1)))
	i = k - 65
	if 25 < uint32(i) {
		a = b
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	if l != 0 {
		a = b
		goto a
	}
	a = h*26 + i + 1001
a:
	return a
b:
	e = int32(*(*int8)(unsafe.Add(c, uint32(l0)+1)))
	if uint32((e-58)&255) < 246 {
		a = b
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(c, uint32(l0)+2)))
	if uint32((f-58)&255) < 246 {
		a = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	if j != 0 {
		a = b
		goto a
	}
	g = 10
	return (d*g+e)*g + f - 5327
}
func Fn17499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, P, i, Q, R, j, S, T, w, U, c, f, k, V, x, r int32
	var s, y, W, z, A, B, C, D, E, F, d, e, G, X, H, Y int32
	var I, Z, J, aa, l, ab, ac, ad, ae, K, af, n, ag, L, g, ah int32
	var h, o, ai, t, u, N, p, O, aj, q int32
	v = 0
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	j = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, i+12, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if j == 0 {
		q = v
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < T {
		q = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if w < 0 {
		goto f
	}
	c = w
g:
	f = l0 + 4
	m.StepsLeft = b - 1
	k = Fn17196(m, f, c+1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	if c <= 0 {
		goto c
	}
	x = c & 7
	if x == 0 {
		goto i
	}
	r = j
	s = k
	y = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(W)
	z = s + 2
	A = 1
	B = r + A
	C = y - A
	if C != 0 {
		r = B
		s = z
		y = C
		goto j
	}
	D = B
	E = z
	F = c & -8
k:
	if uint32(c) < 8 {
		goto c
	}
	d = D
	e = E
	G = F + 8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(X)
	H = 2
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*uint16)(unsafe.Add(a, uint32(e+H))) = uint16(Y)
	I = 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+H))))
	*(*uint16)(unsafe.Add(a, uint32(e+I))) = uint16(Z)
	J = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*uint16)(unsafe.Add(a, uint32(e+J))) = uint16(aa)
	l = 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+I))))
	*(*uint16)(unsafe.Add(a, uint32(e+l))) = uint16(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(ae)
	K = G - l
	if l < K {
		d = d + l
		e = e + 16
		G = K
		goto l
	}
c:
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(k+c<<1))) = uint16(af)
	if c < -1 {
		goto d
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if n&16 == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = n & 2
	if L != 0 {
		goto m
	}
	g = ag
n:
	if c == -1 {
		goto o
	}
	if c < g {
		goto p
	}
	N = g
q:
	p = N
r:
	if p <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	O = n | -32
t:
	aj = O & 65519
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aj)
d:
	q = f
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return q
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	U = Fn24553(m, j)
	a = m.M
	b = m.StepsLeft
	c = U
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	q = 0
	goto a
i:
	D = j
	E = k
	F = c
	goto k
m:
	g = 29
	goto n
o:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if L != 0 {
		goto u
	}
	h = ah
v:
	if g <= 0 {
		u = h
		goto e
	}
	o = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ai == 0 {
		u = o
		goto e
	}
	t = o + 2
	if uint32(t) < uint32(h+g<<1) {
		o = t
		goto w
	}
	u = t
e:
	p = (u - h) >> 1
	goto r
u:
	h = l0 + 10
	goto v
p:
	N = c
	goto q
s:
	O = n&31 | p<<5
	goto t
}
func Fn17678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17778(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = 57644812
	n = *(*int32)(unsafe.Add(a, _consts[126]))
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[126]))
	if o != 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if p == 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[126]))
	if r != 0 {
		goto b
	}
	s = 57644176
	t = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = g
	*(*int32)(unsafe.Add(a, _consts[127])) = t
	*(*int32)(unsafe.Add(a, _consts[126])) = g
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
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(q)
	goto h
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17343(m, x, c)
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
func Fn17809(m *base.Module, l0 int32) {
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
	j = Fn17523(m, c+60)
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
	Fn17093(m, c)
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
	Fn17303(m, f)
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
	Fn17093(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
k:
	m.StepsLeft = a - 1
	Fn17303(m, g)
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
	Fn17093(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto h
m:
	m.StepsLeft = a - 1
	Fn17303(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, d, i, j, e, k, l, n, o, p, q, r, s, t int32
	var f int64
	_, _, _ = n, q, s
	g = m.G0
	c = g - 144
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l5)))
	if 0 < h {
		goto b
	}
	if l4 != 0 {
		goto c
	}
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(c)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(c))) = f
	d = c + 80
	m.StepsLeft = a - 1
	Fn17194(m, d, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+12)) = uint16(j)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 23198628
	e = c + 8
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, e, l5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17218(m, e, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn17192(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn17192(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 16
	goto b
a:
	m.StepsLeft = a
	return
}
func Fn17852(m *base.Module, l0 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[128]))
	if l == 2 {
		goto c
	}
	n = 57645040
	e = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if o == e {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, _consts[128]))
	if q == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[128]))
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
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	if j == i {
		c = i
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	c = v
	goto a
c:
	h = *(*int32)(unsafe.Add(a, _consts[129]))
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
	s = Fn17848(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = s
	m.StepsLeft = b - 1
	Fn17096(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[131])) = 10917
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[129])) = u
	*(*int32)(unsafe.Add(a, _consts[128])) = 2
	goto b
e:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(p)
	goto f
d:
	goto h
g:
	f = 1
	*(*int32)(unsafe.Add(a, _consts[128])) = f
	g = f
	goto d
i:
	m.StepsLeft = b
	return 0
}
func Fn17932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn24546(m, f, g)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn17078(m, 224)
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
	Fn17591(m, l1)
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
	*(*int32)(unsafe.Add(b, uint32(c))) = 55169136
	d = *(*int32)(unsafe.Add(b, uint32(l1)+220))
	m.StepsLeft = a - 1
	j = Fn17528(m, c+16, l0)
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
	Fn17591(m, l1)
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
func Fn18014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, c, l, f, g, h, n, i, o, j, p, q, r, s, e int32
	d = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l5)))
	if d < l {
		e = d
		goto a
	}
	if l2 != 0 {
		goto b
	}
	f = 1
c:
	g = 0
	if l3|base.B2i32(l4 == g) != 0 {
		goto d
	}
	h = g
e:
	if h == 0 {
		goto f
	}
	if l2 < 0 {
		goto g
	}
	i = l2
h:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	if l4 < 0 {
		goto i
	}
	j = l4
j:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(b, uint32(c))) = l3
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+52))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c+8, c, l5)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto k
	}
	e = r
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
b:
	f = l1
	goto c
d:
	h = f
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	e = d
	goto a
g:
	m.StepsLeft = a - 1
	n = Fn24553(m, l1)
	b = m.M
	a = m.StepsLeft
	i = n
	goto h
i:
	m.StepsLeft = a - 1
	o = Fn24553(m, l3)
	b = m.M
	a = m.StepsLeft
	j = o
	goto j
k:
	m.StepsLeft = a
	return 0
}
func Fn18035(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn18166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var l, a, e, d, f, g, h, n, o, i, p, j, k int32
	l = m.G0
	a = l - 32
	m.G0 = a
	if l4 != 0 {
		goto a
	}
	e = 1
b:
	d = 0
	if base.B2i32(e == d)|(base.B2i32(l1 == d)&base.B2i32(l2 != d)|base.B2i32(l4 < d)) == d {
		goto c
	}
	k = 0
d:
	m.G0 = a + 32
	m.StepsLeft = c
	return k
a:
	e = l3
	goto b
c:
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+31)) = uint8(f)
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	if l3 != 0 {
		goto e
	}
	g = f
f:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	if l3 != 0 {
		goto g
	}
	h = a + 31
h:
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 55174332
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 0
	m.StepsLeft = c - 1
	Fn18163(m, l0, l1, l2, a+8, a+4)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+20))
	i = 0
	p = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if p <= i {
		goto j
	}
	j = i
k:
	k = j
	goto d
e:
	g = l4
	goto f
g:
	h = l3
	goto h
i:
	m.StepsLeft = c
	return 0
j:
	j = o
	goto k
}
func Fn18187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, e, c, p, f, q, g, d, h, i int32
	b = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j <= b {
		goto c
	}
	i = 0
d:
	return i
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 55173476 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		d = b
		goto a
	}
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	h = 0
h:
	i = h
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	return 0
a:
	h = d
	goto h
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if p != 0 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if q != 0 {
		goto i
	}
	g = 8435968
j:
	d = g
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if o != 0 {
		goto k
	}
	e = n + 88
l:
	c = e
	goto b
g:
	c = l0 + 20
	goto b
k:
	e = l0 + 20
	goto l
i:
	g = f
	goto j
}
func Fn18312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, d, n, o, e, f, p, b, g, h, i, j, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, k, D, E, F int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto a
	}
	m.StepsLeft = c - 1
	d = Fn17372(m, 0, 8611286, l1, 11256, l0, l2)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto a
	}
	e = 0
	if d == e {
		b = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == 0 {
		b = e
		goto c
	}
	m.StepsLeft = c - 1
	p = Fn17353(m, f)
	a = m.M
	c = m.StepsLeft
	b = p + f
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g <= 75 {
		goto d
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	j = Fn17624(m, h, h, b+g, i-g, l2)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(0 < r) {
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		t = *(*int32)(unsafe.Add(a, uint32(b)+32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(t)
		u = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(u)
		v = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(v)
		w = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(w)
		x = *(*int32)(unsafe.Add(a, uint32(b)+56))
		*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(x)
		y = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(y)
		z = *(*int32)(unsafe.Add(a, uint32(b)+60))
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(z)
		A = *(*int32)(unsafe.Add(a, uint32(b)+64))
		*(*uint16)(unsafe.Add(a, uint32(l0)+18)) = uint16(A)
		B = *(*int32)(unsafe.Add(a, uint32(b)+68))
		*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(B)
		C = *(*int32)(unsafe.Add(a, uint32(b)+48))
		*(*uint16)(unsafe.Add(a, uint32(l0)+22)) = uint16(C)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b + i
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b + s
		k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+26)) = uint16(k)
		D = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(D)
		E = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*uint16)(unsafe.Add(a, uint32(l0)+30)) = uint16(E)
		F = int32(uint32(k)>>3) - 65
		*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(F)
	}
a:
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	m.StepsLeft = c
	return
}
func Fn18325(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = Fn18296(m, F, j, u, k, 65536, l, l, h+12)
	a = m.M
	b = m.StepsLeft
	if G == l {
		goto b
	}
	n = int32(uint32(G)>>24) | 1
	goto a
C:
	m.StepsLeft = b - 1
	Q = Fn17119(m, u+t<<1)
	a = m.M
	b = m.StepsLeft
	v = Q
	goto D
}
func Fn18442(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c float64
	var d, j, k, f, g, h, i, l int32
	e = float64(0)
	m.StepsLeft = a - 1
	d = Fn18440(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 0 < k {
		c = e
		goto a
	}
	switch l1 {
	case 0:
		f = 4
		g = d
		goto b
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 16
	m.StepsLeft = a
	return float64(0)
c:
	m.StepsLeft = a
	return float64(0)
a:
	m.StepsLeft = a
	return c
b:
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if 10 <= uint32(h) {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d+f)))
	if i < 2 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(h<<2)+uint32(_consts[132])))
	c = base.F64_div(base.F64_convert_i32_u(i), base.F64_convert_i32_s(l))
	goto a
d:
	f = 12
	g = d + 8
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 3
	m.StepsLeft = a
	return float64(0)
}
func Fn18624(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn18432(m, h, t, i, c+12, l2)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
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
	r = Fn17186(m, l0, l1+80)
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
	v = Fn17180(m, l0, h, 3)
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
	A = Fn17119(m, f)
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
func Fn18707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn17158(m, q, c, l1+8)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	t = Fn17158(m, s, c, l1+32)
	a = m.M
	b = m.StepsLeft
	if (r|t)&255 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	w = Fn17158(m, u, v, e+12)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = b - 1
	Fn18708(m, l0, l1, l3)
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
	I = Fn17158(m, H, h, l1+8)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	K = Fn17158(m, J, h, l1+32)
	a = m.M
	b = m.StepsLeft
	if (I|K)&255 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	O = Fn17158(m, L, N, g+12)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = g + 16
	m.StepsLeft = b - 1
	Fn18708(m, l0, l1, l3)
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
func Fn18931(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn17078(m, aq+1)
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
	Fn17080(m, S)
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
func Fn18983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, e, j, k, d, l, n, o, p, q, f, r, g, h, s int32
	_, _ = k, o
	m.StepsLeft = b - 1
	c = Fn17078(m, 284)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55394524
	m.StepsLeft = b - 1
	k = Fn18628(m, c+4)
	a = m.M
	b = m.StepsLeft
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 152
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 55399164
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	o = Fn18637(m, c+4, n, l1, 49, l2)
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
	Fn18728(m, q, 4099, f, -1, h, l2)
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
func Fn19035(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, d, i, k, e, l, n, o, p, f, j, q, r, s int32
	var t, u, v, w, x, y int32
	_, _, _ = q, s, u
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55400292
	g = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if c < g {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = 55420680
	m.StepsLeft = a - 1
	q = Fn18502(m, l0+1112)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn18502(m, l0+952)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn17192(m, l0+828)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+20)))
	if w != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return l0
c:
	h = g
	d = c
	i = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(b, uint32(k+d)))
	if e != 0 {
		goto g
	}
	f = h
h:
	j = i + 1
	if j < f {
		h = f
		d = d + 8
		i = j
		goto f
	}
	goto d
g:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)+120))
		f = p
		goto h
	}
a:
	m.StepsLeft = a
	return 0
e:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn17080(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, c, i, j, f, k, g, l, n, o, p, q, e int32
	var r, s int64
	d = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < i {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+528)) = r
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l1)+520)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l1 + 520
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(k)
	g = 260
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	o = Fn19123(m, n, l1+g, c+12, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	e = l1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 536
	e = d
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn19247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn19102(m, d, l1, l2, base.B2i32(g == 219), l3)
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
func Fn19340(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55421848
	e = 23198628
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = e
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(d)
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if l1&32768 != 0 {
		goto c
	}
	f = 1
d:
	m.StepsLeft = a - 1
	g = Fn18423(m, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = g
	h = l0 + 4
	m.StepsLeft = a - 1
	k = Fn17679(m, g, c)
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
	o = Fn17198(m, h, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	q = Fn17192(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55421912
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
	Fn17175(m, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19448(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn17078(m, 2848)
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
	o = Fn18450(m, e, l1)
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
	Fn19414(m, l0, c+12)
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
	k = Fn19415(m, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17093(m, k)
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
func Fn19557(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn19636(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn17192(m, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, c)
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
func Fn19683(m *base.Module, l0 int32) int32 {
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
func Fn19887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn19894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn19890(m, l0, d+10, h)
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
func Fn19954(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))))
	u = int32(uint32(y)>>2) & 1
	goto i
j:
	p = z
	goto k
}
func Fn19985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn17078(m, 88)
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
	Fn17338(m, l0+60, c, l3)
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
	i = Fn17186(m, c+4, l1)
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
func Fn20200(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, f, h, i, d, j, e, k int32
	var l, n, o, p, q int64
	_ = h
	m.StepsLeft = b - 1
	c = Fn17078(m, 88)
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
	return c
a:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 55442048
	f = 4
	m.StepsLeft = b - 1
	h = Fn17186(m, c+f, l0+f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55442156
	l = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = l
	m.StepsLeft = b - 1
	d = Fn17078(m, 32)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
	q = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = q
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d))) = 55441916
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	n = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	goto e
}
func Fn20255(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, d, l, n, o, e, p, q, r, f, s, t, u int32
	var g, v, w, x int32
	var h int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55442576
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
	w = Fn20503(m, l0)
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
func Fn20257(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, d, l, n, o, e, p, q, r, f, s, t, u int32
	var g, v, w, x, y int32
	var h int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55442576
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
	w = Fn20503(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, w)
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
func Fn20274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, f, j, k, l, n, o, p, q, r, s, t, u, g, h int32
	var c, v, d int32
	_ = p
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < i {
		goto b
	}
	f = 57648308
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[134]))
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if l == 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[134]))
	if o != 0 {
		goto a
	}
	p = 57644176
	q = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, _consts[124])) = f
	*(*int32)(unsafe.Add(a, _consts[135])) = q
	*(*int32)(unsafe.Add(a, _consts[134])) = f
a:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if r == 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if g == 0 {
		d = e
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	c = 1
i:
	if h <= c {
		d = c
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l2+c<<2))) = v
	d = c + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn17099(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(n)
	goto e
f:
	m.StepsLeft = b - 1
	Fn20271(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto g
	}
	m.StepsLeft = b
	return
h:
	c = 0
	goto i
}
func Fn20337(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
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
	c = Fn20302(m, l1)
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
	Fn17175(m, l3)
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
	w = Fn17189(m, l3, h, j, s, 0, -1)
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
func Fn20361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, e, l, n, d, f, g, h, o, p int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn17175(m, l3)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if uint32(k) < 32 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn20362(m, l1, c+12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 0 < n {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if d == 0 {
		goto a
	}
	f = l2 - 16
	if f != 0 {
		goto c
	}
	g = d
d:
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	m.StepsLeft = a - 1
	Fn17185(m, l3, 1, c+8, -1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = p
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return l3
b:
	m.StepsLeft = a
	return 0
c:
	if f != 16 {
		goto a
	}
	g = d + 4
	goto d
}
func Fn20422(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, d, j, k, l, e, n, o, p, f, q, r, s int32
	var t, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55444528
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
	t = Fn20503(m, l0)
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
func Fn20423(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, i, d, j, k, l, e, n, o, p, f, q, r, s int32
	var t, u, v int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55444528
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
	t = Fn20503(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, t)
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
func Fn20768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, d, j, k int32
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55456836
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g <= c {
		goto a
	}
b:
	m.StepsLeft = b
	return l0
a:
	base.MemoryFill(m, l0+4, int32(0), int32(220))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = d
	if d == 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn20762(m, l0, l2, 0, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
}
func Fn20776(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var e, f, g int32
	var c, d, b float64
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e <= 0 {
		goto c
	}
d:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
c:
	c = float64(1.838821689216e+17)
	if base.F64_gt(l1, c) != 0 {
		goto e
	}
	d = float64(-1.84303902528e+17)
	if base.F64_lt(l1, d) != 0 {
		goto f
	}
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807)) == 0 {
		b = l1
		goto b
	}
	goto a
b:
	*(*float64)(unsafe.Add(a, uint32(l0)+232)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16777217
	base.MemoryFill(m, l0+8, int32(0), int32(216))
	goto d
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if f != 0 {
		b = c
		goto b
	}
	goto a
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if g != 0 {
		b = d
		goto b
	}
	goto a
	goto a
}
func Fn20790(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, k, e, l, n, o, p, q, r, s, t, u int32
	var v, f, w, x, y, c int32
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
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = y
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
func Fn20811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(b, uint32(l1<<4+l2<<2)+uint32(_consts[136])))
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
func Fn20967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, f, k, g, h, l, n, o, e, i, p, q, r, s int32
	_, _ = l, r
	j = m.G0
	c = j - 80
	m.G0 = c
	if base.B2i32(l1 < 0)|base.B2i32(l3 <= l1) != 0 {
		goto b
	}
	if l4 == 0 {
		goto c
	}
	o = 2
	*(*uint16)(unsafe.Add(b, uint32(c)+20)) = uint16(o)
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 23198628
	e = c + 12
	i = 1
	m.StepsLeft = a - 1
	Fn18962(m, e, l4, i, i, l5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18963(m, e, l2+l1<<6, l0, l5)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn18961(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return
c:
	d = l2 + l1<<6
	f = 0
	k = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(d)+4)))
	if g < f {
		goto d
	}
	h = g >> 5
e:
	m.StepsLeft = a - 1
	l = Fn17230(m, l0, d, f, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	h = k
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn20977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, E, f, F, c, u, g, o, h, G, d, i, H, p, I, v int32
	var w, q, J, r, j, K, x, y, L, z, N, s, k, A, O, B int32
	var P, Q, e, R, t, l, C, S, D, T, U int32
	_, _, _ = L, R, T
	n = 0
	E = m.G0
	f = E + -64
	m.G0 = f
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	if l3 <= n {
		goto b
	}
	c = l2
	u = -1
	g = n
	o = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if i&17 != 0 {
		p = h
		goto c
	}
	if i&2 != 0 {
		p = l0 + 6
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = H
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < 0 {
		goto g
	}
	v = i >> 5
h:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	q = base.I32_extend16_s(w)
	if w&17 != 0 {
		r = h
		goto d
	}
	if q&2 != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = J
d:
	j = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q < j {
		goto j
	}
	x = q >> 5
k:
	y = 0
	m.StepsLeft = b - 1
	L = Fn18296(m, p+l1<<1, v-l1, r, x, y, d+8, d+4, d+12)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if s < y {
		goto l
	}
	k = s >> 5
m:
	if z != k {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = Q
a:
	m.G0 = d + 16
	R = base.B2i32(g < e)
	if g < e {
		goto p
	}
	t = g
q:
	if g < e {
		goto r
	}
	l = u
s:
	C = o + 1
	if l3 != C {
		c = c - -64
		u = l
		g = t
		o = C
		goto f
	}
	if l < 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn20786(m, l4, 2, l*3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	D = l1 + t
t:
	m.StepsLeft = b - 1
	T = Fn17192(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	m.G0 = f - -64
	m.StepsLeft = b
	return D
b:
	D = 0 - l1
	goto t
g:
	v = I
	goto h
i:
	r = c + 6
	goto d
j:
	x = K
	goto k
l:
	k = N
	goto m
n:
	if k == 0 {
		e = j
		goto a
	}
	A = k - 1
	if z != A {
		e = j
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s&2 != 0 {
		goto u
	}
	B = O
v:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1+B))))
	if P != 46 {
		e = j
		goto a
	}
	goto o
u:
	B = c + 6
	goto v
p:
	t = e
	goto q
r:
	l = o
	goto s
e:
	m.StepsLeft = b
	return 0
}
func Fn21112(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, c, e, l, n, o, p, q, r, f, s, g, d int32
	var t, u int32
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	i = Fn737(m, l1, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = k - 8
	m.StepsLeft = b - 1
	e = Fn5015(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn115(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(o)+48)) = l0
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(p)+56)) = 13
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(q)+64)) = 55468544
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		f = 0
		*(*int32)(unsafe.Add(a, uint32(r)+68)) = f
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(s)+104)) = 13330
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
		*(*int32)(unsafe.Add(a, uint32(g)+96)) = 776
		*(*int32)(unsafe.Add(a, uint32(g)+88)) = d
		u = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(u)+80)) = f
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn21155(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn3245(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	e = 9076928
d:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if l1 != 0 {
		goto e
	}
	f = 9076928
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	j = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	Fn4523(m, j, 8514805, c)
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
	Fn4984(m, d)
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
	e = 9025811
	goto d
e:
	f = l1
	goto f
}
func Fn21157(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn4487(m, l0, l1)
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
	r = Fn524(m, g, 8747405, g)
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
func Fn21212(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn1122(m)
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
	l = Fn24553(m, e)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = l
e:
	v = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(c))) = v
	m.StepsLeft = a - 1
	Fn17194(m, c+16, c)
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
	q = Fn20505(m, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20775(m, l0, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	t = Fn17192(m, c+16)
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
	Fn18201(m, l1, 8677435)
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
	Fn18201(m, 1, 8997436)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21296(m *base.Module, l0 int32, l1 int32) {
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
	Fn21295(m, l0)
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
	c = Fn24553(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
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
func Fn21359(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn21348(m, z, f)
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
	B = Fn17657(m, l1, f)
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
func Fn21360(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn21348(m, z, f)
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
	B = Fn17657(m, l1, f)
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
func Fn21377(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn21347(m, z, f)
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
	B = Fn17657(m, l1, f)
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
func Fn21378(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn21347(m, z, f)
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
	B = Fn17657(m, l1, f)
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
func Fn21516(m *base.Module, l0 int32) int32 {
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
	e = Fn17078(m, 148)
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
	d = Fn21520(m, e, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 55481432
	f = 80
	m.StepsLeft = a - 1
	l = Fn17186(m, d+f, l0+f)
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
	h = Fn17300(m, 11149, 10740, g, 7, c+12)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = h
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if !(0 < q) {
		*(*int32)(unsafe.Add(b, uint32(h)+20)) = 13707
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn21568(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, h, i, j, f, k, l, g, n, o, p, q, r int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55482408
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
	Fn17093(m, c)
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
	Fn17080(m, q)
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
	Fn17080(m, i)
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
	Fn17361(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	n = Fn17664(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17093(m, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21642(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, e, o, p, f, q, r, s, c, g, h, t, u int32
	var v, w, i int32
	var x, y, j int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	l = Fn19693(m, k, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	i = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = i
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	e = *(*int32)(unsafe.Add(a, uint32(d)+40))
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if e < o {
		goto c
	}
d:
	m.StepsLeft = b - 1
	q = Fn19700(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	c = s
	g = q
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+40))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h <= t {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	v = *(*int32)(unsafe.Add(a, uint32(u)+40))
	m.StepsLeft = b - 1
	y = m.T0[v].(func(*base.Module, int32) int64)(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = y
g:
	m.StepsLeft = b
	return base.I32_wrap_i64(j)
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+48))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(p+e<<1))))
	if uint32(f) <= 55295 {
		c = d
		g = f
		goto e
	}
	goto d
f:
	x = *(*int64)(unsafe.Add(a, uint32(c)+32))
	j = x + base.I64_extend_i32_u(h)
	goto g
}
func Fn21689(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, d, j, k, l, f, c, g, n, h, o, p, q int32
	m.StepsLeft = a - 1
	Fn4700(m, l0-24)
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
	Fn18195(m, l0-40)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4413(m, l0)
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
	Fn4984(m, c)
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
	Fn24566(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn21695(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn708(m, c, h)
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
	Fn691(m, j, l, 0, n, k)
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
	Fn18205(m, g-16)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn21696(m, g+-64, l0, o+16)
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
	Fn690(m, f, f)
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
func Fn21896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn5049(m, e, f, j, 17)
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
func Fn21922(m *base.Module, l0 int32) int32 {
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
func Fn22269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn22316(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn728(m, h, 8908403, c)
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
	n = Fn22292(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4586(m, n)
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
	Fn22311(m, l0+16, f, r, 0, 1)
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
	Fn4523(m, e, 8762906, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22350(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn22320(m, l0-56)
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
	Fn3258(m, e, l0, i, c, d, d, d, d)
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
	n = Fn4713(m, c, 0)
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
	Fn4700(m, c)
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
func Fn22355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, e, l, n, o, p, q, r, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if g&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn4489(m, l0, l1, 2, 0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	if l3 != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if j != 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&64 != 0 {
		goto f
	}
	e = 262
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	o = Fn22297(m, l0-56, n, c, l2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = o
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b - 1
	q = Fn4470(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		d = q
		goto c
	}
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	goto e
f:
	e = 6
	goto g
}
func Fn22374(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3258(m, i, r, s, c, c, c, c, c)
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
func Fn22412(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn22404(m, l1, 1)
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
	Fn22405(m, l1)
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
	k = Fn131(m, i, j, d, 8435815, 6, c, d, d, d)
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
	s = *(*int32)(unsafe.Add(b, _consts[16]))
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
	o = Fn4739(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4700(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[16]))
	if r == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn22417(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn131(m, l, n, d, 8604866, 11, c, d, d, d)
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
	t = Fn738(m, l1, s, 1, c, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4700(m, c)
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
	f = 0
	m.StepsLeft = a - 1
	Fn4523(m, f, 8777365, f)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22453(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, d, i, e, j, k, l, n, o, p, q, r, s int32
	_ = p
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if i == -1 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d-39))))
	if k&1 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d-16)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = 0
	m.StepsLeft = b - 1
	Fn4523(m, e, 8777365, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	p = Fn545(m, o, 0, 8983924, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22516(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn24553(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn5032(m, c&-8+24)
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
	f = 0
	m.StepsLeft = a - 1
	Fn4523(m, f, 8754946, f)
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
func Fn22629(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = *(*int32)(unsafe.Add(b, _consts[140]))
	if i != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+52)))
	if k&4 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn22625(m, c+8, l0, l1)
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
	u = Fn4615(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
f:
	m.StepsLeft = a - 1
	Fn22627(m, c+8)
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
	Fn4523(m, e, 8762963, e)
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
	n = Fn4615(m, l0, l)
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
	r = Fn4612(m, l0, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto f
}
func Fn22679(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, h, f, g, i, d, j, k, e, l int32
	m.StepsLeft = c - 1
	b = Fn5007(m)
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
func Fn22682(m *base.Module, l0 int32, l1 int32) {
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
	Fn4984(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
	m.StepsLeft = c
	return
}
func Fn22684(m *base.Module, l0 int32, l1 int32) {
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
	Fn4984(m, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
	m.StepsLeft = c
	return
}
func Fn22689(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3258(m, e, l0, i, c, d, d, d, d)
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
	n = Fn4713(m, c, 0)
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
	Fn4700(m, c)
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
func Fn22690(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, f, g, d, h, p, q, r, i int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn728(m, k, 8627448, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = o - 12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = f & 4
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(g == d)|base.B2i32((f^h)&2 == d) == d {
		goto c
	}
	i = h&3 | g
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[141]))
	m.StepsLeft = b - 1
	q = Fn524(m, p, 8598972, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5014(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn115(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 56309696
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
	Fn4523(m, g, 8736448, g)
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
func Fn22787(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
func Fn22800(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3258(m, e, l0, i, c, d, d, d, d)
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
	n = Fn4713(m, c, 0)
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
	Fn4700(m, c)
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
func Fn22972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn24553(m, 11112196)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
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
	base.MemoryCopy(m, e, int32(11112196), c)
	goto d
}
func Fn22984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn12438(m, o, l1, l2, e)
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
	Fn24279(m, d, 2, 8400189, d)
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
	Fn24279(m, f, 2, 8902913, f)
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
func Fn22994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, q, n, r, o, c, s, t, u, v, w, f, g, h, x, y int32
	var z, A, B, C, D, E, i, j, p, e, F, d, G, H, I, k int32
	m.StepsLeft = b - 1
	l = Fn22989(m, l0, l2)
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
	H = Fn3191(m, l, d, 0)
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
	n = Fn22987(m, l0)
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
	u = *(*int32)(unsafe.Add(a, _consts[142]))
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
	A = *(*int32)(unsafe.Add(a, _consts[142]))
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
func Fn23016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, g, d, e, c, n, o, p, q, f, r, s int32
	var t, u int32
	h = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if h == 1 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn5035(m, l1, 2, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = k
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	d = l0
	e = l1
	c = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t+c))) = uint8(u)
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b - 1
	i = Fn5036(m, l1, 2, 1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		g = i
		goto c
	}
b:
	m.StepsLeft = b
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[144]))))
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[144]))))
	*(*uint8)(unsafe.Add(a, uint32(q+c+f))) = uint8(s)
	d = d + f
	e = e - f
	c = c + 2
	goto d
}
func Fn23061(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn728(m, h, 8617548, c)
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
	Fn23183(m)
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
	n = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	d = o | p
	goto b
e:
	if e != 4096 {
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	d = l
	goto b
f:
	f = 3
	goto g
}
func Fn23110(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b, i, j, k, e, l, n, f, o, p, g, q, r, s int32
	var t, u int32
	_ = q
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	m.StepsLeft = c - 1
	j = Fn728(m, i, 8846034, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = e - n
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn23106(m, f, s, t, 0)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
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
	p = *(*int32)(unsafe.Add(a, _consts[139]))
	g = 0
	m.StepsLeft = c - 1
	q = Fn545(m, p, g, 8461540, g)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, e, f, j, k, l, n, c, o, g, p int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l2 != 0 {
		goto a
	}
	d = 0
b:
	if d != 0 {
		goto c
	}
	e = h
d:
	if e == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if g&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
a:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = i
	goto b
c:
	e = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn1942(m, l1, f+16, j, l2, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	if l == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4700(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	goto g
}
func Fn23177(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, j, c, k, d, e, l, g, n, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	goto b
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = Fn5032(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	if d != 0 {
		goto g
	}
h:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(n)
	h = e
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	goto d
e:
	h = c
	goto i
f:
	m.StepsLeft = b
	return
g:
	base.MemoryCopy(m, g, c+16, d)
	goto h
}
func Fn23218(m *base.Module, l0 int32, l1 int32) {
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
	Fn197(m, l1, f, e, e, e)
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
	Fn689(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4523(m, h, 8462118, h)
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
	l = *(*int32)(unsafe.Add(a, _consts[147]))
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
func Fn23222(m *base.Module, l0 int32, l1 int32) {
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 2 {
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
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[147]))
	if j == k {
		goto d
	}
	goto g
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn23225(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[147]))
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
func Fn23226(m *base.Module, l0 int32, l1 int32) {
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
	Fn23227(m, l0, l1, o, 0, f, g, h)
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
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	if d != 0 {
		goto i
	}
j:
	e = 0
	m.StepsLeft = b - 1
	Fn4523(m, e, 8462118, e)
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
	k = *(*int32)(unsafe.Add(a, _consts[147]))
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
func Fn23238(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, f, g, c, d, l, h, n int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	j = Fn737(m, l0, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e-16))) = l1
	*(*int64)(unsafe.Add(a, uint32(e-12))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	c = Fn24553(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto b
	}
c:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	base.MemoryCopy(m, h, g, c)
	goto c
}
func Fn23245(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, e, k, f, d, l, n, g int32
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	i = Fn737(m, l2, h)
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
func Fn23257(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if c != 0 {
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
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[147]))
	if j == k {
		goto d
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn23259(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn23236(m, h)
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
	Fn23246(m, i, j, d, l1)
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
	Fn689(m)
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
	f = *(*int32)(unsafe.Add(b, _consts[16]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = a - 1
	Fn4523(m, g, 8462118, g)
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
	o = *(*int32)(unsafe.Add(b, _consts[147]))
	if n == o {
		goto g
	}
	goto i
d:
	d = c - 32
	goto e
f:
	m.StepsLeft = a - 1
	Fn23245(m, j, d, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn23263(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, l, n, f, o, g, p, q int32
	var r int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p&33554431 == 0 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	Fn23264(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	if l == n {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn23281(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn23282(m, c+8)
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
	Fn689(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	if n == o {
		goto a
	}
	goto h
e:
	h = 6
	goto f
}
func Fn23282(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, f, c, h, i, j, k, l, n, o, e int32
	var p, q int64
	g = m.G0
	d = g - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&2097152 != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	m.StepsLeft = b - 1
	n = Fn4819(m, d+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	e = n
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
b:
	if f&2 == 0 {
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, uint32(k)+228))
		e = l
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
		*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(i)
		p = *(*int64)(unsafe.Add(a, _consts[150]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
		j = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
		*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(j)
		e = c
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn23284(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, c, f, n, o, g, p, d, h, q, i, e int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(l-16)))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d&2097152 != 0 {
		goto d
	}
	h = 2
	if d&31457279 == 0 {
		e = h
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q != 0 {
		e = h
		goto a
	}
	if d&32768 != 0 {
		goto e
	}
	i = 3
f:
	e = i
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = e
g:
	m.StepsLeft = a
	return
b:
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
c:
	f = *(*int32)(unsafe.Add(b, _consts[16]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	m.StepsLeft = a - 1
	Fn4523(m, g, 8462118, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	m.StepsLeft = a
	return
i:
	n = *(*int32)(unsafe.Add(b, uint32(f)+16))
	o = *(*int32)(unsafe.Add(b, _consts[147]))
	if n == o {
		goto g
	}
	goto j
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
e:
	i = 2
	goto f
}
func Fn23313(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8462118, g)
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
	o = *(*int32)(unsafe.Add(a, _consts[147]))
	if n == o {
		goto f
	}
	goto i
d:
	j = 3
	goto e
}
func Fn23323(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	Fn4523(m, g, 8583722, g)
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
func Fn23324(m *base.Module, l0 int32, l1 int32) {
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
	Fn23264(m, c+8, l1, 1)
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
	Fn689(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	if k == l {
		goto a
	}
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn23334(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[147]))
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
func Fn23355(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[147]))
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
func Fn23366(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn728(m, z, 8851118, d)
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
	L = Fn24540(m, f+16, c+16, t)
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
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	if n != 0 {
		goto m
	}
n:
	o = 0
	m.StepsLeft = b - 1
	Fn4523(m, o, 8462118, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(n)+16))
	E = *(*int32)(unsafe.Add(a, _consts[147]))
	if D == E {
		goto a
	}
	goto n
g:
	m.StepsLeft = b - 1
	G = Fn4538(m, c)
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
func Fn23441(m *base.Module, l0 int32, l1 int32) {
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
	Fn23227(m, l0, l1, o, 0, d, 8, i)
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
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4523(m, h, 8462118, h)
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
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	if k == l {
		goto f
	}
	goto h
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10715036
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+320))
	i = q
	goto e
}
func Fn23511(m *base.Module, l0 int32, l1 int32) {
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
d:
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e != 0 {
		goto f
	}
b:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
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
	l = *(*int32)(unsafe.Add(a, _consts[147]))
	if k == l {
		goto a
	}
	goto b
	goto b
}
func Fn23513(m *base.Module, l0 int32, l1 int32) {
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
	Fn689(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	if e != 0 {
		goto f
	}
g:
	f = 0
	m.StepsLeft = b - 1
	Fn4523(m, f, 8462118, f)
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
	k = *(*int32)(unsafe.Add(a, _consts[147]))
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
func Fn23532(m *base.Module, l0 int32) int32 {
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	A = Fn23564(m)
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
	Fn23525(m, 57653880, d, d, e)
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
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	if q == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4700(m, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = d
	goto b
f:
	r = *(*int32)(unsafe.Add(a, _consts[153]))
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
	w = Fn686(m, f)
	a = m.M
	b = m.StepsLeft
	h = w
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4523(m, r, 8601864, c)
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
	h = 8620802
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = v + 16
	goto c
}
func Fn23534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, k, e, l, f, n, o, p, q int32
	g = m.G0
	c = g - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	d = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if j&64 != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
	e = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if l != 0 {
		goto f
	}
	f = 57653832
g:
	m.StepsLeft = b - 1
	Fn23525(m, f, 2, c+16, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn23526(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4700(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return o
b:
	d = 6
	goto c
d:
	e = 6
	goto e
f:
	f = 57653912
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn23580(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, d, f, g, h, i, j int32
	e = m.G0
	c = e - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, _consts[155]))
	if d != 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	if h == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn24279(m, 0, l0, 8527702, c+16)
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
	f = *(*int32)(unsafe.Add(b, _consts[156]))
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = f
	m.StepsLeft = a - 1
	Fn24279(m, 0, l0, 8983264, c+32)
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
	Fn24279(m, 0, l0, 8982016, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23618(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn4554(m, h, 8751776, 10)
	b = m.M
	a = m.StepsLeft
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[158]))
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
	v = Fn4771(m, l, i)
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
	Fn4517(m, 2, 8971617, c+n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
a:
	m.StepsLeft = a - 1
	y = Fn4554(m, h, 8753566, 10)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[159]))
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
	A = Fn4771(m, r, o)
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
	Fn4517(m, 2, 8971732, c)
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
func Fn23621(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, i, j, e, d, f, s, t, k, l, n, g, u, o int32
	var h, v, p, w int32
	c = 0
	*(*uint16)(unsafe.Add(a, _consts[160])) = uint16(c)
	*(*int32)(unsafe.Add(a, _consts[161])) = c
	*(*uint16)(unsafe.Add(a, _consts[162])) = uint16(c)
	*(*int64)(unsafe.Add(a, _consts[163])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[164])) = c
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[165])) = uint8(q)
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[167])) = c
	*(*int64)(unsafe.Add(a, _consts[155])) = 0
	r = *(*int32)(unsafe.Add(a, _consts[168]))
	*(*int32)(unsafe.Add(a, _consts[169])) = r
	i = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = i
	m.StepsLeft = b - 1
	j = Fn342(m, 8547343, 20)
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
	l = *(*int32)(unsafe.Add(a, _consts[171]))
	if l != 0 {
		h = l
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn342(m, 8547292, 25)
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
	o = Fn24823(m, g, 57525936)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[171])) = o
	h = o
a:
	v = *(*int32)(unsafe.Add(a, _consts[170]))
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
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	if f != 0 {
		goto q
	}
r:
	d = d + 4
	goto o
s:
	*(*int32)(unsafe.Add(a, _consts[170])) = k
	goto f
b:
	goto s
p:
	k = 0
	goto b
q:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	t = Fn24542(m, e, s)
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
	u = *(*int32)(unsafe.Add(a, _consts[171]))
	h = u
	goto a
j:
	p = v
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn23579(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto n
	}
	m.StepsLeft = b
	return
}
func Fn23645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(b, _consts[174])))
	if k&1 == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8608224, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	n = *(*int32)(unsafe.Add(b, _consts[173]))
	if n == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[175])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn23578(m, 8441477)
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
	Fn23580(m, 2, 8664388)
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
	w = Fn24528(m, l1+16)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(w != 0)
e:
	*(*uint8)(unsafe.Add(b, uint32(l2+l3))) = uint8(c)
	if c == 0 {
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
	r = Fn4749(m, l1+16, g, 8667596, g)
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
	t = Fn4749(m, l1+16, h, 8499433, h)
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
	v = Fn4749(m, l1+16, j, 8596385, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn24279(m, 8586260, 8192, 8768169, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn23647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(b, _consts[174])))
	if k&1 == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn4523(m, e, 8608224, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	n = *(*int32)(unsafe.Add(b, _consts[173]))
	if n == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[175])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn23578(m, 8441477)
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
	Fn23580(m, 2, 8664388)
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
	w = Fn24528(m, l1+16)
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
	r = Fn4749(m, l1+16, g, 8667596, g)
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
	t = Fn4749(m, l1+16, h, 8499433, h)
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
	v = Fn4749(m, l1+16, j, 8596385, j)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = a - 1
	Fn24279(m, 8586260, 8192, 8768593, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn23713(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn23679(m, l0-72)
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
	k = Fn131(m, l0, j, e, 8437027, 5, c, d, d, d)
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
	p = Fn4713(m, c, 0)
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
	Fn4700(m, c)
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
func Fn23772(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, i, c, d, j, f, k int32
	if l1 == 0 {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		if g&64 != 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
		}
		m.StepsLeft = b
		return l0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(l1) {
		i = *(*int32)(unsafe.Add(a, _consts[96]))
		m.StepsLeft = b
		return i
	}
	c = e - l1
	m.StepsLeft = b - 1
	d = Fn5032(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		base.MemoryCopy(m, f, l0+l1+16, c)
	} else {
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(k)
	m.StepsLeft = b
	return d
}
func Fn23778(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, t, d, g, u, v, w, l, x, n, y, o, p, h, z int32
	var A, c, q, r, B, e, s, f, C, D, E, F, G, i int32
	j = 0
	m.StepsLeft = b - 1
	k = Fn23775(m, l0)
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
	D = Fn4586(m, f)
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
func Fn23795(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn23796(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23794(m, d+52, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 15466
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
	Fn727(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8648610, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23798(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn23796(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23794(m, d+92, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = 15468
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
	Fn727(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8648610, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23799(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn23796(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23794(m, d+112, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 15469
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
	Fn727(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8648610, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23800(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn23796(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23794(m, d+132, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 15470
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
	Fn727(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8648610, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23801(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn23796(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23794(m, d+152, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = 15471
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
	Fn727(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8648610, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23802(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn23796(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23794(m, d+172, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = 15472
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
	Fn727(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8648610, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23803(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, f, j, k, d, l, n, g, o, p, q int32
	var h int64
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	f = c + 8
	m.StepsLeft = b - 1
	Fn23796(m, l0, c+28, f)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	if l == 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23794(m, d+192, c+8)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 15473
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
	Fn727(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4523(m, g, 8648610, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23826(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn4438(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn4586(m, j)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[176]))
	o = *(*int32)(unsafe.Add(b, _consts[177]))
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
	s = Fn23869(m, l0-f, r, d)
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
	u = Fn4590(m, g, q, d)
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
func Fn23827(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, c, j, k, l, n, d, o, p, q, r, s, t, u int32
	var e, v, w, f int32
	_, _, _ = h, j, l
	g = *(*int32)(unsafe.Add(a, _consts[178]))
	if g != -1 {
		goto a
	}
b:
	l = 57654264
	n = *(*int32)(unsafe.Add(a, _consts[181]))
	d = 44
	m.StepsLeft = b - 1
	o = Fn4554(m, n+d, 8605646, 4)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, _consts[182])) = q
	r = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	s = Fn4554(m, r+d, 8619845, 3)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, _consts[183])) = u
	e = *(*int32)(unsafe.Add(a, _consts[184]))
	if e != 0 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b
	return f
a:
	h = 57654416
	i = *(*int32)(unsafe.Add(a, _consts[179]))
	c = 1
	*(*int32)(unsafe.Add(a, _consts[179])) = i + c
	j = 57654508
	k = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = k + c
	goto b
c:
	m.StepsLeft = b - 1
	v = m.T0[e].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		f = v
		goto d
	}
	m.StepsLeft = b
	return 0
}
func Fn23915(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn729(m, j, e, 8862314, c)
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
	Fn4523(m, g, 8461498, g)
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
func Fn23928(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn729(m, j, e, 8862314, c)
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
	s = Fn23900(m, f)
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
	Fn4523(m, g, 8461498, g)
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
func Fn23933(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn729(m, j, e, 8862314, c)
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
	s = Fn23888(m, f)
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
	Fn4523(m, g, 8461498, g)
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
func Fn23984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, d, j, k, b, e, f int32
	var l, h, n, g int64
	_ = n
	i = m.G0
	d = i - 16
	m.G0 = d
	l = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	m.StepsLeft = c - 1
	h = m.T0[l1].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l0, l2, d+8, 8, 14)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h < 0 {
		goto c
	}
	m.StepsLeft = c - 1
	b = Fn24565(m, 72)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	m.StepsLeft = c - 1
	Fn14517(m, b+12)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(e)
e:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h & 9223372036854726911
	f = b
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
c:
	if l3 != 0 {
		goto g
	}
h:
	m.StepsLeft = c - 1
	n = m.T0[l1].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, l0, l2, l3, 12, 4)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto h
d:
	m.StepsLeft = c - 1
	Fn23968(m, l3, 14, 0)
	a = m.M
	c = m.StepsLeft
	goto e
f:
	f = 0
	goto b
}
func Fn24058(m *base.Module, l0 int32) {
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
func Fn24064(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn23971(m, l0, l1, 4, 21)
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
func Fn24099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn24565(m, 56)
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
	i = Fn2139(m, e, e, e)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	g = Fn23984(m, l0, 15668, c, l2)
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
		Fn24566(m, k)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
		m.StepsLeft = b - 1
		Fn24566(m, c)
		a = m.M
		b = m.StepsLeft
		h = 0
	}
	m.StepsLeft = b
	return h
}
func Fn24178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	C = Fn24540(m, d+16, l1+16, t)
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
	n = Fn24272(m, l0-32, D, e)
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
	Fn4700(m, n)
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
	J = Fn4489(m, l0, l1, l2, l3)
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
	x = Fn4538(m, l1)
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
	F = Fn4739(m, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = F
	goto g
}
func Fn24248(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, d, e, f, o, p, q, g, r, s, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn728(m, j, 8627448, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = n - 32
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn4527(m, 8461934, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
	p = Fn24204(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	r = Fn24159(m, f, base.I64_extend_i32_u(g))
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	h = 3
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto b
c:
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
g:
	h = 2
	goto h
}
func Fn24252(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, k, l, n, d, e, f, o, p, q, r, s, g int32
	var t int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	j = Fn728(m, i, 8627448, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = n - 32
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn4527(m, 8461934, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
f:
	m.StepsLeft = a - 1
	p = Fn24204(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	t = int64(*(*int32)(unsafe.Add(b, uint32(c)+12)))
	m.StepsLeft = a - 1
	r = Fn24157(m, f, t)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	g = 3
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	goto b
d:
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != 0 {
		goto f
	}
	goto e
g:
	g = 2
	goto h
}
func Fn24307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, e, h, i, j, f, k, l, t, u, v, n, o, w int32
	var p, q, r, s int32
	c = 0
	if base.B2i32(l1 == c)|base.B2i32(base.B2i32(l5 == 16)|base.B2i32(l5 == 32) == c) == c {
		goto c
	}
	n = l2 + l3
	if l1 != 0 {
		o = n
		goto b
	}
	q = n
	r = 0
d:
	*(*int32)(unsafe.Add(b, uint32(q))) = r
	s = 0
e:
	m.StepsLeft = a
	return s
b:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if w != 0 {
		goto f
	}
	p = 0
g:
	q = o
	r = p
	goto d
c:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g == 6 {
		goto h
	}
i:
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, _consts[186]))
	if t == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn1446(m, l1+16)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto j
	}
	if u != 0 {
		s = -1
		goto e
	}
a:
	o = l2 + l3
	goto b
h:
	d = l1 + 16
	e = 8644440
	h = 6
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i == j {
		goto l
	}
	l = i - j
m:
	if l == 0 {
		goto a
	}
	goto i
l:
	f = 1
	k = h - f
	if k != 0 {
		d = d + f
		e = e + f
		h = k
		goto k
	}
	l = 0
	goto m
j:
	m.StepsLeft = a
	return 0
f:
	p = l1
	goto g
}
func Fn24317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, P, s, t, f, g, u, v, w, h, x, y, i, j, z, A int32
	var B, k, C, D, l, n, E, F, G, o, H, I, p, q, J, K int32
	var L, r, N, O, e, c int32
	d = -1
	P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch P - 3 {
	case 0:
		goto c
	default:
		c = d
	case 2:
		goto d
	case 4:
		goto e
	}
a:
	m.StepsLeft = a
	return c
b:
	*(*int32)(unsafe.Add(b, _consts[187])) = e
	c = 0
	goto a
f:
	p = t
	q = 8416900
	J = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if K == L {
		goto h
	}
	O = K - L
i:
	if O != 0 {
		c = d
		goto a
	}
	e = s
	goto b
d:
	l = l1 + 16
	n = 8634541
	E = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F == G {
		goto k
	}
	I = F - G
l:
	if I != 0 {
		c = d
		goto a
	}
	e = 2
	goto b
e:
	i = l1 + 16
	j = 8618366
	z = 7
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A == B {
		goto n
	}
	D = A - B
o:
	if D != 0 {
		c = d
		goto a
	}
	e = 1
	goto b
c:
	s = 3
	t = l1 + 16
	f = t
	g = 8622517
	u = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if v == w {
		goto q
	}
	y = v - w
r:
	if y != 0 {
		goto f
	}
	e = 0
	goto b
q:
	h = 1
	x = u - h
	if x != 0 {
		f = f + h
		g = g + h
		u = x
		goto p
	}
	y = 0
	goto r
n:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto m
	}
	D = 0
	goto o
k:
	o = 1
	H = E - o
	if H != 0 {
		l = l + o
		n = n + o
		E = H
		goto j
	}
	I = 0
	goto l
h:
	r = 1
	N = J - r
	if N != 0 {
		p = p + r
		q = q + r
		J = N
		goto g
	}
	O = 0
	goto i
}
func Fn24400(m *base.Module, l0 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(b, _consts[80]))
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
	u = *(*int32)(unsafe.Add(b, _consts[80]))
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
	Fn24379(m)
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
func Fn24405(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, g, h, i, d, b, o, j, p, q, k, e, l, n int32
	_ = p
	f = *(*int32)(unsafe.Add(a, _consts[188]))
	if f == 0 {
		goto b
	}
	h = f
c:
	i = *(*int32)(unsafe.Add(a, _consts[189]))
	if i == 32 {
		goto d
	}
	k = h
	e = i
e:
	*(*int32)(unsafe.Add(a, _consts[189])) = e + 1
	l = k + e<<2
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l+132))) = n
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l0
	m.StepsLeft = c
	return n
b:
	g = 74432924
	*(*int32)(unsafe.Add(a, _consts[188])) = g
	h = g
	goto c
d:
	d = base.I32_wrap_i64(base.I64_extend_i32_u(int32(260)) * base.I64_extend_i32_u(int32(1)))
	m.StepsLeft = c - 1
	b = Fn24565(m, d)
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
		p = 74432916
		q = *(*int32)(unsafe.Add(a, _consts[188]))
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		*(*int32)(unsafe.Add(a, _consts[188])) = b
		k = b
		e = 0
		goto e
	}
	m.StepsLeft = c
	return -1
}
func Fn24426(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var s, f, b, t, u, h, i, j, k, v, w, l, n, c, d, o int32
	var p, q, r, g int32
	s = m.G0
	f = s - 400
	m.G0 = f
	b = f + 10
	t = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = h
	i = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	j = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(b)+130)) = j
	k = int32(*(*uint16)(unsafe.Add(a, _consts[195])))
	*(*uint16)(unsafe.Add(a, uint32(b)+134)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+195)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+199)) = uint16(k)
	v = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32(b)+263)) = v
	w = *(*int32)(unsafe.Add(a, _consts[197]))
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
func Fn24452(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn24629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, e, b, f, g, h, i, j, k, l, c, n int32
	if l3 != 0 {
		goto b
	}
	if l4&1 != 0 {
		goto c
	}
	if l4&2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11753(m)
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, l7)
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, c, c)
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11753(m)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11754(m, 9076928, 0, l7)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	m.StepsLeft = a - 1
	Fn11755(m, 57, 524550, b, b)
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
	g = Fn10838(m, l0, l1, l2, l9, l10, 5996, 5997, l5, l6, 5998, 5999)
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a - 1
	i = Fn10838(m, l0, l1, l2, l9, l8, 5996, 5997, l5, l6, 5998, 6000)
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return i
}
func Fn24752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = Fn4558(m)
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
e:
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if p&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn755(m, l1, c)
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
func Fn24781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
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
func Fn24792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn24794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, b, e, d, h, i, j, k, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = f
	e = g
	d = 0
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
		j = i & 255
		if i < 0 {
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1+l4))))
			if k != 0 {
				l = k
			} else {
				l = -1
			}
			n = l
		} else {
			n = j
		}
		*(*int32)(unsafe.Add(a, uint32(h))) = n
		b = b + 1
		e = e - 1
		d = d + 4
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	m.StepsLeft = c
	return d >> 2
}
func Fn24840(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, r, k, s, c, t, l, n, u, o, d, p, v, w, f int32
	var g, h, i, x, q, y int32
	e = 0
	j = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != j {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t != 6 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	if o != 0 {
		d = o
		goto c
	}
	q = 0
f:
	m.StepsLeft = a - 1
	Fn3051(m, q, l2, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn691(m, f, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	k = 1
	m.StepsLeft = a - 1
	Fn690(m, k, k)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = j
		g = e
		h = e
		i = e
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	p = 16
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	w = Fn24553(m, d+p)
	b = m.M
	a = m.StepsLeft
	if v == w {
		q = d
		goto f
	}
	f = 9
	g = c
	h = 1
	i = p
	goto b
e:
	l = 1
	m.StepsLeft = a - 1
	n = Fn708(m, c, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto c
	}
	f = 9
	g = c
	h = l
	i = 16
	goto b
}
