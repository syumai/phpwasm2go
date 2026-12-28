package p38

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p32"
	"unsafe"
)

func Fn36(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6404(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn37(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6405(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn54(m *base.Module) int32 {
	return 0
}
func Fn57(m *base.Module) int32 {
	return 1
}
func Fn58(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn59(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return 0
}
func Fn60(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return -1
}
func Fn61(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[0])) = 52
	return
}
func Fn62(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn63(m *base.Module, l0 int32) int32 {
	return -1
}
func Fn64(m *base.Module) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	return
}
func Fn91(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn96(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4257(m, l0, 11199688)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn99(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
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
func Fn107(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn106(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l0 + 128
}
func Fn124(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn4371(m, b, 8435469, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn139(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn113(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4547(m, l0+48)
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
func Fn161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	return b - c
}
func Fn181(m *base.Module, l0 int32) int32 {
	return l0 + 48
}
func Fn182(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn4371(m, b, 8501087, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn225(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4547(m, l0+48)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn230(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn208(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn234(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if c != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn6380(m, g+16, l1, l2)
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
func Fn259(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn261(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn260(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn261(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn325(m, l0, 0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = l1
	return 0
}
func Fn345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn386(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn389(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn410(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b - 1
	return
}
func Fn422(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6473(m, l0, 8563307)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn423(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6473(m, l0, 8564815)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn441(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn442(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn443(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn442(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn453(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn454(m, l0, l1, 8, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn457(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn454(m, l0, l1, 9, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn458(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn454(m, l0, l1, 2, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn470(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn471(m, l0, l1, 10)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn472(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn471(m, l0, l1, 8)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn473(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn471(m, l0, l1, 9)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn480(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn723(m, l1, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn490(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	return base.B2i32(a == 11201324)
}
func Fn491(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	return base.B2i32(a == 11201656)
}
func Fn497(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	_ = c
	b = 0
	m.StepsLeft = a - 1
	c = Fn498(m, b, 8572649, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn528(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[2]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn529(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[3]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn532(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[4]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn533(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 0
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	return -1
}
func Fn542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6356(m, l1, l2, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn593(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn592(m, l0+8)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, l0)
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
func Fn662(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6508(m, l0, l1, 8432555)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn663(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6508(m, l0, l1, 8432437)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn673(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn668(m, l0, 8389699, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn676(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn674(m, 64, c, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6511(m, l0, l1, l2, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6511(m, l0, l1, l2, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	e = Fn6224(m, d, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return e
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn817(m, l0, 8389375)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn816(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn817(m, l0, 8389375)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l2
}
func Fn832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, l, n, o, p, q, r, i, j, k, s int32
	c = l0
	d = l1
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
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	o = Fn6298(m, n)
	b = m.M
	a = m.StepsLeft
	if o == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	q = Fn6298(m, p)
	b = m.M
	a = m.StepsLeft
	if q == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn830(m, c+1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(r)
	i = c + 2
	j = d - 3
b:
	k = 1
	c = i + k
	d = j
	e = e + k
	goto c
f:
	m.StepsLeft = a
	return e
d:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(s)
	goto f
e:
	l = 32
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(l)
	i = c
	j = g
	goto b
a:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(h)
	i = c
	j = g
	goto b
}
func Fn840(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[5]))
	m.StepsLeft = a - 1
	m.T0[c].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3029(m, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3033(m, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return -1
}
func Fn914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn913(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn940(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	k := m.M
	var a, b, d, i, c, e, f, g int64
	var h, j int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 == 0 {
		goto b
	}
a:
	h = 9024464
c:
	i = int64(*(*int32)(unsafe.Add(k, uint32(h+base.I32_wrap_i64(l1)<<2))))
	c = 63
	e = a>>(uint(c)%64)&100 + a
	j = base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(c)%64)&400+b)&65535, int32(100))
	f = 7
	g = base.I64_rem_s(i+(l2+e+int64(uint64(e)>>2)-base.I64_extend_i32_u(j<<1))+6, f)
	return g>>(uint(c)%64)&f + g
b:
	d = 0
	if base.B2i32(b == d)|base.B2i32(a != d) != 0 {
		h = 9024400
		goto c
	}
	goto a
	goto a
}
func Fn942(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	n := m.M
	var a, b, d, k, c, e, f, g, h, i int64
	var j, l int32
	a = base.I64_rem_s(l0, int64(100))
	b = base.I64_rem_s(l0, int64(400))
	if l0&3 == 0 {
		goto a
	}
b:
	j = 9024464
c:
	k = int64(*(*int32)(unsafe.Add(n, uint32(j+base.I32_wrap_i64(l1)<<2))))
	c = 63
	e = a>>(uint(c)%64)&100 + a
	l = base.I32_div_u_s(base.I32_wrap_i64(b>>(uint(c)%64)&400+b)&65535, int32(100))
	f = 7
	g = base.I64_rem_s(k+(l2+e+int64(uint64(e)>>2)-base.I64_extend_i32_u(l<<1))+6, f)
	h = g>>(uint(c)%64)&f + g
	if h == 0 {
		goto d
	}
	i = h
e:
	return i
a:
	d = 0
	if base.B2i32(b == d)|base.B2i32(a != d) != 0 {
		j = 9024400
		goto c
	}
	goto b
d:
	i = 7
	goto e
}
func Fn955(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4880(m, 1, 224)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn959(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4880(m, 1, 104)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn960(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn4827(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn963(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4880(m, 1, 24)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn983(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn4371(m, b, 8513078, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1020(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	var c int32
	m.StepsLeft = a - 1
	b = Fn1021(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1086(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn929(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1091(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1092(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1093(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1092(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1085(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1098(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1097(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1099(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1097(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1102(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1101(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1103(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1101(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1110(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6426(m, l0, l1, 11202468)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1111(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6426(m, l0, l1, 11202472)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1112(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6427(m, l0, l1, 11202468)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1113(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6427(m, l0, l1, 11202472)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1118(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6429(m, l0, l1, 11202468)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1121(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6429(m, l0, l1, 11202472)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1129(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6431(m, l0, 8410554)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1131(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6431(m, l0, 8410601)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1132(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1133(m, l0, 8486123)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1134(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1133(m, l0, 8489109)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1148(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6432(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1150(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6432(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1215(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1216(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1217(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1216(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1230(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn1231(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4547(m, l0+48)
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
func Fn1240(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1241(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1242(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1241(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, b, c, f, i, r, k, O, x, P, s, Q, R, y, au, t int32
	var S, T, l, U, V, W, av, n, X, Y, Z, z, aa, A, B, ab int32
	var C, ac, D, o, ad, p, ae, E, u, af, ag, F, ah, q, ai, aj int32
	var G, v, ak, al, h, j, H, I, am, w, an, aw, J, ao, ap, aq int32
	var ax, d, e, g, K, ar, as, at, L int32
	N = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	if l1 == b {
		goto o
	}
	c = l1 - b
	switch N {
	case 0:
		goto p
	default:
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	d = b + 1
	e = ax
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	L = e
h:
	return L
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	L = 0
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l1 + 1
	goto d
i:
	ar = 2
	if K != 255 {
		goto v
	}
	as = ar
w:
	if K == 160 {
		goto x
	}
	at = as
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = at + b
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 4
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 3
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 1
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	L = 0
	goto h
z:
	if u == 255 {
		goto k
	}
	g = E
	goto b
A:
	if p != 255 {
		d = F
		e = p
		goto a
	}
	g = F
	goto b
u:
	h = l0 + b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((j+95)&255) <= 93 {
		goto B
	}
	switch j - 142 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	if base.B2i32(j == 160)|base.B2i32(j == 255) != 0 {
		goto c
	}
	d = b + 1
	e = j
	goto a
t:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	ai = 255
	if base.B2i32(31 <= uint32((q+127)&ai))&base.B2i32(28 < uint32((q+32)&ai)) == 0 {
		goto E
	}
	ak = b + 1
	al = base.I32_extend8_s(q)
	if base.B2i32(0 <= al)|base.B2i32(uint32((al+95)&255) < 63) != 0 {
		d = ak
		e = q
		goto a
	}
	g = ak
	goto b
r:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if uint32((p+95)&255) <= 93 {
		goto F
	}
	ag = 1
	F = b + ag
	ah = p - 142
	if base.B2i32(18 < uint32(ah))|base.B2i32(ag<<(uint(ah)%32)&262147 == 0) != 0 {
		goto A
	}
	g = F
	goto b
s:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if uint32((C+127)&255) <= 125 {
		goto G
	}
	d = b + 1
	e = C
	goto a
q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if uint32((z+127)&255) <= 125 {
		goto H
	}
	d = b + 1
	e = z
	goto a
p:
	f = l0 + b
	i = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	r = i & 255
	if 0 <= i {
		goto I
	}
	if uint32(i) <= 4294967233 {
		goto c
	}
	if uint32(i) <= 4294967263 {
		goto J
	}
	if uint32(i) <= 4294967279 {
		goto K
	}
	if uint32(i) <= 4294967284 {
		goto L
	}
	goto c
I:
	d = b + 1
	e = r
	goto a
J:
	if uint32(c) <= 1 {
		goto c
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -64 <= k {
		goto M
	}
	P = r << 6 & 1984
	if uint32(P) <= 127 {
		goto e
	}
	d = b + 2
	e = P | k&63
	goto a
M:
	if 0 <= k {
		x = 1
		goto l
	}
	if uint32(k) < 4294967234 {
		x = 2
		goto l
	}
	if uint32(k) < 4294967285 {
		goto N
	}
	O = 2
O:
	x = O
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + b
	goto d
N:
	O = 1
	goto O
K:
	if 3 <= uint32(c) {
		goto P
	}
	if c != 2 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	t = au
m:
	if base.B2i32(uint32((t+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(t)) != 0 {
		goto c
	}
	if uint32(c) < 3 {
		goto e
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if base.B2i32(0 <= S)|base.B2i32(uint32((S+62)&255) <= 50) != 0 {
		goto e
	}
	goto f
Q:
	T = b + 3
	if base.B2i32(uint32(y) < 55296)|base.B2i32(57343 < uint32(R)) != 0 {
		d = T
		e = y | Q&63
		goto a
	}
	g = T
	goto b
P:
	s = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < s {
		t = s
		goto m
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -64 <= Q {
		t = s
		goto m
	}
	R = r << 12 & 61440
	y = R | s&63<<6
	if 2047 < uint32(y) {
		goto Q
	}
	goto f
L:
	if 4 <= uint32(c) {
		goto R
	}
	if uint32(c) < 2 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	n = av
g:
	if base.B2i32(uint32((n+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(n)) != 0 {
		goto c
	}
	if c == 2 {
		goto e
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if base.B2i32(0 <= X)|base.B2i32(uint32((X+62)&255) <= 50) != 0 {
		goto e
	}
	if uint32(c) < 4 {
		goto f
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if base.B2i32(0 <= Y)|base.B2i32(uint32((Y+62)&255) <= 50) != 0 {
		goto f
	}
	goto j
S:
	Z = 63
	d = b + 4
	e = V&Z | U&Z<<6 | W
	goto a
R:
	l = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < l {
		n = l
		goto g
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -65 < U {
		n = l
		goto g
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if -64 <= V {
		n = l
		goto g
	}
	W = r<<18&1835008 | l&63<<12
	if 4293918719 < uint32(W-1114112) {
		goto S
	}
	goto j
H:
	aa = 1
	A = b + aa
	if uint32(c) <= uint32(aa) {
		g = A
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+l0))))
	ab = 255
	if base.B2i32(63 <= uint32((B+-64)&ab))&base.B2i32(93 < uint32((B+95)&ab)) != 0 {
		g = A
		goto b
	}
	d = b + 2
	e = z<<8 | B
	goto a
G:
	ac = 1
	D = b + ac
	if uint32(c) <= uint32(ac) {
		g = D
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(D+l0))))
	ad = 255
	if base.B2i32(63 <= uint32((o+-64)&ad))&base.B2i32(93 < uint32((o+95)&ad)) == 0 {
		goto T
	}
	if base.B2i32(o == 128)|base.B2i32(o == 255) == 0 {
		g = D
		goto b
	}
	goto e
T:
	d = b + 2
	e = C<<8 | o
	goto a
F:
	ae = 1
	E = b + ae
	if uint32(c) <= uint32(ae) {
		g = E
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(E+l0))))
	if uint32((u+95)&255) <= 93 {
		goto U
	}
	af = u - 142
	if base.B2i32(18 < uint32(af))|base.B2i32(int32(1)<<(uint(af)%32)&262147 == 0) != 0 {
		goto z
	}
	goto k
U:
	d = b + 2
	e = p<<8 | u
	goto a
E:
	aj = 1
	G = b + aj
	if uint32(c) <= uint32(aj) {
		g = G
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(G+l0))))
	if base.B2i32(v == 127)|base.B2i32(188 < uint32((v+-64)&255)) == 0 {
		goto V
	}
	if uint32(v) <= 252 {
		g = G
		goto b
	}
	goto e
V:
	d = b + 2
	e = q<<8 | v
	goto a
B:
	if uint32(c) <= 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if 94 <= uint32((H+95)&255) {
		K = H
		goto i
	}
	d = b + 2
	e = j<<8 | H
	goto a
D:
	if 3 <= uint32(c) {
		goto W
	}
	if c != 2 {
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	J = aw
n:
	ao = 255
	ap = J & ao
	if base.B2i32(ap == 160)|base.B2i32(ap == ao) == 0 {
		goto c
	}
	if 3 <= uint32(c) {
		goto X
	}
Y:
	goto e
C:
	if uint32(c) <= 1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if 63 <= uint32((I+95)&255) {
		K = I
		goto i
	}
	d = b + 2
	e = I | 36352
	goto a
W:
	am = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h+am))))
	if uint32((w+am)&255) < 162 {
		J = w
		goto n
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if uint32((an+1)&255) < 162 {
		J = w
		goto n
	}
	d = b + 3
	e = w<<8 | an | 9371648
	goto a
X:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if base.B2i32(aq == 160)|base.B2i32(aq == 255) != 0 {
		goto f
	}
	goto Y
v:
	as = 1
	goto w
x:
	at = ar
	goto y
}
func Fn1258(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1259(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1262(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1259(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1273(m, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1275(m, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn1278(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4463(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1290(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1291(m, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b - 1
}
func Fn1293(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1291(m, 16)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b - 1
}
func Fn1296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e int32
	var f int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b & c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e&c | b&1
	return 0
}
func Fn1373(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6433(m, l0, l1, 11203140)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1375(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6433(m, l0, l1, 11207952)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1376(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6433(m, l0, l1, 11207944)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn1386(m, l0, l1, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn1386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1392(m, l0, l1, l2, l3, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1387(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1385(m, l0, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1417(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, s, t, e, f, u, k, g, l, c, d, v, n, w, x int32
	var o, h, p, i, q int32
	_, _ = r, s
	r = 11207956
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto d
	}
	e = j
e:
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(f+(u|e)<<2)))
	if k == -1 {
		goto a
	}
	g = k + f
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if l == l0 {
		i = g
		goto b
	}
	c = g
	d = l
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(v != e) != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != w {
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn6380(m, d+16, l0+16, n)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		i = c
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == -1 {
		goto a
	}
	h = o + f
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if p != l0 {
		c = h
		d = p
		goto f
	}
	i = h
b:
	q = i
g:
	m.StepsLeft = b
	return q
d:
	m.StepsLeft = b - 1
	s = Fn4386(m, l0)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = t
	goto e
a:
	q = 0
	goto g
}
func Fn1432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1431(m, l0, l1, l2, l3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1461(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6436(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1462(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6436(m, l0, l1, 16)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1463(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6436(m, l0, l1, 8)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1523(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1524(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var h, l, c, d, i, n, o, f, e, j, p, q, r, k, g int32
	h = 0
	l = m.G0
	c = l - 256
	m.G0 = c
	if l3-l1 == 1 {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = l0 + d
			if uint32(l2) <= uint32(i) {
				g = d
				break
			}
			n = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
			o = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
			if h == base.B2i32(n != o) {
				g = d
				break
			}
			d = d + 1
			continue
			break
		}
	} else {
		base.MemoryFill(m, c, int32(0), int32(256))
		f = l1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l3) <= uint32(f) {
				break
			}
			r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
			k = 1
			*(*uint8)(unsafe.Add(b, uint32(c+r))) = uint8(k)
			f = f + k
			continue
			break
		}
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			j = l0 + e
			if uint32(l2) <= uint32(j) {
				g = e
				break
			}
			p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
			q = int32(*(*uint8)(unsafe.Add(b, uint32(c+p))))
			if q != h {
				g = e
				break
			}
			e = e + 1
			continue
			break
		}
	}
	m.G0 = c + 256
	m.StepsLeft = a
	return g
}
func Fn1526(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1524(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1607(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1608(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1612(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1608(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1622(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1623(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1624(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1623(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1476(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1673(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1655(m, l0, 9216760)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn1674(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1655(m, l0, 9216848)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn1675(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1655(m, l0, 9216868)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn1676(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1655(m, l0, 9216960)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn1679(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, _consts[8])) = uint16(a)
	return a
}
func Fn1680(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(a)
	return
}
func Fn1683(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1685(m, l0, l1, 581)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1688(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1685(m, l0, l1, 582)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1690(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6438(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1696(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6439(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1704(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6438(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1705(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6439(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1722(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1724(m, l0, l1, 609, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1726(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1724(m, l0, l1, 609, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1727(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1724(m, l0, l1, 610, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1747(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1748(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1751(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1748(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1792(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4599(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1794(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4597(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1796(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4596(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1798(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1686(m, l0, l1, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1800(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1686(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1802(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4598(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1804(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0 - b
}
func Fn1805(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1806(m, l0, l1, -1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1808(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1809(m, l0, l1, 2, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1812(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn1809(m, l0, l1, b, b, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1813(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1806(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1814(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1809(m, l0, l1, 6, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1815(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1806(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1816(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn1809(m, l0, l1, 6, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1817(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1818(m, l0, l1, -1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1819(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1820(m, l0, l1, 2, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1822(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn1820(m, l0, l1, b, b, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1823(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1818(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1824(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1820(m, l0, l1, 6, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1825(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1818(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1826(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn1820(m, l0, l1, 6, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	return
}
func Fn1850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
}
func Fn1851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	return
}
func Fn1858(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1860(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn1922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	return 0
}
func Fn1929(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1930(m, 0, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1931(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn1930(m, 1, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn1959(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn1960(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return base.B2i32(b != -1)
}
func Fn1972(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn4371(m, b, 8511780, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2050(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2051(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2057(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2051(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, d, l, n, e, f, g, c, o, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(d == 0)|base.B2i32(d != l) != 0 {
		h = d
		i = l
		goto a
	}
	n = 1
	e = j + n
	f = k + n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c == 0 {
		h = c
		i = g
		goto a
	}
	o = 1
	if c == g {
		e = e + o
		f = f + o
		goto b
	}
	h = c
	i = g
a:
	m.StepsLeft = b
	return h - i
}
func Fn2071(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2072(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2074(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2072(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2090(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2091(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2092(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2091(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2093(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2091(m, l0, l1, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2101(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn77(m, d)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn2129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn1284(m, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return l2
}
func Fn2140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6404(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i := m.M
	var d, e, f, b, c, j, g int32
	var h int64
	d = 0
	if l1 == d {
		b = d
	} else {
		h = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l2)
		e = base.I32_wrap_i64(h)
		if uint32(l1|l2) < 65536 {
			b = e
		} else {
			if base.I32_wrap_i64(int64(uint64(h)>>32)) != 0 {
				f = -1
			} else {
				f = e
			}
			b = f
		}
	}
	m.StepsLeft = a - 1
	c = Fn6404(m, b)
	i = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		j = int32(*(*uint8)(unsafe.Add(i, uint32(c-4))))
		g = 0
		if base.B2i32(j&3 == g)|base.B2i32(b == g) != 0 {
		} else {
			base.MemoryFill(m, c, int32(0), b)
		}
	}
	m.StepsLeft = a
	return c
}
func Fn2142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6407(m, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2144(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6405(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2209(m, 0, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, d, b int32
	if l1 != 0 {
		goto a
	}
	b = l0
b:
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a - 1
	c = Fn2224(m, l0)
	a = m.StepsLeft
	d = m.ExcPending
	if d == 0 {
		b = c
		goto b
	}
	m.StepsLeft = a
	return 0
}
func Fn2235(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6445(m, l0, 8391302)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2236(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6445(m, l0, 8405268)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4884(m, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4885(m, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4889(m, l1, 1, l2, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4889(m, l1, l2, l3, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2260(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4827(m, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2267(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, _consts[9]))
	m.StepsLeft = a - 1
	d = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn2286(m *base.Module, l0 int32) {
	a := m.M
	if l0 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	} else {
	}
	return
}
func Fn2287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var C, c, b, o, p, D, E, F, f, q, G, H, r, I, J, K int32
	var g, h, L, N, s, O, t, u, P, v, Q, R, S, i, e, T int32
	var U, w, V, j, k, W, x, X, Y, y, Z, aa, z, ab, l, A int32
	var ac, ad, ae, B, n int32
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = C
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l2) <= uint32(c) {
		B = 0
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) <= 127 {
		goto f
	}
	if uint32(b) <= 2047 {
		goto g
	}
	if uint32(b) <= 65535 {
		goto h
	}
	if uint32(b) <= 1114111 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ab) < uint32(l+A) {
		goto k
	}
	if l != 0 {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad + ae
a:
	c = c + 4
	goto e
c:
	m.StepsLeft = d
	return n
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = B
	goto c
n:
	B = 15
	goto d
b:
	goto n
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(D) < uint32(p) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(E+o))) = uint8(b)
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(F) < uint32(f+2) {
		goto b
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + q
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(G+f))) = uint8(H)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + q
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(r+I))) = uint8(J)
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(K) < uint32(g+3) {
		goto b
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + h
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(L+g))) = uint8(N)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + h
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 63
	u = 128
	P = int32(uint32(b)>>6)&t | u
	*(*uint8)(unsafe.Add(a, uint32(s+O))) = uint8(P)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + h
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = b&t | u
	*(*uint8)(unsafe.Add(a, uint32(v+Q))) = uint8(R)
	goto a
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(S) < uint32(i+4) {
		goto b
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + e
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(T+i))) = uint8(U)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + e
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 63
	k = 128
	W = int32(uint32(b)>>12)&j | k
	*(*uint8)(unsafe.Add(a, uint32(w+V))) = uint8(W)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + e
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = int32(uint32(b)>>6)&j | k
	*(*uint8)(unsafe.Add(a, uint32(x+X))) = uint8(Y)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + e
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = b&j | k
	*(*uint8)(unsafe.Add(a, uint32(y+Z))) = uint8(aa)
	goto a
j:
	n = 1
	goto c
k:
	n = 15
	goto c
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ac+A, z, l)
	goto m
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 1
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, d, f, g, c, h, l, i, j int32
	e = 1
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(d) {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(c) <= 65535 {
		goto e
	}
	if uint32(f) < uint32(g+4) {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2319(m, l0, e, int32(uint32(c-65536)>>10)|55296)
	b = m.M
	a = m.StepsLeft
	h = c&1023 | 56320
f:
	m.StepsLeft = a - 1
	Fn2319(m, l0, e, h)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = l + 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	d = i
	goto c
b:
	m.StepsLeft = a
	return j
g:
	j = 15
	goto b
d:
	j = 0
	goto b
a:
	goto g
e:
	if uint32(g+2) <= uint32(f) {
		h = c
		goto f
	}
	goto a
	goto a
}
func Fn2320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, d, f, g, c, h, l, i, j int32
	e = 0
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(d) {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	if uint32(c) <= 65535 {
		goto e
	}
	if uint32(f) < uint32(g+4) {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2319(m, l0, e, int32(uint32(c-65536)>>10)|55296)
	b = m.M
	a = m.StepsLeft
	h = c&1023 | 56320
f:
	m.StepsLeft = a - 1
	Fn2319(m, l0, e, h)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = l + 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	d = i
	goto c
b:
	m.StepsLeft = a
	return j
g:
	j = 15
	goto b
d:
	j = 0
	goto b
a:
	goto g
e:
	if uint32(g+2) <= uint32(f) {
		h = c
		goto f
	}
	goto a
	goto a
}
func Fn2336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, u, k, e, l, v, n, o, w, p, f, g, x, q, h int32
	var r, y, s, z, b, c, t, i int32
	if uint32(l3) <= 127 {
		goto d
	}
	if uint32(l3) <= 2047 {
		goto e
	}
	if uint32(l3) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l3) {
		goto g
	}
	p = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+p) {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + g
	x = int32(uint32(l3)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + g
	h = 63
	r = 128
	y = int32(uint32(l3)>>12)&h | r
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(y)
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + g
	z = int32(uint32(l3)>>6)&h | r
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(z)
	b = p
	c = l3&h | -128
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(c)
	i = b
c:
	return base.I32_extend8_s(i)
a:
	i = 254
	goto c
d:
	b = 1
	c = l3
	goto b
e:
	j = 2
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(d+j) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	u = int32(uint32(l3)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(u)
	b = j
	c = l3&63 | -128
	goto b
f:
	k = 3
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(e+k) {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + l
	v = int32(uint32(l3)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(v)
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + l
	o = 63
	w = int32(uint32(l3)>>6)&o | 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(w)
	b = k
	c = l3&o | -128
	goto b
g:
	i = 255
	goto c
}
func Fn2338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return -1
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, b int32
	d = 1
	e = 254
	f = *(*int32)(unsafe.Add(c, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		b = e
		goto a
	}
	if uint32(l3) < 65536 {
		goto b
	}
	if uint32(l2) < uint32(f+4) {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn2362(m, d, l1, int32(uint32(l3-65536)>>10)|55296)
	c = m.M
	a = m.StepsLeft
	g = l3&1023 | 56320
	h = 4
c:
	m.StepsLeft = a - 1
	Fn2362(m, d, l1, g)
	c = m.M
	a = m.StepsLeft
	b = h
a:
	m.StepsLeft = a
	return base.I32_extend8_s(b)
b:
	g = l3
	h = 2
	goto c
}
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, e, f, g, h, b int32
	d = 0
	e = 254
	f = *(*int32)(unsafe.Add(c, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		b = e
		goto a
	}
	if uint32(l3) < 65536 {
		goto b
	}
	if uint32(l2) < uint32(f+4) {
		b = e
		goto a
	}
	m.StepsLeft = a - 1
	Fn2362(m, d, l1, int32(uint32(l3-65536)>>10)|55296)
	c = m.M
	a = m.StepsLeft
	g = l3&1023 | 56320
	h = 4
c:
	m.StepsLeft = a - 1
	Fn2362(m, d, l1, g)
	c = m.M
	a = m.StepsLeft
	b = h
a:
	m.StepsLeft = a
	return base.I32_extend8_s(b)
b:
	g = l3
	h = 2
	goto c
}
func Fn2379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var u, j, F, aS, G, H, aT, I, J, K, aU, aV, aW, q, L, l int32
	var r, N, O, v, aX, w, P, Q, R, aY, aZ, a0, S, T, a1, a2 int32
	var U, V, W, X, Y, Z, aa, ab, s, x, n, y, ac, b, c, g int32
	var d, k, f, a3, ad, ae, af, a4, a5, a6, ag, ah, ai, aj, z, ak int32
	var al, am, a7, a8, a9, an, A, ao, ap, aq, ba, bb, bc, ar, as, at int32
	var B, au, av, aw, bd, be, bf, ax, C, ay, az, aA, bg, bh, bi, aB int32
	var aC, aD, aE, bj, bk, bl, i, t, aF, aG, aH, aI, aJ, aK, bm, bn int32
	var bo, bp, aL, aM, aN, D, bq, aO, aP, aQ, o, p, E, aR, br, h int32
	u = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	F = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aS == F {
		goto o
	}
p:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto q
	}
	S = u
	T = u
r:
	X = j
	Y = S
	Z = q
	aa = T
	ab = 0
s:
	s = X
	x = ab
	n = Y
	y = Z
	ac = aa
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if x == 0 {
		goto t
	}
	i = s
	t = y
u:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(l2) <= uint32(i) {
		goto v
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -64 <= aG {
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aL = aG&63 | bp<<6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL
	aM = 1
	aN = i + aM
	D = t - aM
	if D != 0 {
		i = aN
		t = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bq+n<<2))) = aL
	aO = aN
	aP = D
x:
	s = aO
	x = 0
	y = aP
	goto i
a:
	m.StepsLeft = e
	return h
f:
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(br)
	h = 15
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR
	goto f
b:
	h = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	h = 15
	goto a
h:
	h = E
	goto a
o:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == G {
		E = F
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aT) < uint32(I+J) {
		goto f
	}
	K = I << 2
	if K != 0 {
		goto y
	}
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aV + aW
	goto p
y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aU+J<<2, H, K)
	goto z
k:
	X = V
	Y = l
	Z = W
	aa = r
	ab = 1
	goto s
A:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v&63 | a2<<6
	U = 1
	V = j + U
	W = q - U
	goto k
q:
	if uint32(l2) <= uint32(j) {
		goto B
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(l) {
		E = 15
		goto h
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if O == N {
		V = j
		W = q
		goto k
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(O) <= uint32(v) {
		goto C
	}
D:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(w)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == w {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(r) < uint32(Q+l) {
		aR = j
		goto j
	}
	R = Q << 2
	if R != 0 {
		goto E
	}
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aZ + a0
	S = l
	T = r
	goto r
B:
	L = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L
	h = L
	goto a
C:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(v) <= uint32(aX) {
		goto A
	}
	goto D
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aY+l<<2, P, R)
	goto F
d:
	s = p
	x = 1
	n = c
	y = o
	ac = g
	goto i
l:
	o = aQ
	p = b + 1
	goto d
t:
	b = s
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if !(uint32(b) < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		E = 0
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(c) {
		goto g
	}
	d = b + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = k & 255
	if 0 <= k {
		goto G
	}
	if uint32(k) <= 4294967263 {
		goto H
	}
	if uint32(k) <= 4294967279 {
		goto I
	}
	if uint32(k) <= 4294967284 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(aD+c) {
		goto g
	}
	aE = aD << 2
	if aE != 0 {
		goto K
	}
L:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bk + bl
	b = d
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a3+c<<2))) = f
	b = d
	goto c
H:
	if !(uint32(k) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 31
		ag = 1
		o = ag
		p = b + ag
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ae+c) {
		goto g
	}
	af = ae << 2
	if af != 0 {
		goto M
	}
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a5 + a6
	b = d
	goto c
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a4+c<<2, ad, af)
	goto N
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 15
	if l2 == d {
		goto O
	}
	if f != 237 {
		goto P
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if -96 <= an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an&31 | 832
	o = 1
	p = b + 2
	goto d
O:
	if f == 224 {
		goto R
	}
	if f != 237 {
		goto S
	}
	ah = 159
	ai = 128
T:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ai)
S:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 8589934606
	h = 14
	goto a
R:
	ah = 191
	ai = 160
	goto T
P:
	if f != 224 {
		goto U
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((aj - -64)&255) <= 223 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj & 63
	o = 1
	p = b + 2
	goto d
U:
	aQ = 2
	goto l
V:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(z)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == z {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(al+c) {
		goto e
	}
	am = al << 2
	if am != 0 {
		goto W
	}
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a8 + a9
	b = d
	goto c
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a7+c<<2, ak, am)
	goto X
Q:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(A)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == A {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ap+c) {
		goto e
	}
	aq = ap << 2
	if aq != 0 {
		goto Y
	}
Z:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bb + bc
	b = d
	goto c
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ba+c<<2, ao, aq)
	goto Z
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 7
	if l2 == d {
		goto aa
	}
	switch f - 240 {
	case 0:
		goto ab
	default:
		aQ = 3
		goto l
	case 4:
		goto ac
	}
aa:
	switch f - 240 {
	case 0:
		ar = 191
		as = 144
		goto m
	default:
	case 4:
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 12884901902
	h = 14
	goto a
m:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(as)
	goto ae
ad:
	ar = 143
	as = 128
	goto m
n:
	aB = 2
	o = aB
	p = b + aB
	goto d
ac:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if -112 <= ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ax&15 | 256
	goto n
ab:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if !(uint32((at - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at & 63
		goto n
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(B)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == B {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(av+c) {
		goto e
	}
	aw = av << 2
	if aw != 0 {
		goto ag
	}
ah:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be + bf
	b = d
	goto c
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bd+c<<2, au, aw)
	goto ah
af:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(C)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay == C {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(az+c) {
		goto e
	}
	aA = az << 2
	if aA != 0 {
		goto ai
	}
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh + bi
	b = d
	goto c
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bg+c<<2, ay, aA)
	goto aj
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bj+c<<2, aC, aE)
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aF = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	h = aF
	goto a
w:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aI == aH {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ac) < uint32(aJ+n) {
		aR = i
		goto j
	}
	aK = aJ << 2
	if aK != 0 {
		goto ak
	}
al:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bn + bo
	aO = i
	aP = t
	goto x
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bm+n<<2, aI, aK)
	goto al
}
func Fn2384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn2385(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, S, k, l, T, n, o, U, p, V, W, X, q, Y, Z int32
	var aa, r, s, f, e, t, ab, ac, g, ad, c, u, v, w, x, ae int32
	var y, z, af, A, B, C, D, ag, ah, ai, E, aj, F, ak, G, H int32
	var al, I, J, am, K, an, ao, ap, L, h, N, O, P, Q, R, d int32
	i = 1
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if S == i {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto k
	}
	r = j
	s = 0
l:
	f = s
	e = r
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto m
	}
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = e<<8 | ad
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto o
	}
	v = c - 56320
	if uint32(v) <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == y {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(af) < uint32(A+B) {
		goto q
	}
	D = A << 2
	if D != 0 {
		goto r
	}
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = ah + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E) < uint32(aj) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e + 1
a:
	d = 15
b:
	m.StepsLeft = b
	return d
f:
	R = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	d = R
	goto b
e:
	d = 1
	goto b
g:
	d = Q
	goto b
i:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == k {
		Q = i
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(T) < uint32(n+o) {
		goto t
	}
	p = n << 2
	if p != 0 {
		goto u
	}
v:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W + X
	goto j
t:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(U)
	goto a
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, V+o<<2, l, p)
	goto v
w:
	r = q - 1
	s = 1
	goto l
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(Y) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aa) <= uint32(Z) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto w
x:
	P = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O + 1
	Q = P
	goto g
h:
	N = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(N) < uint32(l2) {
		goto y
	}
	goto x
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(t) {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ac) <= uint32(ab) {
		goto a
	}
	h = t
	goto h
z:
	d = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(L) {
		goto f
	}
	h = L
	goto h
c:
	f = 0
	goto d
o:
	if c&-2048 != 55296 {
		goto B
	}
	G = 56320
	if c&G != G {
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(al) < uint32(I+J) {
		goto C
	}
	K = I << 2
	if K != 0 {
		goto D
	}
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao + ap
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + 1
	x = u<<10 + v - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ae+w<<2))) = x
	goto c
q:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e + C
	goto a
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ag+B<<2, z, D)
	goto s
B:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ak+F<<2))) = c
	goto c
C:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(am)
	goto a
D:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, an+J<<2, H, K)
	goto E
y:
	f = 1
	e = O
	goto d
}
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, j, S, k, l, T, n, o, U, p, V, W, X, q, Y, Z int32
	var aa, r, s, f, e, t, ab, ac, g, ad, c, u, v, w, x, ae int32
	var y, z, af, A, B, C, D, ag, ah, ai, E, aj, F, ak, G, H int32
	var al, I, J, am, K, an, ao, ap, L, h, N, O, P, Q, R, d int32
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	j = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if S == j {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto k
	}
	r = i
	s = 0
l:
	f = s
	e = r
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto m
	}
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c = ad<<8 + e
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto o
	}
	v = c - 56320
	if uint32(v) <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == y {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(af) < uint32(A+B) {
		goto q
	}
	D = A << 2
	if D != 0 {
		goto r
	}
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = ah + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(E) < uint32(aj) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e + 1
a:
	d = 15
b:
	m.StepsLeft = b
	return d
f:
	R = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	d = R
	goto b
e:
	d = 1
	goto b
g:
	d = Q
	goto b
i:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == k {
		Q = j
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(T) < uint32(n+o) {
		goto t
	}
	p = n << 2
	if p != 0 {
		goto u
	}
v:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W + X
	goto j
t:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(U)
	goto a
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, V+o<<2, l, p)
	goto v
w:
	r = q - 1
	s = 1
	goto l
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(Y) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aa) <= uint32(Z) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto w
x:
	P = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O + 1
	Q = P
	goto g
h:
	N = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(N) < uint32(l2) {
		goto y
	}
	goto x
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(t) {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ac) <= uint32(ab) {
		goto a
	}
	h = t
	goto h
z:
	d = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(L) {
		goto f
	}
	h = L
	goto h
c:
	f = 0
	goto d
o:
	if c&-2048 != 55296 {
		goto B
	}
	G = 56320
	if c&G != G {
		goto A
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(al) < uint32(I+J) {
		goto C
	}
	K = I << 2
	if K != 0 {
		goto D
	}
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao + ap
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + 1
	x = u<<10 + v - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ae+w<<2))) = x
	goto c
q:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e + C
	goto a
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ag+B<<2, z, D)
	goto s
B:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ak+F<<2))) = c
	goto c
C:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(am)
	goto a
D:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, an+J<<2, H, K)
	goto E
y:
	f = 1
	e = O
	goto d
}
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	i := m.StepsLeft
	a := m.M
	var j, q, r, s, k, H, t, I, J, u, e, b, g, l, K, L int32
	var v, w, N, x, y, O, h, n, P, Q, z, R, A, S, c, T int32
	var f, o, B, U, C, D, E, V, d, F, G, p int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	b = e & 255
	if 0 <= e {
		F = b
		goto f
	}
	if uint32(e) <= 4294967263 {
		goto i
	}
	if uint32(e) <= 4294967279 {
		goto j
	}
	if 4294967284 < uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 7
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == h {
		goto k
	}
	switch b - 240 {
	case 0:
		goto l
	default:
		c = 3
	case 4:
		goto m
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = T
	o = c
n:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	if uint32(l2) <= uint32(f) {
		goto o
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if -64 <= B {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B&63 | U<<6
	C = 1
	D = f + C
	E = o - C
	if E != 0 {
		f = D
		o = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = V
g:
	m.StepsLeft = i
	return p
d:
	p = 2097151
	goto g
a:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(G)
	goto d
f:
	p = F
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	F = 3145727
	goto f
h:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if r == q {
		c = j
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(k) < uint32(r) {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(H) < uint32(k) {
		goto a
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + t
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k&63 | J<<6
	c = j - t
	goto c
i:
	if uint32(e) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 31
	c = 1
	goto c
e:
	c = 2
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 15
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == g {
		goto q
	}
	if b != 237 {
		goto r
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if -97 < x {
		goto a
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + y
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x&31 | O<<6
	c = y
	goto c
q:
	l = 2
	if b == 237 {
		L = 40832
		*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(L)
		d = l
		goto b
	}
	if b != 224 {
		d = l
		goto b
	}
	K = 49056
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(K)
	d = l
	goto b
r:
	if b != 224 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((v - -64)&255) < 224 {
		goto a
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + w
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v&63 | N<<6
	c = w
	goto c
k:
	n = 3
	switch b - 240 {
	case 0:
		goto s
	default:
		d = n
		goto b
	case 4:
	}
	Q = 36736
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(Q)
	d = n
	goto b
s:
	P = 49040
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(P)
	d = n
	goto b
m:
	A = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -113 < A {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A&15 | S<<6
	goto e
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((z - -64)&255) < 208 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z&63 | R<<6
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	d = o
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto a
}
func Fn2422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2097151
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn2427(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn2428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[10])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[11])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[12])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[13])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[14])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[15])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[16])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[17])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[18])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[19])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[20])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[21])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[22])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[23])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[24])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, j, x, k, l, n, o, e, f, g, p, q, h, y, b, r int32
	var s, t, u, v, w, i int32
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	l = d
	n = j - k
	o = k
f:
	e = o
	f = l
	g = n
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	b = y | g<<8
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto h
	}
	if b&-2048 != 55296 {
		w = b
		goto b
	}
	u = 56320
	if b&u != u {
		goto i
	}
j:
	i = 2097151
c:
	m.StepsLeft = c
	return i
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = x
	n = d
	o = 0
	goto f
k:
	e = 1
	g = q
	goto a
l:
	e = 0
	f = v
	goto a
b:
	i = w
	goto c
d:
	w = 3145727
	goto b
g:
	p = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(p) < uint32(l2) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(v) < uint32(l2) {
		goto l
	}
	goto d
h:
	s = b - 56320
	if !(uint32(s) <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g + 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = r<<10 + s - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	i = t
	goto c
}
func Fn2447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, j, x, k, l, n, o, e, f, g, p, q, h, y, b, r int32
	var s, t, u, v, w, i int32
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	l = d
	n = j - k
	o = k
f:
	e = o
	f = l
	g = n
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	b = y<<8 + g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto h
	}
	if b&-2048 != 55296 {
		w = b
		goto b
	}
	u = 56320
	if b&u != u {
		goto i
	}
j:
	i = 2097151
c:
	m.StepsLeft = c
	return i
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = x
	n = d
	o = 0
	goto f
k:
	e = 1
	g = q
	goto a
l:
	e = 0
	f = v
	goto a
b:
	i = w
	goto c
d:
	w = 3145727
	goto b
g:
	p = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(p) < uint32(l2) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(v) < uint32(l2) {
		goto l
	}
	goto d
h:
	s = b - 56320
	if !(uint32(s) <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g + 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = r<<10 + s - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	i = t
	goto c
}
func Fn2449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[25])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[26])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[27])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[28])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[29])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[30])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[31])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[32])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[33])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[34])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[35])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e < 0 {
		f = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[36])))
		d = f
	} else {
		d = c
	}
	return d
}
func Fn2462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2463(m, l0, l1, l2, l3, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	b := m.M
	var a, d, f, g, e int32
	var h, i int64
	a = l1
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if uint32(l0) < uint32(a) {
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
			if uint32(a) < uint32(l1) {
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
func Fn2468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2463(m, l0, l1, l2, l3, 17)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2498(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	return base.B2i32(a != 1)
}
func Fn2537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2536(m, l0, l1, 1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn2560(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn2505(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2569(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn820(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b == 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn2584(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2585(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2586(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2585(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2589(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2590(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2591(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2590(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2593(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2594(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2595(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2266(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2596(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2597(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2598(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2597(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2600(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2601(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2602(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 2, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2603(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 2, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2604(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 3, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2605(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 3, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2607(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2266(m, l0, l1, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2608(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 4, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2610(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 5, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2611(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 5, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2612(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2264(m, l0, l1, 5)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2613(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 6, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2614(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 6, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2615(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2266(m, l0, l1, 6)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2616(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 7, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2617(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 7, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2618(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2266(m, l0, l1, 7)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2619(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6451(m, l0, l1, 11290352)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2621(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6452(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2622(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6452(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2627(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2264(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2629(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2266(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2630(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2266(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2631(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2262(m, l0, l1, 3, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2633(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6451(m, l0, l1, 11290360)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2634(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6452(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2642(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2643(m, l0, l1, 1033)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2654(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2643(m, l0, l1, 1040)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2666(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2659(m, l0, 9230808)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn2667(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn2659(m, l0, 10152224)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b + 8
}
func Fn2668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4463(m, 11290296)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn2698(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	m.StepsLeft = a - 1
	Fn2697(m)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	d = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a
	return d
}
func Fn2700(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6455(m, l0, l1, 11291076)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2702(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6455(m, l0, l1, 11291080)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2718(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2719(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2720(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2719(m, l0, l1, 9)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2722(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2719(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2723(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2719(m, l0, l1, 5)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2724(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2719(m, l0, l1, 6)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2725(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2719(m, l0, l1, 7)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2727(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2719(m, l0, l1, 8)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2756(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2757(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2758(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2757(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2776(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2777(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2778(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2777(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2816(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2817(m, 0, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2818(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn2817(m, 1, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2823(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6456(m, l0, l1, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2825(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6456(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2885(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, _consts[38]))
	m.StepsLeft = a - 1
	Fn73(m, c, 1145)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2904(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2905(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2906(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2907(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2908(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2909(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 5)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2910(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 6)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2911(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 7)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2912(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 8)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2913(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 9)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2914(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 10)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2915(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 11)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2916(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 12)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2917(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 13)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2918(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 14)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2919(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 15)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2920(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 16)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2921(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6458(m, l0, l1, 17)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2922(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6459(m, l0, l1, 11203772)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn6405(m, e)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn6405(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6405(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn6233(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return g
}
func Fn2997(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6460(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn2998(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6460(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3023(m, l0, l1|32)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	return base.B2i32(c == l1)
}
func Fn3040(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3024(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3080(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[39]))
	return a << 2
}
func Fn3089(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	return base.B2i32(c != 1)
}
func Fn3092(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[40]))
	return base.B2i32(a != 0)
}
func Fn3112(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn3111(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn3117(m *base.Module) {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, _consts[41])) = uint8(a)
	return
}
func Fn3133(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6461(m, l0, 8429612)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3135(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6461(m, l0, 8429560)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3155(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6462(m, l0, 8516351, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3157(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6462(m, l0, 8575731, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3158(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6463(m, l0, l1, 8572942)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3161(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn4371(m, b, 8510261, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3164(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn3171(m, d, l0)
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
func Fn3165(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn3171(m, d, l0)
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
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3176(m, l0, l1, l2, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3196(m *base.Module, l0 int32, l1 int32) int32 {
	return l1 + 28
}
func Fn3269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6464(m, l0, l1, 2, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6465(m, l0, l1, 2, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6466(m, l0, l1, 3, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3361(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn4371(m, b, 8394376, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3370(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn4371(m, b, 8423210, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6464(m, l0, l1, 3, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6465(m, l0, l1, 3, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6466(m, l0, l1, 2, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3623(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn3171(m, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn3650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3651(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3653(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3655(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6467(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6468(m, l0, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3651(m, l0, l1, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3653(m, l0, l1, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3655(m, l0, l1, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3651(m, l0, l1, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3653(m, l0, l1, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3655(m, l0, l1, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3651(m, l0, l1, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3653(m, l0, l1, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3655(m, l0, l1, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6467(m, l0, l1, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6468(m, l0, l1, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6469(m, l0, l1, 8398524)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6469(m, l0, l1, 8473686)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3651(m, l0, l1, 5)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3653(m, l0, l1, 5)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn3655(m, l0, l1, 5)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6470(m, l0, l1, 1731)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6470(m, l0, l1, 1732)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn3815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6470(m, l0, l1, 1733)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	return a
}
func Fn4160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if e == g {
		b = 3
	} else {
		b = 2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if e == g {
		b = 2
	} else {
		b = 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0+c)+8)) = b
	return l1 + 28
}
func Fn4173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6472(m, l0, l1, 3, 2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6472(m, l0, l1, 2, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4277(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+8)))
	if b == 12 {
		a = 2
	} else {
		a = 1
	}
	return a
}
func Fn4291(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn4371(m, b, 8576253, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4311(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6463(m, l0, l1, 8527399)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4336(m *base.Module, l0 int32, l1 int32) int32 {
	return 1
}
func Fn4354(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn742(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4373(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6474(m, l0, l1, 11201184)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4375(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6474(m, l0, l1, 11201304)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4413(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn4412(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4423(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn4419(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4489(m, l0, l1, l2, l3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4498(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 0
	m.StepsLeft = a - 1
	Fn4371(m, b, 8513510, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4513(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6475(m, l0, l1, 24)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4601(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, f, l, n, g int32
	var o int64
	h = 4
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, _consts[42]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if e == d {
		i = *(*int32)(unsafe.Add(a, _consts[42]))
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
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4701(m, l0, l1, l2, 0, -1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn4734(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn4868(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4746(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, d, e, i, j, k, f, l, n, g int32
	var o int64
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, _consts[42]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	if e == d {
		i = *(*int32)(unsafe.Add(a, _consts[42]))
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
func Fn4751(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn4673(m, b, 137, l0, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn4826(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6478(m, 11296800, 11296796)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4847(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[43]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return base.B2i32(c == 0)
}
func Fn4912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4913(m, l0, 1, l1, l2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4913(m, l0, 0, l1, l2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4916(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6405(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn4917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn6404(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	return
}
func Fn4968(m *base.Module, l0 int32) int32 {
	return l0 + 56
}
func Fn4984(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4985(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4987(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4985(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn4991(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4992(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5000(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4992(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5005(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6459(m, l0, l1, 11296940)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4884(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5012(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4827(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4825(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5028(m *base.Module, l0 int32, l1 int32) {
	base.MemoryFill(m, l0, int32(0), int32(81))
	return
}
func Fn5036(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, g, f, j, k, l, n, o, p, h, c, i, d, t, q int32
	var u, v, w, x, r int32
	s = m.G0
	e = s - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = 16711935
	j = 8
	k = 24
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_rotr(g&f, j) | base.I32_rotr(g, k)&f
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.I32_rotr(l&f, j) | base.I32_rotr(l, k)&f
	n = 56
	o = int32(uint32(g)>>3) & 63
	if uint32(o) < uint32(n) {
		p = n
	} else {
		p = 120
	}
	m.StepsLeft = b - 1
	Fn5034(m, l1, 10353872, p-o)
	a = m.M
	b = m.StepsLeft
	h = 8
	m.StepsLeft = b - 1
	Fn5034(m, l1, e+h, h)
	a = m.M
	b = m.StepsLeft
	c = l0
	i = h
	d = l1
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i != 0 {
			t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
			q = 1
			u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(u)
			v = *(*int32)(unsafe.Add(a, uint32(d)))
			w = int32(uint32(v) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(w)
			x = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(x)
			r = 4
			c = c + r
			i = i - q
			d = d + r
			continue
		}
		break
		break
	}
	m.StepsLeft = b - 1
	Fn6378(m, l1, 104)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn5038(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, g, f, i, j, k, l, n, o, p, c, h, d, t, q int32
	var u, v, w, x, r int32
	s = m.G0
	e = s - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = 16711935
	i = 8
	j = 24
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = base.I32_rotr(g&f, i) | base.I32_rotr(g, j)&f
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.I32_rotr(k&f, i) | base.I32_rotr(k, j)&f
	l = 56
	n = int32(uint32(g)>>3) & 63
	if uint32(n) < uint32(l) {
		o = l
	} else {
		o = 120
	}
	m.StepsLeft = b - 1
	Fn5034(m, l1, 10353872, o-n)
	a = m.M
	b = m.StepsLeft
	p = 8
	m.StepsLeft = b - 1
	Fn5034(m, l1, e+p, p)
	a = m.M
	b = m.StepsLeft
	c = l0
	h = 7
	d = l1
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
			q = 1
			u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
			*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(u)
			v = *(*int32)(unsafe.Add(a, uint32(d)))
			w = int32(uint32(v) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(w)
			x = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(x)
			r = 4
			c = c + r
			h = h - q
			d = d + r
			continue
		}
		break
		break
	}
	m.StepsLeft = b - 1
	Fn6378(m, l1, 104)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 16
	m.StepsLeft = b
	return
}
func Fn5042(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, g, q, r, s, h, d, e int32
	var c, i, j, k, l, n, o, p, f, u, v, w, x, y, z, A int64
	var B, C, D, E, F int64
	t = m.G0
	g = t - 16
	m.G0 = g
	c = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	i = 56
	j = 65280
	k = 40
	l = 16711680
	n = 24
	o = 4278190080
	p = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c<<(uint(i)%64) | c&j<<(uint(k)%64) | (c&l<<(uint(n)%64) | c&o<<(uint(p)%64)) | (int64(uint64(c)>>(uint(p)%64))&o | int64(uint64(c)>>(uint(n)%64))&l | (int64(uint64(c)>>(uint(k)%64))&j | int64(uint64(c)>>(uint(i)%64))))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(g))) = f<<(uint(i)%64) | f&j<<(uint(k)%64) | (f&l<<(uint(n)%64) | f&o<<(uint(p)%64)) | (int64(uint64(f)>>(uint(p)%64))&o | int64(uint64(f)>>(uint(n)%64))&l | (int64(uint64(f)>>(uint(k)%64))&j | int64(uint64(f)>>(uint(i)%64))))
	q = 112
	r = int32(uint32(base.I32_wrap_i64(c))>>3) & 127
	if uint32(r) < uint32(q) {
		s = q
	} else {
		s = 240
	}
	m.StepsLeft = b - 1
	Fn5040(m, l1, 10353872, s-r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5040(m, l1, g, 16)
	a = m.M
	b = m.StepsLeft
	h = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 48 {
			d = l0 + h
			e = l1 + h
			u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(u)
			v = int64(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(v)
			w = *(*int64)(unsafe.Add(a, uint32(e)))
			x = int64(uint64(w) >> 40)
			*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(x)
			y = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(y)
			z = *(*int64)(unsafe.Add(a, uint32(e)))
			A = int64(uint64(z) >> 24)
			*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(A)
			B = *(*int64)(unsafe.Add(a, uint32(e)))
			C = int64(uint64(B) >> 16)
			*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(C)
			D = *(*int64)(unsafe.Add(a, uint32(e)))
			E = int64(uint64(D) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(E)
			F = *(*int64)(unsafe.Add(a, uint32(e)))
			*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(F)
			h = h + 8
			continue
		}
		break
		break
	}
	m.StepsLeft = b - 1
	Fn6378(m, l1, 208)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + 16
	m.StepsLeft = b
	return
}
func Fn5046(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, g, q, r, s, h, d, e int32
	var c, i, j, k, l, n, o, p, f, u, v, w, x, y, z, A int64
	var B, C, D, E, F int64
	t = m.G0
	g = t - 16
	m.G0 = g
	c = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	i = 56
	j = 65280
	k = 40
	l = 16711680
	n = 24
	o = 4278190080
	p = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c<<(uint(i)%64) | c&j<<(uint(k)%64) | (c&l<<(uint(n)%64) | c&o<<(uint(p)%64)) | (int64(uint64(c)>>(uint(p)%64))&o | int64(uint64(c)>>(uint(n)%64))&l | (int64(uint64(c)>>(uint(k)%64))&j | int64(uint64(c)>>(uint(i)%64))))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(g))) = f<<(uint(i)%64) | f&j<<(uint(k)%64) | (f&l<<(uint(n)%64) | f&o<<(uint(p)%64)) | (int64(uint64(f)>>(uint(p)%64))&o | int64(uint64(f)>>(uint(n)%64))&l | (int64(uint64(f)>>(uint(k)%64))&j | int64(uint64(f)>>(uint(i)%64))))
	q = 112
	r = int32(uint32(base.I32_wrap_i64(c))>>3) & 127
	if uint32(r) < uint32(q) {
		s = q
	} else {
		s = 240
	}
	m.StepsLeft = b - 1
	Fn5040(m, l1, 10353872, s-r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5040(m, l1, g, 16)
	a = m.M
	b = m.StepsLeft
	h = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 64 {
			d = l0 + h
			e = l1 + h
			u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(u)
			v = int64(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
			*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(v)
			w = *(*int64)(unsafe.Add(a, uint32(e)))
			x = int64(uint64(w) >> 40)
			*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(x)
			y = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
			*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(y)
			z = *(*int64)(unsafe.Add(a, uint32(e)))
			A = int64(uint64(z) >> 24)
			*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(A)
			B = *(*int64)(unsafe.Add(a, uint32(e)))
			C = int64(uint64(B) >> 16)
			*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(C)
			D = *(*int64)(unsafe.Add(a, uint32(e)))
			E = int64(uint64(D) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(E)
			F = *(*int64)(unsafe.Add(a, uint32(e)))
			*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(F)
			h = h + 8
			continue
		}
		break
		break
	}
	m.StepsLeft = b - 1
	Fn6378(m, l1, 208)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + 16
	m.StepsLeft = b
	return
}
func Fn5058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	base.MemoryFill(m, l0, int32(0), int32(200))
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 1152
	b = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 224
	return
}
func Fn5063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	base.MemoryFill(m, l0, int32(0), int32(200))
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 1088
	b = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 256
	return
}
func Fn5064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	base.MemoryFill(m, l0, int32(0), int32(200))
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 832
	b = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 384
	return
}
func Fn5065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	base.MemoryFill(m, l0, int32(0), int32(200))
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 576
	b = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+216)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 512
	return
}
func Fn5081(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var a, d int32
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 64 != a {
			d = *(*int32)(unsafe.Add(c, uint32(l1+a)))
			*(*int32)(unsafe.Add(c, uint32(l0+a))) = d
			a = a + 4
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn5082(m *base.Module, l0 int32, l1 int32) {
	base.MemoryFill(m, l0, int32(0), int32(168))
	return
}
func Fn5096(m *base.Module, l0 int32, l1 int32) {
	base.MemoryFill(m, l0, int32(0), int32(108))
	return
}
func Fn5108(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn5111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	return 0
}
func Fn5112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
}
func Fn5118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2128831035
	return
}
func Fn5121(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	e := m.M
	var c, b, f, d int32
	c = l0
	b = 3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b != -1 {
			f = int32(*(*uint8)(unsafe.Add(e, uint32(l1+b))))
			*(*uint8)(unsafe.Add(e, uint32(c))) = uint8(f)
			d = 1
			c = c + d
			b = b - d
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn5126(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	e := m.M
	var c, b, f, d int32
	c = l0
	b = 7
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if b != -1 {
			f = int32(*(*uint8)(unsafe.Add(e, uint32(l1+b))))
			*(*uint8)(unsafe.Add(e, uint32(c))) = uint8(f)
			d = 1
			c = c + d
			b = b - d
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn5128(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn5146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	base.MemoryCopy(m, l2, l1, int32(48))
	return 0
}
func Fn5152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	base.MemoryCopy(m, l2, l1, int32(88))
	return 0
}
func Fn5163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	base.MemoryCopy(m, l2, l1, int32(576))
	return 0
}
func Fn5167(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, c, f, g, d int32
	var i, j, k int64
	e = 0
	if l0 == e {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	i = *(*int64)(unsafe.Add(b, uint32(l0)+544))
	if i == l1 {
		goto d
	}
e:
	c = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 192 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = a - 1
	Fn5164(m, l0, l1, g, 192)
	b = m.M
	a = m.StepsLeft
	d = g
a:
	m.StepsLeft = a
	return d
b:
	d = 1
	goto a
c:
	m.StepsLeft = a - 1
	Fn5164(m, l0, 0, 10409856, 192)
	b = m.M
	a = m.StepsLeft
	d = 0
	goto a
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+560))
	if h == 0 {
		goto h
	}
	goto e
g:
	f = c + (l0 - -64)
	j = *(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(f+8))) = j - l1
	k = *(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(f))) = k + l1
	c = c + 16
	goto f
}
func Fn5168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var c, b int32
	c = 1
	if l0 == 0 {
		b = c
	} else {
		m.StepsLeft = a - 1
		Fn5164(m, l0, 0, l1, l2)
		a = m.StepsLeft
		if l1 == 0 {
			b = c
		} else {
			b = base.B2i32(uint32(l2) < 136)
		}
	}
	m.StepsLeft = a
	return b
}
func Fn5175(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 3
	e = 128
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2988
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5179(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	c := m.M
	var a, d int32
	a = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if 128 != a {
			d = *(*int32)(unsafe.Add(c, uint32(l1+a)))
			*(*int32)(unsafe.Add(c, uint32(l0+a))) = d
			a = a + 4
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn5180(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 3
	e = 160
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2988
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5182(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 3
	e = 192
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2988
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5184(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 3
	e = 224
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2988
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5186(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 3
	e = 256
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2988
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5188(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 4
	e = 128
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2989
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5190(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 4
	e = 160
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2989
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5191(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 4
	e = 192
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2989
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5192(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 4
	e = 224
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2989
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5193(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 4
	e = 256
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2989
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5194(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 5
	e = 128
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2990
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5196(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 5
	e = 160
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2990
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5197(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 5
	e = 192
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2990
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5198(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 5
	e = 224
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2990
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5199(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, b, f int32
	d = 5
	e = 256
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	b = 0
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		if b != 32 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
			*(*int32)(unsafe.Add(a, uint32(l0+b))) = f
			b = b + 4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 2990
	*(*uint16)(unsafe.Add(a, uint32(l0)+170)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+168)) = uint8(d)
	m.StepsLeft = c
	return
}
func Fn5200(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4403(m, 11297052, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5213(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6485(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5217(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6485(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5237(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn5232(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4261(m, l0)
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
func Fn5238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4463(m, 11297052)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn5247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	n := m.M
	var j, o, d, e, c, f, g, h, a, k, l, i int32
	j = 0
	o = *(*int32)(unsafe.Add(n, uint32(l0)))
	e = o - 1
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
func Fn5250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
}
func Fn5251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn5262(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6486(m, 8401947)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5269(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6459(m, l0, l1, 11297216)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5272(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4884(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4889(m, l0, 1, l1, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn4885(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5275(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4827(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5285(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 4194304)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5291(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6487(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5292(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6487(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5305(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 4096)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5325(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5326(m, c)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, l0)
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
func Fn5335(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6488(m, l0, l1, 33554431)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5341(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6488(m, l0, l1, 100663296)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5351(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6488(m, l0, l1, 134217728)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5352(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6488(m, l0, l1, 268435456)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5353(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5362(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5363(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5364(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5363(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5367(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5368(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5369(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5368(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5370(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 32)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5372(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 64)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5373(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5374(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5375(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 2048)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5376(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 16777216)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5377(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 16384)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5378(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5371(m, l0, l1, 16)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5382(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6490(m, l0, l1, 3, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5384(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6490(m, l0, l1, 2, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5399(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5400(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5401(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5400(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5402(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5400(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5403(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5400(m, l0, l1, 32)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5409(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5400(m, l0, l1, 64)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5410(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5400(m, l0, l1, 2048)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5411(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5412(m, l0, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5423(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5424(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5447(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5424(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5448(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5424(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5449(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5424(m, l0, l1, 268435456)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5450(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5424(m, l0, l1, 32)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5451(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5424(m, l0, l1, 65536)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5452(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5424(m, l0, l1, 80)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5459(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5458(m, l0, l1, 2, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5460(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5458(m, l0, l1, 1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5461(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5458(m, l0, l1, 2, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5462(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	b = 1
	m.StepsLeft = a - 1
	Fn5458(m, l0, l1, b, b)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5481(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5412(m, l0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5486(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5488(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5489(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5490(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 4096)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5491(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 2048)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5492(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 16)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5493(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 128)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5494(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 64)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5495(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 512)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5496(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5497(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5498(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5497(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5499(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 256)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5524(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5487(m, l0, l1, 32)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5537(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6491(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5538(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6491(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5541(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6492(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5542(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6492(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5587(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5588(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5589(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5588(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5596(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6486(m, 8451539)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5601(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	m.StepsLeft = a - 1
	c = Fn5618(m, l0)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a
	return e
}
func Fn5611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5608(m, 1, l0, l1, l2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5630(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6493(m, l0, l1, 8401889)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5632(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6493(m, l0, l1, 8401854)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5633(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6494(m, l0, l1, 8401888)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5634(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6494(m, l0, l1, 8401853)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5654(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn5627(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn5655(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5614(m, 1, l0, l1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5600(m, 1, l0, l1, l2, l3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5673(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn5644(m, c-56)
	b = m.M
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5688(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6475(m, l0, l1, 84)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5710(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6495(m, l0, l1, 120, 112)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5715(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6496(m, l0, l1, 80)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5717(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6495(m, l0, l1, 88, 80)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5733(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6497(m, l0, l1, 24)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5735(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6497(m, l0, l1, 40)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5736(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6498(m, l0, 40)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5737(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6497(m, l0, l1, 36)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5738(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6498(m, l0, 36)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5748(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6497(m, l0, l1, 56)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5764(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6496(m, l0, l1, 24)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5765(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6495(m, l0, l1, 32, 24)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5793(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5803(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5802(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5803(m, l0, 1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5811(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5812(m, l0, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5840(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5841(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5842(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 2)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5843(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5844(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 4)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5845(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 5)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5846(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 6)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5847(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 7)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5848(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 8)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5849(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 9)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5850(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 10)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5851(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 11)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5852(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 12)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5853(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 13)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5854(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6499(m, l0, l1, 14)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5858(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6500(m, l0, 4140, 11297932)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5859(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6500(m, l0, 4136, 11297936)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5864(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5812(m, l0, 4097)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5866(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6501(m, l0, l1, 32752)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5872(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5812(m, l0, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5873(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn5812(m, l0, 3)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5889(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6475(m, l0, l1, 4088)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5891(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6502(m, l0, 4144)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5892(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6501(m, l0, l1, 15)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5894(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6475(m, l0, l1, 4092)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5922(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+64)))
	if d != 0 {
		a = 0
	} else {
		a = -1
	}
	return a
}
func Fn5923(m *base.Module, l0 int32) int32 {
	return l0 + 72
}
func Fn5951(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6475(m, l0, l1, 20)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5963(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6475(m, l0, l1, 12)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5964(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6502(m, l0, 12)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5968(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6475(m, l0, l1, 40)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn5975(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn5985(m, l0, 0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn5983(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn4261(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4463(m, l0+-64)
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
func Fn6006(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6475(m, l0, l1, 16)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6020(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn6025(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn6028(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+72))
	if b != 0 {
		a = 0
	} else {
		a = -1
	}
	return a
}
func Fn6053(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn6064(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn6063(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn6043(m, l0-16)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4261(m, l0)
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
func Fn6068(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b + 1
	return
}
func Fn6069(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	return
}
func Fn6084(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	Fn4547(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4547(m, l0+16)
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
func Fn6099(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6503(m, l0, l1, 11298620)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6100(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6503(m, l0, l1, 11298624)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6101(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6102(m, l0, l1, 1)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6105(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6102(m, l0, l1, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6107(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 0
	m.StepsLeft = a - 1
	c = Fn6115(m, l0, b, b)
	a = m.StepsLeft
	d = m.ExcPending
	if d != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return c
}
func Fn6108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6504(m, l0, l1, l2, 10446224)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6504(m, l0, l1, l2, 10447120)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6119(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn4547(m, l0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6154(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	_ = b
	m.StepsLeft = a - 1
	b = Fn3023(m, l0, 3)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6158(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6478(m, 11299192, 11299188)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	m.StepsLeft = a
	return
}
func Fn6162(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6152(m, l0, 137)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6163(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn4404(m, 11207956, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn6167(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn6168(m)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn6194(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6160(m, l0)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6195(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	_ = d
	c = *(*int32)(unsafe.Add(b, _consts[47]))
	m.StepsLeft = a - 1
	d = Fn6346(m, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return 0
}
func Fn6221(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6234(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Clock_time_get(m, l0, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = m.Wasi_snapshot_preview1.Fd_fdstat_get(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return b & 65535
}
func Fn6253(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn6245(m, l0, c+12, 28076588, 28076592, 1)
	b = m.M
	a = m.StepsLeft
	e = -1
	if d == e {
		*(*int32)(unsafe.Add(b, _consts[0])) = 44
		f = e
	} else {
		h = *(*int32)(unsafe.Add(b, _consts[48]))
		m.StepsLeft = a - 1
		i = Fn6243(m, d, h, l1, 0)
		b = m.M
		a = m.StepsLeft
		f = i
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return f
}
func Fn6254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, c, e, f, i, j, g int32
	d = 1
	h = m.G0
	c = h - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn6245(m, l0, c+12, 28076588, 28076592, d)
	b = m.M
	a = m.StepsLeft
	f = -1
	if e == f {
		*(*int32)(unsafe.Add(b, _consts[0])) = 44
		g = f
	} else {
		i = *(*int32)(unsafe.Add(b, _consts[48]))
		m.StepsLeft = a - 1
		j = Fn6243(m, e, i, l1, d)
		b = m.M
		a = m.StepsLeft
		g = j
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return g
}
func Fn6288(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0|32-97) < 26)
}
func Fn6289(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0 == 32) | base.B2i32(l0 == 9)
}
func Fn6290(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0 == 127) | base.B2i32(uint32(l0) < 32)
}
func Fn6291(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-48) < 10)
}
func Fn6292(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-33) < 94)
}
func Fn6293(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-97) < 26)
}
func Fn6294(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-32) < 95)
}
func Fn6296(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0 == 32) | base.B2i32(uint32(l0-9) < 5)
}
func Fn6297(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-65) < 26)
}
func Fn6315(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn6323(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn6337(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	d = Fn6233(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn6339(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	var d int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	d = Fn6230(m, c, l1, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn6374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
