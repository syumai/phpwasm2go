package p126

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p120"
	"math"
	"unsafe"
)

func Fn140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, l, f, n, o, p, c, q, r, s, g, t, u, v int32
	var d, w, x, h, y, i int32
	var z, A int64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if j == 0 {
		goto a
	}
	e = 57624728
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = (y - h) >> 4
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 48
	i = 1
	goto f
b:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if f == n {
		goto g
	}
	c = f
h:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = r + 16
	goto c
g:
	m.StepsLeft = b - 1
	Fn4698(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		c = p
		goto h
	}
i:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == t {
		goto j
	}
	d = g
k:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = x + 16
	goto e
j:
	m.StepsLeft = b - 1
	Fn4698(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	d = v
	goto k
}
func Fn187(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0:
		a = 51
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto b
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12, 13, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto m
	case 14:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 17, 47:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	case 20:
		goto t
	default:
	}
	if l0 == 53 {
		goto b
	}
	if l0 == 170 {
		goto u
	}
o:
	return 52
a:
	return a
c:
	a = 70
	goto a
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return 69
k:
	return 68
j:
	return 67
i:
	return 66
u:
	return 65
t:
	return 64
s:
	return 63
r:
	return 62
q:
	return 61
p:
	return 60
b:
	return 59
h:
	return 58
g:
	return 57
f:
	return 56
e:
	return 55
l:
	return 54
d:
	return 53
}
func Fn207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, e, w, x, f, y, z, A, B, d, C, D, E, F, G int32
	var H, I, J, K, L, g, h, i, N, p, j, k, l, q, r, s int32
	var n, t, o, c int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 8 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if x == z {
		goto d
	}
b:
	m.StepsLeft = b - 1
	A = Fn4489(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	m.StepsLeft = b
	return A
d:
	d = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if C&128 == 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	if D&128 == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+204))
	F = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if E != F {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+208))
	H = *(*int32)(unsafe.Add(a, uint32(f)+208))
	if G != H {
		c = d
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if I != J {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+60))
	L = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if K != L {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if g != h {
		goto f
	}
g:
	c = 0
a:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != N {
		c = d
		goto a
	}
	p = 16
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = g + p
	l = h + p
	q = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r == s {
		goto i
	}
	o = r - s
c:
	if o != 0 {
		c = d
		goto a
	}
	goto g
i:
	n = 1
	t = q - n
	if t != 0 {
		k = k + n
		l = l + n
		q = t
		goto h
	}
	o = j
	goto c
}
func Fn261(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, i, u, j, e, f, k, l, v, n, o, p, q, w int32
	var r, g, x, s, d, y, z, A, B, C int32
	t = m.G0
	c = t - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto d
	}
	if h == 0 {
		d = 1
		goto a
	}
	e = l0 + 48
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f == 6 {
		goto e
	}
	k = 1
	if f == k {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn710(m, e, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l != 0 {
		g = l
		goto c
	}
	n = 9
	o = e
	p = k
	q = 5
f:
	m.StepsLeft = b - 1
	Fn693(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+112))
	m.StepsLeft = b - 1
	Fn809(m, y, z, B, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if x&64 != 0 {
		goto h
	}
	s = 262
i:
	d = s
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		d = 1
		goto a
	}
	g = r
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn692(m, 0, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		j = 0
		n = i
		o = j
		p = 0
		q = j
		goto f
	}
b:
	m.StepsLeft = b
	return
h:
	s = 6
	goto i
}
func Fn382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, d, k, g, l, n, h, c, q, e, r, i, f, s int32
	var t int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 96 <= uint32(k-g) {
		goto c
	}
	l = 112
	n = k - d
	if uint32(n) <= uint32(l) {
		goto d
	}
	h = n
e:
	m.StepsLeft = b - 1
	c = Fn5034(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[5])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 112
	e = c + 16
g:
	base.MemoryCopy(m, e, l0, int32(92))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r | 33554432
	i = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
a:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b - 1
	j = Fn4984(m, 92)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		base.MemoryCopy(m, j, l0, int32(92))
		i = j
		goto h
	}
f:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 96
	e = g
	goto g
d:
	h = l
	goto e
}
func Fn621(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, f, ag, K, L, g, t, u, N, d, v, h, ah, O, P int32
	var i, w, x, Q, ai, R, y, S, j, z, A, T, aj, U, k, V int32
	var B, W, l, C, D, X, e, E, n, ak, Y, Z, o, F, G, aa int32
	var al, ab, H, ac, p, I, J, ad, am, ae, q, af, r int32
	c = l0
	s = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
		if f != 3 {
			break
		}
		ag = *(*int32)(unsafe.Add(b, uint32(c)+16))
		c = ag
		s = s + 24
		continue
		break
	}
	switch f + -64 {
	case 0, 1:
		r = 24
	case 2:
		r = 12
	default:
		if f&128 != 0 {
			K = 12
			L = *(*int32)(unsafe.Add(b, uint32(c)+8))
			g = L<<2 + K
			t = L
			u = c + K
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if t == 0 {
					r = g
					break
				}
				N = *(*int32)(unsafe.Add(b, uint32(u)))
				if N != 0 {
					d = N
					v = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						h = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
						if h != 3 {
							break
						}
						ah = *(*int32)(unsafe.Add(b, uint32(d)+16))
						d = ah
						v = v + 24
						continue
						break
					}
					switch h + -64 {
					case 0, 1:
						k = 24
					case 2:
						k = 12
					default:
						if h&128 != 0 {
							O = 12
							P = *(*int32)(unsafe.Add(b, uint32(d)+8))
							i = P<<2 + O
							w = P
							x = d + O
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if w == 0 {
									k = i
									break
								}
								Q = *(*int32)(unsafe.Add(b, uint32(x)))
								if Q != 0 {
									m.StepsLeft = a - 1
									ai = Fn621(m, Q)
									b = m.M
									a = m.StepsLeft
									R = ai + i
								} else {
									R = i
								}
								i = R
								w = w - 1
								x = x + 4
								continue
								break
							}
						} else {
							y = 8
							S = int32(uint32(h) >> (uint(y) % 32))
							j = S<<2 + y
							z = S
							A = d + y
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if z == 0 {
									k = j
									break
								}
								T = *(*int32)(unsafe.Add(b, uint32(A)))
								if T != 0 {
									m.StepsLeft = a - 1
									aj = Fn621(m, T)
									b = m.M
									a = m.StepsLeft
									U = aj + j
								} else {
									U = j
								}
								j = U
								z = z - 1
								A = A + 4
								continue
								break
							}
						}
					}
					V = k + v + g
				} else {
					V = g
				}
				g = V
				t = t - 1
				u = u + 4
				continue
				break
			}
		} else {
			B = 8
			W = int32(uint32(f) >> (uint(B) % 32))
			l = W<<2 + B
			C = W
			D = c + B
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if C == 0 {
					r = l
					break
				}
				X = *(*int32)(unsafe.Add(b, uint32(D)))
				if X != 0 {
					e = X
					E = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						n = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
						if n != 3 {
							break
						}
						ak = *(*int32)(unsafe.Add(b, uint32(e)+16))
						e = ak
						E = E + 24
						continue
						break
					}
					switch n + -64 {
					case 0, 1:
						q = 24
					case 2:
						q = 12
					default:
						if n&128 != 0 {
							Y = 12
							Z = *(*int32)(unsafe.Add(b, uint32(e)+8))
							o = Z<<2 + Y
							F = Z
							G = e + Y
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if F == 0 {
									q = o
									break
								}
								aa = *(*int32)(unsafe.Add(b, uint32(G)))
								if aa != 0 {
									m.StepsLeft = a - 1
									al = Fn621(m, aa)
									b = m.M
									a = m.StepsLeft
									ab = al + o
								} else {
									ab = o
								}
								o = ab
								F = F - 1
								G = G + 4
								continue
								break
							}
						} else {
							H = 8
							ac = int32(uint32(n) >> (uint(H) % 32))
							p = ac<<2 + H
							I = ac
							J = e + H
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if I == 0 {
									q = p
									break
								}
								ad = *(*int32)(unsafe.Add(b, uint32(J)))
								if ad != 0 {
									m.StepsLeft = a - 1
									am = Fn621(m, ad)
									b = m.M
									a = m.StepsLeft
									ae = am + p
								} else {
									ae = p
								}
								p = ae
								I = I - 1
								J = J + 4
								continue
								break
							}
						}
					}
					af = q + E + l
				} else {
					af = l
				}
				l = af
				C = C - 1
				D = D + 4
				continue
				break
			}
		}
	}
	m.StepsLeft = a
	return r + s
}
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, d, s, t, j, u, v, k, w, e, f, l, g, x, h int32
	var y, z, n, A, i, o, p, q, B, C int32
	_, _ = s, y
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	d = Fn24556(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn5067(m, c+8, d, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	k = 0
	m.StepsLeft = b - 1
	Fn627(m, c+8, l1, k, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn24556(m, l2)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto d
	}
	h = e
e:
	m.StepsLeft = b - 1
	y = Fn5067(m, c+8, h, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i = h
	o = n
	p = A
f:
	if e != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(q+i)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return C
a:
	m.StepsLeft = b
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	base.MemoryCopy(m, j+u+16, l0, d)
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = l + e
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) < uint32(x) {
		i = g
		o = f
		p = l
		goto f
	}
	h = g
	goto e
g:
	base.MemoryCopy(m, o+p+16, l2, e)
	goto h
}
func Fn660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, j, k, l, h, n, o, d, p, i int32
	_ = k
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	f = 255
	g = 0
	if base.B2i32(base.B2i32(uint32((e-97)&f) < 26)|base.B2i32(e == 95) == g)&base.B2i32(25 < uint32((e-65)&f)) == g {
		goto c
	}
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, _consts[7]))
	if h != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	d = Fn5034(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c+16))) = uint8(i)
	m.StepsLeft = a
	return i
c:
	c = c + 1
	goto b
d:
	j = *(*int32)(unsafe.Add(b, _consts[6]))
	m.StepsLeft = a - 1
	k = Fn526(m, j, 8548267, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 1, 262, 0, l1, c, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	base.MemoryCopy(m, d+16, l1, c)
	goto h
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, f, g, u, n, v, o, j, w, p, h, x, k, l, q int32
	var r, d, i, y, z, s, e, A, B, C, D, E int32
	_, _ = B, D
	t = m.G0
	c = t - 32
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn24556(m, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5034(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	n = g + 16
	if f != 0 {
		goto e
	}
f:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < j {
		goto b
	}
	if j <= 47 {
		goto g
	}
h:
	p = c + 28
	h = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = base.B2i32(x == 45)
	l = int32(*(*int8)(unsafe.Add(a, uint32(l1+k))))
	if base.B2i32(l == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = h
		goto a
	}
	q = l2 - k
	r = 10
	if base.B2i32(r < q)|base.B2i32(q == r)&base.B2i32(51 <= l) != 0 {
		e = h
		goto a
	}
	d = l - 48
	i = k + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	if l2 == i {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	s = (z - 48) & 255
	if 9 < uint32(s) {
		e = h
		goto a
	}
	d = d*10 + s
	i = i + 1
	goto i
c:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, n, l3, f)
	goto f
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	D = Fn4599(m, o, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto d
g:
	if j != 45 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((w-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	B = Fn4608(m, o, A, c+8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto d
a:
	goto k
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y == 45 {
		goto l
	}
	if d < 0 {
		e = h
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0 - d
	goto m
}
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, i, j, e, g, k, r, l, s, t, n, u, v, w int32
	var o, h, x, p, q int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = f
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = 0
	if base.B2i32(c == i)|base.B2i32(c == l2&255) == i {
		goto b
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn5044(m, f, d-f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	o = d - 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = o + 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if x == l2&255 {
		o = h
		goto e
	}
	p = v
	q = h
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a
	return p
b:
	j = d + 1
	if base.B2i32(c != 39)&base.B2i32(c != 34) != 0 {
		d = j
		goto a
	}
	e = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	k = 0
	if base.B2i32(g == k)|base.B2i32(c == g) != k {
		d = e + base.B2i32(g != 0)
		goto a
	}
	if g == 92 {
		goto h
	}
i:
	l = 1
j:
	e = l + e
	goto g
h:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if r == c {
		l = 2
		goto j
	}
	goto i
c:
	m.StepsLeft = a - 1
	s = Fn5043(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = *(*int32)(unsafe.Add(b, uint32(l1)))
		m.StepsLeft = a - 1
		u = Fn24556(m, n)
		b = m.M
		a = m.StepsLeft
		p = s
		q = u + n
		goto f
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, j, k, l, f, n, c, o, d, g, h, p, q, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	return -1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	i = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	q = p & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(q)
	return 0
b:
	g = l1 + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = g
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 0 < l1 {
		d = c
		goto b
	}
	if uint32(c) < uint32(0-l1) {
		goto a
	}
	d = c
	goto b
d:
	if l1 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	h = l1
	goto c
e:
	if !(l1 < 0) {
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		k = j & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(k)
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = l + l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(e) < uint32(0-l1) {
		goto a
	}
	d = e
	goto b
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, n, o, p, h, c, q, i, r, j, s, t, u, k int32
	var v, w, x, l, y, z, A, B, C, D, E, F, G, H, I, J int32
	var f int32
	_, _, _ = w, z, F
	g = -1
	if l1 == 4 {
		f = g
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 57120476 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn3076(m, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	w = Fn3184(m, c, k+16, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(l)+104))
	m.StepsLeft = b - 1
	z = Fn3173(m, l, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	C = B | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = D | 128
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	F = Fn3193(m, E, y, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	I = Fn928(m, H, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
b:
	m.StepsLeft = b
	return f
c:
	m.StepsLeft = b - 1
	o = Fn928(m, e, l1, l2, 0)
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
d:
	if l1|l2 != 0 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = b
	return h
f:
	h = -1
	goto g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i != 0 {
		goto h
	}
	j = 0
i:
	m.StepsLeft = b - 1
	Fn3111(m, 0, j, 8, 2, 1, 17, 8979088, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
h:
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = r
	goto i
}
func Fn960(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var n, y, z, A, d, o, p, B, q, r, s, c int64
	var t, aa, C, D, E, e, F, G, u, f, H, I, J, ab, K, g int32
	var ac, L, h, N, O, v, i, P, Q, R, ad, S, j, ae, T, k int32
	var U, V, w, l, W, X, Y, af, Z, ag, x int32
	n = 0
	y = 4294967296
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	switch aa - 43 {
	case 0:
		z = y
		goto c
	default:
		D = t
		A = y
	case 2:
		goto d
	}
e:
	d = -9999999
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = E + e
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G != 48 {
		goto g
	}
	K = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = F + K
	e = e + K
	goto f
c:
	C = t + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = C
	D = C
	A = z
	goto e
d:
	z = -4294967296
	goto c
a:
	m.StepsLeft = a
	return c
h:
	if o == -9999999 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ac != 58 {
		x = g
		r = n
		s = n
		goto b
	}
	L = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = L
	h = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = L + h
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if O != 48 {
		goto j
	}
	S = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = N + S
	h = h + S
	goto i
g:
	u = 0
	f = e
	H = G
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = (H - 48) & 255
	if uint32(I) <= 9 {
		goto l
	}
	if f != 0 {
		goto m
	}
	o = -9999999
n:
	goto h
l:
	J = f + (E + 1)
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	u = u*10 + I
	f = f + 1
	H = ab
	goto k
m:
	o = base.I64_extend_i32_s(u)
	goto n
b:
	if x == D {
		c = d
		goto a
	}
	c = A * (r + o*4294963696 - s) >> 32
	goto a
o:
	if p == -9999999 {
		c = d
		goto a
	}
	B = p * 4294967236
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae != 58 {
		x = j
		r = B
		s = n
		goto b
	}
	T = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = T
	k = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = T + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if V != 48 {
		goto q
	}
	Z = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = U + Z
	k = k + Z
	goto p
j:
	v = 0
	i = h
	P = O
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = (P - 48) & 255
	if uint32(Q) <= 9 {
		goto s
	}
	if i != 0 {
		goto t
	}
	p = -9999999
u:
	goto o
s:
	R = i + (g + 2)
	*(*int32)(unsafe.Add(b, uint32(l0))) = R
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	v = v*10 + Q
	i = i + 1
	P = ad
	goto r
t:
	p = base.I64_extend_i32_s(v)
	goto u
v:
	if q == -9999999 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = ag
	r = B
	s = q
	goto b
q:
	w = 0
	l = k
	W = V
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = (W - 48) & 255
	if uint32(X) <= 9 {
		goto x
	}
	if l != 0 {
		goto y
	}
	q = -9999999
z:
	goto v
x:
	Y = l + (j + 2)
	*(*int32)(unsafe.Add(b, uint32(l0))) = Y
	af = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	w = w*10 + X
	l = l + 1
	W = af
	goto w
y:
	q = base.I64_extend_i32_s(w)
	goto z
}
func Fn1030(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, c, n, i, o, g, p, q, r, e, s, j, t, u int32
	var v, w int32
	var h, x, f int64
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == 0 {
		goto f
	}
	h = base.I64_extend_i32_u(l1)
	x = *(*int64)(unsafe.Add(a, uint32(d-16)))
	if h != x {
		f = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if k != l2 {
		f = h
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
d:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	c = Fn1031(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 9223372035 < uint64(f) {
		goto g
	}
	if 999999999 < uint32(l2) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	i = 0
	o = (base.B2i32(l2 != i) | base.B2i32(f != 0)) & 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(o)
	g = i
e:
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn1032(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4685(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = c + 16
	goto d
f:
	f = base.I64_extend_i32_u(l1)
	goto c
a:
	m.StepsLeft = b
	return
g:
	g = 10
	goto e
h:
	g = 11
	goto e
i:
	m.StepsLeft = b - 1
	Fn1027(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn4424(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1120(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, i, e, o, p, q, r, s, t, j, u, f, v, g, d int32
	var w, k, x, y, z, A, h, l, B, C, D int32
	n = m.G0
	c = n - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i == 0 {
		goto d
	}
	e = i
e:
	m.StepsLeft = b - 1
	Fn1417(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8782902
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8430929
	m.StepsLeft = b - 1
	Fn1420(m, 2, c - -64)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8952907
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8594156
	m.StepsLeft = b - 1
	Fn1420(m, 2, c+48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8594632
	m.StepsLeft = b - 1
	Fn1420(m, 2, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8683224
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	if t != 0 {
		goto f
	}
	j = 8625892
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	m.StepsLeft = b - 1
	Fn1420(m, 2, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, _consts[13]))
	if g == 0 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 0 {
		h = g
		goto c
	}
b:
	h = 8899745
c:
	l = h
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8696239
	m.StepsLeft = b - 1
	Fn1420(m, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1419(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1473(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	e = 9507956
	goto e
a:
	m.StepsLeft = b
	return
f:
	j = 8625426
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v != 0 {
		h = f
		goto c
	}
	goto i
j:
	m.StepsLeft = b - 1
	d = Fn4556(m, 57536124, 8696225, 14)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 6 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn966(m, k+16, e)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z + 16
	goto k
}
func Fn1217(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, c, k, t, l, u, d, v, n, o, w, p, e, q, x int32
	var y, g, h, i, j, z, r, A, B, C, D, E, F, G, H, I int32
	_ = F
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
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	B = Fn1216(m, A-24, r, c+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c))) = D
	E = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	F = Fn547(m, E, 0, 8526258, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4986(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn693(m, g, i, 0, j, h)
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
	Fn692(m, l, l)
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
	y = Fn24556(m, e+q)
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
	o = Fn710(m, d, n)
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
func Fn1297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, h, i, e, f, j, k, l, c, d, n, o, p, q, g int32
	a = l2
	switch l1 {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	default:
		g = 0
	}
c:
	return g
a:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	g = 1
	goto c
b:
	if uint32(a) <= 127 {
		goto a
	}
	if uint32(a) <= 2047 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	c = 63
	d = 128
	n = a&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(n)
	o = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	p = int32(uint32(a)>>6)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 4
d:
	h = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(h)
	i = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(i)
	return 2
e:
	e = 63
	f = 128
	j = a&e | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(j)
	k = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(k)
	l = int32(uint32(a)>>6)&e | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	return 3
}
func Fn1454(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, l, n, d, i, e, g, o, f, j, k, p int32
	if l0 == 0 {
		goto c
	}
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h != 58 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l != 47 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if n != 47 {
		goto a
	}
	d = c + 3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if i == 0 {
		goto b
	}
	if i == 64 {
		goto g
	}
	d = d + 1
	goto f
c:
	m.StepsLeft = a
	return 9076941
a:
	c = c + 1
	goto d
b:
	m.StepsLeft = a
	return l0
e:
	if h == 0 {
		goto b
	}
	goto a
g:
	e = 3
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = c + e
	if base.B2i32(uint32(g) < uint32(d))&base.B2i32(uint32(e-3) <= 2) != 0 {
		goto i
	}
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = f + g
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f+d))))
	if k != 0 {
		goto k
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(p)
	goto b
i:
	o = 46
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(o)
	e = e + 1
	goto h
k:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(k)
	f = f + 1
	goto j
}
func Fn1547(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, g, o, p, q, r, s, h, d, t, i, j, f int32
	var u int32
	var v, e, w int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(g-4)))
	p = *(*int32)(unsafe.Add(a, uint32(g-8)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, o)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn5034(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	j = d + 16
	f = j
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == base.I64_extend_i32_u(i)<<3 {
		goto e
	}
	w = int64(uint64(v) >> (uint(e&4294967288) % 64))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	f = f + 1
	e = e + 8
	goto d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn691(m)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(u)
	goto a
	goto a
}
func Fn1749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, s, l, t, n, o, p, q, u, v, c, w, d, x, r int32
	var y, z, A, B, C, e, D, E, F, g, h, i, j, G int32
	f = 0
	k = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != k {
		goto d
	}
	n = l0 + 48
	o = 1
	p = 6
	q = 9
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 10 {
		goto e
	}
	c = n
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 7 {
		g = c
		h = q
		i = o
		j = p
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(x) {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	e = C
i:
	D = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(D) <= 1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4645(m, e, l2, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn693(m, h, i, 0, j, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	l = 1
	m.StepsLeft = b - 1
	Fn692(m, l, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = f
		h = k
		i = f
		j = f
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	c = v + 8
	goto f
g:
	m.StepsLeft = b - 1
	r = Fn4588(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		e = r
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A - 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B != 7 {
		g = c
		h = q
		i = o
		j = p
		goto b
	}
	goto h
j:
	m.StepsLeft = b - 1
	Fn4643(m, e, 152, l2, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1895(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, i, j, k, r, l, n, o, s, d, t, u, p, v, w int32
	var e, f, g, h, x, y, z, A, B int32
	var C int64
	_ = A
	q = m.G0
	c = q - 32
	m.G0 = c
	i = 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto d
	}
	n = l0 + 48
	o = 9
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 7 {
		e = i
		f = n
		g = o
		h = 6
		goto c
	}
	if j == 1 {
		goto b
	}
	d = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if t == 4 {
		goto e
	}
	p = 2
	m.StepsLeft = a - 1
	v = Fn717(m, d, c+28, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = p
	f = d
	g = o
	h = 0
c:
	m.StepsLeft = a - 1
	Fn693(m, g, e, 0, h, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1826(m, c+20)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = C
	z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	A = Fn1894(m, c+8, n, z, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
d:
	k = 1
	m.StepsLeft = a - 1
	Fn692(m, k, 2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		l = 0
		e = l
		f = 0
		g = k
		h = l
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = u
	goto b
}
func Fn2165(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, o, i, p, c, q, r, s, t, u, v, w, x, y, z int32
	var A, e, B, C, D, E, f, j, d, g, F, G, H, I, J, K int32
	var k, l, L, N int32
	_, _, _, _ = r, t, H, J
	h = 0
	m.StepsLeft = a - 1
	n = Fn3186(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n&255 != 81 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn5042(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn2169(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn2169(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn2166(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	m.StepsLeft = a - 1
	x = Fn2166(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	m.StepsLeft = a - 1
	z = Fn3193(m, l0, 24, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn2169(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	if e == 0 {
		goto d
	}
	f = e
e:
	if 256 < uint32(f) {
		goto b
	}
	j = f
	d = h
	g = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(j) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	i = 0
	m.StepsLeft = a - 1
	Fn24281(m, i, 2, 8994325, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	C = Fn3182(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = E
	goto e
g:
	m.StepsLeft = a - 1
	F = Fn3186(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn3186(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn3186(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = F + 1
	if k < d {
		goto h
	}
	l = k
i:
	L = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = L
	d = l
	g = g + 1
	goto f
h:
	l = d
	goto i
}
func Fn2189(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, v, i, c, j, k, w, d, x, y, z, A, B, l int32
	var n, o, p, q, r, s, C, e, t, D, u, E, F int32
	_ = E
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto f
	}
	c = 0
	if f == c {
		e = c
		goto b
	}
	j = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if k != 9 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, _consts[16]))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if w != x {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = A
b:
	m.StepsLeft = a - 1
	t = Fn2186(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	u = 0
	m.StepsLeft = a - 1
	E = Fn3193(m, t, u, u)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn693(m, p, s, 0, q, r)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
f:
	g = 1
	h = 0
	m.StepsLeft = a - 1
	Fn692(m, h, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = 0
		p = g
		q = h
		r = i
		s = i
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, _consts[15]))
	if l != 0 {
		goto j
	}
	n = 9
k:
	if l != 0 {
		goto l
	}
	o = 15
m:
	p = n
	q = o
	r = j
	s = 1
	goto d
g:
	if k != 1 {
		goto e
	}
	e = c
	goto b
n:
	m.StepsLeft = a - 1
	Fn699(m, 1, 8734689, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
h:
	y = *(*int32)(unsafe.Add(b, _consts[17]))
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if y != z {
		goto n
	}
	goto i
j:
	n = 1
	goto k
l:
	o = 0
	goto m
}
func Fn2218(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, g, k, c, l, e, n, o, p, q, r, s, h, t, u int32
	var i, v, w, x, f, y int32
	var z int64
	j = m.G0
	d = j - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g | 128
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn5010(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(e)
	z = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	p = Fn3262(m, o, c, d, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = u&-129 | g&128
	i = -1
	if p != 0 {
		f = i
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 0 {
		f = i
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4741(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w - 1
c:
	m.StepsLeft = b - 1
	Fn4702(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn2264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l int64
	var n, o, p, d, q, r, s, t, u, v, c, w, e, f int32
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	k = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
a:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l
	f = 1
e:
	m.StepsLeft = b
	return f
c:
	o = 9723184
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, 4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if d == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
d:
	u = 9723184
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32, int32) int32)(m, u, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	if c == 0 {
		f = 0
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto a
}
func Fn2284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, g, h, u, v, w, x, y, i, l, z, A, B, k, n int32
	var d, c, C, D, E, o, f, F, p, G, H, I, J, q, K, r int32
	var L, N, s, e int32
	j = 0
	t = m.G0
	g = t - 16
	m.G0 = g
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		e = 2
		goto a
	}
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	if u == h {
		i = h
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	if v == 0 {
		i = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	if w == 0 {
		i = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[23]))
	if x == 0 {
		i = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[24]))
	i = base.B2i32(y != 0)
c:
	if i != 1 {
		goto i
	}
	if l1 == 0 {
		goto e
	}
	if l0 == 0 {
		goto j
	}
	l = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		k = l
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		k = l
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = base.B2i32(B != 0)
f:
	n = k
k:
	if n == 0 {
		goto l
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		f = d
		goto b
	}
	c = l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch C - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		o = c
		goto g
	default:
		f = d
	case 4:
		goto o
	}
b:
	if f != 0 {
		goto e
	}
	e = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
i:
	e = 10
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F != 1 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, 9723184, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l1 == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	r = 8
	m.StepsLeft = b - 1
	L = Fn2257(m, l0+r, g+r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L != 0 {
		goto s
	}
	s = 3
t:
	e = s
	goto a
j:
	n = 0
	goto k
l:
	e = 12
	goto a
n:
	f = 1
	goto b
g:
	c = o + 1
	goto m
o:
	if l2-c < 3 {
		f = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch D - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		f = d
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch E - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		o = c + 2
		goto g
	default:
		f = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
p:
	e = 0
	goto a
q:
	m.StepsLeft = b - 1
	q = Fn2280(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if q != 0 {
		e = q
		goto a
	}
	goto r
s:
	s = 0
	goto t
}
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	if uint32(l2) <= uint32(l1) {
		goto a
	}
	c = l2 - l1
	if c <= 1 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	switch d - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto d
	default:
	}
	m.StepsLeft = a - 1
	Fn2302(m, l0, l1+1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn2302(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto c
d:
	if c == 2 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	switch e - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn2302(m, l0, l1+2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	goto c
e:
	m.StepsLeft = a
	return l1 + 3
b:
	m.StepsLeft = a
	return 0
}
func Fn2314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, f, c, g, d int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(uint32(l1) <= uint32(l0)) != 0 {
		d = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	switch f - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto b
	default:
		d = b
	}
a:
	m.StepsLeft = a
	return d
b:
	c = l0 + 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(c) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	switch g - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto e
	default:
		d = b
		goto a
	}
d:
	d = 1
	goto a
e:
	c = c + 1
	goto c
}
func Fn2323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, d, e, s, t, u, v, w, f, k, x, y, z, i, l int32
	var j, g, A, n, B, o, C, D, E, F, p, G, H, I, q, c int32
	h = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if base.B2i32(l0 == h)|base.B2i32(base.B2i32(l1 == h) == base.B2i32(l2 != h)) != 0 {
		c = 2
		goto a
	}
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	if s == e {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	if t == 0 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	if u == 0 {
		f = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	if v == 0 {
		f = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[24]))
	f = base.B2i32(w != 0)
b:
	if f != 1 {
		goto g
	}
	if l1 == 0 {
		goto d
	}
	if l0 == 0 {
		goto h
	}
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		i = k
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y != 0 {
		i = k
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = base.B2i32(z != 0)
e:
	l = i
i:
	if l == 0 {
		goto j
	}
	j = 0
	if base.B2i32(l1 == j)|base.B2i32(l2 == j) == j {
		goto k
	}
l:
	n = 0
m:
	if n != 0 {
		goto d
	}
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
g:
	c = 10
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if B != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o == C {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, 9723184, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	if l1 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	H = Fn2257(m, l0+40, d+8)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H != 0 {
		goto q
	}
	q = 3
r:
	c = q
	goto a
h:
	l = 0
	goto i
j:
	c = 13
	goto a
k:
	g = l1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(g) {
		goto t
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((A-48)&255) < 10 {
		g = g + 1
		goto s
	}
	goto l
t:
	n = 1
	goto m
c:
	m.StepsLeft = b
	return 0
n:
	c = 0
	goto a
o:
	m.StepsLeft = b - 1
	p = Fn2280(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if p != 0 {
		c = p
		goto a
	}
	goto p
q:
	q = 0
	goto r
}
func Fn2342(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, l, e, i, n, o, w, j, x, y, f, p, k, q, r int32
	var z, d, g, A, s, h, B, t, C, D, E, u int32
	_ = D
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 < 0 {
		goto a
	}
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(y)
	f = l0
	p = c + 15
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = p - 1
	q = 10
	r = base.I32_div_u_s(f, q)
	z = f - r*q | 48
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(z)
	if 9 < uint32(f) {
		f = r
		p = k
		goto b
	}
	d = k
c:
	g = 0
	m.StepsLeft = a - 1
	A = Fn24556(m, d)
	b = m.M
	a = m.StepsLeft
	s = A + d
	if base.B2i32(d == g)|base.B2i32(s == g) == g {
		goto d
	}
e:
	t = 0
f:
	if t == 0 {
		goto g
	}
	u = g
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return u
a:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(l)
	e = l - l0
	i = c + 14
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 10
	o = base.I32_div_u_s(e, n)
	w = e - o*n | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(w)
	j = i - 1
	if 9 < uint32(e) {
		e = o
		i = j
		goto i
	}
	x = 45
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(x)
	d = j
	goto c
d:
	h = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(s) <= uint32(h) {
		goto k
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if uint32((B-48)&255) < 10 {
		h = h + 1
		goto j
	}
	goto e
k:
	t = 1
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8431914
	C = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	D = Fn547(m, C, 0, 8776936, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		u = -1
		goto h
	}
	m.StepsLeft = a
	return 0
}
func Fn2424(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 194727 < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= 65517 {
		goto c
	}
	if uint32(l0) < 131210 {
		a = 65535
		goto a
	}
	if uint32(l0) < 172369 {
		goto d
	}
	if uint32(l0) < 194708 {
		a = 65535
		goto a
	}
	if l0 == 194727 {
		a = 65535
		goto a
	}
	b = 56891344
	c = -389416
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-167) < 939 {
		goto e
	}
	if uint32(l0) < 8211 {
		a = 65535
		goto a
	}
	if uint32(l0) < 40882 {
		goto f
	}
	if uint32(l0) <= 64011 {
		a = 65535
		goto a
	}
	b = 56806000
	c = -128024
	goto b
e:
	b = 56738768
	c = -334
	goto b
f:
	b = 56740656
	c = -16422
	goto b
d:
	b = 56809024
	c = -262420
	goto b
}
func Fn2519(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var n, c, b, d, s, a, g, h, t, o, p, q, i, r, j, k int32
	var u, l int32
	n = 0
	if base.B2i32(uint32(l0-39419) < 149581)|base.B2i32(1237575 < uint32(l0)) != 0 {
		l = 2097151
		goto b
	}
	if l0 == 7457 {
		l = 59335
		goto b
	}
	c = 207
	b = n
	d = n
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(c) <= uint32(d) {
		goto d
	}
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[26])))
	if uint32(g) < uint32(l0) {
		goto e
	}
	if uint32(l0) < uint32(g) {
		goto f
	}
	o = a
	p = g
g:
	j = p
	k = o
c:
	u = *(*int32)(unsafe.Add(f, uint32(k<<3)+uint32(_consts[27])))
	l = u + l0 - j
b:
	m.StepsLeft = e
	return l
f:
	q = 0
	i = a - 1
	if i == q {
		c = q
		b = a
		goto a
	}
	r = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[26])))
	if uint32(l0) < uint32(r) {
		c = i
		b = a
		goto a
	}
	j = r
	k = i
	goto c
d:
	s = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[26])))
	o = b
	p = s
	goto g
e:
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	t = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[26])))
	if uint32(t) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	j = g
	k = a
	goto c
}
func Fn2744(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, c, h, w, i, x, d, j, k, l, y, n, o, p, q int32
	var z, r, e, A, s, t, u, B, C, f, D, E, F, G int32
	_ = F
	g = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	h = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != h {
		goto f
	}
	d = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == 6 {
		goto g
	}
	k = 1
	if j == k {
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn710(m, d, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto c
	}
	n = 9
	o = d
	p = k
	q = 5
h:
	m.StepsLeft = b - 1
	Fn693(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(u)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	f = m.T0[C].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	E = *(*int32)(unsafe.Add(a, uint32(f-4)))
	m.StepsLeft = b - 1
	F = Fn2334(m, E, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
b:
	t = 1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto i
	}
	s = 262
j:
	t = s
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto b
	}
	e = r
	goto c
f:
	i = 1
	m.StepsLeft = b - 1
	Fn692(m, i, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = h
		o = g
		p = g
		q = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	s = 6
	goto j
}
func Fn2898(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, c, t, l, u, e, v, w, n, o, x, f, p, y, g int32
	var h, i, j, z, A, B, q, C, D, k, E, F, G, r int32
	d = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn710(m, e, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto b
	}
	g = 4
	h = e
	i = n
	j = 9
c:
	m.StepsLeft = a - 1
	Fn693(m, j, i, 0, g, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	B = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	q = Fn2899(m, B, c+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn2893(m, f+16, A, q, D, -1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4986(m, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	G = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if G&64 != 0 {
		goto h
	}
	r = 262
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	goto d
e:
	l = 2
	m.StepsLeft = a - 1
	Fn692(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = d
		h = d
		i = d
		j = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	p = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if y == 7 {
		goto g
	}
	g = 6
	h = p
	i = 2
	j = 9
	goto c
f:
	w = *(*int32)(unsafe.Add(b, uint32(e)))
	f = w
	goto b
h:
	r = 6
	goto i
}
func Fn3016(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, g, i, n, o, d, p, j, q, r, s, t, e, u int32
	var k, v, w, x, y, z int32
	var l int64
	h = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = h
	g = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if uint32(n) <= uint32(f) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4702(m, i+g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = f + 1
	g = g + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn4986(m, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	j = p - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4685(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn729(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	k = u - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = k
	if k == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if w&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4685(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4986(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4424(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn4424(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, u, f, g, h, i, v, w, j, k, x, l, n, y int32
	var z, e, A, o, p, q, r, B, C, D, s, E, F, G int32
	var H int64
	_ = A
	m.StepsLeft = b - 1
	d = Fn3077(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u < 0 {
		goto b
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1|g&16 != 0 {
		goto d
	}
	h = f
e:
	if h == 0 {
		goto f
	}
	n = f
g:
	if n != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e = z & 61440
	A = base.B2i32(e == 4096)
	if e == 4096 {
		goto h
	}
	o = 0
i:
	p = 0
	if e != 8192 {
		goto j
	}
	q = p
k:
	if e == 4096 {
		goto l
	}
	r = q
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y&-35 | o | r
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B&32 == 0 {
		goto n
	}
	if l3 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	H = Fn24372(m, D)
	a = m.M
	b = m.StepsLeft
	s = base.I32_wrap_i64(H)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = s
	if s != -1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[28]))
	if E != 70 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = F | 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G & -33
a:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return 0
d:
	h = g & 4
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = w
q:
	m.StepsLeft = b - 1
	k = Fn24352(m, j, c+32)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto r
	}
	l = 4
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x&-5 | l
	n = k
	goto g
p:
	m.StepsLeft = b - 1
	v = Fn24506(m, i)
	a = m.M
	b = m.StepsLeft
	j = v
	goto q
r:
	l = 0
	goto s
h:
	o = 2
	goto i
j:
	q = 32
	goto k
l:
	r = p
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = C | 1
	m.StepsLeft = b
	return d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	m.StepsLeft = b
	return d
}
func Fn3134(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, q, B, C, D int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[15]))
	if h != 0 {
		goto f
	}
	i = 14
g:
	if h != 0 {
		goto h
	}
	j = 9
i:
	k = i
	l = j
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn693(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn3104(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3186(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3107(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q == -1 {
		goto k
	}
	D = *(*int32)(unsafe.Add(b, uint32(q&255<<2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn692(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[16]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[17]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn699(m, 1, 8734689, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 0
	goto g
h:
	j = 1
	goto i
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn3170(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, g, c, h, l, i, n, o, p, d, f, q, e, r, s, t int32
	var u, v, w, j, x int32
	m.StepsLeft = b - 1
	k = Fn24556(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4556(m, 57623964, l0, k)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	if h != l {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 2
b:
	m.StepsLeft = b
	return 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	n = *(*int32)(unsafe.Add(a, _consts[30]))
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	d = o
	f = p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	v = Fn100(m, u, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	j = v
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = j
	goto d
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if q == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if r == i {
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
		j = e
		goto h
	}
i:
	d = d + (n<<1&8 ^ 24)
	f = f - 1
	goto e
g:
	m.StepsLeft = b
	return 0
}
func Fn3302(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, f, r, s, g, t, u, h, v int32
	var d, i, w, j, x int32
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	o = Fn3303(m, l, n, c+28)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 1 {
		goto c
	}
	e = 16384
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	m.StepsLeft = b - 1
	Fn4519(m, e, 8836550, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = h
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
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
	e = 8192
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	Fn4519(m, e, 8836515, c+16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = g
	goto f
g:
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, d, n, o, c, p, e, f, q, r, s, t int32
	var u, g int32
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if i != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3259(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return g
a:
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = u | 1
	goto c
d:
	if e == 147 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[38]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r+s)+8)) = 0
	goto a
f:
	if int32(1)<<(uint(f)%32)&262147 != 0 {
		goto a
	}
	goto d
e:
	j = *(*int32)(unsafe.Add(a, _consts[35]))
	if j != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	if d == 0 {
		g = l1
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	if o == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[36]))
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if p&6 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	f = e - 54
	if uint32(f) <= 18 {
		goto f
	}
	goto d
g:
	m.StepsLeft = b - 1
	Fn5063(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[36])) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return l
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3480(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3479(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3479(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3482(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3479(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3479(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3479(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3479(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch i - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3479(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.StepsLeft = b
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u
	f = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= k {
		goto d
	}
	goto c
h:
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(p)
	f = x
	goto a
i:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	e = v
	f = w
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3479(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o <= n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3479(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o <= n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3491(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3490(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3492(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3490(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3490(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3490(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3490(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3490(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch i - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3490(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.StepsLeft = b
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u
	f = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l < k {
		goto d
	}
	goto c
h:
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(p)
	f = x
	goto a
i:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	e = v
	f = w
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3490(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3490(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3348(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, c, n, o, g, p, q, r, s, i, t, f, u, e int32
	var v, j, w, x, y, h, z, A int32
	var B, C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		h = c
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 10 {
		goto d
	}
	f = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = B
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4685(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
b:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if p != 0 {
		goto g
	}
	i = g + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if t == 0 {
		h = i
		goto b
	}
	f = i
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	Fn3329(m, c, d, 2, int32(uint32(r)>>31))
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4701(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, c, j, k, l, n, o, p, q, r, g, s, t, e, u int32
	var v, w, h, x, y, z, f int32
	i = m.G0
	d = i - 16
	m.G0 = d
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j - 4 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 6:
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn3321(m, l0, c, d+8, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch o - 4 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
c:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if u&4 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(v) <= uint32(e) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = w + e<<4
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if x != 0 {
		f = h
		goto b
	}
d:
	m.StepsLeft = a - 1
	y = Fn4610(m, l0, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto b
e:
	m.StepsLeft = a - 1
	s = Fn4597(m, l0, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
i:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	c = n + 8
	goto f
h:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l
	goto e
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = k
	goto c
j:
	r = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = r
	goto c
k:
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = q
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, o, f, l, p, q, d, r, s, t, u, e, v int32
	var g, w, x, h, n, y, z int32
	_ = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = f + 8
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		d = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn3575(m, f, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = l
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[39])))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, d, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = d
	goto e
d:
	if k != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3325(m, j, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3621(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, g, h, i, t, u, j, v, d, w, x, k, y int32
	var z, e, A, l, B, n, C, D, E, f, F, o, G, p, H, I int32
	var J int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 12 {
		goto d
	}
	g = c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3325(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 57623504
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w == 12 {
		goto h
	}
	k = d
i:
	m.StepsLeft = b - 1
	Fn3619(m, g, j, k, l1, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4701(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if F == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4701(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J + 56
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s
	goto e
f:
	j = i
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x
	goto i
}
func Fn3799(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, c, r, s, g, i, j, t, k, l, u, n, h, v, w int32
	var x, y, o, e, z, A, B, C, D, p, E, F, G, f int32
	var H int64
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 7 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 10 {
		goto f
	}
	n = c
	h = k
g:
	switch h {
	case 0:
		o = 8620815
		goto c
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	y = Fn688(m, h)
	a = m.M
	b = m.StepsLeft
	e = y
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn4519(m, 2, 8600528, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+12)) = -1
	C = *(*int32)(unsafe.Add(a, _consts[15]))
	if C != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if E != 1 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn3348(m, l0, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	f = F
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
e:
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	if i&65280 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	f = l1 + 28
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	goto m
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	h = u
	goto g
c:
	e = o
	goto a
i:
	o = 8667609
	goto c
h:
	e = 8681756
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = x + 16
	goto a
d:
	m.StepsLeft = b
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = D
	goto b
}
func Fn3987(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, g, n, h, o, i, c, j, p, q, e, f, r, k, s int32
	var t int64
	if l1 == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+27)))
	if o != 2 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if base.B2i32(3 <= uint32(i-129))&base.B2i32(i != 60) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j - 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if k&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b
	return
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	Fn5030(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn4041(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, p, q, r, c, s, t, u, d, g, v, w, j, k int32
	var x, h, l, y, e, z, i int32
	var A int64
	n = m.G0
	f = n - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3344(m, l0+4, p, f+12, q+r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		goto e
	}
	if g&65280 == 0 {
		e = d
		goto b
	}
	if g&255 == 10 {
		goto f
	}
	h = d
g:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	e = h
b:
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	i = l1 + 28
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3319(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w + 28
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = j + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if x == 0 {
		e = k
		goto b
	}
	h = k
	goto g
}
func Fn4123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, o, e, p, f, q, r, s, t, d, g, u, h, v int32
	var i, w, j, k, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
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
	Fn4701(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	if s != 0 {
		goto d
	}
	d = l & 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if d != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
g:
	m.StepsLeft = b - 1
	x = Fn3348(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return x
	}
c:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return j
h:
	if d == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if w == 1 {
		k = i
		goto g
	}
	j = i
	goto b
e:
	if g == 34 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = d | 2
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, f, c, p, q, r, d, s, t, u, g, v, h, i int32
	var w, j, x, k, l, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = f & 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+40))
	m.StepsLeft = b - 1
	d = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, o, c, p+f&-2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	if t != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if d != c {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if w != 1 {
		k = i
		goto a
	}
	l = i
f:
	m.StepsLeft = b - 1
	y = Fn3348(m, l0, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = b
		return y
	}
b:
	m.StepsLeft = b
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b
	return k
g:
	if d == c {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if x == 1 {
		l = j
		goto f
	}
	k = j
	goto a
d:
	if g == 34 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == c {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = h
	m.StepsLeft = b
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = b
	return l1 + 56
h:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4168(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, k, l, n, o, d, e, p, f, q, r, g, h, s, t int32
	var u, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if j&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4702(m, b+56)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4702(m, b+72)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto d
	}
	g = f
e:
	if g&255 != 4 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h <= s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	k = Fn4156(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = c
		return k
	}
a:
	m.StepsLeft = c
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	g = r
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto g
}
func Fn4251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, d, n, o, p, q, r, c, s, t, f, u, g, h, v int32
	var i, w, j, k, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + l
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 7 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4245(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
d:
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	if s != 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto f
	}
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	x = Fn3348(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	p = Fn4244(m, o, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return j
i:
	if c == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if w == 1 {
		k = i
		goto h
	}
	j = i
	goto b
f:
	if f == 34 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = g
	m.StepsLeft = b
	return l1 + 28
k:
	g = 3
	goto l
g:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4255(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, c, e, s, d, t, J, K, j, k, L, u, l, v, f int32
	var g, N, w, O, P, x, n, y, o, z, Q, R, S, T, h, U int32
	var V, W, A, X, B, Y, C, D, i, Z, aa, p, q, ab, E, ac int32
	var ad, F, ae, G, af, ag, r int32
	_ = J
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	e = l0 + H
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch (s<<7 | int32(uint32(s)>>1)) & 255 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 5:
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = l1 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if ae != 1 {
		r = F
		goto d
	}
	G = F
p:
	m.StepsLeft = b - 1
	af = Fn3348(m, l0, G)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	r = af
d:
	m.StepsLeft = b
	return r
f:
	if q == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	E = l1 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if ac == 1 {
		G = E
		goto p
	}
	r = E
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U&4 != 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = B + (Y|h)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == -1 {
		goto a
	}
	i = D + B
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == Z {
		goto s
	}
g:
	C = i + 12
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return T
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3319(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[15]))
	if S == 0 {
		e = 57623504
		goto c
	}
	goto t
n:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Q + 8
	goto c
m:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		goto u
	}
	j = t
v:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(L|j)<<2)))
	if u == -1 {
		goto h
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == d {
		o = l
		goto i
	}
	f = l
	g = v
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(N != j) != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != O {
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn24543(m, g+16, d+16, w)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		o = f
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == -1 {
		goto h
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != d {
		f = n
		g = y
		goto w
	}
	o = n
i:
	z = o
x:
	q = z
	goto f
u:
	m.StepsLeft = b - 1
	J = Fn4540(m, d)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = K
	goto v
h:
	z = 0
	goto x
e:
	m.StepsLeft = b
	return 0
y:
	q = p
	goto f
b:
	goto y
a:
	p = 0
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(V) <= uint32(h) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = W + h<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if X != 0 {
		p = A
		goto b
	}
	goto a
s:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aa == 0 {
		p = i
		goto b
	}
	goto g
	goto g
}
func Fn4444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, W, A, X, B, C, Y, Z, n, o, aa, D, p, E, g, h int32
	var ab, F, ac, ad, G, q, H, r, s, ae, af, e, i, I, J, t int32
	var u, K, ag, L, c, ah, v, N, j, O, P, w, ai, aj, f, ak int32
	var al, x, Q, R, k, S, T, l, U, y, V, d int32
	_ = Y
	z = 0
	W = m.G0
	A = W - 16
	m.G0 = A
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if X != 0 {
		goto k
	}
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ae != 0 {
		d = z
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if af == 0 {
		d = z
		goto a
	}
	d = -1
a:
	m.G0 = A + 16
	m.StepsLeft = b
	return d
m:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i&14 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[40]))
	if I == 0 {
		goto n
	}
	c = I
o:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ah == c {
		goto b
	}
	if i&8 != 0 {
		goto p
	}
q:
	if i&4 != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+32))
	x = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if c == 0 {
		goto s
	}
	Q = 1
	if x == c {
		y = Q
		goto d
	}
	R = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if c != k {
		goto u
	}
	S = 0
v:
	if S != 0 {
		R = k
		goto t
	}
	if k != 0 {
		y = Q
		goto d
	}
	T = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if l != 0 {
		goto x
	}
	U = 0
y:
	if U != 0 {
		T = l
		goto w
	}
	y = base.B2i32(l != 0)
d:
	V = y
z:
	if V == 0 {
		goto e
	}
b:
	d = e
	goto a
k:
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto A
	}
	n = C
B:
	o = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(o+(aa|n)<<2)))
	if D == -1 {
		goto f
	}
	p = D + o
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if E == l1 {
		r = p
		goto g
	}
	g = p
	h = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ab != n) != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != ac {
		goto h
	}
	m.StepsLeft = b - 1
	ad = Fn24543(m, h+16, l1+16, F)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		r = g
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == -1 {
		goto f
	}
	q = G + o
	H = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if H != l1 {
		g = q
		h = H
		goto C
	}
	r = q
g:
	s = r
D:
	if s != 0 {
		goto m
	}
	goto l
A:
	m.StepsLeft = b - 1
	Y = Fn4540(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = Z
	goto B
f:
	s = 0
	goto D
e:
	d = -1
	goto a
n:
	J = 57623824
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if t == 0 {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto G
	}
H:
	J = t + 32
	goto E
I:
	c = L
	goto o
i:
	goto I
F:
	L = 0
	goto i
G:
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K|base.B2i32(ag != 1) != 0 {
		L = K
		goto i
	}
	goto H
p:
	v = 0
	if base.B2i32(c == v)|base.B2i32(c == l0) != 0 {
		f = v
		goto c
	}
	N = l0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if c != j {
		goto K
	}
	O = 0
L:
	if O != 0 {
		N = j
		goto J
	}
	if j == 0 {
		f = v
		goto c
	}
	m.StepsLeft = b - 1
	P = Fn4558(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(P)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ai&4 == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aj == c {
		f = w
		goto c
	}
j:
	f = 0
c:
	if f != 0 {
		goto M
	}
	if i&1 != 0 {
		goto b
	}
	goto q
K:
	O = j
	goto L
M:
	d = f
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ak != l0 {
		d = 0
		goto a
	}
	goto e
s:
	V = 0
	goto z
u:
	S = k
	goto v
x:
	U = base.B2i32(x != l)
	goto y
}
func Fn4479(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, n, d, o, h, p, q, r, s, e, t, f, u, i, v int32
	var w, c, j, x, k, y, z, A int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+68))
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	e = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, q, l0+48, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(w)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4986(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn4477(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
d:
	g = 1
	m.StepsLeft = b - 1
	Fn692(m, g, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn24569(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn4572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, g, o, p, q, r, s, d, t, h, u, v, w, x, e int32
	var i, j, k, f, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if n&128 != 0 {
		goto d
	}
	if c == 8 {
		goto e
	}
	h = c << 5
	if l1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn5034(m, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
g:
	if e == 0 {
		goto b
	}
	i = e
h:
	j = 0
	k = j - c<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	f = c << 3
	l = i + f
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l
	if f == j {
		goto c
	}
	base.MemoryFill(m, l+k<<2, int32(255), f)
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	g = Fn4984(m, c<<5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		i = g
		goto h
	}
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if l1 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	r = Fn5022(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
j:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	t = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(t)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d - -64
	base.MemoryFill(m, d, int32(255), int32(64))
	goto c
i:
	m.StepsLeft = a - 1
	p = Fn5046(m, 256)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
	goto j
f:
	m.StepsLeft = a - 1
	u = Fn5046(m, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto g
}
func Fn4636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, c, h, o, k, d, i, p, q, e, j, r, s, f, t, l int32
	var n, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(c) < uint32(g) {
		goto c
	}
	h = c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = o & 4
	if k != 0 {
		goto e
	}
	e = c
	j = c*24 + 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == h {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+j))))
	if s != 0 {
		f = e
		goto b
	}
	e = e + 1
	j = j + 24
	goto f
c:
	h = g
	goto d
a:
	m.StepsLeft = b
	return 3
b:
	if uint32(g) <= uint32(f) {
		goto a
	}
	if k != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = t + f*24
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
i:
	m.StepsLeft = b
	return 2
e:
	d = c
	i = c<<4 | 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == h {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+i))))
	if q != 0 {
		f = d
		goto b
	}
	d = d + 1
	i = i + 16
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return 1
}
func Fn4820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, f, g, h, i, j, d, t, k, u, l, e, v, n, w int32
	var o, p, x, c, q int32
	if l0 == 0 {
		goto d
	}
	f = 16
	g = l1 + f
	h = l0 + f
	i = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn4554(m, h, j, 8389358, 1, g, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n&64 != 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = w - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	if o != 0 {
		c = e
		goto a
	}
	if n&128 != 0 {
		q = e
		goto c
	}
	p = e
f:
	m.StepsLeft = a - 1
	Fn4986(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = p
a:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn24569(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return q
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if r&64 != 0 {
		c = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = s + 1
	m.StepsLeft = a
	return l1
e:
	m.StepsLeft = a - 1
	d = Fn4554(m, h, j, 9014220, 1, g, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k&64 != 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = u - 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = l
	if l != 0 {
		c = d
		goto a
	}
	if k&128 == 0 {
		p = d
		goto f
	}
	q = d
	goto c
b:
	m.StepsLeft = a
	return 0
}
func Fn4836(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var d, e, f, k, c, g, h, o, p, l, q, n, i, j, r int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
	} else {
		f = 12
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if uint32(f) <= uint32(k) {
			c = f
		} else {
			c = k
		}
		g = e + 8
		h = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != c<<1 {
				o = *(*int32)(unsafe.Add(a, uint32(l0)))
				p = *(*int32)(unsafe.Add(a, uint32(g)))
				l = h + 2
				*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(o) | int64(int32(uint32(p)>>19)&192<<(uint(l)%32)))
				g = g + 20
				h = l
				continue
			}
			break
			break
		}
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		if q&64 == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(e+c*20)+8))
			if n&100663296 == 0 {
			} else {
				i = c<<1 + 2
				j = f - c
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if j == 0 {
						break
					}
					r = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(r) | int64(int32(uint32(n)>>19)&192<<(uint(i)%32)))
					i = i + 2
					j = j - 1
					continue
					break
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn4879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, A, B, C, d, D, E, F, G int32
	var H, j, I, g, h, k, l, n, i, o, p, J, q, f, e, r int32
	var K, L, s, N, O, P, Q int32
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4870(m, c+8, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 1 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if x == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4720(m, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	if l3 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	B = Fn4832(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	F = Fn4825(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		q = 2
		goto g
	}
	if l2 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 20 {
		goto b
	}
	g = j + 16
	h = 8552960
	k = 20
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l == n {
		goto i
	}
	p = l - n
j:
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4519(m, 8192, 8793955, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	q = 4
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if f == 173 {
		goto k
	}
	e = 3
l:
	switch l2 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	z = Fn4945(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto f
i:
	i = 1
	o = k - i
	if o != 0 {
		g = g + i
		h = h + i
		k = o
		goto h
	}
	p = 0
	goto j
k:
	e = 1
	goto l
q:
	Q = e*5 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(Q)
	goto c
p:
	P = e<<2 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(P)
	goto c
o:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	O = N + e*3
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(O)
	goto c
n:
	L = e<<1 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(L)
	goto c
m:
	K = e + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(K)
	goto c
}
func Fn4915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, e, x, f, d, g, y, q, h, r, z, s, t, i, j int32
	var k, l, A, B, u, v, n, C, D, E, o, p int32
	w = m.G0
	c = w - 16
	m.G0 = c
	e = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x&e != 0 {
		p = e
		goto a
	}
	if l2 == 0 {
		goto e
	}
	f = 0
	d = e
	g = l2 + 12
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(y) <= uint32(f) {
		p = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if h == 0 {
		o = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if z != 3 {
		goto c
	}
	s = r + 16
	t = 8457042
	if s == t {
		goto g
	}
	i = s
	j = t
	k = 3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto i
	}
	l = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[41]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[41]))))
	if u == v {
		i = i + l
		j = j + l
		k = k - l
		goto h
	}
	n = u - v
d:
	if n != 0 {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if C == 287 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	m.StepsLeft = b - 1
	Fn4930(m, c+12, c+4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 1 {
		o = d
		goto b
	}
j:
	o = 0
b:
	f = f + 1
	d = o
	g = g + 4
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
e:
	p = 0
	goto a
g:
	n = 0
	goto d
i:
	n = 0
	goto d
k:
	m.StepsLeft = b
	return 0
}
func Fn4929(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, l, n, e, f, u, v, w, d, o, x, p, g, h, i int32
	var j, y, z, q, r, k, A, B, C int32
	var D, E, s int64
	t = m.G0
	c = t - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 16
	e = l0 + 4
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) < uint32(u-1) {
		goto e
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	A = Fn4817(m, c+16, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn4521(m, 64, 8448644, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if v&8 != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d != x {
		goto b
	}
	p = o + 16
	if p == n {
		goto h
	}
	g = p
	h = n
	i = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto j
	}
	j = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[41]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[41]))))
	if q == r {
		g = g + j
		h = h + j
		i = i - j
		goto i
	}
	k = q - r
c:
	if k == 0 {
		goto f
	}
b:
	e = e + 8
	f = f + 1
	goto d
g:
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	m.StepsLeft = b - 1
	Fn4927(m, c+32, c+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	k = 0
	goto c
j:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
}
func Fn4930(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, w, d, x, e, y, z, A, q, B, C, f, g, h int32
	var D, r, i, j, k, s, t, u, l, v, n, E, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((o-513)&65535) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if w != 256 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+8))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if x != 64 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if y != 64 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if z != 6 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if A != 6 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if B != 4 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C != 1936287860 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != g {
		goto d
	}
e:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(E)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	if o&64 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn625(m, c, 2819, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != D {
		goto a
	}
	r = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = f + r
	k = g + r
	s = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == u {
		goto h
	}
	n = t - u
c:
	if n != 0 {
		goto a
	}
	goto e
h:
	l = 1
	v = s - l
	if v != 0 {
		j = j + l
		k = k + l
		s = v
		goto g
	}
	n = i
	goto c
f:
	m.StepsLeft = b
	return
}
func Fn5092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, n, e, o, p, h, k, i, l, q, f, r, s, j int32
	var t, u int32
	g = 0
	if l1 == g {
		goto d
	}
	if l0 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn24556(m, l1)
	b = m.M
	a = m.StepsLeft
	if d < 0 {
		j = g
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[43]))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32) int32)(m, d+1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e == 0 {
		j = g
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(p)
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a
	return l0
c:
	t = *(*int32)(unsafe.Add(b, _consts[42]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return j
h:
	if c < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn24556(m, l0)
	b = m.M
	a = m.StepsLeft
	if c^2147483647 < h {
		goto c
	}
	k = 0
	if k < h {
		goto i
	}
	i = k
j:
	l = i + c
	q = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l+1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	if c != 0 {
		goto k
	}
l:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(f+l))) = uint8(s)
	j = f
	goto a
e:
	m.StepsLeft = a - 1
	c = Fn24556(m, l1)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto h
	}
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, e, l1, d)
	goto g
i:
	i = h
	goto j
k:
	base.MemoryCopy(m, f+i, l1, c)
	goto l
}
func Fn5250(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, e, n, f, o, p, c, q, r, s, t, u, d, v, h int32
	var w, i, j, k, x, y, z int32
	if l0 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	c = Fn5453(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = int32(uint32(r)>>15) & 4
	s = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if u == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn5224(m, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = k
	if k != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn6065(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto f
	}
	f = g
g:
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = 128
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = o
	goto c
f:
	m.StepsLeft = b - 1
	e = Fn5271(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e == 0 {
		goto d
	}
	f = e
	goto g
b:
	m.StepsLeft = b
	return
	goto c
}
func Fn5281(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, c, g, w, h, x, i, j, y, k, l, z, n, A, o int32
	var p, B, q, r, C, d, s, t, u, D, e int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if v&8 != 0 {
		goto d
	}
	f = 50000
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch w - 34 {
	case 0:
		goto f
	default:
		e = 0
	case 5:
		goto g
	}
a:
	m.StepsLeft = b
	return e
d:
	f = 10000000
	goto e
b:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s + u
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D + u
	e = t
	goto a
g:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + n
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + n
	o = 0
	m.StepsLeft = b - 1
	p = Fn5278(m, l0, 10768268, o, o, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C != 39 {
		e = p
		goto a
	}
	d = q
	s = r
	t = p
	goto b
f:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + h
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + h
	i = 0
	m.StepsLeft = b - 1
	j = Fn5278(m, l0, 10768260, i, i, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z != 34 {
		e = j
		goto a
	}
	d = k
	s = l
	t = j
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn5290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, k, l, u, v, d, e, n, w, c, f, g, h, x, y, o int32
	var z, p, q, r, i, A, B, s, C, t int32
	j = 0
	if l1 == j {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	if uint32(l0-32) < 4294967265 {
		goto e
	}
	if l0 != 1 {
		goto f
	}
g:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 115
e:
	m.StepsLeft = a
	return 32
f:
	k = l0 * 28
	l = int32(1) << (uint(l0) % 32)
	if l&3671025 == 0 {
		t = k + 10768288
		goto a
	}
	if l&385 != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(b, _consts[45]))
	if u == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, _consts[46]))
	if v <= 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[47])))
	e = 0
	n = j
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, _consts[45]))
	c = *(*int32)(unsafe.Add(b, uint32(w+e)))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != f {
		goto l
	}
m:
	r = 0
n:
	i = r
b:
	if i != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if B != 0 {
		t = c
		goto a
	}
c:
	s = n + 1
	C = *(*int32)(unsafe.Add(b, _consts[46]))
	if s < C {
		e = e + 4
		n = s
		goto k
	}
	m.StepsLeft = a
	return 32
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	goto g
h:
	m.StepsLeft = a
	return 32
i:
	m.StepsLeft = a
	return 32
j:
	m.StepsLeft = a
	return 32
l:
	if d == 0 {
		goto o
	}
	if f == 0 {
		goto p
	}
	g = d
	h = f
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[48]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[48]))))
	p = y - z
	if p != 0 {
		r = p
		goto n
	}
	q = 1
	if o != 0 {
		g = g + q
		h = h + q
		goto q
	}
	goto m
o:
	i = -1
	goto b
p:
	i = 1
	goto b
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, k, l, n, g, d, o, p, q, r, s, t, u int32
	var v, h, w, x, y, f int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if j&2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l9
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn6068(m, e, l1, 23, l2, l3, l4, l5, l6, l7, l8, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if n == 2 {
		goto f
	}
	g = 0
g:
	f = g
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	f = -1
	goto d
c:
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	r = Fn5539(m, d, o, p, d, l1, 23, l2, l3, d, d, l4, l5, l5, l7, d, l8, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if 0 <= r {
		f = d
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if t&2 != 0 {
		goto h
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5536(m, h, w, x, 23, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l9
	goto c
b:
	m.StepsLeft = b
	return 0
f:
	g = -1
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6065(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5397(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, e, p, f, g, q, h, i, r, j, s, t, k int32
	var u, v, l, w, x, y, z int32
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	i = Fn5078(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if i == 0 {
		goto c
	}
	m.StepsLeft = b
	return c
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto n
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	e = Fn5078(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto b
	}
	goto h
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	g = Fn5078(m, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if g == 0 {
		goto c
	}
	goto j
k:
	m.StepsLeft = b
	return c
l:
	u = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto m
n:
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5477(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, k, l, bX, r, s, g, at, au, av, aw, ax, ay, az, A, aA int32
	var B, aB, aC, C, aD, aE, aF, aG, D, E, F, G, aH, aI, H, aJ int32
	var aK, aL, c, I, aM, bY, aN, bZ, b0, b1, b2, b3, aO, J, K, aP int32
	var b4, n, b5, b6, b7, b8, t, u, h, aQ, aR, aS, aT, aU, aV, aW int32
	var L, aX, N, aY, aZ, O, a0, a1, a2, a3, P, Q, R, S, a4, a5 int32
	var T, a6, a7, a8, d, U, a9, b9, ba, ca, cb, cc, cd, ce, bb, V int32
	var W, bc, cf, o, cg, ch, ci, cj, v, w, i, bd, be, bf, bg, bh int32
	var bi, bj, X, bk, Y, bl, bm, Z, bn, bo, bp, bq, aa, ab, ac, ad int32
	var br, bs, ae, bt, bu, bv, e, af, bw, ck, bx, cl, cm, cn, co, cp int32
	var by, ag, ah, bz, cq, p, cr, cs, ct, cu, x, y, j, bA, bB, bC int32
	var bD, bE, bF, bG, ai, bH, aj, bI, bJ, ak, bK, bL, bM, bN, al, am int32
	var an, ao, bO, bP, ap, bQ, bR, bS, f, aq, bT, cv, bU, cw, cx, cy int32
	var cz, cA, bV, ar, as, bW, cB, q, cC, cD, cE, cF int32
	_, _, _, _ = b7, ci, ct, cE
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(z)+48))
	l = *(*int32)(unsafe.Add(a, uint32(z)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch bX - 1 {
	case 0, 1, 2:
		goto u
	case 3, 4:
		goto v
	default:
	}
a:
	m.StepsLeft = b
	return
v:
	if l == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+60))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = 0
	if base.B2i32(v == i)|base.B2i32(w == i) != 0 {
		p = i
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bd == 0 {
		p = i
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bf = base.I32_rotl(be, int32(15))
	bg = be ^ 15104
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bh != 0 {
		goto w
	}
	Z = bg
	bn = bf
x:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = Z * 81
	bq = 7
	aa = 5
	ab = base.I32_rotl(bp+base.I32_rotl(bn+Z*9, bq)*aa, bq) * aa
	ac = ab ^ bp + base.I32_rotl(ab, int32(14))
	ad = ac ^ ab + base.I32_rotl(ac, int32(26))
	br = ad ^ ac + base.I32_rotl(ad, aa)
	bs = br ^ ad + base.I32_rotl(br, int32(24))
	ae = bd - 1
	bt = bs & ae
	bu = bo + bt*20
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		p = i
		goto b
	}
	e = bu
	af = 0
	bw = bv
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw != bs|-2147483648 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(ck == 0)|base.B2i32(bx != w) != 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cl != 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cm == 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	cn = Fn24549(m, bx, w)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if co != 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cp == 0 {
		goto m
	}
g:
	by = af + (bt + 1)
	if by&ae != 0 {
		goto z
	}
	ag = bo
A:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == 0 {
		p = i
		goto b
	}
	bz = af + 1
	if uint32(bz) <= uint32((by-ah)&ae) {
		e = ag
		af = bz
		bw = ah
		goto y
	}
	p = i
b:
	if p != l0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)+60))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ct = Fn5172(m, cr, cs, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto f
	}
k:
	if k == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+60))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 0
	if base.B2i32(x == j)|base.B2i32(y == j) != 0 {
		q = j
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bA == 0 {
		q = j
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bC = base.I32_rotl(bB, int32(15))
	bD = bB ^ 15104
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bE != 0 {
		goto B
	}
	ak = bD
	bK = bC
C:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	bM = ak * 81
	bN = 7
	al = 5
	am = base.I32_rotl(bM+base.I32_rotl(bK+ak*9, bN)*al, bN) * al
	an = am ^ bM + base.I32_rotl(am, int32(14))
	ao = an ^ am + base.I32_rotl(an, int32(26))
	bO = ao ^ an + base.I32_rotl(ao, al)
	bP = bO ^ ao + base.I32_rotl(bO, int32(24))
	ap = bA - 1
	bQ = bP & ap
	bR = bL + bQ*20
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == 0 {
		q = j
		goto c
	}
	f = bR
	aq = 0
	bT = bS
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT != bP|-2147483648 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(cv == 0)|base.B2i32(bU != y) != 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cw != 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cx == 0 {
		goto o
	}
n:
	m.StepsLeft = b - 1
	cy = Fn24549(m, bU, y)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cz != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cA == 0 {
		goto o
	}
h:
	bV = aq + (bQ + 1)
	if bV&ap != 0 {
		goto E
	}
	ar = bL
F:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		q = j
		goto c
	}
	bW = aq + 1
	if uint32(bW) <= uint32((bV-as)&ap) {
		f = ar
		aq = bW
		bT = as
		goto D
	}
	q = j
c:
	if q != l0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cE = Fn5172(m, cC, cD, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto f
	}
	goto a
u:
	if l == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+48))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	if base.B2i32(r == g)|base.B2i32(s == g) != 0 {
		n = g
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if at == 0 {
		n = g
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	av = base.I32_rotl(au, int32(15))
	aw = au ^ 15104
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ax != 0 {
		goto G
	}
	C = aw
	aD = av
H:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = C * 81
	aG = 7
	D = 5
	E = base.I32_rotl(aF+base.I32_rotl(aD+C*9, aG)*D, aG) * D
	F = E ^ aF + base.I32_rotl(E, int32(14))
	G = F ^ E + base.I32_rotl(F, int32(26))
	aH = G ^ F + base.I32_rotl(G, D)
	aI = aH ^ G + base.I32_rotl(aH, int32(24))
	H = at - 1
	aJ = aI & H
	aK = aE + aJ*20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == 0 {
		n = g
		goto d
	}
	c = aK
	I = 0
	aM = aL
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != aI|-2147483648 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bY == 0)|base.B2i32(aN != s) != 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b0 == 0 {
		goto r
	}
q:
	m.StepsLeft = b - 1
	b1 = Fn24549(m, aN, s)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2 != 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b3 == 0 {
		goto r
	}
i:
	aO = I + (aJ + 1)
	if aO&H != 0 {
		goto J
	}
	J = aE
K:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		n = g
		goto d
	}
	aP = I + 1
	if uint32(aP) <= uint32((aO-K)&H) {
		c = J
		I = aP
		aM = K
		goto I
	}
	n = g
d:
	if n != l0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	b7 = Fn5172(m, b5, b6, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto f
	}
p:
	if k == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+48))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	if base.B2i32(t == h)|base.B2i32(u == h) != 0 {
		o = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aQ == 0 {
		o = h
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aS = base.I32_rotl(aR, int32(15))
	aT = aR ^ 15104
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU != 0 {
		goto L
	}
	O = aT
	a0 = aS
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	a2 = O * 81
	a3 = 7
	P = 5
	Q = base.I32_rotl(a2+base.I32_rotl(a0+O*9, a3)*P, a3) * P
	R = Q ^ a2 + base.I32_rotl(Q, int32(14))
	S = R ^ Q + base.I32_rotl(R, int32(26))
	a4 = S ^ R + base.I32_rotl(S, P)
	a5 = a4 ^ S + base.I32_rotl(a4, int32(24))
	T = aQ - 1
	a6 = a5 & T
	a7 = a1 + a6*20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		o = h
		goto e
	}
	d = a7
	U = 0
	a9 = a8
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 != a5|-2147483648 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(b9 == 0)|base.B2i32(ba != u) != 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca != 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cb == 0 {
		goto t
	}
s:
	m.StepsLeft = b - 1
	cc = Fn24549(m, ba, u)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd != 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ce == 0 {
		goto t
	}
j:
	bb = U + (a6 + 1)
	if bb&T != 0 {
		goto O
	}
	V = a1
P:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		o = h
		goto e
	}
	bc = U + 1
	if uint32(bc) <= uint32((bb-W)&T) {
		d = V
		U = bc
		a9 = W
		goto N
	}
	o = h
e:
	if o != l0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ci = Fn5172(m, cg, ch, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto f
	}
	m.StepsLeft = b
	return
G:
	ay = ax
	az = aw
	A = s + 1
	aA = av
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = (az + ay&255) * 9
	aB = base.I32_rotl(B+aA, int32(7)) * 5
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC != 0 {
		ay = aC
		az = B
		A = A + 1
		aA = aB
		goto Q
	}
	C = B
	aD = aB
	goto H
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = b4
	goto d
r:
	goto R
J:
	J = c + 20
	goto K
f:
	m.StepsLeft = b
	return
L:
	aV = aU
	aW = aT
	L = u + 1
	aX = aS
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = (aW + aV&255) * 9
	aY = base.I32_rotl(N+aX, int32(7)) * 5
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aZ != 0 {
		aV = aZ
		aW = N
		L = L + 1
		aX = aY
		goto S
	}
	O = N
	a0 = aY
	goto M
T:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = cf
	goto e
t:
	goto T
O:
	V = d + 20
	goto P
w:
	bi = bh
	bj = bg
	X = w + 1
	bk = bf
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = (bj + bi&255) * 9
	bl = base.I32_rotl(Y+bk, int32(7)) * 5
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bm != 0 {
		bi = bm
		bj = Y
		X = X + 1
		bk = bl
		goto U
	}
	Z = Y
	bn = bl
	goto x
V:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = cq
	goto b
m:
	goto V
z:
	ag = e + 20
	goto A
B:
	bF = bE
	bG = bD
	ai = y + 1
	bH = bC
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = (bG + bF&255) * 9
	bI = base.I32_rotl(aj+bH, int32(7)) * 5
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bJ != 0 {
		bF = bJ
		bG = aj
		ai = ai + 1
		bH = bI
		goto W
	}
	ak = aj
	bK = bI
	goto C
X:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = cB
	goto c
o:
	goto X
E:
	ar = f + 20
	goto F
}
func Fn5511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, u, k, v, w, x, y, z, A, f, l, c, n, o, p int32
	var d, q, e, B, r, s, g, t, C, h, D, E int32
	if l0 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 11 < uint32(i) {
		goto a
	}
	j = int32(1) << (uint(i) % 32)
	if j&408 == 0 {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	if l2 < 0 {
		goto k
	}
	m.StepsLeft = a - 1
	z = Fn5077(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = z
l:
	if f != 0 {
		l = f
		goto c
	}
m:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if base.B2i32(c == 0)|base.B2i32(c == l0+44) != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if n == 0 {
		h = c
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)+80))
	if o == 0 {
		h = c
		goto e
	}
	p = -1
	if c == 0 {
		g = p
		goto f
	}
	d = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		g = p
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if q != 0 {
		goto o
	}
g:
	s = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if s != 0 {
		d = s
		goto n
	}
	g = 0
f:
	t = g
p:
	if t != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = C
e:
	D = *(*int32)(unsafe.Add(b, _consts[42]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l
	goto a
i:
	if j&2054 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if l2 < 0 {
		goto q
	}
	k = l2
r:
	m.StepsLeft = a - 1
	v = Fn5455(m, u, l0, l1, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if 0 <= v {
		goto a
	}
	goto m
q:
	k = -1
	goto r
b:
	m.StepsLeft = a
	return
j:
	l = 0
	goto c
k:
	m.StepsLeft = a - 1
	x = Fn5078(m, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = x
	goto l
o:
	e = q
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(e+20) {
		goto t
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if !(uint32(B) < uint32(c)) {
		t = 1
		goto p
	}
t:
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	if r != 0 {
		e = r
		goto s
	}
	goto g
	goto g
}
func Fn5525(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, q, l, b, r, f, g, h, n, s, o, e, p, d, t, u int32
	var v, w, x, y, z, i, j, A int32
	k = 0
	if base.B2i32(l0 == k)|base.B2i32(l1 == k) != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l == 0 {
		goto a
	}
	b = l
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		b = p
		goto d
	}
a:
	m.StepsLeft = c
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto j
	}
k:
	if i != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	m.StepsLeft = c - 1
	Fn5451(m, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto n
	}
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == l1 {
		goto o
	}
	if f == 0 {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	g = f
	h = l1
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if n != s {
		goto s
	}
	o = 1
	if n != 0 {
		g = g + o
		h = h + o
		goto r
	}
	e = 1
b:
	if e != 0 {
		goto g
	}
	goto f
o:
	e = 1
	goto b
p:
	e = 0
	goto b
q:
	e = 0
	goto b
s:
	e = 0
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 2 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == w {
		goto u
	}
v:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y != b {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto i
t:
	u = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if u != b {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	goto c
u:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = i
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = j
	goto m
n:
	m.StepsLeft = c
	return
}
func Fn5537(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, l, n, f, o, p, g, q, r, h, s, t int32
	var c int64
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	if i != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	if h != 0 {
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	c = 0
	*(*int64)(unsafe.Add(a, _consts[56])) = c
	*(*int64)(unsafe.Add(a, _consts[54])) = c
	*(*int64)(unsafe.Add(a, _consts[52])) = c
	*(*int64)(unsafe.Add(a, _consts[51])) = c
	*(*int64)(unsafe.Add(a, _consts[50])) = c
	*(*int64)(unsafe.Add(a, _consts[57])) = c
	goto d
e:
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto l
m:
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, f, g, u, k, l, n, v, w, h, x, c, o, p, d, y int32
	var q, r, s, i, t, e int32
	j = 0
	if l0 == j {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == 18 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		c = l1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch x - 14 {
	case 0:
		goto f
	default:
		e = h
	case 3:
		c = l1
		goto c
	}
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		e = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = u - 2
	if base.B2i32(k == 0)|base.B2i32(k == 16) != 0 {
		e = j
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == g {
		goto g
	}
	n = g
h:
	v = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b
	return v
g:
	n = l
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o == c {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p != 0 {
		goto i
	}
	r = c
j:
	s = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if base.B2i32(i == 0)|base.B2i32(i == o) != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if t == 0 {
		s = i
		goto k
	}
	e = t
	goto b
f:
	c = h
	goto c
l:
	e = d
	goto b
i:
	d = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch y - 14 {
	case 0, 3:
		goto n
	default:
		goto l
	}
d:
	r = d
	goto j
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q != 0 {
		d = q
		goto m
	}
	goto d
	goto d
}
func Fn5620(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var h, i, l, n, f, o, p, j, q, k, v, b, c, r, s, w int32
	var d, t, x, u, g int32
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = o - 2
	if p != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = k
	c = v
b:
	if c == 9 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != 0 {
		g = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = s
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if d == w {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if t != 0 {
		goto h
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if u != 0 {
		d = u
		goto g
	}
a:
	g = 0
c:
	m.StepsLeft = e
	return g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = i - 2
	if base.B2i32(l == 0)|base.B2i32(l == 16) != 0 {
		b = l1
		c = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		b = l1
		c = i
		goto b
	}
	g = n
	goto c
f:
	if p != 16 {
		b = f
		c = o
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q != 18 {
		b = j
		c = q
		goto b
	}
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 9 {
		g = t
		goto c
	}
	goto d
	goto d
}
func Fn5633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, f, i, j, k, c, l, n, o, g, p, q, r int32
	var d int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+200))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 4
		i = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = l1
		j = *(*int32)(unsafe.Add(a, uint32(e)+16))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = j - 1
		m.StepsLeft = b
		return f
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	m.StepsLeft = b
	return c
e:
	p = *(*int32)(unsafe.Add(a, uint32(g)+132))
	q = *(*int32)(unsafe.Add(a, uint32(g)+128))
	m.StepsLeft = b - 1
	Fn5536(m, p, 0, q, 12, g+136)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5637(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, d, j, i, k, l, c, n, g, o, p, q int32
	var e int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+200))
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		j = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
		i = 0
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(l1 != i)
		k = *(*int32)(unsafe.Add(a, uint32(f)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = k - 1
		m.StepsLeft = b
		return d
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
c:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(l1 != 0)
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	m.StepsLeft = b
	return c
e:
	o = *(*int32)(unsafe.Add(a, uint32(g)+132))
	p = *(*int32)(unsafe.Add(a, uint32(g)+128))
	m.StepsLeft = b - 1
	Fn5536(m, o, 0, p, 12, g+136)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, d, k, l, n, o, e, w, p, q, f, x, r, g, y, s int32
	var t, u, h, z, v, i, A, c int32
	if l0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(s-3) < 6 {
		goto c
	}
	t = 0
	u = s - 1
	if base.B2i32(u == t)|base.B2i32(u == 19) != 0 {
		goto c
	}
	c = t
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
e:
	d = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if 13 < uint32(k) {
		goto a
	}
	l = int32(1) << (uint(k) % 32)
	if l&2146 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if x == 1 {
		c = f
		goto b
	}
	r = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(r)+24))
	if g == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if y != 1 {
		r = g
		goto g
	}
	c = g
	goto b
f:
	n = 0
	if l&8704 == n {
		c = n
		goto b
	}
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o == 0 {
		goto d
	}
	e = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if w == 1 {
		goto i
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if p != 0 {
		e = p
		goto h
	}
d:
	q = 0
j:
	m.StepsLeft = a
	return q
i:
	q = e
	goto j
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if h == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if z == 1 {
		c = h
		goto b
	}
	v = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(v)+24))
	if i == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if A != 1 {
		v = i
		goto k
	}
	c = i
	goto b
}
func Fn5713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, e, p, q, r, s, f, t, g, h, u, d, v int32
	var w, i, j, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l2 == 2 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[58]))
	g = t
	h = 57625532
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	d = 0
	m.StepsLeft = b - 1
	v = Fn5546(m, f, g, u, l0, l1, 11, l2, 2, d, l4, d, d, d, l3, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if v < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	i = 1
	j = 2
	if base.B2i32(uint32(l2-i) < uint32(j))|base.B2i32(uint32(l2-115) < uint32(j)) != 0 {
		k = i
		goto g
	}
	k = base.B2i32(uint32(l2-1500) < 100)
g:
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5536(m, o, e, p, 11, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
c:
	g = 0
	h = l0 + 80
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	goto a
}
func Fn5729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, e, w, x, y, z, A, B, C, j, D, k, E, F, l int32
	var G, H, I, J, n, o, p, q, K, L, r, N, O, P, d, s int32
	var Q, V, R, W, X, Y, Z, aa, S, t, u, T, ab, g, ac, c int32
	var ad, h, ae, af, ag, ah, ai, aj, U, ak, al, am, an int32
	var v int64
	i = 0
	if base.B2i32(l0 == i)|(base.B2i32(l3 == i)|base.B2i32(l2 == i)) != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f == 0 {
		goto c
	}
	e = 0
	if base.B2i32(f == e)|base.B2i32(l0 == e) != 0 {
		g = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		g = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = base.I32_rotl(x, int32(15))
	z = x ^ 15104
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A != 0 {
		goto h
	}
	l = z
	G = y
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = l * 81
	J = 7
	n = 5
	o = base.I32_rotl(I+base.I32_rotl(G+l*9, J)*n, J) * n
	p = o ^ I + base.I32_rotl(o, int32(14))
	q = p ^ o + base.I32_rotl(p, int32(26))
	K = q ^ p + base.I32_rotl(q, n)
	L = K ^ q + base.I32_rotl(K, int32(24))
	r = w - 1
	N = L & r
	O = H + N*20
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		g = e
		goto b
	}
	d = O
	s = 0
	Q = P
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != L|-2147483648 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(V == 0)|base.B2i32(R != l0) != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X == 0 {
		goto f
	}
e:
	m.StepsLeft = b - 1
	Y = Fn24549(m, R, l0)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa == 0 {
		goto f
	}
d:
	S = s + (N + 1)
	if S&r != 0 {
		goto k
	}
	t = H
l:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		g = e
		goto b
	}
	T = s + 1
	if uint32(T) <= uint32((S-u)&r) {
		d = t
		s = T
		Q = u
		goto j
	}
	g = e
b:
	if g != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	c = m.T0[ac].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	af = Fn5078(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	ah = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	ai = Fn5161(m, ah, l0, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 <= ai {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != 0 {
		goto n
	}
g:
	am = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
h:
	B = A
	C = z
	j = l0 + 1
	D = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = (C + B&255) * 9
	E = base.I32_rotl(k+D, int32(7)) * 5
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if F != 0 {
		B = F
		C = k
		j = j + 1
		D = E
		goto o
	}
	l = k
	G = E
	goto i
p:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = ab
	goto b
f:
	goto p
k:
	t = d + 20
	goto l
a:
	m.StepsLeft = b
	return
m:
	h = 0
	m.StepsLeft = b - 1
	Fn5536(m, h, h, h, 19, h)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	ak = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, i, u, j, v, w, f, g, k, x, y, l, n, e int32
	var z, A, h, o, B, p, C, D, q, r, s, E int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto b
	}
	f = d
	g = d
	k = 0
c:
	if f|g == 0 {
		goto d
	}
	l = f
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	e = 0
	m.StepsLeft = b - 1
	z = Fn5546(m, g, l, n, e, l1, 18, l2, 2, e, l4, l5, e, e, l3, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto h
	}
	j = d
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = j
	g = i
	k = w
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = u
	goto i
d:
	x = *(*int32)(unsafe.Add(a, _consts[60]))
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	l = y
	n = x
	goto e
a:
	m.StepsLeft = b
	return
f:
	h = 0
	if l0 != 0 {
		goto j
	}
	q = h
	r = h
	s = d
k:
	m.StepsLeft = b - 1
	Fn5536(m, s, r, q, 18, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto l
	}
	p = h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = D
	r = p
	s = o
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = B
	goto m
}
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, i, u, j, v, w, f, g, k, x, y, l, n, e int32
	var z, A, h, o, B, p, C, D, q, r, s, E int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto b
	}
	f = d
	g = d
	k = 0
c:
	if f|g == 0 {
		goto d
	}
	l = f
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	e = 0
	m.StepsLeft = b - 1
	z = Fn5546(m, g, l, n, e, l1, 19, l2, 2, e, l4, l5, e, e, l3, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto h
	}
	j = d
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = j
	g = i
	k = w
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = u
	goto i
d:
	x = *(*int32)(unsafe.Add(a, _consts[60]))
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	l = y
	n = x
	goto e
a:
	m.StepsLeft = b
	return
f:
	h = 0
	if l0 != 0 {
		goto j
	}
	q = h
	r = h
	s = d
k:
	m.StepsLeft = b - 1
	Fn5536(m, s, r, q, 19, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto l
	}
	p = h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = D
	r = p
	s = o
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = B
	goto m
}
func Fn5767(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, q, i, r, s, t, u, c, j, k, v, e, f, w, l int32
	var n, x, o, y, z, A, B, p, g int32
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	if l0 != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v <= k {
		goto i
	}
	p = j
	g = k
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(p+g<<2))) = l1
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if h != 0 {
		c = h
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn5774(m, l0, 40)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	if d != 0 {
		c = d
		goto b
	}
	goto f
a:
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	e = 4
	m.StepsLeft = b - 1
	f = Fn5565(m, j, e, c+e, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		B = *(*int32)(unsafe.Add(a, uint32(c)))
		p = f
		g = B
		goto j
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == l {
		goto k
	}
	o = l
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5536(m, n, o, z, 19, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = x
	goto l
}
func Fn5843(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, e, q, r, s, j, t, k, u, f, v, l, n, w int32
	var o, x, p, y, g, z, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i != 0 {
		goto d
	}
	e = h
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch q - 1 {
	case 0, 1:
		goto f
	default:
		c = d
	case 17:
		goto g
	}
a:
	m.StepsLeft = b
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	c = 0
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if l == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	o = Fn5558(m, w, n, -1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if o != 0 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto h
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5536(m, g, g, g, 1, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	j = Fn5558(m, s, 8491487, -1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto i
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5536(m, f, f, f, 1, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto c
d:
	e = i
	goto e
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn6065(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
h:
	m.StepsLeft = b - 1
	Fn6065(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, c, n, o, p, e, q, r, s, f, t, g, u, v, w int32
	var h, i, x, j, y, k, z, A, B, C, D int32
	_ = n
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	n = Fn5883(m, c+8, l3, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	e = Fn5092(m, p, 9034628)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	r = Fn5883(m, c+12, l4, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn5092(m, e, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto b
	}
	h = f
c:
	m.StepsLeft = a - 1
	i = Fn5092(m, h, 9034334)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	m.StepsLeft = a - 1
	j = Fn5092(m, i, l5)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	m.StepsLeft = a - 1
	k = Fn5092(m, j, 9071009)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	m.StepsLeft = a - 1
	Fn5875(m, l0, 2, l1, l2, 0, k, l6, l7, l8, l9)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = *(*int32)(unsafe.Add(b, _consts[42]))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, _consts[42]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = w
	goto c
}
func Fn6111(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, e, d, g, f, l, p, q, r, s, t, u, n, h int32
	var o, i, v, w, x int32
	_, _ = s, w
	j = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = k
	d = j
	g = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if f == 32 {
		goto a
	}
	if 2 <= uint32((f-9)&255) {
		goto f
	}
	if f != 10 {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = p + l
g:
	n = d + 1
	if n < d {
		goto h
	}
	h = n
i:
	o = 1
	i = e + o
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if v != 0 {
		e = i
		d = h
		g = g + o
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = i
	m.StepsLeft = a - 1
	w = Fn6072(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = h
	goto d
a:
	u = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = u + 1
	goto g
j:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	if d < 5 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if 249 < r-g {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6072(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return d
f:
	if f != 13 {
		goto j
	}
	goto a
c:
	m.StepsLeft = a
	return 0
h:
	h = 2147483647
	goto i
}
func Fn6169(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, o, p, f, g, c, h, i, q, r, d, s, t int32
	var u, e, v, w, x, y, z, A, B int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if uint32(o) <= uint32(n) {
		goto b
	}
	p = o
c:
	f = l + p
	g = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(f) < uint32(g) {
		goto d
	}
	t = j
	u = f
e:
	e = u - l
	v = 0
	if v < e {
		goto f
	}
	w = v
g:
	x = 0
	if x <= e {
		goto h
	}
	y = x
i:
	z = y
	A = w
	B = int32(uint32(e) >> 31)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = A
	m.StepsLeft = b
	return B
k:
	z = r
	A = 0
	B = 1
	goto j
b:
	p = n
	goto c
d:
	c = j
	h = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c != 0 {
		goto m
	}
	r = 0
	switch i - 34 {
	case 0, 5:
		goto n
	default:
		d = r
	case 28:
		goto k
	}
a:
	s = h + 1
	if uint32(s) < uint32(g) {
		c = d
		h = s
		goto l
	}
	t = d
	u = g
	goto e
m:
	if i != c {
		goto o
	}
	q = 0
p:
	d = q
	goto a
o:
	q = c
	goto p
n:
	d = i
	goto a
f:
	w = e
	goto g
h:
	y = t
	goto i
}
func Fn6255(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, g, h, s, t, u, v, d, w, i, x, y, z, j, A, k int32
	var l, c, e, n, f, B, o, C, D, E, F, G, H, I, J, p int32
	var q, K int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if r != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	u = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = base.I32_rem_u_s(d, w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(i) < uint32(x) {
		goto i
	}
	j = i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = A + j<<2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto c
	}
	e = l
	f = k
	c = e
	n = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != d {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, G, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p != 0 {
		e = p
		f = c + 4
		c = e
		n = f
		goto k
	}
c:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	s = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = s
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = base.I32_rem_u_s(d, y)
	j = z
	goto j
m:
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if q == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b
	return K
b:
	goto m
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	E = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, C, l1, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn6643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aB, c, aC, aD, aE, f, N, j, k, aF, O, aG, l, g, P int32
	var Q, R, n, S, T, o, p, U, V, q, r, W, s, t, X, u int32
	var v, Y, Z, aa, ab, ac, ad, ae, af, aH, w, ag, ah, x, ai, y int32
	var z, aj, A, B, ak, C, D, al, am, h, aI, E, aJ, aK, F, an int32
	var aL, aM, ao, aN, aO, aP, G, aQ, ap, H, d, aq, ar, as, aR, at int32
	var I, au, J, e, av, aS, aT, aw, ax, ay, az, aA, i, K int32
	if l1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	L = Fn6436(m, 2)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if L != 0 {
		c = L
		goto c
	}
	F = 0
	an = 524554
h:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8649532)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = b - 1
	Fn11757(m, 13, an, ao, ao)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l1 != F {
		goto i
	}
j:
	K = 0
d:
	m.StepsLeft = b
	return K
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP == 0 {
		goto l
	}
	ap = 0
	m.StepsLeft = b - 1
	H = Fn6512(m, l0)
	a = m.M
	b = m.StepsLeft
	d = base.I32_div_s(H+7, int32(8))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq == ap {
		goto m
	}
	if uint32(H+14) < 15 {
		goto n
	}
	ar = 1
	as = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = 2
	I = as - aR<<(uint(at)%32)
	au = as
	J = d
	e = ap
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 31
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+e&-4)))
	aw = 255
	ax = I >> (uint(av) % 32) & int32(uint32(aT)>>(uint(e<<3)%32)) & aw
	ay = ax + au
	*(*uint8)(unsafe.Add(a, uint32(J+(G-ar)))) = uint8(ay)
	az = 1
	aA = J - az
	if aA != 0 {
		I = I + az
		au = base.B2i32(uint32(ay&aw) < uint32(ax))
		J = aA
		e = int32(uint32(e+(ar-aq<<(uint(at)%32)))>>(uint(av)%32)) + e
		goto o
	}
p:
	i = d
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	K = c
	goto d
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(aC != 0) == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE | 258
e:
	f = 0
	N = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = j - N
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aF&4 != 0 {
		goto q
	}
	if j == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(aH+k<<2)))
	ag = 0
	ah = 16
	x = int32(uint32(w) >> (uint(ah) % 32))
	if x != 0 {
		goto s
	}
	ai = ag
t:
	if x != 0 {
		goto u
	}
	y = w
v:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto w
	}
	aj = 0
x:
	if z != 0 {
		goto y
	}
	A = y
z:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto A
	}
	ak = 0
B:
	if B != 0 {
		goto C
	}
	C = A
D:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto E
	}
	al = 0
F:
	if D != 0 {
		goto G
	}
	am = C
H:
	h = k<<5 | base.B2i32(w != ag) | ai | aj | ak | al + base.B2i32(1 < uint32(am))
f:
	aI = base.I32_div_s(h+7, int32(8))
	if uint32(h+14) < 15 {
		goto I
	}
	E = aI
J:
	m.StepsLeft = b - 1
	aJ = Fn6431(m, c, f, E)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto k
	}
	F = c
	an = 524301
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 2
	c = l1
	goto c
a:
	m.StepsLeft = b
	return 0
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < O {
		goto K
	}
	ae = f
L:
	if j != 0 {
		goto M
	}
	af = 0
N:
	h = af
	goto f
K:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = aG
	g = k
	P = f
	Q = O
	R = f
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto P
	}
	n = -1
Q:
	S = 0
	T = 16
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	p = int32(uint32(o) >> (uint(T) % 32))
	if p != 0 {
		goto R
	}
	U = S
S:
	V = 0
	if p != 0 {
		goto T
	}
	q = o
U:
	r = int32(uint32(q) >> 8)
	if r != 0 {
		goto V
	}
	W = V
W:
	if r != 0 {
		goto X
	}
	s = q
Y:
	t = int32(uint32(s) >> 4)
	if t != 0 {
		goto Z
	}
	X = 0
aa:
	if t != 0 {
		goto ab
	}
	u = s
ac:
	v = int32(uint32(u) >> 2)
	if v != 0 {
		goto ad
	}
	Y = 0
ae:
	if v != 0 {
		goto af
	}
	Z = u
ag:
	if g != 0 {
		goto ah
	}
	aa = U | base.B2i32(o != V) | W | X | Y + base.B2i32(1 < uint32(Z))
ai:
	ab = (n^-1)&32 + P + aa
	ac = 1
	ad = Q - ac
	if ad != 0 {
		l = l + 4
		g = g - ac
		P = ab
		Q = ad
		R = n
		goto O
	}
	ae = ab
	goto L
P:
	n = R
	goto Q
R:
	U = T
	goto S
T:
	q = p
	goto U
V:
	W = 8
	goto W
X:
	s = r
	goto Y
Z:
	X = 4
	goto aa
ab:
	u = t
	goto ac
ad:
	Y = 2
	goto ae
af:
	Z = v
	goto ag
ah:
	aa = S
	goto ai
M:
	af = ae
	goto N
r:
	h = 0
	goto f
s:
	ai = ah
	goto t
u:
	y = x
	goto v
w:
	aj = 8
	goto x
y:
	A = z
	goto z
A:
	ak = 4
	goto B
C:
	C = B
	goto D
E:
	al = 2
	goto F
G:
	am = D
	goto H
I:
	E = N
	goto J
i:
	m.StepsLeft = b - 1
	Fn6434(m, F)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto j
l:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	K = c
	goto d
m:
	if uint32(H+14) < 15 {
		goto aj
	}
	if d == 0 {
		goto p
	}
	base.MemoryFill(m, G, int32(0), d)
	i = d
	goto b
aj:
	i = 0
	goto b
n:
	i = 0
	goto b
}
func Fn6652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, e, q, i, r, d, s, g, j, k, t, u, v, l, w int32
	var x, n, y, h, z, A, o, c int32
	f = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch p - 1 {
	case 0, 5:
		goto c
	default:
		c = f
	}
a:
	m.StepsLeft = b
	return c
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if e == 0 {
		c = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&1 == 0 {
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = i + r
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = i + s
	switch l1 + 1 {
	case 0:
	case 1:
		goto d
	case 2:
		goto e
	default:
		c = -1
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		c = h
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn11773(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	c = o
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	n = x + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b
	return n
d:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	m.StepsLeft = b - 1
	k = Fn11771(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		c = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8630167)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11757(m, 13, 524303, l, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return -1
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, n, o, p, f, q, c, g, r, h, i, s, t, u, j int32
	var v, w, k, x, y, z, l int32
	if l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	e = Fn6433(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8631282)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11757(m, 13, 524301, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	g = 0
	m.StepsLeft = a - 1
	Fn6435(m, c, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = c + 8
	m.StepsLeft = a - 1
	i = Fn6599(m, l0, h, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i <= 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	if t == 0 {
		goto i
	}
	if l2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
c:
	l = c
j:
	m.StepsLeft = a
	return l
f:
	d = *(*int32)(unsafe.Add(b, uint32(l2)))
	if d != 0 {
		c = d
		goto b
	}
	goto g
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8631282)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 13, j, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l2 != 0 {
		goto k
	}
e:
	m.StepsLeft = a - 1
	Fn6434(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	j = 112
	goto d
i:
	j = 524301
	goto d
k:
	y = *(*int32)(unsafe.Add(b, uint32(l2)))
	if y != 0 {
		l = 0
		goto j
	}
	goto e
	goto e
}
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, A, d, B, C, D, E, F, G, e, r, s, H, I, t, g int32
	var i, j, u, k, l, n, h, v, o, p, w, x, y, J, z, K int32
	var L, N, f, O, q int32
	c = 0
	A = m.G0
	d = A - 32
	m.G0 = d
	if l1 == c {
		goto f
	}
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	E = Fn6709(m, d+4, l1, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		q = c
		goto c
	}
g:
	G = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if G != 5 {
		f = c
		goto b
	}
	e = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if s == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	H = Fn6716(m, d+4, r, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		f = c
		goto b
	}
d:
	t = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if t != 0 {
		goto i
	}
j:
	y = d + 4
	if l2 == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(b, uint32(y)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = J
	z = 1
l:
	if z == 0 {
		f = c
		goto b
	}
	m.StepsLeft = a - 1
	K = Fn6713(m, y)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = base.B2i32(K != 0)
b:
	m.StepsLeft = a - 1
	Fn6718(m, d+4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = f
c:
	m.G0 = d + 32
	m.StepsLeft = a
	return q
f:
	m.StepsLeft = a - 1
	B = Fn6711(m, d+4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto g
	}
	q = c
	goto c
a:
	m.StepsLeft = a
	return 0
m:
	f = c
	goto b
n:
	N = *(*int32)(unsafe.Add(b, uint32(g+4)))
	if N == 5 {
		e = g
		goto h
	}
	goto m
i:
	g = e + 20
	i = t
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(j == 0)|base.B2i32(j != u) != 0 {
		o = j
		p = u
		goto e
	}
	k = 8567925
	l = i + 1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if h == 0 {
		o = h
		p = n
		goto e
	}
	v = 1
	if h == n {
		k = k + v
		l = l + v
		goto p
	}
	o = h
	p = n
e:
	if o-p == 0 {
		goto n
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		i = x
		goto o
	}
	goto j
k:
	z = 0
	goto l
}
func Fn6796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, c, p, e, h, i, q, j, r, s, t, u, v, w, x int32
	var k, y, l, z, d, A, B, C, D, n, E, F, f int32
	_, _ = B, E
	g = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 == g {
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn24507(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	e = p
d:
	h = 98
	m.StepsLeft = a - 1
	i = Fn24548(m, l1, h)
	b = m.M
	a = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if q == h {
		goto e
	}
	j = 0
f:
	if e == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	d = Fn6330(m, 57158192)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+28))
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = D & -1
	if j != 0 {
		goto i
	}
	n = 17
j:
	m.StepsLeft = a - 1
	E = Fn6345(m, d, 106, n, e)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
c:
	e = 0
	goto d
e:
	j = i
	goto f
g:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8706760)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l1
	t = *(*int32)(unsafe.Add(b, _consts[28]))
	m.StepsLeft = a - 1
	Fn11757(m, 2, t, 8986447, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, _consts[28]))
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8706760)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if v&-17 == 44 {
		goto k
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 32, 524290, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		f = g
		goto b
	}
a:
	m.StepsLeft = a
	return 0
k:
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 32, 128, k, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = g
	goto b
h:
	m.StepsLeft = a - 1
	B = Fn24500(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	goto b
i:
	n = 1
	goto j
}
func Fn6826(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, k, g, l, n, o, d, h, p, q, r, s, i, t int32
	var u, v, w, x, y, z, A, B, C, j, D int32
	if l0 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e - f
	if e <= f {
		goto f
	}
b:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8719386)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 37, 107, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if k&4 != 0 {
		d = c
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	l = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = o
c:
	h = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if h == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8719386)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11757(m, 37, 102, i, i)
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
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn6265(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11763(m, w, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	Fn11763(m, y, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l0, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, x, c, o, y, d, z, A, B, C, D, g, h, i, j, p int32
	var q, r, k, s, l, E, F, t, G, H, I, J, u, K, v, L int32
	var e, f, N, O, P, w int32
	n = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	m.StepsLeft = a - 1
	o = Fn6386(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	d = -1
	if o != 0 {
		goto d
	}
	w = d
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return w
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	z = Fn7022(m, c+12, c+8, l4)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = n
		f = d
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	C = Fn7023(m, B, c+4)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l4 != C {
		e = g
		f = d
		goto b
	}
	h = 0
	if l4 == h {
		l = h
		goto c
	}
	i = l3
	j = g
	p = l4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q == r {
		goto g
	}
	l = q - r
c:
	if l != 0 {
		e = g
		f = d
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	F = *(*int32)(unsafe.Add(b, uint32(l5)))
	t = *(*int32)(unsafe.Add(b, uint32(F)+56))
	if t != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8401486)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 152, u, u)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = -1
i:
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = L
	f = v
b:
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn7021(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = f
	goto e
g:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto f
	}
	l = h
	goto c
h:
	m.StepsLeft = a - 1
	G = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, E, l5)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = G
	goto i
}
func Fn7053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, c, k, l, n, f, o, d, g, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, e int32
	var J int32
	if l1 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	i = Fn6518(m, l1, h)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
d:
	c = 0
	if l2|l3 == c {
		e = c
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+148))
	if l != 0 {
		goto h
	}
	if l2 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	C = Fn6518(m, l2, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn6448(m, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6448(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
h:
	if l4 != 0 {
		d = c
		g = l4
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	f = Fn6444(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		d = f
		g = f
		goto f
	}
	goto b
f:
	if l2 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+148))
	m.StepsLeft = a - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, p, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn6448(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	if l3 == 0 {
		e = d
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+148))
	m.StepsLeft = a - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, v, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		e = d
		goto c
	}
	m.StepsLeft = a - 1
	Fn6448(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	if l3 == 0 {
		e = c
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	G = Fn6518(m, l3, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn6448(m, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, d, o, e, p, q, r, f, s, t, u, g, v, w int32
	var x, h, i, y, j, k int32
	c = 0
	if l4 == c {
		goto c
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l4))) = e
	if l2 == e {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if p != 0 {
		goto b
	}
	j = 1
d:
	*(*int32)(unsafe.Add(b, uint32(l4))) = j
	k = 1
e:
	m.StepsLeft = a
	return k
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8579998)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 15, 786690, d, d)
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
b:
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u == 1 {
		goto g
	}
	h = 0
h:
	i = h
i:
	if i == 0 {
		k = c
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l4)))
	j = base.B2i32(y == 0)
	goto d
f:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8452223)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11757(m, 15, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	goto i
g:
	g = int32(uint32(l1) >> 3)
	v = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	if uint32(g) < uint32(v) {
		goto j
	}
k:
	h = 1
	goto h
j:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+g))))
	*(*int32)(unsafe.Add(b, uint32(l4))) = int32(uint32(x)>>(uint(l1&7)%32)) & 1
	goto k
}
func Fn7255(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var x, F, d, e, f, g, y, h, G, H, z, k, aj, l, I, n int32
	var J, K, ak, L, al, N, O, o, A, i, P, Q, B, p, am, q int32
	var R, r, S, T, an, U, ao, V, W, s, C, j, X, Y, D, t int32
	var ap, u, Z, v, aa, ab, aq, ac, ar, ad, ae, w, E, af, c, as int32
	var at, ag, au, ah, av, ai, aw int32
	x = 0
	if l0 == x {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == F {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = x
	y = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	if h != 0 {
		goto k
	}
	G = 0
l:
	if G == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != 0 {
		goto n
	}
	k = 1
o:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z != aj {
		o = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if I < l {
		o = k
		goto b
	}
	if I <= l {
		goto p
	}
q:
	if z != 0 {
		goto r
	}
	O = -1
s:
	o = O
b:
	A = o
f:
	if A != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	if i != 0 {
		goto t
	}
	P = 0
u:
	if P == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B != 0 {
		goto w
	}
	p = 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B != am {
		s = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R < q {
		s = p
		goto d
	}
	if R <= q {
		goto y
	}
z:
	if B != 0 {
		goto A
	}
	W = -1
B:
	s = W
d:
	C = s
g:
	if C != 0 {
		goto c
	}
	if f == 0 {
		goto C
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	if j != 0 {
		goto D
	}
	X = 0
E:
	if X == 0 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != 0 {
		goto G
	}
	t = 1
H:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D != ap {
		w = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Z < u {
		w = t
		goto e
	}
	if Z <= u {
		goto I
	}
J:
	if D != 0 {
		goto K
	}
	ae = -1
L:
	w = ae
e:
	E = w
h:
	if E != 0 {
		goto c
	}
	c = y*28 + 57164144
i:
	if c == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if as == 0 {
		goto M
	}
N:
	if c == 0 {
		goto O
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = au
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ah
	if c == 0 {
		goto Q
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = av
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ai
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aw + 1
a:
	m.StepsLeft = b
	return
C:
	c = g + 57164144
	goto i
S:
	c = 0
	goto i
c:
	af = g + 28
	if af != 392 {
		g = af
		y = y + 1
		goto j
	}
	goto S
k:
	G = d
	goto l
m:
	if d != 0 {
		goto T
	}
	H = base.B2i32(h != 0)
U:
	A = H
	goto f
T:
	H = -1
	goto U
n:
	k = -1
	goto o
p:
	n = l<<2 - 4
	J = l + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J - 1
	if K <= 0 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(ak+n)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(al+n)))
	if uint32(N) < uint32(L) {
		o = k
		goto b
	}
	if uint32(N) <= uint32(L) {
		n = n - 4
		J = K
		goto V
	}
	goto q
W:
	A = 0
	goto f
r:
	O = 1
	goto s
t:
	P = e
	goto u
v:
	if e != 0 {
		goto X
	}
	Q = base.B2i32(i != 0)
Y:
	C = Q
	goto g
X:
	Q = -1
	goto Y
w:
	p = -1
	goto x
y:
	r = q<<2 - 4
	S = q + 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S - 1
	if T <= 0 {
		goto aa
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(an+r)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(ao+r)))
	if uint32(V) < uint32(U) {
		s = p
		goto d
	}
	if uint32(V) <= uint32(U) {
		r = r - 4
		S = T
		goto Z
	}
	goto z
aa:
	C = 0
	goto g
A:
	W = 1
	goto B
D:
	X = f
	goto E
F:
	if f != 0 {
		goto ab
	}
	Y = base.B2i32(j != 0)
ac:
	E = Y
	goto h
ab:
	Y = -1
	goto ac
G:
	t = -1
	goto H
I:
	v = u<<2 - 4
	aa = u + 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aa - 1
	if ab <= 0 {
		goto ae
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aq+v)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(ar+v)))
	if uint32(ad) < uint32(ac) {
		w = t
		goto e
	}
	if uint32(ad) <= uint32(ac) {
		v = v - 4
		aa = ab
		goto ad
	}
	goto J
ae:
	E = 0
	goto h
K:
	ae = 1
	goto L
M:
	if c == 0 {
		goto af
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = at
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	goto N
af:
	ag = 0
	goto ag
O:
	ah = 0
	goto P
Q:
	ai = 0
	goto R
}
func Fn7292(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, f, n, o, p, g, q, r, h, s, t, u, d, i, v int32
	var j, w, x, y, z, k, A, B int32
	var e int64
	m.StepsLeft = a - 1
	c = Fn11760(m, 116, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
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
	f = Fn11771(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+108)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = 1
	h = *(*int32)(unsafe.Add(b, _consts[65]))
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = h
	s = *(*int32)(unsafe.Add(b, uint32(h)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = s
	m.StepsLeft = a - 1
	t = Fn6290(m, 6, c, c+88)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn7293(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8573293)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 5, 524303, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	d = c + 8
	e = 0
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(d))) = e
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = 3
	i = -1
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = i
	v = *(*int32)(unsafe.Add(b, uint32(c)+104))
	j = *(*int32)(unsafe.Add(b, uint32(v)+16))
	if j == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	w = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8573293)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 5, 786693, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return c
}
func Fn7311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, x, c, r, y, f, z, A, d, s, B, g, k, l, n, t int32
	var u, v, o, w, p, C, D, E, F, h, e, i, G, H, I, J int32
	var K, L, q int32
	j = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.StepsLeft = a - 1
	r = Fn11760(m, 8, 9076941, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
	f = -1
	if r == 0 {
		q = f
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn7022(m, c+12, c+8, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	s = Fn7023(m, d, c+4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l3 != s {
		goto f
	}
	k = 0
	if l3 == k {
		p = k
		goto d
	}
	l = l2
	n = g
	t = l3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if u == v {
		goto h
	}
	p = u - v
d:
	if p != 0 {
		h = l3
		e = f
		i = g
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l4)+92))
	D = *(*int32)(unsafe.Add(b, uint32(C)+12))
	m.StepsLeft = a - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, d, l4)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = l3
	e = E
	i = g
b:
	m.StepsLeft = a - 1
	Fn11765(m, i, h, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		q = e
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn6513(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	Fn6513(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, d, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = e
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a
	return 0
e:
	h = -1
	e = f
	i = j
	goto b
f:
	h = s
	e = f
	i = g
	goto b
h:
	o = 1
	w = t - o
	if w != 0 {
		l = l + o
		n = n + o
		t = w
		goto g
	}
	p = k
	goto d
}
func Fn7320(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, f, n, o, p, g, q, r, h, s, t, u, d, i, v int32
	var j, w, x, y, z, k, A, B int32
	var e int64
	m.StepsLeft = a - 1
	c = Fn11760(m, 112, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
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
	f = Fn11771(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 1
	h = *(*int32)(unsafe.Add(b, _consts[66]))
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = h
	s = *(*int32)(unsafe.Add(b, uint32(h)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = s & -1025
	m.StepsLeft = a - 1
	t = Fn6289(m, l0, 7, c, c+84)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn7321(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8573322)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 10, 524303, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, c, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	d = c + 8
	e = 0
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(d))) = e
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = 3
	i = -1
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = i
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = i
	v = *(*int32)(unsafe.Add(b, uint32(c)+92))
	j = *(*int32)(unsafe.Add(b, uint32(v)+24))
	if j == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	w = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8573322)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11757(m, 10, 786693, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
h:
	m.StepsLeft = a
	return c
}
func Fn7456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, p, j, c, q, k, d, r, s, t, u, v, w, l, x int32
	var y, n, e, f, g, z, A, o, B, C, D, E int32
	if l0 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8423022)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 11, 786690, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7451(m, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
f:
	m.StepsLeft = a
	return n
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8423022)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11757(m, 11, g, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7451(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	if D == 0 {
		goto g
	}
c:
	m.StepsLeft = a
	return 0
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h != 0 {
		c = h
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto d
	}
	j = 0
	e = j
	f = j
	g = 524303
	goto b
d:
	if c == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	k = q
i:
	m.StepsLeft = a - 1
	d = Fn6683(m, 57165740, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	s = Fn6271(m, c, d, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
h:
	k = -1
	goto i
j:
	e = 0
	f = c
	g = 524301
	goto b
k:
	e = d
	f = c
	g = 524303
	goto b
g:
	m.StepsLeft = a - 1
	Fn6265(m, f)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7465(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, p, q, h, r, i, j, s, t, u, v, e, w, g int32
	var x, y, k, l, z, A, B, C, n, D, E, F, G, H, I, J int32
	var K, f int32
	d = 0
	o = m.G0
	c = o - 96
	m.G0 = c
	if l0 == d {
		goto d
	}
	i = c + 4
	j = c + 8
	if i != 0 {
		goto e
	}
f:
	if j != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	e = Fn8469(m, u, 8965531, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6436(m, 4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	k = c + 92
	if k != 0 {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(b, uint32(c)+92))
	C = *(*int32)(unsafe.Add(b, uint32(c)+88))
	n = c + 16
	m.StepsLeft = a - 1
	D = Fn8467(m, B, C, n, c+12, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	G = Fn6593(m, g, n, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn8447(m, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = g
b:
	m.G0 = c + 96
	m.StepsLeft = a
	return f
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8639928)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11757(m, 34, 114, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(i))) = s
	goto f
g:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(j))) = t
	goto h
i:
	m.StepsLeft = a - 1
	Fn8447(m, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = d
	goto b
j:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(b, uint32(l)+8))
	*(*int32)(unsafe.Add(b, uint32(k))) = z
	A = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int32)(unsafe.Add(b, uint32(c+88))) = A
	goto k
c:
	m.StepsLeft = a - 1
	Fn8447(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6434(m, g)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	goto b
}
func Fn7913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, s, t, n, u, f, v, g, w, h, x, o, c, y, p, i int32
	var d, z, q, j, e, A, r, k, B, C, D, E, F, G, H, I int32
	var J, K, L, N int64
	l = 0
	if l0 == l {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	t = *(*int32)(unsafe.Add(b, _consts[67]))
	J = *(*int64)(unsafe.Add(b, uint32(l0)))
	K = *(*int64)(unsafe.Add(b, _consts[68]))
	L = *(*int64)(unsafe.Add(b, _consts[69]))
	N = *(*int64)(unsafe.Add(b, uint32(l0+8)))
	n = base.B2i32(base.I64_extend_i32_u(s^t)|(J^K|(L^N)) == 0)
i:
	if n != 0 {
		goto e
	}
	if l0 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = u
k:
	if l0 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	g = v
m:
	if l0 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = w
o:
	if l0 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	o = x
q:
	if f != 64 {
		goto r
	}
	i = 0
s:
	if g != 911 {
		goto t
	}
	j = l
u:
	if h != 64 {
		goto v
	}
	k = 0
w:
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn7083(m, l1, l2, 8429822, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if B != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return 1
h:
	n = 1
	goto i
j:
	f = 64
	goto k
l:
	g = 911
	goto m
n:
	h = 64
	goto o
p:
	o = 20
	goto q
r:
	switch f - 672 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	switch f - 1094 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if f != 64 {
		p = 0
		goto D
	}
	c = 57180832
a:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	p = y
D:
	i = p
	goto s
C:
	c = 57180880
	goto a
B:
	c = 57180872
	goto a
z:
	c = 57180864
	goto a
y:
	c = 57180856
	goto a
x:
	c = 57180848
	goto a
A:
	c = 57180840
	goto a
t:
	switch g - 672 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	switch g - 1094 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	if g != 64 {
		q = 0
		goto K
	}
	d = 57180832
b:
	z = *(*int32)(unsafe.Add(b, uint32(d)+4))
	q = z
K:
	j = q
	goto u
J:
	d = 57180880
	goto b
I:
	d = 57180872
	goto b
G:
	d = 57180864
	goto b
F:
	d = 57180856
	goto b
E:
	d = 57180848
	goto b
H:
	d = 57180840
	goto b
v:
	switch h - 672 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
	switch h - 1094 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if h != 64 {
		r = 0
		goto R
	}
	e = 57180832
c:
	A = *(*int32)(unsafe.Add(b, uint32(e)+4))
	r = A
R:
	k = r
	goto w
Q:
	e = 57180880
	goto c
P:
	e = 57180872
	goto c
N:
	e = 57180864
	goto c
M:
	e = 57180856
	goto c
L:
	e = 57180848
	goto c
O:
	e = 57180840
	goto c
f:
	if j == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	D = Fn7083(m, l1, l2, 8660886, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	if D != 0 {
		goto g
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
g:
	if k == 0 {
		goto S
	}
	m.StepsLeft = a - 1
	F = Fn7083(m, l1, l2, 8429534, k)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if F == 0 {
		m.StepsLeft = a
		return 0
	}
S:
	m.StepsLeft = a - 1
	H = Fn7082(m, l1, l2, 8605974, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if H != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
}
func Fn7948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, j, f, k, g, h, d, i, l, e, n, o, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	if a&4 == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+140)))
	if j&17 == 0 {
		return 0
	}
d:
	if l2 != 0 {
		goto e
	}
	if a&8 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if l&64 != 0 {
		goto b
	}
	return 0
a:
	return c
e:
	f = a & 2
	if f == 0 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if k&4 == 0 {
		return 0
	}
f:
	g = 1
	if a&g != 0 {
		goto g
	}
	h = 8256
	if base.B2i32(a&h == h)|f != 0 {
		c = g
		goto a
	}
	d = 0
	if a&8 == d {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+144))
	if i&7 == 0 {
		c = d
		goto a
	}
	return int32(uint32(i)>>2) & 1
g:
	return int32(uint32(a)>>4) & 1
b:
	if a&2 != 0 {
		goto h
	}
c:
	c = 1
	goto a
h:
	e = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if n&168 == e {
		c = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if o&32 == 0 {
		c = e
		goto a
	}
	goto c
	goto c
}
func Fn7982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, o, p, q, i, r, s, t, u, v, j, w, h, d, x int32
	var y, z, A, B, C, D, e, f, E, k, F, l, G, H, I, n int32
	g = 0
	m.StepsLeft = a - 1
	c = Fn6604(m, 57184896)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6565(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn6575(m, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	if 0 < l2 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	C = Fn6277(m, l0, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		n = 1
		goto f
	}
	e = 524303
	f = g
b:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, k, 8564282)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, e, l, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6434(m, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8045(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = k
f:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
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
	Fn11756(m, 9076941, 0, 8564282)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11757(m, 33, 524301, i, i)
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
	j = Fn6604(m, 57157460)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	h = 524301
	if j == 0 {
		e = h
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn6436(m, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		e = h
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn6641(m, d, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		A = *(*int32)(unsafe.Add(b, uint32(c)+4))
		*(*int32)(unsafe.Add(b, uint32(A)+4)) = d
		B = *(*int32)(unsafe.Add(b, uint32(c)+4))
		*(*int32)(unsafe.Add(b, uint32(B))) = 2
		goto e
	}
	e = h
	f = d
	goto b
}
func Fn8090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, n, o, f, p, q, d, g, h, r, i, j, s, k, t int32
	var u, v, w, l, x, y, z int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+84))
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != q {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != t {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)))
	if c == u {
		goto c
	}
a:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8788089)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 101, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8788089)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 786689, f, f)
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
c:
	m.StepsLeft = a - 1
	y = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.StepsLeft = a
	return y
e:
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d != g {
		goto f
	}
	h = 0
g:
	if h != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != r {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if d != i {
		goto h
	}
	j = 0
i:
	if j != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l3)))
	if c != s {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if k == 0 {
		goto c
	}
	if k != d {
		goto a
	}
	goto c
f:
	h = g
	goto g
h:
	j = i
	goto i
}
func Fn8104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, c, n, h, o, p, i, q, r, s, j, t, u, v, e int32
	var g, k, w, x, f int32
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	h = *(*int32)(unsafe.Add(b, uint32(n)+36))
	if h == d {
		goto c
	}
	if l1 < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+8, c+4, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		f = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if uint32(e) < uint32(l1) {
		goto e
	}
	g = l1
f:
	k = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn11765(m, k, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = x
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8403383)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 152, i, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		f = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8403383)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 161, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = d
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	g = e
	goto f
g:
	base.MemoryCopy(m, l0, k, g)
	goto h
}
func Fn8156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, i, r, s, j, t, k, f, u, e, v, l, n, o int32
	var w, x, p, y, q, z, A, d int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g == c {
		d = c
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)+156))
	if i == 0 {
		goto d
	}
	k = 0
	m.StepsLeft = a - 1
	f = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn11759(m, f, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)+156))
	if o == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	q = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
c:
	m.StepsLeft = a - 1
	Fn11763(m, e, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8459830)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 786689, j, j)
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
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	d = q
	goto b
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8459830)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11757(m, 16, 786689, p, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8171(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, o, d, p, q, r, e, f, s, g, h, t int32
	var u, i, v, w, x int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if k != 57164584 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	c = Fn7292(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	if l1&4 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	if l1&3 != 0 {
		goto b
	}
d:
	i = 88
	m.StepsLeft = b - 1
	v = Fn6291(m, 6, c+i, l0+i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn7293(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
f:
	d = 8
	m.StepsLeft = b - 1
	p = Fn7211(m, c+d, l0+d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = r
	if l1&2 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn6517(m, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	if f == 0 {
		goto b
	}
e:
	if l1&1 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn6517(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h
	if h == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, o, f, p, q, r, s, t, g, h, u, i, e, j, v int32
	var k, w, l, c int32
	_ = s
	switch l1 - 9 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = -2
	}
a:
	m.StepsLeft = a
	return c
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g == 0 {
		goto f
	}
	h = 32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(b, uint32(u)))
	switch i - 1034 {
	case 0:
		e = h
		goto b
	case 1:
		goto g
	default:
	}
	if i == 1087 {
		e = h
		goto b
	}
	e = 57
b:
	m.StepsLeft = a - 1
	j = Fn6314(m, g+9, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = j
	if j == 0 {
		c = 0
		goto a
	}
	k = 32
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(b, uint32(w)))
	switch l - 1034 {
	case 0:
		c = k
		goto a
	case 1:
		goto h
	default:
	}
	if l == 1087 {
		c = k
		goto a
	}
	c = 57
	goto a
d:
	d = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	f = Fn8376(m, d, l3, l2, o, d, d, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if f == 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	s = Fn8250(m, l0, r, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return 1
	}
c:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a
	return 0
g:
	e = 56
	goto b
h:
	m.StepsLeft = a
	return 56
}
func Fn8516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, y, X, z, Y, k, c, Z, i, A, B, aa, ab, l, C int32
	var r, D, ac, ad, E, e, F, ae, af, n, s, G, ag, ah, H, j int32
	var I, ai, aj, o, J, t, K, ak, L, al, N, O, p, am, an, q int32
	var P, u, Q, ao, d, ap, v, R, S, aq, T, ar, w, U, x, V int32
	var W, as, at, f int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if h == 16 {
		f = g
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if 5 <= l1 {
		goto d
	}
	v = l0
	R = l1
	S = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = (aq - 48) & 255
	if uint32(T) <= 54 {
		goto f
	}
	w = -1
g:
	if w < 0 {
		f = g
		goto b
	}
	U = 1
	x = base.I32_extend8_s(w) | S<<4
	V = R - U
	if V != 0 {
		v = v + U
		R = V
		S = x
		goto e
	}
	W = 8
	as = x<<(uint(W)%32) | int32(uint32(x&65280)>>(uint(W)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2+h))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = at + 2
h:
	f = 1
b:
	m.StepsLeft = b
	return f
c:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if y == -1 {
		goto i
	}
	if y != h {
		f = g
		goto b
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = X + z
	m.StepsLeft = b
	return z
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = h
	goto j
d:
	if 12 < h {
		f = g
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1))))
	if Y != 0 {
		f = g
		goto b
	}
	k = l2 + h
	c = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	i = l0
	A = c
	B = Z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aa = Fn6296(m, base.I32_extend8_s(B))
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		d = c
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	l = ab + A*10 - 48
	if 255 < uint32(l) {
		d = c
		goto a
	}
	C = i + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = 0
	if base.B2i32(r == D)|base.B2i32(r == 46) == D {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(l)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if ac != 46 {
		d = c
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	E = 0
	e = i + 4
	F = ad
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ae = Fn6296(m, base.I32_extend8_s(F))
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		d = c
		goto a
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(e-2))))
	n = af + E*10 - 48
	if 255 < uint32(n) {
		d = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	G = 0
	if base.B2i32(s == G)|base.B2i32(s == 46) == G {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(n)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	if ag != 46 {
		d = c
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	H = 0
	j = e
	I = ah
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ai = Fn6296(m, base.I32_extend8_s(I))
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		d = c
		goto a
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	o = aj + H*10 - 48
	if 255 < uint32(o) {
		d = c
		goto a
	}
	J = j + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = 0
	if base.B2i32(t == K)|base.B2i32(t == 46) == K {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(o)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if ak != 46 {
		d = c
		goto a
	}
	L = j + 2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 0
	O = al
	p = L
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	am = Fn6296(m, base.I32_extend8_s(O))
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		d = c
		goto a
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = an + N*10 - 48
	if 255 < uint32(q) {
		d = c
		goto a
	}
	P = p + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = 0
	if base.B2i32(u == Q)|base.B2i32(u == 46) == Q {
		goto r
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(q)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	d = base.B2i32(ao == 0)
a:
	if d == 0 {
		f = g
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ap + 4
	goto h
l:
	if l != 0 {
		i = C
		A = l
		B = r
		goto k
	}
	d = c
	goto a
n:
	if n != 0 {
		E = n
		e = e + 1
		F = s
		goto m
	}
	d = c
	goto a
p:
	if o != 0 {
		H = o
		j = J
		I = t
		goto o
	}
	d = c
	goto a
r:
	if q != 0 {
		N = q
		O = u
		p = P
		goto q
	}
	d = c
	goto a
f:
	ar = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[70])))
	w = ar
	goto g
}
func Fn8526(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, e, n, c, o, p, q, d, g, r, s, t, u, v, w int32
	var h, x, y, z, i, A, B, j, C, k int32
	f = *(*int32)(unsafe.Add(b, _consts[71]))
	if f != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	l = *(*int32)(unsafe.Add(b, _consts[72]))
	if l != 0 {
		goto e
	}
	j = f
f:
	m.StepsLeft = a - 1
	Fn11763(m, j, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, _consts[72])) = k
	*(*int32)(unsafe.Add(b, _consts[71])) = k
	goto d
e:
	e = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, _consts[71]))
	c = n + e*12
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn11763(m, o, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if q != 0 {
		goto h
	}
b:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11763(m, y, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = e + 1
	A = *(*int32)(unsafe.Add(b, _consts[72]))
	if uint32(i) < uint32(A) {
		e = i
		goto g
	}
	B = *(*int32)(unsafe.Add(b, _consts[71]))
	j = B
	goto f
a:
	m.StepsLeft = a
	return
h:
	d = 4
	g = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	s = *(*int32)(unsafe.Add(b, uint32(r+d-4)))
	m.StepsLeft = a - 1
	Fn11763(m, s, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+4))
	v = *(*int32)(unsafe.Add(b, uint32(u+d)))
	m.StepsLeft = a - 1
	Fn11763(m, v, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = g + 1
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(h) < uint32(x) {
		d = d + 8
		g = h
		goto i
	}
	goto b
	goto b
}
func Fn8898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, w, l, g, n, x, o, p, d, y, z, q, r, s, h int32
	var t, A, u, v, c, B, C, D, E, F, G, i, H, I, j, J int32
	var K, L, N, O, P, Q, R, S, T, e int32
	_, _, _, _ = E, L, P, R
	k = 0
	f = 1
	if l1 == k {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		e = f
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto c
	}
	g = l1
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn24549(m, 8508471, n)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto i
	}
	o = g + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		g = o
		n = p
		goto h
	}
c:
	d = 0
j:
	if d != 0 {
		goto k
	}
	q = k
l:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
	if base.B2i32(l1 == r)|0 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto d
	}
	h = l1
	t = s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn24549(m, 8550112, t)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto n
	}
	u = h + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		h = u
		t = v
		goto m
	}
d:
	c = 0
o:
	if c == 0 {
		e = f
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 4 {
		goto p
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8551(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn6326(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	i = Fn8576(m, l2, G, q)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	if i == 0 {
		goto q
	}
e:
	m.StepsLeft = a - 1
	P = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = base.B2i32(T != 0)
b:
	m.StepsLeft = a
	return e
i:
	d = g
	goto j
k:
	y = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if y == 4 {
		z = *(*int32)(unsafe.Add(b, uint32(d)+8))
		q = z
		goto l
	}
	m.StepsLeft = a
	return 0
n:
	c = h
	goto o
p:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a - 1
	R = Fn6329(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
q:
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	j = Fn8036(m, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+20))
	if K == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	m.StepsLeft = a - 1
	L = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
g:
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	if O == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn8902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, f, w, l, g, n, x, o, p, d, y, z, q, r, s, h int32
	var t, A, u, v, c, B, C, D, E, F, G, i, H, I, j, J int32
	var K, L, N, O, P, Q, R, S, T, e int32
	_, _, _, _ = C, L, P, R
	k = 0
	f = 1
	if l1 == k {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		e = f
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto c
	}
	g = l1
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	x = Fn24549(m, 8508471, n)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto i
	}
	o = g + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		g = o
		n = p
		goto h
	}
c:
	d = 0
j:
	if d != 0 {
		goto k
	}
	q = k
l:
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
	if base.B2i32(l1 == r)|0 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto d
	}
	h = l1
	t = s
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	A = Fn24549(m, 8429822, t)
	b = m.M
	a = m.StepsLeft
	if A == 0 {
		goto n
	}
	u = h + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		h = u
		t = v
		goto m
	}
d:
	c = 0
o:
	if c == 0 {
		e = f
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 4 {
		goto p
	}
	m.StepsLeft = a - 1
	C = Fn6326(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	F = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn8447(m, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn8469(m, l2, E, q)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	if i == 0 {
		goto q
	}
e:
	m.StepsLeft = a - 1
	P = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = base.B2i32(T != 0)
b:
	m.StepsLeft = a
	return e
i:
	d = g
	goto j
k:
	y = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if y == 4 {
		z = *(*int32)(unsafe.Add(b, uint32(d)+8))
		q = z
		goto l
	}
	m.StepsLeft = a
	return 0
n:
	c = h
	goto o
p:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a - 1
	R = Fn6329(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
q:
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	j = Fn8039(m, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+16))
	if K == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	m.StepsLeft = a - 1
	L = Fn6327(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
g:
	O = *(*int32)(unsafe.Add(b, uint32(l0)))
	if O == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn9191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, Q, R, aE, aF, aG, aH, c, e, S, T, U, f, n, o int32
	var p, V, u, W, v, X, w, x, y, Y, g, aI, l, z, aJ, aK int32
	var Z, aL, aM, A, aN, aa, aO, ab, ac, ad, q, ae, af, ag, ah, r int32
	var i, ai, aj, ak, al, B, h, aP, C, aQ, aR, aS, aT, D, E, F int32
	var G, aU, am, an, ao, s, ap, aq, ar, as, t, j, at, au, av, aw int32
	var H, d, aV, I, aW, aX, aY, aZ, J, K, L, k, a0, a1, N, a2 int32
	var a3, a4, ax, a5, ay, a6, az, aA, a7, a8, aB, a9, ba, aC, bb, bc int32
	var aD int32
	_ = ba
	if l6 != 0 {
		goto g
	}
	O = 4408
h:
	if l6 != 0 {
		goto i
	}
	P = 4406
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if Q&1 != 0 {
		goto k
	}
	R = P
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = R
	aE = Q&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(aE)
	if l3 != 0 {
		goto m
	}
n:
	if l1 != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	bb = Fn9196(m, l0, l5)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aD = bb
q:
	m.StepsLeft = b
	return aD
g:
	O = 4409
	goto h
i:
	P = 4407
	goto j
k:
	R = O
	goto l
m:
	m.StepsLeft = b - 1
	aF = Fn8932(m, l0, l3, l4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		aD = 0
		goto q
	}
	goto n
a:
	m.StepsLeft = b
	return 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aH == l2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, 0, 8450677)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 105, aB, aB)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aC
	goto p
s:
	m.StepsLeft = b - 1
	ba = Fn8945(m, l1, e, c)
	a = m.M
	b = m.StepsLeft
	aC = 4199
	goto c
r:
	c = l0 + 128
	e = l2 << 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if base.B2i32(S&64 == 0)^int32(uint32(S&2)>>1) != 0 {
		goto s
	}
	T = 0
	if base.B2i32(l1 == T)|base.B2i32(c == T) != 0 {
		goto b
	}
	if base.B2i32(e == 128)|base.B2i32(e == 256)|base.B2i32(e == 192) == 0 {
		goto d
	}
	if e == 128 {
		goto t
	}
	if e == 192 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 14
e:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 16711935
	n = 8
	o = 24
	p = base.I32_rotr(U&f, n) | base.I32_rotr(U, o)&f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = base.I32_rotr(V&f, n) | base.I32_rotr(V, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = base.I32_rotr(W&f, n) | base.I32_rotr(W, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = base.I32_rotr(X&f, n) | base.I32_rotr(X, o)&f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if e == 128 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = 16711935
	ae = 8
	af = 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = base.I32_rotr(ad&q, ae) | base.I32_rotr(ad, af)&q
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = base.I32_rotr(ag&q, ae) | base.I32_rotr(ag, af)&q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	if e == 192 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = 16711935
	ap = 8
	aq = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = base.I32_rotr(ao&s, ap) | base.I32_rotr(ao, aq)&s
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	as = base.I32_rotr(ar&s, ap) | base.I32_rotr(ar, aq)&s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	if e != 256 {
		goto b
	}
	t = -192
	j = as
	at = u
	au = v
	av = p
	aw = w
	H = 10911104
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = t + c
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1020
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>22)&I)+uint32(_consts[76]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>14)&I)+uint32(_consts[73]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&I)+uint32(_consts[74]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j&255<<2)+uint32(_consts[75]))))
	J = aV ^ (aW ^ (aX<<24 ^ av ^ aY<<16 ^ aZ<<8))
	*(*int32)(unsafe.Add(a, uint32(d+224))) = J
	K = at ^ J
	*(*int32)(unsafe.Add(a, uint32(d+228))) = K
	L = K ^ au
	*(*int32)(unsafe.Add(a, uint32(d+232))) = L
	k = L ^ aw
	*(*int32)(unsafe.Add(a, uint32(d+236))) = k
	if t == 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[76]))))
	a1 = *(*int32)(unsafe.Add(a, uint32(d+208)))
	N = 1020
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>22)&N)+uint32(_consts[73]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>14)&N)+uint32(_consts[74]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&N)+uint32(_consts[75]))))
	ax = a0 ^ (a1 ^ a2<<24 ^ a3<<16 ^ a4<<8)
	*(*int32)(unsafe.Add(a, uint32(d+240))) = ax
	a5 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	ay = a5 ^ ax
	*(*int32)(unsafe.Add(a, uint32(d+244))) = ay
	a6 = *(*int32)(unsafe.Add(a, uint32(d+216)))
	az = a6 ^ ay
	*(*int32)(unsafe.Add(a, uint32(d+248))) = az
	aA = j ^ az
	*(*int32)(unsafe.Add(a, uint32(d+252))) = aA
	t = t + 32
	j = aA
	at = K
	au = L
	av = J
	aw = k
	H = H + 4
	goto x
d:
	aC = 4198
	goto c
b:
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 10
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 12
	goto e
f:
	goto b
v:
	x = 10911104
	y = -160
	Y = p
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + y
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	l = *(*int32)(unsafe.Add(a, uint32(g+172)))
	z = 1020
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>14)&z)+uint32(_consts[73]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&z)+uint32(_consts[74]))))
	Z = 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l&255<<2)+uint32(_consts[75]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>22)&z)+uint32(_consts[76]))))
	A = aI ^ (aJ<<24 ^ Y ^ aK<<(uint(Z)%32) ^ aL<<8 ^ aM)
	*(*int32)(unsafe.Add(a, uint32(g+176))) = A
	aN = *(*int32)(unsafe.Add(a, uint32(g+164)))
	aa = aN ^ A
	*(*int32)(unsafe.Add(a, uint32(g+180))) = aa
	aO = *(*int32)(unsafe.Add(a, uint32(g+168)))
	ab = aO ^ aa
	*(*int32)(unsafe.Add(a, uint32(g+184))) = ab
	*(*int32)(unsafe.Add(a, uint32(g+188))) = l ^ ab
	ac = y + Z
	if ac != 0 {
		x = x + 4
		y = ac
		Y = A
		goto y
	}
	goto f
w:
	r = -168
	i = ah
	ai = u
	aj = v
	ak = p
	al = w
	B = 10911104
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = r + c
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1020
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&C)+uint32(_consts[76]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&C)+uint32(_consts[73]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&C)+uint32(_consts[74]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[75]))))
	D = aP ^ (aQ ^ (aR<<24 ^ ak ^ aS<<16 ^ aT<<8))
	*(*int32)(unsafe.Add(a, uint32(h+192))) = D
	E = ai ^ D
	*(*int32)(unsafe.Add(a, uint32(h+196))) = E
	F = E ^ aj
	*(*int32)(unsafe.Add(a, uint32(h+200))) = F
	G = F ^ al
	*(*int32)(unsafe.Add(a, uint32(h+204))) = G
	if r == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+184)))
	am = aU ^ G
	*(*int32)(unsafe.Add(a, uint32(h+208))) = am
	an = i ^ am
	*(*int32)(unsafe.Add(a, uint32(h+212))) = an
	r = r + 24
	i = an
	ai = E
	aj = F
	ak = D
	al = G
	B = B + 4
	goto z
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, d, e, f, c, q, i, j, k, l, n, o, g, r, p, s int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	if h == 0 {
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
				q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
				i = 1
				m.StepsLeft = a - 1
				Fn9298(m, e, d, c, l0+128, l0+256, l0+384, l0+32, int32(uint32(q)>>(uint(i)%32))&i)
				b = m.M
				a = m.StepsLeft
				j = d + c
				k = e + c
				l = f - c
				if f < c {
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
			r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			p = 1
			m.StepsLeft = a - 1
			Fn9298(m, o, n, g, l0+128, l0+256, l0+384, l0+32, int32(uint32(r)>>(uint(p)%32))&p)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a
		return 1
	}
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32))(m, l2, l1, l3, l0+128, l0+32)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 1
}
func Fn9492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int64
	var f, g, h, i, j, k, l, n, o int32
	base.MemoryFill(m, l0+32, int32(0), int32(88))
	b = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	c = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	d = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g ^ 1779033703
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h ^ -1150833019
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i ^ 1013904242
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j ^ -1521486534
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k ^ 1359893119
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l ^ -1694144372
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n ^ 528734635
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o ^ 1541459225
	return 1
}
func Fn9606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 8
	f = int32(uint32(e) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(h)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(uint32(j) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(uint32(p) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(s)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = int32(uint32(u) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(x)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = int32(uint32(z) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(B)
	return
}
func Fn9622(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, h, t, u, v, i, e, d, j, w, x, k, y int32
	var z, l, A, B, C, D, E, F, G, H, I, f, g, J, n, o int32
	var p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn9623(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	p = 0
c:
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn8449(m, h, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn8466(m, h, s)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn8452(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8899(m, c+8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn6424(m, c+36, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn6424(m, c+708, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11763(m, c, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	if f != 0 {
		goto g
	}
h:
	if g != 0 {
		goto i
	}
j:
	p = c
	goto c
d:
	i = 8
	e = c + i
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto k
	}
	k = 0
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	l = 1
m:
	if l != 0 {
		goto f
	}
	goto e
k:
	m.StepsLeft = b - 1
	w = Fn8456(m, j)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(d)+4))
		k = x
		goto l
	}
	l = 0
	goto m
g:
	n = 36
	base.MemoryCopy(m, c+n, l0+n, f)
	goto h
i:
	o = 708
	base.MemoryCopy(m, c+o, l0+o, g)
	goto j
}
func Fn9664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, A, l, f, n, B, o, p, g, q, C, D, E, r, F int32
	var s, G, t, H, I, u, h, v, J, w, x, d, y, z, K, L int32
	var e, i, j int32
	c = 1
	if l1 == 0 {
		j = c
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	A = base.B2i32(k == 0)
	if k == 0 {
		j = c
		goto d
	}
	if A|base.B2i32(l1 == 0) != 0 {
		e = c
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l == 0 {
		goto e
	}
	f = l1
	n = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	B = Fn24549(m, 8663024, n)
	b = m.M
	a = m.StepsLeft
	if B == 0 {
		goto j
	}
	o = f + 20
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	if p != 0 {
		f = o
		n = p
		goto i
	}
e:
	g = 0
k:
	if g != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto f
	}
	h = l1
	v = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn24549(m, 8567924, v)
	b = m.M
	a = m.StepsLeft
	if J == 0 {
		goto o
	}
	w = h + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		h = w
		v = x
		goto n
	}
f:
	d = 0
p:
	if d == 0 {
		e = c
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if y != 0 {
		goto q
	}
g:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = 0
	i = 1
h:
	j = i
d:
	m.StepsLeft = a
	return j
b:
	i = e
	goto h
c:
	e = 0
	goto b
j:
	g = f
	goto k
l:
	q = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if C == 1 {
		goto r
	}
	t = -1
s:
	m.StepsLeft = a - 1
	H = Fn6729(m, g, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	goto m
r:
	if q == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	s = Fn8598(m, q)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s <= 0 {
		goto c
	}
	t = s
	goto s
t:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8662376)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 129, r, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		i = 0
		goto h
	}
a:
	m.StepsLeft = a
	return 0
o:
	d = h
	goto p
u:
	m.StepsLeft = a - 1
	K = Fn6744(m, d, y, z)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = c
		goto b
	}
	goto c
q:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if z != 0 {
		goto u
	}
	goto g
	goto g
}
func Fn9756(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, r, s, t, u, v, g, e, d, h, w int32
	var x, i, y, z, j, A, B, C, D, E, F, G, H, k, I int32
	var f int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn11760(m, 32, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	q = Fn8906(m, o, p, c+16, c+20)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	u = Fn8906(m, s, t, c+24, c+28)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	g = 4
	e = c + g
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	j = 1
g:
	if j != 0 {
		m.StepsLeft = b
		return c
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn8896(m, c+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn11765(m, C, D, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn11765(m, F, G, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn11763(m, c, 9076941, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn8556(m, h)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(d)+4))
		i = x
		goto f
	}
	j = 0
	goto g
}
func Fn9813(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, c, p, q, d, r, s, e, t int32
	var u, f, v, w int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	Fn8447(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	Fn6773(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	Fn11763(m, n, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto i
	}
b:
	base.MemoryFill(m, l0, int32(0), int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 19
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 34359738371
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11765(m, c, p, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11765(m, d, r, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11765(m, e, t, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn11765(m, f, v, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, n, J, h, K, o, L, N, c, t, u, v, w, O, P, p int32
	var d, x, e, y, z, A, q, i, Q, j, B, k, C, D, R, E int32
	var S, F, G, l, r, f, g, H, T, I int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	h = Fn6444(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h != 0 {
		goto g
	}
	I = 0
h:
	m.StepsLeft = b
	return I
b:
	m.StepsLeft = b
	return 0
g:
	if l2&4 == 0 {
		c = 1
		goto d
	}
	o = 0
	if base.B2i32(s == o)|base.B2i32(n == o) != 0 {
		c = o
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn8083(m, s, n, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	c = base.B2i32(L == 0)
d:
	if l2&3 != 0 {
		goto i
	}
	H = c
j:
	m.StepsLeft = b - 1
	Fn6448(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	I = H
	goto h
i:
	if l2&2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(t == u)|base.B2i32(v == u) != 0 {
		goto e
	}
	w = 1
	if c == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	O = Fn8084(m, n, t, v, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	f = base.B2i32(O == 0)
	g = w
a:
	H = f & g
	goto j
e:
	p = 0
	if l2&1 == p {
		f = c
		g = p
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if base.B2i32(d == x)|base.B2i32(e == x) != 0 {
		f = c
		g = p
		goto a
	}
	y = 1
	if c == 0 {
		goto l
	}
	if e != 0 {
		goto m
	}
	z = 0
n:
	if z == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		goto p
	}
	i = 1
q:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q != Q {
		l = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B < j {
		l = i
		goto c
	}
	if B <= j {
		goto r
	}
s:
	if q != 0 {
		goto t
	}
	G = -1
u:
	l = G
c:
	r = l
f:
	f = base.B2i32(r == 0)
	g = y
	goto a
k:
	f = 0
	g = w
	goto a
l:
	f = 0
	g = y
	goto a
m:
	z = d
	goto n
o:
	if d != 0 {
		goto v
	}
	A = base.B2i32(e != 0)
w:
	r = A
	goto f
v:
	A = -1
	goto w
p:
	i = -1
	goto q
r:
	k = j<<2 - 4
	C = j + 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C - 1
	if D <= 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(R+k)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(S+k)))
	if uint32(F) < uint32(E) {
		l = i
		goto c
	}
	if uint32(F) <= uint32(E) {
		k = k - 4
		C = D
		goto x
	}
	goto s
y:
	r = 0
	goto f
t:
	G = 1
	goto u
}
func Fn10003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, E, p, q, d, F, G, r, e, s, H, t, u, f int32
	var I, J, v, g, w, K, x, y, h, L, N, z, i, A, O, B int32
	var C, j, P, Q, R, S, k, T, U, V, D, W, X, Y, l int32
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto c
	}
	c = l1
	o = n
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	E = Fn24549(m, 8475918, o)
	b = m.M
	a = m.StepsLeft
	if E == 0 {
		goto l
	}
	p = c + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		c = p
		o = q
		goto k
	}
c:
	d = 0
m:
	if d == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	F = Fn6723(m, d, l2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		m.StepsLeft = a
		return 0
	}
n:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto d
	}
	e = l1
	s = r
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn24549(m, 8475818, s)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto p
	}
	t = e + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		e = t
		s = u
		goto o
	}
d:
	f = 0
q:
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	I = Fn6723(m, f, l3)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	m.StepsLeft = a
	return 0
l:
	d = c
	goto m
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
	K = Fn24549(m, 8662443, w)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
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
	if h == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	L = Fn6723(m, h, l4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto g
	}
	m.StepsLeft = a
	return 0
p:
	f = e
	goto q
g:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto h
	}
	i = l1
	A = z
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	O = Fn24549(m, 8403720, A)
	b = m.M
	a = m.StepsLeft
	if O == 0 {
		goto v
	}
	B = i + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		i = B
		A = C
		goto u
	}
h:
	j = 0
w:
	if j != 0 {
		goto x
	}
	if l0 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
s:
	h = g
	goto t
b:
	k = 0
	T = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	U = Fn7084(m, k, l1, 8808388, l0+9, T)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		l = k
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if D != 0 {
		goto y
	}
j:
	l = 1
i:
	m.StepsLeft = a
	return l
v:
	j = i
	goto w
x:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if 1 < uint32(P) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	R = Fn6744(m, j, l0+9, Q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
y:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	X = Fn7084(m, 0, l1, 8417768, D, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		l = k
		goto i
	}
	goto j
	goto j
}
func Fn10076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, c, f, j, g, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, h, y, d int32
	i = m.G0
	e = i - 16
	m.G0 = e
	if l1 != 4 {
		h = 0
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	if c == f {
		d = f
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+144))
	if j != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+148))
	k = *(*int32)(unsafe.Add(b, uint32(c)+152))
	if k != 0 {
		goto f
	}
	if g != 0 {
		goto d
	}
	d = c
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	Fn10062(m, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	goto b
e:
	d = c
	goto b
d:
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	q = *(*int32)(unsafe.Add(b, uint32(p)+48))
	m.StepsLeft = a - 1
	r = Fn10040(m, c, g, q)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8788589)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(e))) = w
	m.StepsLeft = a - 1
	Fn11757(m, 57, 158, 8404410, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = c
	goto c
f:
	if g != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	n = Fn10065(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		h = c
		goto c
	}
	d = c
	goto b
h:
	l = *(*int32)(unsafe.Add(b, uint32(c)+156))
	if l&1 == 0 {
		goto d
	}
	goto i
a:
	m.StepsLeft = a
	return 0
g:
	d = c
	goto b
}
func Fn10120(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, o, p, q, r, s, t, u, d, v, w, x int32
	var y, z, e, f, A, B, C, D, g, c, E, F int32
	var h int64
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn8447(m, i)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn8447(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn8447(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn8447(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if r == 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn6424(m, l0+56, 64)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	Fn6424(m, d, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	Fn11763(m, y, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn11763(m, l0, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t == 0 {
		goto b
	}
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f != 0 {
		goto i
	}
	g = e
j:
	c = l0 + 32
	m.StepsLeft = b - 1
	Fn11763(m, g, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	m.StepsLeft = b - 1
	Fn6424(m, f, B<<9|64)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = D
	goto j
}
func Fn10125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, h, l, f, n, o, g, p, q, r, s, t, u, i int32
	var v, e int32
	var c int64
	d = 0
	if l2 == d {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if j != 0 {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	if k != 0 {
		e = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l1 != l {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn8451(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == 0 {
		e = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	g = Fn11759(m, o, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
c:
	m.StepsLeft = b - 1
	Fn10117(m, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = 0
e:
	m.StepsLeft = b - 1
	Fn8452(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = i
a:
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return 0
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = l2 + 88
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 56
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = g + r<<9
	m.StepsLeft = b - 1
	s = Fn10126(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		i = 1
		goto e
	}
	goto c
	goto c
}
func Fn10148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, c, e, s, j, g, k, t, l, n, h, u, v, i, w int32
	var x, y, o, z, p, A, B, C, q, D, E, F, G, H, d int32
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	e = 1
	if l1 == f {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		d = e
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
	t = Fn24549(m, 8403720, k)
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
	h = 0
f:
	if h == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn6757(m, h, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 1 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, o, 8494281)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 158, p, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = o
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
e:
	h = g
	goto f
i:
	if i == 0 {
		d = e
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if B != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	G = Fn10125(m, F, i, l0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		d = G
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if i == x {
		goto i
	}
	goto h
j:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, q, 8494281)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11757(m, 57, 178, 8765316, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = q
	goto b
}
func Fn10225(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, d, k, l, n, o, f, p, e, q, r, s, t, g, h int32
	var u, v, i, w, x, y, z int32
	m.StepsLeft = a - 1
	c = Fn11760(m, 148, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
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
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	d = Fn8451(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	m.StepsLeft = a - 1
	n = Fn8453(m, d, l, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	if f == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	if p == f {
		goto g
	}
	m.StepsLeft = a - 1
	e = Fn8451(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	m.StepsLeft = a - 1
	s = Fn8453(m, e, r, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		goto b
	}
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if g == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	h = Fn8670(m, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	if h != 0 {
		m.StepsLeft = a
		return c
	}
b:
	m.StepsLeft = a - 1
	Fn8452(m, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d != i {
		goto j
	}
c:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn7032(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11765(m, c, 148, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a
	return c
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	goto h
i:
	m.StepsLeft = a
	return c
j:
	m.StepsLeft = a - 1
	Fn8452(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, e, q, P, r, s, f, Q, t, R, S, u, g, v, T int32
	var w, x, h, y, U, V, z, W, X, A, i, B, Y, C, D, j int32
	var Z, aa, ab, E, k, F, ac, G, H, l, ad, ae, af, ag, I, n int32
	var J, ah, K, L, o, N, O, ai, aj, d int32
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
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn24549(m, 8688831, q)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto i
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto h
	}
c:
	f = 0
j:
	if f != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto d
	}
	g = l1
	v = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	T = Fn24549(m, 8429508, v)
	b = m.M
	a = m.StepsLeft
	if T == 0 {
		goto n
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto m
	}
d:
	h = 0
o:
	if h != 0 {
		goto p
	}
q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto e
	}
	i = l1
	B = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn24549(m, 8605871, B)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto s
	}
	C = i + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		i = C
		B = D
		goto r
	}
e:
	j = 0
t:
	if j != 0 {
		goto u
	}
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	if E == 0 {
		goto f
	}
	k = l1
	F = E
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ac = Fn24549(m, 8612139, F)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto x
	}
	G = k + 20
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	if H != 0 {
		k = G
		F = H
		goto w
	}
f:
	l = 0
y:
	if l != 0 {
		goto z
	}
A:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	if I == 0 {
		goto g
	}
	n = l1
	J = I
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn24549(m, 8657211, J)
	b = m.M
	a = m.StepsLeft
	if ah == 0 {
		goto C
	}
	K = n + 20
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	if L != 0 {
		n = K
		J = L
		goto B
	}
g:
	o = 0
D:
	if o != 0 {
		goto E
	}
F:
	d = 1
a:
	m.StepsLeft = a
	return d
i:
	f = e
	goto j
k:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	switch Q {
	case 0:
		t = 9076941
	case 1:
		goto G
	default:
		d = c
		goto a
	}
H:
	m.StepsLeft = a - 1
	R = Fn6742(m, f, t)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		d = c
		goto a
	}
	goto l
G:
	t = 8965030
	goto H
b:
	m.StepsLeft = a
	return 0
n:
	h = g
	goto o
p:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if y != 0 {
		goto I
	}
	z = 9076941
J:
	m.StepsLeft = a - 1
	W = Fn6742(m, h, z)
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
	goto q
I:
	m.StepsLeft = a - 1
	U = Fn8596(m, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	z = U
	goto J
s:
	j = i
	goto t
u:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	aa = Fn6729(m, j, Z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		d = c
		goto a
	}
	goto v
x:
	l = k
	goto y
z:
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	af = Fn6750(m, l, ad, ae)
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
	goto A
C:
	o = n
	goto D
E:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if N != 0 {
		goto K
	}
	O = 9076941
L:
	m.StepsLeft = a - 1
	ai = Fn6742(m, o, O)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		d = c
		goto a
	}
	goto F
K:
	O = N
	goto L
}
func Fn10323(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, c, C, e int32
	d = 0
	if l0 == d {
		e = d
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn8595(m, l0, 8965531)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		c = 57263920
		goto b
	}
	m.StepsLeft = a - 1
	h = Fn8595(m, l0, 8947974)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		c = 57263928
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn8595(m, l0, 8939019)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = 57263936
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn8595(m, l0, 8946927)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = 57263944
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn8595(m, l0, 8957922)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = 57263952
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn8595(m, l0, 8947790)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = 57263960
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn8595(m, l0, 8938759)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = 57263968
		goto b
	}
	m.StepsLeft = a - 1
	u = Fn8595(m, l0, 8947965)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		c = 57263976
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn8595(m, l0, 8939010)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		c = 57263984
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn8595(m, l0, 8946918)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = 57263992
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn8595(m, l0, 8957913)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		e = d
		goto c
	}
	c = 57264000
b:
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	e = C
c:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
}
func Fn10604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, i, x, y, g, z, h, A, j, k, B, l, C, n, D int32
	var o, E, F, G, H, I, p, J, K, q, e, r, s, t, f, u int32
	var v, L, N, c int32
	_ = N
	w = m.G0
	d = w - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	if i != 0 {
		h = i
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	g = Fn8469(m, x, l0+13, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+324)) = g
	if g != 0 {
		h = g
		goto c
	}
	c = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	if h == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(h)+12))
	j = 1
	k = int32(uint32(A)>>(uint(j)%32)) & j
e:
	if k != 0 {
		goto f
	}
	o = 1
	if l1 == 0 {
		c = o
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn24556(m, l1)
	b = m.M
	a = m.StepsLeft
	if uint32(E) <= 49 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, p, 8701401)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	m.StepsLeft = a - 1
	Fn11757(m, 57, 122, 8515540, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		c = p
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	k = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, l, 8701401)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 183, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = l
	goto b
i:
	q = l0 + 13
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = q + e
	s = l1 + e
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if t == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(t)
	f = e + 1
	if 49 != f {
		e = f
		goto j
	}
	u = q + f
	v = l1 + f
l:
	L = 0
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(L)
	m.StepsLeft = a - 1
	N = Fn24556(m, v)
	b = m.M
	a = m.StepsLeft
	c = o
	goto b
g:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	m.StepsLeft = a - 1
	G = Fn8595(m, F, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto i
	}
	goto h
k:
	u = r
	v = s
	goto l
}
func Fn10725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, g, d, o, p, h, e, i, j, k, f, q, r, s int32
	var t int32
	c = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	switch l {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	c = c + 8
	goto f
b:
	d = l0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	switch o {
	case 0:
		goto j
	default:
	case 10:
		goto k
	}
	d = d + 8
	goto i
g:
	g = 0
	goto b
h:
	n = *(*int32)(unsafe.Add(b, uint32(c+4)))
	g = n
	goto b
c:
	e = l0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i == 0 {
		goto a
	}
	if i != 40 {
		goto m
	}
	if g == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(e+4)))
	k = 0
	if base.B2i32(j == k)|base.B2i32(h == k) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	r = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, f, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if r == 0 {
		goto e
	}
	m.StepsLeft = a
	return f
j:
	h = 0
	goto c
k:
	p = *(*int32)(unsafe.Add(b, uint32(d+4)))
	h = p
	goto c
a:
	m.StepsLeft = a
	return 0
m:
	e = e + 8
	goto l
e:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return 0
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn10832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, o, E, p, q, f, r, F, s, t, g, u, h, v, G int32
	var w, x, i, y, j, z, H, A, B, k, d, I, J, K, L, N int32
	var O, l, n, P, C, Q, R, S, e int32
	D = m.G0
	c = D - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(b, uint32(o)+4))
	p = E
i:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto c
	}
	f = l1
	r = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn24549(m, 8550112, r)
	b = m.M
	a = m.StepsLeft
	if F == 0 {
		goto k
	}
	s = f + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		f = s
		r = t
		goto j
	}
c:
	g = 0
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto d
	}
	h = l1
	v = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn24549(m, 8508471, v)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		goto n
	}
	w = h + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		h = w
		v = x
		goto m
	}
d:
	i = 0
o:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y == 0 {
		goto e
	}
	j = l1
	z = y
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn24549(m, 8482965, z)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto q
	}
	A = j + 20
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	if B != 0 {
		j = A
		z = B
		goto p
	}
e:
	k = 0
r:
	if g == 0 {
		goto f
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	I = Fn6755(m, g, c+12)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = d
		goto b
	}
	if i != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn8551(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = base.B2i32(n != l)
	if n == l {
		goto f
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	C = Fn8576(m, p, n, P)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = C
	if C == 0 {
		e = d
		goto b
	}
f:
	if k == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	R = Fn6721(m, k, l0+4)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto g
	}
	e = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
h:
	p = 0
	goto i
k:
	g = f
	goto l
n:
	i = h
	goto o
q:
	k = j
	goto r
a:
	m.StepsLeft = a
	return 0
s:
	m.StepsLeft = a - 1
	K = Fn6755(m, i, c+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		e = d
		goto b
	}
	goto t
g:
	e = 1
	goto b
}
func Fn11216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, c, q, i, e, r, s, t, u, j, v, f, w, k, l int32
	var n, d, x, y, o, z, A, B, C, g int32
	h = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = q
	i = c + 12
	m.StepsLeft = a - 1
	e = Fn7430(m, i, l1, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	if s != 116 {
		goto e
	}
	m.StepsLeft = a - 1
	f = Fn8252(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		d = 0
		goto c
	}
	k = 0
	l = *(*int32)(unsafe.Add(b, uint32(f)+80))
	*(*int32)(unsafe.Add(b, uint32(f)+80)) = l + 1
	if k < l {
		goto f
	}
	n = k
g:
	d = n
c:
	m.StepsLeft = a - 1
	Fn8248(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		g = h
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = 8
	m.StepsLeft = a - 1
	Fn7203(m, d+o, i, c+o, c+4)
	b = m.M
	a = m.StepsLeft
	z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if A == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B != 0 {
		goto h
	}
d:
	m.StepsLeft = a - 1
	Fn7321(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = h
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8439325)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 129, j, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	goto c
f:
	n = f
	goto g
h:
	*(*int32)(unsafe.Add(b, uint32(l0))) = y
	g = d
	goto b
}
func Fn11594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, g, e, o, p, q, aE, aF, r, K, aG, s, c, aH, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, t, u, Y, h, v, Z int32
	var aa, ab, ac, w, x, y, aI, aJ, aK, i, ad, ae, aL, aM, j, af int32
	var ag, ah, ai, aj, k, aN, aO, z, f, A, ak, aP, B, d, aQ, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, C, D, ax, l, E int32
	var ay, az, aA, aB, F, G, H, aR, aS, aT, n, I, aC, J, aU, aV int32
	aD = m.G0
	g = aD - 16
	m.G0 = g
	if 1073741824 <= uint32(l3) {
		goto c
	}
	ai = l1
	aj = l2
	k = l3
d:
	if k != 0 {
		goto e
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return 1
c:
	e = l0 + 32
	o = l1
	p = l2
	q = l3
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aE = Fn8591(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aE
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	K = g + 12
	aG = m.G0
	s = 16
	c = aG - s
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(T)
	U = 8
	V = 24
	W = P | O<<(uint(U)%32) | N<<(uint(s)%32) | L<<(uint(V)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	X = T | S<<(uint(U)%32) | R<<(uint(s)%32) | Q<<(uint(V)%32)
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	t = p
	u = o
	Y = 1073741824
	h = aH & 7
	v = 0
	Z = W
	aa = X
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto i
	}
	w = v
	x = Z
	y = aa
j:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+h))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aK = aI ^ aJ
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aK)
	i = 1
	ad = (h + i) & 7
	ae = Y - i
	if ae != 0 {
		t = t + i
		u = u + i
		Y = ae
		h = ad
		v = w
		Z = x
		aa = y
		goto h
	}
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e))) = y
k:
	*(*int32)(unsafe.Add(a, uint32(K))) = ad
	m.G0 = c + 16
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn8592(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	j = 1073741824
	af = o + j
	ag = p + j
	ah = q - j
	if q < j {
		o = af
		p = ag
		q = ah
		goto g
	}
	ai = af
	aj = ag
	k = ah
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn9295(m, c, r, r+128, r+256)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	w = v + 1
	x = ab
	y = ac
	goto j
e:
	m.StepsLeft = b - 1
	aN = Fn8591(m, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f = l0 + 32
	A = 8
	ak = g + A
	aP = m.G0
	B = 16
	d = aP - B
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(as)
	at = 24
	au = ao | an<<(uint(A)%32) | am<<(uint(B)%32) | al<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	av = as | ar<<(uint(A)%32) | aq<<(uint(B)%32) | ap<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = aQ & 7
	if k == 0 {
		J = aw
		goto b
	}
	C = aj
	D = ai
	ax = k
	l = aw
	E = 0
	ay = au
	az = av
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto m
	}
	F = E
	G = ay
	H = az
n:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+8+l))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aT = aR ^ aS
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aT)
	n = 1
	I = (l + n) & 7
	aC = ax - n
	if aC != 0 {
		C = C + n
		D = D + n
		ax = aC
		l = I
		E = F
		ay = G
		az = H
		goto l
	}
	if F == 0 {
		J = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	J = I
b:
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	m.G0 = d + 16
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn8592(m, l0, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn9295(m, d, z, z+128, z+256)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	F = E + 1
	G = aA
	H = aB
	goto n
}
func Fn11626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, c, e, o, f, p, q, i, r, s, j, t, g, k, u int32
	var v, w, x, y, z, l, d, A int32
	h = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = h
	if l1 == h {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8585(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 17 <= uint32(e) {
		goto d
	}
	f = -1
	m.StepsLeft = a - 1
	p = Fn6703(m, l1, c+28, c, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != e {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if i == 58 {
		g = 128
		goto c
	}
	if i != 160 {
		goto e
	}
	g = 40
c:
	if e != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	w = Fn8558(m, l0, 3, g, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		d = f
		goto b
	}
	m.StepsLeft = a - 1
	y = Fn8571(m, l0, int32(uint32(g)>>3))
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		goto h
	}
	l = e
i:
	d = l
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn6655(m, 8982706)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return 0
e:
	if i == 120 {
		g = 64
		goto c
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8638320)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 108, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = f
	goto b
f:
	k = 0
	m.StepsLeft = a - 1
	u = Fn8559(m, l0, k, k, c, -1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = f
		goto b
	}
	goto g
h:
	l = -1
	goto i
}
func Fn11742(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, f, c, h, q, i, r, g, j, d, k, s, t, l, n int32
	var u, v, o int32
	m.StepsLeft = b - 1
	e = Fn11743(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	f = -64
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = f + e
	h = c + 384
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q&1 != 0 {
		goto e
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c+256))) = g
	*(*int32)(unsafe.Add(a, uint32(c+320))) = g
	j = g
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
g:
	*(*int32)(unsafe.Add(a, uint32(c+512))) = -1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+192))) = d
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int32)(unsafe.Add(a, uint32(c+128))) = d
	k = c + 448
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn11763(m, s, 9076941, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	n = c + 576
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn11763(m, u, 9076941, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	o = f + 4
	if o != 0 {
		f = o
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+576)) = 0
	goto c
e:
	i = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if i == 0 {
		goto g
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r)
	j = 1
	goto f
}
func Fn11861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, d, c, n, o, p, h, q, r, s, t, u, v, i, w int32
	var g, x, y, z, A, B, j, k, C, D, f int32
	e = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	if l3 == e {
		f = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11, c, h, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s <= 0 {
		f = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	i = Fn6596(m, u, 0, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if i < 0 {
		f = e
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn11759(m, i, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	if g == 0 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	A = Fn6596(m, y, d+12, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = C + (A - D)
	f = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
b:
	m.StepsLeft = b
	return 0
}
func Fn12352(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, n, g, h, o, p, i, q, r, s, t, j, u, e, f int32
	var v, w, k, x, y, z, A, l int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if c&18 != 0 {
		goto e
	}
	k = 514
	if c&k != k {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if x != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b
	return y
b:
	m.StepsLeft = b
	return l
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c&1024 == 0 {
		e = c
		f = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = n + d
	if g <= 0 {
		goto f
	}
	h = g
g:
	m.StepsLeft = b - 1
	o = Fn12291(m, l0, h, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	if o != 0 {
		l = 0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = s + t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = u & -1537
	f = j
c:
	v = e | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(v)
	if f == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b
	return w
f:
	if c&16 == 0 {
		e = c
		f = d
		goto c
	}
	h = 1
	goto g
d:
	m.StepsLeft = b
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryFill(m, q+r, int32(0), i)
	goto i
j:
	m.StepsLeft = b
	return 0
a:
	if c&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	z = Fn12244(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	l = z
	goto b
k:
	m.StepsLeft = b
	return 0
}
func Fn12499(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, e, t, u, f, v, d, g, h, i, j, k, w, x, y int32
	var l, n, z, o int32
	var p, q, A, r int64
	s = m.G0
	c = s - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < e {
		goto b
	}
	r = l1
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	f = m.T0[u].(func(*base.Module, int32, int64) int32)(m, t, r)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	if 0 <= f {
		goto e
	}
	if d == 27 {
		goto d
	}
e:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, _consts[82]))
	if h == 0 {
		goto g
	}
	j = h
h:
	if uint32(d) <= 76 {
		goto i
	}
	k = 0
j:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[83]))))
	x = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	y = Fn24444(m, w+56375288, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = y
	if g != 0 {
		goto k
	}
	l = 9076941
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8677623
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 45897
	n = 1546
	m.StepsLeft = b - 1
	Fn12226(m, n, 8526694, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = n
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return o
b:
	p = base.I64_extend_i32_u(e)
	q = l1 + p - 1
	A = base.I64_rem_s(q, p)
	r = q - A
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	o = 0
	goto m
g:
	i = 74433188
	*(*int32)(unsafe.Add(a, _consts[82])) = i
	j = i
	goto h
i:
	k = d
	goto j
k:
	l = g
	goto l
}
func Fn12562(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, k, h, l, o, c, p, e, q, r, s, t, i, n, u int32
	var d, v, f, w, x, y, z int32
	j = 0
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if j <= g {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	if g != 0 {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d = *(*int32)(unsafe.Add(a, uint32(u)+72))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if v&32 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12283(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	z = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(z)
	goto c
d:
	k = g
	h = l0 + 120
	l = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(o)+72))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if p&32 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn12283(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	i = t
j:
	n = l + 1
	if n < base.I32_extend8_s(i) {
		k = i
		h = h + 4
		l = n
		goto h
	}
	goto e
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = r - 1
	i = k
	goto j
a:
	m.StepsLeft = b
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = x - 1
	goto g
}
func Fn12602(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, h, i, b, j, k, l, n, o, p, q, r, f, e, s int32
	var t, u int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if g&144 == 0 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	Fn12351(m, l0)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
f:
	m.StepsLeft = c - 1
	b = Fn12251(m, d, 32)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+368))
	if uint32(k) <= uint32(b) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(l) <= uint32(b) {
		f = 128
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(b) < uint32(n) {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+318)))
	f = o
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 7838
	t = 4112
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	u = int32(uint32(f+1048544) >> 4)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(u)
	m.StepsLeft = c
	return e
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto f
	}
	goto e
a:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c
	return 7
b:
	p = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = c - 1
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
	goto c
}
func Fn12641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, c, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, e, f int64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((d-1)&255) <= 5 {
		goto a
	}
	if d&254 != 8 {
		goto b
	}
	e = base.I64_extend_i32_u(d - 8)
c:
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e < f {
		goto d
	}
	if f < e {
		goto e
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if 2 <= uint32(j) {
		goto f
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+26)) = uint8(n)
	o = int32(*(*int8)(unsafe.Add(a, uint32(l2)+22)))
	m.StepsLeft = b
	return o
b:
	m.StepsLeft = b - 1
	p = Fn12614(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = l1 + g&63
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))))
	e = (r<<48 | s<<56 | t<<40 | u<<32 | v<<24 | w<<16 | x<<8 + y) >> (uint(z) % 64)
	goto c
d:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l2)+24)))
	m.StepsLeft = b
	return h
e:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l2)+25)))
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	k = Fn12614(m, l0, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
g:
	m.StepsLeft = b
	return 0
}
func Fn12741(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, p, F, q, r, i, s, j, t, G, k, c, d, u, H, I int32
	var f, v, w, J, K, L, N, O, P, l, x, Q, R, S, T, e int32
	var n, g, U, y, z, A, o, V, B, W, X, Y, Z, C, aa, D int32
	var ab, ac, ad, ae, E int32
	_, _ = X, ac
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	p = Fn12728(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	r = 0
	if q|base.B2i32(p <= r) == r {
		goto g
	}
h:
	if l1 == 0 {
		goto d
	}
	if q != 0 {
		goto i
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = D
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ac = Fn12294(m, ab, 8862999, -1, D, -1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn12730(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	E = 1
j:
	m.StepsLeft = b
	return E
c:
	m.StepsLeft = b
	return 0
g:
	i = p - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 1
	j = i + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i+h+s))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[86]))))
	if G != 0 {
		i = j
		goto k
	}
	if t == 0 {
		goto l
	}
	k = j + h
	c = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = k + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch u - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto m
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto n
	default:
	}
	switch u - 194 {
	case 0:
		goto o
	default:
	case 31:
		goto p
	case 32:
		goto q
	case 33:
		goto r
	case 45:
		goto s
	}
a:
	o = c + j
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+o))))
	if V != 0 {
		goto t
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(Z)
	C = 0
	if C < o {
		E = C
		goto j
	}
	goto h
l:
	m.StepsLeft = b
	return 0
u:
	e = c + 2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = k + e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g != 226 {
		goto w
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if U != 128 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if y&254 == 168 {
		goto x
	}
e:
	e = e + 1
	goto v
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if T != 160 {
		goto a
	}
	c = c + 2
	goto b
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if R != 154 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if S != 128 {
		goto a
	}
	c = c + 3
	goto b
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch P - 128 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		goto a
	}
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if N != 128 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if O != 128 {
		goto a
	}
	c = c + 3
	goto b
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if K != 187 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if L != 191 {
		goto a
	}
	c = c + 3
	goto b
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch H - 42 {
	case 0:
		goto A
	default:
		goto a
	case 5:
		goto u
	}
m:
	c = c + 1
	goto b
A:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if I == 0 {
		goto a
	}
	f = c + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = k + f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v-1))))
	if w != 47 {
		goto C
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v-2))))
	if J == 42 {
		c = f
		goto b
	}
D:
	f = f + 1
	goto B
C:
	if w == 0 {
		goto a
	}
	goto D
z:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if Q != 159 {
		goto a
	}
	c = c + 3
	goto b
y:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if 0 <= base.I32_extend8_s(l) {
		goto a
	}
	if 139 <= uint32(l) {
		goto E
	}
F:
	c = c + 3
	goto b
E:
	x = l - 168
	if base.B2i32(7 < uint32(x))|base.B2i32(int32(1)<<(uint(x)%32)&131 == 0) != 0 {
		goto a
	}
	goto F
f:
	c = A + base.B2i32(z != 0)
	goto b
x:
	z = y
	A = e + 2
	goto f
w:
	if base.B2i32(int32(1)<<(uint(g)%32)&9217 == 0)|base.B2i32(13 < uint32(g)) != 0 {
		goto e
	}
	z = g
	A = e
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	if l1 == 0 {
		goto d
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	X = Fn12294(m, W, 8862999, -1, B, -1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	goto d
i:
	m.StepsLeft = b - 1
	Fn12366(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn12748(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, E, g, F, d, s, t, i, u, G, j, H, k, e, v, w int32
	var I, x, y, l, J, K, L, z, A, b, N, O, P, Q, R, S int32
	var T, n, o, p, U, q, V, r, W, f, X, Y, Z, aa int32
	var B, C, D int64
	h = 0
	E = m.G0
	g = E - 16
	m.G0 = g
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if uint32(d) <= uint32(l1) {
		f = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+l1))))
	i = int32(uint32(t) >> 4)
	if 192 <= uint32(t) {
		goto g
	}
	j = i
	B = 1
h:
	C = base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(j)&255 + B
	if uint64(base.I64_extend_i32_u(d)) < uint64(C) {
		goto i
	}
j:
	f = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = c - 1
	Y = Fn12754(m, l0, l1, f+X)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Y + aa
	m.G0 = g + 16
	m.StepsLeft = c
	return
l:
	k = g + 12
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch i - 13 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	z = l1 + 8
	if uint32(e) <= uint32(z) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = A + l1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if N != 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if P != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if Q != 0 {
		r = 0
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	n = R<<16 | S<<24 | T<<8
	o = z + A
	p = 9
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = n | U
	D = base.I64_extend_i32_u(p) + (base.I64_extend_i32_u(q) + base.I64_extend_i32_u(l1))
	if uint64(D) <= uint64(base.I64_extend_i32_u(e)) {
		r = q
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(e-V)) < uint64(D) {
		goto c
	}
	r = q
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
f:
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = W
	goto a
g:
	if i != 12 {
		goto l
	}
	u = l1 + 1
	if uint32(d) <= uint32(u) {
		f = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u+s))))
	j = G
	B = 2
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(d-H)) < uint64(C) {
		f = h
		goto a
	}
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto f
n:
	x = l1 + 4
	if uint32(e) <= uint32(x) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = y + l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	n = J<<16 | K<<24 | L<<8
	o = x + y
	p = 5
	goto e
m:
	v = l1 + 2
	if uint32(e) <= uint32(v) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w+1))))
	n = I << 8
	o = v + w
	p = 3
	goto e
k:
	m.StepsLeft = c
	return
}
func Fn12864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, b, i, j, k, l, n, e, f, g, o, p, q, r int32
	var c int64
	_ = q
	h = m.G0
	b = h - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	if l1 != 0 {
		goto c
	}
	f = l2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f | 65536
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	g = b + 60
	m.StepsLeft = d - 1
	o = Fn12847(m, g, l3)
	a = m.M
	d = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o|1 == 0 {
		goto e
	}
b:
	m.G0 = b + 96
	m.StepsLeft = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if j == n {
		goto f
	}
	e = l2 | 262144
g:
	f = e
	goto d
f:
	e = l2
	goto g
a:
	m.StepsLeft = d
	return
e:
	m.StepsLeft = d - 1
	q = Fn12846(m, g, 0)
	a = m.M
	d = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12865(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, q, r, s, c, i, t, u, e, j, k, v, f, l int32
	var g, w, x, y, z, d, n int32
	_ = x
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto b
	}
	c = h
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if i == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	e = u + 12
	j = -1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = j + 1
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != v {
		e = e + 16
		j = k
		goto e
	}
	f = k
f:
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if o == 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	r = Fn12417(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto c
i:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	q = p | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(q)
	goto j
a:
	m.StepsLeft = b
	return
d:
	f = -32768
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(w <= g) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = g + 1
		z = *(*int32)(unsafe.Add(a, uint32(c)+104))
		d = z + g*20
		n = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
		*(*int32)(unsafe.Add(a, uint32(d))) = 148
		goto h
	}
	m.StepsLeft = b - 1
	x = Fn12430(m, c, 148, l, f, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn12880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, f, c, F, G, g, s, h, i, j, t, H, I, u, J int32
	var K, v, L, w, x, y, k, d, N, O, l, z, n, o, p, A int32
	var P, Q, B, R, S, C, T, U, V, D, e, E int32
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < r {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
f:
	f = q
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = l1 + 8 + f*48
	if c == l0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F != G {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto i
	}
	if g == 0 {
		goto b
	}
	h = g
	i = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if j == t {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[87]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[87]))))
	if H != I {
		goto b
	}
l:
	u = 1
	h = h + u
	i = i + u
	goto j
a:
	E = f + 1
	if E != r {
		f = E
		goto h
	}
	goto g
b:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if J&4 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	if L&8 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < y {
		goto m
	}
n:
	e = 0
e:
	if e == 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
i:
	if g != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
k:
	if j != 0 {
		goto l
	}
	m.StepsLeft = b
	return 1
m:
	k = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = w + 8 + k*48
	if d == l0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != O {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto p
	}
	if l == 0 {
		goto d
	}
	n = l
	o = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p == A {
		goto r
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[87]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[87]))))
	if P != Q {
		goto d
	}
s:
	B = 1
	n = n + B
	o = o + B
	goto q
c:
	D = k + 1
	if D != y {
		k = D
		goto o
	}
	goto n
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if R&4 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	C = *(*int32)(unsafe.Add(a, uint32(S)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if T&8 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.StepsLeft = b - 1
	V = Fn12880(m, l0, U)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto c
	}
	e = 1
	goto e
p:
	if l != 0 {
		goto d
	}
	e = 1
	goto e
r:
	if p != 0 {
		goto s
	}
	e = 1
	goto e
}
func Fn12882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, e, h, l, n, o, p, i, f, q, r, s, t, u int32
	var v, w, j, g, x, y, z, A int32
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+5)))
	if k&320 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if c == 0 {
		goto a
	}
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l != 169 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if u <= d {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w = *(*int32)(unsafe.Add(a, uint32(v+d*24)))
	if w != l1 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	g = Fn12856(m, h, l1, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn12878(m, e, 7874, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(A+d*24))) = g
a:
	m.StepsLeft = b
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n <= d {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = *(*int32)(unsafe.Add(a, uint32(o+d*20)+4))
	if p != l1 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	f = Fn12856(m, h, l1, i, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn12878(m, e, 7874, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(t+d*20)+4)) = f
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
}
func Fn12924(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _ = q, s
	b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(e) <= uint32(b) {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(f) <= uint32(b) {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(b) < uint32(h) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+13)))
	x = w & 65531
	*(*uint16)(unsafe.Add(a, uint32(l1)+13)) = uint16(x)
	m.StepsLeft = c
	return d
c:
	l = *(*int32)(unsafe.Add(a, _consts[88]))
	if l != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = c - 1
	m.T0[u].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if j == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn12231(m, l0, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = b
	goto a
b:
	m.StepsLeft = c
	return 0
f:
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = c - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = 57636660
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = r - o
	s = 57636696
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = t - 1
	goto g
}
func Fn12951(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z int32
	_, _, _ = f, u, w
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	f = Fn12468(m, e+40, l1+104, 0)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(i) <= uint32(l1) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto e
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
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn12436(m, l0, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto d
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if o != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	if q != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn12231(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 57636660
	v = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = v - s
	w = 57636696
	x = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = x - 1
	goto h
}
func Fn12973(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, h, l, n, o, d, e, p, q, r, s, i, t, f, u int32
	var j, v, w, x, g int32
	_ = v
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k <= c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = o + c*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = 118
	e = c
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+83)))
	if q == 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if u <= f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	g = x + f*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967381
	goto c
d:
	h = 0
	m.StepsLeft = b - 1
	l = Fn12430(m, l0, 118, h, 1, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		e = l
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e < 0 {
		goto i
	}
	i = e
j:
	m.StepsLeft = b - 1
	Fn12420(m, l0, r+i*20, l1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = s - 1
	goto j
h:
	j = 1
	m.StepsLeft = b - 1
	v = Fn12430(m, l0, 85, j, j, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn13042(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, h, p, u, c, v, e, w, i, g, j, q, k, r, x, d int32
	var y, f, z, l, n, A, B, s, C, t int32
	if l0 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o <= 0 {
		goto f
	}
	h = l0 + 8
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(h)))
	c = u
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = v | -2147483648
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if uint32(e) <= 138 {
		goto l
	}
	switch e - 158 {
	case 0:
		i = c
		g = l1
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto c
	case 15:
		goto d
	default:
	}
	if e != 139 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = w
	g = l1
g:
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)))
	if q <= 0 {
		goto a
	}
	k = j + 8
	r = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(k)))
	d = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = y | -2147483648
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32(f) <= 138 {
		goto o
	}
	switch f - 158 {
	case 0:
		l = d
		n = g
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto b
	default:
	}
	if f != 139 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+20))
	l = z
	n = g
h:
	A = *(*int32)(unsafe.Add(b, uint32(l)+20))
	m.StepsLeft = a - 1
	Fn13042(m, A, n)
	b = m.M
	a = m.StepsLeft
i:
	s = r - 1
	if s != 0 {
		k = k + 16
		r = s
		goto m
	}
a:
	t = p - 1
	if t != 0 {
		h = h + 16
		p = t
		goto j
	}
f:
	m.StepsLeft = a
	return
d:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	c = C
	goto k
c:
	if l1 == 0 {
		goto a
	}
	switch e - 169 {
	case 0, 3:
		i = c
		g = 1
		goto g
	default:
		goto a
	}
l:
	if e == 36 {
		goto d
	}
	if e != 114 {
		goto c
	}
	goto d
b:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	d = B
	goto n
e:
	if g == 0 {
		goto i
	}
	switch f - 169 {
	case 0, 3:
		l = d
		n = 1
		goto h
	default:
		goto i
	}
o:
	if f == 36 {
		goto b
	}
	if f != 114 {
		goto e
	}
	goto b
	goto b
}
func Fn13208(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, n, i, o, d, g, p, e, q, r, s int32
	var j, t, h int64
	var u, v, c, k float64
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int64(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if int64(1)<<(uint(j)%64)&1125899907104772 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12408(m, f, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	i = n & 63
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[92]))))
	if 254 <= uint32((o-3)&255) {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	i = base.I32_wrap_i64(j & 63)
	goto d
a:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if g&8 != 0 {
		goto g
	}
	if g&36 != 0 {
		goto h
	}
	if g&18 == 0 {
		c = float64(0)
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn12243(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = v
b:
	k = float64(0)
	if base.F64_lt(c, k) != 0 {
		goto i
	}
	h = base.I64_extend_i32_u(base.F64_gt(c, k))
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if q&144 != 0 {
		goto k
	}
	s = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	goto f
g:
	u = *(*float64)(unsafe.Add(a, uint32(d)))
	c = u
	goto b
h:
	t = *(*int64)(unsafe.Add(a, uint32(d)))
	c = base.F64_convert_i64_s(t)
	goto b
i:
	h = -1
	goto j
k:
	m.StepsLeft = b - 1
	Fn12293(m, e, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn13273(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, l, n, o, p, q, r, s, e, t int32
	var u, v, w, d, x, y, z int32
	_ = u
	f = m.G0
	c = f - 128
	m.G0 = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j&16 != 0 {
		goto e
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 26
	m.StepsLeft = b - 1
	u = Fn12760(m, l1, e, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12761(m, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 74
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(x)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	z = y | 2048
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(z)
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn12366(m, l0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	if l != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn12364(m, l0, n, o, 0, 7811)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto b
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn12364(m, l0, q, r, 0, -1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, o, g, p, q, d, r, h, i, s, c, t, u, j int32
	var e, v, k, w, x, y, z, A, B int32
	f = l0 + -64
	l = *(*int32)(unsafe.Add(b, uint32(f)))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0-60)))
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0-56)))
	if o != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	m.StepsLeft = a - 1
	p = Fn4442(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
b:
	d = 57624728
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, _consts[1])) = r
	h = f
	i = l0 - 56
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn13378(m, d, i)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	if c == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn13378(m, d, c+12)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13378(m, d, c+32)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		h = c
		i = c + 52
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	j = l0 - 60
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if e != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	w = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(l2))) = (w - k) >> 4
	x = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(b, uint32(y)+24))
	if z != 0 {
		goto c
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn13378(m, d, e+8)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = e
	goto f
c:
	m.StepsLeft = a - 1
	A = Fn4440(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return A
}
func Fn13405(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, k, e, f, l, g, n, o, p, q, r, h, i, s, j int32
	var t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	d = Fn24568(m, c<<1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn24568(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	o = Fn13393(m, l0+112, l, g, 31, g, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s == h {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn13403(m, l0, -4, 8395762)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn24569(m, q)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn24569(m, r)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto g
}
func Fn13515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, d, p, c, q, r, j, s, t, k, u, v, w, e, f int32
	var x, l, y, g, z, A, B, h, C, D, n int32
	i = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn13475(m, p, i, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u == l1^1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = v + w
	f = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	g = Fn13483(m, c, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	m.StepsLeft = b - 1
	Fn13478(m, d+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	h = g
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	D = Fn13485(m, h, C)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, s, t, j)
	goto d
b:
	h = c
	goto g
f:
	l = 1
	e = e + l
	f = f - l
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	goto i
}
func Fn14029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, D, c, E, F, s, G, t, h, u, i, j, v, H, w int32
	var e, k, I, l, J, K, n, o, x, y, L, f, N, g, O, P int32
	var Q, z, p, R, q, A, S, B, T, U, V, W, C int32
	d = 0
	if l0 == d {
		c = d
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r == 0 {
		c = d
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(r)))
	c = D
c:
	if c == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(b, _consts[94]))
	s = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if s == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	G = Fn13602(m, s, F)
	b = m.M
	a = m.StepsLeft
	t = G
h:
	if t != 0 {
		goto i
	}
	k = d
j:
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = Fn14027(m, l0, c, I, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		goto k
	}
	C = -1
l:
	m.StepsLeft = a
	return C
f:
	m.StepsLeft = a - 1
	Fn13624(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
g:
	t = 0
	goto h
i:
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	u = 8675834
	if h == u {
		goto m
	}
	if h == 0 {
		goto n
	}
	i = h
	j = u
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if v != H {
		goto p
	}
	w = 1
	if v != 0 {
		i = i + w
		j = j + w
		goto o
	}
	e = 1
b:
	k = base.B2i32(e != 0)
	goto j
m:
	e = 1
	goto b
n:
	e = 0
	goto b
p:
	e = 0
	goto b
k:
	if k == 0 {
		q = c
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(b, uint32(K)+12))
	o = 0
	x = *(*int32)(unsafe.Add(b, uint32(n)+60))
	if x == o {
		f = o
		goto e
	}
	m.StepsLeft = a - 1
	y = Fn4630(m, x, base.I32_rotl(c, int32(29)))
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		f = o
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(y)))
	f = L
e:
	if f == 0 {
		goto q
	}
	z = f
r:
	p = z
s:
	if p != 0 {
		q = p
		goto d
	}
	m.StepsLeft = a - 1
	Fn5447(m, l)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = S + 1
	if B != 0 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn14722(m, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	V = Fn14289(m, U, l, q, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = V - 1
	goto l
q:
	N = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	g = Fn5469(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		p = 0
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = c
	m.StepsLeft = a - 1
	Fn13622(m, n, c)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn13620(m, n, c, g)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = g
	goto r
t:
	*(*int32)(unsafe.Add(b, uint32(A)+8)) = B
	goto u
}
func Fn14259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, c int32
	d = -1
	switch l0 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
b:
	c = l3
d:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -2
i:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	C = Fn14459(m, l3, l2, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	m.StepsLeft = a - 1
	H = Fn14289(m, E, l3, F, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	goto b
h:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	v = Fn14459(m, l3, l2, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = d
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	m.StepsLeft = a - 1
	y = Fn14289(m, x, l3, l1, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	goto b
g:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	o = Fn14459(m, l3, l2, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	s = Fn14289(m, q, l3, l1, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	g = Fn14459(m, l3, l2, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	k = Fn14289(m, i, l3, j, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	goto c
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return -1
}
func Fn14339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, o, d, p, j, k, h, c, e, q, l, r, s, t, u int32
	var f, v, n int32
	g = 0
	if l0 == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		d = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	d = o
a:
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = 0
	if base.B2i32(18 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&262150 == k) == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
e:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn13624(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return -1
	}
f:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn24556(m, h)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(c) {
		goto g
	}
	if c == 0 {
		goto h
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[29])))
	f = u
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v&64 != 0 {
		goto i
	}
	n = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto e
g:
	m.StepsLeft = b - 1
	e = Fn5037(m, c, 1, 24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if c != 0 {
		goto k
	}
l:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(r)
	f = e
	goto b
k:
	base.MemoryCopy(m, l, h, c)
	goto l
h:
	s = *(*int32)(unsafe.Add(a, _consts[95]))
	f = s
	goto b
i:
	n = 6
	goto j
}
func Fn14470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, p, x, f, q, r, s, t, y, z, u, v, A int32
	var B, l, g, n, d, C, D, E, F, h, G, o, H, w, e int32
	_ = y
	i = 0
	if l2 == i {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = j - 16
	k = 0
	if c == k {
		f = k
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		f = k
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	f = x
c:
	if f == 0 {
		goto f
	}
	q = j - 12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	m.StepsLeft = b - 1
	y = Fn6209(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	m.StepsLeft = b - 1
	A = Fn6210(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		l = t
		g = s
		n = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	l = t
	g = s
	n = v
d:
	d = j - 12
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn6237(m, c, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(E)+24)) = uint8(l)
	m.StepsLeft = b - 1
	Fn6235(m, c, l2, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 3
	if g == 0 {
		e = h
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		e = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	w = H + 1
	if w == 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	e = h
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.StepsLeft = b
	return
e:
	e = 2
	goto b
f:
	l = 1
	g = i
	n = i
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn14514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, e, g, f, h, r, d, s, i, t, u, v, j, k int32
	var w, x, y, z, A, l, B, n, C, o, D, E, F, G, H int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2-16)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 0
	if g == f {
		d = f
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		d = f
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	d = r
d:
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	i = l1 + 16
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+36))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5521(m, j, 8754368, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, _consts[94]))
	l = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if l == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	B = Fn13602(m, l, A)
	a = m.M
	b = m.StepsLeft
	n = B
h:
	if n == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	o = Fn5521(m, C, 8704121, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	E = Fn14412(m, o, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	x = Fn14412(m, k, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	goto f
g:
	n = 0
	goto h
}
func Fn14572(m *base.Module, l0 int32) {
	a := m.M
	var f, c, b, g, h, d, i int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	b = 10645352
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 96
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 3 <= uint32(h) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8388638
	} else {
	}
	d = 44
	base.MemoryFill(m, l0+d, int32(0), d)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l0 + 4192
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 12
	}
	m.G0 = c + 16
	return
}
func Fn14881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, e, w, x, f, g, n, y, h, z, o, p, q, A, i int32
	var r, B, C, s, D, d, E, F, j, G, H, k, t, I, J, u int32
	var K, L, N, O, l int32
	var P int64
	v = m.G0
	c = v - 48
	m.G0 = c
	if l2 != 0 {
		goto f
	}
g:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	if g == f {
		i = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == 1 {
		q = n
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn3244(m, g)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z - 1 {
	case 0:
		q = h
		goto c
	case 1:
		goto h
	default:
		i = f
	}
b:
	r = i
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4527(m, 8631622, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = c + 48
	m.StepsLeft = b
	return 0
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if D&4 == 0 {
		k = s
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn5019(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, d, F, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if G&64 != 0 {
		k = d
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	k = d
e:
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = 0
	m.StepsLeft = b - 1
	Fn3260(m, k, I, J, c+32, t, l0, u, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if N == 0 {
		l = t
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = O
	goto d
f:
	e = 0
	m.StepsLeft = b - 1
	w = Fn792(m, l2, e, 2, e, c+12, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto j
	}
	goto g
a:
	m.StepsLeft = b
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i = A + 16
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o != 0 {
		goto k
	}
	p = 8597803
l:
	r = p
	goto i
k:
	p = o + 16
	goto l
}
func Fn15238(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, t, l, d, n, u, v, g, o, w, h, x, p, i, y int32
	var q, e, r, z, A, j, s, B, k, C int32
	c = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if f == c {
		h = c
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if t == 0 {
		goto d
	}
	l = f
	d = c
	n = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(l+d)))
	m.StepsLeft = a - 1
	Fn14912(m, l1, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(g+d))) = 0
	o = n + 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(o) < uint32(w) {
		l = g
		d = d + 4
		n = o
		goto e
	}
	h = g
b:
	m.StepsLeft = a - 1
	Fn14912(m, l1, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = p
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == p {
		k = c
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if y == 0 {
		goto f
	}
	q = 0
	e = 4
	r = i
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(e+r)))
	m.StepsLeft = a - 1
	Fn14912(m, l1, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(j+e))) = 0
	s = q + 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(s) < uint32(B) {
		q = s
		e = e + 8
		r = j
		goto g
	}
	k = j
c:
	m.StepsLeft = a - 1
	Fn14912(m, l1, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	m.StepsLeft = a
	return
d:
	h = f
	goto b
a:
	m.StepsLeft = a
	return
f:
	k = i
	goto c
}
func Fn15443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, e, c, V, f, W, h, j, r, X, Y, s, p, n, Z, aa int32
	var E, t, ab, u, v, ac, F, G, ad, ae, af, w, H, I, ag, ah int32
	var ai, aj, J, K, ak, al, L, k, d, am, g, an, i, l, x, ao int32
	var ap, y, q, o, aq, ar, N, z, as, A, B, at, O, P, au, av int32
	var aw, C, Q, R, ax, ay, S, az, T, aA, aB, D, aC int32
	var aD int64
	U = m.G0
	e = U - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	c = e + 20
	V = m.G0
	f = V - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn15429(m, l0, W)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < uint32(j) {
		goto n
	}
o:
	m.G0 = f + 16
	ah = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ah == 3 {
		goto p
	}
q:
	m.G0 = e + 32
	m.StepsLeft = b
	return
n:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 123 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	m.StepsLeft = b - 1
	Y = Fn15431(m, f+12, j)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto c
	}
a:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = ae
s:
	if H != 0 {
		goto d
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = I
d:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	H = w
	goto s
c:
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = af
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 47 {
		goto u
	}
	F = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	m.StepsLeft = b - 1
	Fn15430(m, l0)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad == 0 {
		w = G
		goto e
	}
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	m.StepsLeft = b - 1
	Fn15429(m, l0, j)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(j) <= uint32(s) {
		v = s
		goto f
	}
	p = s
	n = 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z != 0 {
		v = p
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch aa - 91 {
	case 0:
		goto y
	default:
		t = n
	case 2:
		goto z
	}
g:
	m.StepsLeft = b - 1
	Fn15430(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn15429(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(u) < uint32(j) {
		p = u
		n = t
		goto x
	}
	v = u
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	goto a
r:
	if r == 91 {
		goto w
	}
	if r != 40 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	m.StepsLeft = b - 1
	X = Fn15432(m, f+12, j)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto a
	}
	goto c
y:
	t = n + 1
	goto g
z:
	if !(1 < n) {
		E = p + 1
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
		goto d
	}
	t = n - 1
	goto g
u:
	F = 4
	goto v
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = 1
	K = aj + J
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	L = al - J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	if uint32(L) <= uint32(K) {
		D = l1
		goto h
	}
	k = l1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = e + 8
	am = m.G0
	g = am - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn15429(m, l0, an)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(i) < uint32(l) {
		goto B
	}
C:
	m.G0 = g + 16
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ay == 0 {
		D = k
		goto h
	}
	S = 0
	if base.B2i32(l1 == S)|base.B2i32(uint32(l1+l2*12) <= uint32(k)) == S {
		goto D
	}
E:
	T = k + 12
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aA) < uint32(aB) {
		k = T
		goto A
	}
	D = T
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	aC = base.I32_div_s(D-l1, int32(12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aC
	goto q
B:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x != 123 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3
	m.StepsLeft = b - 1
	ap = Fn15431(m, g+12, l)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto i
	}
b:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = av
G:
	if Q != 0 {
		goto j
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = R
j:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	goto C
k:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	Q = C
	goto G
i:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = aw
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if at == 47 {
		goto I
	}
	O = 1
J:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	m.StepsLeft = b - 1
	Fn15430(m, l0)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if au == 0 {
		C = P
		goto k
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	m.StepsLeft = b - 1
	Fn15429(m, l0, l)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l) <= uint32(y) {
		B = y
		goto l
	}
	q = y
	o = 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq != 0 {
		B = q
		goto l
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch ar - 91 {
	case 0:
		goto M
	default:
		z = o
	case 2:
		goto N
	}
m:
	m.StepsLeft = b - 1
	Fn15430(m, l0)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn15429(m, l0, as)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(A) < uint32(l) {
		q = A
		o = z
		goto L
	}
	B = A
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	goto b
F:
	if x == 91 {
		goto K
	}
	if x != 40 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	m.StepsLeft = b - 1
	ao = Fn15432(m, g+12, l)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto b
	}
	goto i
M:
	z = o + 1
	goto m
N:
	if !(1 < o) {
		N = q + 1
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
		goto j
	}
	z = o - 1
	goto m
I:
	O = 4
	goto J
D:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = az
	aD = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aD
	goto E
}
func Fn15460(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, f, q, g, r, s, t, e, u, v, w, h, x int32
	var d, y, z, i, j, k, A, B, C, D, l, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	f = Fn15495(m, c, o, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = f
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e)+58)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(w) < uint32(u+v+1) {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	if y != 0 {
		goto f
	}
g:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	D = C + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(D)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if E != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	goto c
d:
	m.StepsLeft = b - 1
	h = Fn14916(m, e, 1, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if h != 0 {
		goto h
	}
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	j = z + i<<3
	k = 10
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s >> (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(j))) = t >> (uint(k) % 32)
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(B)
	goto g
}
func Fn15543(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, t, u, i, v, j, w, k, l, d, n, o int32
	var x, y, p, z, q, A, B, C int32
	var r, s int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	j = e
c:
	m.StepsLeft = b - 1
	Fn14912(m, l1, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto d
	}
	q = k
e:
	m.StepsLeft = b - 1
	Fn14912(m, l1, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn14912(m, l1, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return
b:
	c = e
	g = f
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = c + 8
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn14912(m, l1, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	i = g - 1
	if i != 0 {
		c = c + 16
		g = i
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = v
	goto c
a:
	m.StepsLeft = b
	return
d:
	d = k
	n = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d + 8
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn14912(m, l1, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = s
	p = n - 1
	if p != 0 {
		d = d + 16
		n = p
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = z
	goto e
}
func Fn15639(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, h, f, i, r, s, j, t, k, u, e, l, g, n, v int32
	var w, o, x, p, y, q int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+372))
	if d != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+380))
	if e != 0 {
		goto d
	}
e:
	q = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+376)) = q
	*(*int64)(unsafe.Add(b, uint32(l0)+364)) = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+360)) = uint16(q)
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+364))
	if h != 0 {
		goto f
	}
	k = d
g:
	m.StepsLeft = a - 1
	Fn14912(m, c, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+372)) = 0
	goto c
f:
	f = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = f + 16
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn14912(m, c, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	j = f + 20
	if uint32(j) < uint32(d+h*20) {
		f = j
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+372))
	k = t
	goto g
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+376))
	if l != 0 {
		goto i
	}
	p = e
j:
	m.StepsLeft = a - 1
	Fn14912(m, c, p)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+380)) = 0
	goto e
i:
	g = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = g + 8
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	Fn14912(m, c, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = 0
	o = g + 12
	if uint32(o) < uint32(e+l*12) {
		g = o
		goto k
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+380))
	p = x
	goto j
}
func Fn15673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, g, j, b, e, k, l, n, o, p, q, r, s, t, d, h int32
	var u, v, i int32
	f = -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+358)))
	if g != 0 {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u < 0 {
		goto e
	}
	i = 1
f:
	m.StepsLeft = c
	return i
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	b = j
	e = 0
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	if k != l1 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	if l == 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch n - 1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
a:
	h = e + 1
	if g != h {
		b = b + 20
		e = h
		goto g
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto a
h:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if r != 0 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if s == 0 {
		d = l3
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t != -1 {
		goto a
	}
	d = l3
	goto b
i:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if 1 < uint32(o) {
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if p == 1033 {
		d = l2
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == -1 {
		d = l2
		goto b
	}
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = base.B2i32(0 <= v)
	goto f
}
func Fn15830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var l, d, b, f, g, h, n, q, r, e, i, o, p, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(l3) < 2 {
		j = l
		k = -2
		goto a
	}
	d = 0
	b = l
	f = -1
	g = l3 - 2
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = l2 + d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b != 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	e = r | n<<8
e:
	if e != 65279 {
		goto f
	}
	i = b
g:
	o = f - 4
	if 2 <= uint32(g) {
		goto h
	}
b:
	j = i
	k = o - 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	m.StepsLeft = c
	return k
i:
	if e&63488 == 55296 {
		j = b
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	m.StepsLeft = c
	return d + 2
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	e = q<<8 | n
	goto e
f:
	if e != 65534 {
		goto i
	}
	i = b ^ 1
	goto g
h:
	p = 2
	if uint32(d) < 1073741821 {
		d = d + p
		b = i
		f = o
		g = g - p
		goto c
	}
	goto b
	goto b
}
func Fn15999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, d, h, a, e, f, i, g int32
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l2))))
	d = 255
	if base.B2i32(uint32((b-74)&d) < 52)|base.B2i32(uint32((b-33)&d) < 12)|base.B2i32(uint32((b-48)&d) <= 24) == 0 {
		goto c
	}
	if uint32(l3) < 2 {
		g = -2
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+1)))
	if 93 < uint32((h-33)&255) {
		goto d
	}
	a = b*94 + h
	if uint32(a) <= 4544 {
		goto e
	}
	if 6988 < uint32(a) {
		goto f
	}
	if 6894 < uint32(a) {
		goto g
	}
	e = 22407168
	f = -9090
b:
	i = int32(*(*uint16)(unsafe.Add(c, uint32(f+(e+a<<1)))))
	if i == 65533 {
		g = -1
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = i
	g = 2
a:
	return g
c:
	return -1
d:
	return -1
e:
	if !(4250 <= uint32(a)) {
		e = 22404928
		f = -6270
		goto b
	}
	return -1
f:
	e = 22411872
	f = -13978
	goto b
g:
	return -1
}
func Fn16180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, f, c, n, o, p, q, d, r, s, t, u, v, g int32
	var h, w, i, x, y, j, z, A int32
	_, _ = s, z
	k = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+804))
	if e != 0 {
		goto d
	}
e:
	if uint32(l1) <= uint32(k) {
		goto f
	}
g:
	m.StepsLeft = b - 1
	s = Fn16178(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16133(m, l0, 8475388)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn16117(m, l0, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	j = 0
	m.StepsLeft = b - 1
	z = Fn16178(m, l0, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
h:
	m.StepsLeft = b - 1
	Fn16171(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if w&32 != 0 {
		goto i
	}
	i = base.B2i32(g&2048 == 0)
j:
	if i == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	y = Fn2142(m, x, d, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = y
c:
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+808)) = l1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+800)) = uint8(f)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*uint8)(unsafe.Add(a, uint32(l0)+799)) = uint8(c)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*uint8)(unsafe.Add(a, uint32(l0)+812)) = uint8(n)
	o = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+798)) = uint8(o)
	p = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0)+797)) = uint8(p)
	q = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0)+796)) = uint8(q)
	if l1 == f {
		goto k
	}
	m.StepsLeft = b - 1
	d = Fn16122(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = d
	if d != 0 {
		goto h
	}
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
	goto b
i:
	i = base.B2i32(g&h != h)
	goto j
}
func Fn16362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, o, p, d, c, e, f, g, h, i, b, j, q, r, s int32
	var t, u, k int32
	if 2 <= uint32(l1-15) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = 31
	f = base.I32_div_u_s(int32(uint32(c)>>2)&e*255, e)
	if l2 != 0 {
		goto c
	}
	i = f << 16
d:
	b = 31
	j = 255
	q = base.I32_div_u_s(int32(uint32(d|c<<8)>>5)&b*j, b)
	r = base.I32_div_u_s(d&b*j, b)
	return i + q<<8 + r
a:
	return k
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = s | (t<<8 | u<<16)
	goto a
b:
	if l1 == 24 {
		goto e
	}
	if l1 != 32 {
		k = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	return l | ((n^-1)&254<<23 | o<<16 | p<<8)
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	g = 0
	if g <= base.I32_extend8_s(c) {
		goto f
	}
	h = g
g:
	i = f<<16 + h
	goto d
f:
	h = 2130706432
	goto g
}
func Fn16715(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	r := m.M
	var j, f, k, d, g, a, h, i, l, s, e, b, t, n, o, p int32
	var q int32
	j = 1
	f = int32(uint32(l0) >> (uint(j) % 32))
	k = int32(uint32(l1) >> (uint(j) % 32))
	if f == k {
		p = f
	} else {
		d = k
		g = f
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			a = g - d
			h = a >> 31
			i = h&a + d
			l = 0
			if a&255 == l {
				if a&65280 == 0 {
					if a&16711680 != 0 {
						e = 14
						b = int32(uint32(a) >> 16)
					} else {
						if d != g {
							e = 22
							b = int32(uint32(a) >> 24)
						} else {
							e = 30
							b = 0
						}
					}
				} else {
					e = 6
					b = int32(uint32(a) >> 8)
				}
				t = int32(*(*uint8)(unsafe.Add(r, uint32((l-b)&b)+uint32(_consts[96]))))
				n = t + e
			} else {
				s = int32(*(*uint8)(unsafe.Add(r, uint32(a&(0-a))+uint32(_consts[96]))))
				n = s - 2
			}
			o = int32(uint32(int32(uint32(a^h-h)>>1)) >> (uint(n) % 32))
			if i != o {
				d = i
				g = o
				continue
			}
			break
			break
		}
		p = i
	}
	q = 1
	m.StepsLeft = c
	return p<<(uint(q)%32) | q
}
func Fn16725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, d, e, f, o, p, E, g, q, h, r, F, i, s, t, j int32
	var k, u, v, w, x, y, z, A, l, B, G, n, C, D int32
	if l4 == 1 {
		goto a
	}
	c = l1
	d = l2
	e = l3
	f = 0
	o = l4 & -2
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 != 0 {
		goto c
	}
	g = 0
d:
	q = p - g
	*(*int32)(unsafe.Add(a, uint32(c))) = q - f
	h = 4
	r = *(*int32)(unsafe.Add(a, uint32(d+h)))
	F = *(*int32)(unsafe.Add(a, uint32(e+h)))
	if l0 != 0 {
		goto e
	}
	i = 0
f:
	s = r - i
	t = base.B2i32(uint32(p) < uint32(g)) | base.B2i32(uint32(q) < uint32(f))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = s - t
	j = base.B2i32(uint32(r) < uint32(i)) | base.B2i32(uint32(s) < uint32(t))
	k = 8
	u = c + k
	v = e + k
	w = d + k
	x = o - 2
	if x != 0 {
		c = u
		d = w
		e = v
		f = j
		o = x
		goto b
	}
	if l4&1 == 0 {
		D = j
		goto g
	}
	y = u
	z = w
	A = v
	l = j
h:
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if l0 != 0 {
		goto i
	}
	n = 0
j:
	C = B - n
	*(*int32)(unsafe.Add(a, uint32(y))) = C - l
	D = base.B2i32(uint32(C) < uint32(l)) | base.B2i32(uint32(B) < uint32(n))
g:
	m.StepsLeft = b
	return D
a:
	y = l1
	z = l2
	A = l3
	l = 0
	goto h
c:
	g = E
	goto d
e:
	i = F
	goto f
i:
	n = G
	goto j
}
func Fn16787(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn16774(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn16774(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	if O != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto j
	}
	w = e
	n = u
k:
	switch n {
	case 0:
		x = 8620815
		goto e
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn688(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn699(m, 2, 8599683, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn16763(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn16529(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn692(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto p
	}
	s = d
	k = q
q:
	switch k {
	case 0:
		t = 8620815
		goto f
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	J = Fn688(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8667609
	goto f
r:
	h = 8681756
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8667609
	goto e
l:
	i = 8681756
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn16788(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn16774(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn16774(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	if O != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto j
	}
	w = e
	n = u
k:
	switch n {
	case 0:
		x = 8620815
		goto e
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn688(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn699(m, 2, 8599683, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn16763(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn16530(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn692(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto p
	}
	s = d
	k = q
q:
	switch k {
	case 0:
		t = 8620815
		goto f
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	J = Fn688(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8667609
	goto f
r:
	h = 8681756
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8667609
	goto e
l:
	i = 8681756
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn16789(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn16774(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn16774(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	if O != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto j
	}
	w = e
	n = u
k:
	switch n {
	case 0:
		x = 8620815
		goto e
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn688(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn699(m, 2, 8599683, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn16763(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn16594(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn692(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto p
	}
	s = d
	k = q
q:
	switch k {
	case 0:
		t = 8620815
		goto f
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	J = Fn688(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8667609
	goto f
r:
	h = 8681756
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8667609
	goto e
l:
	i = 8681756
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn16790(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn16774(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn16774(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	if O != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto j
	}
	w = e
	n = u
k:
	switch n {
	case 0:
		x = 8620815
		goto e
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn688(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn699(m, 2, 8599683, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn16763(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn16719(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn692(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto p
	}
	s = d
	k = q
q:
	switch k {
	case 0:
		t = 8620815
		goto f
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	J = Fn688(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8667609
	goto f
r:
	h = 8681756
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8667609
	goto e
l:
	i = 8681756
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn16792(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn16774(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn16774(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	if O != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto j
	}
	w = e
	n = u
k:
	switch n {
	case 0:
		x = 8620815
		goto e
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn688(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn699(m, 2, 8599683, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn16763(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn16626(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn692(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto p
	}
	s = d
	k = q
q:
	switch k {
	case 0:
		t = 8620815
		goto f
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	J = Fn688(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8667609
	goto f
r:
	h = 8681756
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8667609
	goto e
l:
	i = 8681756
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn16793(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn16774(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn16774(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	if O != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto j
	}
	w = e
	n = u
k:
	switch n {
	case 0:
		x = 8620815
		goto e
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn688(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn699(m, 2, 8599683, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn16763(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn16627(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn692(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto p
	}
	s = d
	k = q
q:
	switch k {
	case 0:
		t = 8620815
		goto f
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	J = Fn688(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8667609
	goto f
r:
	h = 8681756
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8667609
	goto e
l:
	i = 8681756
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn16794(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, c, A, p, B, j, d, C, D, E, q, r, F, s, k int32
	var G, H, I, J, t, h, K, l, e, L, N, O, u, v, P, w int32
	var n, Q, R, S, T, x, i, U, f, g, y, V, W, X, Y, Z int32
	var aa int32
	o = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto g
	}
	j = 1
	d = l0 + 48
	m.StepsLeft = b - 1
	C = Fn16774(m, d, c+28, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	l = 2
	e = l0 - -64
	m.StepsLeft = b - 1
	L = Fn16774(m, e, c+24, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	if O != 0 {
		f = e
		g = l
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u == 10 {
		goto j
	}
	w = e
	n = u
k:
	switch n {
	case 0:
		x = 8620815
		goto e
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 8:
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn688(m, n)
	a = m.M
	b = m.StepsLeft
	i = T
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn699(m, 2, 8599683, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = e
	g = l
b:
	y = 0
	m.StepsLeft = b - 1
	Fn693(m, 1, g, y, y, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn16763(m, l1, c+20)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn16625(m, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
g:
	p = 2
	m.StepsLeft = b - 1
	Fn692(m, p, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E != 0 {
		f = d
		g = j
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto p
	}
	s = d
	k = q
q:
	switch k {
	case 0:
		t = 8620815
		goto f
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	J = Fn688(m, k)
	a = m.M
	b = m.StepsLeft
	h = J
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	m.StepsLeft = b - 1
	Fn699(m, 1, 8599683, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = d
	g = j
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	k = F
	goto q
f:
	h = t
	goto d
s:
	t = 8667609
	goto f
r:
	h = 8681756
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = I + 16
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = P
	goto k
e:
	i = x
	goto c
m:
	x = 8667609
	goto e
l:
	i = 8681756
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = S + 16
	goto c
}
func Fn16859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aB, aC, c, d, f, g, u, h, l, T, i, n, v, aD, w, x int32
	var U, V, y, W, X, Y, z, o, Z, aa, A, p, ab, ac, ad, B int32
	var C, D, E, ae, af, ag, aE, ah, e, ai, j, q, F, aF, G, H int32
	var aj, ak, I, al, am, an, J, r, ao, ap, K, s, aq, ar, as, L int32
	var N, O, P, at, au, av, aG, Q, R, k, S, aw, t, aH, ax, ay int32
	var az, aA int32
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if aB != 0 {
		aA = 1
	} else {
		aC = *(*int32)(unsafe.Add(b, uint32(l0)+200))
		c = int32(uint32(aC) >> 3)
		d = l1
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(f) {
				aA = 0
				break
			}
			g = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			u = l2 - f
			if g|base.B2i32(uint32(u) < uint32(c)) == 0 {
				h = d
				l = 0 - f
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(c) <= uint32(l2+l) {
						T = int32(uint32(c) >> 3)
						i = l0
						n = h
						v = T - 1
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if 0 <= v {
								aD = *(*int32)(unsafe.Add(b, uint32(i)))
								w = *(*int32)(unsafe.Add(b, uint32(n)))
								x = 1
								U = 572662306
								V = 3
								y = (int32(uint32(w)>>(uint(x)%32))^w)&U*V ^ w
								W = 2
								X = 202116108
								Y = 5
								z = (int32(uint32(y)>>(uint(W)%32))^y)&X*Y ^ y
								o = 4
								Z = 15728880
								aa = 17
								A = (int32(uint32(z)>>(uint(o)%32))^z)&Z*aa ^ z
								p = 8
								ab = 65280
								ac = 257
								ad = (int32(uint32(A)>>(uint(p)%32))^A)&ab*ac ^ A
								B = *(*int32)(unsafe.Add(b, uint32(n+o)))
								C = (int32(uint32(B)>>(uint(x)%32))^B)&U*V ^ B
								D = (int32(uint32(C)>>(uint(W)%32))^C)&X*Y ^ C
								E = (int32(uint32(D)>>(uint(o)%32))^D)&Z*aa ^ D
								ae = (int32(uint32(E)>>(uint(p)%32))^E)&ab*ac ^ E
								af = 16
								*(*int32)(unsafe.Add(b, uint32(i))) = aD ^ (ad&65535 | ae<<(uint(af)%32))
								ag = i + o
								aE = *(*int32)(unsafe.Add(b, uint32(ag)))
								*(*int32)(unsafe.Add(b, uint32(ag))) = aE ^ (ae&-65536 | int32(uint32(ad)>>(uint(af)%32)))
								i = i + p
								n = n + p
								v = v - x
								continue
							}
							break
							break
						}
						m.StepsLeft = a - 1
						Fn16854(m, l0, T, h+c&-8, 0, c&7)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn16858(m, l0)
						b = m.M
						a = m.StepsLeft
						h = h + c
						l = l - c
						continue
					}
					break
					break
				}
				d = h
				f = 0 - l
				continue
			}
			ah = c - g
			if uint32(u) < uint32(ah) {
				e = u
			} else {
				e = ah
			}
			if g == 0 {
				ai = int32(uint32(e) >> 3)
				j = l0
				q = d
				F = ai - 1
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if 0 <= F {
						aF = *(*int32)(unsafe.Add(b, uint32(j)))
						G = *(*int32)(unsafe.Add(b, uint32(q)))
						H = 1
						aj = 572662306
						ak = 3
						I = (int32(uint32(G)>>(uint(H)%32))^G)&aj*ak ^ G
						al = 2
						am = 202116108
						an = 5
						J = (int32(uint32(I)>>(uint(al)%32))^I)&am*an ^ I
						r = 4
						ao = 15728880
						ap = 17
						K = (int32(uint32(J)>>(uint(r)%32))^J)&ao*ap ^ J
						s = 8
						aq = 65280
						ar = 257
						as = (int32(uint32(K)>>(uint(s)%32))^K)&aq*ar ^ K
						L = *(*int32)(unsafe.Add(b, uint32(q+r)))
						N = (int32(uint32(L)>>(uint(H)%32))^L)&aj*ak ^ L
						O = (int32(uint32(N)>>(uint(al)%32))^N)&am*an ^ N
						P = (int32(uint32(O)>>(uint(r)%32))^O)&ao*ap ^ O
						at = (int32(uint32(P)>>(uint(s)%32))^P)&aq*ar ^ P
						au = 16
						*(*int32)(unsafe.Add(b, uint32(j))) = aF ^ (as&65535 | at<<(uint(au)%32))
						av = j + r
						aG = *(*int32)(unsafe.Add(b, uint32(av)))
						*(*int32)(unsafe.Add(b, uint32(av))) = aG ^ (at&-65536 | int32(uint32(as)>>(uint(au)%32)))
						j = j + s
						q = q + s
						F = F - H
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn16854(m, l0, ai, d+e&-8, 0, e&7)
				b = m.M
				a = m.StepsLeft
			} else {
				Q = d
				R = int32(uint32(g) >> 3)
				k = e
				S = g & 7
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if k == 0 {
						break
					}
					aw = 8 - S
					if uint32(aw) < uint32(k) {
						t = aw
					} else {
						t = k
					}
					m.StepsLeft = a - 1
					Fn16854(m, l0, R, Q, S, t)
					b = m.M
					a = m.StepsLeft
					Q = Q + t
					R = R + 1
					k = k - t
					S = 0
					continue
					break
				}
			}
			aH = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			ax = aH + e
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = ax
			ay = d + e
			az = f + e
			if c != ax {
				d = ay
				f = az
				continue
			}
			m.StepsLeft = a - 1
			Fn16858(m, l0)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
			d = ay
			f = az
			continue
			break
		}
	}
	m.StepsLeft = a
	return aA
}
func Fn17043(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, i, c, n, j, d, e, f, g, o, p, q, r, k, h, s int32
	var t, u, v, w int32
	l = m.G0
	i = 2096
	c = l - i
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, _consts[97]))
	j = *(*int32)(unsafe.Add(b, _consts[98]))
	d = c + 48
	e = n * 24
	f = j
	g = j + 20
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(s)
	m.StepsLeft = a - 1
	Fn1417(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8782902
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8430890
	m.StepsLeft = a - 1
	Fn1420(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8505481
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 48
	m.StepsLeft = a - 1
	Fn1420(m, 2, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1419(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 2096
	m.StepsLeft = a
	return
c:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if o != 0 {
		goto d
	}
	k = d
e:
	h = 24
	d = k
	e = e - h
	f = f + h
	g = g + h
	goto b
d:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = p + 16
	m.StepsLeft = a - 1
	q = Fn903(m, d, c+i-d, 9028814, c+32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = q + d
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn17186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, c, g, G, H, k, I, h, l, i, j, n, J, o, p int32
	var q, r, s, t, u, d, e, v, K, w, L, x, N, y, O, f int32
	var P, Q, R, S, z, A, T, U, V, B, C, D, W, X, Y int32
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23198628
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return l0
d:
	if l2 < 0 {
		goto f
	}
	c = l2
g:
	g = 0
	m.StepsLeft = b - 1
	G = Fn17183(m, l0, c, c, g, g, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if G != 0 {
		goto h
	}
	if k&4 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = V - 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C - D
	if C != D {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn17082(m, W-4)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto e
f:
	m.StepsLeft = b - 1
	F = Fn24556(m, l1)
	a = m.M
	b = m.StepsLeft
	c = F
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto i
	}
	h = I
j:
	if c <= 0 {
		goto c
	}
	l = c & 7
	if l == 0 {
		goto k
	}
	i = l1
	j = h
	n = l
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(J)
	o = j + 2
	p = 1
	q = i + p
	r = n - p
	if r != 0 {
		i = q
		j = o
		n = r
		goto l
	}
	s = q
	t = o
	u = c & -8
m:
	if uint32(c) < 8 {
		goto c
	}
	d = s
	e = t
	v = u + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(K)
	w = 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*uint16)(unsafe.Add(a, uint32(e+w))) = uint16(L)
	x = 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+w))))
	*(*uint16)(unsafe.Add(a, uint32(e+x))) = uint16(N)
	y = 6
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*uint16)(unsafe.Add(a, uint32(e+y))) = uint16(O)
	f = 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
	*(*uint16)(unsafe.Add(a, uint32(e+f))) = uint16(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(S)
	z = v - f
	if f < z {
		d = d + f
		e = e + 16
		v = z
		goto n
	}
c:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c <= 1023 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	U = A | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(U)
	m.StepsLeft = b
	return l0
i:
	h = l0 + 6
	goto j
k:
	s = l1
	t = h
	u = c
	goto m
o:
	T = A&31 | c<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(T)
	m.StepsLeft = b
	return l0
}
func Fn17219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, D, k, f, l, c, d, E, n, o, g, p, q, r, s, t int32
	var F, u, v, G, w, e, x, y, h, i, z, A, B, C, H, I int32
	_ = H
	j = 0
	if j <= l1 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
		if k < 0 {
			f = D
		} else {
			f = k >> 5
		}
		if l1 < f {
			l = l1
		} else {
			l = f
		}
		c = l
	} else {
		c = j
	}
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l2 < 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		q = d >> 5
		r = E
		s = 0
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		o = d >> 5
		if d < 0 {
			g = n
		} else {
			g = o
		}
		if l2 < g {
			p = l2
		} else {
			p = g
		}
		q = o
		r = n
		s = p
	}
	t = 0
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if u < t {
		v = F
	} else {
		v = u >> 5
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d&2 != 0 {
		w = l0 + 6
	} else {
		w = G
	}
	if d < 0 {
		e = r
	} else {
		e = q
	}
	if c < e {
		x = c
	} else {
		x = e
	}
	y = 0
	if y <= c {
		h = x
	} else {
		h = y
	}
	i = s - c
	z = e - h
	if i < z {
		A = i
	} else {
		A = z
	}
	B = 0
	if B <= i {
		C = A
	} else {
		C = B
	}
	m.StepsLeft = b - 1
	H = Fn17191(m, l3, t, v, w, h, C)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn17275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, p, d, h, i, b, j, q, r, e, k, l, s, t, u, v int32
	var n, w, x, o, y, f int32
	g = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	if base.B2i32(l1 <= l4)&base.B2i32(g < l1) == g {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = d + 12
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if i < q {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = r + (e ^ -1)
	if l1 <= k {
		goto d
	}
	l = 1
	m.StepsLeft = c - 1
	s = Fn17144(m, b, l1+e+l, l2+e+l, j)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	if s == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l5))) = u + (v ^ -1)
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o = w + x
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y <= 0 {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	f = l3
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return f
c:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	f = h
	goto b
a:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	o = n
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	goto f
e:
	m.StepsLeft = c
	return 0
}
func Fn17513(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, p, e, f, q, j, g, k, l, r, s, t, u, v, c int32
	var w, x, n, y, o, z, h int32
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == p {
		goto d
	}
e:
	m.StepsLeft = b - 1
	c = Fn17080(m, 56)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+o<<2))) = c
	h = c
b:
	m.StepsLeft = b
	return h
d:
	if d == 8 {
		goto h
	}
	e = d << 1
i:
	if e <= 0 {
		h = i
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn17080(m, e<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto b
	}
	if d <= 0 {
		goto c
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
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, r, l)
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if s != 0 {
		goto n
	}
o:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto e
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
	Fn17082(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto o
f:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 9
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(n)
	goto g
}
func Fn17644(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, h, i, j, d, g, k, l, n int32
	_ = l
	e = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	f = l0 + 4
	if base.B2i32(c == e)|base.B2i32(c == f) == e {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	g = 0
	if base.B2i32(d == g)|base.B2i32(d == l0+192) == g {
		goto e
	}
b:
	m.StepsLeft = a - 1
	l = Fn17666(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
c:
	m.StepsLeft = a - 1
	h = Fn17666(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, h)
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
	m.StepsLeft = a - 1
	Fn17082(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17666(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, j, c, k, l, n, g, o, d, p, q, r, h, s, t int32
	var u, i, v int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	f = l0 + 52
	if e != f {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != g {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if d != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if h != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i != 0 {
		goto l
	}
m:
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a - 1
	Fn17082(m, e)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	l = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn17082(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
h:
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	s = Fn17644(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = a - 1
	Fn17082(m, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+36)) = 0
	goto m
}
func Fn17697(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, n, f, g, h, d, i, o, p, q, r, j, s, k, t int32
	var u, l, v int32
	e = 1114113
	if e <= l1 {
		goto e
	}
	c = l1
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n < c {
		goto g
	}
h:
	m.StepsLeft = b
	return 1
e:
	c = e
	goto f
g:
	if l1 <= 24 {
		d = c + 25
		goto b
	}
	if uint32(l1) <= 2500 {
		d = c * 5
		goto b
	}
	f = 1114113
	g = c << 1
	if uint32(f) <= uint32(g) {
		goto i
	}
	h = g
j:
	d = h
b:
	m.StepsLeft = b - 1
	i = Fn17080(m, d<<2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != l0+52 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	goto h
i:
	h = f
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if p|q != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j != 0 {
		goto m
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn17335(m, k)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(u)
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn17082(m, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto n
l:
	m.StepsLeft = b - 1
	Fn17082(m, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17710(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, g, c, n, d, e, h, o, p, i, q, r, f, s int32
	var t, u, v int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j|k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if l&1 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = l0 + 52
	if g != c {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= 25 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p <= e+7 {
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn17081(m, d, e<<2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
a:
	m.StepsLeft = b
	return l0
d:
	m.StepsLeft = b - 1
	Fn17082(m, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
		goto e
	}
c:
	m.StepsLeft = b
	return 0
f:
	h = e << 2
	if h != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn17082(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	goto b
g:
	base.MemoryCopy(m, c, d, h)
	goto h
}
func Fn17958(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, h, B, o, d, p, C, i, j, D, e, k, q, r, s int32
	var t, u, v, f, w, x, l, E, F, G, y, H, I, J, K, g int32
	var z, A, L int32
	_, _ = E, H
	n = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+204)))
	if n&1 == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
b:
	c = l0 + 200
	h = 0
	B = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	o = base.I32_extend16_s(n)
	if o < h {
		goto d
	}
	d = o >> 5
e:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	if p&1 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+16))
	i = base.I32_extend16_s(p)
	if i&2 != 0 {
		goto g
	}
	j = C
h:
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if i < 0 {
		goto i
	}
	e = i >> 5
j:
	if h < e {
		goto k
	}
	k = e
l:
	q = e - k
	if d < q {
		goto m
	}
	r = q
n:
	s = 0
	if s <= d {
		goto o
	}
	t = s
p:
	m.StepsLeft = a - 1
	u = Fn17124(m, j+k<<1, 95, t)
	b = m.M
	a = m.StepsLeft
	if u != 0 {
		goto q
	}
	v = -1
r:
	f = v
s:
	if f != -1 {
		goto t
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+140)))
	if G&1 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	g = int32(*(*int16)(unsafe.Add(b, uint32(l0)+204)))
	if g < 0 {
		goto v
	}
	z = g >> 5
w:
	if 0 < z {
		goto x
	}
	m.StepsLeft = a - 1
	Fn17177(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
d:
	d = B
	goto e
f:
	f = -1
	goto s
g:
	j = l0 + 206
	goto h
i:
	e = D
	goto j
k:
	k = h
	goto l
m:
	r = d
	goto n
o:
	t = r
	goto p
q:
	v = (u - j) >> 1
	goto r
t:
	if f <= 0 {
		goto y
	}
	l = 0
	m.StepsLeft = a - 1
	E = Fn17191(m, c, f, 2147483647, l, l, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
y:
	w = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+204)))
	if w&1 != 0 {
		goto z
	}
	x = w & 30
A:
	*(*uint16)(unsafe.Add(b, uint32(l0)+204)) = uint16(x)
	m.StepsLeft = a
	return 1
z:
	x = 2
	goto A
a:
	m.StepsLeft = a
	return 0
u:
	y = l0 + 136
	m.StepsLeft = a - 1
	H = Fn17200(m, c, y)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17177(m, y)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
v:
	z = K
	goto w
x:
	if g&1 != 0 {
		goto B
	}
	A = g & 30
C:
	*(*uint16)(unsafe.Add(b, uint32(l0)+204)) = uint16(A)
	m.StepsLeft = a
	return 1
B:
	A = 2
	goto C
}
func Fn18118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, h, i, s, c, t, u, j, v, e, k, l, n, o, p int32
	var q, d int32
	var f int64
	g = -1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < r {
		d = g
		goto a
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 2 <= h {
		goto b
	}
	if 2 <= uint32(h) {
		goto c
	}
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(s)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(c)+360))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t == u {
		goto e
	}
f:
	m.StepsLeft = b - 1
	f = Fn18144(m, c, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	if f == 4311744768 {
		d = g
		goto a
	}
	e = base.I32_wrap_i64(f)
	k = 16
	l = 65280
	n = base.I32_wrap_i64(int64(uint64(f) >> 32))
	o = int32(uint32(e) >> 8)
	p = int32(uint32(e)>>(uint(k)%32))&l | n&-65536 | o&255
	q = e&63 | (o&l | n<<(uint(k)%32))
	if q == 0 {
		d = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q | 192
	d = p
a:
	m.StepsLeft = b
	return d
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	m.StepsLeft = b
	return -1
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn18192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, i, j, g, e, o, k, h, l, p, q, r, s, f int32
	c = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	if l1 < c {
		goto c
	}
	i = 0
	m.StepsLeft = b - 1
	Fn17169(m, i, i, d+12, l0, l1, -1, l2)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(j != 15)&base.B2i32(j != -124) != 0 {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn5037(m, 2, g, 24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g << (uint(k) % 32)
	h = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	l = e + 16
	m.StepsLeft = b - 1
	Fn17169(m, l, g&2147483647+k, h, l0, l1, -1, l2)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l+r<<1))) = uint16(s)
	f = e
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	f = c
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4986(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = c
	goto a
}
func Fn18218(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, e, h, i, j, b, k, f int32
	c = -26
	d = 37
	if base.B2i32(uint32(l0-97) < uint32(c))&base.B2i32(uint32(l0-65) <= uint32(d))|base.B2i32(uint32(l0-65345) < uint32(c))&base.B2i32(uint32(l0-65313) <= uint32(d)) != 0 {
		f = 1
	} else {
		if uint32(l0) <= 55295 {
			g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[99]))))
			b = l0&31 + g<<2
		} else {
			if uint32(l0) <= 65535 {
				if uint32(l0) < 56320 {
					e = 640
				} else {
					e = 0
				}
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[99]))))
				b = l0&31 + h<<2
			} else {
				if 1114111 < uint32(l0) {
					b = 4876
				} else {
					i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[100]))))
					j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+i<<1)+uint32(_consts[99]))))
					b = l0&31 + j<<2
				}
			}
		}
		k = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[99]))))
		f = base.B2i32(k&31 == 9)
	}
	return f
}
func Fn18220(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, h, i, b, j, c int32
	d = 1
	if uint32(l0) <= 55295 {
		f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[99]))))
		b = l0&31 + f<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				e = 640
			} else {
				e = 0
			}
			g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[99]))))
			b = l0&31 + g<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4876
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[100]))))
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[99]))))
				b = l0&31 + i<<2
			}
		}
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[99]))))
	if d<<(uint(j)%32)&28672 != 0 {
		c = d
	} else {
		if 159 < l0 {
			c = 0
		} else {
			c = base.B2i32(l0&-4 == 28) | base.B2i32(l0 == 133) | base.B2i32(uint32(l0-9) < 5)
		}
	}
	return c
}
func Fn18229(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, h, b, i, j, d, k, l int32
	if l1 != 0 {
		if uint32(l0) <= 55295 {
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[101]))))
			b = l0&31 + e<<2
		} else {
			if uint32(l0) <= 65535 {
				if uint32(l0) < 56320 {
					c = 640
				} else {
					c = 0
				}
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[101]))))
				b = l0&31 + f<<2
			} else {
				if 1114111 < uint32(l0) {
					b = 5364
				} else {
					g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[102]))))
					h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[101]))))
					b = l0&31 + h<<2
				}
			}
		}
		i = 0
		*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(i)
		j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[101]))))
		d = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[103])))
		k = int32(uint32(d) >> 26)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
		l = int32(uint32(d)>>24) & 3
		*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(l)
	} else {
	}
	return
}
func Fn18418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, e, b, g, n, h, o, i, p, f, q, j, r, k, d int32
	c = l1 + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if e < 0 {
		goto c
	}
	b = e >> 5
d:
	if base.B2i32(b <= c)|base.B2i32(uint32(b) <= uint32(l1)) == 0 {
		goto e
	}
f:
	if base.B2i32(b < l1+5)|base.B2i32(uint32(b) <= uint32(l1)) != 0 {
		goto b
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto g
	}
	f = p
h:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f+l1<<1))))
	switch q - 91 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		d = i
	}
a:
	return d
c:
	b = l
	goto d
e:
	g = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto k
	}
	h = n
l:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<(uint(g)%32)+h))))
	if o == 91 {
		d = g
		goto a
	}
	goto f
k:
	h = l0 + 6
	goto l
j:
	if uint32(b) <= uint32(c) {
		d = i
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1))))
	d = base.B2i32(k&65503 == 80) | base.B2i32(k == 78)
	goto a
b:
	return 0
i:
	if uint32(b) <= uint32(c) {
		goto b
	}
	j = 1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<(uint(j)%32)))))
	if r == 58 {
		d = j
		goto a
	}
	goto b
g:
	f = l0 + 6
	goto h
}
func Fn18499(m *base.Module, l0 int32) int32 {
	var b, a int32
	if 128 <= l0 {
		goto c
	}
	if 33 <= uint32(l0) {
		a = 0
		goto a
	}
	a = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(l0)) % 64)))
a:
	return a & 1
c:
	b = 1
	if l0 <= 8191 {
		goto d
	}
	switch l0 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		a = b
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto b
	default:
	}
	if base.B2i32(l0 == 12288)|base.B2i32(l0 == 65279) != 0 {
		a = b
		goto a
	}
b:
	a = 0
	goto a
d:
	if base.B2i32(l0 == 160)|base.B2i32(l0 == 5760) != 0 {
		a = b
		goto a
	}
	if l0 != 6158 {
		goto b
	}
	a = b
	goto a
}
func Fn18512(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, q, r, s, t, d, h, i, j, u, k, e, v, w, x int32
	var l, n, o, y int32
	var f, z, p int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= g {
		goto b
	}
	h = g + c - 1
	if h < l1 {
		goto a
	}
	i = 1
	j = h - l1 + i
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == i {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	p = -1
	n = c - j
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = z & (p<<(uint(base.I64_extend_i32_u(n<<2))%64) ^ p)
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	m.StepsLeft = b - 1
	Fn18513(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 1 {
		goto f
	}
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn17082(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(t)
		goto g
	}
e:
	m.StepsLeft = b
	return
c:
	k = c
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = k - 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = x - j
	if l < e {
		k = e
		goto h
	}
	o = l
	goto d
}
func Fn18584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, o, d, f, p, j, g, k, l, q, r, s, t, u, e int32
	var v, w, n, x, h int32
	var y int64
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == o {
		goto d
	}
e:
	m.StepsLeft = b - 1
	e = Fn17080(m, 12)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(x+n<<2))) = e
	h = e
b:
	m.StepsLeft = b
	return h
d:
	if c == 8 {
		goto h
	}
	d = c << 1
i:
	if d <= 0 {
		h = i
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn17080(m, d<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		h = i
		goto b
	}
	if c <= 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < j {
		goto j
	}
	g = j
k:
	if g < d {
		goto l
	}
	k = d
m:
	l = k << 2
	if l == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, q, l)
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r != 0 {
		goto n
	}
o:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto e
h:
	d = 32
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	g = c
	goto k
l:
	k = g
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn17082(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	goto g
}
func Fn18596(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, l, D, E, F, G, H, n, o, p, q, I, d, r, s, t int32
	var u, v, w, J, e, x, y, f, z, A, g, h, i, c, B, j int32
	var k int32
	if l0 == l1 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 4
	D = *(*int32)(unsafe.Add(a, uint32(C-l)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F-l)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if E != H {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto f
	}
	o = -1
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if p < 0 {
		d = o
		goto a
	}
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if q < 0 {
		d = o
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[104])))
	d = I + q
a:
	r = d<<2 + 55391216
g:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t != 0 {
		goto h
	}
	u = -1
	v = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if v < 0 {
		e = u
		goto b
	}
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if w < 0 {
		e = u
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[104])))
	e = J + w
b:
	x = e<<2 + 55391216
i:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(f == 0)|base.B2i32(f != z) != 0 {
		j = f
		k = z
		goto c
	}
	A = 1
	g = s + A
	h = y + A
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c == 0 {
		j = c
		k = i
		goto c
	}
	B = 1
	if c == i {
		g = g + B
		h = h + B
		goto j
	}
	j = c
	k = i
c:
	m.StepsLeft = b
	return base.B2i32(j-k == 0)
d:
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b
	return 0
f:
	r = n + 52
	goto g
h:
	x = t + 52
	goto i
}
func Fn18646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, v, j, w, k, l, n, x, o, p, y, q, z, r, e, f int32
	var s, g, h, A, B, C, D, c, t, u, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if d != v {
		goto a
	}
	if d <= 0 {
		i = 1
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 0 {
		goto c
	}
	l = l1 + 4
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o != 0 {
		goto e
	}
	p = l0 + 4
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if k != 0 {
		goto g
	}
	q = l1 + 84
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if o != 0 {
		goto i
	}
	r = l0 + 84
j:
	e = r + n
	f = q + j
	s = d
	g = j<<1 + l
	h = n<<1 + p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if A != B {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C != D {
		goto a
	}
	c = 1
	t = 2
	u = s - c
	if u != 0 {
		e = e + c
		f = f + c
		s = u
		g = g + t
		h = h + t
		goto k
	}
	i = c
b:
	m.StepsLeft = b
	return i
a:
	i = 0
	goto b
c:
	l = w
	goto d
e:
	p = x
	goto f
g:
	q = y
	goto h
i:
	r = z
	goto j
}
func Fn18753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, f, l, i, n, d, o, p, q, r, s, c, t, u, j int32
	var v, w, x, y, z, g, A, B, C, h int32
	_ = q
	e = 0
	k = m.G0
	f = k - 208
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	i = Fn17529(m, f+4, l, e, e, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn18754(m, i, 0, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
c:
	m.StepsLeft = b - 1
	q = Fn17525(m, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn17080(m, 20)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 55395048
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= j {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	g = 0
	if d == g {
		h = g
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = g
d:
	m.G0 = f + 208
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + 1
	h = c
	goto d
}
func Fn18895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, o, p, q, e, r, f, s, t, g, u, h, v int32
	var i, j, w, c, x int32
	var y int64
	_ = n
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k <= 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	i = l0 + 4
	j = 9076941
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	m.StepsLeft = b - 1
	w = Fn24556(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	c = 55398004
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[105]))
	if l == 2 {
		goto a
	}
	n = 57647584
	d = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if o == d {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	if q == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, _consts[105]))
	if r != 1 {
		f = d
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto f
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = y
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	c = v
	goto g
a:
	g = *(*int32)(unsafe.Add(a, _consts[106]))
	if g <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto c
k:
	if f == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18889(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[106])) = t
	*(*int32)(unsafe.Add(a, _consts[105])) = 2
	goto d
h:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(p)
	goto i
b:
	goto k
j:
	e = 1
	*(*int32)(unsafe.Add(a, _consts[105])) = e
	f = e
	goto b
l:
	m.StepsLeft = b
	return
}
func Fn18928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, c, r, g, h, s, t, u, v, i, j, d, e, w int32
	var k, x, f, y, z, A, l, n int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a - 1
	Fn17276(m, o, p, 4, 11544, l2, 0, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if c <= 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 0 < r {
		goto a
	}
	g = 4
	h = l0 + g
	s = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	m.StepsLeft = a - 1
	u = Fn18930(m, h, l1, t+g, l2, l3)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	i = 0
	j = *(*int32)(unsafe.Add(b, uint32(l3)))
	if base.B2i32(u == i)&base.B2i32(j <= i) != 0 {
		goto c
	}
	if base.B2i32(c == 1)|base.B2i32(0 < j) != 0 {
		goto a
	}
	d = 0
	e = c - 2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	k = w + d
	x = *(*int32)(unsafe.Add(b, uint32(k)))
	f = 4
	y = *(*int32)(unsafe.Add(b, uint32(k+f)))
	m.StepsLeft = a - 1
	z = Fn18930(m, h, x+f, y+f, l2, l3)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(b, uint32(l3)))
	if base.B2i32(z == l)&base.B2i32(n <= l) != 0 {
		goto c
	}
	if 0 < n {
		goto a
	}
	if e != 0 {
		d = d + 4
		e = e - 1
		goto d
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 7
	goto a
}
func Fn18943(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, d, s, c, t, k, l, e, n, o, u, p, v, w int32
	var f, q, x, y, z, A, B, C, D, E, F, g, r, G, H, I int32
	_ = A
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h < i {
		goto c
	}
d:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if G != 0 {
		goto e
	}
b:
	m.StepsLeft = a
	return
c:
	j = i
	d = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(s+d<<2)))
	if c != 0 {
		goto g
	}
	g = j
h:
	r = d + 1
	if r < g {
		j = g
		d = r
		goto f
	}
	goto d
g:
	m.StepsLeft = a - 1
	Fn17562(m, c+228)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+180))
	if 0 < k {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+192)))
	if x != 0 {
		goto k
	}
l:
	m.StepsLeft = a - 1
	A = Fn17194(m, c+112)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18939(m, c+56)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn18940(m, c+8)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(b, uint32(l0)))
		g = F
		goto h
	}
a:
	m.StepsLeft = a
	return
i:
	l = 0
	e = l
	n = k
	o = l
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+184))
	p = *(*int32)(unsafe.Add(b, uint32(u+e)))
	if p != 0 {
		goto n
	}
	f = n
o:
	q = o + 1
	if q < f {
		e = e + 4
		n = f
		o = q
		goto m
	}
	goto j
n:
	m.StepsLeft = a - 1
	Fn17095(m, p)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+180))
	f = w
	goto o
k:
	y = *(*int32)(unsafe.Add(b, uint32(c)+184))
	m.StepsLeft = a - 1
	Fn17082(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
e:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn17082(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19386(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, f, j, k, l, g, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, d, D, E, F, e, G, H, I int32
	_, _, _, _ = r, t, x, z
	h = m.G0
	c = h + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = l1 + 72
	m.StepsLeft = b - 1
	j = Fn19384(m, i, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = l1 + 136
	m.StepsLeft = b - 1
	n = Fn19384(m, l, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if p&1 != 0 {
		goto d
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if v&1 != 0 {
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = B | C
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto h
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	m.StepsLeft = b - 1
	r = Fn17202(m, f, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
f:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	m.StepsLeft = b - 1
	x = Fn17202(m, g, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, d, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19627(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, q, d, g, r, h, s, i, j, t, k, u, v, e, f int32
	var w, x, y, z, A, B, l, n, C, D, E, F, o int32
	var G float64
	_, _, _ = r, s, u
	m.StepsLeft = a - 1
	c = Fn17080(m, 648)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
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
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(c))) = 55388472
	if c != l0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = 55426420
	i = 320
	m.StepsLeft = a - 1
	j = Fn17530(m, c+i, l0+i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 524
	m.StepsLeft = a - 1
	u = Fn19604(m, c+k, l0+k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+624)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+644)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+640)) = 55426476
	G = *(*float64)(unsafe.Add(b, uint32(l0)+632))
	*(*float64)(unsafe.Add(b, uint32(c)+632)) = G
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+624))
	if f == e {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	z = *(*int32)(unsafe.Add(b, uint32(y)+16))
	m.StepsLeft = a - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = A
g:
	*(*int32)(unsafe.Add(b, uint32(c)+624)) = l
	n = *(*int32)(unsafe.Add(b, uint32(l0)+644))
	if n == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	E = Fn18751(m, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = E
i:
	*(*int32)(unsafe.Add(b, uint32(c)+644)) = o
	m.G0 = d + 16
	goto c
d:
	g = 161
	m.StepsLeft = a - 1
	r = Fn24550(m, c+g, l0+g)
	b = m.M
	a = m.StepsLeft
	h = 4
	m.StepsLeft = a - 1
	s = Fn24550(m, c+h, l0+h)
	b = m.M
	a = m.StepsLeft
	goto e
f:
	m.StepsLeft = a - 1
	w = Fn19518(m, j, d+12)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = w
	goto g
h:
	m.StepsLeft = a - 1
	C = Fn18756(m, j, d+12)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = C
	goto i
}
func Fn19700(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, i int64
	var j, k, l, n, o, g, p, q, r, s, t, d, c, u, v, w int32
	var x, y, z, A, e, B, C int32
	_, _ = l, z
	f = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if f <= l1 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int64, int32) int32)(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = o
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if u <= c {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v+c<<1))))
	if w&64512 != 56320 {
		goto a
	}
	if c == 0 {
		goto g
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e <= 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B+e<<1-2))))
	if C&64512 != 55296 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e - 1
a:
	m.StepsLeft = b
	return
h:
	g = base.I32_wrap_i64(l1 - f)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p < g {
		goto i
	}
	d = g
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	c = d
	goto f
d:
	h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l1 < h {
		goto h
	}
	goto e
b:
	m.StepsLeft = b
	return
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int64) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = s
	goto j
g:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int64, int32) int32)(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn19856(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, c, f, g, u, v, d, n, i, w, j, x, k, o, p int32
	var q, l, y, h, r, z, A, B, C, D, E, F int32
	var s int64
	_, _ = u, E
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	*(*uint16)(unsafe.Add(a, uint32(f)+536)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = s
	m.StepsLeft = b - 1
	Fn17603(m, g+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn19710(m, l0+480, l1, c+12)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = l0 + 632
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	i = base.I32_extend16_s(n)
	if n&17 != 0 {
		j = 0
		goto b
	}
	if i&2 != 0 {
		j = l1 + 6
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = w
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i < 0 {
		goto d
	}
	k = i >> 5
e:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	p = 0
	if p < k {
		goto f
	}
	q = p
g:
	if o != 0 {
		goto h
	}
	l = 0
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	h = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	r = 0
	if base.B2i32(h == d)|base.B2i32(h == r) == r {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+40))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	k = x
	goto e
f:
	q = k
	goto g
h:
	l = q
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var v, i, c, w, j, d, k, l, x, e, f, n, o, y, p, g int32
	var q, r, s, z, t, h, u int32
	v = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+12)))
	if i&2 != 0 {
		c = l0 + 14
	} else {
		c = v
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	j = base.I32_extend16_s(i)
	if j < 0 {
		d = w
	} else {
		d = j >> 5
	}
	k = l2 + 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	x = *(*int32)(unsafe.Add(b, uint32(l+l1<<3)))
	e = l1
	f = l3
	n = x
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		o = k + n
		if uint32(o) < uint32(d) {
			y = int32(*(*uint16)(unsafe.Add(b, uint32(c+o<<1))))
			p = y
		} else {
			p = 65535
		}
		g = l + 8 + e<<3
		q = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			r = *(*int32)(unsafe.Add(b, uint32(g)))
			s = r + k
			if uint32(s) < uint32(d) {
				z = int32(*(*uint16)(unsafe.Add(b, uint32(c+s<<1))))
				t = z
			} else {
				t = 65535
			}
			h = q + 1
			if p&65535 == t&65535 {
				g = g + 8
				q = h
				continue
			}
			break
			break
		}
		u = 1
		if u < f {
			e = h
			f = f - u
			n = r
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return h
}
func Fn19905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, g, p, q, r, h, i, s, t, j, u, k, v, w, x int32
	var f, y, z, l, A, B, e, C, c int32
	var n int64
	o = m.G0
	d = o - 16
	m.G0 = d
	g = -1
	if l1 == g {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+476))
	q = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+484))
	h = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+484)) = h
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	i = *(*int32)(unsafe.Add(b, uint32(l0)+480))
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	t = *(*int32)(unsafe.Add(b, uint32(s)+24))
	m.StepsLeft = a - 1
	j = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, i, r, d+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+484))
	if k != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+484)) = j
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if 0 < w {
		c = -1
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn19698(m, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if n == base.I64_extend_i32_s(l1) {
		goto f
	}
	f = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn19904(m, l0, f)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+480))
	A = *(*int32)(unsafe.Add(b, uint32(l)))
	B = *(*int32)(unsafe.Add(b, uint32(A)+52))
	m.StepsLeft = a - 1
	e = m.T0[B].(func(*base.Module, int32) int32)(m, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == -1 {
		c = e
		goto a
	}
	if n != base.I64_extend_i32_s(e) {
		f = e
		goto g
	}
	c = e
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	c = l1
	goto a
b:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn19708(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto e
f:
	c = l1
	goto a
}
func Fn19908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, h, o, p, e, q, r, s, t, i, j, u, v, w, x int32
	var k, y, z, f, A, B, l, C, D, g, E, d int32
	n = m.G0
	c = n - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+64))
	m.StepsLeft = b - 1
	e = m.T0[p].(func(*base.Module, int32, int32) int32)(m, h, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if uint32(e+1) < 2 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, j, t, c+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if k != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = w
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < z {
		d = -1
		goto b
	}
	f = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	A = Fn19904(m, l0, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+48))
	m.StepsLeft = b - 1
	g = m.T0[D].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if uint32(g-1) < 4294967294 {
		f = g
		goto g
	}
	d = g
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	d = e
	goto b
e:
	d = e
	goto b
f:
	m.StepsLeft = b - 1
	Fn19708(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19909(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, h, o, p, e, q, r, s, t, i, j, u, v, w, x int32
	var k, y, z, f, A, B, l, C, D, g, E, d int32
	n = m.G0
	c = n - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	m.StepsLeft = b - 1
	e = m.T0[p].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if uint32(e+1) < 2 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, j, t, c+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if k != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = w
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < z {
		d = -1
		goto b
	}
	f = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	A = Fn19904(m, l0, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+48))
	m.StepsLeft = b - 1
	g = m.T0[D].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if uint32(g-1) < 4294967294 {
		f = g
		goto g
	}
	d = g
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
d:
	d = e
	goto b
e:
	d = e
	goto b
f:
	m.StepsLeft = b - 1
	Fn19708(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, n, o, p, q, r, s, t, g, u, h, v, w, i int32
	var x, j, y, z, A, B, k, C, D, E, d, e, F, G, H int32
	_ = s
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 55443180
	f = 57648428
	n = *(*int32)(unsafe.Add(a, _consts[109]))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	if o != 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if p == 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	if r != 0 {
		goto c
	}
	s = 57644176
	t = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = f
	*(*int32)(unsafe.Add(a, _consts[111])) = t
	*(*int32)(unsafe.Add(a, _consts[109])) = f
c:
	m.StepsLeft = b - 1
	g = Fn20346(m, l0, c, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < v {
		d = h
		goto b
	}
	if g != 0 {
		d = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn20347(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn20346(m, l0, c, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if j < y {
		d = j
		goto b
	}
	if i != 0 {
		d = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn20348(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20347(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(B)
	k = 0
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if k < C {
		d = k
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn20346(m, l0, c, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 55443180
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto g
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(q)
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, T, U, u, V, W, v, j, k, w, x, f, d, g, l, n int32
	var y, z, o, A, p, q, r, B, e, X, C, D, E, F, G, H int32
	var I, h, s, J, K, L, N, O, Y, Z, aa, c, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, P, Q, am, an, R, t, ao, ap, aq int32
	var S int32
	_ = X
	i = 0
	T = *(*int32)(unsafe.Add(b, uint32(l1)))
	if T <= i {
		goto d
	}
	S = i
e:
	m.StepsLeft = a
	return S
d:
	U = 55458704
	u = *(*int32)(unsafe.Add(b, _consts[112]))
	if u == -1 {
		goto f
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	W = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	v = u
	j = 55458708
	k = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = U + k*384
	x = 0
	f = 24
	d = x
	g = v
	l = j
	n = x
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = base.B2i32(31 < g) << 2
	z = *(*int32)(unsafe.Add(b, uint32(y+(w+n<<5))))
	if z == -1 {
		goto i
	}
	o = 0
	A = z
	p = y + l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0+128+A<<2)))
	if q == 0 {
		goto k
	}
	if o < q {
		goto l
	}
	r = o
m:
	B = *(*int32)(unsafe.Add(b, uint32(p)))
	if B != -1 {
		o = r
		A = B
		p = p + 4
		goto j
	}
	e = r
n:
	X = base.B2i32(d < e)
	if d < e {
		goto o
	}
	C = f
p:
	if d < e {
		goto q
	}
	D = d
r:
	if base.B2i32(g < 32)|base.B2i32(e <= d) != 0 {
		h = C
		s = D
		goto b
	}
	if f == 5 {
		goto s
	}
	E = d
t:
	F = g & 31
	G = base.B2i32(F != 5) | base.B2i32(V < W)
	if G != 0 {
		goto u
	}
	H = E
v:
	if G != 0 {
		goto w
	}
	I = f
x:
	h = I
	s = H
b:
	J = n + 1
	K = *(*int32)(unsafe.Add(b, uint32(w+J<<5)))
	if K != -1 {
		f = h
		d = s
		g = K
		l = l + 32
		n = J
		goto h
	}
	L = k + 1
	N = *(*int32)(unsafe.Add(b, uint32(L*384)+uint32(_consts[112])))
	if N != -1 {
		goto y
	}
z:
	O = h
A:
	if O == 2 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)))
	aa = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	m.StepsLeft = a - 1
	c = m.T0[aa].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20788(m, c, 2, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20788(m, c, 22, 0)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn20788(m, c, 5, 1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	ag = *(*int32)(unsafe.Add(b, uint32(c)))
	ah = *(*int32)(unsafe.Add(b, uint32(ag)+36))
	m.StepsLeft = a - 1
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32))(m, c, 2, af, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < aj {
		t = i
		goto c
	}
	m.StepsLeft = a - 1
	ak = Fn20786(m, c, 22, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	P = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+216)) = P
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = ak
	*(*uint8)(unsafe.Add(b, uint32(l0)+126)) = uint8(P)
	m.StepsLeft = a - 1
	Q = Fn20786(m, c, 2, l1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 0 < an {
		t = i
		goto c
	}
	R = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+136)) = R
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = Q
	*(*uint8)(unsafe.Add(b, uint32(l0)+106)) = uint8(R)
	t = Q
c:
	ao = *(*int32)(unsafe.Add(b, uint32(c)))
	ap = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	m.StepsLeft = a - 1
	m.T0[ap].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	S = t
	goto e
f:
	O = 24
	goto A
i:
	e = 0
	goto n
k:
	h = f
	s = d
	goto b
l:
	r = q
	goto m
o:
	C = g
	goto p
q:
	D = e
	goto r
s:
	E = e
	goto t
u:
	H = e
	goto v
w:
	I = F
	goto x
y:
	if h == 24 {
		v = N
		j = j + 384
		k = L
		goto g
	}
	goto z
B:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a
	return Y
a:
	m.StepsLeft = a
	return 0
}
func Fn20801(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, g, k, c, l, n, o, p, q, r, s, t, h, d, u int32
	var v, w, x, y, z, A, B, e int32
	var i int64
	var C float64
	_, _ = y, A
	f = 0
	j = m.G0
	g = j - 32
	m.G0 = g
	k = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f < k {
		e = f
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+244))
	if c == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn17085(m, c, 55445732, 55442828, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn17085(m, c, 55445732, 55442688, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	q = Fn17085(m, c, 55445732, 55444616, 0)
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
	s = Fn17085(m, c, 55445732, 55444660, 0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
c:
	h = 1
	d = g + 8
	i = 0
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(b, uint32(d))) = 55441852
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = i
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(u)+60))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32, float64, int32, int32) int32)(m, c, l1, h, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	C = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(l2))) = C
	m.StepsLeft = a - 1
	A = Fn20190(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = h
b:
	m.G0 = g + 32
	m.StepsLeft = a
	return e
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 16
	e = f
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 5
	m.StepsLeft = a - 1
	y = Fn20190(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn20863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, q, r, s, c, t, u, v, w, x, g, h, l, d, y, z int32
	var A, B, C, D, E, F, G, e, i, H, I, J, K, L, n int32
	var f, o, p, j float64
	if l1 == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	K = Fn20829(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = K
g:
	m.StepsLeft = a
	return n
f:
	k = 0
	q = *(*int32)(unsafe.Add(b, uint32(l2)))
	if k < q {
		n = k
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	c = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	u = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+240)) = uint8(u)
	m.StepsLeft = a - 1
	v = Fn20786(m, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn20782(m, c, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 1
	h = 140743
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 1
	d = int32(uint32(g+h) >> (uint(l) % 32))
	m.StepsLeft = a - 1
	Fn20788(m, c, l, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn20786(m, c, 1, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != d {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn20786(m, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != v {
		goto d
	}
	e = d
	i = h
j:
	if uint32(e+1) < uint32(i) {
		g = e
		h = i
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	I = *(*int32)(unsafe.Add(b, uint32(H)+4))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
h:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 7
	m.StepsLeft = a
	return 0
d:
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	if D <= 0 {
		goto k
	}
e:
	e = g
	i = d
	goto j
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	goto e
k:
	o = float64(1.838821689216e+17)
	if base.F64_gt(f, o) != 0 {
		goto l
	}
	p = float64(-1.84303902528e+17)
	if base.F64_lt(f, p) != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	G = Fn17156(m, f)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		j = f
		goto c
	}
	goto b
c:
	*(*float64)(unsafe.Add(b, uint32(c)+232)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto e
l:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	if E != 0 {
		j = o
		goto c
	}
	goto b
m:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+240)))
	if F != 0 {
		j = p
		goto c
	}
	goto b
	goto b
}
func Fn20874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, g, d, h, j, e, k, b, l, n, o, p, q, r, s, t int32
	var u, v, w, f int32
	_ = o
	i = m.G0
	g = 256
	d = i - g
	m.G0 = d
	h = l0 + 12
	m.StepsLeft = c - 1
	Fn20780(m, h, d, g, l2)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < k {
		f = e
		goto b
	}
	m.StepsLeft = c - 1
	b = Fn17080(m, 984)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55461688
	*(*int32)(unsafe.Add(a, uint32(b))) = 55461668
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 23198628
	m.StepsLeft = c - 1
	o = Fn17527(m, b+324)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+532)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 23198628
	m.StepsLeft = c - 1
	Fn20875(m, b+16, h, d, l2, 0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + 1
	f = b
b:
	m.G0 = d + 256
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	f = e
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = c - 1
	m.T0[u].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = e
	goto b
}
func Fn20939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var j, t, f, a, k, l, u, n, o, g, d, h, v, p, w, q int32
	var i, x, r, e, s int32
	j = 0
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = int32(*(*int16)(unsafe.Add(b, uint32(l1)+4)))
	if f < j {
		goto b
	}
	a = f >> 5
c:
	if l2 < a {
		goto d
	}
	s = 3
e:
	m.StepsLeft = c
	return s
b:
	a = t
	goto c
d:
	k = a - l2
	if uint32(k) <= uint32(a) {
		goto f
	}
	l = 0
g:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if f&2 != 0 {
		goto h
	}
	n = u
i:
	o = l2<<1 + n
	g = l2
	d = o
	h = j
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h == l {
		goto k
	}
	v = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if 25 < uint32((v&65503-65)&65535) {
		goto l
	}
	p = g + 1
	if uint32(p) < uint32(a) {
		goto m
	}
	q = 65535
n:
	i = h + 1
	if uint32(l2) < uint32(a) {
		goto o
	}
	r = 65535
p:
	if r != q {
		e = i
		goto a
	}
	if g < a {
		g = p
		d = d + 2
		h = i
		goto j
	}
	e = i
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	s = 1
	goto e
f:
	l = k
	goto g
h:
	n = l1 + 6
	goto i
k:
	e = 1
	goto a
l:
	e = 1
	goto a
m:
	w = int32(*(*uint16)(unsafe.Add(b, uint32(d+2))))
	q = w
	goto n
o:
	x = int32(*(*uint16)(unsafe.Add(b, uint32(o))))
	r = x
	goto p
}
func Fn20954(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, n, o, c, d, i, j, p, k, q, e, r, s, t, f int32
	var u, v, g, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	_, _, _, _ = z, B, D, F
	*(*int32)(unsafe.Add(b, uint32(l0))) = 55465928
	h = *(*int32)(unsafe.Add(b, uint32(l0)+732))
	if h != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	if c != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+736))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+764))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+772))
	if g != 0 {
		goto k
	}
b:
	m.StepsLeft = a - 1
	z = Fn17525(m, l0+528)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn17194(m, l0+464)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn17194(m, l0+400)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	F = Fn17194(m, l0+336)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn21020(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return H
c:
	m.StepsLeft = a - 1
	l = Fn20885(m, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
e:
	d = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = d + c
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j != 0 {
		goto m
	}
n:
	k = d + 4
	if k != 152 {
		d = k
		goto l
	}
	m.StepsLeft = a - 1
	Fn17082(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = a - 1
	Fn17593(m, j)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	goto n
g:
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+4))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn20902(m, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(b, uint32(g)))
	x = *(*int32)(unsafe.Add(b, uint32(w)+4))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c, e, al, am, an, r, ao, E, f, F, s, ap, aq, k, ar int32
	var G, t, as, at, g, l, H, u, I, au, J, av, aw, K, L, d int32
	var ax, v, n, w, N, O, P, ay, Q, R, S, T, U, x, V, W int32
	var X, Y, az, Z, y, o, aa, aA, ab, aB, ac, aC, aD, aE, aF, aG int32
	var aH, ad, aI, h, z, aJ, ae, i, af, A, aK, aL, p, aM, B, aN int32
	var aO, j, q, ag, C, ah, aP, ai, aQ, aR, aj, D int32
	ak = m.G0
	c = ak - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	e = c + 4
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+44))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32, int32, int32))(m, e, l2, l4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ao <= r {
		L = r
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = 0
	t = *(*int32)(unsafe.Add(a, uint32(ar+G)))
	if G <= t {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = k
	l = at + t&2147483647
a:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av+0)))
	K = aw
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = K
	L = 1
g:
	if L != 0 {
		goto l
	}
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
h:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(E+0))))
	if !(s < F) {
		aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
		g = f
		l = aq + s - F
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	l = ap + s
	goto a
i:
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = k
	l = as + t
	goto a
j:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(H+0))))
	I = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if I <= u {
		goto n
	}
	J = u
o:
	K = J | 1610612736
	goto k
n:
	au = *(*int32)(unsafe.Add(a, uint32(g)+28))
	J = au + (u - I)
	goto o
l:
	d = 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = ax
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = v + 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	N = w & 255
	if base.B2i32(N == 32)|base.B2i32(4294967290 < uint32(w-14)) != 0 {
		v = n
		goto q
	}
	O = 1
	switch N - 43 {
	case 0:
		P = O
		goto e
	default:
	case 2:
		goto r
	}
	Q = n - 1
	R = w
	S = O
s:
	T = 0
	U = R - 48
	if uint32(U) <= 9 {
		goto t
	}
	y = T
u:
	if S != 0 {
		goto v
	}
	o = y
w:
	if o < -2 {
		goto b
	}
	aa = o + 2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aA <= aa {
		goto b
	}
	ab = aa * 12
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = ab + aB
	aC = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = o
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, l2, c, l4)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = aH + ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aF
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aI
b:
	h = c + 4
	z = 0
	if d < z {
		D = z
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aJ <= d {
		D = z
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae != 0 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aM+d<<2)))
	if 0 <= B {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j = p
	q = aO + B&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = q
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ag != 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+d<<2)))
	aj = aR
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aj
	D = 1
f:
	if D != 0 {
		d = d + 1
		goto p
	}
	goto m
e:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	Q = n
	R = ay
	S = P
	goto s
r:
	P = 0
	goto e
t:
	x = Q + 1
	V = U
	W = T
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 10
	Y = W*X - V
	az = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	Z = az - 48
	if uint32(Z) < uint32(X) {
		x = x + 1
		V = Z
		W = Y
		goto B
	}
	y = Y
	goto u
v:
	o = 0 - y
	goto w
x:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+20))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(ae+d<<1))))
	if !(A < af) {
		aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		q = aL + A - af
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	q = aK + A
	goto c
y:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = p
	q = aN + B
	goto c
z:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(ag+d<<1))))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ah <= C {
		goto C
	}
	ai = C
D:
	aj = ai | 1610612736
	goto A
C:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ai = aP + (C - ah)
	goto D
}
func Fn21023(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, d, g, B, C, q, D, h, r, i, j, k, f, s, l, n int32
	var E, e, F, t, G, H, I, J, K, L, N, O, P, Q, R, u int32
	var S, T, c, U, v, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag int32
	var w, x, o, y, z, p float64
	_, _, _ = O, Q, ac
	A = m.G0
	d = A - 656
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+652)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+92))
	m.StepsLeft = b - 1
	q = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if base.B2i32(h == 0)|base.B2i32(h != r) != 0 {
		l = h
		n = r
		goto g
	}
	i = q + 1
	j = 8607517
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f == 0 {
		l = f
		n = k
		goto g
	}
	s = 1
	if f == k {
		i = i + s
		j = j + s
		goto k
	}
	l = f
	n = k
g:
	if l-n == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	c = m.T0[T].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	v = d + 652
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if V <= 0 {
		goto m
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+652))
	if Z <= 0 {
		goto n
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = d + 656
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	m.StepsLeft = b - 1
	e = Fn20848(m, d, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = d + 652
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G <= 0 {
		goto o
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(d)+652))
	if K <= 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Q = Fn20771(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto j
o:
	w = float64(1.838821689216e+17)
	if base.F64_gt(l1, w) != 0 {
		goto r
	}
	x = float64(-1.84303902528e+17)
	if base.F64_lt(l1, x) != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	J = Fn17156(m, l1)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		o = l1
		goto d
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(e)+232)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16777217
	base.MemoryFill(m, e+8, int32(0), int32(216))
	goto j
r:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+240)))
	if H != 0 {
		o = w
		goto d
	}
	goto c
s:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+240)))
	if I != 0 {
		o = x
		goto d
	}
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+32))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, l2, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto h
m:
	y = float64(1.838821689216e+17)
	if base.F64_gt(l1, y) != 0 {
		goto t
	}
	z = float64(-1.84303902528e+17)
	if base.F64_lt(l1, z) != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Y = Fn17156(m, l1)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		p = l1
		goto f
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777217
	base.MemoryFill(m, c+8, int32(0), int32(216))
	goto h
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if W != 0 {
		p = y
		goto f
	}
	goto e
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	if X != 0 {
		p = z
		goto f
	}
	goto e
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn21060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, c, r, h, d, i, g, s, j, t, u, v, w, k int32
	var x, l, n, y, z, A, B, o, C, D, E, F, G, H int32
	var f int64
	_, _, _, _, _ = r, y, A, E, G
	p = m.G0
	e = p - 432
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if q <= 0 {
		goto c
	}
d:
	m.G0 = e + 432
	m.StepsLeft = b
	return l2
c:
	c = e - -64
	*(*int32)(unsafe.Add(a, uint32(c))) = 55394524
	m.StepsLeft = b - 1
	r = Fn18630(m, c+4)
	a = m.M
	b = m.StepsLeft
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = h
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 152
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 55394668
	d = c + 288
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = 55390548
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(i)
	g = c + 352
	s = 16
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(s)
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g))) = 55391088
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9076941
	m.StepsLeft = b - 1
	Fn18577(m, l1, d, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < u {
		goto b
	}
	m.StepsLeft = b - 1
	Fn19057(m, l0+320, c, l4)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < w {
		goto b
	}
	m.StepsLeft = b - 1
	Fn18645(m, e, c+4)
	a = m.M
	b = m.StepsLeft
	k = 0
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if l < k {
		goto e
	}
	n = l >> 5
f:
	m.StepsLeft = b - 1
	y = Fn17232(m, l2, e, k, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn19316(m, e, l3, l4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18729(m, c, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn19317(m, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	G = Fn18737(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	n = x
	goto f
}
func Fn21126(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, p, q, r, g, h, s, i, j, f, t, u, k, v int32
	var w, x, y, c, d, z, l, A int32
	n = m.G0
	e = n - 16
	m.G0 = e
	m.StepsLeft = b - 1
	Fn18197(m, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = g - 16
	m.StepsLeft = b - 1
	Fn18197(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = 12
	f = g - j
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	k = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, e+j, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[114])) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < x {
		goto c
	}
	if k == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn5034(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(A)
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn18205(m, h, 8446593)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
d:
	base.MemoryCopy(m, l, k, c)
	goto e
}
func Fn21169(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, c, l, n, o, p, g, q, r, s, d, h, t, i, j int32
	var u, e, v, w, x, y int32
	var z float64
	f = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	m.StepsLeft = b - 1
	Fn18197(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if o == 8 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	q = Fn731(m, n, g, 8862327, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	h = d - 16
	m.StepsLeft = b - 1
	Fn18197(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if i == 0 {
		goto e
	}
	e = d - 12
	m.StepsLeft = b - 1
	z = Fn20782(m, i, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[114])) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = z
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = l0 + 16
	goto d
e:
	j = 0
	m.StepsLeft = b - 1
	Fn4525(m, j, 8558016, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn18205(m, h, 8699567)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn21185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, l, n, o, p, f, q, r, s, d, g, t, h, i int32
	var u, v, j, w, x, y int32
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn18197(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if o == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	q = Fn731(m, n, f, 8862327, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	g = d - 16
	m.StepsLeft = b - 1
	Fn18197(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if h == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+256))
	j = d - 12
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[114])) = w
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 16
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn4525(m, i, 8558016, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn18205(m, g, 8778058)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn21190(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, c, l, n, o, p, f, q, r, s, d, g, t, h, i int32
	var u, v, j, w, x, y int32
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn18197(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if o == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	q = Fn731(m, n, f, 8862327, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	g = d - 16
	m.StepsLeft = b - 1
	Fn18197(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if h == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+260)))
	j = d - 12
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[114])) = w
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 16
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn4525(m, i, 8558016, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn18205(m, g, 8778058)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn21198(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, n, c, o, p, q, r, g, s, t, u, v, h, w, x, i int32
	var y, d, j, z, k, A, B, e, l int32
	f = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = b - 1
	Fn18197(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if q == 8 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = b - 1
	s = Fn731(m, p, g, 8627353, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 24 <= uint32(u) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn18197(m, i-16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 23 < uint32(k) {
		e = 0
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if A != 0 {
		e = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+k<<2)+128))
	e = base.B2i32(B != 0)
c:
	if e != 0 {
		goto h
	}
	l = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = l0 + 16
	goto e
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == 8 {
		goto j
	}
	h = 2
k:
	m.StepsLeft = b - 1
	Fn700(m, h, 8751105, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
j:
	h = 1
	goto k
g:
	j = 0
	m.StepsLeft = b - 1
	Fn4525(m, j, 8558016, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	l = 3
	goto i
}
func Fn21200(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, c, l, n, o, p, g, q, r, s, t, h, u, v, i int32
	var w, d, j, x, e, y, z int32
	f = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = b - 1
	Fn18197(m, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if o == 8 {
		goto d
	}
	g = 0
e:
	m.StepsLeft = b - 1
	q = Fn731(m, n, g, 8627353, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(s-8) <= 4294967288 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn18197(m, i-16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if d == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 6 < uint32(e-1) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if y == e {
		goto c
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = l0 + 16
	goto e
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	h = 2
i:
	m.StepsLeft = b - 1
	Fn700(m, h, 8629681, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 1
	goto i
g:
	j = 0
	m.StepsLeft = b - 1
	Fn4525(m, j, 8558016, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21202(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, o, c, p, q, r, s, h, t, u, v, w, i, x, y, j int32
	var z, d, k, A, e, l, n, f, B, C int32
	g = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	Fn18197(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if r == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	t = Fn731(m, q, h, 8627353, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(v-8) <= 4294967288 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn18197(m, j-16)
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
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	l = 7
	if uint32(l) <= uint32(e) {
		goto g
	}
	n = e
h:
	if e != 0 {
		goto i
	}
	f = 1
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+260)))
	if f != B {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = l0 + 16
	goto d
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if w == 8 {
		goto m
	}
	i = 2
n:
	m.StepsLeft = b - 1
	Fn700(m, i, 8934269, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
m:
	i = 1
	goto n
f:
	k = 0
	m.StepsLeft = b - 1
	Fn4525(m, k, 8558016, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	n = l
	goto h
i:
	f = n
	goto j
k:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+260)) = uint8(f)
	goto l
}
func Fn21206(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, c, l, n, o, p, e, q, r, s, t, f, u, v, g int32
	var w, h, i, x, j int32
	d = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn18197(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if o == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	q = Fn731(m, n, e, 8627353, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 2 <= uint32(s) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn18197(m, g-16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(j) <= 1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto i
	}
	f = 2
j:
	m.StepsLeft = b - 1
	Fn700(m, f, 8829375, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	f = 1
	goto j
f:
	i = 0
	m.StepsLeft = b - 1
	Fn4525(m, i, 8558016, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = j
	goto h
}
func Fn21207(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, k, l, n, o, e, p, q, r, s, f, t, u, g int32
	var v, h, i, w, x int32
	d = 0
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b - 1
	Fn18197(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	if n == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	p = Fn731(m, l, e, 8627353, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 3 <= uint32(r) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn18197(m, g-16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+252)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if s == 8 {
		goto g
	}
	f = 2
h:
	m.StepsLeft = b - 1
	Fn700(m, f, 8896298, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	f = 1
	goto h
f:
	i = 0
	m.StepsLeft = b - 1
	Fn4525(m, i, 8558016, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21246(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, k, r, s, t, u, e, v, l, w, g, d, x, n, f int32
	var y, h, z, i, A, o, p, B, C, D, j int32
	_ = C
	q = m.G0
	b = q - 96
	m.G0 = b
	k = -1
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < r {
		j = k
		goto b
	}
	if l2 == 0 {
		goto e
	}
	if 0 <= l3 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	j = k
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 55388512
	e = b + 32
	m.StepsLeft = c - 1
	Fn21023(m, l0, l1, e, b+16)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	l = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if g < 0 {
		goto h
	}
	d = g >> 5
i:
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x <= 0 {
		goto j
	}
	o = d
k:
	p = o
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	m.StepsLeft = c - 1
	C = Fn17194(m, e)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = p
	goto b
f:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23198628
	m.StepsLeft = c - 1
	Fn17227(m, b+32, l2, l3)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
e:
	if l3 != 0 {
		goto g
	}
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23198628
	goto c
a:
	m.StepsLeft = c
	return 0
h:
	d = w
	goto i
j:
	n = 0
	if g&1|base.B2i32(l3 < n) == n {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	p = d
	goto l
o:
	if base.B2i32(l3 < d)|base.B2i32(d <= 0) != 0 {
		i = f
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if g&2 != 0 {
		goto p
	}
	h = y
q:
	if h == f {
		i = f
		goto d
	}
	m.StepsLeft = c - 1
	Fn17131(m, f, h, d)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	i = z
d:
	m.StepsLeft = c - 1
	A = Fn17135(m, i, l3, d, l4)
	a = m.M
	c = m.StepsLeft
	o = A
	goto k
m:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f|base.B2i32(l3 == 0) != 0 {
		goto o
	}
	goto n
p:
	h = b + 38
	goto q
}
func Fn21264(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, c, n, o, p, q, f, r, s, t, g, h, u, d, i int32
	var v, w, x, j, y, z, A, k, B, C, D int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn18197(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if p == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	r = Fn731(m, o, f, 8862327, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = g - 32
	m.StepsLeft = b - 1
	Fn18197(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-24)))
	if d == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	m.StepsLeft = b - 1
	j = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+48))
	m.StepsLeft = b - 1
	k = m.T0[A].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn21154(m, k, l1, 1)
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
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 16
	goto d
e:
	i = 0
	m.StepsLeft = b - 1
	Fn4525(m, i, 8542287, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn18204(m, h, 7, 8696562)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn21346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, p, g, q, i, F, G, H, d, r, I, J, s, K int32
	var L, N, O, t, u, j, f, P, k, l, Q, n, v, c, w, x int32
	var y, e, h, z, A, R, o, S, T, U, V, W, X, B int32
	_, _ = C, T
	m.StepsLeft = b - 1
	C = Fn17695(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if 0 < p {
		goto f
	}
g:
	m.StepsLeft = b
	return l1
a:
	m.StepsLeft = b
	return 0
f:
	g = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 0
	if g < i {
		d = i
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if F <= g {
		d = i
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+g<<2)))
	d = H
c:
	if l2 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if 0 < t {
		goto j
	}
d:
	B = g + 1
	if p != B {
		g = B
		goto h
	}
	goto g
i:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	s = m.T0[J].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, s, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)+92))
	j = d + 20
	f = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if k < 0 {
		goto l
	}
	l = k >> 5
m:
	if uint32(l) <= uint32(f) {
		e = 65535
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k&2 != 0 {
		goto n
	}
	n = Q
o:
	v = n + f<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if c&63488 != 55296 {
		e = c
		goto b
	}
	if c&1024 == 0 {
		goto p
	}
	if f <= 0 {
		e = c
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(v-2))))
	if y&64512 != 55296 {
		e = c
		goto b
	}
	e = c + y<<10 - 56613888
b:
	h = e
q:
	if uint32(h) < 65536 {
		goto r
	}
	z = 2
s:
	A = z + f
	R = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = b - 1
	o = Fn21349(m, R, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, o, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	if A < t+u {
		f = A
		goto k
	}
	goto d
l:
	l = P
	goto m
n:
	n = d + 26
	goto o
p:
	w = f + 1
	if w == l {
		e = c
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(n+w<<1))))
	if x&64512 != 56320 {
		e = c
		goto b
	}
	h = c<<10 + x - 56613888
	goto q
r:
	z = 1
	goto s
t:
	m.StepsLeft = b - 1
	T = Fn17659(m, l1, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn21421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, h, i, j, k, l, d, e, n, o, p, q, r, s int32
	var t int32
	_, _, _ = g, k, q
	f = m.G0
	c = f - 16
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn17330(m, l0+4, l1)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn17330(m, l0+28, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn17330(m, l0+140, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = l0 + 168
	m.StepsLeft = b - 1
	Fn17303(m, e, 10863, 10742, d, c+12)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o <= 0 {
		goto c
	}
b:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+224)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 23198628
	m.StepsLeft = b - 1
	q = Fn17330(m, l0+284, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(s)
		*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 23198628
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = 10741
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		*(*int32)(unsafe.Add(a, uint32(t)+20)) = 10741
		m.G0 = c + 16
		m.StepsLeft = b
		return l0
	}
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 10741
	goto b
	goto b
}
func Fn21422(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, G, e, l, H, I, n, h, o, J, p, q, K, r, s, L int32
	var t, u, i, N, O, P, Q, v, R, S, T, j, U, V, W, d int32
	var X, f, w, Y, Z, x, k, y, aa, z, A, ab, B, C, ac, D int32
	var E, g, ad, ae, af, ag, ah, ai, aj, ak, al, am, F, an, ao, ap int32
	var aq, ar, as, at int32
	_, _, _, _, _, _ = ah, aj, al, ao, aq, as
	c = l0 + 4
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if G != 0 {
		goto b
	}
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if v != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	if j != 0 {
		goto h
	}
i:
	d = l0 + 140
	X = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if X != 0 {
		goto c
	}
j:
	m.StepsLeft = a - 1
	ah = Fn17194(m, l0+312)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn17334(m, l0+284)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn17194(m, l0+220)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+164))
	if F != 0 {
		goto k
	}
d:
	m.StepsLeft = a - 1
	ao = Fn17334(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aq = Fn17334(m, l0+28)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn17334(m, c)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e < l {
		goto l
	}
	i = e
m:
	if i != 0 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if Q != 0 {
		goto b
	}
	goto e
l:
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	n = l - 1
	if n != 0 {
		goto p
	}
	u = n
q:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	i = I
	goto m
p:
	h = e
	o = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	p = J + h
	q = 4
	K = *(*int32)(unsafe.Add(b, uint32(p+q)))
	*(*int32)(unsafe.Add(b, uint32(p))) = K
	r = 1
	s = o + r
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	t = L - r
	if s < t {
		h = h + q
		o = s
		goto r
	}
	u = t
	goto q
n:
	m.StepsLeft = a - 1
	N = Fn21347(m, i)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto o
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	R = Fn17666(m, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn17095(m, R)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
h:
	U = *(*int32)(unsafe.Add(b, uint32(j)))
	V = *(*int32)(unsafe.Add(b, uint32(U)+4))
	m.StepsLeft = a - 1
	m.T0[V].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto i
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	w = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f < w {
		goto s
	}
	g = f
t:
	if g != 0 {
		goto u
	}
v:
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if ag != 0 {
		goto c
	}
	goto j
s:
	Y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(b, uint32(Y)))
	x = w - 1
	if x != 0 {
		goto w
	}
	E = x
x:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = E
	g = Z
	goto t
w:
	k = f
	y = f
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)+12))
	z = aa + k
	A = 4
	ab = *(*int32)(unsafe.Add(b, uint32(z+A)))
	*(*int32)(unsafe.Add(b, uint32(z))) = ab
	B = 1
	C = y + B
	ac = *(*int32)(unsafe.Add(b, uint32(d)+4))
	D = ac - B
	if C < D {
		k = k + A
		y = C
		goto y
	}
	E = D
	goto x
u:
	ad = *(*int32)(unsafe.Add(b, uint32(g)))
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	m.StepsLeft = a - 1
	m.T0[ae].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto v
k:
	m.StepsLeft = a - 1
	Fn17305(m, F)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn21522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, j, f, p, g, q, r, s, t, k, d, e, l, h, n int32
	var u, v, w, x, i, y, z, A, B int32
	_ = r
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 55481600
	j = 4
	m.StepsLeft = b - 1
	f = Fn17188(m, l0+j, l1+j)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(g)
	m.StepsLeft = b - 1
	r = Fn17175(m, f, c+14, g, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	d = base.I32_extend16_s(k)
	if d < 0 {
		goto c
	}
	e = d >> 5
d:
	l = 1
	h = e - l
	n = 0
	if h|base.B2i32(k&l == n) == n {
		goto e
	}
	if e == 0 {
		goto b
	}
	if e <= 1024 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	x = d | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(x)
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if i != 0 {
		goto g
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
c:
	e = t
	goto d
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&1 != 0 {
		goto i
	}
j:
	goto b
i:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(v)
	goto j
f:
	w = d&31 | h<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(w)
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	goto h
}
func Fn21615(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, u, h, v, i, w, g, x, y, j, z, A, k, l int32
	var n, o, B, p, C, q, r, D, s, E, F, d, e, G int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn18197(m, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != h {
		goto d
	}
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	z = Fn717(m, g, c+12, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	k = g
	l = 9
	n = j
f:
	o = 0
	m.StepsLeft = a - 1
	Fn693(m, l, n, o, o, k)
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
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn18197(m, p-16)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(p-8)))
	if q == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if 6 <= uint32(base.I32_rotl(s-268435456, int32(4))) {
		goto h
	}
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn21572(m, q, d+12)
	b = m.M
	a = m.StepsLeft
	if e != 0 {
		goto i
	}
j:
	m.G0 = d + 16
	goto b
d:
	i = 1
	m.StepsLeft = a - 1
	Fn692(m, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = f
	l = h
	n = f
	goto f
e:
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
	goto c
g:
	r = 0
	m.StepsLeft = a - 1
	Fn4525(m, r, 8547614, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn700(m, 1, 8884957, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = s
	G = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = G | 16
	goto j
}
func Fn21692(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, s, c, t, j, u, d, v, w, k, x, y, z, l, n, A int32
	var B, C, o, p, D, E, F, G, q, r, e, f, g, h, H int32
	i = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 4 {
		goto f
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 4 {
		goto g
	}
	k = 1
	m.StepsLeft = a - 1
	x = Fn717(m, d, c+12, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	e = 0
	f = d
	g = k
	h = 9
c:
	m.StepsLeft = a - 1
	Fn693(m, h, g, 0, e, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	j = 4
	m.StepsLeft = a - 1
	Fn692(m, j, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = 0
		f = i
		g = i
		h = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z != 6 {
		goto i
	}
j:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if C != 6 {
		goto k
	}
d:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn21693(m, l1, l0+16, F, l0+96)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
g:
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	goto b
e:
	e = 4
	f = q
	g = r
	h = 9
	goto c
i:
	l = 2
	n = l0 - -64
	m.StepsLeft = a - 1
	A = Fn710(m, n, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		q = n
		r = l
		goto e
	}
	goto j
k:
	o = 3
	p = l0 + 80
	m.StepsLeft = a - 1
	D = Fn710(m, p, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		q = p
		r = o
		goto e
	}
	goto d
	goto d
}
func Fn21701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, e, l, n, o, h, p, b, q, r, s, t, u, v, w, x int32
	var i, d, y, f, g, z, j, A int32
	k = m.G0
	e = k - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if l != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn18207(m, l0+48)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	h = Fn19132(m, l1, l0+52)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < b {
		goto f
	}
	m.StepsLeft = c - 1
	f = Fn24556(m, h)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	g = Fn5034(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	j = g + 16
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(A)
c:
	m.G0 = e + 16
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	Fn691(m)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
b:
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	goto c
f:
	if uint32(b) <= 31 {
		goto i
	}
	if uint32(b+128) <= 8 {
		goto j
	}
	if uint32(b-65536) <= 34 {
		goto k
	}
	if b&-32 == 65792 {
		goto l
	}
	if uint32(b-66048) <= 13 {
		goto m
	}
	if uint32(b-66304) <= 21 {
		goto n
	}
	if uint32(b-66560) <= 8 {
		goto o
	}
	if b&-2 == 66816 {
		goto p
	}
	i = 8820663
q:
	d = i
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	m.StepsLeft = c - 1
	Fn21694(m, l0, b, 8525688, e)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[117])))
	d = q
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[118])))
	d = r
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[119])))
	d = s
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[120])))
	d = t
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[121])))
	d = u
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[122])))
	d = v
	goto a
o:
	w = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[123])))
	d = w
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[124])))
	i = x
	goto q
g:
	base.MemoryCopy(m, j, h, f)
	goto h
}
func Fn21738(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, c, u, v, g, h, w, i, j, x, y, f, k, l, n int32
	var o, p, q, r, z, A, d, s, B, C int32
	e = 0
	t = m.G0
	c = t - 80
	m.G0 = c
	m.StepsLeft = a - 1
	Fn18197(m, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	g = 1
	if v != g {
		goto b
	}
	j = l0 + 48
	m.StepsLeft = a - 1
	x = Fn728(m, j, c+32, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f != 0 {
		goto d
	}
	k = 9
e:
	if f != 0 {
		goto f
	}
	l = 12
g:
	n = j
	o = k
	p = f
	q = 1
	r = l
h:
	m.StepsLeft = a - 1
	Fn693(m, o, q, p, r, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	m.G0 = c + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	A = m.G0
	d = A - 16
	m.G0 = d
	s = c + 12
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 13847
	m.StepsLeft = a - 1
	Fn17843(m, 55175148, 11218, 11219, d+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = a - 1
	Fn729(m, s)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
b:
	h = 1
	m.StepsLeft = a - 1
	Fn692(m, h, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	n = i
	o = g
	p = e
	q = e
	r = i
	goto h
d:
	k = 2
	goto e
f:
	l = 0
	goto g
}
func Fn21930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, k, q, l, n, d, c, b, r, s, t, u, g, o, p, v int32
	var f, h, i, w int32
	j = l2 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = q & -4
	n = k + l
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		c = k + d
		b = l2 + d
		if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(j) <= uint32(b)) == 0 {
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			*(*int32)(unsafe.Add(a, uint32(b))) = r | (s<<16 | t<<24 | u<<8)
			d = d + 4
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != l {
		f = c
		h = b
		i = g
	} else {
		o = 0
		if base.B2i32(g&3 == o)|base.B2i32(uint32(j) <= uint32(b)) == o {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			p = *(*int32)(unsafe.Add(a, uint32(l1)))
			v = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = p + v
			h = b + 4
			i = p
		} else {
			f = n
			h = b
			i = g
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w - f + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = e
	return (h - l2) >> 2
}
func Fn21949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, c, n, i, g, o, j, k, d, e, p, l, q, r, s int32
	var t int32
	h = l3 - (l0 + l1)
	if uint32(l2) < uint32(h) {
		goto a
	}
	f = h
b:
	if 2 <= uint32(f) {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a
	return n
e:
	i = c + f&-2
	if uint32(l3) < uint32(i) {
		goto f
	}
	g = i
g:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g-1))))
	if o&252 == 216 {
		goto h
	}
	j = 0
i:
	k = g + j
	d = k - c
	if 2 <= uint32(d) {
		goto j
	}
	if c == k {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = *(*int32)(unsafe.Add(b, uint32(s<<2)+uint32(_consts[29])))
	m.StepsLeft = a
	return t
a:
	f = l2
	goto b
c:
	c = l0 + l1&-2
	if 1 < l3-c {
		goto e
	}
	goto d
f:
	g = l3
	goto g
h:
	j = -2
	goto i
j:
	m.StepsLeft = a - 1
	e = Fn5037(m, d, 1, 24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto m
	}
n:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l))) = uint8(q)
	m.StepsLeft = a
	return e
l:
	m.StepsLeft = a
	return 0
m:
	base.MemoryCopy(m, l, c, d)
	goto n
k:
	r = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a
	return r
}
func Fn21950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, c, n, j, g, k, o, h, d, e, p, l, q, r, s int32
	var t int32
	i = l3 - (l0 + l1)
	if uint32(l2) < uint32(i) {
		goto a
	}
	f = i
b:
	if 2 <= uint32(f) {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a
	return n
e:
	j = c + f&-2
	if uint32(l3) < uint32(j) {
		goto f
	}
	g = j
g:
	k = g - 2
	o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if o&252 == 216 {
		goto h
	}
	h = g
i:
	d = h - c
	if 2 <= uint32(d) {
		goto j
	}
	if c == h {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = *(*int32)(unsafe.Add(b, uint32(s<<2)+uint32(_consts[29])))
	m.StepsLeft = a
	return t
a:
	f = l2
	goto b
c:
	c = l0 + l1&-2
	if 1 < l3-c {
		goto e
	}
	goto d
f:
	g = l3
	goto g
h:
	h = k
	goto i
j:
	m.StepsLeft = a - 1
	e = Fn5037(m, d, 1, 24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto m
	}
n:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l))) = uint8(q)
	m.StepsLeft = a
	return e
l:
	m.StepsLeft = a
	return 0
m:
	base.MemoryCopy(m, l, c, d)
	goto n
k:
	r = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a
	return r
}
func Fn22389(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, f, p, g, d, h, q, i, r, e, s int32
	var t, u int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn730(m, l, 8843014, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 6 <= uint32(f) {
		goto d
	}
	g = k - 32
	d = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4986(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 == 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g+u<<2))) = e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn700(m, 1, 8447942, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = b - 1
	Fn24569(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto g
}
func Fn22472(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, g, q, h, r, s, t, u, i, v, w, c, x int32
	var e, y, j, z, A, f, k, B, C, D, E, l int32
	m.StepsLeft = b - 1
	Fn22407(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4702(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == d {
		goto b
	}
	m.StepsLeft = b - 1
	Fn118(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	l = -1
d:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = *(*int32)(unsafe.Add(a, uint32(i)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if j&65280 != 0 {
		goto e
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)+256))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, f, c, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	m.StepsLeft = b - 1
	Fn22405(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = k
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto f
}
func Fn22674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, c, z, d, A, B, C, j, D, k, E, l, n int32
	var e, F, G, f, H, o, I, J, p, h, q, r, s, K, i, t int32
	var L, g, N, u int32
	var O int64
	_ = I
	if l1 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0-12))))
	if w&1 == 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	x = Fn4467(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	m.StepsLeft = b
	return x
g:
	c = l0 + -64
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A&4 != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = k + (E|d)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == -1 {
		goto a
	}
	e = n + k
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == F {
		goto j
	}
k:
	l = e + 12
	goto i
d:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return u
l:
	if f == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	h = p + 8
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if q&65280 == 0 {
		g = h
		goto f
	}
	if q&255 == 10 {
		goto n
	}
	i = h
o:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	g = i
f:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
	u = l3
	goto e
b:
	goto l
a:
	f = 0
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) <= uint32(d) {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = C + d<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D != 0 {
		f = j
		goto b
	}
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G == 0 {
		f = e
		goto b
	}
	goto k
m:
	if l2 == 3 {
		u = 57623504
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[125]))
	o = 0
	m.StepsLeft = b - 1
	I = Fn547(m, H, o, 8744143, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = r + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if K == 0 {
		g = s
		goto f
	}
	i = s
	goto o
}
func Fn22682(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, l, n, o, p, e, f, b, q, i, g, r, j, s, t int32
	var h, u int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	n = Fn730(m, l, 8389957, d)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(p-24)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	b = Fn5009(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if j&65280 != 0 {
		goto d
	}
	h = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u + 1
	goto c
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	h = t
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	goto g
}
func Fn22847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, o, p, q, h, r, i, j, c, s, t, u, f, d int32
	var v, w, x, y, z, A, k, B, C, g int32
	e = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if int32(uint32(n)>>(uint(l1)%32))&e != 0 {
		g = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == 0 {
		g = e
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	h = 16
	r = q | h
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(r)
	i = l0 + h
	j = 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = u
	d = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, w, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if z != 0 {
		goto c
	}
	k = 0
g:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	C = B & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+14)) = uint16(C)
	g = k
a:
	m.StepsLeft = b
	return g
b:
	if j != 0 {
		i = l0 + 24
		j = 0
		goto d
	}
	k = 1
	goto g
c:
	f = f - 1
	d = d + (s<<1&8 ^ 24)
	goto e
f:
	m.StepsLeft = b
	return 0
}
func Fn22850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i := m.M
	var j, k, f, g, e, l, h, o, p, d, b, n, q, c int32
	j = 8474454
	if 1023 < uint32(l1) {
		b = j
		goto a
	}
	k = 15
	f = l1 & k
	if f != 0 {
		goto e
	}
	g = l0 & k
f:
	if f != 0 {
		goto g
	}
	e = l0 & -16
h:
	if e == 0 {
		goto c
	}
	l = 0
	if base.B2i32(e&896 == l)|base.B2i32(g == 8) == l {
		goto i
	}
	if e&512 == 0 {
		goto c
	}
	h = 0
	m.StepsLeft = a - 1
	Fn24281(m, h, 8192, 8769236, h)
	i = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(i, _consts[15]))
	if p != 0 {
		c = h
		goto b
	}
c:
	d = 1
	switch g - d {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 10, 11:
		c = d
		goto b
	case 8:
		goto k
	case 9:
		goto l
	default:
		b = j
	}
a:
	n = 0
	m.StepsLeft = a - 1
	Fn700(m, l2, b, n)
	i = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	c = n
b:
	m.StepsLeft = a
	return c
e:
	g = f
	goto f
g:
	e = l1 & 1008
	goto h
i:
	b = 8844754
	goto a
d:
	m.StepsLeft = a
	return 0
k:
	if l3 == 0 {
		c = d
		goto b
	}
	b = 9001277
	goto a
j:
	if l3 == 0 {
		c = d
		goto b
	}
	b = 9001216
	goto a
l:
	if l3 != 0 {
		c = d
		goto b
	}
	b = 9001153
	goto a
}
func Fn22865(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, B, C, d, l, D, E, F, G, H, I, f, J, n, o int32
	var g, e, h, i, p, q, j, r, s, t, u, v, w, K, x, L int32
	var y, N, O, z, k, P int32
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = d - 24
	D = *(*int32)(unsafe.Add(b, uint32(l)))
	if D == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	H = Fn4560(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	f = d - 80
	m.StepsLeft = a - 1
	Fn758(m, l1, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 8971415
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if o == 0 {
		goto f
	}
	g = f + 1
	e = n
	h = 5
	i = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 0
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(h == p)|(base.B2i32(i != q)|base.B2i32(q == p)) != 0 {
		t = e
		u = i
		goto h
	}
	j = 1
	r = e + j
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if s != 0 {
		g = g + j
		e = r
		h = h - j
		i = s
		goto g
	}
	t = r
	u = 0
h:
	v = t
	w = u
i:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if w-K == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l)))
	L = *(*int32)(unsafe.Add(b, uint32(x)))
	y = *(*int32)(unsafe.Add(b, uint32(L)+36))
	if y == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, x, d-88, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	z = *(*int32)(unsafe.Add(b, uint32(O)+24))
	if 2 < z {
		goto b
	}
	k = z - 3
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn756(m, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = k + 1
	goto j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn691(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	E = *(*int32)(unsafe.Add(b, uint32(d)+16))
	F = *(*int32)(unsafe.Add(b, uint32(E)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = F
	m.StepsLeft = a - 1
	Fn4525(m, 0, 8754695, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	v = n
	w = 0
	goto i
}
func Fn22872(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, d, o, p, v, w, x, e, y, z, A, f, B int32
	var C, D, E, h, q, i, j, k, g, r, l, n, F, G int32
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = d - 24
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto f
	}
	e = d - 88
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if z == 0 {
		goto g
	}
	f = d - 80
	B = int32(*(*uint16)(unsafe.Add(a, _consts[126])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(B)
	C = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	m.StepsLeft = b - 1
	D = Fn22873(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8754695, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn22901(m, p, e, 8967010, 8476018)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if base.B2i32(h == 0)|base.B2i32(h != q) != 0 {
		l = h
		n = q
		goto c
	}
	i = f + 1
	j = 8971416
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g == 0 {
		l = g
		n = k
		goto c
	}
	r = 1
	if g == k {
		i = i + r
		j = j + r
		goto i
	}
	l = g
	n = k
c:
	if l-n != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn22902(m, F, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, d, x, y, c, k, z, A, B, l, C, D, g, n, E, o int32
	var e, f, F, G, p, H, h, i, q, r, s, j, t, u, I, J int32
	var K, L, N, v int32
	_ = L
	w = m.G0
	d = w - 16
	m.G0 = d
	if l1 != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	k = c + 88
	z = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if 1073741824 <= uint32(z) {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+112))
	if l != 0 {
		g = l
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn4438(m, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = C
b:
	m.StepsLeft = a - 1
	n = Fn4588(m, g)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	e = o
	f = o
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if F <= f {
		v = n
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+28))
	p = *(*int32)(unsafe.Add(b, uint32(G+e)))
	H = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if H == 11 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn22854(m, c, d, f, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+28))
	K = *(*int32)(unsafe.Add(b, uint32(J+e)))
	m.StepsLeft = a - 1
	L = Fn4592(m, n, K, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	e = e + 12
	f = f + 1
	goto f
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return v
d:
	m.StepsLeft = a - 1
	x = Fn4494(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		v = x
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	A = Fn4436(m, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto b
g:
	h = p + 16
	i = 8651989
	q = 11
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if r == s {
		goto k
	}
	u = r - s
l:
	if u == 0 {
		goto i
	}
	goto h
k:
	j = 1
	t = q - j
	if t != 0 {
		h = h + j
		i = i + j
		q = t
		goto j
	}
	u = 0
	goto l
}
func Fn22912(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, u, l, c, v, w, x, y, z, A, B, n, C, D int32
	var E, o, F, p, G, H, I, J, K, L, f, q, g, h, i, e int32
	var r, j, k, N int32
	_, _ = C, G
	s = m.G0
	d = s - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-8)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn22913(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if o == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	I = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto i
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if base.B2i32(f == 0)|base.B2i32(f != q) != 0 {
		j = f
		k = q
		goto c
	}
	g = c + 33
	h = 8971416
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto c
	}
	r = 1
	if e == i {
		g = g + r
		h = h + r
		goto j
	}
	j = e
	k = i
c:
	if j-k != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn691(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	m.StepsLeft = b - 1
	Fn4525(m, 0, 8754695, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[128]))
	n = 0
	m.StepsLeft = b - 1
	C = Fn547(m, B, n, 8582846, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	F = *(*int32)(unsafe.Add(a, _consts[128]))
	p = 0
	m.StepsLeft = b - 1
	G = Fn547(m, F, p, 8489889, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	L = K | 16
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	m.StepsLeft = b - 1
	Fn22902(m, c, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22940(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, v, c, d, k, l, n, w, x, y, z, f, o, p, q, e int32
	var A, B, C, D, E, F, G, H, I, r, s, g, t, h, u, J int32
	var i, K int32
	var L int64
	_ = y
	j = 0
	v = m.G0
	c = v - 192
	m.G0 = c
	d = l0 + 8
	k = j
	l = -1
	n = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 1 {
		goto c
	}
	q = k
	e = n
d:
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = e
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = F & 251
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(G)
	m.StepsLeft = b - 1
	Fn4510(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	x = w | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	y = 57623760
	z = *(*int32)(unsafe.Add(a, _consts[129]))
	f = c + 16
	*(*int32)(unsafe.Add(a, _consts[129])) = f
	o = c + 12
	p = 0
	if 0|base.B2i32(o == p) == p {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = 0
	e = z
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	goto g
a:
	I = int32(m.ExcTag)
	L = int64(m.ExcVals[0])
	m.ExcPending = 0
	if I == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	m.StepsLeft = b
	return 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	B = Fn12279(m, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = D & 251
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	m.G0 = c + 192
	m.StepsLeft = b
	return B
h:
	r = int32(L)
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	t = c + 12
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(u == h)|base.B2i32(t == h) == h {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i == 0 {
		goto l
	}
	k = s
	l = i
	n = e
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J == t {
		goto m
	}
	i = 0
n:
	goto k
m:
	i = u
	goto n
l:
	m.StepsLeft = b - 1
	Fn24344(m, g, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, i, j, o, g, c, p, q, r, s, e, t, k, u, d int32
	var v, w, l, x, n, y int32
	h = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto f
	}
	i = f - 1
	j = i + l1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if o != 47 {
		f = i
		goto e
	}
	g = j
g:
	if g == 0 {
		goto c
	}
	c = g - l1
	if c == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+84)))
	if p&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	e = Fn5034(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	k = e + 16
	if c != 0 {
		goto i
	}
j:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(c+k))) = uint8(u)
	d = e
k:
	m.StepsLeft = a - 1
	v = Fn4604(m, l0+80, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	n = x - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4986(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	if v != 0 {
		h = c
		goto d
	}
c:
	m.StepsLeft = a
	return
f:
	g = 0
	goto g
h:
	q = *(*int32)(unsafe.Add(b, _consts[130]))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = r
		goto k
	}
a:
	m.StepsLeft = a
	return
i:
	base.MemoryCopy(m, k, l1, c)
	goto j
l:
	m.StepsLeft = a - 1
	Fn24569(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn23075(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, e, p, q, d, r, f, s, t, u, v, g int32
	var w, h, x, i, y, j, z, A int32
	_, _ = s, z
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn730(m, l, 8627461, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = *(*int32)(unsafe.Add(a, uint32(e-q)))
	if d == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch u - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	y = *(*int32)(unsafe.Add(a, _consts[132]))
	j = 0
	m.StepsLeft = b - 1
	z = Fn547(m, y, j, 8783914, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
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
	r = *(*int32)(unsafe.Add(a, _consts[131]))
	f = 0
	m.StepsLeft = b - 1
	s = Fn547(m, r, f, 8461540, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
d:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	if x&96 != 0 {
		goto g
	}
	i = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
f:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	if w&32 != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	if v&64 != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
k:
	g = 3
	goto l
i:
	h = 3
	goto j
g:
	i = 2
	goto h
}
func Fn23166(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, g, l, n, o, p, c, h, i, j, q, r, s, t, d int32
	var u, e, v, w, x, y, z int32
	_ = s
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	if k&1 != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	g = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = g
	if f <= 0 {
		goto g
	}
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[134])) = 0
	c = 0
	*(*int32)(unsafe.Add(a, _consts[135])) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = base.B2i32(h == c)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if j == c {
		e = i
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+170)))
	if q&240 != 0 {
		goto h
	}
d:
	m.StepsLeft = b - 1
	s = Fn3174(m, j, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	e = base.B2i32(base.B2i32(h == d)|u&15728640 != d)
c:
	if e == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if v&1 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	x = Fn4614(m, 57653052, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn23164(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
g:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	o = Fn4614(m, 57653052, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto e
	}
	goto a
b:
	m.StepsLeft = b
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		e = i
		goto c
	}
	goto d
	goto d
}
func Fn23392(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, H, c, k, I, J, l, K, n, L, o, N, p, g, O, q int32
	var r, d, P, s, t, h, i, u, v, Q, R, w, e, x, f, y int32
	var S, z, A, B, C, T, D, E, F, G, U int32
	j = 0
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(H-16)))
	if c == j {
		goto f
	}
	n = 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L != n {
		goto g
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O != 8 {
		goto c
	}
	q = 2
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	d = *(*int32)(unsafe.Add(b, uint32(r)+16))
	if c != d {
		goto h
	}
	z = r
i:
	A = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if 0 <= A {
		goto j
	}
	B = 3
k:
	if uint32(A) <= 1073741823 {
		goto l
	}
	C = B
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = C
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, _consts[15]))
	if k != 0 {
		goto n
	}
o:
	l = 0
	m.StepsLeft = a - 1
	Fn4525(m, l, 8462118, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	I = *(*int32)(unsafe.Add(b, uint32(k)+16))
	J = *(*int32)(unsafe.Add(b, _consts[137]))
	if I == J {
		goto d
	}
	goto o
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn693(m, F, G, D, 0, E)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
g:
	o = 1
	m.StepsLeft = a - 1
	Fn692(m, o, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	D = p
	E = j
	F = n
	G = p
	goto e
c:
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	D = T + 16
	E = g
	F = 3
	G = 1
	goto e
h:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if P&1 != 0 {
		goto p
	}
	w = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(w)+8))
	x = base.B2i32(e == c)
	if e == c {
		f = x
		goto b
	}
	if e != 0 {
		w = e
		goto q
	}
	f = x
b:
	y = f
r:
	if y == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)))
	z = S
	goto i
p:
	s = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if s == 0 {
		goto s
	}
	t = s + 1
	h = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t - 1
	u = 0
	v = base.B2i32(i != u)
	if i == u {
		f = v
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+h)))
	if R != c {
		t = i
		h = h + 4
		goto t
	}
	f = v
	goto b
s:
	y = 0
	goto r
j:
	B = q
	goto k
l:
	C = q
	goto m
}
func Fn23396(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, c, g, n, o, h, p, q, r, s, e, f int32
	var t, u, v, w, x, y, z, A, B, C int32
	_ = B
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10715036
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn691(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4525(m, h, 8462118, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[137]))
	if n == o {
		goto a
	}
	goto g
e:
	m.StepsLeft = b - 1
	r = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	e = 0
	f = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(t) <= uint32(f) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+288))
	v = *(*int32)(unsafe.Add(a, uint32(u+e)))
	m.StepsLeft = b - 1
	Fn23207(m, v, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+288))
	z = *(*int32)(unsafe.Add(a, uint32(y+e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	B = Fn4592(m, x, A, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = e + 4
	f = f + 1
	goto h
}
func Fn23408(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, e, v, f, l, n, w int32
	var g, c, d, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = k + 16
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4525(m, j, 8462118, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn5034(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(y)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn23486(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, v, k, e, w, f, l, n int32
	var x, g, c, d, y, o, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	e = k + 16
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4525(m, j, 8462118, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn5034(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(z)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn23511(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, e, v, f, l, n, w int32
	var g, c, d, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = k + 16
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn691(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[15]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4525(m, j, 8462118, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn5034(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(y)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn23642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, d, k, f, l, n, o, p, q, g, r, h, i, s, c int32
	j = m.G0
	e = 16
	d = j - e
	m.G0 = d
	if l5 != e {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[140])))
	if k&1 == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4525(m, f, 8608237, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	n = *(*int32)(unsafe.Add(b, _consts[138]))
	if n == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[141])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn23580(m, 8441477)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn23582(m, 2, 8664401)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = -1
	goto a
d:
	m.StepsLeft = a - 1
	g = Fn24826(m, l1+16, 57525936)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(b, _consts[142])))
	if r&1 == 0 {
		goto e
	}
	h = -1
	if l5 == 8 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	if l5 == 16 {
		goto g
	}
	i = 1
h:
	m.StepsLeft = a - 1
	Fn24281(m, 0, i, 8745230, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = h
	goto a
e:
	*(*int32)(unsafe.Add(b, _consts[139])) = g
	c = 0
	goto a
g:
	i = 2
	goto h
}
func Fn23644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, d, i, f, j, k, l, n, o, p, q, g, r, s, c int32
	h = m.G0
	e = 16
	d = h - e
	m.G0 = d
	if l5 != e {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[140])))
	if i&1 == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4525(m, f, 8608237, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	k = *(*int32)(unsafe.Add(b, _consts[138]))
	if k == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[141])))
	if n&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn23580(m, 8441477)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn23582(m, 2, 8664401)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = -1
	goto a
d:
	if l1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	q = Fn24556(m, l1+16)
	b = m.M
	a = m.StepsLeft
	if p == q {
		goto e
	}
	g = -1
	if l5 == 8 {
		c = g
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r
	m.StepsLeft = a - 1
	Fn24281(m, 0, 2, 8501155, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = g
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	c = 0
	goto a
}
func Fn23960(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, s, f, t, g, c, h, u, i, j, k, l, v, w, x, y int32
	var n, z, A, d, B, o, C, p, D, q, E, F, G, r, H, I int32
	_ = F
	e = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != e {
		goto b
	}
	c = l0 + 48
	h = 9
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == h {
		goto c
	}
	i = 14
	j = h
	k = c
	l = 1
d:
	m.StepsLeft = a - 1
	Fn693(m, j, l, 0, i, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = *(*int32)(unsafe.Add(b, _consts[16]))
	y = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	n = Fn101(m, w, 8617313, x, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	f = 1
	m.StepsLeft = a - 1
	Fn692(m, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(n)+88))
	m.StepsLeft = a - 1
	d = Fn5329(m, 15598, 15599, A, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(p))) = D + 1
	m.StepsLeft = a - 1
	q = Fn23872(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn23955(m, l0, l1, q, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
g:
	o = 0
	m.StepsLeft = a - 1
	Fn4525(m, o, 8551284, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	F = Fn5319(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn4525(m, r, 8543482, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn24081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, c, h, r, i, e, f, s, l, t, n, o, u, v int32
	var g, w, x, y, z, p int32
	var q int64
	j = l2
	d = l0 + 8
	if l4 != 0 {
		goto c
	}
	k = 1
d:
	if k != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn24568(m, 52)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	r = Fn24556(m, l4)
	b = m.M
	a = m.StepsLeft
	i = r + 1
	m.StepsLeft = a - 1
	e = Fn24568(m, i)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(e == h)|base.B2i32(i == h) == h {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e == 0 {
		goto h
	}
	q = 0
	*(*int64)(unsafe.Add(b, uint32(c)+28)) = q
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(j)
	f = c + 40
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = q
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+36)) = uint8(s)
	m.StepsLeft = a - 1
	l = Fn23985(m, l0, l1, 15651, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	o = Fn24556(m, n)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn24569(m, u)
	b = m.M
	a = m.StepsLeft
	v = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn24569(m, v)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	g = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if g != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn24079(m, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn24569(m, c)
	b = m.M
	a = m.StepsLeft
	p = 0
n:
	m.StepsLeft = a
	return p
c:
	k = base.B2i32(l1 == 0) | base.B2i32(uint32((j-260)&65535) < 65533)
	goto d
e:
	if d != 0 {
		goto o
	}
p:
	m.StepsLeft = a
	return 0
o:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 18
	goto p
a:
	if d != 0 {
		goto q
	}
r:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, e, l4, i)
	goto g
h:
	m.StepsLeft = a - 1
	Fn24569(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
b:
	m.StepsLeft = a
	return 0
i:
	p = l
	goto n
j:
	base.MemoryFill(m, n, int32(0), o)
	goto k
l:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if w == 1 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	Fn24569(m, g)
	b = m.M
	a = m.StepsLeft
	goto m
s:
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	Fn24569(m, x)
	b = m.M
	a = m.StepsLeft
	goto t
q:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 14
	goto r
}
func Fn24237(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, j, k, d, u, v, w, x, y, z, A int32
	var l, e, B, f, n, C, D, g, E, F, h, o int32
	var G, i int64
	p = m.G0
	c = p - 96
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 92
	m.StepsLeft = b - 1
	r = Fn730(m, q, 8495876, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = t - 32
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn4529(m, 8461934, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	v = Fn24206(m, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if 65536 <= uint32(x) {
		goto h
	}
	G = int64(*(*int32)(unsafe.Add(a, uint32(c)+92)))
	m.StepsLeft = b - 1
	z = Fn24062(m, d, G, 0, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	i = int64(*(*int32)(unsafe.Add(a, uint32(c)+92)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+84))
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	B = m.G0
	f = B - 16
	m.G0 = f
	m.StepsLeft = b - 1
	n = Fn24165(m, d, i, f+12, 64)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C != e {
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn24543(m, n, l, e)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto c
	}
	h = 1
d:
	m.G0 = f + 16
	if h != 0 {
		goto j
	}
	o = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn700(m, 2, 8501877, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	if e != 0 {
		m.StepsLeft = b - 1
		F = Fn24166(m, d, i, l, e)
		a = m.M
		b = m.StepsLeft
		h = base.B2i32(F == 0)
		goto d
	}
	g = 0
	m.StepsLeft = b - 1
	E = Fn24166(m, d, i, g, g)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(E == g)
	goto d
j:
	o = 3
	goto k
}
func Fn24239(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, C, D, q, r, d, E, F, G, H, I, s, j int32
	var k, J, t, K, h, i, L, N, u, l, e, n, g, O, o, P int32
	var v, w, p, f, x int32
	var Q, y int64
	z = m.G0
	c = z - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 92
	m.StepsLeft = b - 1
	B = Fn730(m, A, 8617510, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == -1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = D - 32
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4529(m, 8461934, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	F = Fn24206(m, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto c
	}
	Q = int64(*(*int32)(unsafe.Add(a, uint32(c)+92)))
	m.StepsLeft = b - 1
	H = Fn24062(m, d, Q, 0, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		goto i
	}
	y = int64(*(*int32)(unsafe.Add(a, uint32(c)+92)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+80))
	k = 0
	m.StepsLeft = b - 1
	J = Fn24054(m, d, y, k, k)
	a = m.M
	b = m.StepsLeft
	if J == k {
		p = -1
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if t&2 != 0 {
		goto j
	}
	if t&8 != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+64))
	h = K + base.I32_wrap_i64(y)<<4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+72))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	u = L
	l = N
m:
	e = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(s == l)&base.B2i32(j == u) == 0 {
		goto n
	}
	o = 0
	if e == o {
		p = o
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	v = P & -17
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = j
	*(*uint8)(unsafe.Add(a, uint32(e+9))) = uint8(l)
	p = o
d:
	f = p
a:
	if f != 0 {
		goto p
	}
	x = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d != 0 {
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 25, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto a
k:
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 34, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto a
l:
	u = -2118778880
	l = 3
	goto m
n:
	if e != 0 {
		g = e
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn24048(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	if n != 0 {
		g = n
		goto e
	}
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	f = -1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = j
	*(*uint8)(unsafe.Add(a, uint32(g+9))) = uint8(s)
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O | 16
	f = 0
	goto a
o:
	m.StepsLeft = b - 1
	Fn24050(m, e)
	a = m.M
	b = m.StepsLeft
	w = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	f = w
	goto a
p:
	x = 2
	goto q
}
func Fn24248(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, C, D, E, l, n, d, F, G, H, I, J int32
	var K, e, L, N, O, o, P, p, q, Q, g, i, R, r, S, T int32
	var s, j, f, t, U, u, h, v, w int32
	var k, x, V int64
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	m.StepsLeft = b - 1
	A = Fn730(m, z, 8617499, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = E - 32
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn4529(m, 8461934, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn705(m, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	G = Fn24206(m, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	k = Fn24139(m, d, I, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k < 0 {
		goto j
	}
	x = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	K = m.G0
	e = K - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	m.StepsLeft = b - 1
	L = Fn24055(m, x, e+4, d+8)
	a = m.M
	b = m.StepsLeft
	if L < 0 {
		goto k
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	o = 0
	m.StepsLeft = b - 1
	P = Fn24054(m, d, k, o, o)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto l
	}
	u = -1
m:
	h = u
c:
	v = h
n:
	m.G0 = e + 16
	if v != 0 {
		goto o
	}
	w = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d != 0 {
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	v = -1
	goto n
l:
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if p&2 != 0 {
		goto q
	}
	if p&8 != 0 {
		goto r
	}
	q = e + 8
	Q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	g = Q + base.I32_wrap_i64(k)<<4
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto d
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i)+92)))
	if R != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r != 0 {
		goto s
	}
t:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if T != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 28, 0)
	a = m.M
	b = m.StepsLeft
	h = -1
	goto c
q:
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 25, 0)
	a = m.M
	b = m.StepsLeft
	h = -1
	goto c
r:
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 34, 0)
	a = m.M
	b = m.StepsLeft
	h = -1
	goto c
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s != 0 {
		f = s
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn24048(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	if j != 0 {
		f = j
		goto e
	}
	m.StepsLeft = b - 1
	Fn23970(m, d+8, 14, 0)
	a = m.M
	b = m.StepsLeft
	h = -1
	goto c
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if S&64 != 0 {
		goto d
	}
	goto t
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(N)
	if q != 0 {
		goto u
	}
	t = 0
v:
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(t)
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U | 32
	u = 0
	goto m
u:
	V = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = V
	t = 1
	goto v
o:
	w = 2
	goto p
}
func Fn24412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, s, t, u, e, l, c, f, g, n int32
	var o, v, h, p, q, r int64
	i = 0
	o = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = v + base.I64_extend_i32_s(j-k)
	if base.B2i32(base.B2i32(o == 0) == i)&base.B2i32(o <= h) == i {
		goto b
	}
	e = j
	l = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h + base.I64_extend_i32_s(l-e)
	m.StepsLeft = b
	return -1
d:
	p = h + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if q == 0 {
		g = f
		goto a
	}
	r = q - p
	if base.I64_extend_i32_s(f-c) <= r {
		g = f
		goto a
	}
	g = c + base.I32_wrap_i64(r)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = p + base.I64_extend_i32_s(n-c)
	if uint32(c) <= uint32(n) {
		goto e
	}
f:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b - 1
	d = Fn24498(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if 0 <= d {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = t
	l = u
	goto c
g:
	m.StepsLeft = b
	return 0
e:
	*(*uint8)(unsafe.Add(a, uint32(c-1))) = uint8(d)
	goto f
}
func Fn24424(m *base.Module, l0 int32) int64 {
	j := m.StepsLeft
	a := m.M
	var z, e, b, aZ, k, l, A, Y, n, Z, B, f, C, D, aa, ab int32
	var ac, E, ad, c, a0, ae, h, i, F, G, af, ag, ah, H, ai, aj int32
	var I, J, K, L, a1, ak, al, a2, o, p, q, r, a3, am, an, a4 int32
	var d, ao, ap, aq, s, ar, a5, t, N, as, a6, u, O, at, a7, v int32
	var au, g, av, aw, P, ax, Q, ay, az, w, a8, R, aA, aB, aC, aD int32
	var aE, x, a9, aF, aG, ba, aH, S int32
	var aI, y, T, aJ, aK, U, aL, bb, bc, bd, aM, aN, aO, be, aP, aQ int64
	var aR, aS, V, aT, W, aU, aV, X, aW, aX, bf, bg, bh, bi, bj, bk int64
	var aY int64
	z = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	aZ = m.G0
	k = aZ - 16
	m.G0 = k
	aI = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 12 <= uint32(l) {
		goto f
	}
	B = l
	y = aI
g:
	f = k + 12
	if uint64(y-2) <= 136 {
		goto h
	}
	T = y - 100
	aJ = 400
	aK = base.I64_div_s(T, aJ)
	U = T - aK*aJ
	ad = base.I32_wrap_i64(U)
	if U < 0 {
		goto i
	}
	c = ad
j:
	if c != 0 {
		goto k
	}
	F = z
	G = 1
l:
	if f != 0 {
		H = G
		ai = F
		aj = z
		goto a
	}
	I = G
	J = F
	K = z
b:
	aL = T*31536000 + base.I64_extend_i32_s(K+(J*24+(base.I32_wrap_i64(U>>63)+base.I32_wrap_i64(aK))*97)-I)*86400 + 946771200
m:
	L = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[143])))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a1 != 0 {
		goto n
	}
	ak = L
o:
	if 1 < B {
		goto p
	}
	al = L
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	bc = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = k + 16
	o = e + -16
	p = e + -12
	q = e + -52
	r = e + -8
	if o != 0 {
		goto r
	}
s:
	if p != 0 {
		goto t
	}
u:
	if q != 0 {
		goto v
	}
w:
	if r != 0 {
		goto x
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an != a4 {
		goto z
	}
	aM = 0
A:
	if 0 <= an {
		goto B
	}
	aN = 0
C:
	aO = bd + (aL + base.I64_extend_i32_s(al) + base.I64_extend_i32_s(a2-1)*86400 + bb*3600 + bc*60) - (aN + base.I64_extend_i32_s(am))
	if o != 0 {
		goto D
	}
E:
	if p != 0 {
		goto F
	}
G:
	if q != 0 {
		goto H
	}
I:
	if r != 0 {
		goto J
	}
K:
	be = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	aP = aO + be
	d = e + -48
	ao = 0
	ap = -1
	if uint64(aP-67908586878892801) < 18310926899920143615 {
		S = ap
		goto c
	}
	aQ = aP - 951868800
	aR = 86400
	aS = base.I64_div_s(aQ, aR)
	V = aQ - aS*aR
	aT = 63
	W = V>>(uint(aT)%64) + aS
	aU = 146097
	aV = base.I64_div_s(W, aU)
	X = W - aV*aU
	aq = base.I32_wrap_i64(X)
	if X < 0 {
		goto L
	}
	s = aq
M:
	ar = 36524
	a5 = base.I32_div_u_s(s, ar)
	if uint32(s-146096) < uint32(ar) {
		goto N
	}
	t = a5
O:
	N = t*-36524 + s
	as = 1461
	a6 = base.I32_div_s(N, as)
	if uint32(N-36525) < uint32(as) {
		goto P
	}
	u = a6
Q:
	O = u*-1461 + N
	at = 365
	a7 = base.I32_div_s(O, at)
	if uint32(O-1460) < uint32(at) {
		goto R
	}
	v = a7
S:
	au = 31
	g = v*-365 + O
	if au <= g {
		goto T
	}
	az = g
	w = ao
U:
	a8 = base.B2i32(9 < uint32(w))
	aW = (X>>(uint(aT)%64)+aV)*400 + base.I64_extend_i32_s(u<<2+t*100+v) + base.I64_extend_i32_u(a8)
	if uint64(aW-2147483548) < 18446744069414584320 {
		S = ap
		goto c
	}
	R = 0
	aA = 306
	if g < aA {
		goto V
	}
	aB = g - aA
W:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	aX = base.I64_rem_s(W+3, int64(7))
	aC = base.I32_wrap_i64(aX)
	if aX < 0 {
		goto X
	}
	aD = aC
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az + 1
	aE = base.I32_wrap_i64(V)
	if V < 0 {
		goto Z
	}
	x = aE
aa:
	a9 = base.I32_div_u_s(x, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aW) + 100
	aF = 60
	aG = base.I32_div_u_s(x, aF)
	ba = base.I32_rem_u_s(aG, aF)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ba
	if 9 < uint32(w) {
		goto ab
	}
	aH = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH + w
	*(*int32)(unsafe.Add(a, uint32(d))) = x - aG*60
	S = 0
c:
	if 0 <= S {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 61
	aY = -1
ae:
	m.G0 = b - -64
	m.StepsLeft = j
	return aY
f:
	A = 12
	Y = base.I32_div_s(l, A)
	n = l - Y*A
	if n < 0 {
		goto af
	}
	Z = n
ag:
	B = Z
	y = base.I64_extend_i32_s(Y+n>>31) + aI
	goto g
af:
	Z = n + A
	goto ag
h:
	C = base.I32_wrap_i64(y)
	D = (C - 68) >> 2
	if C&3 == 0 {
		goto ah
	}
	if f == 0 {
		E = D
		goto d
	}
	ab = D
	ac = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	E = ab
d:
	aL = base.I64_extend_i32_s(C*31536000 + E*86400 + 2087447296)
	goto m
ah:
	aa = D - 1
	if f == 0 {
		E = aa
		goto d
	}
	ab = aa
	ac = 1
	goto ai
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = H
	J = ai
	K = aj
	goto b
aj:
	af = int32(uint32(i) >> 2)
	ag = 0
	ah = base.B2i32(i&3 == ag)
	if f == ag {
		I = ah
		J = h
		K = af
		goto b
	}
	H = ah
	ai = h
	aj = af
	goto a
i:
	c = ad + 400
	goto j
k:
	if 200 <= c {
		goto ak
	}
	a0 = base.B2i32(99 < c)
	if 99 < c {
		goto al
	}
	ae = c
am:
	h = a0
	i = ae
e:
	if i != 0 {
		goto aj
	}
	F = h
	G = 0
	goto l
ak:
	if !(300 <= uint32(c)) {
		h = 2
		i = c - 200
		goto e
	}
	h = 3
	i = c - 300
	goto e
al:
	ae = c - 100
	goto am
n:
	ak = L + 86400
	goto o
p:
	al = ak
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 56377014
	goto y
z:
	aM = base.I64_extend_i32_s(a3 - am)
	goto A
B:
	aN = aM
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(r))) = 56377014
	goto K
L:
	s = aq + 146097
	goto M
N:
	t = 3
	goto O
P:
	u = 24
	goto Q
R:
	v = 3
	goto S
T:
	av = g
	aw = au
	P = ao
an:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	ax = P + 1
	Q = av - aw
	ay = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[144]))))
	if ay <= Q {
		av = Q
		aw = ay
		P = ax
		goto an
	}
	az = Q
	w = ax
	goto U
V:
	aB = g + base.B2i32(v == R)&(base.B2i32(t == R)|base.B2i32(u != R)) + 59
	goto W
X:
	aD = aC + 7
	goto Y
Z:
	x = aE + 86400
	goto aa
ab:
	aH = -10
	goto ac
ad:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	aY = aO
	goto ae
}
func Fn24465(m *base.Module, l0 float32) float32 {
	a := m.M
	var c int32
	var d, e, f float32
	var k, l, g, h, i, b, n, o float64
	var j, p int64
	c = int32(uint32(base.I32_reinterpret_f32(l0))>>20) & 2047
	if uint32(c) < 1067 {
		goto a
	}
	if base.F32_eq(l0, math.Float32frombits(uint32(0xff800000))) != 0 {
		f = float32(0)
		goto b
	}
	if 2040 <= uint32(c) {
		goto c
	}
	if base.F32_gt(l0, float32(88.72283)) != 0 {
		goto d
	}
	if base.F32_lt(l0, float32(-103.97208)) == 0 {
		goto a
	}
	e = float32(2.524355e-29)
	return base.F32_mul(e, e)
b:
	return f
a:
	k = *(*float64)(unsafe.Add(a, _consts[145]))
	l = *(*float64)(unsafe.Add(a, _consts[146]))
	g = base.F64_mul(l, base.F64_promote_f32(l0))
	h = *(*float64)(unsafe.Add(a, _consts[147]))
	i = base.F64_add(g, h)
	b = base.F64_sub(g, base.F64_sub(i, h))
	n = *(*float64)(unsafe.Add(a, _consts[148]))
	o = *(*float64)(unsafe.Add(a, _consts[149]))
	j = base.I64_reinterpret_f64(i)
	p = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)&31<<3)+uint32(_consts[150])))
	f = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(k, b), n), base.F64_mul(b, b)), base.F64_add(base.F64_mul(o, b), float64(1))), base.F64_reinterpret_i64(j<<47+p)))
	goto b
c:
	return base.F32_add(l0, l0)
d:
	d = float32(1.5845633e+29)
	return base.F32_mul(d, d)
}
func Fn24488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, k, c int32
	a = l1
	if l0 == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	c = k
a:
	return c
b:
	return 0
c:
	if uint32(a) <= 127 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[82]))
	if f != 0 {
		goto f
	}
	g = 74433188
	*(*int32)(unsafe.Add(b, _consts[82])) = g
	h = g
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto h
	}
	if uint32(a) <= 2047 {
		goto i
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto j
	}
	if uint32(a-65536) <= 1048575 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, _consts[28])) = 25
	k = -1
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	h = f
	goto g
h:
	if a&-128 != 57216 {
		goto l
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
i:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
j:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
k:
	d = 63
	e = 128
	s = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
	t = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
	u = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
	v = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	c = 4
	goto a
}
func Fn24575(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var d, e, f, g, h, a int32
	var b, i, c, j int64
	d = 1
	b = l1 & 9223372036854775807
	i = 9223090561878065152
	if b == i {
		goto b
	}
	e = base.B2i32(uint64(i) < uint64(b))
c:
	if e != 0 {
		a = d
		goto a
	}
	c = l3 & 9223372036854775807
	j = 9223090561878065152
	if c == j {
		goto d
	}
	f = base.B2i32(uint64(j) < uint64(c))
e:
	if f != 0 {
		a = d
		goto a
	}
	if l0|l2|(b|c) == 0 {
		goto f
	}
	if 0 <= l1&l3 {
		goto g
	}
	if l1 == l3 {
		goto h
	}
	h = base.B2i32(l3 < l1)
i:
	if h != 0 {
		goto j
	}
	a = base.B2i32(l0^l2|(l1^l3) != 0)
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	f = base.B2i32(l2 != 0)
	goto e
f:
	return 0
g:
	if l1 == l3 {
		goto k
	}
	g = base.B2i32(l1 < l3)
l:
	if g != 0 {
		goto m
	}
	return base.B2i32(l0^l2|(l1^l3) != 0)
k:
	g = base.B2i32(uint64(l0) < uint64(l2))
	goto l
m:
	return -1
h:
	h = base.B2i32(uint64(l2) < uint64(l0))
	goto i
j:
	return -1
}
func Fn24638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, j, k, d, l, n, o, c, p, q, r, s, e, t, u int32
	var v, w, x, y, z, A, f, B, g, C int32
	_, _ = q, v
	if l3 != 0 {
		goto c
	}
	if l4&132 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, l5)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524550, f, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	g = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 524550, g, g)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, l5)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	if l2 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(l2)+76))
	if n&4096 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721944)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8721944)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = a - 1
	Fn11757(m, 57, 786690, d, d)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8895(m, o, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = 0
	m.StepsLeft = a - 1
	t = Fn7178(m, 6007, l0, 8845496, c, l2, s, e, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn6331(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return base.B2i32(0 < t)
g:
	m.StepsLeft = a - 1
	q = Fn6331(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn24683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, i, j, k, l, n, o, p, g, h, d, q, r, s int32
	var t, u, v, w int32
	_ = i
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = l1
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != l2 {
		goto g
	}
	m.StepsLeft = a - 1
	i = Fn13820(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return l2
h:
	u = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[151])))
	if u == 255 {
		goto i
	}
	c = c + 1
	goto f
b:
	m.StepsLeft = a - 1
	k = Fn13820(m, l0, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	g = o + p
	if n-g != 6 {
		goto d
	}
	h = 6
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != h {
		goto k
	}
l:
	if base.B2i32(uint32(h) <= uint32(d)) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l4
	m.StepsLeft = a
	return c
e:
	if e == 62 {
		goto b
	}
	if e != 47 {
		goto h
	}
	goto b
m:
	if int32(1)<<(uint(f)%32)&8388635 != 0 {
		goto b
	}
	goto e
g:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	f = e - 9
	if uint32(f) <= 23 {
		goto m
	}
	goto e
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l3
	m.StepsLeft = a
	return c
k:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g+d))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[152]))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[153]))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[152]))))
	if r == t {
		d = d + 1
		goto j
	}
	goto l
i:
	m.StepsLeft = a - 1
	v = Fn13820(m, l0, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l3
	m.StepsLeft = a
	return c
}
func Fn24779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, k, l, n, o, f, p, q, r, d, g, s, t, h int32
	var u, i, v, w, x, y int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	m.StepsLeft = b - 1
	Fn18197(m, e)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if n == 8 {
		goto c
	}
	f = 0
d:
	m.StepsLeft = b - 1
	p = Fn731(m, l, f, 8862327, c)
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
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	g = d - 32
	m.StepsLeft = b - 1
	Fn18197(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d-24)))
	if t == 0 {
		goto e
	}
	i = d - 28
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[114])) = v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < w {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d-l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = l0 + 16
	goto d
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4525(m, h, 8542287, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn18205(m, g, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn24780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, f, n, d, o, g, p, q, r, s, t, e, u, h int32
	var i, v, w, j, x, y, z, A, B, C, D int32
	_, _, _, _ = v, x, z, B
	k = l1
	l = m.G0
	c = l - 144
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn17080(m, 220)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.G0 = c + 144
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	d = c + 80
	o = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23198628
	g = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if g == 0 {
		goto e
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if q != 0 {
		goto f
	}
	s = 72
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 3
b:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23198628
	m.StepsLeft = b - 1
	e = Fn21520(m, f, l0, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+144)) = uint16(h)
	i = 23198628
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = i
	*(*uint16)(unsafe.Add(a, uint32(e)+80)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = 55480396
	m.StepsLeft = b - 1
	v = Fn17200(m, e+76, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = c + 12
	m.StepsLeft = b - 1
	x = Fn17200(m, e+140, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+212)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 17179869200
	m.StepsLeft = b - 1
	z = Fn17194(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn17194(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	goto d
e:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(p)
	goto b
f:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto b
}
func Fn24883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, o, h, p, i, d, q, j, f, r, k, l, n, e, s, c int32
	var g int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if a&4 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	k = 1
	if a&8 == 0 {
		e = k
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if l&32 != 0 {
		e = k
		goto d
	}
	n = int32(uint32(l)>>6) & 2
	if n == 0 {
		goto a
	}
	e = n
d:
	if a&2 == 0 {
		c = e
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if s&l2 != 0 {
		c = e
		goto b
	}
a:
	c = 0
b:
	return c
c:
	return g
e:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+140)))
	if o&4 == 0 {
		goto a
	}
	goto f
g:
	h = a & 2
	if h != 0 {
		goto h
	}
i:
	i = 1
	if a&i == 0 {
		goto j
	}
	if a&16 != 0 {
		g = i
		goto c
	}
	goto a
h:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if p&4 == 0 {
		goto a
	}
	goto i
j:
	d = 8256
	q = base.B2i32(a&d == d)
	if a&d == d {
		goto k
	}
	j = 4
l:
	if h|q != 0 {
		g = j
		goto c
	}
	f = 0
	if a&8 == f {
		c = f
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+144)))
	if r&2 == 0 {
		c = f
		goto b
	}
	g = 5
	goto c
k:
	j = 3
	goto l
}
