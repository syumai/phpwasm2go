package p18

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p12"
	"unsafe"
)

func Fn100(m *base.Module, l0 int32) {
	return
}
func Fn152(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, l, W, x, X, f, Y, Z, y, aa, p, ab, z, ac, ad, ae int32
	var A, q, r, af, n, ag, ah, B, ai, aj, ak, al, am, C, an, g int32
	var ao, ap, d, aq, ar, D, as, at, au, s, av, e, aw, E, ax, F int32
	var ay, az, aA, aB, aC, aD, o, aE, aF, G, aG, h, aH, aI, H, aJ int32
	var c, aK, aL, I, aM, aN, aO, J, aP, K, aQ, aR, aS, aT, L, aU int32
	var t, N, i, u, j, aV, aW, O, aX, k, aY, aZ, P, a0, a1, a2 int32
	var Q, a3, R, S, v, w, T, U, a4, a5, a6, a7 int32
	var a8 int64
	V = m.G0
	l = V - 16
	m.G0 = l
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if W&4 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if x == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4827(m, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Y&64 != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	y = Z - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if p == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	z = ab - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	if z != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn4868(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ae == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = A
	r = A<<2 - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn4827(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if al&16 == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = C
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C+an*28) <= uint32(g) {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g+24))))
	if ao != 210 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+32)))
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aq&64 != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4463(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	g = g + 28
	goto s
a:
	m.StepsLeft = b
	return
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return
g:
	q = q - 1
	r = r - 4
	goto q
r:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	n = *(*int32)(unsafe.Add(a, uint32(af+r)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ag&64 != 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	B = ah - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if s != 0 {
		goto u
	}
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn4827(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aE&64 != 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	G = aF - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	if G != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aH&64 != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aI - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aK&64 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4463(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aN&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if J != 0 {
		goto x
	}
y:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if K != 0 {
		goto z
	}
A:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if aR&2 == 0 {
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aS&2 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn74(m, 11292156, 45, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 0 {
		goto B
	}
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if Q != 0 {
		goto D
	}
E:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if R == 0 {
		goto b
	}
	S = 0
	v = S
	w = S
	T = R
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(T) <= uint32(v) {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w+U)))
	m.StepsLeft = b - 1
	Fn152(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	v = v + 1
	w = w + 4
	T = a6
	goto F
t:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	e = s
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(s+av<<4) {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m.StepsLeft = b - 1
	Fn4827(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto v
H:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if aw == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ax - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4546(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
o:
	e = e + 16
	goto G
w:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
x:
	m.StepsLeft = b - 1
	Fn4827(m, J)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = b - 1
	Fn4827(m, K)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto A
B:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = L + t<<18>>31&-20
	i = N
	u = aU + int32(uint32(t&8192)>>13) + int32(uint32(t)>>14)&1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4827(m, N)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto C
J:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto i
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aV&64 != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	O = aW - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if k == 0 {
		goto j
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aY&64 != 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	P = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
j:
	a8 = *(*int64)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a8
	m.StepsLeft = b - 1
	Fn154(m, l+8, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	i = i + 20
	u = u - 1
	goto I
D:
	m.StepsLeft = b - 1
	Fn4465(m, Q)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto E
n:
	m.StepsLeft = b - 1
	Fn4827(m, U)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
	goto n
}
func Fn189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, u, e, O, P, v, w, x, Q, y, R, z, S, T, A int32
	var h, U, V, p, i, W, X, B, Y, Z, aa, ab, j, ac, ad, C int32
	var ae, af, ag, ah, D, ai, E, aj, ak, al, am, an, ao, q, ap, aq int32
	var r, ar, as, at, au, f, s, F, av, G, aw, H, k, t, ax, I int32
	var ay, az, aA, aB, J, aC, aD, aE, aF, aG, aH, aI, l, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, n, o, aV, aW, K, g, aX int32
	var L, aY, aZ, a0, a1, a2, a3, a4, N, a5, a6, a7 int32
	_, _, _, _, _, _, _, _ = aa, ag, al, aA, aG, aM, a1, a6
	d = m.G0
	c = d + -64
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	e = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if P&128 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if W&64 != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	B = 262
h:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+196))
	m.StepsLeft = b - 1
	aa = Fn4437(m, e, Z, d+-16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ac&64 != 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	C = 262
j:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	ag = Fn4437(m, e, af, d+-16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	E = D
k:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(E+aj)))
	m.StepsLeft = b - 1
	al = Fn4437(m, e, ak, d+-16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if an != 2 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ao == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if q&1 != 0 {
		goto l
	}
	r = q
m:
	m.StepsLeft = b - 1
	ar = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar
	at = *(*int32)(unsafe.Add(a, uint32(r)+20))
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	f = au
	s = at * 24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if aD != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4547(m, d+-16)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if l != 0 {
		goto q
	}
r:
	if u == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aO == 0 {
		goto s
	}
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	aR = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aR
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = 0
	o = u
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != aT+int32(uint32(aU)>>14)&1 {
		goto v
	}
	m.StepsLeft = b - 1
	a6 = Fn4444(m, e, 8439349, 9, d+-16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if v != 0 {
		goto w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if U&64 != 0 {
		p = 6
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	p = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	E = 8
	goto k
w:
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = 16
	Q = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	z = Fn4400(m, w+x, Q, 8558608, 2, y+x, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if T&64 != 0 {
		goto x
	}
	A = 262
y:
	p = A
	goto d
x:
	A = 6
	goto y
g:
	B = 6
	goto h
i:
	C = 6
	goto j
l:
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+q)))
	r = aq
	goto m
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if F != 0 {
		goto z
	}
A:
	J = 24
	f = f + J
	s = s - J
	goto n
z:
	av = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if F == 10 {
		goto B
	}
	k = f
C:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if I&65280 != 0 {
		goto D
	}
E:
	az = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	aA = Fn4439(m, az, av, d+-32)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto A
B:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	if aw == 1 {
		goto F
	}
	H = f
G:
	k = H
	goto C
F:
	H = G + 8
	goto G
D:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	goto E
p:
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	m.StepsLeft = b - 1
	aG = Fn4437(m, e, aF, d+-16)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	m.StepsLeft = b - 1
	aM = Fn4437(m, e, aL, d+-32)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto r
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if aP&64 == 0 {
		goto c
	}
	goto t
v:
	aV = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aW
	if aV&100663296 != 0 {
		goto H
	}
	K = 8593637
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	m.StepsLeft = b - 1
	g = Fn4348(m, 0, 8526456, d+-48)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if uint32(n) < uint32(aQ) {
		goto J
	}
	L = 8542923
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	m.StepsLeft = b - 1
	aY = Fn4348(m, 0, 8432873, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	a1 = Fn4437(m, a0, g, d+-32)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a3&64 != 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	N = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
e:
	n = n + 1
	o = o + 20
	goto u
H:
	K = 8574322
	goto I
J:
	L = 8543350
	goto K
}
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aA, d, c, L, g, aB, h, aC, aD, N, aE, O, P, Q, aF int32
	var R, i, aG, j, aH, aI, S, aJ, T, U, V, aK, W, k, aL, l int32
	var aM, aN, X, aO, Y, Z, aa, aP, ab, n, aQ, o, aR, aS, ac, aT int32
	var ad, ae, af, aU, ag, p, aV, q, aW, aX, ah, aY, ai, aj, ak, aZ int32
	var al, r, a0, s, a1, a2, am, a3, an, ao, ap, a4, a5, a6, t, a7 int32
	var u, a8, v, a9, ba, bb, w, aq, bc, bd, x, be, y, bf, z, bg int32
	var bh, bi, A, ar, as, B, bj, C, bk, D, bl, bm, bn, E, at, bo int32
	var bp, F, bq, G, br, H, bs, bt, bu, I, au, av, J, bv, K, bw int32
	var bx, aw, by, ax, ay, az, bz, e, bA int32
	_, _, _, _, _, _, _, _, _, _, _ = aC, aH, aM, aR, aW, a1, a9, bg, bl, bs, bw
	f = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(f) < uint32(aA) {
		goto d
	}
	m.StepsLeft = b
	return
b:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = e
	f = f + 1
	goto c
e:
	if c == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = av + 2
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(bv) {
		ax = J
		ay = c
		az = av
		goto g
	}
	K = J
h:
	m.StepsLeft = b - 1
	bw = Fn4905(m, l0, K, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = K
	ay = aw
	az = by
g:
	bz = 25948
	*(*uint16)(unsafe.Add(a, uint32(ay+az)+16)) = uint16(bz)
	e = ax
	goto b
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f+(l2+16)))))
	if uint32(d) <= 31 {
		goto i
	}
	as = 0
	if base.B2i32(base.B2i32(d == l1&255)|base.B2i32(d == 92) == as)&base.B2i32(d != 36) == as {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bq + 1
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(br) {
		I = G
		au = F
		goto m
	}
	H = G
n:
	m.StepsLeft = b - 1
	bs = Fn4905(m, l0, H, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = H
	au = bu
m:
	*(*uint8)(unsafe.Add(a, uint32(I+au+15))) = uint8(d)
	e = I
	goto b
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d - 9 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
	}
	if d == 27 {
		goto e
	}
	if c == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = al + 2
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(a0) {
		an = r
		ao = c
		ap = al
		goto u
	}
	s = r
v:
	m.StepsLeft = b - 1
	a1 = Fn4905(m, l0, s, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = s
	ao = am
	ap = a3
u:
	a4 = 12380
	*(*uint16)(unsafe.Add(a, uint32(ao+ap)+16)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = an
	a6 = int32(uint32(d&120)>>3) | 48
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = a7 + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(a8) {
		w = u
		aq = t
		goto x
	}
	v = u
y:
	m.StepsLeft = b - 1
	a9 = Fn4905(m, l0, v, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = v
	aq = bb
x:
	*(*uint8)(unsafe.Add(a, uint32(w+aq+15))) = uint8(a6)
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = w
	bd = d&7 | 48
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = be + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(bf) {
		A = y
		ar = x
		goto A
	}
	z = y
B:
	m.StepsLeft = b - 1
	bg = Fn4905(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = z
	ar = bi
A:
	*(*uint8)(unsafe.Add(a, uint32(A+ar+15))) = uint8(bd)
	e = A
	goto b
q:
	if c == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = ag + 2
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(aV) {
		ai = p
		aj = c
		ak = ag
		goto D
	}
	q = p
E:
	m.StepsLeft = b - 1
	aW = Fn4905(m, l0, q, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = q
	aj = ah
	ak = aY
D:
	aZ = 30300
	*(*uint16)(unsafe.Add(a, uint32(aj+ak)+16)) = uint16(aZ)
	e = ai
	goto b
r:
	if c == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = ab + 2
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(aQ) {
		ad = n
		ae = c
		af = ab
		goto G
	}
	o = n
H:
	m.StepsLeft = b - 1
	aR = Fn4905(m, l0, o, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = o
	ae = ac
	af = aT
G:
	aU = 26204
	*(*uint16)(unsafe.Add(a, uint32(ae+af)+16)) = uint16(aU)
	e = ad
	goto b
o:
	if c == 0 {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = W + 2
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(aL) {
		Y = k
		Z = c
		aa = W
		goto J
	}
	l = k
K:
	m.StepsLeft = b - 1
	aM = Fn4905(m, l0, l, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = l
	Z = X
	aa = aO
J:
	aP = 29788
	*(*uint16)(unsafe.Add(a, uint32(Z+aa)+16)) = uint16(aP)
	e = Y
	goto b
s:
	if c == 0 {
		goto L
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = R + 2
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(aG) {
		T = i
		U = c
		V = R
		goto M
	}
	j = i
N:
	m.StepsLeft = b - 1
	aH = Fn4905(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = j
	U = S
	V = aJ
M:
	aK = 29276
	*(*uint16)(unsafe.Add(a, uint32(U+V)+16)) = uint16(aK)
	e = T
	goto b
p:
	if c == 0 {
		goto O
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = L + 2
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(aB) {
		O = g
		P = c
		Q = L
		goto P
	}
	h = g
Q:
	m.StepsLeft = b - 1
	aC = Fn4905(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = h
	P = N
	Q = aE
P:
	aF = 28252
	*(*uint16)(unsafe.Add(a, uint32(P+Q)+16)) = uint16(aF)
	e = O
	goto b
O:
	h = 2
	goto Q
a:
	m.StepsLeft = b
	return
L:
	j = 2
	goto N
I:
	l = 2
	goto K
F:
	o = 2
	goto H
C:
	q = 2
	goto E
t:
	s = 2
	goto v
w:
	v = 1
	goto y
z:
	z = 1
	goto B
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bj + 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(bk) {
		E = C
		at = B
		goto S
	}
	D = C
T:
	m.StepsLeft = b - 1
	bl = Fn4905(m, l0, D, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = D
	at = bn
S:
	bo = 92
	*(*uint8)(unsafe.Add(a, uint32(E+at+15))) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = E
	goto k
R:
	D = 1
	goto T
l:
	H = 1
	goto n
f:
	K = 2
	goto h
}
func Fn783(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, g, d, h, aD, aE, A, B, P, Q, R, C, S, T, aF, U int32
	var j, aG, i, V, D, E, W, X, p, aH, Y, aI, Z, F, aJ, aa int32
	var aK, t, ab, aL, u, ac, q, aM, G, H, ad, ae, k, v, aN, aO int32
	var af, l, aP, r, aQ, w, aR, x, aS, y, aT, I, n, ag, ah, ai int32
	var aj, J, ak, al, am, K, an, ao, aU, s, ap, e, aV, aW, aX, f int32
	var aY, aZ, aq, a0, a1, a2, ar, c, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var o, br, bs, bt, as, bu, bv, L, at, bw, au, z, bx, by, bz, N int32
	var bA, av, bB, aw, bC, ax, bD, bE, bF, bG, bH, ay, az, bI, bJ, bK int32
	var bL, bM, O, aA, bN, aB int32
	var bO, bP, bQ, bR, bS, bT, bU int64
	_, _, _, _ = a0, be, bE, bH
	aC = m.G0
	g = aC - 80
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch h - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if 1 < uint32(h) {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	t = aF
j:
	ab = base.I32_extend8_s(t)
	if 57 < ab {
		goto b
	}
	if ab <= 47 {
		goto p
	}
q:
	u = d + 16
	ac = g + 4
	q = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	G = base.B2i32(aM == 45)
	H = int32(*(*int8)(unsafe.Add(a, uint32(u+G))))
	if base.B2i32(H == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		l = q
		goto d
	}
	ad = h - G
	ae = 10
	if base.B2i32(ae < ad)|base.B2i32(ad == ae)&base.B2i32(51 <= H) != 0 {
		l = q
		goto d
	}
	k = H - 48
	v = G + 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = k
	if h == v {
		goto s
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(u+v))))
	af = (aO - 48) & 255
	if 9 < uint32(af) {
		l = q
		goto d
	}
	k = k*10 + af
	v = v + 1
	goto r
k:
	m.G0 = g + 80
	m.StepsLeft = b
	return aB
i:
	aB = -1
	goto k
c:
	aB = 0
	goto k
b:
	r = d + 16
	if r&3 == 0 {
		n = r
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aQ == 0 {
		goto t
	}
	w = d + 17
	if w&3 == 0 {
		n = w
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aR == 0 {
		s = w
		goto f
	}
	x = d + 18
	if x&3 == 0 {
		n = x
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aS == 0 {
		s = x
		goto f
	}
	y = d + 19
	if y&3 == 0 {
		n = y
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aT == 0 {
		s = y
		goto f
	}
	I = d + 20
	if I&3 != 0 {
		s = I
		goto f
	}
	n = I
e:
	ag = n - 5
	ah = n - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 4
	aj = ag + ai
	J = ah + ai
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	al = -2139062144
	if (16843008-ak|ak)&al == al {
		ag = aj
		ah = J
		goto u
	}
	am = aj
	K = J
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = am + an
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aU != 0 {
		am = ao
		K = K + an
		goto v
	}
	s = ao
f:
	ap = s - r
w:
	m.StepsLeft = b - 1
	e = Fn4400(m, 8579154, 6, r, ap, 8558359, 1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	aX = m.G0
	f = aX - 160
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = e
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aY&64 == 0 {
		goto x
	}
	aq = 6
y:
	a0 = 11294933
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	a2 = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = aq
	ar = 8
	c = f + ar
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	a9 = 11202028
	bO = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bP
	m.StepsLeft = b - 1
	Fn407(m, a9, 4)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bQ
	ba = 11202064
	bR = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bR
	m.StepsLeft = b - 1
	Fn407(m, ba, ar)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bb
	bS = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bT
	m.StepsLeft = b - 1
	Fn523(m)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bc
	bd = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bd
	be = 11294908
	bU = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(bU, int64(32))
	bf = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bf
	bg = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bi
	bj = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bl
	bm = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bm
	bn = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bn
	bo = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bo
	*(*int32)(unsafe.Add(a, _consts[20])) = 0
	bp = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bp
	m.StepsLeft = b - 1
	Fn639(m, f+144, aW)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
	m.StepsLeft = b - 1
	o = Fn4865(m, 32768)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = o
	*(*int32)(unsafe.Add(a, _consts[18])) = 8
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 16
	m.StepsLeft = b - 1
	bs = Fn619(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[30]))
	if bs != 0 {
		goto z
	}
	z = as
A:
	bx = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(g+76))) = bx
	m.StepsLeft = b - 1
	Fn628(m, f+8)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(a1)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+153)))
	if bz == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+144))
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	av = bA - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	if av != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4827(m, N)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
l:
	m.G0 = f + 160
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw&64 != 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = bC - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto h
	}
	if aw&128 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
h:
	if z == 0 {
		goto i
	}
	bE = 11295176
	bF = *(*int32)(unsafe.Add(a, _consts[31]))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, _consts[31])) = bG
	bH = 11294984
	ay = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = ay | 320
	az = g + 8
	m.StepsLeft = b - 1
	Fn4640(m, az)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4681(m, l0, z+12, 1)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = ay
	*(*int32)(unsafe.Add(a, _consts[31])) = bF
	m.StepsLeft = b - 1
	Fn4641(m, az)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn592(m, z)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+76))
	O = bM
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	Fn4827(m, O)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aA != 0 {
		O = aA
		goto C
	}
	goto c
g:
	U = d + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if base.B2i32(j != 39)&base.B2i32(j != 34) != 0 {
		goto m
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h+U-1))))
	if aG != j {
		goto m
	}
	i = h - 2
	if i != 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	if Z == 0 {
		goto b
	}
	F = Z
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aJ&64 != 0 {
		goto F
	}
	aa = 262
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	goto c
o:
	A = d + 16
	B = 8481381
	P = 5
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Q == R {
		goto I
	}
	T = Q - R
J:
	if T != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
n:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aD == 1819047278 {
		goto K
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if aE != 1702195828 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
I:
	C = 1
	S = P - C
	if S != 0 {
		A = A + C
		B = B + C
		P = S
		goto H
	}
	T = 0
	goto J
m:
	if h != 2 {
		t = j
		goto j
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if aK != 23899 {
		t = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10215564
	goto c
D:
	V = d + 17
	D = i
	E = V
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	p = Fn4873(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	Y = p + 16
	if i != 0 {
		goto N
	}
O:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+i))) = uint8(aI)
	F = p
	goto E
M:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if W == 92 {
		goto b
	}
	X = 1
	if j != W {
		D = D - X
		E = E + X
		goto L
	}
	goto b
a:
	m.StepsLeft = b
	return 0
N:
	base.MemoryCopy(m, Y, V, i)
	goto O
F:
	aa = 6
	goto G
p:
	if t != 45 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aL-58)&255) < 246 {
		goto b
	}
	goto q
P:
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	goto c
d:
	goto P
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aN == 45 {
		goto Q
	}
	if k < 0 {
		l = q
		goto d
	}
R:
	l = 1
	goto d
Q:
	if k-1 < 0 {
		l = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0 - k
	goto R
t:
	ap = 0
	goto w
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 1
	aq = 262
	goto y
z:
	m.StepsLeft = b - 1
	Fn592(m, as)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[31]))
	L = bv
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(L)+8))
	m.StepsLeft = b - 1
	Fn4827(m, L)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if at != 0 {
		L = at
		goto S
	}
	au = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = au
	z = au
	goto A
B:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, l, c, t, n, o, ag, ah, ai, p, u, aj, f, v, q int32
	var w, ak, x, al, y, z, A, B, am, C, h, an, ao, i, ap, D int32
	var aq, E, ar, as, at, au, F, av, aw, ax, G, H, I, ay, az, J int32
	var K, L, aA, aB, aC, aD, aE, aF, aG, aH, r, N, aI, O, P, aJ int32
	var aK, aL, aM, Q, aN, aO, j, R, S, T, U, V, W, s, X, Y int32
	var aP, aQ, Z, aR, aS, k, aT, aU, aa, aV, ab, ac, ad, d int32
	var aW, aX, aY, aZ, ae, af, a0, a1, a2, a3 int64
	g = m.G0
	e = g + -64
	m.G0 = e
	l = -2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		d = l
		goto a
	}
	switch l1 - 1 {
	case 0:
		goto i
	default:
		d = l
	case 3:
		goto j
	case 6:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	}
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return d
c:
	d = 0
	goto a
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch ax - 2 {
	case 0:
		goto n
	default:
		d = l
		goto a
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	}
l:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	m.StepsLeft = b - 1
	Fn712(m, l3, 8399123, 9, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	Fn712(m, l3, 8510244, 7, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	F = 3
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	m.StepsLeft = b - 1
	Fn712(m, l3, 8474573, F, int32(uint32(av&8)>>(uint(F)%32)))
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto c
j:
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(E)
	d = E
	goto a
i:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 0
	an = base.B2i32(l2 != h)
	ao = m.G0
	i = ao - 16
	m.G0 = i
	m.StepsLeft = b - 1
	ap = Fn6219(m, C, 3, h)
	a = m.M
	b = m.StepsLeft
	if l2 != h {
		goto t
	}
	D = 4
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = ap&-5 | D
	m.StepsLeft = b - 1
	aq = Fn6219(m, C, 4, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 16
	if aq == -1 {
		d = -1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(an)
	d = am
	goto a
m:
	if l2 == -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_s(l2)
e:
	n = -1
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == n {
		d = n
		goto a
	}
	if l2 != 0 {
		goto f
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if ag&4 != 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah != 1 {
		y = o
		goto w
	}
f:
	ai = 12801
	p = g + -48
	u = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	v = -1
	if p == u {
		q = v
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(p)))
	if 2147482 < uint64(ae) {
		q = v
		goto g
	}
	af = 1000
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	a1 = base.I64_div_s(a0, af)
	q = base.I32_wrap_i64(ae*af + a1)
g:
	m.StepsLeft = b - 1
	w = Fn6220(m, f+8, 1, q)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*int16)(unsafe.Add(a, uint32(f)+14)))
	m.G0 = f + 16
	if 0 < w {
		goto x
	}
	x = w
y:
	if x <= 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	y = al
w:
	z = 1
	m.StepsLeft = b - 1
	A = Fn6262(m, y, g+-52, z, z)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		d = n
		goto a
	}
	if 0 <= A {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	d = 0 - base.B2i32(B != 6)&base.B2i32(B != 35)
	goto a
v:
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aW != -1 {
		t = c + 8
		aY = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = aY
		aZ = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = aZ
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	aX = int64(*(*int32)(unsafe.Add(a, _consts[34])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aX
	goto e
x:
	x = ak
	goto y
t:
	D = h
	goto u
b:
	m.StepsLeft = b
	return 0
s:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>1)&12)+uint32(_consts[35])))
	if uint32(aa-4) < 4294967293 {
		ac = 28
		goto h
	}
	m.StepsLeft = b - 1
	aV = m.Wasi_snapshot_preview1.Sock_shutdown(m, aT, aa)
	a = m.M
	b = m.StepsLeft
	ab = aV & 65535
	if ab != 0 {
		ac = ab
		goto h
	}
	ad = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ad
	goto c
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	Q = 3
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if j&Q != 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aS = Fn6262(m, aR, aO, aN, base.B2i32(aM&Q != 0))
	a = m.M
	b = m.StepsLeft
	k = aS
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = k
	goto c
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if aG != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aH = Fn6263(m, aD, aF, aE, aC&1)
	a = m.M
	b = m.StepsLeft
	r = aH
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = r
	N = 0
	if r != -1 {
		d = N
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[33]))
	O = 0
	m.StepsLeft = b - 1
	P = Fn808(m, aI, O, O)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	m.StepsLeft = b - 1
	Fn2961(m, l0, 0, 2, 1, 54, 8432873, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, P)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	d = N
	goto a
p:
	J = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	L = J - K&1
	m.StepsLeft = b - 1
	aA = Fn807(m, (l3+56)&(K<<30>>31), L&(l3+48), L&(l3+52))
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aA
	d = J
	goto a
o:
	G = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	I = G - H&1
	m.StepsLeft = b - 1
	ay = Fn807(m, (l3+56)&(H<<30>>31), I&(l3+48), I&(l3+52))
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ay
	d = G
	goto a
n:
	*(*int32)(unsafe.Add(a, _consts[33])) = 52
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = -1
	d = 0
	goto a
B:
	*(*int32)(unsafe.Add(a, _consts[33])) = 52
	r = -1
	goto C
A:
	R = 52
	S = l3 + R
	T = j & 1
	U = 48
	V = l3 + U
	W = l3 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, _consts[33])) = R
	s = -1
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != 0 {
		goto D
	}
	if j&2 != 0 {
		goto E
	}
F:
	if T == 0 {
		k = s
		goto d
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = Z
	*(*int32)(unsafe.Add(a, uint32(V))) = Z
	k = s
	goto d
D:
	Y = 0 - T
	m.StepsLeft = b - 1
	Fn806(m, g+-48, X, j<<30>>31&W, Y&V, Y&S)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	k = s
	goto d
E:
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(W))) = aQ
	goto F
h:
	*(*int32)(unsafe.Add(a, _consts[33])) = ac
	ad = -1
	goto z
}
func Fn1042(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bj, bT, bU, bV, bW, aR, bX, bk, aS, bl, aT, bm, aU, bY, bn, bZ int64
	var bo, b0, ai, b1, b2 int64
	var b3, c, b4, b5, b6, K, aV, b7, b8, L, aW, b9, ca, N, aX, cb int32
	var cc, O, aY, cd, aZ, bp, bq, aj, P, ak, ce, Q, a0, cf, cg, R int32
	var a1, ch, ci, S, a2, cj, a3, br, bs, al, T, am, ck, U, a4, cl int32
	var a5, bt, bu, an, V, ao, cm, W, a6, cn, co, X, a7, cp, cq, Y int32
	var a8, cr, cs, Z, a9, ct, cu, aa, ba, cv, ap, bb, cw int32
	var bv, bw, ab, bx, by, ac, e, cx, aq, ar, cy, cz, cA, cB, u, cC float64
	var as, at, cD, cE, cF, cG, v, f, cH, au, av, cI, cJ, cK, cL, w float64
	var cM, aw, ax, cN, cO, cP, cQ, x, g, y, cR, cS, cT, ad, cU, bc float64
	var h, bd, bz, i, cV, ay, az, cW, cX, cY, cZ, z, c0, aA, aB, c1 float64
	var c2, c3, c4, A, bA, bB, bC, bD, j, c5, aC, aD, c6, c7, c8, c9 float64
	var B, be, bE, k, C, da, db, dc, ae, dd, bf, l, bF, bg, de, aE float64
	var aF, df, dg, dh, di, D, t, af, dj, dk, dl, ag, dm, bh, n, bG float64
	var bH, o, dn, aG, aH, do, dp, dq, dr, E, p, ds, aI, aJ, dt, du float64
	var dv, dw, F, dx, aK, aL, dy, dz, dA, dB, G, dC, aM, aN, dD, dE float64
	var dF, dG, H, J, dH, aO, aP, dI, dJ, dK, dL, I, q, bI, s, bJ float64
	var r, bK, bL, bM, d, bi, aQ, bN, bO, ah, bP, bQ, bR, bS float64
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = bj
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 12
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = bj
	bT = *(*int64)(unsafe.Add(b, uint32(l0)+176))
	m.StepsLeft = a - 1
	Fn953(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	c = Fn955(m)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto r
	}
	bU = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(c))) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = aR
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = bW
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = aR
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = aR
	m.StepsLeft = a - 1
	Fn953(m, c, 0)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto r
	}
	bX = *(*int64)(unsafe.Add(b, uint32(c)+176))
	bv = base.F64_convert_i64_s(bX)
	bw = float64(-360)
	ab = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_div(bv, float64(86400)), float64(2.4405875e+06)), float64(-2.451545e+06)), float64(2)), base.F64_div(l1, bw))
	bx = base.F64_add(base.F64_mul(ab, float64(0.9856002585)), float64(356.047))
	by = base.F64_add(bx, base.F64_mul(base.F64_floor(base.F64_mul(bx, float64(0.002777777777777778))), bw))
	ac = base.F64_add(base.F64_mul(ab, float64(-1.151e-09)), float64(0.016709))
	e = base.F64_mul(by, float64(0.017453292519943295))
	b6 = m.G0
	K = b6 - 16
	m.G0 = K
	aV = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(aV) <= 1072243195 {
		goto w
	}
	if 2146435072 <= uint32(aV) {
		goto x
	}
	m.StepsLeft = a - 1
	b7 = Fn6311(m, e, K)
	b = m.M
	a = m.StepsLeft
	aq = *(*float64)(unsafe.Add(b, uint32(K)+8))
	ar = *(*float64)(unsafe.Add(b, uint32(K)))
	switch b7&3 - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	m.StepsLeft = a - 1
	cy = Fn6312(m, ar, aq, 1)
	b = m.M
	a = m.StepsLeft
	u = cy
d:
	m.G0 = K + 16
	b8 = m.G0
	L = b8 - 16
	m.G0 = L
	aW = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(aW) <= 1072243195 {
		goto B
	}
	if 2146435072 <= uint32(aW) {
		v = base.F64_sub(e, e)
		goto e
	}
	m.StepsLeft = a - 1
	b9 = Fn6311(m, e, L)
	b = m.M
	a = m.StepsLeft
	as = *(*float64)(unsafe.Add(b, uint32(L)+8))
	at = *(*float64)(unsafe.Add(b, uint32(L)))
	switch b9&3 - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	m.StepsLeft = a - 1
	cD = Fn6310(m, at, as)
	b = m.M
	a = m.StepsLeft
	v = cD
e:
	m.G0 = L + 16
	f = base.F64_mul(base.F64_add(by, base.F64_mul(base.F64_mul(base.F64_mul(ac, float64(57.29577951308232)), u), base.F64_add(base.F64_mul(ac, v), float64(1)))), float64(0.017453292519943295))
	ca = m.G0
	N = ca - 16
	m.G0 = N
	aX = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(aX) <= 1072243195 {
		goto F
	}
	if 2146435072 <= uint32(aX) {
		w = base.F64_sub(f, f)
		goto f
	}
	m.StepsLeft = a - 1
	cb = Fn6311(m, f, N)
	b = m.M
	a = m.StepsLeft
	au = *(*float64)(unsafe.Add(b, uint32(N)+8))
	av = *(*float64)(unsafe.Add(b, uint32(N)))
	switch cb&3 - 1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	m.StepsLeft = a - 1
	cI = Fn6310(m, av, au)
	b = m.M
	a = m.StepsLeft
	w = cI
f:
	m.G0 = N + 16
	cc = m.G0
	O = cc - 16
	m.G0 = O
	aY = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(aY) <= 1072243195 {
		goto J
	}
	if 2146435072 <= uint32(aY) {
		goto K
	}
	m.StepsLeft = a - 1
	cd = Fn6311(m, f, O)
	b = m.M
	a = m.StepsLeft
	aw = *(*float64)(unsafe.Add(b, uint32(O)+8))
	ax = *(*float64)(unsafe.Add(b, uint32(O)))
	switch cd&3 - 1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	m.StepsLeft = a - 1
	cN = Fn6312(m, ax, aw, 1)
	b = m.M
	a = m.StepsLeft
	x = cN
g:
	m.G0 = O + 16
	g = base.F64_mul(base.F64_sqrt(base.F64_sub(float64(1), base.F64_mul(ac, ac))), x)
	y = base.F64_sub(w, ac)
	if base.F64_eq(y, y)&base.F64_eq(g, g) == 0 {
		goto O
	}
	bk = base.I64_reinterpret_f64(y)
	aZ = base.I32_wrap_i64(int64(uint64(bk) >> 32))
	bp = base.I32_wrap_i64(bk)
	if aZ-1072693248|bp == 0 {
		goto P
	}
	bq = int32(uint32(aZ)>>30) & 2
	aS = base.I64_reinterpret_f64(g)
	aj = bq | base.I32_wrap_i64(int64(uint64(aS)>>63))
	P = base.I32_wrap_i64(int64(uint64(aS)>>32)) & 2147483647
	if P|base.I32_wrap_i64(aS) == 0 {
		goto Q
	}
	ak = aZ & 2147483647
	if ak|bp == 0 {
		goto R
	}
	if ak == 2146435072 {
		goto S
	}
	if base.B2i32(P != 2146435072)&base.B2i32(uint32(P) <= uint32(ak+67108864)) == 0 {
		goto T
	}
	if bq != 0 {
		goto U
	}
V:
	m.StepsLeft = a - 1
	cT = Fn6308(m, base.F64_abs(base.F64_div(g, y)))
	b = m.M
	a = m.StepsLeft
	ad = cT
W:
	switch aj - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
		bc = ad
	}
s:
	h = bc
a:
	bd = base.F64_add(base.F64_add(base.F64_mul(ab, float64(4.70935e-05)), float64(282.9404)), base.F64_mul(h, float64(57.29577951308232)))
	if base.F64_ge(bd, float64(360)) != 0 {
		goto aa
	}
	bz = bd
ab:
	i = base.F64_mul(bz, float64(0.017453292519943295))
	ce = m.G0
	Q = ce - 16
	m.G0 = Q
	a0 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(a0) <= 1072243195 {
		goto ac
	}
	if 2146435072 <= uint32(a0) {
		z = base.F64_sub(i, i)
		goto h
	}
	m.StepsLeft = a - 1
	cf = Fn6311(m, i, Q)
	b = m.M
	a = m.StepsLeft
	ay = *(*float64)(unsafe.Add(b, uint32(Q)+8))
	az = *(*float64)(unsafe.Add(b, uint32(Q)))
	switch cf&3 - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
	}
	m.StepsLeft = a - 1
	cW = Fn6310(m, az, ay)
	b = m.M
	a = m.StepsLeft
	z = cW
h:
	m.G0 = Q + 16
	cg = m.G0
	R = cg - 16
	m.G0 = R
	a1 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(a1) <= 1072243195 {
		goto ag
	}
	if 2146435072 <= uint32(a1) {
		goto ah
	}
	m.StepsLeft = a - 1
	ch = Fn6311(m, i, R)
	b = m.M
	a = m.StepsLeft
	aA = *(*float64)(unsafe.Add(b, uint32(R)+8))
	aB = *(*float64)(unsafe.Add(b, uint32(R)))
	switch ch&3 - 1 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	}
	m.StepsLeft = a - 1
	c1 = Fn6312(m, aB, aA, 1)
	b = m.M
	a = m.StepsLeft
	A = c1
i:
	m.G0 = R + 16
	bA = base.F64_add(base.F64_mul(ab, float64(0.985647352)), float64(818.9874))
	bB = float64(0.002777777777777778)
	bC = float64(-360)
	bD = base.F64_add(l1, base.F64_add(base.F64_add(bA, base.F64_mul(base.F64_floor(base.F64_mul(bA, bB)), bC)), float64(180)))
	j = base.F64_mul(base.F64_add(base.F64_mul(ab, float64(-3.563e-07)), float64(23.4393)), float64(0.017453292519943295))
	ci = m.G0
	S = ci - 16
	m.G0 = S
	a2 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if uint32(a2) <= 1072243195 {
		goto al
	}
	if 2146435072 <= uint32(a2) {
		B = base.F64_sub(j, j)
		goto j
	}
	m.StepsLeft = a - 1
	cj = Fn6311(m, j, S)
	b = m.M
	a = m.StepsLeft
	aC = *(*float64)(unsafe.Add(b, uint32(S)+8))
	aD = *(*float64)(unsafe.Add(b, uint32(S)))
	switch cj&3 - 1 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	m.StepsLeft = a - 1
	c6 = Fn6310(m, aD, aC)
	b = m.M
	a = m.StepsLeft
	B = c6
j:
	m.G0 = S + 16
	be = base.F64_sqrt(base.F64_add(base.F64_mul(y, y), base.F64_mul(g, g)))
	bE = base.F64_mul(A, be)
	k = base.F64_mul(B, bE)
	C = base.F64_mul(be, z)
	if base.F64_eq(C, C)&base.F64_eq(k, k) == 0 {
		goto ap
	}
	bl = base.I64_reinterpret_f64(C)
	a3 = base.I32_wrap_i64(int64(uint64(bl) >> 32))
	br = base.I32_wrap_i64(bl)
	if a3-1072693248|br == 0 {
		goto aq
	}
	bs = int32(uint32(a3)>>30) & 2
	aT = base.I64_reinterpret_f64(k)
	al = bs | base.I32_wrap_i64(int64(uint64(aT)>>63))
	T = base.I32_wrap_i64(int64(uint64(aT)>>32)) & 2147483647
	if T|base.I32_wrap_i64(aT) == 0 {
		goto ar
	}
	am = a3 & 2147483647
	if am|br == 0 {
		goto as
	}
	if am == 2146435072 {
		goto at
	}
	if base.B2i32(T != 2146435072)&base.B2i32(uint32(T) <= uint32(am+67108864)) == 0 {
		goto au
	}
	if bs != 0 {
		goto av
	}
aw:
	m.StepsLeft = a - 1
	dc = Fn6308(m, base.F64_abs(base.F64_div(k, C)))
	b = m.M
	a = m.StepsLeft
	ae = dc
ax:
	switch al - 1 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
		bf = ae
	}
t:
	l = bf
b:
	bF = base.F64_sub(base.F64_add(bD, base.F64_mul(base.F64_floor(base.F64_mul(bD, bB)), bC)), base.F64_mul(l, float64(57.29577951308232)))
	bg = base.F64_add(base.F64_div(base.F64_add(bF, base.F64_mul(base.F64_floor(base.F64_add(base.F64_mul(bF, float64(0.002777777777777778)), float64(0.5))), float64(-360))), float64(-15)), float64(12))
	ck = m.G0
	U = ck - 16
	m.G0 = U
	a4 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if uint32(a4) <= 1072243195 {
		goto aB
	}
	if 2146435072 <= uint32(a4) {
		goto aC
	}
	m.StepsLeft = a - 1
	cl = Fn6311(m, j, U)
	b = m.M
	a = m.StepsLeft
	aE = *(*float64)(unsafe.Add(b, uint32(U)+8))
	aF = *(*float64)(unsafe.Add(b, uint32(U)))
	switch cl&3 - 1 {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	m.StepsLeft = a - 1
	df = Fn6312(m, aF, aE, 1)
	b = m.M
	a = m.StepsLeft
	D = df
k:
	m.G0 = U + 16
	t = base.F64_mul(D, bE)
	af = base.F64_sqrt(base.F64_add(base.F64_mul(C, C), base.F64_mul(k, k)))
	if base.F64_eq(af, af)&base.F64_eq(t, t) == 0 {
		goto aG
	}
	bm = base.I64_reinterpret_f64(af)
	a5 = base.I32_wrap_i64(int64(uint64(bm) >> 32))
	bt = base.I32_wrap_i64(bm)
	if a5-1072693248|bt == 0 {
		goto aH
	}
	bu = int32(uint32(a5)>>30) & 2
	aU = base.I64_reinterpret_f64(t)
	an = bu | base.I32_wrap_i64(int64(uint64(aU)>>63))
	V = base.I32_wrap_i64(int64(uint64(aU)>>32)) & 2147483647
	if V|base.I32_wrap_i64(aU) == 0 {
		goto aI
	}
	ao = a5 & 2147483647
	if ao|bt == 0 {
		goto aJ
	}
	if ao == 2146435072 {
		goto aK
	}
	if base.B2i32(V != 2146435072)&base.B2i32(uint32(V) <= uint32(ao+67108864)) == 0 {
		goto aL
	}
	if bu != 0 {
		goto aM
	}
aN:
	m.StepsLeft = a - 1
	dl = Fn6308(m, base.F64_abs(base.F64_div(t, af)))
	b = m.M
	a = m.StepsLeft
	ag = dl
aO:
	switch an - 1 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	default:
		bh = ag
	}
u:
	n = bh
c:
	if l4 != 0 {
		goto aS
	}
	bG = l3
aT:
	bH = base.F64_mul(bg, float64(3600))
	*(*int64)(unsafe.Add(b, uint32(l9))) = base.I64_trunc_sat_f64_s(base.F64_add(bH, bv))
	o = base.F64_mul(l2, float64(0.017453292519943295))
	cm = m.G0
	W = cm - 16
	m.G0 = W
	a6 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if uint32(a6) <= 1072243195 {
		goto aU
	}
	if 2146435072 <= uint32(a6) {
		E = base.F64_sub(o, o)
		goto l
	}
	m.StepsLeft = a - 1
	cn = Fn6311(m, o, W)
	b = m.M
	a = m.StepsLeft
	aG = *(*float64)(unsafe.Add(b, uint32(W)+8))
	aH = *(*float64)(unsafe.Add(b, uint32(W)))
	switch cn&3 - 1 {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2:
		goto aX
	default:
	}
	m.StepsLeft = a - 1
	do = Fn6310(m, aH, aG)
	b = m.M
	a = m.StepsLeft
	E = do
l:
	m.G0 = W + 16
	p = base.F64_mul(base.F64_mul(n, float64(57.29577951308232)), float64(0.017453292519943295))
	co = m.G0
	X = co - 16
	m.G0 = X
	a7 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(p))>>32)) & 2147483647
	if uint32(a7) <= 1072243195 {
		goto aY
	}
	if 2146435072 <= uint32(a7) {
		F = base.F64_sub(p, p)
		goto m
	}
	m.StepsLeft = a - 1
	cp = Fn6311(m, p, X)
	b = m.M
	a = m.StepsLeft
	aI = *(*float64)(unsafe.Add(b, uint32(X)+8))
	aJ = *(*float64)(unsafe.Add(b, uint32(X)))
	switch cp&3 - 1 {
	case 0:
		goto aZ
	case 1:
		goto a0
	case 2:
		goto a1
	default:
	}
	m.StepsLeft = a - 1
	dt = Fn6310(m, aJ, aI)
	b = m.M
	a = m.StepsLeft
	F = dt
m:
	m.G0 = X + 16
	cq = m.G0
	Y = cq - 16
	m.G0 = Y
	a8 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if uint32(a8) <= 1072243195 {
		goto a2
	}
	if 2146435072 <= uint32(a8) {
		goto a3
	}
	m.StepsLeft = a - 1
	cr = Fn6311(m, o, Y)
	b = m.M
	a = m.StepsLeft
	aK = *(*float64)(unsafe.Add(b, uint32(Y)+8))
	aL = *(*float64)(unsafe.Add(b, uint32(Y)))
	switch cr&3 - 1 {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	default:
	}
	m.StepsLeft = a - 1
	dy = Fn6312(m, aL, aK, 1)
	b = m.M
	a = m.StepsLeft
	G = dy
n:
	m.G0 = Y + 16
	cs = m.G0
	Z = cs - 16
	m.G0 = Z
	a9 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(p))>>32)) & 2147483647
	if uint32(a9) <= 1072243195 {
		goto a7
	}
	if 2146435072 <= uint32(a9) {
		goto a8
	}
	m.StepsLeft = a - 1
	ct = Fn6311(m, p, Z)
	b = m.M
	a = m.StepsLeft
	aM = *(*float64)(unsafe.Add(b, uint32(Z)+8))
	aN = *(*float64)(unsafe.Add(b, uint32(Z)))
	switch ct&3 - 1 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
	}
	m.StepsLeft = a - 1
	dD = Fn6312(m, aN, aM, 1)
	b = m.M
	a = m.StepsLeft
	H = dD
o:
	m.G0 = Z + 16
	J = base.F64_mul(bG, float64(0.017453292519943295))
	cu = m.G0
	aa = cu - 16
	m.G0 = aa
	ba = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(J))>>32)) & 2147483647
	if uint32(ba) <= 1072243195 {
		goto bc
	}
	if 2146435072 <= uint32(ba) {
		goto bd
	}
	m.StepsLeft = a - 1
	cv = Fn6311(m, J, aa)
	b = m.M
	a = m.StepsLeft
	aO = *(*float64)(unsafe.Add(b, uint32(aa)+8))
	aP = *(*float64)(unsafe.Add(b, uint32(aa)))
	switch cv&3 - 1 {
	case 0:
		goto be
	case 1:
		goto bf
	case 2:
		goto bg
	default:
	}
	m.StepsLeft = a - 1
	dI = Fn6312(m, aP, aO, 1)
	b = m.M
	a = m.StepsLeft
	I = dI
p:
	m.G0 = aa + 16
	q = base.F64_div(base.F64_sub(I, base.F64_mul(G, H)), base.F64_mul(E, F))
	if base.F64_ge(q, float64(1)) != 0 {
		goto bh
	}
	if base.F64_le(q, float64(-1)) != 0 {
		goto bi
	}
	ai = base.I64_reinterpret_f64(q)
	ap = base.I32_wrap_i64(int64(uint64(ai)>>32)) & 2147483647
	if 1072693248 <= uint32(ap) {
		goto bj
	}
	if uint32(ap) <= 1071644671 {
		goto bk
	}
	if ai < 0 {
		goto bl
	}
	bM = float64(1)
	d = base.F64_mul(base.F64_sub(bM, q), float64(0.5))
	bi = base.F64_sqrt(d)
	aQ = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bi) & -4294967296)
	bN = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bM)), bi), base.F64_div(base.F64_sub(d, base.F64_mul(aQ, aQ)), base.F64_add(bi, aQ))), aQ)
	bO = base.F64_add(bN, bN)
bm:
	ah = bO
q:
	bP = base.F64_div(base.F64_mul(ah, float64(57.29577951308232)), float64(15))
	bQ = base.F64_sub(bg, bP)
	bR = float64(3600)
	b1 = *(*int64)(unsafe.Add(b, uint32(c)+176))
	*(*int64)(unsafe.Add(b, uint32(l7))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bQ, bR), base.F64_convert_i64_s(b1)))
	bS = base.F64_add(bg, bP)
	b2 = *(*int64)(unsafe.Add(b, uint32(c)+176))
	*(*int64)(unsafe.Add(b, uint32(l8))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bS, bR), base.F64_convert_i64_s(b2)))
	*(*float64)(unsafe.Add(b, uint32(l5))) = bQ
	*(*float64)(unsafe.Add(b, uint32(l6))) = bS
	bb = 0
v:
	m.StepsLeft = a - 1
	Fn956(m, c)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0)+176)) = bT
		m.StepsLeft = a
		return bb
	}
r:
	m.StepsLeft = a
	return 0
w:
	if uint32(aV) < 1045430272 {
		u = e
		goto d
	}
	m.StepsLeft = a - 1
	cx = Fn6312(m, e, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	u = cx
	goto d
x:
	u = base.F64_sub(e, e)
	goto d
A:
	m.StepsLeft = a - 1
	cB = Fn6310(m, ar, aq)
	b = m.M
	a = m.StepsLeft
	u = base.F64_neg(cB)
	goto d
z:
	m.StepsLeft = a - 1
	cA = Fn6312(m, ar, aq, 1)
	b = m.M
	a = m.StepsLeft
	u = base.F64_neg(cA)
	goto d
y:
	m.StepsLeft = a - 1
	cz = Fn6310(m, ar, aq)
	b = m.M
	a = m.StepsLeft
	u = cz
	goto d
B:
	if uint32(aW) < 1044816030 {
		v = float64(1)
		goto e
	}
	m.StepsLeft = a - 1
	cC = Fn6310(m, e, float64(0))
	b = m.M
	a = m.StepsLeft
	v = cC
	goto e
E:
	m.StepsLeft = a - 1
	cG = Fn6312(m, at, as, 1)
	b = m.M
	a = m.StepsLeft
	v = cG
	goto e
D:
	m.StepsLeft = a - 1
	cF = Fn6310(m, at, as)
	b = m.M
	a = m.StepsLeft
	v = base.F64_neg(cF)
	goto e
C:
	m.StepsLeft = a - 1
	cE = Fn6312(m, at, as, 1)
	b = m.M
	a = m.StepsLeft
	v = base.F64_neg(cE)
	goto e
F:
	if uint32(aX) < 1044816030 {
		w = float64(1)
		goto f
	}
	m.StepsLeft = a - 1
	cH = Fn6310(m, f, float64(0))
	b = m.M
	a = m.StepsLeft
	w = cH
	goto f
I:
	m.StepsLeft = a - 1
	cL = Fn6312(m, av, au, 1)
	b = m.M
	a = m.StepsLeft
	w = cL
	goto f
H:
	m.StepsLeft = a - 1
	cK = Fn6310(m, av, au)
	b = m.M
	a = m.StepsLeft
	w = base.F64_neg(cK)
	goto f
G:
	m.StepsLeft = a - 1
	cJ = Fn6312(m, av, au, 1)
	b = m.M
	a = m.StepsLeft
	w = base.F64_neg(cJ)
	goto f
J:
	if uint32(aY) < 1045430272 {
		x = f
		goto g
	}
	m.StepsLeft = a - 1
	cM = Fn6312(m, f, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	x = cM
	goto g
K:
	x = base.F64_sub(f, f)
	goto g
N:
	m.StepsLeft = a - 1
	cQ = Fn6310(m, ax, aw)
	b = m.M
	a = m.StepsLeft
	x = base.F64_neg(cQ)
	goto g
M:
	m.StepsLeft = a - 1
	cP = Fn6312(m, ax, aw, 1)
	b = m.M
	a = m.StepsLeft
	x = base.F64_neg(cP)
	goto g
L:
	m.StepsLeft = a - 1
	cO = Fn6310(m, ax, aw)
	b = m.M
	a = m.StepsLeft
	x = cO
	goto g
O:
	h = base.F64_add(g, y)
	goto a
P:
	m.StepsLeft = a - 1
	cR = Fn6308(m, g)
	b = m.M
	a = m.StepsLeft
	h = cR
	goto a
Q:
	switch aj - 2 {
	case 0:
		goto bn
	case 1:
	default:
		bc = g
		goto s
	}
	h = float64(-3.141592653589793)
	goto a
bn:
	h = float64(3.141592653589793)
	goto a
R:
	h = base.F64_copysign(float64(1.5707963267948966), g)
	goto a
bo:
	cU = *(*float64)(unsafe.Add(b, uint32(aj<<3)+uint32(_consts[36])))
	bc = cU
	goto s
S:
	if P != 2146435072 {
		goto bo
	}
	cS = *(*float64)(unsafe.Add(b, uint32(aj<<3)+uint32(_consts[37])))
	h = cS
	goto a
T:
	h = base.F64_copysign(float64(1.5707963267948966), g)
	goto a
U:
	if uint32(P+67108864) < uint32(ak) {
		ad = float64(0)
		goto W
	}
	goto V
Z:
	h = base.F64_add(base.F64_add(ad, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
Y:
	h = base.F64_sub(float64(3.141592653589793), base.F64_add(ad, float64(-1.2246467991473532e-16)))
	goto a
X:
	h = base.F64_neg(ad)
	goto a
aa:
	bz = base.F64_add(bd, float64(-360))
	goto ab
ac:
	if uint32(a0) < 1044816030 {
		z = float64(1)
		goto h
	}
	m.StepsLeft = a - 1
	cV = Fn6310(m, i, float64(0))
	b = m.M
	a = m.StepsLeft
	z = cV
	goto h
af:
	m.StepsLeft = a - 1
	cZ = Fn6312(m, az, ay, 1)
	b = m.M
	a = m.StepsLeft
	z = cZ
	goto h
ae:
	m.StepsLeft = a - 1
	cY = Fn6310(m, az, ay)
	b = m.M
	a = m.StepsLeft
	z = base.F64_neg(cY)
	goto h
ad:
	m.StepsLeft = a - 1
	cX = Fn6312(m, az, ay, 1)
	b = m.M
	a = m.StepsLeft
	z = base.F64_neg(cX)
	goto h
ag:
	if uint32(a1) < 1045430272 {
		A = i
		goto i
	}
	m.StepsLeft = a - 1
	c0 = Fn6312(m, i, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	A = c0
	goto i
ah:
	A = base.F64_sub(i, i)
	goto i
ak:
	m.StepsLeft = a - 1
	c4 = Fn6310(m, aB, aA)
	b = m.M
	a = m.StepsLeft
	A = base.F64_neg(c4)
	goto i
aj:
	m.StepsLeft = a - 1
	c3 = Fn6312(m, aB, aA, 1)
	b = m.M
	a = m.StepsLeft
	A = base.F64_neg(c3)
	goto i
ai:
	m.StepsLeft = a - 1
	c2 = Fn6310(m, aB, aA)
	b = m.M
	a = m.StepsLeft
	A = c2
	goto i
al:
	if uint32(a2) < 1044816030 {
		B = float64(1)
		goto j
	}
	m.StepsLeft = a - 1
	c5 = Fn6310(m, j, float64(0))
	b = m.M
	a = m.StepsLeft
	B = c5
	goto j
ao:
	m.StepsLeft = a - 1
	c9 = Fn6312(m, aD, aC, 1)
	b = m.M
	a = m.StepsLeft
	B = c9
	goto j
an:
	m.StepsLeft = a - 1
	c8 = Fn6310(m, aD, aC)
	b = m.M
	a = m.StepsLeft
	B = base.F64_neg(c8)
	goto j
am:
	m.StepsLeft = a - 1
	c7 = Fn6312(m, aD, aC, 1)
	b = m.M
	a = m.StepsLeft
	B = base.F64_neg(c7)
	goto j
ap:
	l = base.F64_add(k, C)
	goto b
aq:
	m.StepsLeft = a - 1
	da = Fn6308(m, k)
	b = m.M
	a = m.StepsLeft
	l = da
	goto b
ar:
	switch al - 2 {
	case 0:
		goto bp
	case 1:
	default:
		bf = k
		goto t
	}
	l = float64(-3.141592653589793)
	goto b
bp:
	l = float64(3.141592653589793)
	goto b
as:
	l = base.F64_copysign(float64(1.5707963267948966), k)
	goto b
bq:
	dd = *(*float64)(unsafe.Add(b, uint32(al<<3)+uint32(_consts[36])))
	bf = dd
	goto t
at:
	if T != 2146435072 {
		goto bq
	}
	db = *(*float64)(unsafe.Add(b, uint32(al<<3)+uint32(_consts[37])))
	l = db
	goto b
au:
	l = base.F64_copysign(float64(1.5707963267948966), k)
	goto b
av:
	if uint32(T+67108864) < uint32(am) {
		ae = float64(0)
		goto ax
	}
	goto aw
aA:
	l = base.F64_add(base.F64_add(ae, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
az:
	l = base.F64_sub(float64(3.141592653589793), base.F64_add(ae, float64(-1.2246467991473532e-16)))
	goto b
ay:
	l = base.F64_neg(ae)
	goto b
aB:
	if uint32(a4) < 1045430272 {
		D = j
		goto k
	}
	m.StepsLeft = a - 1
	de = Fn6312(m, j, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	D = de
	goto k
aC:
	D = base.F64_sub(j, j)
	goto k
aF:
	m.StepsLeft = a - 1
	di = Fn6310(m, aF, aE)
	b = m.M
	a = m.StepsLeft
	D = base.F64_neg(di)
	goto k
aE:
	m.StepsLeft = a - 1
	dh = Fn6312(m, aF, aE, 1)
	b = m.M
	a = m.StepsLeft
	D = base.F64_neg(dh)
	goto k
aD:
	m.StepsLeft = a - 1
	dg = Fn6310(m, aF, aE)
	b = m.M
	a = m.StepsLeft
	D = dg
	goto k
aG:
	n = base.F64_add(t, af)
	goto c
aH:
	m.StepsLeft = a - 1
	dj = Fn6308(m, t)
	b = m.M
	a = m.StepsLeft
	n = dj
	goto c
aI:
	switch an - 2 {
	case 0:
		goto br
	case 1:
	default:
		bh = t
		goto u
	}
	n = float64(-3.141592653589793)
	goto c
br:
	n = float64(3.141592653589793)
	goto c
aJ:
	n = base.F64_copysign(float64(1.5707963267948966), t)
	goto c
bs:
	dm = *(*float64)(unsafe.Add(b, uint32(an<<3)+uint32(_consts[36])))
	bh = dm
	goto u
aK:
	if V != 2146435072 {
		goto bs
	}
	dk = *(*float64)(unsafe.Add(b, uint32(an<<3)+uint32(_consts[37])))
	n = dk
	goto c
aL:
	n = base.F64_copysign(float64(1.5707963267948966), t)
	goto c
aM:
	if uint32(V+67108864) < uint32(ao) {
		ag = float64(0)
		goto aO
	}
	goto aN
aR:
	n = base.F64_add(base.F64_add(ag, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto c
aQ:
	n = base.F64_sub(float64(3.141592653589793), base.F64_add(ag, float64(-1.2246467991473532e-16)))
	goto c
aP:
	n = base.F64_neg(ag)
	goto c
aS:
	bG = base.F64_add(l3, base.F64_div(float64(-0.2666), be))
	goto aT
aU:
	if uint32(a6) < 1044816030 {
		E = float64(1)
		goto l
	}
	m.StepsLeft = a - 1
	dn = Fn6310(m, o, float64(0))
	b = m.M
	a = m.StepsLeft
	E = dn
	goto l
aX:
	m.StepsLeft = a - 1
	dr = Fn6312(m, aH, aG, 1)
	b = m.M
	a = m.StepsLeft
	E = dr
	goto l
aW:
	m.StepsLeft = a - 1
	dq = Fn6310(m, aH, aG)
	b = m.M
	a = m.StepsLeft
	E = base.F64_neg(dq)
	goto l
aV:
	m.StepsLeft = a - 1
	dp = Fn6312(m, aH, aG, 1)
	b = m.M
	a = m.StepsLeft
	E = base.F64_neg(dp)
	goto l
aY:
	if uint32(a7) < 1044816030 {
		F = float64(1)
		goto m
	}
	m.StepsLeft = a - 1
	ds = Fn6310(m, p, float64(0))
	b = m.M
	a = m.StepsLeft
	F = ds
	goto m
a1:
	m.StepsLeft = a - 1
	dw = Fn6312(m, aJ, aI, 1)
	b = m.M
	a = m.StepsLeft
	F = dw
	goto m
a0:
	m.StepsLeft = a - 1
	dv = Fn6310(m, aJ, aI)
	b = m.M
	a = m.StepsLeft
	F = base.F64_neg(dv)
	goto m
aZ:
	m.StepsLeft = a - 1
	du = Fn6312(m, aJ, aI, 1)
	b = m.M
	a = m.StepsLeft
	F = base.F64_neg(du)
	goto m
a2:
	if uint32(a8) < 1045430272 {
		G = o
		goto n
	}
	m.StepsLeft = a - 1
	dx = Fn6312(m, o, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	G = dx
	goto n
a3:
	G = base.F64_sub(o, o)
	goto n
a6:
	m.StepsLeft = a - 1
	dB = Fn6310(m, aL, aK)
	b = m.M
	a = m.StepsLeft
	G = base.F64_neg(dB)
	goto n
a5:
	m.StepsLeft = a - 1
	dA = Fn6312(m, aL, aK, 1)
	b = m.M
	a = m.StepsLeft
	G = base.F64_neg(dA)
	goto n
a4:
	m.StepsLeft = a - 1
	dz = Fn6310(m, aL, aK)
	b = m.M
	a = m.StepsLeft
	G = dz
	goto n
a7:
	if uint32(a9) < 1045430272 {
		H = p
		goto o
	}
	m.StepsLeft = a - 1
	dC = Fn6312(m, p, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	H = dC
	goto o
a8:
	H = base.F64_sub(p, p)
	goto o
bb:
	m.StepsLeft = a - 1
	dG = Fn6310(m, aN, aM)
	b = m.M
	a = m.StepsLeft
	H = base.F64_neg(dG)
	goto o
ba:
	m.StepsLeft = a - 1
	dF = Fn6312(m, aN, aM, 1)
	b = m.M
	a = m.StepsLeft
	H = base.F64_neg(dF)
	goto o
a9:
	m.StepsLeft = a - 1
	dE = Fn6310(m, aN, aM)
	b = m.M
	a = m.StepsLeft
	H = dE
	goto o
bc:
	if uint32(ba) < 1045430272 {
		I = J
		goto p
	}
	m.StepsLeft = a - 1
	dH = Fn6312(m, J, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	I = dH
	goto p
bd:
	I = base.F64_sub(J, J)
	goto p
bg:
	m.StepsLeft = a - 1
	dL = Fn6310(m, aP, aO)
	b = m.M
	a = m.StepsLeft
	I = base.F64_neg(dL)
	goto p
bf:
	m.StepsLeft = a - 1
	dK = Fn6312(m, aP, aO, 1)
	b = m.M
	a = m.StepsLeft
	I = base.F64_neg(dK)
	goto p
be:
	m.StepsLeft = a - 1
	dJ = Fn6310(m, aP, aO)
	b = m.M
	a = m.StepsLeft
	I = dJ
	goto p
bh:
	bY = *(*int64)(unsafe.Add(b, uint32(c)+176))
	bn = base.I64_trunc_sat_f64_s(base.F64_add(bH, base.F64_convert_i64_s(bY)))
	*(*int64)(unsafe.Add(b, uint32(l8))) = bn
	*(*int64)(unsafe.Add(b, uint32(l7))) = bn
	bb = -1
	goto v
bi:
	bZ = *(*int64)(unsafe.Add(b, uint32(l0)+176))
	bo = 43200
	*(*int64)(unsafe.Add(b, uint32(l7))) = bZ - bo
	b0 = *(*int64)(unsafe.Add(b, uint32(l0)+176))
	*(*int64)(unsafe.Add(b, uint32(l8))) = b0 + bo
	bb = 1
	goto v
bj:
	if base.I32_wrap_i64(ai)|(ap-1072693248) != 0 {
		ah = base.F64_div(float64(0), base.F64_sub(q, q))
		goto q
	}
	if 0 <= ai {
		goto bt
	}
	bI = float64(3.141592653589793)
bu:
	ah = bI
	goto q
bt:
	bI = float64(0)
	goto bu
bk:
	if uint32(ap) < 1012924417 {
		bO = float64(1.5707963267948966)
		goto bm
	}
	s = base.F64_mul(q, q)
	ah = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(q, base.F64_div(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), q), float64(1.5707963267948966))
	goto q
bl:
	bJ = float64(1)
	r = base.F64_mul(base.F64_add(q, bJ), float64(0.5))
	bK = base.F64_sqrt(r)
	bL = base.F64_sub(float64(1.5707963267948966), base.F64_add(bK, base.F64_add(base.F64_mul(bK, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bJ))), float64(-6.123233995736766e-17))))
	ah = base.F64_add(bL, bL)
	goto q
}
func Fn1249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cp, bg, f, D, s, cq, X, aI, Y, cr, Z, aJ, aa, cs, bh int32
	var ab, aK, ac, ct, bi, x, y, Q, cu, ad, aL, cv, bj, bk, bl, bm int32
	var aM, bn, aN, E, F, ae, bo, cw, bp, bq, br, cx, cy, cz, cA, cB int32
	var af, R, cC, aO, cD, cE, G, cF, S, cG, bs, aP, cH, ag, bt, bu int32
	var t, h, o, ah, cI, bv, ai, aQ, aj, cJ, bw, ak, aR, al, cK, aS int32
	var am, aT, an, cL, bx, by, z, A, T, cM, ao, aU, cN, bz, bA, bB int32
	var bC, aV, bD, aW, H, I, ap, bE, cO, bF, bG, e, aX, g, aq, bH int32
	var l, bI, cP, cQ, d, ar, bJ, bK, bL, J, aY, cR, bM, bN, u, as int32
	var cS, at, aZ, au, cT, av, a0, aw, cU, bO, ax, a1, ay, cV, bP, B int32
	var C, U, cW, az, a2, cX, bQ, bR, bS, bT, a3, bU, a4, K, L, aA int32
	var bV, cY, bW, bX, N, aB, bY, q, a5, V, v, bZ, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, w, b0, O, c7, b1, a6, c8, b2, a7, c9, b3, a8 int32
	var da, b4, a9, db, b5, ba, dc, b6, b7, dd, b8, de, df, dg, dh, P int32
	var b9, di, dj, dk, dl, ca, dm, dn, do, dp, cb, cc, aC, c, dq, r int32
	var cd, ce, aD, aE, cf, k, p, dr, ds, j, i, dt, du, cg, ch, dv int32
	var dw, dx, bb, bc, dy, dz, dA, dB, ci, aF, n, dC, dD, cj, ck, dE int32
	var dF, dG, bd, be, dH, dI, dJ, dK, cl, aG, cm, dL, bf, aH, dM, cn int32
	var co int32
	W = 0
	cp = m.G0
	bg = 16
	f = cp - bg
	m.G0 = f
	D = l0 + bg
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(D&3 == W)|base.B2i32(s == W) == W {
		goto G
	}
	x = D
	y = s
	Q = base.B2i32(s != W)
h:
	if Q == 0 {
		goto s
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(38 == cu)|base.B2i32(uint32(y) < 4) == 0 {
		goto H
	}
	bn = x
	aN = y
I:
	if aN == 0 {
		goto s
	}
	E = bn
	F = aN
d:
	ae = E
	bo = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 38 == cw {
		goto K
	}
	bp = 1
	bq = bo - bp
	if bq != 0 {
		ae = ae + bp
		bo = bq
		goto J
	}
s:
	br = 0
L:
	if br == 0 {
		goto M
	}
	if l1 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cz = Fn1250(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = cB
	R = cz
O:
	cC = base.I32_div_u_s(af, int32(5))
	aO = af + cC + 2
	if uint32(aO) < uint32(af) {
		goto P
	}
	m.StepsLeft = b - 1
	G = Fn4873(m, aO&-8+24)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	S = l2 & 48
	if l1 != 0 {
		goto Q
	}
	if S != 0 {
		goto R
	}
	bs = 9057140
S:
	aP = bs
T:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = D + cH
	bt = 0
	bu = G + 16
	t = bu
	h = D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= uint32(h) {
		aH = t
		goto o
	}
	o = ag - h
	ah = 0
	if base.B2i32(h&3 == ah)|base.B2i32(o == ah) == ah {
		goto U
	}
	z = h
	A = o
	T = base.B2i32(o != ah)
i:
	if T == 0 {
		goto t
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(38 == cM)|base.B2i32(uint32(A) < 4) == 0 {
		goto V
	}
	bD = z
	aW = A
W:
	if aW == 0 {
		goto t
	}
	H = bD
	I = aW
e:
	ap = H
	bE = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 38 == cO {
		goto Y
	}
	bF = 1
	bG = bE - bF
	if bG != 0 {
		ap = ap + bF
		bE = bG
		goto X
	}
t:
	e = 0
Z:
	if e == 0 {
		goto aa
	}
	if h != e {
		goto ab
	}
	g = t
ac:
	aq = ag - e
	if aq <= 3 {
		goto ad
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bH
	l = e + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bI == 35 {
		goto ae
	}
	bM = 32
	bN = ag - l
	if bM <= bN {
		goto af
	}
	u = bN
ag:
	as = 0
	if base.B2i32(l&3 == as)|base.B2i32(u == as) == as {
		goto ah
	}
	B = l
	C = u
	U = base.B2i32(u != as)
j:
	if U == 0 {
		goto u
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(59 == cW)|base.B2i32(uint32(C) < 4) == 0 {
		goto ai
	}
	bU = B
	a4 = C
aj:
	if a4 == 0 {
		goto u
	}
	K = bU
	L = a4
f:
	aA = K
	bV = L
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if 59 == cY {
		goto al
	}
	bW = 1
	bX = bV - bW
	if bX != 0 {
		aA = aA + bW
		bV = bX
		goto ak
	}
u:
	N = 0
am:
	if base.B2i32(N == 0)|base.B2i32(N == l) != 0 {
		goto c
	}
	aB = N - l
	bY = 0
	q = 5381
	a5 = bY
	V = bY
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l + a5
	bZ = aB + V
	if 8 <= uint32(bZ) {
		goto ao
	}
	O = l - V
	switch bZ - 1 {
	case 0:
		goto ap
	case 1:
		b5 = q
		ba = O
		goto v
	case 2:
		goto aq
	case 3:
		b3 = q
		a8 = O
		goto w
	case 4:
		goto ar
	case 5:
		b1 = q
		a6 = O
		goto x
	case 6:
		goto as
	default:
		b8 = q
	}
at:
	de = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aP)))
	dg = base.I32_rem_u_s(b8|-2147483648, df)
	dh = *(*int32)(unsafe.Add(a, uint32(de+dg<<2)))
	P = dh
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if b9 == 0 {
		goto av
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(P+4))))
	if aB != di {
		goto y
	}
	m.StepsLeft = b - 1
	dj = Fn6380(m, l, b9, aB)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		goto y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(P+12)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = dl
	ca = 0
aw:
	if ca != -1 {
		goto ax
	}
	if base.B2i32(bI != 97)|base.B2i32(S != 32)|base.B2i32(aB != 4) != 0 {
		goto c
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dn != 112 {
		goto c
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if do != 111 {
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dp != 115 {
		goto c
	}
	cb = 39
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb
	cc = cb
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	aC = N
	c = cc
az:
	if base.B2i32(l2&1 == bt)&base.B2i32(c == 39)|base.B2i32(l2&2 == bt)&base.B2i32(c == 34) != 0 {
		goto p
	}
	if R == 0 {
		goto aA
	}
	r = -1
	switch R - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		aD = 127
		aE = 9145504
		goto k
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	case 8, 9, 10:
		goto aI
	case 11, 12:
		goto aJ
	default:
		p = r
	}
b:
	if p == -1 {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dr != 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = ds
	i = 0
aK:
	switch R {
	case 0:
		goto aL
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto z
	default:
		ci = 0
	}
aM:
	aF = ci
q:
	n = aF + g
	if i != 0 {
		goto aN
	}
	cm = n
aO:
	t = cm
	h = aC + 1
	goto n
A:
	m.G0 = f + 16
	m.StepsLeft = b
	return cn
l:
	cn = l0
	goto A
G:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cq == 38 {
		goto aP
	}
	X = s - 1
	aI = 0
	Y = l0 + 17
	if base.B2i32(Y&3 == aI)|base.B2i32(X == aI) != 0 {
		x = Y
		y = X
		Q = base.B2i32(X != aI)
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cr == 38 {
		E = Y
		F = X
		goto d
	}
	Z = s - 2
	aJ = 0
	aa = l0 + 18
	if base.B2i32(aa&3 == aJ)|base.B2i32(Z == aJ) != 0 {
		x = aa
		y = Z
		Q = base.B2i32(Z != aJ)
		goto h
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cs == 38 {
		E = aa
		F = Z
		goto d
	}
	bh = 3
	ab = s - bh
	aK = 0
	ac = l0 + 19
	if base.B2i32(ac&bh == aK)|base.B2i32(ab == aK) != 0 {
		x = ac
		y = ab
		Q = base.B2i32(ab != aK)
		goto h
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ct == 38 {
		E = ac
		F = ab
		goto d
	}
	bi = s - 4
	x = l0 + 20
	y = bi
	Q = base.B2i32(bi != 0)
	goto h
aP:
	E = D
	F = s
	goto d
H:
	ad = x
	aL = y
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	bj = cv ^ 640034342
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		E = ad
		F = aL
		goto d
	}
	bl = 4
	bm = ad + bl
	aM = aL - bl
	if 3 < uint32(aM) {
		ad = bm
		aL = aM
		goto aQ
	}
	bn = bm
	aN = aM
	goto I
K:
	br = ae
	goto L
M:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cx&64 != 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cy + 1
	goto l
N:
	af = s
	R = 1
	goto O
m:
	m.StepsLeft = b
	return 0
P:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cD&64 != 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cE + 1
	goto l
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>2))+uint32(_consts[38])))
	aP = cG
	goto T
R:
	bs = 9057132
	goto S
aR:
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aH - bu
	cn = G
	goto A
o:
	goto aR
U:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cI == 38 {
		goto aS
	}
	bv = 1
	ai = o - bv
	aQ = 0
	aj = h + bv
	if base.B2i32(aj&3 == aQ)|base.B2i32(ai == aQ) != 0 {
		z = aj
		A = ai
		T = base.B2i32(ai != aQ)
		goto i
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cJ == 38 {
		H = aj
		I = ai
		goto e
	}
	bw = 2
	ak = o - bw
	aR = 0
	al = h + bw
	if base.B2i32(al&3 == aR)|base.B2i32(ak == aR) != 0 {
		z = al
		A = ak
		T = base.B2i32(ak != aR)
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cK == 38 {
		H = al
		I = ak
		goto e
	}
	aS = 3
	am = o - aS
	aT = 0
	an = h + aS
	if base.B2i32(an&aS == aT)|base.B2i32(am == aT) != 0 {
		z = an
		A = am
		T = base.B2i32(am != aT)
		goto i
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cL == 38 {
		H = an
		I = am
		goto e
	}
	bx = 4
	by = o - bx
	z = h + bx
	A = by
	T = base.B2i32(by != 0)
	goto i
aS:
	H = h
	I = o
	goto e
V:
	ao = z
	aU = A
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	bz = cN ^ 640034342
	bA = -2139062144
	if (16843008-bz|bz)&bA != bA {
		H = ao
		I = aU
		goto e
	}
	bB = 4
	bC = ao + bB
	aV = aU - bB
	if 3 < uint32(aV) {
		ao = bC
		aU = aV
		goto aT
	}
	bD = bC
	aW = aV
	goto W
Y:
	e = ap
	goto Z
aa:
	if o != 0 {
		goto aU
	}
aV:
	aH = o + t
	goto o
aU:
	base.MemoryCopy(m, t, h, o)
	goto aV
ab:
	aX = e - h
	if aX != 0 {
		goto aW
	}
aX:
	g = aX + t
	goto ac
aW:
	base.MemoryCopy(m, t, h, aX)
	goto aX
ad:
	if aq != 0 {
		goto aY
	}
aZ:
	aH = aq + g
	goto o
aY:
	base.MemoryCopy(m, g, e, aq)
	goto aZ
p:
	bf = aC - e
	if bf != 0 {
		goto a0
	}
a1:
	t = bf + g
	h = aC
	goto n
c:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dL)
	t = g + 1
	h = l
	goto n
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 2
	m.StepsLeft = b - 1
	cP = Fn1252(m, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto m
	}
	if cP == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(l1 == 0)&(base.B2i32(63 < uint32(d))|base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(d))%64)&-5764608364847824897 != 0)) != 0 {
		goto c
	}
	ar = 1
	switch base.I32_rotl(S, int32(28)) {
	case 0:
		goto a2
	case 1, 2:
		goto a3
	case 3:
		goto a4
	default:
		J = ar
	}
g:
	aY = J
B:
	if base.B2i32(aY == 0)|base.B2i32(S == 48)&base.B2i32(d == 13) != 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = cR
	c = d
	goto az
a3:
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto a5
	}
	bL = 0
a6:
	if base.B2i32(uint32(d-32) < 55264)|bL != 0 {
		J = ar
		goto g
	}
	J = base.B2i32(uint32(d-65536) < 4294967294) & base.B2i32(uint32(d-57344) < 1056768)
	goto g
a4:
	if base.B2i32(d != 11)&base.B2i32(uint32(d-9) < 5)|(base.B2i32(uint32(d-32) < 95)|base.B2i32(uint32(d-160) < 55136)) != 0 {
		J = ar
		goto g
	}
	bK = 65534
	if base.B2i32(d&bK == bK)|base.B2i32(uint32(d-1114112) < 4293910528) != 0 {
		J = 0
		goto g
	}
	aY = base.B2i32(uint32(d-65008) < 4294967264)
	goto B
a2:
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto a7
	}
	bJ = 0
a8:
	if base.B2i32(uint32(d-32) < 95)|bJ|base.B2i32(uint32(d-160) < 55136) != 0 {
		J = ar
		goto g
	}
	aY = base.B2i32(uint32(d-57344) < 1056768)
	goto B
a7:
	bJ = base.B2i32(uint32(d) <= 13)
	goto a8
a5:
	bL = base.B2i32(uint32(d) <= 13)
	goto a6
af:
	u = bM
	goto ag
ah:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cS == 59 {
		goto a9
	}
	at = u - 1
	aZ = 0
	au = e + 2
	if base.B2i32(au&3 == aZ)|base.B2i32(at == aZ) != 0 {
		B = au
		C = at
		U = base.B2i32(at != aZ)
		goto j
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cT == 59 {
		K = au
		L = at
		goto f
	}
	av = u - 2
	a0 = 0
	co = 3
	aw = e + co
	if base.B2i32(aw&co == a0)|base.B2i32(av == a0) != 0 {
		B = aw
		C = av
		U = base.B2i32(av != a0)
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cU == 59 {
		K = aw
		L = av
		goto f
	}
	bO = 3
	ax = u - bO
	a1 = 0
	ay = e + 4
	if base.B2i32(ay&bO == a1)|base.B2i32(ax == a1) != 0 {
		B = ay
		C = ax
		U = base.B2i32(ax != a1)
		goto j
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cV == 59 {
		K = ay
		L = ax
		goto f
	}
	bP = u - 4
	B = e + 5
	C = bP
	U = base.B2i32(bP != 0)
	goto j
a9:
	K = l
	L = u
	goto f
ai:
	az = B
	a2 = C
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(az)))
	bQ = cX ^ 993737531
	bR = -2139062144
	if (16843008-bQ|bQ)&bR != bR {
		K = az
		L = a2
		goto f
	}
	bS = 4
	bT = az + bS
	a3 = a2 - bS
	if 3 < uint32(a3) {
		az = bT
		a2 = a3
		goto ba
	}
	bU = bT
	a4 = a3
	goto aj
al:
	N = aA
	goto am
ao:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(v+7))))
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(v+6))))
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(v+5))))
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(v+4))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	w = 33
	b0 = 8
	q = cZ + (c0+(c1+(c2+(c3+(c4+(c5+(c6+q*w)*w)*w)*w)*w)*w)*w)*w
	a5 = a5 + b0
	V = V - b0
	goto an
C:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	b8 = dd + b6*33
	goto at
v:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	b6 = dc + b5*33
	b7 = ba + 1
	goto C
D:
	db = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	b5 = db + b4*33
	ba = a9 + 1
	goto v
w:
	da = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	b4 = da + b3*33
	a9 = a8 + 1
	goto D
E:
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	b3 = c9 + b2*33
	a8 = a7 + 1
	goto w
x:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	b2 = c8 + b1*33
	a7 = a6 + 1
	goto E
as:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	b1 = c7 + q*33
	a6 = l - V + 1
	goto x
ap:
	b6 = q
	b7 = O
	goto C
aq:
	b4 = q
	a9 = O
	goto D
ar:
	b2 = q
	a7 = O
	goto E
av:
	ca = -1
	goto aw
y:
	P = P + 16
	goto au
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cc = dm
	goto ay
aA:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = c
	i = dq
	goto aK
a:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = k
	p = 0
	goto b
aI:
	if 93 < uint32(c-32) {
		p = r
		goto b
	}
	k = c
	goto a
aJ:
	if c == 92 {
		p = r
		goto b
	}
	if 4294967202 <= uint32(c-126) {
		k = c
		goto a
	}
	p = r
	goto b
k:
	if uint32(c) < 128 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	cf = Fn1265(m, aE, c, aD)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		k = cf
		goto a
	}
	p = r
	goto b
aF:
	aD = 128
	aE = 9146528
	goto k
aH:
	aD = 128
	aE = 9146016
	goto k
aG:
	if c == 127 {
		p = r
		goto b
	}
	aD = 128
	aE = 9144992
	goto k
aC:
	if base.B2i32(uint32(c) < 128)|base.B2i32(uint32(c-160) < 96) != 0 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn1265(m, 9144880, c, 27)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		k = ce
		goto a
	}
	p = r
	goto b
aD:
	if base.B2i32(uint32(c) < 164)|base.B2i32(uint32(c-191) < 65) != 0 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn1265(m, 9144768, c, 27)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		k = cd
		goto a
	}
	p = r
	goto b
aE:
	if base.B2i32(c == 173)|base.B2i32(uint32(c) < 161) != 0 {
		k = c
		goto a
	}
	if c == 8470 {
		goto bb
	}
	if c == 167 {
		goto bc
	}
	if base.B2i32(c == 1037)|base.B2i32(94 < uint32(c-1025))|(base.B2i32(c == 1104)|base.B2i32(c == 1117)) != 0 {
		p = r
		goto b
	}
	k = c - 864
	goto a
aB:
	if uint32(c) <= 255 {
		k = c
		goto a
	}
	p = r
	goto b
bb:
	k = 240
	goto a
bc:
	k = 253
	goto a
z:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	ci = 1
	goto aM
aL:
	if uint32(j) <= 127 {
		goto z
	}
	if uint32(j) <= 2047 {
		goto bd
	}
	if uint32(j) <= 65535 {
		goto be
	}
	bb = 63
	bc = 128
	dy = j&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(dy)
	dz = int32(uint32(j)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dz)
	dA = int32(uint32(j)>>6)&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dA)
	dB = int32(uint32(j)>>12)&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dB)
	aF = 4
	goto q
bd:
	dt = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dt)
	du = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(du)
	aF = 2
	goto q
be:
	cg = 63
	ch = 128
	dv = j&cg | ch
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dv)
	dw = int32(uint32(j)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dw)
	dx = int32(uint32(j)>>6)&cg | ch
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dx)
	aF = 3
	goto q
aN:
	switch R {
	case 0:
		goto bf
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto F
	default:
		cl = 0
	}
bg:
	aG = cl
r:
	cm = aG + n
	goto aO
F:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(i)
	cl = 1
	goto bg
bf:
	if uint32(i) <= 127 {
		goto F
	}
	if uint32(i) <= 2047 {
		goto bh
	}
	if uint32(i) <= 65535 {
		goto bi
	}
	bd = 63
	be = 128
	dH = i&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(dH)
	dI = int32(uint32(i)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dI)
	dJ = int32(uint32(i)>>6)&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(dJ)
	dK = int32(uint32(i)>>12)&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dK)
	aG = 4
	goto r
bh:
	dC = i&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dC)
	dD = int32(uint32(i)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dD)
	aG = 2
	goto r
bi:
	cj = 63
	ck = 128
	dE = i&cj | ck
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(dE)
	dF = int32(uint32(i)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dF)
	dG = int32(uint32(i)>>6)&cj | ck
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dG)
	aG = 3
	goto r
a0:
	base.MemoryCopy(m, g, e, bf)
	goto a1
}
func Fn1416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bL, c, aJ, n, B, bM, bN, aK, aL, S, T, U, V, bO, bP, aM int32
	var aN, W, aO, bQ, bR, bS, bT, aP, bU, C, bV, aQ, aR, X, Y, Z int32
	var aa, bW, bX, aS, aT, ab, bY, D, aU, bZ, E, b0, o, p, b1, aV int32
	var b2, aW, g, aX, b3, b4, ac, ad, b5, aY, ae, aZ, F, G, b6, a0 int32
	var b7, b8, a1, af, a2, ag, H, b9, a3, ca, cb, cc, cd, ah, q, I int32
	var a4, ai, ce, J, a5, r, cf, aj, ak, a6, a7, i, K, cg, ch, a8 int32
	var j, ci, cj, ck, cl, cm, cn, co, cp, L, N, cq, s, t, cr, a9 int32
	var cs, ba, h, O, bb, bc, bd, al, u, am, v, an, be, ct, cu, ao int32
	var bf, bg, bh, ap, aq, cv, cw, cx, bi, bj, bk, ar, w, as, x, at int32
	var bl, cy, cz, au, bm, bn, bo, av, aw, cA, cB, cC, bp, ax, bq, y int32
	var cD, cE, br, bs, z, bt, bu, cF, bv, cG, cH, cI, cJ, cK, P, k int32
	var ay, bw, Q, bx, d, az, A, e, by, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, f, bz, l, cT, bA, aA, cU, bB, aB, cV, bC, aC, cW, bD, aD int32
	var cX, bE, aE, cY, bF, bG, cZ, aF, bH, c0, bI, bJ, R, c1, aG, c2 int32
	var c3, aH, bK, c4, c5, c6, aI, c7, c8 int32
	_ = b3
	bL = m.G0
	c = bL - 32
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, _consts[39]))
	if aJ != 0 {
		goto z
	}
	n = l4
A:
	switch l3 - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
z:
	n = aJ
	goto A
h:
	P = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = br + P
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bw = 0
	if base.B2i32(base.B2i32(ay == 9)|base.B2i32(ay == 61) == bw)&base.B2i32(ay != 32) == bw {
		goto F
	}
	Q = z - P - 4
	bx = 0
	d = 5381
	az = bx
	A = bx
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = k + az
	by = Q + A
	if 8 <= uint32(by) {
		goto H
	}
	l = k - A
	switch by - 1 {
	case 0:
		goto I
	case 1:
		bE = d
		aE = l
		goto i
	case 2:
		goto J
	case 3:
		bC = d
		aC = l
		goto j
	case 4:
		goto K
	case 5:
		bA = d
		aA = l
		goto k
	case 6:
		goto L
	default:
		aF = d
	}
M:
	bH = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bI = bH + (c0|aF)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == -1 {
		goto O
	}
	R = bJ + bH
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if c1 != aF|-2147483648 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aG == 0 {
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if c2 != Q {
		goto e
	}
	m.StepsLeft = b - 1
	c3 = Fn6380(m, aG+16, k, Q)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		aH = R
		goto l
	}
e:
	bI = R + 12
	goto N
m:
	cK = 0
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(cK)
	goto b
P:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	m.StepsLeft = b - 1
	cH = Fn4882(m, bv+16, cG)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cH
	m.StepsLeft = b - 1
	Fn70(m, 11208000, c+8)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
C:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(O) < 4 {
		goto m
	}
	bb = h + 16
	bc = 8538137
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bd != 0 {
		goto Q
	}
	bh = bc
R:
	ap = bh
	aq = 0
n:
	m.StepsLeft = b - 1
	cv = Fn6299(m, aq)
	a = m.M
	b = m.StepsLeft
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	m.StepsLeft = b - 1
	cx = Fn6299(m, cw)
	a = m.M
	b = m.StepsLeft
	if cv-cx == 0 {
		goto S
	}
	bj = 8523968
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bk != 0 {
		goto T
	}
	bo = bj
U:
	av = bo
	aw = 0
o:
	m.StepsLeft = b - 1
	cA = Fn6299(m, aw)
	a = m.M
	b = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	m.StepsLeft = b - 1
	cC = Fn6299(m, cB)
	a = m.M
	b = m.StepsLeft
	if cA-cC != 0 {
		goto m
	}
	bp = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(bp)
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(bp)
	ax = h + 20
	bq = O - 4
	y = ax
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < uint32(ax+bq) {
		goto W
	}
	br = ax
	bs = bq
X:
	if bs == 0 {
		goto b
	}
	z = O
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 4 {
		goto h
	}
	bt = h + 15 + z
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if base.B2i32(bu != 92)&base.B2i32(bu != 47) != 0 {
		goto h
	}
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(cF)
	z = z - 1
	goto Y
D:
	if l1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aX == 0 {
		goto Z
	}
	ac = aX
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ad+(b5|ac)<<2)))
	if aY == -1 {
		goto p
	}
	ae = aY + ad
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if aZ == g {
		ag = ae
		goto q
	}
	F = ae
	G = aZ
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if base.B2i32(G == 0)|base.B2i32(b6 != ac) != 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if a0 != b7 {
		goto r
	}
	m.StepsLeft = b - 1
	b8 = Fn6380(m, G+16, g+16, a0)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		ag = F
		goto q
	}
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a1 == -1 {
		goto p
	}
	af = a1 + ad
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if a2 != g {
		F = af
		G = a2
		goto ab
	}
	ag = af
q:
	H = ag
ac:
	if H != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	a3 = Fn6404(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	m.StepsLeft = b - 1
	Fn4405(m, a3, 8, 510, 1)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cc = Fn4437(m, n, cb, c+8)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ah = cc
af:
	if l2 == 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if I == 0 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < ai {
		goto d
	}
	if ai <= 47 {
		goto ag
	}
ah:
	J = q + 16
	a5 = c + 28
	r = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aj = base.B2i32(cf == 45)
	ak = int32(*(*int8)(unsafe.Add(a, uint32(J+aj))))
	if base.B2i32(ak == 48)&base.B2i32(2 <= uint32(I)) != 0 {
		j = r
		goto c
	}
	a6 = I - aj
	a7 = 10
	if base.B2i32(a7 < a6)|base.B2i32(a6 == a7)&base.B2i32(51 <= ak) != 0 {
		j = r
		goto c
	}
	i = ak - 48
	K = aj + 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = i
	if I == K {
		goto aj
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(J+K))))
	a8 = (ch - 48) & 255
	if 9 < uint32(a8) {
		j = r
		goto c
	}
	i = i*10 + a8
	K = K + 1
	goto ai
B:
	if l1 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if bM != 0 {
		D = B
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bN == 9 {
		goto ak
	}
	C = B
al:
	bV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bV != 14 {
		D = C
		goto f
	}
	aQ = C + 16
	aR = 8454267
	if aQ == aR {
		goto am
	}
	X = aQ
	Y = aR
	Z = 14
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto ao
	}
	aa = 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[42]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[42]))))
	if aS == aT {
		X = X + aa
		Y = Y + aa
		Z = Z - aa
		goto an
	}
	ab = aS - aT
t:
	if ab == 0 {
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = bY
f:
	m.StepsLeft = b - 1
	aU = Fn4437(m, n, D, l1)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(aU)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if b0&64 != 0 {
		goto ap
	}
	o = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	p = Fn4825(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 644245094401
	aV = p + 16
	if o != 0 {
		goto aq
	}
ar:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+aV))) = uint8(b2)
	aW = p
as:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW
	goto b
ak:
	aK = B + 16
	aL = 8454272
	if aK == aL {
		goto at
	}
	S = aK
	T = aL
	U = 9
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto av
	}
	V = 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[42]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[42]))))
	if aM == aN {
		S = S + V
		T = T + V
		U = U - V
		goto au
	}
	W = aM - aN
u:
	if W == 0 {
		goto aw
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if bU != 0 {
		D = aP
		goto f
	}
	C = aP
	goto al
at:
	W = 0
	goto u
av:
	W = 0
	goto u
aw:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	m.StepsLeft = b - 1
	bR = Fn4882(m, aO+16, bQ)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bR
	m.StepsLeft = b - 1
	Fn70(m, 11208028, c+8)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
am:
	ab = 0
	goto t
ao:
	ab = 0
	goto t
ap:
	aW = E
	goto as
aq:
	base.MemoryCopy(m, aV, E+16, o)
	goto ar
Z:
	m.StepsLeft = b - 1
	b3 = Fn4386(m, g)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = b4
	goto aa
p:
	H = 0
	goto ac
ad:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if b9 == 7 {
		ah = H
		goto af
	}
	goto ae
v:
	*(*int32)(unsafe.Add(a, uint32(L))) = ba
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if cq&64 != 0 {
		goto ax
	}
	s = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	t = Fn4825(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 644245094401
	a9 = t + 16
	if s != 0 {
		goto ay
	}
az:
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(s+a9))) = uint8(cs)
	ba = t
	goto v
s:
	cn = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	co = Fn4451(m, cn, l1)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	L = co
	goto g
d:
	m.StepsLeft = b - 1
	cl = Fn4437(m, a4, q, l1)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	L = cl
	goto g
ag:
	if ai != 45 {
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if uint32((ce-58)&255) < 246 {
		goto d
	}
	goto ah
aA:
	if j == 0 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	cj = Fn4453(m, a4, ci, l1)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	L = cj
	goto g
c:
	goto aA
aj:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cg == 45 {
		goto aB
	}
	if i < 0 {
		j = r
		goto c
	}
aC:
	j = 1
	goto c
aB:
	if i-1 < 0 {
		j = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0 - i
	goto aC
ax:
	ba = N
	goto v
ay:
	base.MemoryCopy(m, a9, N+16, s)
	goto az
Q:
	al = h + 17
	u = bc
	am = 3
	v = bd
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	be = 0
	if base.B2i32(an == be)|base.B2i32(am == be) != 0 {
		ap = u
		aq = v
		goto n
	}
	if v != an {
		goto aE
	}
aF:
	ao = 1
	bf = u + ao
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bg != 0 {
		al = al + ao
		u = bf
		am = am - ao
		v = bg
		goto aD
	}
	bh = bf
	goto R
aE:
	m.StepsLeft = b - 1
	ct = Fn6299(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cu = Fn6299(m, an)
	a = m.M
	b = m.StepsLeft
	if ct != cu {
		ap = u
		aq = v
		goto n
	}
	goto aF
S:
	bi = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(bi)
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(bi)
	br = h + 20
	bs = O - 4
	goto X
T:
	ar = h + 17
	w = bj
	as = 3
	x = bk
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bl = 0
	if base.B2i32(at == bl)|base.B2i32(as == bl) != 0 {
		av = w
		aw = x
		goto o
	}
	if x != at {
		goto aH
	}
aI:
	au = 1
	bm = w + au
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bn != 0 {
		ar = ar + au
		w = bm
		as = as - au
		x = bn
		goto aG
	}
	bo = bm
	goto U
aH:
	m.StepsLeft = b - 1
	cy = Fn6299(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cz = Fn6299(m, at)
	a = m.M
	b = m.StepsLeft
	if cy != cz {
		av = w
		aw = x
		goto o
	}
	goto aI
W:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cE)
	y = y + 1
	goto V
F:
	P = P + 1
	goto E
aJ:
	if aH == 0 {
		goto aK
	}
	aI = aH
aL:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if c7 != 7 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, _consts[39])) = c8
	goto b
H:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	cN = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	cR = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	cS = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	f = 33
	bz = 8
	d = cL + (cM+(cN+(cO+(cP+(cQ+(cR+(cS+d*f)*f)*f)*f)*f)*f)*f)*f
	az = az + bz
	A = A - bz
	goto G
w:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	aF = cZ + bF*33
	goto M
i:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	bF = cY + bE*33
	bG = aE + 1
	goto w
x:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	bE = cX + bD*33
	aE = aD + 1
	goto i
j:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bD = cW + bC*33
	aD = aC + 1
	goto x
y:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	bC = cV + bB*33
	aC = aB + 1
	goto j
k:
	cU = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bB = cU + bA*33
	aB = aA + 1
	goto y
L:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bA = cT + d*33
	aA = k - A + 1
	goto k
I:
	bF = d
	bG = l
	goto w
J:
	bD = d
	aD = l
	goto x
K:
	bB = d
	aB = l
	goto y
l:
	goto aJ
O:
	aH = 0
	goto l
aK:
	m.StepsLeft = b - 1
	bK = Fn6404(m, 44)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bK
	m.StepsLeft = b - 1
	Fn4405(m, bK, 8, 510, 1)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c5 = Fn4444(m, l4, k, Q, c+8)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aI = c5
	goto aL
}
func Fn1558(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, aP, g, S, T, aQ, C, aR, aS, U, V, aT, D, f, E, aU int32
	var W, X, aV, aW, Y, Z, aa, ab, ac, ad, ae, aX, aY, F, aZ, r int32
	var a0, G, c, a1, af, H, I, ag, ah, a2, s, ai, a3, t, aj, a4 int32
	var a5, a6, a7, a8, a9, u, ba, v, bb, ak, w, bc, J, j, al, am int32
	var an, ao, K, ap, aq, ar, L, as, at, bd, l, h, n, be, au, bf int32
	var bg, bh, bi, x, bj, av, bk, aw, d, bl, N, bm, ax, y, ay, O int32
	var az, aA, bn, i, bo, k, o, bp, aB, bq, aC, aD, br, bs, aE, bt int32
	var p, q, bu, aF, bv, aG, bw, bx, z, aH, by, bz, bA, aI, bB, bC int32
	var aJ, bD, bE, e, bF, aK, P, Q, aL, aM, bG, A, aN, bH, B, aO int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	R = 0
	aP = m.G0
	g = aP - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 15
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(S-3) <= 4294967293 {
		goto o
	}
	C = l0 + 48
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aR == 6 {
		goto p
	}
	U = 1
	m.StepsLeft = b - 1
	V = Fn678(m, C, U)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if V != 0 {
		D = V
		goto g
	}
	ab = 9
	ac = C
	ad = U
	ae = 4
q:
	m.StepsLeft = b - 1
	Fn661(m, ab, ad, 0, ae, ac)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
h:
	if base.B2i32(uint32(base.I32_popcnt(r)) < 2)|base.B2i32(14 < uint32(r)) == 0 {
		goto r
	}
	G = D + 16
	if r == 1 {
		goto s
	}
	aw = 0
	m.StepsLeft = b - 1
	d = Fn1553(m, G, f, aw, aw)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N == 2 {
		goto t
	}
	y = d + 16
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = ay
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto v
	}
	az = O - 1
	aA = az + y
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bn != 46 {
		O = az
		goto u
	}
	i = aA
w:
	if i == 0 {
		goto x
	}
	k = ay + y + (i ^ -1)
	if N != 4 {
		goto y
	}
	m.StepsLeft = b - 1
	o = Fn4873(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	aB = o + 16
	if k != 0 {
		goto z
	}
A:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+k))) = uint8(bq)
	aC = o
	aD = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if br&64 != 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = bs - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
i:
	if 4294967280 < uint32(F-16) {
		r = F
		goto h
	}
	m.StepsLeft = b - 1
	Fn668(m, 2, 8415992, 0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
C:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = aY
	goto i
j:
	ab = Y
	ac = Z
	ad = aa
	ae = 0
	goto q
o:
	T = 1
	m.StepsLeft = b - 1
	Fn660(m, T, 2)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		Y = T
		Z = R
		aa = R
		goto j
	}
a:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if S == 1 {
		goto D
	}
	E = l0 - -64
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aU == 4 {
		goto E
	}
	X = 2
	m.StepsLeft = b - 1
	aV = Fn685(m, E, g+12, X)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto C
	}
	Y = 9
	Z = E
	aa = X
	goto j
p:
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aS
	goto g
D:
	r = 15
	goto h
E:
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	F = W
	goto i
r:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8415947, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	c = Fn4882(m, G, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = 0
	if f == af {
		goto c
	}
	H = c + f
	I = af
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = I + (H - 1)
	if uint32(ag) < uint32(c) {
		goto G
	}
	ah = I - 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a2 == 47 {
		I = ah
		goto F
	}
	s = ah
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = s + H
	if uint32(c) <= uint32(ai) {
		goto I
	}
	a5 = 46
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a5)
c:
	if c&3 == 0 {
		j = c
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a9 == 0 {
		goto J
	}
	u = c + 1
	if u&3 == 0 {
		j = u
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ba == 0 {
		l = u
		goto e
	}
	v = c + 2
	if v&3 == 0 {
		j = v
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bb == 0 {
		l = v
		goto e
	}
	ak = 3
	w = c + ak
	if w&ak == 0 {
		j = w
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bc == 0 {
		l = w
		goto e
	}
	J = c + 4
	if J&3 != 0 {
		l = J
		goto e
	}
	j = J
d:
	al = j - 5
	am = j - 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	ao = al + an
	K = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = K
		goto K
	}
	ar = ao
	L = K
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = ar + as
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bd != 0 {
		ar = at
		L = L + as
		goto L
	}
	l = at
e:
	h = l - c
M:
	if 2 <= uint32(h) {
		goto N
	}
	if h == 0 {
		goto O
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bi = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[44])))
	x = bi
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bj&64 != 0 {
		goto P
	}
	av = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
G:
	a8 = 47
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a8)
	goto c
R:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c+(f+t)+1))) = uint8(a7)
	goto c
S:
	a6 = 47
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a6)
	goto c
I:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a3 != 47 {
		s = s - 1
		goto H
	}
	t = s
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = t + H
	if uint32(aj) < uint32(c) {
		goto S
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a4 != 47 {
		goto R
	}
	t = t - 1
	goto T
J:
	h = 0
	goto M
N:
	m.StepsLeft = b - 1
	n = Fn4876(m, h, 1, 24)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	au = n + 16
	if h != 0 {
		goto U
	}
V:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(h+au))) = uint8(bf)
	x = n
	goto k
U:
	base.MemoryCopy(m, au, c, h)
	goto V
O:
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	x = bg
	goto k
P:
	av = 6
	goto Q
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bm&64 != 0 {
		goto W
	}
	ax = 262
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	goto b
W:
	ax = 6
	goto X
l:
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if by == 8 {
		goto Y
	}
	m.StepsLeft = b - 1
	bD = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bD
	m.StepsLeft = b - 1
	e = Fn4882(m, G, f)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aK = 0
	if f == aK {
		goto f
	}
	P = e + f
	Q = aK
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = Q + (P - 1)
	if uint32(aL) < uint32(e) {
		goto aa
	}
	aM = Q - 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bG == 47 {
		Q = aM
		goto Z
	}
	A = aM
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = A + P
	if uint32(e) <= uint32(aN) {
		goto ac
	}
	bJ = 46
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bJ)
f:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bN != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn714(m, l1, 8486556, 8, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if i != 0 {
		goto af
	}
m:
	m.StepsLeft = b - 1
	Fn714(m, l1, 8486612, 8, z)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ag:
	aG = 0
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bw&64 == aG {
		goto ah
	}
ai:
	z = d
	aH = aG
	goto l
y:
	p = i - y
	m.StepsLeft = b - 1
	q = Fn4873(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aF = q + 16
	if p != 0 {
		goto aj
	}
ak:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(p+aF))) = uint8(bv)
	z = q
	aH = k
	goto l
v:
	i = 0
	goto w
x:
	if N != 4 {
		goto ag
	}
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = bo
	aD = 6
	goto B
z:
	base.MemoryCopy(m, aB, i+1, k)
	goto A
aj:
	base.MemoryCopy(m, aF, y, p)
	goto ak
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
	goto ai
Y:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bz&64 != 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = bA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	bC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bC&64 != 0 {
		goto al
	}
	aJ = 262
am:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
	goto b
al:
	aJ = 6
	goto am
aa:
	bM = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bM)
	goto f
an:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(e+(f+B)+1))) = uint8(bL)
	goto f
ao:
	bK = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bK)
	goto f
ac:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bH != 47 {
		A = A - 1
		goto ab
	}
	B = A
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = B + P
	if uint32(aO) < uint32(e) {
		goto ao
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bI != 47 {
		goto an
	}
	B = B - 1
	goto ap
ad:
	m.StepsLeft = b - 1
	Fn715(m, l1, 8486406, 7, e)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn716(m, l1, 8454272, 9, i+1, aH)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1575(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, aS, j, V, aT, y, aU, aV, W, X, aW, f, z, aX, aY, Y int32
	var Z, aZ, o, A, a0, a1, aa, a2, a3, a4, g, ab, a5, ac, ad, a6 int32
	var ae, B, C, af, ag, a7, a8, s, D, a9, ba, ah, c, bb, l, ai int32
	var bc, bd, aj, be, bf, ak, al, am, bg, bh, an, bi, bj, E, ao, ap int32
	var h, d, i, bk, t, e, bl, F, aq, ar, bm, as, G, H, at, au int32
	var av, bn, aw, bo, ax, I, ay, az, bp, k, bq, J, K, L, aA, aB int32
	var aC, N, aD, O, u, br, p, v, w, aE, aF, aG, n, P, Q, R int32
	var S, bs, bt, bu, bv, bw, x, T, U, q, bx, by, aH, bz, bA, bB int32
	var aI, bC, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bD int32
	r = 0
	aS = m.G0
	j = aS - 16
	m.G0 = j
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = r
	V = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if V&-2 != 2 {
		goto o
	}
	y = l0 + 48
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aU == 6 {
		goto p
	}
	W = 1
	m.StepsLeft = a - 1
	X = Fn678(m, y, W)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if X == 0 {
		aJ = y
		aK = W
		goto h
	}
	f = X
q:
	z = l0 - -64
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aX == 6 {
		goto r
	}
	Y = 2
	m.StepsLeft = a - 1
	Z = Fn678(m, z, Y)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if Z == 0 {
		aJ = z
		aK = Y
		goto h
	}
	o = Z
s:
	if V == 2 {
		goto e
	}
	A = l0 + 80
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if a0 == 4 {
		goto t
	}
	aa = 3
	m.StepsLeft = a - 1
	a2 = Fn685(m, A, j+12, aa)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto e
	}
	aL = A
	aM = aa
	aN = 0
u:
	aO = aL
	aP = aN
	aQ = aM
	aR = 9
v:
	m.StepsLeft = a - 1
	Fn661(m, aR, aQ, 0, aP, aO)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
b:
	m.G0 = j + 16
	m.StepsLeft = a
	return
o:
	m.StepsLeft = a - 1
	Fn660(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		aO = r
		aP = r
		aQ = r
		aR = 1
		goto v
	}
a:
	m.StepsLeft = a
	return
h:
	aL = aJ
	aM = aK
	aN = 4
	goto u
p:
	aV = *(*int32)(unsafe.Add(b, uint32(y)))
	f = aV
	goto q
r:
	aY = *(*int32)(unsafe.Add(b, uint32(z)))
	o = aY
	goto s
e:
	a4 = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if a4 == 1 {
		goto w
	}
	m.StepsLeft = a - 1
	c = Fn4626(m, f, 0)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if 0 <= l {
		goto x
	}
	if l != -2147483648 {
		goto y
	}
z:
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if bg&64 != 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(b, uint32(c)))
	an = bh - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = an
	if an != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
i:
	m.StepsLeft = a - 1
	Fn668(m, 3, 8569574, 0)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
t:
	a1 = *(*int32)(unsafe.Add(b, uint32(A)))
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = a1
	goto e
w:
	g = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if 0 <= g {
		goto A
	}
	if g != -2147483648 {
		goto B
	}
C:
	m.StepsLeft = a - 1
	Fn668(m, 3, 8569574, 0)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
j:
	af = 0
	if af < g {
		goto D
	}
	ag = af
E:
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(o)+16)))
	a8 = int32(*(*int8)(unsafe.Add(b, uint32(a7)+uint32(_consts[42]))))
	s = C
	D = C + ag - B
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(B) <= uint32(s) {
		goto G
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
A:
	ab = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if !(uint32(ab) < uint32(g)) {
		ac = f + 16
		B = ac + g
		C = ab + ac - 1
		goto j
	}
	m.StepsLeft = a - 1
	Fn668(m, 3, 8569574, 0)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
H:
	ae = f + 16
	B = ae
	C = ae + ad + g
	goto j
B:
	ad = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if uint32(0-g) <= uint32(ad) {
		goto H
	}
	goto C
D:
	ag = g
	goto E
G:
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[42]))))
	if a8 != ba {
		ah = 1
		s = s - ah
		D = D - ah
		goto F
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	goto b
f:
	m.StepsLeft = a - 1
	i = Fn4626(m, o, 0)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	t = i + 16
	e = *(*int32)(unsafe.Add(b, uint32(i)+12))
	switch e {
	case 0:
		U = h
		goto g
	case 1:
		goto I
	default:
	}
	G = 2
	H = h - d
	at = 0
	if at < H {
		goto J
	}
	au = at
K:
	if uint32(au) < uint32(e) {
		q = G
		goto c
	}
	if base.B2i32(2 < uint32(e))&base.B2i32(1024 <= H) == 0 {
		goto L
	}
	u = 0
	br = m.G0
	p = br - 1024
	m.G0 = p
	if uint32(h-d) <= uint32(e-1) {
		x = u
		goto d
	}
	v = u
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == 1024 {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(v+p))) = e + 1
	v = v + 4
	goto M
x:
	ai = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if !(uint32(ai) < uint32(l)) {
		ak = c + 16
		h = ak + ai
		d = ak + l
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if bc&64 != 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(b, uint32(c)))
	aj = bd - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = aj
	if aj != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
k:
	m.StepsLeft = a - 1
	Fn668(m, 3, 8569574, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
O:
	E = c + 16
	ao = E + al
	ap = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if uint32(am) < uint32(ap) {
		h = ao
		d = E
		goto f
	}
	h = ao + l + ap
	d = E
	goto f
y:
	al = *(*int32)(unsafe.Add(b, uint32(f)+12))
	am = 0 - l
	if uint32(am) <= uint32(al) {
		goto O
	}
	goto z
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	if bx&64 != 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(b, uint32(i)))
	aH = by - 1
	*(*int32)(unsafe.Add(b, uint32(i))) = aH
	if aH != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4827(m, i)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
l:
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if bA&64 != 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(b, uint32(c)))
	aI = bB - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = aI
	if aI != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4827(m, c)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = U - c - 16
	q = 4
	goto c
m:
	if T != 0 {
		U = T
		goto g
	}
	q = 2
	goto c
I:
	bl = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	F = h - d
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == 0 {
		goto Q
	}
	aq = F - 1
	ar = aq + d
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if bm != bl&255 {
		F = aq
		goto P
	}
	as = ar
R:
	T = as
	goto m
Q:
	as = 0
	goto R
J:
	au = H
	goto K
L:
	av = e - 2
	bn = int32(*(*int8)(unsafe.Add(b, uint32(i)+16)))
	aw = e - 1
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(t+aw))))
	ax = h - e
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = ax - d + 1
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == 0 {
		goto U
	}
	ay = I - 1
	az = ay + d
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if bp != bn&255 {
		I = ay
		goto T
	}
	k = az
V:
	if k == 0 {
		q = G
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(k+aw))))
	if bq == bo {
		goto W
	}
X:
	if uint32(d) <= uint32(k) {
		ax = k - 1
		goto S
	}
	q = G
	goto c
U:
	k = 0
	goto V
W:
	J = 0
	if av == J {
		O = J
		goto n
	}
	K = i + 17
	L = k + 1
	aA = av
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aB == aC {
		goto Z
	}
	O = aB - aC
n:
	if O == 0 {
		U = k
		goto g
	}
	goto X
Z:
	N = 1
	aD = aA - N
	if aD != 0 {
		K = K + N
		L = L + N
		aA = aD
		goto Y
	}
	O = J
	goto n
aa:
	T = x
	goto m
d:
	m.G0 = p + 1024
	goto aa
N:
	w = e
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = w - 1
	if !(aE < 0) {
		bw = int32(*(*uint8)(unsafe.Add(b, uint32(w+(t-1)))))
		*(*int32)(unsafe.Add(b, uint32(p+bw<<2))) = w
		w = aE
		goto ab
	}
	aF = h
	aG = e
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = aF - aG
	if uint32(n) < uint32(d) {
		x = u
		goto d
	}
	P = e
	Q = n
	R = t
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if P == 0 {
		goto ae
	}
	S = 1
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if bs == bt {
		P = P - S
		Q = Q + S
		R = R + S
		goto ad
	}
	if d == n {
		x = u
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(n-1))))
	bv = *(*int32)(unsafe.Add(b, uint32(p+bu<<2)))
	aF = n
	aG = bv
	goto ac
ae:
	x = n
	goto d
}
func Fn1745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, bI, c, af, bJ, bK, bL, bM, bN, i, bO, H, bP, aZ, a0, I int32
	var bQ, ag, J, bR, bS, ah, K, bT, bU, L, bV, g, bW, d, ai, aj int32
	var ak, l, al, bX, a1, N, am, bY, bZ, O, an, b0, b1, P, a2, n int32
	var b2, f, a3, o, p, ao, b3, a4, Q, ap, b4, b5, R, aq, b6, b7 int32
	var q, ar, as, a5, b8, b9, at, au, a6, ca, cb, av, cc, r, cd, s int32
	var aw, a7, ce, cf, a8, a9, cg, C, ch, ci, cj, ba, bb, ck, S, cl int32
	var cm, bc, bd, cn, co, T, ax, cp, be, cq, bf, bg, ay, az, cr, t int32
	var cs, ct, cu, e, cv, D, cw, cx, aA, aB, u, aC, cy, bh, bi, U int32
	var aD, cz, cA, bj, V, aE, cB, cC, W, bk, cD, bl, E, cE, cF, cG int32
	var v, w, x, aF, cH, bm, X, aG, cI, cJ, Y, aH, cK, cL, y, aI int32
	var aJ, bn, cM, cN, aK, aL, bo, cO, cP, aM, cQ, cR, aN, cS, cT, cU int32
	var cV, cW, z, A, cX, bp, cY, cZ, c0, c1, j, c2, bq, c3, br, c4 int32
	var c5, c6, bs, c7, c8, c9, da, bt, db, dc, dd, de, df, dg, Z, dh int32
	var bu, di, bv, dj, dk, dl, bw, dm, dn, h, do, bx, k, F, by, aO int32
	var aP, dp, bz, dq, bA, dr, ds, dt, aa, bB, du, bC, dv, B, bD, G int32
	var dw, ab, aQ, dx, dy, ac, aR, dz, dA, bE, aS, dB, dC, dD, dE, dF int32
	var aT, ad, dG, aU, dH, aV, aW, bF, dI, dJ, dK, dL, bG, ae, aX, dM int32
	var bH int32
	var dN, dO, dP, dQ int64
	aY = 0
	bI = m.G0
	c = bI - 144
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bJ != 7 {
		goto N
	}
	i = af
O:
	base.MemoryCopy(m, c+24, l0, int32(48))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bO != 0 {
		goto P
	}
	bH = aY
Q:
	m.G0 = c + 144
	m.StepsLeft = b
	return bH
N:
	bK = *(*int32)(unsafe.Add(a, uint32(af)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		i = bM
		goto O
	}
a:
	m.StepsLeft = b
	return 0
P:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	H = c + 112
	if l2 != 0 {
		goto R
	}
	aZ = 2
S:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 96
	a0 = 0
	I = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bQ&4 != 0 {
		goto T
	}
	ah = 8
	K = a0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == I {
		L = I
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+ah))))
	if bU != 0 {
		goto V
	}
	ah = ah + 24
	K = K + 1
	goto U
R:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bP
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = dN
	aZ = 3
	goto S
W:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	g = Fn4429(m, i, bV)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = i
	ai = aY
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = c + 76
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(l) < uint32(ak) {
		goto Y
	}
	al = l
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = bX & 4
	if a1 != 0 {
		goto aa
	}
	O = l
	an = l*24 + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == al {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+an))))
	if b1 != 0 {
		P = O
		goto o
	}
	O = O + 1
	an = an + 24
	goto ab
d:
	*(*int32)(unsafe.Add(a, uint32(c+76))) = L
	goto W
T:
	ag = 8
	J = a0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == I {
		L = I
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+ag))))
	if bS == 0 {
		ag = ag + 16
		J = J + 1
		goto ac
	}
	L = J
	goto d
V:
	L = K
	goto d
f:
	dH = *(*int32)(unsafe.Add(a, _consts[45]))
	aV = dH + g*12
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 4294967293 < uint32(aW-1) {
		goto p
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+10)))
	if bF == 255 {
		goto p
	}
	dI = bF - 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+10)) = uint8(dI)
p:
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if g != dJ {
		goto ad
	}
ae:
	dK = *(*int32)(unsafe.Add(a, _consts[46]))
	if dK-1 == g {
		goto af
	}
ag:
	bH = aU
	goto Q
ah:
	aU = -1
	goto f
g:
	if n == 0 {
		aU = ai
		goto f
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if b2 != 12 {
		e = n
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a3 == 10 {
		e = f
		goto b
	}
	if a3 == 0 {
		goto ai
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cc != 8 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	if cd&64 != 0 {
		goto aj
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+184))
	bc = *(*int32)(unsafe.Add(a, uint32(cm+(f-r-32)>>2)))
	if bc != 0 {
		az = bc
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(bd)+108))
	co = *(*int32)(unsafe.Add(a, uint32(bd)+104))
	T = co
	ax = cn * 24
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax == 0 {
		goto al
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	if cp != 0 {
		goto am
	}
an:
	bf = 24
	T = T + bf
	ax = ax - bf
	goto ak
Y:
	al = ak
	goto Z
e:
	n = 0
	goto g
o:
	if uint32(ak) <= uint32(P) {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a1 != 0 {
		goto ao
	}
	n = a2 + P*24
	goto g
aa:
	N = l
	am = l<<4 | 8
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == al {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+am))))
	if bZ != 0 {
		P = N
		goto o
	}
	N = N + 1
	am = am + 16
	goto ap
ao:
	n = a2 + P<<4
	goto g
h:
	goto ah
i:
	dG = *(*int32)(unsafe.Add(a, _consts[47]))
	if dG == 0 {
		d = aT
		ai = ad
		goto X
	}
	aU = ad
	goto f
b:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cv != 10 {
		goto aq
	}
ar:
	aA = c + 76
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(u) < uint32(aB) {
		goto as
	}
	aC = u
at:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = cy & 4
	if bh != 0 {
		goto au
	}
	bj = 1
	V = u
	aE = u*24 + 8
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == aC {
		v = bj
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+aE))))
	if cC != 0 {
		W = V
		bk = bj
		goto r
	}
	V = V + 1
	aE = aE + 24
	goto av
ai:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(p) < uint32(o) {
		goto aw
	}
	ao = p
ax:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = b3 & 4
	if a4 != 0 {
		goto ay
	}
	R = p
	aq = p*24 + 8
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == ao {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+aq))))
	if b7 != 0 {
		q = R
		goto s
	}
	R = R + 1
	aq = aq + 24
	goto az
t:
	aT = d
	ad = ai
	goto i
aw:
	ao = o
	goto ax
j:
	goto t
s:
	if uint32(o) <= uint32(q) {
		goto j
	}
	if a4 != 0 {
		goto aA
	}
	at = q
	au = q*24 + 32
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == o-1 {
		goto u
	}
	a6 = at + 1
	ca = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca+au))))
	if cb == 0 {
		at = a6
		au = au + 24
		goto aB
	}
	av = a6
v:
	*(*int32)(unsafe.Add(a, uint32(aj))) = av
	goto t
ay:
	Q = p
	ap = p<<4 | 8
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == ao {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+ap))))
	if b5 != 0 {
		q = Q
		goto s
	}
	Q = Q + 1
	ap = ap + 16
	goto aC
u:
	av = o
	goto v
aA:
	ar = q
	as = q<<4 + 24
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == o-1 {
		goto u
	}
	a5 = ar + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+as))))
	if b9 == 0 {
		ar = a5
		as = as + 16
		goto aD
	}
	av = a5
	goto v
q:
	cr = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if cr&33554431 == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 111669149697
	dO = *(*int64)(unsafe.Add(a, uint32(f)))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ct
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dO
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	m.StepsLeft = b - 1
	Fn3172(m, t+24, az)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e = f
	goto b
w:
	if ay == 0 {
		e = f
		goto b
	}
	az = ay
	goto q
aj:
	s = r
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = (f - s - 32) >> 4
	if aw < 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if ce <= aw {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a7)+184))
	a8 = *(*int32)(unsafe.Add(a, uint32(cf+aw<<2)))
	if a8 == 0 {
		bb = s
		goto y
	}
	S = a8
k:
	ay = S
	goto w
y:
	m.StepsLeft = b - 1
	ck = Fn4271(m, bb, f)
	a = m.M
	b = m.StepsLeft
	S = ck
	goto k
aF:
	ci = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+184))
	ba = *(*int32)(unsafe.Add(a, uint32(cj+(f-C-32)>>2)))
	if ba != 0 {
		S = ba
		goto k
	}
	bb = C
	goto y
x:
	a9 = 0
	cg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cg < a9 {
		S = a9
		goto k
	}
	m.StepsLeft = b - 1
	C = Fn4274(m, s)
	a = m.M
	b = m.StepsLeft
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(C)+15)))
	if ch&64 != 0 {
		s = C
		goto aE
	}
	goto aF
aG:
	ay = bg
	goto w
z:
	goto aG
al:
	bg = 0
	goto z
am:
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if cq == f-r {
		bg = be
		goto z
	}
	goto an
aq:
	m.StepsLeft = b - 1
	D = Fn4851(m)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = 111669149697
	dP = *(*int64)(unsafe.Add(a, uint32(e)))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = cx
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	goto ar
aH:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(x) < uint32(w) {
		goto aI
	}
	aF = x
aJ:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = cH & 4
	if bm != 0 {
		goto aK
	}
	Y = x
	aH = x*24 + 8
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == aF {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+aH))))
	if cL != 0 {
		y = Y
		goto A
	}
	Y = Y + 1
	aH = aH + 24
	goto aL
as:
	aC = aB
	goto at
c:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = v
	goto aH
r:
	if uint32(aB) <= uint32(W) {
		v = bk
		goto c
	}
	if bh != 0 {
		goto aM
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = cD + W*24
	E = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if E != 0 {
		goto aN
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
aO:
	v = 4
	goto c
au:
	bi = 1
	U = u
	aD = u<<4 | 8
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == aC {
		v = bi
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aD))))
	if cA != 0 {
		W = U
		bk = bi
		goto r
	}
	U = U + 1
	aD = aD + 16
	goto aP
aM:
	*(*int32)(unsafe.Add(a, uint32(H))) = W
	goto aO
aN:
	*(*int32)(unsafe.Add(a, uint32(H))) = E
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if cE&64 == 0 {
		cF = *(*int32)(unsafe.Add(a, uint32(E)))
		*(*int32)(unsafe.Add(a, uint32(E))) = cF + 1
		v = 262
		goto c
	}
	v = 6
	goto c
B:
	cQ = *(*int32)(unsafe.Add(a, _consts[45]))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(cQ+g*12)+4)) = cR
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3 == 0 {
		goto C
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	if cS != 7 {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cT
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cV == 10 {
		goto aQ
	}
	z = e
aR:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	cX = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(cX) < 2 {
		goto aS
	}
	m.StepsLeft = b - 1
	bp = Fn4433(m, A)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cZ&64 != 0 {
		j = bp
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c0 - 1
	c1 = *(*int32)(unsafe.Add(a, uint32(z)))
	j = c1
D:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if c2&32 == 0 {
		goto aT
	}
	bt = 0
	m.StepsLeft = b - 1
	Fn4371(m, bt, 8503374, bt)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto h
aI:
	aF = w
	goto aJ
l:
	goto B
A:
	if uint32(w) <= uint32(y) {
		goto l
	}
	if bm != 0 {
		goto aU
	}
	aK = y
	aL = y*24 + 32
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == w-1 {
		goto E
	}
	bo = aK + 1
	cO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+aL))))
	if cP == 0 {
		aK = bo
		aL = aL + 24
		goto aV
	}
	aM = bo
F:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aM
	goto B
aK:
	X = x
	aG = x<<4 | 8
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == aF {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+aG))))
	if cJ != 0 {
		y = X
		goto A
	}
	X = X + 1
	aG = aG + 16
	goto aW
E:
	aM = w
	goto F
aU:
	aI = y
	aJ = y<<4 + 24
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == w-1 {
		goto E
	}
	bn = aI + 1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+aJ))))
	if cN == 0 {
		aI = bn
		aJ = aJ + 16
		goto aX
	}
	aM = bn
	goto F
G:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+121)))
	if dh == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+112))
	di = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = di - 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		goto H
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	Fn4827(m, dj)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
H:
	if Z == -1 {
		goto h
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch dl - 7 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	}
	m.StepsLeft = b - 1
	Fn4373(m, 8409893, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aN
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dd
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = dc
	m.StepsLeft = b - 1
	de = Fn3105(m, c+24, l0+48)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+80)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Z = de
	goto G
aQ:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	z = cW + 8
	goto aR
aS:
	j = A
	goto D
aT:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = c3 + br
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c4 | 32
	m.StepsLeft = b - 1
	c5 = Fn1745(m, l0, z, l2, br)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+16)))
	if c7 != 7 {
		goto I
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if j != c8 {
		goto I
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c9 & -33
I:
	m.StepsLeft = b - 1
	Fn4547(m, c+8)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Z = c5
	goto G
aY:
	m.StepsLeft = b - 1
	dD = Fn4432(m, g, l1)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dD
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = dF
	ad = Z
	goto i
aZ:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+56))
	m.StepsLeft = b - 1
	h = m.T0[dn].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[45]))
	k = bx + g*12
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F == h {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g != by {
		goto a0
	}
	aa = F
a1:
	if 4294967293 < uint32(aa-1) {
		goto J
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+10)))
	if bB == 255 {
		goto J
	}
	du = bB - 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+10)) = uint8(du)
J:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if bC != 255 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	B = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bD) < uint32(B) {
		goto a4
	}
	G = bD
a5:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dw&4 != 0 {
		goto a6
	}
	ac = B
	aR = B*24 + 8
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == G {
		aS = G
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz+aR))))
	if dA != 0 {
		bE = ac
		goto K
	}
	ac = ac + 1
	aR = aR + 24
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dB
	aT = h
	ad = Z
	goto i
m:
	dB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	goto a8
a0:
	aO = by
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == aO {
		m.StepsLeft = b - 1
		Fn4431(m, g)
		a = m.M
		b = m.StepsLeft
		dt = *(*int32)(unsafe.Add(a, uint32(k)))
		aa = dt
		goto a1
	}
	aP = bx + aO*12
	dp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if h != dp {
		ds = *(*int32)(unsafe.Add(a, uint32(aP)+8))
		aO = ds
		goto a9
	}
	if 4294967293 < uint32(F-1) {
		goto L
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F)+10)))
	if bz == 255 {
		goto L
	}
	dq = bz - 1
	*(*uint8)(unsafe.Add(a, uint32(F)+10)) = uint8(dq)
L:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if bA != 255 {
		goto ba
	}
bb:
	dQ = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dQ
	m.StepsLeft = b - 1
	Fn4431(m, g)
	a = m.M
	b = m.StepsLeft
	goto m
ba:
	dr = bA + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(dr)
	goto bb
a2:
	dv = bC + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(dv)
	goto a3
a4:
	G = B
	goto a5
n:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aS
	goto m
K:
	aS = bE
	goto n
a6:
	ab = B
	aQ = B<<4 | 8
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == G {
		aS = G
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+aQ))))
	if dy != 0 {
		bE = ab
		goto K
	}
	ab = ab + 1
	aQ = aQ + 16
	goto bc
ad:
	m.StepsLeft = b - 1
	Fn4431(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	dL = *(*int32)(unsafe.Add(a, _consts[45]))
	bG = 12
	ae = g
	aX = dL + g*bG - bG
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto M
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dM != 0 {
		goto M
	}
	ae = ae - 1
	aX = aX - 12
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[46])) = ae
	goto ag
M:
	goto be
}
func Fn1765(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, a7, aj, a8, ak, a9, ba, c, al, am, an, bb, l, bc, ao int32
	var bd, be, bf, bg, bh, g, bi, ap, bj, C, aq, ar, as, at, bk, au int32
	var av, aw, bl, bm, bn, t, bo, ax, u, h, i, D, bp, ay, n, bq int32
	var az, br, bs, E, bt, bu, aA, aB, aC, bv, bw, bx, j, v, F, by int32
	var G, aD, aE, aF, aG, aH, o, d, e, H, I, bz, aI, p, bA, aJ int32
	var bB, bC, J, bD, K, bE, bF, bG, w, L, bH, aK, bI, aL, bJ, N int32
	var bK, bL, bM, k, x, O, bN, P, aM, aN, aO, aP, Q, aQ, aR, aS int32
	var R, bO, S, aT, aU, aV, aW, bP, aX, aY, aZ, bQ, a0, bR, bS, a1 int32
	var T, f, q, U, V, bT, bU, W, bV, bW, a2, bX, a3, X, Y, bY int32
	var r, a4, y, bZ, Z, z, b0, b1, aa, A, b2, b3, B, b4, s, a5 int32
	var b5, b6, ab, ac, b7, a6, b8, ad, ae, af, ag, b9 int32
	var ca, cb, cc int64
	ah = 0
	ai = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a7 != ai {
		goto j
	}
	ak = l0 + 48
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a9 == 10 {
		goto k
	}
	c = ak
l:
	al = 1
	am = 6
	an = 9
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bb != 7 {
		ad = am
		ae = an
		af = al
		ag = c
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(bc) {
		goto m
	}
n:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	g = bh
o:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bi == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bj&4 != 0 {
		goto p
	}
	S = 8
	aT = ap + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT - 1
	if aU == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = S + 24
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aV+S))))
	if bP == 0 {
		S = aW
		aT = aU
		goto q
	}
	aX = aW + aV
	aY = aX - 32
	cb = *(*int64)(unsafe.Add(a, uint32(aY)))
	aZ = aX - 24
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l1))) = cb
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4458(m, bR, aY)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	a1 = 0
	T = a1
	f = a0
	q = a1
	U = 20
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if uint32(T) < uint32(bT) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = f
	if q == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4420(m, bY)
	a = m.M
	b = m.StepsLeft
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = 0
	y = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bZ&4 != 0 {
		goto t
	}
	aa = 8
	A = a4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == y {
		B = y
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+aa))))
	if b3 != 0 {
		goto v
	}
	aa = aa + 24
	A = A + 1
	goto u
d:
	m.StepsLeft = b - 1
	Fn661(m, ae, af, 0, ad, ag)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	aj = 1
	m.StepsLeft = b - 1
	Fn660(m, aj, aj)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 == 0 {
		ad = 0
		ae = ai
		af = ah
		ag = ah
		goto d
	}
b:
	m.StepsLeft = b
	return
k:
	ba = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = ba + 8
	goto l
m:
	m.StepsLeft = b - 1
	ao = Fn4433(m, l)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if be&64 != 0 {
		g = ao
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bf - 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg != 7 {
		ad = am
		ae = an
		af = al
		ag = c
		goto d
	}
	goto n
a:
	m.StepsLeft = b
	return
p:
	C = 8
	aq = ap + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq - 1
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = C + 16
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(as+C))))
	if bk == 0 {
		C = at
		aq = ar
		goto w
	}
	au = at + as
	av = au - 24
	ca = *(*int64)(unsafe.Add(a, uint32(av)))
	aw = au - 16
	bl = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l1))) = ca
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4457(m, bm, av)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+10)))
	if bo == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, _consts[46]))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bx = *(*int32)(unsafe.Add(a, _consts[45]))
	j = bw
	v = bx
	F = bv * 12
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto z
	}
	aH = 0
	o = aH
	d = aH
	e = j
	H = 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(bz) <= uint32(o) {
		aS = I
		R = d
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(I)+16))
	p = aI + H
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bA != 0 {
		goto B
	}
	aQ = d
	aR = e
C:
	o = o + 1
	d = aQ
	e = aR
	H = H + 16
	goto A
f:
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = R
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bO)+36)) = R
	goto e
x:
	ax = 0
	u = ax
	h = t
	i = ax
	D = 8
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bp) <= uint32(u) {
		aS = h
		R = i
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = ay + D
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bq != 0 {
		goto E
	}
	aB = h
	aC = i
F:
	u = u + 1
	h = aB
	i = aC
	D = D + 16
	goto D
E:
	if u != i {
		goto G
	}
	aA = h
H:
	aB = aA
	aC = i + 1
	goto F
G:
	az = 4
	br = *(*int32)(unsafe.Add(a, uint32(n-az)))
	bs = *(*int32)(unsafe.Add(a, uint32(n-8)))
	E = ay + i<<(uint(az)%32)
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bu
	goto H
z:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if t == by {
		goto I
	}
	aF = j
J:
	aG = 12
	j = aF
	v = v + aG
	F = F - aG
	goto y
I:
	G = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(G) < uint32(j) {
		goto K
	}
	aD = j
L:
	if uint32(G) < 0 {
		goto M
	}
	aE = aD
N:
	aF = aE
	goto J
K:
	aD = G
	goto L
M:
	aE = j
	goto N
B:
	if o == d {
		Q = e
		goto g
	}
	aJ = 4
	bB = *(*int32)(unsafe.Add(a, uint32(p-aJ)))
	bC = *(*int32)(unsafe.Add(a, uint32(p-8)))
	J = aI + d<<(uint(aJ)%32)
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if o != e {
		Q = e
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K)+10)))
	if bE != 0 {
		goto O
	}
	N = K
P:
	bK = *(*int32)(unsafe.Add(a, _consts[46]))
	bL = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bM = *(*int32)(unsafe.Add(a, _consts[45]))
	k = bL
	x = bM
	O = bK * 12
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto R
	}
	Q = k
g:
	aQ = d + 1
	aR = Q
	goto C
O:
	bF = *(*int32)(unsafe.Add(a, _consts[46]))
	bG = *(*int32)(unsafe.Add(a, _consts[45]))
	w = bG
	L = bF * 12
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(c)))
		N = bJ
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if bH != K {
		goto h
	}
	aK = w + 4
	bI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bI != e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d
h:
	aL = 12
	w = w + aL
	L = L - aL
	goto S
R:
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if N == bN {
		goto T
	}
	aO = k
U:
	aP = 12
	k = aO
	x = x + aP
	O = O - aP
	goto Q
T:
	P = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if uint32(P) < uint32(k) {
		goto V
	}
	aM = k
W:
	if uint32(P) < uint32(e+1) {
		goto X
	}
	aN = aM
Y:
	aO = aN
	goto U
V:
	aM = P
	goto W
X:
	aN = k
	goto Y
s:
	bU = *(*int32)(unsafe.Add(a, uint32(V)+16))
	W = bU + U
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(W-12))))
	if bV == 0 {
		X = f
		Y = q
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if bW != 0 {
		X = f
		Y = q
		goto i
	}
	a2 = W - 4
	bX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if f != bX {
		goto Z
	}
	a3 = q
aa:
	X = f + 1
	Y = a3
i:
	T = T + 1
	f = X
	q = Y
	U = U + 24
	goto r
Z:
	*(*int32)(unsafe.Add(a, uint32(a2))) = f
	a3 = 1
	goto aa
ab:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if b4 != 10 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a5 == 1 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a5 - 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	if a6&65280 == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8 + 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = B
	goto ab
t:
	Z = 8
	z = a4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == y {
		B = y
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+Z))))
	if b1 == 0 {
		Z = Z + 16
		z = z + 1
		goto ad
	}
	B = z
	goto c
v:
	B = A
	goto c
ac:
	cc = *(*int64)(unsafe.Add(a, uint32(s)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b5
	*(*int64)(unsafe.Add(a, uint32(l1))) = cc
	m.StepsLeft = b - 1
	Fn4869(m, s)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	m.StepsLeft = b
	return
}
func Fn1766(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ah, d, o, J, ai, K, L, N, O, aj, ak, c, al, g, am int32
	var an, ao, ap, aq, ar, h, as, P, p, q, r, s, at, Q, au, av int32
	var aw, ax, ay, i, B, R, az, aA, e, C, aB, S, aC, aD, aE, aF int32
	var T, aG, U, aH, aI, aJ, aK, aL, V, D, t, u, W, aM, aN, j int32
	var v, f, E, X, aO, aP, Y, Z, aa, k, aQ, ab, aR, aS, aT, aU int32
	var aV, aW, F, aX, aY, aZ, w, G, a0, ac, a1, ad, ae, a2, a3, a4 int32
	var af, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, l, ag, x, bn, H, y, bo, bp, I, z, bq, br, A int32
	var bs, bt int32
	var bu int64
	_, _, _ = aC, aE, aI
	n = 0
	ah = m.G0
	d = ah - 48
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == n {
		goto h
	}
	K = l0 + 48
	L = 1
	N = 6
	O = 9
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj == 10 {
		goto i
	}
	c = K
j:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if al != 7 {
		p = O
		q = c
		r = N
		s = L
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(am) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	an = Fn4433(m, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ap&64 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aq - 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar != 7 {
		p = O
		q = c
		r = N
		s = L
		goto c
	}
d:
	h = o - 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if as&8 == 0 {
		goto k
	}
	if h != 0 {
		goto l
	}
	P = 1
m:
	p = 10
	q = c
	r = 0
	s = P
c:
	m.StepsLeft = b - 1
	Fn661(m, p, s, 0, r, q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
n:
	m.G0 = d + 48
	m.StepsLeft = b
	return
k:
	Q = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+24))
	m.StepsLeft = b - 1
	Fn4405(m, d+4, av+h, 131, Q)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if ay&4 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4415(m, d+4)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	D = h
	t = Q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = t + (aL + V<<4)
	if D == 0 {
		goto q
	}
	k = l0 + t
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if aQ != 0 {
		goto r
	}
s:
	aS = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	aT = *(*int32)(unsafe.Add(a, uint32(k+68)))
	aU = *(*int32)(unsafe.Add(a, uint32(k+72)))
	*(*int32)(unsafe.Add(a, uint32(u+8))) = aU
	*(*int32)(unsafe.Add(a, uint32(u+4))) = aT
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	D = D - 1
	t = t + 16
	goto p
h:
	J = 1
	m.StepsLeft = b - 1
	Fn660(m, J, -1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		p = J
		q = n
		r = n
		s = n
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	c = ak + 8
	goto j
l:
	P = o
	goto m
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+10)))
	if aX != 0 {
		goto t
	}
	af = F
u:
	*(*int32)(unsafe.Add(a, uint32(af)+40)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4463(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(a9)+28)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bh)+36)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(bl)+40)) = bm
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = 0
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bn&4 != 0 {
		goto v
	}
	I = 8
	z = ag
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == x {
		A = x
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+I))))
	if br != 0 {
		goto f
	}
	I = I + 24
	z = z + 1
	goto w
o:
	i = l0 - -64
	B = h
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto y
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if aG != 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	aI = Fn4452(m, d+4, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	i = i + 16
	B = B - 1
	goto x
y:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(R)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(R)+16))
	e = aA
	C = az * 24
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aB == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if S != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aE = Fn4452(m, d+4, e)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	T = 24
	e = e + T
	C = C - T
	goto B
C:
	m.StepsLeft = b - 1
	aC = Fn4439(m, d+4, S, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
z:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aH + 1
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aW + (f - aV)
	goto e
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(W)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(W)+16))
	j = u
	v = aN
	f = o + V - 1
	E = aM << 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto D
	}
	X = v + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aO != 0 {
		goto F
	}
	Y = j
	Z = f
G:
	aa = 16
	j = Y
	v = v + aa
	f = Z
	E = E - aa
	goto E
F:
	bu = *(*int64)(unsafe.Add(a, uint32(v)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(j))) = bu
	Y = j + 16
	Z = f + 1
	goto G
r:
	ab = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
	goto s
t:
	aY = *(*int32)(unsafe.Add(a, _consts[46]))
	aZ = *(*int32)(unsafe.Add(a, _consts[45]))
	w = aZ
	G = aY * 12
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(c)))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+10)))
		*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(a2)
		a3 = 0
		*(*uint8)(unsafe.Add(a, uint32(ae)+10)) = uint8(a3)
		a4 = *(*int32)(unsafe.Add(a, uint32(c)))
		af = a4
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if F == a0 {
		goto I
	}
J:
	ad = 12
	w = w + ad
	G = G - ad
	goto H
I:
	ac = w + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + h
	goto J
K:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l+32))) = A
	goto K
v:
	H = 8
	y = ag
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == x {
		A = x
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+H))))
	if bp == 0 {
		H = H + 16
		y = y + 1
		goto L
	}
	A = y
	goto b
f:
	A = z
	goto b
	goto f
}
func Fn1899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, f, F, ad, ae, af, ag, s, G, t, H, d, g, I, ah int32
	var ai, aj, u, J, v, w, ak, al, am, i, an, K, L, N, ao, ap int32
	var aq, ar, x, y, as, at, au, av, z, aw, ax, o, p, ay, O, P int32
	var e, h, az, A, Q, aA, R, aB, aC, aD, aE, S, B, q, aF, j int32
	var aG, T, U, V, aH, aI, aJ, aK, C, D, aL, aM, aN, aO, E, aP int32
	var aQ, aR, W, k, aS, X, Y, Z, aT, aU, aV, aa, l, n, aW, aX int32
	var r, aY, ab int32
	ac = m.G0
	c = ac - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	if l3 != 0 {
		goto h
	}
	f = 64
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l3 != 0 {
		goto j
	}
	F = 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	if l6 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	af = Fn4873(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = af
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	G = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if G == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	H = 1
	d = s
	g = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	O = d
	P = g
q:
	e = O
	h = P
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(W) < uint32(h) {
		goto s
	}
	if l6 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l5)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aU + (l4 - aV)
	ab = 0
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
h:
	f = l4
	goto i
j:
	F = l4
	goto k
l:
	m.StepsLeft = b - 1
	ad = Fn4825(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		s = ad
		goto m
	}
a:
	m.StepsLeft = b
	return 0
e:
	if l6 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4827(m, r)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
w:
	ab = -1
	goto u
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, l, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	r = n
	goto e
g:
	l = 8441250
	n = aa
	goto b
x:
	l = 8461396
	n = d
	goto b
y:
	l = 8436638
	n = e
	goto b
z:
	l = 8494135
	n = d
	goto b
n:
	O = s
	P = f
	goto q
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, I, c+20, c+8, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	switch ai - 1 {
	case 0:
		l = 8436638
		n = d
		goto b
	case 1:
		goto A
	case 2:
		goto z
	case 3:
		goto x
	default:
		o = d
		p = g
	case 5:
		goto B
	}
c:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = ay
	d = o
	g = p
	goto o
A:
	if g < 0 {
		goto C
	}
	y = g << 1
	if l6 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	au = Fn4874(m, d, y)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	z = au
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + g
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z + (ax - d)
	o = z
	p = y
	goto c
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if u == 0 {
		o = d
		p = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		o = d
		p = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if 127 < uint32(v) {
		aa = d
		goto g
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u + w
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = v + w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*uint8)(unsafe.Add(a, uint32(v+t))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J - w
	al = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	o = d
	p = g
	goto c
C:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	i = Fn1340(m, l1, d, g-am, 1, l6)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i == 0 {
		r = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != K {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l6 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aq = Fn4873(m, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = aq
I:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	o = x
	p = f
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if L != 0 {
		goto J
	}
	N = l2
K:
	*(*int32)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	goto G
J:
	N = L
	goto K
H:
	m.StepsLeft = b - 1
	ao = Fn4825(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = ao
	goto I
D:
	m.StepsLeft = b - 1
	as = Fn4879(m, d, y)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = as
	goto E
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	aD = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, c+28, c+12, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = aD
M:
	switch S - 1 {
	case 0:
		goto y
	case 1:
		goto N
	case 2:
		l = 8494135
		n = e
		goto b
	default:
	case 5:
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aR != 0 {
		goto d
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
L:
	R = 0
	m.StepsLeft = b - 1
	aB = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, A, R, R, c+24, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = aB
	goto M
N:
	if h < 0 {
		goto Q
	}
	D = h << 1
	if l6 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	aN = Fn4874(m, e, D)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	E = aN
S:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP + h
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E + (aQ - e)
	e = E
	h = D
	goto d
O:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B == 0 {
		goto T
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 128 < uint32(q) {
		aa = e
		goto g
	}
	if q != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q + B
	goto P
T:
	l = 8423741
	n = e
	goto b
U:
	base.MemoryCopy(m, l0+12, B, q)
	goto V
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	j = Fn1340(m, l1, e, h-aF, 1, l6)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if j == 0 {
		r = e
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j != T {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if l6 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	aJ = Fn4873(m, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	C = aJ
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	e = C
	h = f
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U != 0 {
		goto aa
	}
	V = l2
ab:
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l2
	goto X
aa:
	V = U
	goto ab
Y:
	m.StepsLeft = b - 1
	aH = Fn4825(m, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	C = aH
	goto Z
R:
	m.StepsLeft = b - 1
	aL = Fn4879(m, e, D)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	E = aL
	goto S
s:
	m.StepsLeft = b - 1
	k = Fn1340(m, l1, e, h-W, 1, l6)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if k == 0 {
		r = e
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k != X {
		goto ac
	}
ad:
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Y != 0 {
		goto ae
	}
	Z = l2
af:
	*(*int32)(unsafe.Add(a, uint32(Z))) = k
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
	goto ad
ae:
	Z = Y
	goto af
t:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
v:
	m.StepsLeft = b - 1
	Fn6405(m, r)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn2094(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, a1, q, n, aq, a2, a3, ar, f, a4, j, h, c, d, r, k int32
	var X, as, at, au, av, aw, ax, a5, ay, Y, az, aA, aB, aC, a6, a7 int32
	var w, i, x, aD, aE, y, aF, z, s, g, a8, Z, aa, a9, e, aG int32
	var aH, H, l, I, ba, J, ab, K, bb, L, ac, N, bc, aI, O, ad int32
	var P, bd, aJ, o, p, A, aK, be, Q, ae, bf, aL, aM, aN, aO, af int32
	var aP, ag, t, u, R, aQ, bg, aR, aS, ah, aT, ai, aj, bh, S, bi int32
	var ak, al, bj, aU, bk, bl, bm, aV, bn, bo, bp, bq, B, br, bs, v int32
	var bt, aW, bu, bv, C, aX, aY, aZ, T, bw, bx, by, bz, am, an, bA int32
	var U, bB, V, ao, D, E, F, G, ap, a0 int32
	W = 0
	a1 = m.G0
	q = a1 - 32
	m.G0 = q
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(aq-3) < uint32(n) {
		goto w
	}
	ar = l0 + 16
	m.StepsLeft = b - 1
	f = Fn4876(m, 4, n, 24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n << 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	h = 0
	c = W
	d = W
	r = W
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(n) {
		goto y
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(bj)
	aU = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(aU+1) < uint32(c) {
		goto z
	}
	if uint64(base.I64_extend_i32_u(n)<<2|1-base.I64_extend_i32_u(c)) < 4097 {
		goto A
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bp&64 != 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if bq != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	B = Fn4877(m, f, 1, c, 24)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	bs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bs & -513
	C = B
g:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	ap = C
m:
	m.G0 = q + 32
	m.StepsLeft = b
	return ap
w:
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	m.StepsLeft = b - 1
	Fn4375(m, 8424020, q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[3]))
		ap = a3
		goto m
	}
b:
	m.StepsLeft = b
	return 0
c:
	h = D + 1
	c = E
	d = F
	r = G
	goto x
h:
	*(*uint8)(unsafe.Add(a, uint32(V+j))) = uint8(g)
	D = h
	E = V + 1
	F = ao
	G = z
	goto c
i:
	aZ = 0
	if base.B2i32(d == aZ)|base.B2i32(uint32(z) <= uint32(h)) == aZ {
		goto B
	}
	if d != 0 {
		goto C
	}
	am = 39
D:
	if e == 0 {
		goto E
	}
	an = e + j
	bA = int32(*(*int8)(unsafe.Add(a, uint32(an-1))))
	if 0 <= bA {
		U = e
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(an+1))) = uint8(am)
	U = e + 2
n:
	bB = 92
	*(*uint8)(unsafe.Add(a, uint32(U+j))) = uint8(bB)
	V = U + 1
	ao = d
	goto h
o:
	aX = g - 96
	if int32(1)<<(uint(aX)%32)&2013265921 != 0 {
		goto F
	}
	aY = 0
G:
	if base.B2i32(g == 10)|base.B2i32(uint32(g-91) < 4)|aY != 0 {
		goto i
	}
	if g != 255 {
		V = e
		ao = d
		goto h
	}
	goto i
y:
	if uint32(h) < uint32(r) {
		z = r
		goto j
	}
	k = h + ar
	X = n - h
	as = 0
	if k == as {
		i = as
		goto p
	}
	if X == 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	au = base.I32_extend8_s(at)
	if 0 <= au {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, _consts[49]))
	if av != 0 {
		goto I
	}
	aw = 28076628
	*(*int32)(unsafe.Add(a, _consts[49])) = aw
	ax = aw
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if a5 == 0 {
		w = 1
		goto e
	}
	ay = at - 194
	if 50 < uint32(ay) {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[50])))
	az = 6
	if base.B2i32(Y<<(uint(X*az-az)%32) < 0)&base.B2i32(uint32(X) <= 3) != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	aB = int32(uint32(aA) >> 3)
	if 7 < uint32(aB-16|(aB+Y>>26)) {
		goto a
	}
	aC = aA - 128 | Y<<6
	if 0 <= aC {
		w = 2
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 63 < uint32(a6-128) {
		goto a
	}
	if 0 <= aC<<6 {
		w = 3
		goto e
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if 63 < uint32(a7-128) {
		goto a
	}
	w = 4
e:
	i = w
p:
	if i < 0 {
		goto K
	}
	if uint32(i) < 2 {
		z = r
		goto j
	}
	x = 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == x {
		goto q
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
	if uint32(aD) < 48 {
		goto q
	}
	if base.B2i32(uint32(i) < 3)|base.B2i32(base.I32_extend8_s(aD) < 58) != 0 {
		x = x + 1
		goto L
	}
q:
	if uint32(x) < uint32(i) {
		goto M
	}
	aE = h + i
	y = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != i {
		goto O
	}
P:
	if uint32(y) < uint32(i) {
		z = aE
		goto j
	}
	if i != 0 {
		goto Q
	}
R:
	D = h + i - 1
	E = c + i
	F = d
	G = aE
	goto c
j:
	s = h + ar
	g = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 9 < uint32((g-48)&255) {
		e = c
		goto k
	}
	if d != 0 {
		goto S
	}
	Z = 39
T:
	if c == 0 {
		goto U
	}
	aa = c + j
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(aa-1))))
	if 0 <= a9 {
		e = c
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(aa+1))) = uint8(Z)
	e = c + 2
k:
	aG = g - 34
	if 29 < uint32(aG) {
		goto o
	}
	aH = int32(1) << (uint(aG) % 32)
	if aH&905970134 != 0 {
		goto i
	}
	if aH&33 == 0 {
		goto o
	}
	if d == 0 {
		goto V
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aT != g {
		ai = aT
		goto r
	}
	ak = e
	al = 0
s:
	V = ak
	ao = al
	goto h
a:
	*(*int32)(unsafe.Add(a, _consts[33])) = 25
	w = -1
	goto e
H:
	i = base.B2i32(au != 0)
	goto p
I:
	ax = av
	goto J
K:
	D = h
	E = c
	F = d
	G = r
	goto c
M:
	D = h
	E = c
	F = d
	G = r
	goto c
O:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(k+y))))
	if base.B2i32(aF < 0)|base.B2i32(uint32((aF-48)&255) < 10) != 0 {
		y = y + 1
		goto N
	}
	goto P
Q:
	base.MemoryCopy(m, c+j, k, i)
	goto R
S:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = a8
	goto T
U:
	e = 0
	goto k
r:
	if e == 0 {
		goto W
	}
	aj = e + j
	bh = int32(*(*int8)(unsafe.Add(a, uint32(aj-1))))
	if 0 <= bh {
		S = e
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(aj+1))) = uint8(ai)
	S = e + 2
t:
	bi = 92
	*(*uint8)(unsafe.Add(a, uint32(S+j))) = uint8(bi)
	ak = S + 1
	al = d
	goto s
X:
	ai = 39
	goto r
V:
	H = s + 1
	l = n + (h ^ -1)
	I = 0
	if base.B2i32(H&3 == I)|base.B2i32(l == I) == I {
		goto Y
	}
	o = H
	p = l
	A = base.B2i32(l != I)
f:
	if A == 0 {
		goto u
	}
	aK = g & 255
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(aK == be)|base.B2i32(uint32(p) < 4) == 0 {
		goto Z
	}
	aP = o
	ag = p
aa:
	if ag == 0 {
		goto u
	}
	t = aP
	u = ag
d:
	R = t
	aQ = u
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if g&255 == bg {
		goto ac
	}
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		R = R + aR
		aQ = aS
		goto ab
	}
u:
	ah = 0
ad:
	if ah == 0 {
		goto X
	}
	ak = e
	al = ah
	goto s
Y:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ba == g&255 {
		goto ae
	}
	J = l - 1
	ab = 0
	K = s + 2
	if base.B2i32(K&3 == ab)|base.B2i32(J == ab) != 0 {
		o = K
		p = J
		A = base.B2i32(J != ab)
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bb == g&255 {
		t = K
		u = J
		goto d
	}
	L = l - 2
	ac = 0
	a0 = 3
	N = s + a0
	if base.B2i32(N&a0 == ac)|base.B2i32(L == ac) != 0 {
		o = N
		p = L
		A = base.B2i32(L != ac)
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bc == g&255 {
		t = N
		u = L
		goto d
	}
	aI = 3
	O = l - aI
	ad = 0
	P = s + 4
	if base.B2i32(P&aI == ad)|base.B2i32(O == ad) != 0 {
		o = P
		p = O
		A = base.B2i32(O != ad)
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bd == g&255 {
		t = P
		u = O
		goto d
	}
	aJ = l - 4
	o = s + 5
	p = aJ
	A = base.B2i32(aJ != 0)
	goto f
ae:
	t = H
	u = l
	goto d
Z:
	Q = o
	ae = p
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	aL = bf ^ aK*16843009
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		t = Q
		u = ae
		goto d
	}
	aN = 4
	aO = Q + aN
	af = ae - aN
	if 3 < uint32(af) {
		Q = aO
		ae = af
		goto af
	}
	aP = aO
	ag = af
	goto aa
ac:
	ah = R
	goto ad
W:
	S = 0
	goto t
z:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aU
	m.StepsLeft = b - 1
	Fn4375(m, 8423964, q+16)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bl&64 != 0 {
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = bm - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4827(m, f)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
v:
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = bo
	goto m
A:
	C = f
	goto g
l:
	m.StepsLeft = b - 1
	v = Fn4873(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aW = c + 1
	if aW != 0 {
		goto ag
	}
ah:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bu&64 != 0 {
		C = v
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bv - 1
	C = v
	goto g
ag:
	base.MemoryCopy(m, v+16, j, aW)
	goto ah
F:
	aY = base.B2i32(uint32(aX) <= 30)
	goto G
B:
	T = e + j
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(g)
	bx = 92
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(by)
	D = h
	E = e + 4
	F = d
	G = z
	goto c
C:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	am = bz
	goto D
E:
	U = 0
	goto n
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, j, e, V, k, g, W, s, t, u, X, Y, Z, p, v int32
	var l, aa, w, x, ab, ac, ad, ae, af, y, ag, ah, z, ai, aj, ak int32
	var q, A, B, al, am, C, an, ao, f, d, ap, r, aq, ar, D, n int32
	var E, as, i, at, F, au, av, aw, ax, ay, G, az, H, aA, aB, aC int32
	var aD, I, J, aE, aF, aG, aH, aI, K, aJ, L, aK, aL, aM, aN, aO int32
	var N, O, aP, aQ, aR, aS, aT, P, aU, aV, Q, R, aW, aX, aY, aZ int32
	var a0, a1, a2, S, a3, a4, T, a5, U, a6, a7, a8, a9, ba, h int32
	if l0 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	c = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	switch j + (e ^ -1) {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = a5
d:
	if h != 0 {
		c = h
		goto p
	}
c:
	m.StepsLeft = b
	return 1
f:
	if l2 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U == a6 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32, int32))(m, l3, U)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = f
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	goto t
u:
	if f != 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if a2 != 0 {
		goto w
	}
	S = 0
	if base.B2i32(l2 == S)|base.B2i32(e == j) == S {
		goto x
	}
h:
	T = 8523593
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto y
	}
	if f != 0 {
		goto z
	}
	P = 0
	if base.B2i32(l2 == P)|base.B2i32(e == j) == P {
		goto A
	}
B:
	Q = 8523593
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
C:
	if l2 == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R == aW {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32, int32))(m, l3, R)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = f
	goto d
D:
	if d == 0 {
		goto u
	}
	goto e
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if an != 46 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ao != 46 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1 == 0 {
		goto D
	}
	if d == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap-r != 2 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aq != 46 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if ar != 46 {
		goto e
	}
	goto b
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if V != 46 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if base.B2i32(g == 0)|base.B2i32(c != W) != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s == t {
		goto E
	}
F:
	if l1 == 0 {
		goto k
	}
	l = s
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(l) {
		goto j
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa != 58 {
		l = l + 1
		goto G
	}
	goto b
H:
	y = 0
	if base.B2i32(l2 == y)|base.B2i32(e == j) == y {
		goto I
	}
J:
	if k == 0 {
		goto K
	}
	C = 8523593
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
M:
	if l2 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == ab {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, l3, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = g
	goto d
j:
	if g == 0 {
		goto H
	}
	goto k
E:
	if l0 == 0 {
		goto N
	}
	u = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		p = u
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		p = u
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = base.B2i32(Z != 0)
m:
	v = p
O:
	if v == 0 {
		goto b
	}
	goto F
N:
	v = 0
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	goto M
a:
	m.StepsLeft = b
	return 0
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto J
K:
	if l0 == 0 {
		goto P
	}
	z = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai != 0 {
		q = z
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		q = z
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(ak != 0)
n:
	A = q
Q:
	if A != 0 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
P:
	A = 0
	goto Q
R:
	B = 8523593
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E != 0 {
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	i = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if i == 0 {
		goto T
	}
	I = 8523593
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
U:
	if l2 != 0 {
		goto V
	}
	L = c
W:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32))(m, l3, L)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
X:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = f
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	goto U
T:
	if l2 != 0 {
		goto Y
	}
	H = c
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32, int32))(m, l3, H)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
Y:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != au {
		goto ab
	}
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == az {
		goto aa
	}
	H = G
	goto Z
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32, int32))(m, l3, F)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto ac
V:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J != aE {
		goto ad
	}
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == aJ {
		goto X
	}
	L = K
	goto W
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32, int32))(m, l3, J)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto ae
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = N
	if l2 == N {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O == aP {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, l3, O)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
o:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto C
A:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 0
	goto f
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto f
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, c, t, g, E, F, G, H, I, h, o, i, J, K, L int32
	var N, O, j, p, u, P, Q, d, R, S, T, v, U, V, W, X int32
	var Y, w, q, Z, aa, ab, ac, ad, ae, af, ag, x, ah, ai, aj, k int32
	var ak, r, al, am, an, ao, ap, y, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, z, aA, aB, aC, aD, A, aE, aF, aG, aH, aI, aJ, aK, s int32
	var aL, B, aM, aN, e, C, aO, aP, aQ, aR, f, aS, l int32
	n = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	t = 2
	if base.B2i32(l2 == n)|(base.B2i32(l0 == n)|base.B2i32(l1 == n)) != 0 {
		l = t
		goto h
	}
	g = 0
	E = *(*int32)(unsafe.Add(a, _consts[51]))
	if E == g {
		h = g
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[52]))
	if F == 0 {
		h = g
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	if G == 0 {
		h = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[54]))
	if H == 0 {
		h = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	h = base.B2i32(I != 0)
d:
	if h != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	o = 0
	if base.B2i32(l2 == o)|(base.B2i32(c == o)|base.B2i32(l1 == o)) != 0 {
		f = t
		goto e
	}
	i = 0
	J = *(*int32)(unsafe.Add(a, _consts[51]))
	if J == i {
		j = i
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[52]))
	if K == 0 {
		j = i
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	if L == 0 {
		j = i
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	if N == 0 {
		j = i
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[55]))
	j = base.B2i32(O != 0)
f:
	if j != 1 {
		f = 10
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 0 {
		goto m
	}
n:
	if uint32(l2) <= uint32(l1) {
		f = p
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch P - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 31, 62, 93:
		goto o
	default:
	case 4:
		goto p
	case 14:
		goto q
	case 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		goto r
	}
	m.StepsLeft = b - 1
	aH = Fn2189(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = aH
b:
	if e == 0 {
		goto c
	}
	if e == l2 {
		f = p
		goto e
	}
	if uint32(e) < uint32(l2) {
		goto s
	}
	C = l2
t:
	m.StepsLeft = b - 1
	Fn2193(m, c, C)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	aR = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = aR
e:
	if f == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn2195(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	l = f
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return l
l:
	l = 10
	goto h
m:
	base.MemoryFill(m, u, int32(0), int32(84))
	goto n
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aQ) <= uint32(l2) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	goto i
g:
	m.StepsLeft = b - 1
	Fn2191(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	aM = Fn2189(m, c, B, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = aM
	goto b
k:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = d
	if s == 0 {
		goto c
	}
	B = s
	goto j
v:
	m.StepsLeft = b - 1
	aJ = Fn2192(m, c, d+2, l2)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = aJ
	goto k
q:
	m.StepsLeft = b - 1
	A = Fn2192(m, c, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aF = Fn2189(m, c, A, l2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = aF
	goto b
p:
	m.StepsLeft = b - 1
	z = Fn2184(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = l1
	m.StepsLeft = b - 1
	aC = Fn2185(m, c, z, l2)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
	goto b
o:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = l1
	m.StepsLeft = b - 1
	ay = Fn2185(m, c, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto b
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l1
	d = l1 + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto x
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch T - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 11, 26, 28, 31, 62, 93:
		goto y
	default:
	case 4:
		goto z
	case 10, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		goto A
	case 14:
		goto B
	case 25:
		goto C
	}
	m.StepsLeft = b - 1
	at = Fn2183(m, c, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	av = Fn2189(m, c, d, l2)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = av
	goto b
C:
	k = d + 1
	if uint32(k) < uint32(l2) {
		goto D
	}
	y = l2
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = d
	B = y
	goto j
B:
	w = d + 1
	m.StepsLeft = b - 1
	q = Fn2186(m, c, w, l2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	ac = Fn2187(m, c, ab, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	m.StepsLeft = b - 1
	af = Fn2187(m, c, w, q)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	x = Fn2188(m, c, q, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ai = Fn2189(m, c, x, l2)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	goto b
y:
	m.StepsLeft = b - 1
	X = Fn2185(m, c, d+1, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	goto b
z:
	m.StepsLeft = b - 1
	v = Fn2184(m, c, d, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	V = Fn2185(m, c, v, l2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = V
	goto b
x:
	m.StepsLeft = b - 1
	R = Fn2183(m, c, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		e = l2
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return 0
A:
	d = d + 1
	goto w
F:
	m.StepsLeft = b - 1
	ar = Fn2188(m, c, r, l2)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = ar
	goto k
D:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ak - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto G
	default:
	case 14:
		goto v
	}
	y = k
	goto E
G:
	m.StepsLeft = b - 1
	r = Fn2190(m, c, k, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r != 0 {
		goto H
	}
I:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = d
	goto c
H:
	m.StepsLeft = b - 1
	am = Fn2187(m, c, k, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn2191(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto I
s:
	C = e
	goto t
u:
	l = 0
	goto h
}
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, al, am, an, ao, ap, j, E, aq, F, G, H, k, l, I, ar int32
	var r, as, J, K, s, p, t, u, L, N, v, O, P, Q, R, S int32
	var T, at, U, V, w, x, au, av, aw, ax, ay, az, W, aA, aB, aC int32
	var y, X, z, aD, aE, aF, aG, aH, aI, d, aJ, aK, Y, aL, aM, aN int32
	var aO, aP, aQ, Z, aR, aS, aT, A, aa, aU, aV, aW, aX, h, aY, ab int32
	var aZ, a0, a1, a2, ac, a3, a4, a5, a6, n, a7, a8, ad, ae, a9, ba int32
	var bb, bc, bd, af, be, q, B, bf, bg, i, bh, ag, bi, bj, e, bk int32
	var bl, bm, C, bn, bo, bp, bq, br, bs, o, bt, bu, ah, bv, c, bw int32
	var f, bx, by, ai, bz, aj, bA, ak, bB, bC, D int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	_, _ = bz, bB
	g = 0
	al = *(*int32)(unsafe.Add(a, _consts[51]))
	if al == g {
		j = g
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[52]))
	if am == 0 {
		j = g
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[53]))
	if an == 0 {
		j = g
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[54]))
	if ao == 0 {
		j = g
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[55]))
	j = base.B2i32(ap != 0)
d:
	if j != 1 {
		f = 10
		goto e
	}
	if l0 == 0 {
		f = 2
		goto e
	}
	if l0 != 0 {
		goto n
	}
o:
	E = 0
	if base.B2i32(l1 == E)|base.B2i32(l2 == E) != 0 {
		c = 2
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aq == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 0
	if base.B2i32(F == G)|1 == G {
		goto q
	}
	if F == 0 {
		goto f
	}
r:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	x = 3
	m.StepsLeft = b - 1
	au = Fn2155(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		c = x
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn2154(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		c = x
		goto b
	}
	m.StepsLeft = b - 1
	ay = Fn2151(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		c = x
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bE
s:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = bL
	f = 0
e:
	if f == 0 {
		D = g
		goto g
	}
	m.StepsLeft = b - 1
	bx = Fn2226(m)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ai = -1
	if bx|l3 != 0 {
		D = ai
		goto g
	}
	bz = base.B2i32(f == 5)
	if f == 5 {
		goto t
	}
	aj = 11290368
u:
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if f == 5 {
		goto v
	}
	ak = 8537558
w:
	m.StepsLeft = b - 1
	bB = Fn498(m, bA, ak, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	D = ai
g:
	m.StepsLeft = b
	return D
n:
	base.MemoryFill(m, l0, int32(0), int32(84))
	goto o
b:
	m.StepsLeft = b - 1
	Fn2195(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	f = c
	goto e
p:
	c = 5
	goto b
f:
	if l1 == 0 {
		goto x
	}
	W = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aA != 0 {
		y = W
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aB != 0 {
		y = W
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	y = base.B2i32(aC != 0)
h:
	X = y
y:
	if X != 0 {
		goto z
	}
	d = 3
	m.StepsLeft = b - 1
	aJ = Fn2155(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		c = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aL == 0 {
		goto A
	}
	if Y == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	aP = Fn2154(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		c = d
		goto b
	}
	if l0 == 0 {
		goto D
	}
	Z = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aR != 0 {
		A = Z
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aS != 0 {
		A = Z
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = base.B2i32(aT != 0)
i:
	aa = A
E:
	if aa == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aU == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aV == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
j:
	m.StepsLeft = b - 1
	aZ = Fn2151(m, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		c = d
		goto b
	}
H:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bJ
k:
	m.StepsLeft = b - 1
	Fn2159(m, l0, 9230784)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
I:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	goto s
q:
	if l1 != 0 {
		goto J
	}
	H = 0
K:
	if H == 0 {
		w = base.B2i32(l1 == l2)
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 0 {
		goto L
	}
	I = 0
M:
	if I == 0 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = ar - k
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == as-l {
		goto O
	}
	V = 1
P:
	w = base.B2i32(V == 0)
l:
	if w == 0 {
		goto r
	}
	goto f
J:
	H = l2
	goto K
L:
	I = k
	goto M
N:
	w = base.B2i32(k == l)
	goto l
O:
	if r == 0 {
		goto Q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J == 0 {
		goto R
	}
	K = 1
	s = k + K
	p = l
	t = r - K
	u = J
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(t == L)|(base.B2i32(u != N)|base.B2i32(N == L)) != 0 {
		Q = p
		R = u
		goto T
	}
	v = 1
	O = p + v
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if P != 0 {
		s = s + v
		p = O
		t = t - v
		u = P
		goto S
	}
	Q = O
	R = 0
T:
	S = Q
	T = R
U:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	U = T - at
V:
	V = U
	goto P
Q:
	U = 0
	goto V
R:
	S = l
	T = 0
	goto U
a:
	m.StepsLeft = b
	return 0
x:
	X = 0
	goto y
z:
	z = 3
	m.StepsLeft = b - 1
	aD = Fn2155(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		c = z
		goto b
	}
	m.StepsLeft = b - 1
	aF = Fn2154(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		c = z
		goto b
	}
	m.StepsLeft = b - 1
	aH = Fn2151(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		c = z
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bF
	goto I
B:
	m.StepsLeft = b - 1
	a1 = Fn2154(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		c = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ac == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a3 != 0 {
		goto W
	}
	a5 = 9230784
	a6 = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	n = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, a5, 16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if n == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ad = a8
	ae = n
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	af = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if af == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = be
	B = af
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 9230784
	bg = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	i = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, bf, 16)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if i == 0 {
		goto Z
	}
	bI = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bI
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	ag = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ag != 0 {
		q = i
		B = ag
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
m:
	m.StepsLeft = b - 1
	bi = Fn2151(m, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bk != 0 {
		goto aa
	}
	if e == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn != bo {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if bp != bq {
		goto c
	}
ab:
	br = 9230784
	bs = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	o = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, br, 16)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if o == 0 {
		ah = 0
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8566884
	*(*int32)(unsafe.Add(a, uint32(o))) = 8566883
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
c:
	ah = 1
ac:
	if ah == 0 {
		c = d
		goto b
	}
	goto H
A:
	if Y != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aM = Fn2154(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		c = d
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aO == 0 {
		bH = *(*int64)(unsafe.Add(a, uint32(l2)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bH
		goto k
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bG
	goto k
D:
	aa = 0
	goto E
F:
	aW = 9230784
	aX = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	h = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, aW, 16)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	goto G
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ad = ac
	ae = a4
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = q
	c = d
	goto b
aa:
	if e == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if bl == bm {
		goto ab
	}
	goto c
t:
	aj = 11290392
	goto u
v:
	ak = 8479287
	goto w
}
func Fn2300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, S, h, T, U, b, g, i, v, j, V, W, X, k, Y, w int32
	var Z, aa, x, e, ab, ac, ad, ae, y, af, ag, z, ah, l, ai, aj int32
	var ak, n, al, am, an, ao, o, ap, A, aq, ar, B, as, at, p, au int32
	var C, av, aw, D, d, q, E, ax, r, s, ay, F, az, aA, G, aB int32
	var H, I, aC, J, K, L, aD, N, aE, aF, f, aG, t, O, aH, u int32
	var aI, aJ, aK, aL, P, Q int32
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = R
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(h) {
		Q = 0
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	b = U
	g = 0
	i = T
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch i {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(D) < uint32(d+2) {
		f = d
		goto b
	}
	if b == 8722 {
		goto l
	}
	q = b
m:
	E = q - 65377
	if uint32(E) <= 62 {
		goto n
	}
	r = q
o:
	m.StepsLeft = c - 1
	s = Fn6446(m, r, -127570, 11193424, 65510, 63785, 11151616, 40865, -16416, 11141504, 8207, -334, 11139616, 939, 167, 13261)
	a = m.M
	c = m.StepsLeft
	if s == 65535 {
		goto e
	}
	if i != 2 {
		goto p
	}
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + I
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 94
	K = base.I32_div_u_s(s&65535, J)
	L = 33
	aD = K + L
	*(*uint8)(unsafe.Add(a, uint32(aC+d))) = uint8(aD)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N + I
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = s - K*J + L
	*(*uint8)(unsafe.Add(a, uint32(N+aE))) = uint8(aF)
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = aL + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	h = P
	goto g
f:
	m.StepsLeft = c
	return Q
q:
	Q = 15
	goto f
c:
	goto q
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = aG - base.I32_extend8_s(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aH) < uint32(u+t) {
		goto c
	}
	if u != 0 {
		goto s
	}
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ + aK
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - base.I32_extend8_s(g)
	goto c
k:
	if uint32(b) <= 127 {
		goto u
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(at) < uint32(p+4) {
		f = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = au + p
	if b == 165 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 2118789147
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + 4
	goto a
j:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto w
	}
	x = 0
x:
	if x != 0 {
		goto e
	}
	if uint32(b) <= 127 {
		goto y
	}
	if b != 8254 {
		goto z
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == al {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = 126
	*(*uint8)(unsafe.Add(a, uint32(am+n))) = uint8(an)
	goto a
i:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto A
	}
	v = 0
B:
	if v != 0 {
		goto e
	}
	if uint32(b) <= 127 {
		goto C
	}
	if base.B2i32(b != 8254)&base.B2i32(b != 165) != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(X) < uint32(k+4) {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Y + k
	if b == 165 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 2118789147
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa + 4
	goto a
A:
	v = base.B2i32(uint32(b) <= 27)
	goto B
C:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == V {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(W+j))) = uint8(b)
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(w))) = 1548363803
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z + 4
	goto a
w:
	x = base.B2i32(uint32(b) <= 27)
	goto x
y:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(b == 92)|base.B2i32(b == 126) == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ad) < uint32(e+4) {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = ae + e
	af = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(af)
	ag = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ag)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + 4
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(z+ah+3))) = uint8(b)
	goto a
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == ab {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ac+e))) = uint8(b)
	goto a
z:
	if b != 165 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == ai {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = 92
	*(*uint8)(unsafe.Add(a, uint32(aj+l))) = uint8(ak)
	goto a
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ao) < uint32(o+4) {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = ap + o
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ar)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + 4
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(B+as+3))) = uint8(b)
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(C))) = 1548363803
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av + 4
	goto a
l:
	q = 65293
	goto m
n:
	ax = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[59])))
	r = ax
	goto o
p:
	if uint32(D) < uint32(d+3) {
		f = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = ay + d
	az = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aA)
	G = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + H
	b = r
	g = g + H
	i = G
	goto h
r:
	m.StepsLeft = c
	return 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aI+t, O, u)
	goto t
}
func Fn2682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, aM, c, y, R, aN, j, S, T, U, aO, V, z, A, B, W int32
	var aP, C, aQ, X, Y, Z, aR, D, aa, aS, aT, p, aU, q, aV, ab int32
	var r, aW, E, g, ac, ad, ae, af, F, ag, ah, ai, G, aj, ak, aX int32
	var k, al, f, aY, aZ, H, a0, am, an, I, J, K, L, a1, a2, ao int32
	var ap, N, s, aq, ar, as, a3, a4, a5, a6, t, d, a7, a8, a9, at int32
	var ba, bb, l, bc, au, av, bd, be, aw, bf, ax, bg, bh, ay, bi, bj int32
	var bk, bl, bm, bn, bo, O, bp, bq, br, bs, az, bt, bu, bv, bw, bx int32
	var aA, by, bz, bA, bB, bC, bD, aB, aC, aD, h, bE, aE, n, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, aF, bN, bO, aG, bP, u, bQ, aH, i, bR int32
	var aI, o, bS, bT, bU, bV, bW, bX, aJ, bY, bZ, b0, aK, P, b1, b2 int32
	var aL, b3, b4, Q, b5, v, b6, b7, b8, w, x int32
	_, _, _, _, _, _, _, _, _ = bg, bk, bu, bw, by, bA, bL, bZ, b7
	e = 0
	aM = m.G0
	c = aM - 624
	m.G0 = c
	if l3 == e {
		j = e
		goto f
	}
	m.StepsLeft = a - 1
	y = Fn3066(m, l3, 8444838, 8417327)
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		j = e
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(y)+8)))
	if R == 1 {
		j = e
		goto f
	}
	if R != 6 {
		z = e
		goto t
	}
	aN = *(*int32)(unsafe.Add(b, uint32(y)))
	j = aN
f:
	if j == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	T = Fn4404(m, 11290296, j)
	b = m.M
	a = m.StepsLeft
	if T == 0 {
		goto i
	}
	U = T
v:
	aO = *(*int32)(unsafe.Add(b, uint32(U)))
	V = aO
w:
	z = V
t:
	if z == 0 {
		goto x
	}
	if l1&3 == 0 {
		g = l1
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aT == 0 {
		goto y
	}
	p = l1 + 1
	if p&3 == 0 {
		g = p
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aU == 0 {
		k = p
		goto d
	}
	q = l1 + 2
	if q&3 == 0 {
		g = q
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aV == 0 {
		k = q
		goto d
	}
	ab = 3
	r = l1 + ab
	if r&ab == 0 {
		g = r
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aW == 0 {
		k = r
		goto d
	}
	E = l1 + 4
	if E&3 != 0 {
		k = E
		goto d
	}
	g = E
c:
	ac = g - 5
	ad = g - 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 4
	af = ac + ae
	F = ad + ae
	ag = *(*int32)(unsafe.Add(b, uint32(F)))
	ah = -2139062144
	if (16843008-ag|ag)&ah == ah {
		ac = af
		ad = F
		goto z
	}
	ai = af
	G = F
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = 1
	ak = ai + aj
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aX != 0 {
		ai = ak
		G = G + aj
		goto A
	}
	k = ak
d:
	al = k - l1
B:
	m.StepsLeft = a - 1
	f = Fn2580(m, z, l1, al)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if f == 0 {
		x = e
		goto g
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if aZ == 0 {
		w = e
		goto h
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	if H == 0 {
		s = e
		goto j
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if a0 != 4 {
		s = e
		goto j
	}
	am = H + 16
	an = 8420457
	if am == an {
		goto C
	}
	I = am
	J = an
	K = 4
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == 0 {
		goto E
	}
	L = 1
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(a2)+uint32(_consts[42]))))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(a1)+uint32(_consts[42]))))
	if ao == ap {
		I = I + L
		J = J + L
		K = K - L
		goto D
	}
	N = ao - ap
k:
	s = base.B2i32(N == 0)
j:
	aq = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if aq == 0 {
		goto F
	}
	as = aq
G:
	a3 = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = as
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = a3
	m.StepsLeft = a - 1
	a4 = Fn4346(m, c+108, 8516243, c+96)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(c)+108))
	t = 0
	m.StepsLeft = a - 1
	d = Fn798(m, a6, a4, 8, 2, t, t, l3, t, t)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn4827(m, a8)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	at = 0
	if d == at {
		v = at
		goto l
	}
	m.StepsLeft = a - 1
	Fn3063(m, d, l3)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if l3 == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bb == 0 {
		goto m
	}
	l = 0
	m.StepsLeft = a - 1
	Fn3028(m, l3, 2, l, l, l, l, l)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
m:
	au = c + 112
	m.StepsLeft = a - 1
	av = Fn2683(m, d, au)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if uint32(av-300) <= 4294967195 {
		goto H
	}
	ax = 0
	if s != 0 {
		goto I
	}
	aB = ax
	aC = e
J:
	aD = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if aD != 0 {
		goto K
	}
	m.StepsLeft = a - 1
	bL = Fn3033(m, d, 8593202, 16)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
L:
	aF = c + 112
	m.StepsLeft = a - 1
	bN = Fn2683(m, d, aF)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aG = bN - 300
	if uint32(aG) <= 99 {
		goto M
	}
	if 4294967196 <= uint32(aG) {
		goto e
	}
b:
	v = d
l:
	m.StepsLeft = a - 1
	Fn2581(m, f)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if v == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	b7 = Fn3023(m, v, 3)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
n:
	x = 0
g:
	m.G0 = c + 624
	m.StepsLeft = a
	return x
h:
	if l5 == 0 {
		x = w
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = f
	x = w
	goto g
e:
	if l6 != 0 {
		goto N
	}
O:
	if l7 != 0 {
		goto P
	}
Q:
	if l4 == 0 {
		w = d
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = aB
	w = d
	goto h
i:
	V = 0
	goto w
u:
	m.StepsLeft = a - 1
	S = Fn4402(m, 11290296, 8462134, 9)
	b = m.M
	a = m.StepsLeft
	if S != 0 {
		U = S
		goto v
	}
	goto i
x:
	A = 0
	B = *(*int32)(unsafe.Add(b, _consts[62]))
	if B == A {
		D = A
		goto o
	}
	W = *(*int32)(unsafe.Add(b, uint32(B)+12))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aP == 1 {
		Z = W
		goto p
	}
	m.StepsLeft = a - 1
	C = Fn3091(m, B)
	b = m.M
	a = m.StepsLeft
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	switch aQ - 1 {
	case 0:
		Z = C
		goto p
	case 1:
		goto R
	default:
		D = A
	}
o:
	aa = D
S:
	*(*int32)(unsafe.Add(b, uint32(c))) = aa
	m.StepsLeft = a - 1
	Fn4375(m, 8449386, c)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto n
p:
	aR = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	D = aR + 16
	goto o
R:
	X = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if X != 0 {
		goto T
	}
	Y = 8455274
U:
	aa = Y
	goto S
T:
	Y = X + 16
	goto U
a:
	m.StepsLeft = a
	return 0
y:
	al = 0
	goto B
C:
	N = 0
	goto k
E:
	N = 0
	goto k
F:
	ar = 21
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = ar
	as = ar
	goto G
H:
	if l3 == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(b, uint32(l3)))
	if be == 0 {
		goto b
	}
	aw = 0
	m.StepsLeft = a - 1
	Fn3028(m, l3, 9, 2, au, av, aw, aw)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
I:
	m.StepsLeft = a - 1
	bg = Fn3033(m, d, 8593462, 10)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ay = c + 112
	m.StepsLeft = a - 1
	bi = Fn2683(m, d, ay)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 234 {
		O = ax
		goto q
	}
	m.StepsLeft = a - 1
	bk = Fn3033(m, d, 8593482, 10)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bm = Fn2683(m, d, ay)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 334 {
		O = d
		goto q
	}
	m.StepsLeft = a - 1
	Fn2962(m, l0, l3, l2, 56, 8566774, 0)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = a - 1
	bp = Fn799(m, d, 57, 0)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if 0 <= bp {
		goto V
	}
W:
	az = 0
	m.StepsLeft = a - 1
	Fn2962(m, l0, l3, l2, 56, 8492249, az)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bu = Fn3023(m, d, 3)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	v = az
	goto l
X:
	m.StepsLeft = a - 1
	bw = Fn3033(m, d, 8593535, 8)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aA = c + 112
	m.StepsLeft = a - 1
	by = Fn2683(m, d, aA)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bA = Fn3033(m, d, 8593473, 8)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bC = Fn2683(m, d, aA)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aB = O
	aC = base.B2i32(O != 0) | base.B2i32(uint32(bC-200) < 100)
	goto J
V:
	m.StepsLeft = a - 1
	br = Fn800(m, d, 1)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if 0 <= br {
		goto X
	}
	goto W
K:
	m.StepsLeft = a - 1
	h = Fn2685(m, aD)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(b, uint32(h)+12))
	n = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n != aE {
		goto Z
	}
aa:
	if base.B2i32(uint32(n) < uint32(aE)) == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = h + 16
	m.StepsLeft = a - 1
	Fn2962(m, l0, l3, l2, 66, 8430852, c - -64)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, h)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
Z:
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(n+(h+16)))))
	m.StepsLeft = a - 1
	bG = Fn6290(m, bF)
	b = m.M
	a = m.StepsLeft
	if bG == 0 {
		n = n + 1
		goto Y
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = h
	m.StepsLeft = a - 1
	Fn3041(m, d, 8593398, c+80)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, h)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto L
M:
	if l3 == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bP == 0 {
		goto r
	}
	u = 0
	m.StepsLeft = a - 1
	Fn3028(m, l3, 3, u, aF, u, u, u)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
r:
	aH = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if aH != 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(b, _consts[63]))
	if aJ != 0 {
		goto ad
	}
	m.StepsLeft = a - 1
	bZ = Fn3033(m, d, 8593185, 16)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
s:
	aK = c + 112
	m.StepsLeft = a - 1
	P = Fn2683(m, d, aK)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if uint32(P-300) <= 4294967195 {
		goto ae
	}
	if l3 == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(l3)))
	if b4 == 0 {
		goto e
	}
	Q = 0
	m.StepsLeft = a - 1
	Fn3028(m, l3, 10, Q, c+112, P, Q, Q)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto e
ac:
	m.StepsLeft = a - 1
	i = Fn2685(m, aH)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(b, uint32(i)+12))
	o = 0
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != aI {
		goto ag
	}
ah:
	if base.B2i32(uint32(o) < uint32(aI)) == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = i + 16
	m.StepsLeft = a - 1
	Fn2962(m, l0, l3, l2, 66, 8431111, c+32)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, i)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
ag:
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(o+(i+16)))))
	m.StepsLeft = a - 1
	bT = Fn6290(m, bS)
	b = m.M
	a = m.StepsLeft
	if bT == 0 {
		o = o + 1
		goto af
	}
	goto ah
ai:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = i
	m.StepsLeft = a - 1
	Fn3041(m, d, 8593376, c+48)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4827(m, i)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto s
ad:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aJ
	m.StepsLeft = a - 1
	Fn3041(m, d, 8593376, c+16)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto s
ae:
	if l3 == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(l3)))
	if b2 == 0 {
		goto b
	}
	aL = 0
	m.StepsLeft = a - 1
	Fn3028(m, l3, 10, 2, aK, P, aL, aL)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
N:
	*(*int32)(unsafe.Add(b, uint32(l6))) = s
	goto O
P:
	*(*int32)(unsafe.Add(b, uint32(l7))) = aC
	goto Q
}
func Fn2874(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aS, c, I, ak, aT, J, K, al, am, an, aU, aV, f, aW, ao int32
	var ap, aq, aX, L, N, O, P, aY, d, o, aZ, a0, ar, a1, a2, Q int32
	var R, a3, as, S, at, A, B, a4, au, a5, a6, av, T, aw, U, V int32
	var a7, a8, a9, W, ba, bb, ax, bc, bd, p, X, be, ay, e, bf, bg int32
	var bh, bi, q, bj, bk, bl, r, bm, bn, bo, bp, s, bq, br, bs, bt int32
	var az, aA, bu, bv, bw, bx, by, aB, t, Y, Z, bz, C, aC, u, bA int32
	var aa, ab, aD, aE, g, D, bB, bC, aF, h, bD, bE, bF, bG, bH, v int32
	var bI, bJ, aG, aH, w, ac, ad, bK, E, aI, x, bL, ae, af, aJ, aK int32
	var i, F, bM, bN, aL, j, bO, bP, bQ, bR, bS, aM, y, ag, ah, bT int32
	var G, aN, z, bU, ai, aj, aO, aP, k, H, bV, bW, aQ, l, bX, bY int32
	var bZ, b0, b1, aR int32
	_, _, _, _, _, _, _, _ = a0, a1, bE, bG, bP, bR, bY, b0
	n = 0
	aS = m.G0
	c = aS - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(I) {
		goto q
	}
	J = 1
	if I == 0 {
		d = n
		o = J
		goto f
	}
	K = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al != 6 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	f = aV
j:
	if I != 2 {
		d = f
		o = J
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aW - 2 {
	case 0:
		goto s
	case 1:
		d = f
		o = J
		goto f
	default:
	}
	ao = 2
	ap = l0 - -64
	m.StepsLeft = b - 1
	aq = Fn682(m, ap, ao)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aq != 2 {
		goto t
	}
	L = ao
	N = ap
	O = 2
	P = 9
k:
	m.StepsLeft = b - 1
	Fn661(m, P, O, 0, L, N)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn311(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	W = n
v:
	m.StepsLeft = b - 1
	ba = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	ax = *(*int32)(unsafe.Add(a, _consts[64]))
	bc = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	p = bd
	X = bc * 24
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto l
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if be == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p+20)))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if W != 0 {
		goto x
	}
y:
	if ay != 0 {
		goto z
	}
A:
	if o != 0 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v != 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	if 57 < ag {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ag <= 47 {
		goto D
	}
E:
	G = y + 16
	aN = c + 8
	z = 0
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = base.B2i32(bU == 45)
	aj = int32(*(*int8)(unsafe.Add(a, uint32(G+ai))))
	if base.B2i32(aj == 48)&base.B2i32(2 <= uint32(ah)) != 0 {
		l = z
		goto c
	}
	aO = ah - ai
	aP = 10
	if base.B2i32(aP < aO)|base.B2i32(aO == aP)&base.B2i32(51 <= aj) != 0 {
		l = z
		goto c
	}
	k = aj - 48
	H = ai + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = k
	if ah == H {
		goto G
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G+H))))
	aQ = (bW - 48) & 255
	if 9 < uint32(aQ) {
		l = z
		goto c
	}
	k = k*10 + aQ
	H = H + 1
	goto F
t:
	d = f
	o = base.B2i32(aq != 0)
	goto f
s:
	d = f
	o = 0
	goto f
q:
	ak = 0
	m.StepsLeft = b - 1
	Fn660(m, ak, 2)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT == 0 {
		L = ak
		N = n
		O = n
		P = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
r:
	am = 1
	if al == am {
		f = n
		goto j
	}
	m.StepsLeft = b - 1
	an = Fn678(m, K, 1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if an != 0 {
		f = an
		goto j
	}
	L = 5
	N = K
	O = am
	P = 9
	goto k
u:
	a0 = 11202132
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ar == 0 {
		goto H
	}
	Q = ar
I:
	R = *(*int32)(unsafe.Add(a, _consts[65]))
	a3 = *(*int32)(unsafe.Add(a, _consts[66]))
	as = *(*int32)(unsafe.Add(a, uint32(R+(a3|Q)<<2)))
	if as == -1 {
		goto m
	}
	S = as + R
	at = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if at == d {
		U = S
		goto n
	}
	A = S
	B = at
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if base.B2i32(B == 0)|base.B2i32(a4 != Q) != 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != a5 {
		goto o
	}
	m.StepsLeft = b - 1
	a6 = Fn6380(m, B+16, d+16, au)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		U = A
		goto n
	}
o:
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if av == -1 {
		goto m
	}
	T = av + R
	aw = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aw != d {
		A = T
		B = aw
		goto J
	}
	U = T
n:
	V = U
K:
	if V == 0 {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+84))
	W = a9
	goto v
H:
	m.StepsLeft = b - 1
	a1 = Fn4386(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = a2
	goto I
m:
	V = 0
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8497533, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto l
b:
	aR = 24
	p = p + aR
	X = X - aR
	goto w
x:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bf != W {
		goto b
	}
	goto y
z:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if bg == 0 {
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	bh = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q != 0 {
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn711(m, c+8, 8477503, 12)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn711(m, c+8, 8477491, 11)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
P:
	az = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if aA != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn711(m, c+8, 8477432, 21)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
R:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	m.StepsLeft = b - 1
	Fn710(m, c+8, 8417155, 6, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if 57 < Y {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Y <= 47 {
		goto S
	}
T:
	C = t + 16
	aC = c + 28
	u = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aa = base.B2i32(bA == 45)
	ab = int32(*(*int8)(unsafe.Add(a, uint32(C+aa))))
	if base.B2i32(ab == 48)&base.B2i32(2 <= uint32(Z)) != 0 {
		h = u
		goto d
	}
	aD = Z - aa
	aE = 10
	if base.B2i32(aE < aD)|base.B2i32(aD == aE)&base.B2i32(51 <= ab) != 0 {
		h = u
		goto d
	}
	g = ab - 48
	D = aa + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = g
	if Z == D {
		goto V
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C+D))))
	aF = (bC - 48) & 255
	if 9 < uint32(aF) {
		h = u
		goto d
	}
	g = g*10 + aF
	D = D + 1
	goto U
M:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bj&64 == 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn714(m, c+8, 8477503, 12, q)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto p
W:
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bk + 1
	goto X
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bm&64 == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn714(m, c+8, 8477503, 12, r)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto p
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bn + 1
	goto Z
O:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bq&64 == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn714(m, c+8, 8477491, 11, s)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto P
aa:
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = br + 1
	goto ab
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(az)+28))
	m.StepsLeft = b - 1
	Fn716(m, c+8, 8477432, 21, aA, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto R
h:
	m.StepsLeft = b - 1
	bG = Fn4437(m, aB, t, c+8)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
S:
	if Y != 45 {
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if uint32((bz-58)&255) < 246 {
		goto h
	}
	goto T
ac:
	if h == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bE = Fn4453(m, aB, bD, c+8)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
d:
	goto ac
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bB == 45 {
		goto ad
	}
	if g < 0 {
		h = u
		goto d
	}
ae:
	h = 1
	goto d
ad:
	if g-1 < 0 {
		h = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0 - g
	goto ae
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bI&64 != 0 {
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ + 1
	aG = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(w)+16)))
	if 57 < ac {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ac <= 47 {
		goto ah
	}
ai:
	E = w + 16
	aI = c + 28
	x = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ae = base.B2i32(bL == 45)
	af = int32(*(*int8)(unsafe.Add(a, uint32(E+ae))))
	if base.B2i32(af == 48)&base.B2i32(2 <= uint32(ad)) != 0 {
		j = x
		goto e
	}
	aJ = ad - ae
	aK = 10
	if base.B2i32(aK < aJ)|base.B2i32(aJ == aK)&base.B2i32(51 <= af) != 0 {
		j = x
		goto e
	}
	i = af - 48
	F = ae + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = i
	if ad == F {
		goto ak
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	aL = (bN - 48) & 255
	if 9 < uint32(aL) {
		j = x
		goto e
	}
	i = i*10 + aL
	F = F + 1
	goto aj
af:
	aG = 6
	goto ag
i:
	m.StepsLeft = b - 1
	bR = Fn4437(m, aH, w, c+8)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ah:
	if ac != 45 {
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if uint32((bK-58)&255) < 246 {
		goto i
	}
	goto ai
al:
	if j == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bP = Fn4453(m, aH, bO, c+8)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
e:
	goto al
ak:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bM == 45 {
		goto am
	}
	if i < 0 {
		j = x
		goto e
	}
an:
	j = 1
	goto e
am:
	if i-1 < 0 {
		j = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0 - i
	goto an
g:
	m.StepsLeft = b - 1
	b0 = Fn4437(m, aM, y, 11295328)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
D:
	if ag != 45 {
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if uint32((bT-58)&255) < 246 {
		goto g
	}
	goto E
ao:
	if l == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	bY = Fn4453(m, aM, bX, 11295328)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
c:
	goto ao
G:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bV == 45 {
		goto ap
	}
	if k < 0 {
		l = z
		goto c
	}
aq:
	l = 1
	goto c
ap:
	if k-1 < 0 {
		l = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0 - k
	goto aq
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, g, d9, d, ae, ea, eb, ec, ed, cn, N, bl, bm, co, cp, ee int32
	var af, bn, cq, bo, ef, bp, eg, eh, cr, ei, bq, cs, ct, cu, br, ej int32
	var bs, ek, bt, el, em, en, bu, cv, eo, ag, cw, ep, cx, eq, er, es int32
	var O, et, eu, cy, ev, ew, x, e, f, c, ah, ex, ai, bv, aj, ey int32
	var ak, bw, al, ez, cz, am, bx, an, eA, cA, i, j, P, cB, eB, ao int32
	var by, eC, cC, cD, cE, cF, bz, cG, bA, y, z, ap, cH, eD, cI, cJ int32
	var cK, aq, eE, ar, bB, as, eF, at, bC, au, eG, cL, av, bD, aw, eH int32
	var cM, k, l, Q, cN, eI, ax, bE, eJ, cO, cP, cQ, cR, bF, cS, bG int32
	var A, B, ay, cT, eK, cU, cV, cW, az, eL, aA, bH, aB, eM, aC, bI int32
	var aD, eN, cX, aE, bJ, aF, eO, cY, n, o, R, cZ, eP, aG, bK, eQ int32
	var c0, c1, c2, c3, bL, c4, bM, C, D, aH, c5, eR, c6, c7, c8, aI int32
	var eS, aJ, bN, aK, eT, aL, bO, aM, eU, c9, aN, bP, aO, eV, da, p int32
	var q, S, eW, aP, bQ, eX, db, dc, dd, de, bR, df, bS, E, F, aQ int32
	var dg, eY, dh, di, dj, aR, eZ, aS, bT, aT, e0, aU, bU, aV, e1, dk int32
	var aW, bV, aX, e2, dl, r, s, T, e3, aY, bW, e4, dm, dn, do, dp int32
	var bX, dq, bY, G, H, aZ, dr, e5, ds, dt, du, a0, e6, a1, bZ, a2 int32
	var e7, a3, b0, a4, e8, dv, a5, b1, a6, e9, dw, t, u, U, fa, a7 int32
	var b2, fb, dx, dy, dz, dA, b3, dB, b4, I, J, a8, dC, fc, dD, dE int32
	var dF, a9, fd, ba, b5, bb, fe, bc, b6, bd, ff, dG, be, b7, bf, fg int32
	var dH, v, w, V, fh, bg, b8, fi, dI, dJ, dK, dL, b9, dM, ca, K int32
	var L, bh, dN, fj, dO, dP, dQ, cb, fk, cc, fl, cd, fm, fn, fo, bi int32
	var dR, dS, W, X, Y, dT, bj, dU, Z, fp, fq, fr, fs, dV, dW, ft int32
	var ce, cf, cg, ch, aa, fu, fv, fw, fx, dX, dY, bk, fy, fz, fA, fB int32
	var dZ, ci, d0, cj, fC, ck, fD, fE, d1, fF, cl, d2, d3, ab, d4, ac int32
	var cm, fG, fH, fI, d5, fJ, d6, d7, fK, fL, fM, d8, fN, ad int32
	_, _, _, _, _, _, _, _ = eg, el, fm, fq, fv, fz, fD, fH
	h = l2
	g = l3
	d9 = m.G0
	d = d9 - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	cn = base.B2i32(l4 == -1)
	N = eb
	bl = ec
	bm = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bl != 0 {
		goto E
	}
	if l5 != 0 {
		goto F
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if br == 0 {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bs = ej + 1
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bs) < uint32(ek) {
		bu = bs
		cv = br
		goto H
	}
	bt = bs
I:
	m.StepsLeft = b - 1
	el = Fn4905(m, d+8, bt, 0)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = bt
	cv = en
H:
	eo = 10
	*(*uint8)(unsafe.Add(a, uint32(bu+cv+15))) = uint8(eo)
	ag = bu
t:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(cw+ag)+16)) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ag
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	m.StepsLeft = b - 1
	er = Fn3033(m, l0, cx+16, eq)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O == 0 {
		goto r
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if et&64 != 0 {
		goto r
	}
	eu = *(*int32)(unsafe.Add(a, uint32(O)))
	cy = eu - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, O)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
r:
	m.G0 = d + 16
	m.StepsLeft = b
	return er
c:
	N = N + (ea<<1&8 ^ 24)
	bl = bl - 1
	bm = ad
	goto D
s:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d4)+12)) = ab
	ac = bm + 1
	if ed != ac {
		goto J
	}
K:
	if x == 0 {
		ad = ac
		goto c
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if fL&64 != 0 {
		ad = ac
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(x)))
	d8 = fM - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = d8
	if d8 != 0 {
		ad = ac
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, x)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	ad = ac
	goto c
L:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ci != 0 {
		goto M
	}
	ck = c
N:
	m.StepsLeft = b - 1
	fD = Fn4905(m, d+8, ck, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	cl = ck
	d2 = d1
	d3 = fF
O:
	if c == 0 {
		ab = cl
		goto s
	}
	base.MemoryCopy(m, d2+d3+16, f, c)
	ab = cl
	goto s
b:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb == 0 {
		goto P
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	cc = fk + 1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cc) < uint32(fl) {
		bi = cc
		dR = cb
		goto Q
	}
	cd = cc
R:
	m.StepsLeft = b - 1
	fm = Fn4905(m, d+8, cd, 0)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = cd
	dR = fo
Q:
	*(*uint8)(unsafe.Add(a, uint32(bi+dR+15))) = uint8(g)
	dS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = bi
	W = bi
	X = f
	Y = dS
	dT = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) < uint32(f+c) {
		goto T
	}
	bk = W + 1
	fy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fy) <= uint32(bk) {
		goto U
	}
	dZ = Y
V:
	*(*uint8)(unsafe.Add(a, uint32(bk+dZ+15))) = uint8(g)
	ab = bk
	goto s
u:
	f = e + 16
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = 0
	if base.B2i32(f&3 == ah)|base.B2i32(c == ah) == ah {
		goto W
	}
	i = f
	j = c
	P = base.B2i32(c != ah)
k:
	if P == 0 {
		goto v
	}
	cB = h & 255
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(cB == eB)|base.B2i32(uint32(j) < 4) == 0 {
		goto X
	}
	cG = i
	bA = j
Y:
	if bA == 0 {
		goto v
	}
	y = cG
	z = bA
d:
	ap = y
	cH = z
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if h&255 == eD {
		goto aa
	}
	cI = 1
	cJ = cH - cI
	if cJ != 0 {
		ap = ap + cI
		cH = cJ
		goto Z
	}
v:
	cK = 0
ab:
	if cK != 0 {
		goto b
	}
	aq = 0
	if base.B2i32(f&3 == aq)|base.B2i32(c == aq) == aq {
		goto ac
	}
	k = f
	l = c
	Q = base.B2i32(c != aq)
l:
	if Q == 0 {
		goto w
	}
	cN = g & 255
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(cN == eI)|base.B2i32(uint32(l) < 4) == 0 {
		goto ad
	}
	cS = k
	bG = l
ae:
	if bG == 0 {
		goto w
	}
	A = cS
	B = bG
e:
	ay = A
	cT = B
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if g&255 == eK {
		goto ag
	}
	cU = 1
	cV = cT - cU
	if cV != 0 {
		ay = ay + cU
		cT = cV
		goto af
	}
w:
	cW = 0
ah:
	if cW != 0 {
		goto b
	}
	if cn == 0 {
		goto ai
	}
aj:
	aI = 0
	if base.B2i32(f&3 == aI)|base.B2i32(c == aI) == aI {
		goto ak
	}
	p = f
	q = c
	S = base.B2i32(c != aI)
m:
	if S == 0 {
		goto x
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(10 == eW)|base.B2i32(uint32(q) < 4) == 0 {
		goto al
	}
	df = p
	bS = q
am:
	if bS == 0 {
		goto x
	}
	E = df
	F = bS
f:
	aQ = E
	dg = F
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if 10 == eY {
		goto ao
	}
	dh = 1
	di = dg - dh
	if di != 0 {
		aQ = aQ + dh
		dg = di
		goto an
	}
x:
	dj = 0
ap:
	if dj != 0 {
		goto b
	}
	aR = 0
	if base.B2i32(f&3 == aR)|base.B2i32(c == aR) == aR {
		goto aq
	}
	r = f
	s = c
	T = base.B2i32(c != aR)
n:
	if T == 0 {
		goto y
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(13 == e3)|base.B2i32(uint32(s) < 4) == 0 {
		goto ar
	}
	dq = r
	bY = s
as:
	if bY == 0 {
		goto y
	}
	G = dq
	H = bY
g:
	aZ = G
	dr = H
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if 13 == e5 {
		goto au
	}
	ds = 1
	dt = dr - ds
	if dt != 0 {
		aZ = aZ + ds
		dr = dt
		goto at
	}
y:
	du = 0
av:
	if du != 0 {
		goto b
	}
	a0 = 0
	if base.B2i32(f&3 == a0)|base.B2i32(c == a0) == a0 {
		goto aw
	}
	t = f
	u = c
	U = base.B2i32(c != a0)
o:
	if U == 0 {
		goto z
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(9 == fa)|base.B2i32(uint32(u) < 4) == 0 {
		goto ax
	}
	dB = t
	b4 = u
ay:
	if b4 == 0 {
		goto z
	}
	I = dB
	J = b4
h:
	a8 = I
	dC = J
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if 9 == fc {
		goto aA
	}
	dD = 1
	dE = dC - dD
	if dE != 0 {
		a8 = a8 + dD
		dC = dE
		goto az
	}
z:
	dF = 0
aB:
	if dF != 0 {
		goto b
	}
	a9 = 0
	if base.B2i32(f&3 == a9)|base.B2i32(c == a9) == a9 {
		goto aC
	}
	v = f
	w = c
	V = base.B2i32(c != a9)
p:
	if V == 0 {
		goto A
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(32 == fh)|base.B2i32(uint32(w) < 4) == 0 {
		goto aD
	}
	dM = v
	ca = w
aE:
	if ca == 0 {
		goto A
	}
	K = dM
	L = ca
i:
	bh = K
	dN = L
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if 32 == fj {
		goto aG
	}
	dO = 1
	dP = dN - dO
	if dP != 0 {
		bh = bh + dO
		dN = dP
		goto aF
	}
A:
	dQ = 0
aH:
	if dQ == 0 {
		goto L
	}
	goto b
aI:
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	x = 0
	e = ew
	goto u
E:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if co == 6 {
		goto aI
	}
	if co == 0 {
		ad = bm
		goto c
	}
	m.StepsLeft = b - 1
	cp = Fn4570(m, N)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee == 0 {
		x = cp
		e = cp
		goto u
	}
a:
	m.StepsLeft = b
	return 0
F:
	af = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn != 0 {
		goto aJ
	}
	bp = af
aK:
	m.StepsLeft = b - 1
	eg = Fn4905(m, d+8, bp, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	bq = bp
	cs = cr
	ct = ei
aL:
	if af == 0 {
		ag = bq
		goto t
	}
	cu = 16
	base.MemoryCopy(m, cs+ct+cu, l5+cu, af)
	ag = bq
	goto t
aJ:
	cq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = cq + af
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bo) < uint32(ef) {
		bq = bo
		cs = bn
		ct = cq
		goto aL
	}
	bp = bo
	goto aK
G:
	bt = 1
	goto I
W:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ex == h&255 {
		goto aM
	}
	ai = c - 1
	bv = 0
	aj = e + 17
	if base.B2i32(aj&3 == bv)|base.B2i32(ai == bv) != 0 {
		i = aj
		j = ai
		P = base.B2i32(ai != bv)
		goto k
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ey == h&255 {
		y = aj
		z = ai
		goto d
	}
	ak = c - 2
	bw = 0
	al = e + 18
	if base.B2i32(al&3 == bw)|base.B2i32(ak == bw) != 0 {
		i = al
		j = ak
		P = base.B2i32(ak != bw)
		goto k
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ez == h&255 {
		y = al
		z = ak
		goto d
	}
	cz = 3
	am = c - cz
	bx = 0
	an = e + 19
	if base.B2i32(an&cz == bx)|base.B2i32(am == bx) != 0 {
		i = an
		j = am
		P = base.B2i32(am != bx)
		goto k
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if eA == h&255 {
		y = an
		z = am
		goto d
	}
	cA = c - 4
	i = e + 20
	j = cA
	P = base.B2i32(cA != 0)
	goto k
aM:
	y = f
	z = c
	goto d
X:
	ao = i
	by = j
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ao)))
	cC = eC ^ cB*16843009
	cD = -2139062144
	if (16843008-cC|cC)&cD != cD {
		y = ao
		z = by
		goto d
	}
	cE = 4
	cF = ao + cE
	bz = by - cE
	if 3 < uint32(bz) {
		ao = cF
		by = bz
		goto aN
	}
	cG = cF
	bA = bz
	goto Y
aa:
	cK = ap
	goto ab
ac:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eE == g&255 {
		goto aO
	}
	ar = c - 1
	bB = 0
	as = e + 17
	if base.B2i32(as&3 == bB)|base.B2i32(ar == bB) != 0 {
		k = as
		l = ar
		Q = base.B2i32(ar != bB)
		goto l
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if eF == g&255 {
		A = as
		B = ar
		goto e
	}
	at = c - 2
	bC = 0
	au = e + 18
	if base.B2i32(au&3 == bC)|base.B2i32(at == bC) != 0 {
		k = au
		l = at
		Q = base.B2i32(at != bC)
		goto l
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if eG == g&255 {
		A = au
		B = at
		goto e
	}
	cL = 3
	av = c - cL
	bD = 0
	aw = e + 19
	if base.B2i32(aw&cL == bD)|base.B2i32(av == bD) != 0 {
		k = aw
		l = av
		Q = base.B2i32(av != bD)
		goto l
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if eH == g&255 {
		A = aw
		B = av
		goto e
	}
	cM = c - 4
	k = e + 20
	l = cM
	Q = base.B2i32(cM != 0)
	goto l
aO:
	A = f
	B = c
	goto e
ad:
	ax = k
	bE = l
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	cO = eJ ^ cN*16843009
	cP = -2139062144
	if (16843008-cO|cO)&cP != cP {
		A = ax
		B = bE
		goto e
	}
	cQ = 4
	cR = ax + cQ
	bF = bE - cQ
	if 3 < uint32(bF) {
		ax = cR
		bE = bF
		goto aP
	}
	cS = cR
	bG = bF
	goto ae
ag:
	cW = ay
	goto ah
ai:
	az = 0
	if base.B2i32(f&3 == az)|base.B2i32(c == az) == az {
		goto aQ
	}
	n = f
	o = c
	R = base.B2i32(c != az)
q:
	if R == 0 {
		goto B
	}
	cZ = l4 & 255
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(cZ == eP)|base.B2i32(uint32(o) < 4) == 0 {
		goto aR
	}
	c4 = n
	bM = o
aS:
	if bM == 0 {
		goto B
	}
	C = c4
	D = bM
j:
	aH = C
	c5 = D
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if l4&255 == eR {
		goto aU
	}
	c6 = 1
	c7 = c5 - c6
	if c7 != 0 {
		aH = aH + c6
		c5 = c7
		goto aT
	}
B:
	c8 = 0
aV:
	if c8 != 0 {
		goto b
	}
	goto aj
aQ:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eL == l4&255 {
		goto aW
	}
	aA = c - 1
	bH = 0
	aB = e + 17
	if base.B2i32(aB&3 == bH)|base.B2i32(aA == bH) != 0 {
		n = aB
		o = aA
		R = base.B2i32(aA != bH)
		goto q
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eM == l4&255 {
		C = aB
		D = aA
		goto j
	}
	aC = c - 2
	bI = 0
	aD = e + 18
	if base.B2i32(aD&3 == bI)|base.B2i32(aC == bI) != 0 {
		n = aD
		o = aC
		R = base.B2i32(aC != bI)
		goto q
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if eN == l4&255 {
		C = aD
		D = aC
		goto j
	}
	cX = 3
	aE = c - cX
	bJ = 0
	aF = e + 19
	if base.B2i32(aF&cX == bJ)|base.B2i32(aE == bJ) != 0 {
		n = aF
		o = aE
		R = base.B2i32(aE != bJ)
		goto q
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eO == l4&255 {
		C = aF
		D = aE
		goto j
	}
	cY = c - 4
	n = e + 20
	o = cY
	R = base.B2i32(cY != 0)
	goto q
aW:
	C = f
	D = c
	goto j
aR:
	aG = n
	bK = o
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	c0 = eQ ^ cZ*16843009
	c1 = -2139062144
	if (16843008-c0|c0)&c1 != c1 {
		C = aG
		D = bK
		goto j
	}
	c2 = 4
	c3 = aG + c2
	bL = bK - c2
	if 3 < uint32(bL) {
		aG = c3
		bK = bL
		goto aX
	}
	c4 = c3
	bM = bL
	goto aS
aU:
	c8 = aH
	goto aV
ak:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eS == 10 {
		goto aY
	}
	aJ = c - 1
	bN = 0
	aK = e + 17
	if base.B2i32(aK&3 == bN)|base.B2i32(aJ == bN) != 0 {
		p = aK
		q = aJ
		S = base.B2i32(aJ != bN)
		goto m
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if eT == 10 {
		E = aK
		F = aJ
		goto f
	}
	aL = c - 2
	bO = 0
	aM = e + 18
	if base.B2i32(aM&3 == bO)|base.B2i32(aL == bO) != 0 {
		p = aM
		q = aL
		S = base.B2i32(aL != bO)
		goto m
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eU == 10 {
		E = aM
		F = aL
		goto f
	}
	c9 = 3
	aN = c - c9
	bP = 0
	aO = e + 19
	if base.B2i32(aO&c9 == bP)|base.B2i32(aN == bP) != 0 {
		p = aO
		q = aN
		S = base.B2i32(aN != bP)
		goto m
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if eV == 10 {
		E = aO
		F = aN
		goto f
	}
	da = c - 4
	p = e + 20
	q = da
	S = base.B2i32(da != 0)
	goto m
aY:
	E = f
	F = c
	goto f
al:
	aP = p
	bQ = q
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aP)))
	db = eX ^ 168430090
	dc = -2139062144
	if (16843008-db|db)&dc != dc {
		E = aP
		F = bQ
		goto f
	}
	dd = 4
	de = aP + dd
	bR = bQ - dd
	if 3 < uint32(bR) {
		aP = de
		bQ = bR
		goto aZ
	}
	df = de
	bS = bR
	goto am
ao:
	dj = aQ
	goto ap
aq:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eZ == 13 {
		goto a0
	}
	aS = c - 1
	bT = 0
	aT = e + 17
	if base.B2i32(aT&3 == bT)|base.B2i32(aS == bT) != 0 {
		r = aT
		s = aS
		T = base.B2i32(aS != bT)
		goto n
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if e0 == 13 {
		G = aT
		H = aS
		goto g
	}
	aU = c - 2
	bU = 0
	aV = e + 18
	if base.B2i32(aV&3 == bU)|base.B2i32(aU == bU) != 0 {
		r = aV
		s = aU
		T = base.B2i32(aU != bU)
		goto n
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e1 == 13 {
		G = aV
		H = aU
		goto g
	}
	dk = 3
	aW = c - dk
	bV = 0
	aX = e + 19
	if base.B2i32(aX&dk == bV)|base.B2i32(aW == bV) != 0 {
		r = aX
		s = aW
		T = base.B2i32(aW != bV)
		goto n
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if e2 == 13 {
		G = aX
		H = aW
		goto g
	}
	dl = c - 4
	r = e + 20
	s = dl
	T = base.B2i32(dl != 0)
	goto n
a0:
	G = f
	H = c
	goto g
ar:
	aY = r
	bW = s
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	dm = e4 ^ 218959117
	dn = -2139062144
	if (16843008-dm|dm)&dn != dn {
		G = aY
		H = bW
		goto g
	}
	do = 4
	dp = aY + do
	bX = bW - do
	if 3 < uint32(bX) {
		aY = dp
		bW = bX
		goto a1
	}
	dq = dp
	bY = bX
	goto as
au:
	du = aZ
	goto av
aw:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e6 == 9 {
		goto a2
	}
	a1 = c - 1
	bZ = 0
	a2 = e + 17
	if base.B2i32(a2&3 == bZ)|base.B2i32(a1 == bZ) != 0 {
		t = a2
		u = a1
		U = base.B2i32(a1 != bZ)
		goto o
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if e7 == 9 {
		I = a2
		J = a1
		goto h
	}
	a3 = c - 2
	b0 = 0
	a4 = e + 18
	if base.B2i32(a4&3 == b0)|base.B2i32(a3 == b0) != 0 {
		t = a4
		u = a3
		U = base.B2i32(a3 != b0)
		goto o
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if e8 == 9 {
		I = a4
		J = a3
		goto h
	}
	dv = 3
	a5 = c - dv
	b1 = 0
	a6 = e + 19
	if base.B2i32(a6&dv == b1)|base.B2i32(a5 == b1) != 0 {
		t = a6
		u = a5
		U = base.B2i32(a5 != b1)
		goto o
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if e9 == 9 {
		I = a6
		J = a5
		goto h
	}
	dw = c - 4
	t = e + 20
	u = dw
	U = base.B2i32(dw != 0)
	goto o
a2:
	I = f
	J = c
	goto h
ax:
	a7 = t
	b2 = u
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a7)))
	dx = fb ^ 151587081
	dy = -2139062144
	if (16843008-dx|dx)&dy != dy {
		I = a7
		J = b2
		goto h
	}
	dz = 4
	dA = a7 + dz
	b3 = b2 - dz
	if 3 < uint32(b3) {
		a7 = dA
		b2 = b3
		goto a3
	}
	dB = dA
	b4 = b3
	goto ay
aA:
	dF = a8
	goto aB
aC:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fd == 32 {
		goto a4
	}
	ba = c - 1
	b5 = 0
	bb = e + 17
	if base.B2i32(bb&3 == b5)|base.B2i32(ba == b5) != 0 {
		v = bb
		w = ba
		V = base.B2i32(ba != b5)
		goto p
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if fe == 32 {
		K = bb
		L = ba
		goto i
	}
	bc = c - 2
	b6 = 0
	bd = e + 18
	if base.B2i32(bd&3 == b6)|base.B2i32(bc == b6) != 0 {
		v = bd
		w = bc
		V = base.B2i32(bc != b6)
		goto p
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ff == 32 {
		K = bd
		L = bc
		goto i
	}
	dG = 3
	be = c - dG
	b7 = 0
	bf = e + 19
	if base.B2i32(bf&dG == b7)|base.B2i32(be == b7) != 0 {
		v = bf
		w = be
		V = base.B2i32(be != b7)
		goto p
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if fg == 32 {
		K = bf
		L = be
		goto i
	}
	dH = c - 4
	v = e + 20
	w = dH
	V = base.B2i32(dH != 0)
	goto p
a4:
	K = f
	L = c
	goto i
aD:
	bg = v
	b8 = w
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bg)))
	dI = fi ^ 538976288
	dJ = -2139062144
	if (16843008-dI|dI)&dJ != dJ {
		K = bg
		L = b8
		goto i
	}
	dK = 4
	dL = bg + dK
	b9 = b8 - dK
	if 3 < uint32(b9) {
		bg = dL
		b8 = b9
		goto a5
	}
	dM = dL
	ca = b9
	goto aE
aG:
	dQ = bh
	goto aH
P:
	cd = 1
	goto R
T:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if cn == 0 {
		goto a6
	}
a7:
	dU = 0
	if dT|base.B2i32(g != bj) != 0 {
		ce = W
		cf = bj
		cg = Y
		ch = dU
		goto C
	}
	Z = W + 1
	fp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fp) <= uint32(Z) {
		goto a8
	}
	dV = Y
a9:
	*(*uint8)(unsafe.Add(a, uint32(Z+dV+15))) = uint8(g)
	dW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = Z
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ce = Z
	cf = ft
	cg = dW
	ch = dU
C:
	aa = ce + 1
	fu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fu) <= uint32(aa) {
		goto ba
	}
	dX = cg
bb:
	*(*uint8)(unsafe.Add(a, uint32(aa+dX+15))) = uint8(cf)
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = aa
	W = aa
	X = X + 1
	Y = dY
	dT = ch
	goto S
a6:
	if l4 == bj {
		ce = W
		cf = bj
		cg = Y
		ch = 1
		goto C
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	fq = Fn4905(m, d+8, Z, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dV = fs
	goto a9
ba:
	m.StepsLeft = b - 1
	fv = Fn4905(m, d+8, aa, 0)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dX = fx
	goto bb
U:
	m.StepsLeft = b - 1
	fz = Fn4905(m, d+8, bk, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dZ = fB
	goto V
M:
	d0 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	cj = d0 + c
	fC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cj) < uint32(fC) {
		cl = cj
		d2 = ci
		d3 = d0
		goto O
	}
	ck = cj
	goto N
J:
	cm = ab + 1
	fG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fG) <= uint32(cm) {
		goto bc
	}
	d6 = d4
	d7 = ab
bd:
	*(*uint8)(unsafe.Add(a, uint32(d7+d6)+16)) = uint8(h)
	fK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(fK)+12)) = cm
	goto K
bc:
	m.StepsLeft = b - 1
	fH = Fn4905(m, d+8, cm, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	d6 = d5
	d7 = fJ
	goto bd
}
func Fn3048(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ad, u, ae, g, d, af, A, B, f, ag, ah, C, ai, aj, ak int32
	var al, p, am, an, i, ao, J, K, ap, aq, D, L, ar, N, as, at int32
	var v, O, P, q, j, au, w, c, r, x, E, av, s, h, aw, ax int32
	var F, Q, n, ay, az, o, aA, aB, k, aC, R, aD, S, T, aE, aF int32
	var G, U, t, aG, aH, l, aI, V, W, X, aJ, aK, y, aL, H, Y int32
	var Z, aM, aa, I, e int32
	var ab, aN, ac int64
	z = 0
	ad = m.G0
	u = ad - 144
	m.G0 = u
	if l1 == z {
		goto q
	}
	if l1 != -1 {
		goto r
	}
	g = 0
s:
	if uint32(g-1) <= 32766 {
		goto t
	}
	N = 8192
	m.StepsLeft = b - 1
	as = Fn3036(m, l0, u)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		q = N
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(u)+48))
	if ab <= 0 {
		q = N
		goto c
	}
	aN = int64(*(*int32)(unsafe.Add(a, uint32(l0)+104)))
	ac = ab - aN
	if ac <= 0 {
		goto u
	}
	v = base.I32_wrap_i64(ac) - -8192
v:
	if uint32(g) < uint32(v) {
		goto w
	}
	O = v
x:
	if l1 != -1 {
		goto y
	}
	P = v
z:
	q = P
c:
	m.StepsLeft = b - 1
	j = Fn4884(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 22
	w = j + 16
	c = j
	r = z
	x = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	E = Fn3029(m, l0, w, x-r)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < E {
		goto A
	}
	h = r
B:
	if h == 0 {
		goto C
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4877(m, c, 1, h, 24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aH & -513
	y = t
g:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(y+h)+16)) = uint8(aL)
	e = y
b:
	m.G0 = u + 144
	m.StepsLeft = b
	return e
q:
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	e = ae
	goto b
d:
	e = 0
	goto b
r:
	g = l1
	goto s
t:
	m.StepsLeft = b - 1
	d = Fn4884(m, g&32760+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 22
	A = d + 16
	B = A
	f = z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(f) {
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn3031(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn3029(m, l0, B, g-f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C <= 0 {
		goto i
	}
	B = B + C
	f = f + C
	goto D
a:
	m.StepsLeft = b
	return 0
E:
	D = 0
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&64 != 0 {
		e = D
		goto b
	}
	if L&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = D
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(A+f))) = uint8(aj)
	if uint32(int32(uint32(g)>>1)) <= uint32(f) {
		goto G
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	p = Fn4877(m, d, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = an & -513
	e = p
	goto b
H:
	if f == 0 {
		goto E
	}
	goto h
i:
	goto H
G:
	e = d
	goto b
j:
	m.StepsLeft = b - 1
	i = Fn4873(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 22
	J = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	K = f + J
	if K != 0 {
		goto I
	}
J:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		e = i
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq - 1
	e = i
	goto b
I:
	base.MemoryCopy(m, i+16, A, K)
	goto J
F:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	e = D
	goto b
u:
	v = 8192
	goto v
w:
	O = l1
	goto x
y:
	P = O
	goto z
k:
	w = I + s + 16
	c = I
	r = s
	x = n
	goto e
l:
	I = k
	goto k
m:
	m.StepsLeft = b - 1
	Fn6405(m, c)
	a = m.M
	b = m.StepsLeft
	e = aa
	goto b
n:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = Z
	goto b
C:
	H = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y&64 != 0 {
		e = H
		goto b
	}
	if Y&128 != 0 {
		aa = H
		goto m
	}
	Z = H
	goto n
f:
	m.StepsLeft = b - 1
	l = Fn4873(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 22
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	W = h + V
	if W != 0 {
		goto K
	}
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		y = l
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK - 1
	y = l
	goto g
M:
	w = w + E
	r = s
	goto e
N:
	F = x - -8192
	if uint32(g) < uint32(F) {
		goto O
	}
	Q = F
P:
	if l1 != -1 {
		goto Q
	}
	n = F
R:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	o = Fn4889(m, c, 1, n, 24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if o == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aB & -513
	I = o
	goto k
A:
	s = r + E
	if uint32(s+2048) < uint32(x) {
		goto M
	}
	if s != g {
		goto N
	}
	h = g
	goto B
O:
	Q = l1
	goto P
Q:
	n = Q
	goto R
p:
	G = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U&64 != 0 {
		e = G
		goto b
	}
	if U&128 == 0 {
		Z = G
		goto n
	}
	aa = G
	goto m
o:
	m.StepsLeft = b - 1
	k = Fn4884(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 22
	R = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = aD + R
	if S != 0 {
		goto S
	}
T:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE&64 != 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF - 1
	goto l
S:
	T = 16
	base.MemoryCopy(m, k+T, c+T, S)
	goto T
K:
	X = 16
	base.MemoryCopy(m, l+X, c+X, W)
	goto L
}
func Fn3173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ac, c, s, z, A, ad, B, C, g, o, d, l, p, D, ae int32
	var af, ag, ah, ai, E, aj, F, ak, al, am, G, an, t, ao, ap, aq int32
	var ar, as, H, at, u, au, av, I, aw, ax, ay, J, az, aA, aB, h int32
	var f, i, aC, j, aD, K, L, aE, N, v, aF, aG, aH, aI, O, q int32
	var aJ, aK, aL, P, Q, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, R int32
	var aW, S, aX, T, aY, U, aZ, a0, a1, e, k, a2, V, W, a3, X int32
	var w, a4, a5, a6, a7, Y, r, a8, a9, ba, bb, bc, bd, be, Z, bf int32
	var aa, bg, ab, bh, x, n int32
	var bi, bj, bk, bl, bm int64
	_, _, _ = aM, aS, bb
	y = 0
	ac = m.G0
	c = ac - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s == y {
		goto q
	}
	if s&1 != 0 {
		goto r
	}
	B = l0 + 24
	C = l0 + 28
s:
	g = 0
	o = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(C) {
		goto u
	}
	F = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ak == 0 {
		n = F
		goto c
	}
	m.StepsLeft = b - 1
	Fn4547(m, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bj
	n = F
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return n
q:
	n = 1
	goto c
r:
	z = s & -2
	A = z + 8
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A
	C = A + ad<<2
	goto s
d:
	g = x
	o = o + 4
	goto t
b:
	a1 = m.G0
	e = a1 - 32
	m.G0 = e
	bm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bm
	m.StepsLeft = b - 1
	k = Fn4662(m, e+16)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 10 {
		goto v
	}
	X = l1
	w = V
w:
	switch w {
	case 0:
		Y = 8463158
		goto k
	default:
	case 2:
		goto x
	case 3:
		goto y
	case 8:
		goto z
	}
	m.StepsLeft = b - 1
	a7 = Fn656(m, w)
	a = m.M
	b = m.StepsLeft
	r = a7
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bb = Fn4664(m, ba, e+28, e+24, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	bd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd
	m.StepsLeft = b - 1
	Fn4373(m, 8530075, e)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z&64 != 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = bf - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto f
	}
	if Z&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	ab = 32
	m.G0 = e + ab
	m.StepsLeft = b - 1
	Fn4547(m, c+ab)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	n = 0
	goto c
g:
	h = m.G0
	f = h + -64
	m.G0 = f
	bk = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bk
	m.StepsLeft = b - 1
	i = Fn4662(m, h+-16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bl
	m.StepsLeft = b - 1
	j = Fn4662(m, h+-24)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 10 {
		goto B
	}
	N = l1
	v = K
C:
	switch v {
	case 0:
		O = 8463158
		goto l
	default:
	case 2:
		goto D
	case 3:
		goto E
	case 8:
		goto F
	}
	m.StepsLeft = b - 1
	aI = Fn656(m, v)
	a = m.M
	b = m.StepsLeft
	q = aI
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = h + -4
	Q = h + -8
	m.StepsLeft = b - 1
	aM = Fn4664(m, aL, P, Q, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	aS = Fn4664(m, aR, P, Q, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+-48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(h+-40))) = j
	aU = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(h+-44))) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	m.StepsLeft = b - 1
	Fn4373(m, 8453835, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	S = aW - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto i
	}
	if R&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if T&64 != 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	U = aY - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto j
	}
	if T&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	m.G0 = f - -64
	m.StepsLeft = b - 1
	Fn4547(m, c+32)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	n = 0
	goto c
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if as == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = at
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	if H&65280 != 0 {
		goto J
	}
K:
	av = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = c + 16
	m.StepsLeft = b - 1
	aw = Fn3131(m, av, I)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto L
	}
	J = c + 16
	m.StepsLeft = b - 1
	az = Fn4607(m, c+32, J)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, J)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if az != 0 {
		x = g
		goto d
	}
	goto g
m:
	x = d
	goto d
n:
	if g != 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if G&65280 != 0 {
		goto M
	}
N:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	aq = Fn3131(m, ap, c+32)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto m
o:
	if base.B2i32(l&32 == 0)|base.B2i32(p != 4) != 0 {
		goto b
	}
	goto n
u:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if int32(uint32(l)>>(uint(p)%32))&1 != 0 {
		goto p
	}
	D = 0
	if base.B2i32(l&29360128 == D)|base.B2i32(p != 8) == D {
		goto O
	}
	if l2 != 0 {
		goto o
	}
	if p == 1 {
		goto b
	}
P:
	E = 12
	if l&112|base.B2i32(l&E == E) != 0 {
		goto n
	}
	goto b
p:
	if g == 0 {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if aj == 0 {
		x = g
		goto d
	}
	goto g
O:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	bi = *(*int64)(unsafe.Add(a, uint32(d+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bi
	m.StepsLeft = b - 1
	ah = Fn3139(m, ae, c+8, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto p
	}
	if l2 == 0 {
		goto P
	}
	goto o
a:
	m.StepsLeft = b
	return 0
M:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	goto N
J:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	goto K
L:
	m.StepsLeft = b - 1
	Fn4547(m, I)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	v = aE
	goto C
l:
	q = O
	goto h
E:
	O = 8477279
	goto l
D:
	q = 8481381
	goto h
F:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	q = aH + 16
	goto h
G:
	m.StepsLeft = b - 1
	Fn6405(m, i)
	a = m.M
	b = m.StepsLeft
	goto i
H:
	m.StepsLeft = b - 1
	Fn6405(m, j)
	a = m.M
	b = m.StepsLeft
	goto j
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	X = W + 8
	w = a3
	goto w
k:
	r = Y
	goto e
y:
	Y = 8477279
	goto k
x:
	r = 8481381
	goto e
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	r = a6 + 16
	goto e
A:
	m.StepsLeft = b - 1
	Fn6405(m, k)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn3186(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, V, W, l, n, A, B, t, C, c, i, u, v, e, f, w int32
	var D, X, Y, E, F, Z, o, g, h, x, p, G, H, I, j, J int32
	var aa, K, ab, L, ac, ad, N, ae, k, af, O, ag, ah, ai, aj, ak int32
	var al, q, P, r, am, Q, an, ao, ap, s, aq, ar, R, as, at, au int32
	var av, aw, ax, d, y, ay, az, aA, S, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, T, U int32
	_, _, _, _, _ = ax, aC, aE, aI, aK
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	l = W + l1*28
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if uint32(n-68) < 2 {
		goto f
	}
	A = n - 112
	if int32(1)<<(uint(A)%32)&65603 != 0 {
		goto v
	}
	B = 0
w:
	if B != 0 {
		goto f
	}
	switch n - 59 {
	case 0, 2:
		goto f
	case 1:
		t = l
		goto p
	default:
	}
	if n != 209 {
		t = l
		goto p
	}
f:
	t = l - 28
p:
	C = t
	c = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 0
	u = C
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u + 24
	e = u
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	switch f - 106 {
	case 0, 10, 11, 14:
		goto g
	case 1, 2, 3, 4, 5, 8, 9, 15, 16, 17, 18, 19, 20, 21:
		goto c
	case 6, 7, 12, 22:
		goto h
	case 13:
		goto i
	case 23, 24, 25:
		goto d
	default:
	}
	w = f - 50
	if uint32(w) <= 19 {
		goto A
	}
B:
	switch f - 199 {
	case 0:
		goto i
	case 1, 2:
		goto c
	case 3:
		goto d
	default:
	}
	if f == 165 {
		goto i
	}
	if f == 185 {
		goto g
	}
	switch f - 209 {
	case 0:
		goto h
	default:
	case 3:
		goto d
	}
c:
	F = 28
	v = v - F
	e = e - F
	goto z
o:
	m.StepsLeft = b
	return
v:
	B = base.B2i32(uint32(A) <= 16)
	goto w
q:
	i = U + i
	u = e - 28
	goto y
d:
	U = 1
	goto q
C:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Z != 0 {
		goto D
	}
	G = e
E:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if I != 0 {
		goto F
	}
G:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ae&32 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	O = af - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ah&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aj&8 != 0 {
		goto I
	}
J:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if P&4194304 != 0 {
		goto K
	}
	if P&262144 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aq&64 != 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	R = ar - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	if R != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, s)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
r:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4323(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aw&4 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = c
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 0 {
		C = G
		c = T
		goto x
	}
	goto o
l:
	goto C
i:
	if i == 0 {
		goto l
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	goto l
g:
	if i != 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+26))))
	if X == 1 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	E = Y
	goto s
h:
	if i != 0 {
		U = -1
		goto q
	}
	E = 0
	goto s
A:
	D = int32(1) << (uint(w) % 32)
	if D&229377 != 0 {
		goto g
	}
	if D&788992 != 0 {
		goto h
	}
	if w == 10 {
		goto d
	}
	goto B
D:
	o = v
	g = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = h - 59
	if uint32(x) <= 10 {
		goto N
	}
O:
	switch h - 128 {
	case 0:
		goto b
	case 1, 2, 3:
		goto m
	default:
	}
	if uint32(h-112) < 2 {
		goto b
	}
	switch h - 209 {
	case 0:
		goto b
	case 1, 2:
		p = g
		goto n
	case 3:
		goto m
	default:
	}
	if h == 118 {
		goto b
	}
	if h != 202 {
		p = g
		goto n
	}
m:
	p = g + 1
n:
	o = o - 28
	g = p
	goto M
P:
	G = o - 52
	goto E
b:
	if g == 0 {
		goto P
	}
	p = g - 1
	goto n
N:
	if int32(1)<<(uint(x)%32)&1541 != 0 {
		goto b
	}
	if x == 1 {
		goto m
	}
	goto O
F:
	j = H + 48
	J = I
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if aa == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ab - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
t:
	N = J - 1
	if N != 0 {
		j = j + 16
		J = N
		goto Q
	}
	goto G
a:
	m.StepsLeft = b
	return
H:
	m.StepsLeft = b - 1
	Fn4270(m, k)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3188(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto J
K:
	r = q - 48
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = am - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q == 0 {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q-44)))
	if ao&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4530(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
R:
	m.StepsLeft = b - 1
	Fn4270(m, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
L:
	ax = 11295640
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[67])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, _consts[69])) = az
	*(*int32)(unsafe.Add(a, _consts[68])) = y
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aA - d
	if S == 16384 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, _consts[70]))
	if 31 < uint32(aG) {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, _consts[71]))
	if S == aH {
		aI = 11296748
		aJ = *(*int32)(unsafe.Add(a, _consts[72]))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
		*(*int32)(unsafe.Add(a, _consts[72])) = d
		aK = 11296752
		aL = *(*int32)(unsafe.Add(a, _consts[70]))
		*(*int32)(unsafe.Add(a, _consts[70])) = aL + 1
		goto k
	}
u:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
S:
	aB = *(*int32)(unsafe.Add(a, _consts[73]))
	if 31 < uint32(aB) {
		goto u
	}
	aC = 11296756
	aD = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, _consts[74])) = d
	aE = 11296760
	aF = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = aF + 1
	goto k
}
func Fn3360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, o, p, O, P, i, g, Q, y, R, t, S, T, U, c, V int32
	var W, X, z, Y, Z, aa, A, ab, ac, ad, ae, af, ag, j, B, ah int32
	var ai, aj, ak, al, am, an, ao, d, ap, aq, C, ar, as, at, D, au int32
	var av, aw, ax, ay, u, v, az, aA, E, aB, F, aC, aD, k, q, G int32
	var aE, aF, aG, aH, aI, aJ, H, aK, aL, aM, aN, aO, aP, r, w, l int32
	var aQ, aR, n, aS, aT, h, aU, aV, I, J, aW, aX, s, K, aY, aZ int32
	var x, a0, a1, a2, a3, L, a4, e, f int32
	N = m.G0
	o = N - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P != 1 {
		goto f
	}
	c = p
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 4 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X + z
	m.StepsLeft = b - 1
	Y = Fn4252(m, l1, z, l4)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, _consts[47]))
	if ae == 0 {
		j = Y
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if af == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ag
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	g = Fn4873(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	y = g + 16
	if i != 0 {
		goto n
	}
o:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(R)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if T != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	c = g
	goto k
a:
	m.StepsLeft = b
	return
n:
	base.MemoryCopy(m, y, p+16, i)
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = U - 1
	goto q
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j < 0-B {
		goto r
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ak != 6 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = aC
	q = aD
d:
	switch q {
	case 0:
		goto t
	case 1:
		goto h
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8408198, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, _consts[47]))
	if aN == 0 {
		goto h
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aO == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aP
	f = 0
	goto c
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = W
	goto g
m:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ac == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ad
	f = 1
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8516464, o)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aj
	f = 1
	goto c
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if am == 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	d = Fn4567(m, l2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	C = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto x
	}
	if d == 0 {
		goto y
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		k = u
		q = v
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		k = u
		q = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = u
	q = v
	goto d
v:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	Fn3171(m, an, l4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if as&64 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	D = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aw
	f = 1
	goto c
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ax == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + ay
	f = 0
	goto c
h:
	r = j>>31&B + j
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) <= uint32(r) {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a0 & -513
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(a1+r+16))) = uint8(k)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a2 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	L = l4 + a3
	a4 = *(*int32)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(L))) = a4
	e = L
	f = 6
	goto c
t:
	G = 0
	m.StepsLeft = b - 1
	Fn4371(m, G, 8408256, G)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aF == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aG
	f = 1
	goto c
u:
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = l4 + aM
	f = 1
	goto c
z:
	l = r + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aQ&64 != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	n = Fn4877(m, c, 1, l, 24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aT & -513
	s = n
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	K = r - w
	if K != 0 {
		goto B
	}
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+l+16))) = uint8(aZ)
	goto A
i:
	m.StepsLeft = b - 1
	h = Fn4873(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = aV + 1
	if I != 0 {
		goto D
	}
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&64 != 0 {
		s = h
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aX - 1
	s = h
	goto j
D:
	J = 16
	base.MemoryCopy(m, h+J, c+J, I)
	goto E
B:
	base.MemoryFill(m, s+w+16, int32(32), K)
	goto C
}
func Fn3363(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, af, p, B, C, ag, k, n, D, E, F, G, c, H, I int32
	var g, ah, J, K, ai, L, aj, ak, al, q, am, N, an, O, ao, ap int32
	var aq, P, ar, as, at, au, av, r, aw, Q, ax, R, ay, az, S, aA int32
	var aB, aC, aD, s, aE, T, aF, U, aG, aH, aI, aJ, h, aK, aL, aM int32
	var aN, aO, V, aP, aQ, d, i, aR, W, aS, aT, aU, aV, t, aW, e int32
	var aX, aY, u, aZ, a0, v, a1, a2, a3, a4, a5, X, a6, w, a7, l int32
	var a8, o, a9, x, ba, bb, y, Y, bc, j, bd, Z, be, bf, bg, bh int32
	var z, bi, aa, bj, ab, bk, bl, bm, bn, bo, A, bp, ac, bq, ad, br int32
	var bs, bt int32
	var bu int64
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B == 12 {
		goto m
	}
	k = p
	n = B
n:
	D = n & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	c = k
	H = n
q:
	I = H & 255
	switch I - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(I) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bi == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bj - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4546(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = 1
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4546(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bt + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ag
	goto n
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aR) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4433(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		t = W
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3362(m, t, aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aZ == 0 {
		l = e
		goto i
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 == 10 {
		goto v
	}
	w = e
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
i:
	bu = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bu
	o = l
x:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bb
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Y&65280 == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z == 0 {
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
o:
	d = k
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto q
r:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aw == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ai == J {
		goto z
	}
	L = 0
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, g, K+L, l0+aj, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	O = an - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	P = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
z:
	L = 16
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	if n&255 != 10 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if aA == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn3168(m, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aF - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aL != 2 {
		d = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
u:
	t = i
	goto h
v:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 != 0 {
		goto B
	}
	X = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = X
		goto i
	}
	w = X
	goto w
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3174(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
	goto x
y:
	m.StepsLeft = b - 1
	Fn4546(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3367(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, af, p, C, D, ag, k, n, E, F, G, H, c, I, J int32
	var g, ah, ai, aj, ak, al, q, am, K, an, L, ao, ap, aq, N, ar int32
	var as, at, au, av, r, aw, O, ax, P, ay, az, Q, aA, aB, aC, aD int32
	var s, aE, R, aF, S, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, T int32
	var aP, aQ, d, i, aR, U, aS, aT, aU, aV, t, aW, e, aX, aY, u int32
	var aZ, a0, v, a1, a2, a3, a4, a5, V, a6, w, a7, l, a8, o, a9 int32
	var x, ba, bb, y, W, bc, j, bd, X, be, bf, bg, bh, z, bi, Y int32
	var bj, Z, bk, bl, bm, bn, bo, A, bp, aa, bq, ab, br, bs, bt, B int32
	var bu, ac, bv, ad, bw, bx, by int32
	var bz int64
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C == 12 {
		goto n
	}
	k = p
	n = C
o:
	E = n & 255
	if E == 7 {
		goto p
	}
	if E == 10 {
		goto q
	}
	c = k
	I = n
r:
	J = I & 255
	switch J - 6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if uint32(J) <= 2 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bh
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bi == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bj - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4546(m, bk)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+8)) = 1
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bp == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bq - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4546(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bu == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bv - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4546(m, bw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
h:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return by + 56
n:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	k = D
	n = ag
	goto o
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aR) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	U = Fn4433(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		t = U
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU - 1
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aV
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, t, l0+aW, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aZ == 0 {
		l = e
		goto j
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a0 == 10 {
		goto w
	}
	w = e
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	l = w
j:
	bz = *(*int64)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(l))) = bz
	o = l
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bb
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if W&65280 == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bd - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X == 0 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, j)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
p:
	d = k
	goto c
q:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		d = G
		goto c
	}
	c = G
	I = H
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+as, l0+at, l1, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aw == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ax - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, g, l0+ai, l0+aj, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	L = an - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
l:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	if n&255 != 10 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aA == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn3168(m, Q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aE == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aF - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
m:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aL != 2 {
		d = c
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	T = aO - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
v:
	t = i
	goto i
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a1 != 0 {
		goto A
	}
	V = v + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a6 == 0 {
		l = V
		goto j
	}
	w = V
	goto x
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3174(m, e, u, 2, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = a4
	goto y
z:
	m.StepsLeft = b - 1
	Fn4546(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, g, ac, r, C, D, ad, p, l, E, F, G, H, c, I, J int32
	var h, ae, af, K, s, L, ag, ah, ai, aj, N, ak, al, am, an, ao int32
	var i, ap, aq, ar, as, at, O, au, av, aw, t, ax, ay, P, az, d int32
	var j, aA, Q, aB, aC, aD, aE, u, aF, e, aG, R, S, aH, aI, n int32
	var aJ, aK, v, aL, aM, aN, aO, aP, T, aQ, w, aR, f, aS, aT, q int32
	var x, aU, U, aV, o, aW, y, aX, aY, z, V, aZ, k, a0, W, a1 int32
	var a2, a3, a4, a5, a6, A, a7, X, a8, Y, a9, ba, bb, B, bc, Z int32
	var bd, aa, be, bf, bg int32
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ac
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C == 12 {
		goto m
	}
	p = C
	l = r
n:
	E = p & 255
	if E == 7 {
		goto o
	}
	if E == 10 {
		goto p
	}
	c = l
	I = p
q:
	J = I & 255
	switch J - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(J) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = 1
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if a7 == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4546(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bc == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bd - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4546(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bg + 56
m:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	p = ad
	l = D
	goto n
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aA) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	Q = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aC&64 != 0 {
		u = Q
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD - 1
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aE
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, u, l0+aF, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = l0 + R
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aH == 0 {
		goto v
	}
	n = S
w:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aJ == 0 {
		f = e
		goto j
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK == 10 {
		goto x
	}
	w = e
y:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	f = w
j:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aS == 10 {
		goto z
	}
	q = n
A:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if U&65280 == 0 {
		o = f
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
	o = f
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aW == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aY
	V = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if V&65280 == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
l:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	W = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W == 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a2&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
o:
	d = l
	goto c
p:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		d = G
		goto c
	}
	c = G
	I = H
	goto q
d:
	m.StepsLeft = b - 1
	Fn3359(m, h, l0+af, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	P = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
C:
	m.StepsLeft = b - 1
	Fn3171(m, K, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = 11295328
	goto d
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+ah, l0+ai, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if L == 0 {
		goto C
	}
	if L != 10 {
		t = s
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	t = ag + 8
	goto d
a:
	m.StepsLeft = b
	return 0
t:
	if p&255 != 10 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if ak == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	al = Fn3168(m, N)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an&6 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aq != 2 {
		d = c
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto f
u:
	u = j
	goto i
v:
	m.StepsLeft = b - 1
	Fn3171(m, R, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = 11295328
	goto w
x:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aL != 0 {
		goto D
	}
	T = v + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aQ == 0 {
		f = T
		goto j
	}
	w = T
	goto y
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	aO = Fn3174(m, e, n, 8, int32(uint32(aN)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = aO
	goto k
z:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aT + 8
	goto A
B:
	m.StepsLeft = b - 1
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, f, ag, p, B, C, ah, k, n, D, E, F, G, c, H, I int32
	var g, ai, aj, J, ak, al, K, am, an, ao, q, ap, L, aq, N, ar int32
	var as, at, O, au, av, aw, ax, ay, r, az, P, aA, Q, aB, aC, R int32
	var aD, aE, aF, S, aG, aH, aI, s, aJ, T, aK, U, aL, aM, aN, aO int32
	var h, aP, aQ, aR, aS, aT, V, aU, aV, W, aW, aX, d, i, aY, X int32
	var aZ, a0, a1, a2, t, a3, e, a4, a5, u, a6, a7, v, a8, a9, ba int32
	var bb, bc, Y, bd, w, be, l, bf, o, bg, x, bh, bi, y, Z, bj int32
	var j, bk, aa, bl, bm, bn, bo, z, bp, ab, bq, ac, br, bs, bt, bu int32
	var bv, A, bw, ad, bx, ae, by, bz, bA int32
	var bB int64
	af = m.G0
	f = af - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ag
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B == 12 {
		goto m
	}
	k = p
	n = B
n:
	D = n & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	c = k
	H = n
q:
	I = H & 255
	switch I - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if uint32(I) <= 2 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+W)+8)))
	if aW != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, W, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
d:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bp == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4546(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
f:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bt == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bu)+8)) = 1
b:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bw == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bx - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4546(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bA + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	n = ah
	goto n
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aY) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	X = Fn4433(m, i)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a0&64 != 0 {
		t = X
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 - 1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	t = a2
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, t, l0+a3, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a6 == 0 {
		l = e
		goto i
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a7 == 10 {
		goto v
	}
	w = e
w:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = be
	l = w
i:
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(l))) = bB
	o = l
x:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bi
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Z&65280 == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bj + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = bk - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, j)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
o:
	d = k
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto q
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+av, l0+aw, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if az == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aA - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ak != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 11295328
A:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, g, K, l0+am, l1, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ap == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
z:
	K = J
	goto A
a:
	m.StepsLeft = b
	return 0
t:
	if n&255 != 10 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if aD == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aE = Fn3168(m, R)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+S)+8)))
	if aG == 0 {
		goto B
	}
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aJ == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aK - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN&6 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	h = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aQ != 2 {
		d = c
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
B:
	m.StepsLeft = b - 1
	Fn3171(m, S, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto C
u:
	t = i
	goto h
v:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a8 != 0 {
		goto D
	}
	Y = v + 8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if bd == 0 {
		l = Y
		goto i
	}
	w = Y
	goto w
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	bb = Fn3174(m, e, u, 2, int32(uint32(ba)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = bb
	goto x
y:
	m.StepsLeft = b - 1
	Fn4546(m, j)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, g, ad, r, B, C, ae, p, l, D, E, F, G, c, H, I int32
	var h, af, ag, J, ah, ai, K, L, s, N, aj, ak, al, am, O, an int32
	var ao, ap, P, aq, ar, as, at, i, au, av, aw, ax, ay, Q, az, aA int32
	var R, aB, aC, aD, t, aE, aF, S, aG, d, j, aH, T, aI, aJ, aK int32
	var aL, u, aM, e, aN, U, V, aO, aP, n, aQ, aR, v, aS, aT, aU int32
	var aV, aW, W, aX, w, aY, f, aZ, a0, q, x, a1, X, a2, o, a3 int32
	var y, a4, a5, z, Y, a6, k, a7, Z, a8, a9, ba, bb, bc, bd, A int32
	var be, aa, bf, ab, bg, bh, bi int32
	ac = m.G0
	g = ac - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ad
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if B == 12 {
		goto l
	}
	p = B
	l = r
m:
	D = p & 255
	if D == 7 {
		goto n
	}
	if D == 10 {
		goto o
	}
	c = l
	H = p
p:
	I = H & 255
	switch I - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(I) <= 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R)+8)))
	if aB != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, R, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bb == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = 1
b:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if be == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bf - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4546(m, bg)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bi + 56
l:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	p = ae
	l = C
	goto m
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aH) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	T = Fn4433(m, j)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aJ&64 != 0 {
		u = T
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aK - 1
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aL
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, u, l0+aM, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = l0 + U
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aO == 0 {
		goto u
	}
	n = V
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		f = e
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR == 10 {
		goto w
	}
	w = e
x:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aY
	f = w
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aZ == 10 {
		goto y
	}
	q = n
z:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if X&65280 == 0 {
		o = f
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a2 + 1
	o = f
j:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + a5
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if Y&65280 == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a6 + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, k)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
n:
	d = l
	goto c
o:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
	goto p
e:
	m.StepsLeft = b - 1
	Fn3359(m, h, K, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	S = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	Fn3171(m, L, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	t = 11295328
	goto e
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+ak, l0+al, l1, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
r:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ah == 0 {
		goto C
	}
	K = J
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N == 0 {
		goto B
	}
	if N != 10 {
		t = s
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aj + 8
	goto e
C:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		K = 11295328
		goto D
	}
a:
	m.StepsLeft = b
	return 0
s:
	if p&255 != 10 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if an == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ao = Fn3168(m, O)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+P)+8)))
	if aq == 0 {
		goto E
	}
F:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto b
f:
	m.StepsLeft = b - 1
	i = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if av != 2 {
		d = c
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = ay - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, i)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
E:
	m.StepsLeft = b - 1
	Fn3171(m, P, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto F
t:
	u = j
	goto h
u:
	m.StepsLeft = b - 1
	Fn3171(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = 11295328
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS != 0 {
		goto G
	}
	W = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		f = W
		goto i
	}
	w = W
	goto x
G:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn3174(m, e, n, 8, int32(uint32(aU)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto j
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	q = a0 + 8
	goto z
A:
	m.StepsLeft = b - 1
	Fn4546(m, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, f, X, k, n, B, C, D, c, p, g, Y, Z, aa, ab, ac int32
	var q, ad, E, ae, F, af, ag, ah, G, ai, aj, ak, al, am, r, an int32
	var H, ao, I, ap, aq, J, ar, as, at, au, s, av, K, aw, L, ax int32
	var ay, az, aA, h, aB, aC, aD, aE, aF, N, aG, aH, d, i, aI, O int32
	var aJ, aK, aL, aM, t, aN, e, aO, aP, u, aQ, aR, v, aS, aT, aU int32
	var aV, aW, P, aX, w, aY, l, aZ, o, a0, x, a1, a2, y, Q, a3 int32
	var j, a4, R, a5, a6, a7, a8, z, a9, S, ba, T, bb, bc, bd, be int32
	var bf, A, bg, U, bh, V, bi, bj, bk int32
	var bl int64
	W = m.G0
	f = W - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto m
	}
	if n == 10 {
		goto n
	}
	c = k
	p = n
o:
	switch p - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if uint32(p) <= 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if a9 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	T = ba - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4546(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 1
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bg == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bh - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4546(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
g:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bk + 56
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aI) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	O = Fn4433(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aK&64 != 0 {
		t = O
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL - 1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aM
h:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, t, l0+aN, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		l = e
		goto i
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR == 10 {
		goto t
	}
	w = e
u:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	l = w
i:
	bl = *(*int64)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l))) = bl
	o = l
v:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + a2
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Q&65280 == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a3 + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	R = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a6&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
m:
	d = k
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	p = D
	goto o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+aj, l0+ak, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if an == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, g, l0+Z, l0+aa, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ad == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
r:
	if n != 10 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ar == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	as = Fn3168(m, J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if av == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aw - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
l:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aC != 2 {
		d = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	N = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
s:
	t = i
	goto h
t:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS != 0 {
		goto x
	}
	P = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		l = P
		goto i
	}
	w = P
	goto u
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn3174(m, e, u, 2, int32(uint32(aU)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto v
w:
	m.StepsLeft = b - 1
	Fn4546(m, j)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, f, Y, k, n, A, B, C, c, p, g, Z, aa, D, ab, ac int32
	var E, ad, ae, af, q, ag, F, ah, G, ai, aj, ak, H, al, am, an int32
	var ao, ap, r, aq, I, ar, J, as, at, K, au, av, aw, L, ax, ay int32
	var az, s, aA, N, aB, O, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK int32
	var P, aL, aM, Q, aN, aO, d, i, aP, R, aQ, aR, aS, aT, t, aU int32
	var e, aV, aW, u, aX, aY, v, aZ, a0, a1, a2, a3, S, a4, w, a5 int32
	var l, a6, o, a7, x, a8, a9, y, T, ba, j, bb, U, bc, bd, be int32
	var bf, z, bg, V, bh, W, bi, bj, bk, bl, bm int32
	var bn int64
	X = m.G0
	f = X - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + Y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n == 7 {
		goto l
	}
	if n == 10 {
		goto m
	}
	c = k
	p = n
n:
	switch p - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(p) <= 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q)+8)))
	if aN != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3171(m, Q, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bg == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bh - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4546(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
f:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bk == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bl)+8)) = 1
b:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bm + 56
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aP) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	R = Fn4433(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aR&64 != 0 {
		t = R
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aS - 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aT
g:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3366(m, t, l0+aU, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aX == 0 {
		l = e
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aY == 10 {
		goto s
	}
	w = e
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	l = w
h:
	bn = *(*int64)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(l))) = bn
	o = l
u:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + a9
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if T&65280 == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ba + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	U = bb - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U == 0 {
		goto v
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bd&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
l:
	d = k
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	p = C
	goto n
o:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3360(m, c, l0+am, l0+an, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aq == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ar - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ab != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = 11295328
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3359(m, g, E, l0+ad, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ag == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4546(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	H = ak - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
w:
	E = D
	goto x
a:
	m.StepsLeft = b
	return 0
q:
	if n != 10 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if au == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	av = Fn3168(m, K)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+L)+8)))
	if ax == 0 {
		goto y
	}
z:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aA == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aB - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
k:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aE&6 == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aF)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	h = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aH != 2 {
		d = c
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aK - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, h)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
y:
	m.StepsLeft = b - 1
	Fn3171(m, L, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto z
r:
	t = i
	goto g
s:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aZ != 0 {
		goto A
	}
	S = v + 8
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a4 == 0 {
		l = S
		goto h
	}
	w = S
	goto t
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	a2 = Fn3174(m, e, u, 2, int32(uint32(a1)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	o = a2
	goto u
v:
	m.StepsLeft = b - 1
	Fn4546(m, j)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, f, c, ay, v, R, S, az, p, T, U, aA, V, e, W, aB int32
	var aC, q, aD, r, aE, aF, j, aG, w, aH, aI, d, x, aJ, aK, aL int32
	var aM, k, X, aN, aO, Y, Z, aP, y, z, aa, aQ, ab, A, ac, s int32
	var t, aR, ad, aS, aT, ae, B, af, C, D, ag, aU, aV, aW, ah, aX int32
	var aY, aZ, a0, a1, E, a2, a3, F, ai, a4, G, a5, aj, a6, a7, a8 int32
	var ak, H, I, a9, ba, bb, g, bc, bd, J, be, bf, bg, bh, bi, al int32
	var bj, K, bk, h, L, bl, am, bm, o, bn, N, bo, bp, O, an, bq int32
	var l, br, bs, bt, bu, bv, bw, bx, by, i, bz, ao, ap, aq, ar, bA int32
	var P, as, bB, u, bC, at, bD, n, bE, au, bF, bG, bH, bI, Q, bJ int32
	var av, bK, aw, bL, bM, bN int32
	var bO int64
	_, _ = aL, aZ
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + ay
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if R == 12 {
		goto q
	}
	p = v
	T = R
r:
	switch T&255 - 8 {
	case 0:
		V = p
		goto e
	default:
	case 2:
		goto s
	}
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, p, a7, l1, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
u:
	i = 11295328
f:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	ao = 0
	if base.B2i32(bz == ao)|base.B2i32(i == ao) != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ap&65280 == 0 {
		u = i
		goto g
	}
	if ap&255 == 10 {
		goto v
	}
	P = i
w:
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bB + 1
	u = P
g:
	bO = *(*int64)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = l0 + bC
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(at))) = bO
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	au = bE - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bG&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, n)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
d:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = l0 + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if bJ == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bK - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn4546(m, bL)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
h:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bN + 56
c:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bs, c, bt+bu)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	i = bx
	goto f
i:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bc == 0 {
		h = g
		goto j
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bd == 10 {
		goto y
	}
	K = g
z:
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bk
	h = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if am&65280 == 0 {
		o = h
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bm + 1
	o = h
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + bp
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	if an&65280 == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bq + 1
	goto b
l:
	I = ak + e
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if a9 == 0 {
		l = e
		goto c
	}
	if H == 0 {
		g = I
		goto i
	}
	m.StepsLeft = b - 1
	ba = Fn3390(m, H, I, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	i = ba
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aB + aC
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if W != aD {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto A
	}
	if r < 0 {
		goto B
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if a5&33554431 != 0 {
		goto C
	}
	aj = 0
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = a6
	H = aj
	goto l
s:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if aA != 8 {
		goto t
	}
	V = U + 8
	goto e
q:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	p = S
	T = az
	goto r
A:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = r
	H = aE
	goto l
B:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aG) {
		goto E
	}
	d = e
	x = W
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aJ != 0 {
		goto m
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aK&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aL = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto G
	}
H:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+204))
	if aU != 0 {
		l = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aV&128 == 0 {
		l = d
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aW != 0 {
		goto I
	}
J:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aZ = Fn4439(m, aY, j, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a1 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + a3
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ai&65280 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
	goto b
E:
	m.StepsLeft = b - 1
	w = Fn4279(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if w == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aI
	goto F
a:
	m.StepsLeft = b
	return 0
G:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(X) {
		goto K
	}
	y = k
L:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z+(aa|aQ)<<2)))
	if ab == -1 {
		goto n
	}
	A = ab + z
	ac = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ac == j {
		C = A
		goto o
	}
	s = A
	t = ac
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aR != aa) != 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ad != aS {
		goto p
	}
	m.StepsLeft = b - 1
	aT = Fn6380(m, t+16, j+16, ad)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		C = s
		goto o
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ae == -1 {
		goto n
	}
	B = ae + z
	af = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if af != j {
		s = B
		t = af
		goto M
	}
	C = B
o:
	D = C
N:
	if D != 0 {
		g = D
		goto i
	}
	goto H
K:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aN&64 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X - 1
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = aO
P:
	m.StepsLeft = b - 1
	Z = Fn4433(m, Y)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	y = Z
	goto L
O:
	Y = k
	goto P
n:
	D = 0
	goto N
I:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
	goto J
C:
	aj = G
	goto D
y:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if be != 0 {
		goto Q
	}
	al = J + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if bj == 0 {
		h = al
		goto j
	}
	K = al
	goto z
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	bh = Fn3174(m, g, c, 1, int32(uint32(bg)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = bh
	goto k
v:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = aq + 8
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+17)))
	if bA == 0 {
		u = ar
		goto g
	}
	P = ar
	goto w
x:
	m.StepsLeft = b - 1
	Fn4546(m, n)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, f, ay, az, v, S, T, aA, o, U, V, aB, W, c, e, X int32
	var aC, aD, p, aE, q, aF, aG, i, aH, w, aI, aJ, d, x, aK, aL int32
	var aM, aN, j, Y, aO, aP, Z, aa, aQ, y, z, ab, aR, ac, A, ad int32
	var r, s, aS, ae, aT, aU, af, B, ag, C, D, ah, aV, aW, aX, aY int32
	var aZ, a0, E, a1, a2, F, ai, a3, G, a4, aj, a5, a6, a7, ak, H int32
	var I, a8, a9, ba, g, bb, bc, J, bd, be, bf, bg, bh, al, bi, K int32
	var bj, n, bk, t, bl, L, bm, bn, N, am, bo, k, bp, bq, br, bs int32
	var bt, bu, bv, bw, h, bx, O, an, ao, ap, by, P, aq, bz, u, bA int32
	var ar, bB, bC, Q, bD, as, bE, at, bF, bG, l, bH, au, bI, bJ, bK int32
	var bL, R, bM, av, bN, aw, bO, bP, bQ int32
	var bR, bS int64
	_, _ = aM, aY
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + az
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if S == 12 {
		goto p
	}
	o = v
	U = S
q:
	switch U&255 - 8 {
	case 0:
		W = o
		goto e
	default:
	case 2:
		goto r
	}
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, o, a6, l1, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
t:
	h = 11295328
f:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	O = 0
	if base.B2i32(bx == O)|base.B2i32(h == O) == O {
		goto u
	}
v:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = l0 + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if bD == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bE - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn4546(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	au = bH - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bJ&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, l)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
d:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = l0 + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if bM == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bN - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn4546(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bQ + 56
c:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	m.StepsLeft = b - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bq, c, br+bs)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = bv
	goto f
h:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bb == 0 {
		n = g
		goto i
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bc == 10 {
		goto x
	}
	K = g
y:
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bj
	n = K
i:
	bR = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(n))) = bR
	t = n
z:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bl == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + bn
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if am&65280 == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bo + 1
	goto b
j:
	I = ak + e
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if a8 == 0 {
		k = e
		goto c
	}
	if H == 0 {
		g = I
		goto h
	}
	m.StepsLeft = b - 1
	a9 = Fn3390(m, H, I, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = a9
	goto f
e:
	c = l0 + ay
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = aC + aD
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if X != aE {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto A
	}
	if q < 0 {
		goto B
	}
	if q&4 == 0 {
		k = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if a4&33554431 != 0 {
		goto C
	}
	aj = 0
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = a5
	H = aj
	goto j
r:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if aB != 8 {
		goto s
	}
	W = V + 8
	goto e
p:
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	o = T
	U = aA
	goto q
A:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ak = q
	H = aF
	goto j
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aH) {
		goto E
	}
	d = e
	x = X
F:
	aK = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aK != 0 {
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aL&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aM = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)+204))
	if aV != 0 {
		k = d
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if aW&128 == 0 {
		k = d
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aY = Fn4439(m, aX, i, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + a2
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ai&65280 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a3 + 1
	goto b
E:
	m.StepsLeft = b - 1
	w = Fn4279(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if w == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aJ
	goto F
a:
	m.StepsLeft = b
	return 0
G:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(Y) {
		goto I
	}
	y = j
J:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(z+(ab|aR)<<2)))
	if ac == -1 {
		goto l
	}
	A = ac + z
	ad = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ad == i {
		C = A
		goto m
	}
	r = A
	s = ad
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if base.B2i32(s == 0)|base.B2i32(aS != ab) != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ae != aT {
		goto n
	}
	m.StepsLeft = b - 1
	aU = Fn6380(m, s+16, i+16, ae)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		C = r
		goto m
	}
n:
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if af == -1 {
		goto l
	}
	B = af + z
	ag = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ag != i {
		r = B
		s = ag
		goto K
	}
	C = B
m:
	D = C
L:
	if D != 0 {
		g = D
		goto h
	}
	goto H
I:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aO&64 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Y - 1
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Z = aP
N:
	m.StepsLeft = b - 1
	aa = Fn4433(m, Z)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	y = aa
	goto J
M:
	Z = j
	goto N
l:
	D = 0
	goto L
C:
	aj = G
	goto D
x:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if bd != 0 {
		goto O
	}
	al = J + 8
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if bi == 0 {
		n = al
		goto i
	}
	K = al
	goto y
O:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	bg = Fn3174(m, g, c, 2, int32(uint32(bf)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	t = bg
	goto z
u:
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if an&65280 == 0 {
		u = h
		goto o
	}
	if an&255 == 10 {
		goto P
	}
	P = h
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz + 1
	u = P
o:
	bS = *(*int64)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = l0 + bA
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(ar))) = bS
	goto v
P:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = ao + 8
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+17)))
	if by == 0 {
		u = ap
		goto o
	}
	P = ap
	goto Q
w:
	m.StepsLeft = b - 1
	Fn4546(m, l)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, ax, f, T, U, ay, az, c, e, V, aA, aB, q, aC, r, aD int32
	var aE, i, aF, w, aG, aH, d, x, aI, aJ, aK, aL, j, W, aM, aN int32
	var X, Y, aO, y, z, Z, aP, aa, A, ab, s, t, aQ, ac, aR, aS int32
	var ad, B, ae, C, D, af, aT, aU, aV, ag, ah, aW, aX, E, ai, aY int32
	var k, aZ, a0, a1, a2, F, a3, a4, G, aj, a5, H, a6, ak, a7, a8 int32
	var al, I, J, a9, ba, bb, g, bc, bd, K, be, bf, bg, bh, bi, am int32
	var bj, L, bk, h, bl, bm, u, N, bn, an, bo, o, bp, O, bq, br int32
	var P, ao, bs, l, bt, bu, bv, bw, ap, bx, by, bz, bA, bB, bC, Q int32
	var bD, aq, p, ar, as, at, bE, R, au, bF, v, bG, av, bH, n, bI int32
	var aw, bJ, bK, bL, bM int32
	var bN int64
	_, _ = aK, a0
	S = 0
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if ay == S {
		goto n
	}
	c = U
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aA + aB
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if V != aC {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto p
	}
	if r < 0 {
		goto q
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if a6&33554431 != 0 {
		goto r
	}
	ak = 0
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	al = a7
	I = ak
t:
	J = al + e
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if a9 == 0 {
		l = e
		goto c
	}
	if I == 0 {
		g = J
		goto e
	}
	m.StepsLeft = b - 1
	ba = Fn3390(m, I, J, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Q = ba
u:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	aq = 0
	if base.B2i32(bD == aq)|base.B2i32(Q == aq) != 0 {
		goto b
	}
	p = Q
v:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ar&65280 == 0 {
		v = p
		goto f
	}
	if ar&255 == 10 {
		goto w
	}
	R = p
x:
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bF + 1
	v = R
f:
	bN = *(*int64)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = l0 + bG
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(av))) = bN
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = bI - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bK&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, n)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
d:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bM + 56
n:
	m.StepsLeft = b - 1
	Fn3171(m, T, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		c = 11295328
		goto o
	}
a:
	m.StepsLeft = b
	return 0
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv == 10 {
		goto z
	}
	ap = c
A:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	m.StepsLeft = b - 1
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bu, ap, bx+by)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Q = bB
	goto u
e:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bc == 0 {
		h = g
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bd == 10 {
		goto B
	}
	L = g
C:
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bk
	h = L
g:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bl == 10 {
		goto D
	}
	u = c
E:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	an = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if an&65280 == 0 {
		o = h
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	o = h
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bp == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + br
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if ao&65280 == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bs + 1
	goto b
p:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	al = r
	I = aD
	goto t
F:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto b
	}
	p = 11295328
	goto v
q:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aF) {
		goto G
	}
	d = e
	x = V
H:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aI != 0 {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aJ&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aK = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto I
	}
J:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(af)+204))
	if aT != 0 {
		l = d
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aU&128 == 0 {
		l = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV == 10 {
		goto K
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aX == 0 {
		k = c
		goto j
	}
	E = c
L:
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
	k = E
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a0 = Fn4439(m, aZ, i, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + a4
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if aj&65280 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
	goto b
G:
	m.StepsLeft = b - 1
	w = Fn4279(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if w == 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aH
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(W) {
		goto M
	}
	y = j
N:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z+(Z|aP)<<2)))
	if aa == -1 {
		goto k
	}
	A = aa + z
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab == i {
		C = A
		goto l
	}
	s = A
	t = ab
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aQ != Z) != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ac != aR {
		goto m
	}
	m.StepsLeft = b - 1
	aS = Fn6380(m, t+16, i+16, ac)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		C = s
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ad == -1 {
		goto k
	}
	B = ad + z
	ae = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ae != i {
		s = B
		t = ae
		goto O
	}
	C = B
l:
	D = C
P:
	if D != 0 {
		g = D
		goto e
	}
	goto J
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aM&64 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W - 1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = aN
R:
	m.StepsLeft = b - 1
	Y = Fn4433(m, X)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	y = Y
	goto N
Q:
	X = j
	goto R
k:
	D = 0
	goto P
K:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ag + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aW != 0 {
		E = ah
		goto L
	}
	k = ah
	goto j
r:
	ak = H
	goto s
B:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	be = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if be != 0 {
		goto S
	}
	am = K + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if bj == 0 {
		h = am
		goto g
	}
	L = am
	goto C
S:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	bh = Fn3174(m, g, c, 8, int32(uint32(bg)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	o = bh
	goto h
D:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	u = bm + 8
	goto E
z:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = bw + 8
	goto A
w:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = as + 8
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if bE == 0 {
		v = at
		goto f
	}
	R = at
	goto x
y:
	m.StepsLeft = b - 1
	Fn4546(m, n)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, c, ar, p, as, P, at, Q, e, R, au, av, q, aw, r int32
	var ax, ay, j, az, v, aA, aB, d, w, aC, aD, aE, aF, k, S, aG int32
	var aH, T, U, aI, x, y, V, aJ, W, z, X, s, t, aK, Y, aL int32
	var aM, Z, A, aa, B, C, ab, aN, aO, aP, ac, aQ, aR, aS, aT, aU int32
	var D, aV, aW, E, ad, aX, F, aY, ae, aZ, a0, a1, af, G, H, a2 int32
	var a3, a4, g, a5, a6, I, a7, a8, a9, ba, bb, ag, bc, J, bd, h int32
	var K, be, ah, bf, o, bg, L, bh, bi, N, ai, bj, l, bk, bl, bm int32
	var bn, bo, bp, bq, br, i, bs, aj, ak, al, am, bt, O, an, bu, u int32
	var bv, ao, bw, n, bx, ap, by, bz, bA, bB int32
	var bC int64
	_, _ = aE, aS
	aq = m.G0
	f = aq - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch as - 8 {
	case 0:
		Q = p
		goto e
	default:
	case 2:
		goto p
	}
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, p, a0, l1, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
r:
	i = 11295328
f:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	aj = 0
	if base.B2i32(bs == aj)|base.B2i32(i == aj) != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ak&65280 == 0 {
		u = i
		goto g
	}
	if ak&255 == 10 {
		goto s
	}
	O = i
t:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	bu = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bu + 1
	u = O
g:
	bC = *(*int64)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = l0 + bv
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(ao))) = bC
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = bx - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bz&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, n)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
d:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bB + 56
c:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bl, c, bm+bn)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	i = bq
	goto f
h:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a5 == 0 {
		h = g
		goto i
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a6 == 10 {
		goto v
	}
	J = g
w:
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bd
	h = J
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if ah&65280 == 0 {
		o = h
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bf + 1
	o = h
j:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bg == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + bi
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if ai&65280 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bj + 1
	goto b
k:
	H = af + e
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a2 == 0 {
		l = e
		goto c
	}
	if G == 0 {
		g = H
		goto h
	}
	m.StepsLeft = b - 1
	a3 = Fn3390(m, G, H, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	i = a3
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = au + av
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if R != aw {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto x
	}
	if r < 0 {
		goto y
	}
	if r&4 == 0 {
		l = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if aY&33554431 != 0 {
		goto z
	}
	ae = 0
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	af = aZ
	G = ae
	goto k
p:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if at != 8 {
		goto q
	}
	Q = P + 8
	goto e
x:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = r
	G = ax
	goto k
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(az) {
		goto B
	}
	d = e
	w = R
C:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+204))
	if aC != 0 {
		goto l
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if aD&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aE = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto D
	}
E:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+204))
	if aN != 0 {
		l = d
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	if aO&128 == 0 {
		l = d
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aP != 0 {
		goto F
	}
G:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aS = Fn4439(m, aR, j, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aW
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if ad&65280 == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aX + 1
	goto b
B:
	m.StepsLeft = b - 1
	v = Fn4279(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if v == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = v
	w = aB
	goto C
a:
	m.StepsLeft = b
	return 0
D:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(S) {
		goto H
	}
	x = k
I:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y+(V|aJ)<<2)))
	if W == -1 {
		goto m
	}
	z = W + y
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X == j {
		B = z
		goto n
	}
	s = z
	t = X
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(aK != V) != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Y != aL {
		goto o
	}
	m.StepsLeft = b - 1
	aM = Fn6380(m, t+16, j+16, Y)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		B = s
		goto n
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Z == -1 {
		goto m
	}
	A = Z + y
	aa = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aa != j {
		s = A
		t = aa
		goto J
	}
	B = A
n:
	C = B
K:
	if C != 0 {
		g = C
		goto h
	}
	goto E
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aG&64 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S - 1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	T = aH
M:
	m.StepsLeft = b - 1
	U = Fn4433(m, T)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	x = U
	goto I
L:
	T = k
	goto M
m:
	C = 0
	goto K
F:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
	goto G
z:
	ae = F
	goto A
v:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if a7 != 0 {
		goto N
	}
	ag = I + 8
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if bc == 0 {
		h = ag
		goto i
	}
	J = ag
	goto w
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.StepsLeft = b - 1
	ba = Fn3174(m, g, c, 1, int32(uint32(a9)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	o = ba
	goto j
s:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	am = al + 8
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if bt == 0 {
		u = am
		goto g
	}
	O = am
	goto t
u:
	m.StepsLeft = b - 1
	Fn4546(m, n)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, az, f, aA, q, T, U, aB, aC, c, aD, V, aE, W, e, X int32
	var aF, aG, r, aH, s, aI, aJ, j, aK, x, aL, aM, d, y, aN, aO int32
	var aP, aQ, k, Y, aR, aS, Z, aa, aT, z, A, ab, aU, ac, B, ad int32
	var t, u, aV, ae, aW, aX, af, C, ag, D, E, ah, aY, aZ, a0, ai int32
	var aj, a1, a2, F, ak, a3, l, a4, a5, a6, a7, G, a8, a9, H, al int32
	var ba, I, bb, am, bc, bd, be, an, J, K, bf, bg, bh, g, bi, bj int32
	var L, bk, bl, bm, bn, bo, ao, bp, N, bq, h, br, bs, v, O, bt int32
	var ap, bu, p, bv, P, bw, bx, Q, aq, by, n, bz, bA, bB, bC, ar int32
	var bD, bE, bF, bG, bH, bI, i, bJ, as, at, au, av, bK, R, aw, bL int32
	var w, bM, ax, bN, o, bO, ay, bP, bQ, bR, bS int32
	var bT int64
	_, _ = aP, a5
	S = 0
	az = m.G0
	f = az - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aA
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aB == S {
		goto q
	}
	c = U
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch aD - 8 {
	case 0:
		W = q
		goto e
	default:
	case 2:
		goto s
	}
t:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3389(m, q, bd, l1, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
u:
	i = 11295328
f:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	as = 0
	if base.B2i32(bJ == as)|base.B2i32(i == as) != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at&65280 == 0 {
		w = i
		goto g
	}
	if at&255 == 10 {
		goto v
	}
	R = i
w:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bL + 1
	w = R
g:
	bT = *(*int64)(unsafe.Add(a, uint32(w)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = l0 + bM
	bN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(ax))) = bT
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = bO - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay == 0 {
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bQ&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4530(m, o)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
d:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bS + 56
q:
	m.StepsLeft = b - 1
	Fn3171(m, T, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		c = 11295328
		goto r
	}
a:
	m.StepsLeft = b
	return 0
c:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bB == 10 {
		goto y
	}
	ar = c
z:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, bA, ar, bD+bE)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	i = bH
	goto f
h:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bi == 0 {
		h = g
		goto i
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bj == 10 {
		goto A
	}
	N = g
B:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bq
	h = N
i:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if br == 10 {
		goto C
	}
	v = c
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if ap&65280 == 0 {
		p = h
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bu + 1
	p = h
j:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bv == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + bx
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if aq&65280 == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = by + 1
	goto b
k:
	K = an + e
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bf == 0 {
		n = e
		goto c
	}
	if J == 0 {
		g = K
		goto h
	}
	m.StepsLeft = b - 1
	bg = Fn3390(m, J, K, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	i = bg
	goto f
e:
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aF + aG
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if X != aH {
		n = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 16 <= s {
		goto E
	}
	if s < 0 {
		goto F
	}
	if s&4 == 0 {
		n = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if bb&33554431 != 0 {
		goto G
	}
	am = 0
H:
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	an = bc
	J = am
	goto k
s:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if aE != 8 {
		goto t
	}
	W = V + 8
	goto e
E:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = s
	J = aI
	goto k
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(aK) {
		goto I
	}
	d = e
	y = X
J:
	aN = *(*int32)(unsafe.Add(a, uint32(y)+204))
	if aN != 0 {
		goto l
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if aO&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aP = Fn4284(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto K
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+204))
	if aY != 0 {
		n = d
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if aZ&128 == 0 {
		n = d
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a0 == 10 {
		goto M
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a2 == 0 {
		l = c
		goto m
	}
	F = c
N:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
	l = F
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a5 = Fn4439(m, a4, j, l)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + a9
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if al&65280 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	goto b
I:
	m.StepsLeft = b - 1
	x = Fn4279(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if x == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	d = x
	y = aM
	goto J
K:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(Y) {
		goto O
	}
	z = k
P:
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(A+(ab|aU)<<2)))
	if ac == -1 {
		goto n
	}
	B = ac + A
	ad = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ad == j {
		D = B
		goto o
	}
	t = B
	u = ad
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if base.B2i32(u == 0)|base.B2i32(aV != ab) != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ae != aW {
		goto p
	}
	m.StepsLeft = b - 1
	aX = Fn6380(m, u+16, j+16, ae)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		D = t
		goto o
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if af == -1 {
		goto n
	}
	C = af + A
	ag = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ag != j {
		t = C
		u = ag
		goto Q
	}
	D = C
o:
	E = D
R:
	if E != 0 {
		g = E
		goto h
	}
	goto L
O:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aR&64 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y - 1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Z = aS
T:
	m.StepsLeft = b - 1
	aa = Fn4433(m, Z)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	z = aa
	goto P
S:
	Z = k
	goto T
n:
	E = 0
	goto R
M:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = ai + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if a1 != 0 {
		F = aj
		goto N
	}
	l = aj
	goto m
G:
	am = I
	goto H
A:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if bk != 0 {
		goto U
	}
	ao = L + 8
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if bp == 0 {
		h = ao
		goto i
	}
	N = ao
	goto B
U:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	m.StepsLeft = b - 1
	bn = Fn3174(m, g, c, 8, int32(uint32(bm)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = bn
	goto j
C:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bs + 8
	goto D
y:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bC + 8
	goto z
v:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = au + 8
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(au)+17)))
	if bK == 0 {
		w = av
		goto g
	}
	R = av
	goto w
x:
	m.StepsLeft = b - 1
	Fn4546(m, o)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, k, af, l, ag, ah, f, e, p, ai, v, aj, ak, w, al, am int32
	var x, q, an, y, ao, z, A, ap, B, aq, C, h, ar, as, D, at int32
	var E, F, au, G, H, i, av, I, r, aw, J, ax, K, ay, az, L int32
	var aA, n, aB, aC, aD, aE, c, N, aF, aG, aH, o, aI, aJ, d, O int32
	var aK, P, aL, Q, aM, aN, R, S, aO, T, aP, U, aQ, aR, V, W int32
	var j, aS, X, s, aT, Y, aU, aV, aW, Z, aX, aY, aa, aZ, a0, a1 int32
	var ab, t, a2, a3, u, a4, ac, a5, ad, a6, a7, a8, a9, g int32
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ag != 6 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ah != 6 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = A & ap & 512
	if A&64 != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != 1 {
		goto e
	}
	C = p + q
	m.StepsLeft = b - 1
	h = Fn4877(m, e, 1, C, 24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = as & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = at + 1
	if E != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D | B
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + au
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	g = l1
b:
	m.StepsLeft = b
	return g + 28
f:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aA == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	aD = Fn4570(m, l)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N != 6 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aI&64 != 0 {
		d = o
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	d = o
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S == 0 {
		goto s
	}
	W = S + O
	m.StepsLeft = b - 1
	j = Fn4873(m, W&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	X = j + 16
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		goto t
	}
u:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aT + 1
	if Y != 0 {
		goto v
	}
w:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + aW
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aU&aV&512 | 22
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aX&64 != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aY - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&64 != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto c
	}
	t = d
j:
	m.StepsLeft = b - 1
	Fn4827(m, t)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a4 == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4546(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a8
	goto b
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aj&64 != 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
	w = 262
y:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		g = l1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	x = am - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		g = l1
		goto b
	}
	goto f
x:
	w = 6
	goto y
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + an
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao&64 != 0 {
		goto z
	}
	z = 262
A:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	g = l1
	goto b
z:
	z = 6
	goto A
e:
	H = p + q
	m.StepsLeft = b - 1
	i = Fn4873(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	I = i + 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r != 0 {
		goto B
	}
C:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = aw + 1
	if J != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B | 22
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + ax
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 262
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ay&64 != 0 {
		g = l1
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	L = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L == 0 {
		goto f
	}
	g = l1
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	F = 16
	base.MemoryCopy(m, p+h+F, f+F, E)
	goto o
B:
	base.MemoryCopy(m, I, e+16, r)
	goto C
D:
	base.MemoryCopy(m, I+r, f+16, J)
	goto E
p:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aB&64 != 0 {
		c = n
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aC + 1
	c = n
	goto g
q:
	if N == 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	aG = Fn4570(m, k)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
	goto h
F:
	m.StepsLeft = b - 1
	Fn3164(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto G
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + aK
	*(*int32)(unsafe.Add(a, uint32(P))) = d
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aL&64 != 0 {
		goto H
	}
	Q = 262
I:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = Q
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		t = c
		goto j
	}
	goto c
H:
	Q = 6
	goto I
s:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aO
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP&64 != 0 {
		goto J
	}
	U = 262
K:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = U
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	V = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		t = d
		goto j
	}
	goto c
J:
	U = 6
	goto K
t:
	base.MemoryCopy(m, X, c+16, s)
	goto u
v:
	base.MemoryCopy(m, X+s, d+16, Y)
	goto w
}
func Fn3566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, l, e, aP, c, B, aQ, f, C, aR, aS, n, aT, aU, D, aV int32
	var X, aW, aX, aY, aZ, a0, a1, Y, Z, a2, aa, a3, a4, a5, a6, E int32
	var a7, a8, F, a9, ba, G, ab, o, ac, H, bb, d, I, ad, ae, af int32
	var J, ag, bc, j, bd, be, bf, bg, bh, bi, q, bj, bk, ah, bl, ai int32
	var aj, bm, ak, bn, g, bo, r, bp, al, am, K, L, an, ao, bq, br int32
	var ap, s, aq, t, ar, u, bs, bt, as, bu, at, au, bv, av, bw, h int32
	var bx, v, by, aw, ax, N, O, ay, az, bz, bA, aA, w, aB, x, aC int32
	var P, p, bB, bC, bD, bE, k, Q, bF, bG, R, bH, bI, bJ, S, i int32
	var bK, y, bL, aD, aE, T, U, aF, aG, bM, bN, aH, z, aI, A, aJ int32
	var bO, V, bP, aK, aL, bQ, W, bR, bS, bT, bU, bV, bW, bX, bY, aM int32
	var bZ, aN int32
	var b0, b1 int64
	aO = m.G0
	l = aO - 16
	m.G0 = l
	e = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = l0 + aP
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(B) <= uint32(aQ) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C&255 == 11 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if C&65280 == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
a:
	aM = e + 28
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if bZ == 64 {
		e = aM
		goto t
	}
	aN = aM
v:
	m.G0 = l + 16
	m.StepsLeft = b
	return aN
l:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = bY
	goto v
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if a9&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	ba = *(*int32)(unsafe.Add(a, uint32(F)+28))
	G = ba + B*20
	ab = G - 12
	o = *(*int32)(unsafe.Add(a, uint32(ab)))
	if o&33554431 == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac == 10 {
		goto w
	}
	d = c
	I = 0
	ad = ac
x:
	ae = ad & 255
	if int32(uint32(o)>>(uint(ae)%32))&1 != 0 {
		goto a
	}
	if base.B2i32(o&29360128 == 0)|base.B2i32(ae != 8) != 0 {
		goto d
	}
	af = G - 16
	if o&4194304 != 0 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(af)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bs&32 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	av = Fn3118(m, u, 388)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if av == 0 {
		goto d
	}
	h = av
m:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if v == h {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if by&1 != 0 {
		goto A
	}
	aA = v
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = base.B2i32(w == h)
	if w == h {
		x = aB
		goto f
	}
	if w != 0 {
		aA = w
		goto B
	}
	x = aB
f:
	aC = x
C:
	if aC != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(ab)))
	if P&4096 != 0 {
		goto D
	}
E:
	if P&32768 == 0 {
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bD != 8 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, _consts[62]))
	k = bE
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bF == 8 {
		goto G
	}
	if Q != 0 {
		S = Q
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if R != 0 {
		goto H
	}
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bJ
	goto F
u:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = aR + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aT != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if X&65280 != 0 {
		goto K
	}
L:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	m.StepsLeft = b - 1
	a0 = Fn3102(m, c, aZ, l+15)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a0 != 0 {
		goto M
	}
	if Y != 0 {
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if a5&1 != 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(n))) = b1
	goto c
J:
	b0 = *(*int64)(unsafe.Add(a, uint32(n)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(c))) = b0
	goto c
K:
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aW + 1
	goto L
b:
	m.StepsLeft = b
	return 0
M:
	if Y == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto l
w:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	d = H + 8
	I = H
	ad = bb
	goto x
h:
	m.StepsLeft = b - 1
	Fn3128(m, F, G-20, B, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto l
N:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	m.StepsLeft = b - 1
	bV = Fn3142(m, J, bU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if bV != 0 {
		goto a
	}
	goto h
y:
	J = *(*int32)(unsafe.Add(a, uint32(af)))
	if o&524288 != 0 {
		goto N
	}
	ag = J + 4
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	j = ag
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag+bc<<3) <= uint32(j) {
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if bd&8 != 0 {
		goto P
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bj&32 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ak = Fn3118(m, q, 388)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if ak == 0 {
		goto i
	}
	g = ak
p:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if r == g {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bp&1 != 0 {
		goto R
	}
	ap = r
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(s == g)
	if s == g {
		t = aq
		goto j
	}
	if s != 0 {
		ap = s
		goto S
	}
	t = aq
j:
	ar = t
T:
	if ar != 0 {
		goto a
	}
i:
	j = j + 8
	goto O
P:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	m.StepsLeft = b - 1
	bh = Fn3142(m, be, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		goto a
	}
	goto i
Q:
	bk = *(*int32)(unsafe.Add(a, _consts[75]))
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(int32(uint32(ah-1)>>2)) < uint32(bk) {
		goto U
	}
V:
	m.StepsLeft = b - 1
	aj = Fn3111(m, q, 0, 128)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if aj != 0 {
		g = aj
		goto p
	}
	goto i
U:
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(bl+ah)))
	if ai != 0 {
		g = ai
		goto p
	}
	goto V
R:
	al = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if al == 0 {
		goto W
	}
	am = al + 1
	K = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = am - 1
	an = 0
	ao = base.B2i32(L != an)
	if L == an {
		t = ao
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)+288))
	br = *(*int32)(unsafe.Add(a, uint32(bq+K)))
	if br != g {
		am = L
		K = K + 4
		goto X
	}
	t = ao
	goto j
W:
	ar = 0
	goto T
z:
	bt = *(*int32)(unsafe.Add(a, _consts[75]))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(int32(uint32(as-1)>>2)) < uint32(bt) {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	au = Fn3111(m, u, 0, 128)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if au != 0 {
		h = au
		goto m
	}
	goto d
Y:
	bu = *(*int32)(unsafe.Add(a, _consts[2]))
	at = *(*int32)(unsafe.Add(a, uint32(bu+as)))
	if at != 0 {
		h = at
		goto m
	}
	goto Z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if aw == 0 {
		goto aa
	}
	ax = aw + 1
	N = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ax - 1
	ay = 0
	az = base.B2i32(O != ay)
	if O == ay {
		x = az
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)+288))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+N)))
	if bA != h {
		ax = O
		N = N + 4
		goto ab
	}
	x = az
	goto f
aa:
	aC = 0
	goto C
D:
	p = 0
	m.StepsLeft = b - 1
	bB = Fn753(m, d, p, p, p, p, p)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB != 0 {
		goto a
	}
	goto E
e:
	if I != 0 {
		goto ac
	}
q:
	V = 0
	bP = *(*int32)(unsafe.Add(a, _consts[62]))
	aK = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	if aK == V {
		W = V
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if aL == 0 {
		W = V
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	W = int32(uint32(bQ) >> 31)
r:
	m.StepsLeft = b - 1
	bR = Fn3130(m, P, d, W, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR != 0 {
		goto a
	}
	goto h
s:
	if i == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	if y == i {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bL&1 != 0 {
		goto ad
	}
	aH = y
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = base.B2i32(z == i)
	if z == i {
		A = aI
		goto k
	}
	if z != 0 {
		aH = z
		goto ae
	}
	A = aI
k:
	aJ = A
af:
	if aJ != 0 {
		goto a
	}
	goto e
n:
	i = 0
	goto s
ag:
	i = S
	goto s
g:
	goto ag
G:
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = bG
	goto g
H:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bH != 1 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bI != 0 {
		S = 0
		goto g
	}
	goto I
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if aD == 0 {
		goto ah
	}
	aE = aD + 1
	T = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = aE - 1
	aF = 0
	aG = base.B2i32(U != aF)
	if U == aF {
		A = aG
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)+288))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+T)))
	if bN != i {
		aE = U
		T = T + 4
		goto ai
	}
	A = aG
	goto k
ah:
	aJ = 0
	goto af
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if bO != 0 {
		goto h
	}
	goto q
	goto q
}
func Fn3620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, H, I, J, K, L, N, O, P, Q, R, S, h, T int32
	var U, V, W, i, j, X, Y, k, q, Z, aa, ab, ac, ad, ae, r int32
	var af, ag, ah, s, ai, t, aj, ak, al, u, l, am, n, an, ao, d int32
	var v, ap, aq, ar, as, w, at, au, av, x, aw, g, ax, y, f, ay int32
	var az, z, A, aA, aB, aC, aD, aE, e, o, aF, aG, aH, B, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, p, aY int32
	var C, D, aZ, a0, a1, E int32
	_, _, _, _, _ = aE, aJ, aL, aP, aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3621(m, F, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[47]))
	if I != 0 {
		goto j
	}
	switch c + 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if S != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if T != 62 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if U != 1 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[76]))
	if V != 1718 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + Y
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if q&65280 == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
f:
	m.StepsLeft = b - 1
	Fn157(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l1 + 28
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return E
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = a1
	goto g
j:
	if uint32(c-1) <= 4294967293 {
		goto m
	}
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L&6 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
	goto d
m:
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 2
	goto b
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 3
	goto b
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad != 0 {
		goto o
	}
	r = 0
p:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s = ah + 3
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = ai & 776
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 1 {
		goto q
	}
	u = s
r:
	l = u << 4
	am = *(*int32)(unsafe.Add(a, _consts[69]))
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(am-n) < uint32(l) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = n + l
	d = n
	v = t | 1114112
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if ap&16 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ar = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = ar
v:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	at = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if au != 0 {
		goto w
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x != 0 {
		f = x
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn4873(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if y == 0 {
		f = g
		goto h
	}
	base.MemoryFill(m, g, int32(0), y)
	f = g
h:
	if f&1 != 0 {
		goto y
	}
	z = f
z:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = z
	*(*int32)(unsafe.Add(a, _consts[62])) = d
	A = *(*int32)(unsafe.Add(a, _consts[76]))
	if A == 1718 {
		goto A
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aB | 131072
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aD&4 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = d
e:
	m.StepsLeft = b - 1
	Fn157(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[47]))
	if aX == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if aY != 149 {
		goto C
	}
	D = p
D:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ&6 == 0 {
		E = D
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a0)+8)) = 0
	goto d
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + ae
	goto p
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = al + s
	goto r
s:
	m.StepsLeft = b - 1
	an = Fn3126(m, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = an
	v = t | 1376256
	goto t
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = aq
	goto v
w:
	m.StepsLeft = b - 1
	Fn3123(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+f)))
	z = az
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b
	return aA | 1
B:
	aE = 11295640
	e = *(*int32)(unsafe.Add(a, _consts[68]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, _consts[67])) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, _consts[69])) = aG
	*(*int32)(unsafe.Add(a, _consts[68])) = o
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = aH - e
	if B == 16384 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, _consts[70]))
	if 31 < uint32(aN) {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, _consts[71]))
	if B == aO {
		aP = 11296748
		aQ = *(*int32)(unsafe.Add(a, _consts[72]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
		*(*int32)(unsafe.Add(a, _consts[72])) = e
		aR = 11296752
		aS = *(*int32)(unsafe.Add(a, _consts[70]))
		*(*int32)(unsafe.Add(a, _consts[70])) = aS + 1
		goto e
	}
i:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto e
E:
	aI = *(*int32)(unsafe.Add(a, _consts[73]))
	if 31 < uint32(aI) {
		goto i
	}
	aJ = 11296756
	aK = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	*(*int32)(unsafe.Add(a, _consts[74])) = e
	aL = 11296760
	aM = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = aM + 1
	goto e
C:
	*(*int32)(unsafe.Add(a, _consts[77])) = p
	C = 11296016
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = C
	goto D
}
func Fn3625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, I, J, s, K, c, L, N, O, P, Q, R, S, T, U int32
	var V, W, h, X, Y, Z, aa, i, j, ab, ac, k, t, ad, ae, af int32
	var ag, ah, ai, u, aj, ak, al, v, am, w, an, ao, ap, x, l, aq int32
	var n, ar, as, d, y, at, au, av, aw, z, ax, ay, az, A, aA, g int32
	var aB, B, f, aC, aD, C, D, aE, aF, aG, aH, aI, e, o, aJ, aK int32
	var aL, E, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, p, a2, F, G, a3, a4, a5, a6, H int32
	_, _, _, _, _ = aI, aN, aP, aT, aV
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + q
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if I != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3171(m, q, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = 11295328
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn3621(m, s, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[47]))
	if N != 0 {
		goto l
	}
	switch c + 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if W != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if X != 62 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if Y != 1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[76]))
	if Z != 1718 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + ac
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if t&65280 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
f:
	m.StepsLeft = b - 1
	Fn157(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a5 + 28
j:
	s = r
	goto k
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return H
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = a6
	goto g
l:
	if uint32(c-1) <= 4294967293 {
		goto o
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
	goto d
o:
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 2
	goto b
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	goto b
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah != 0 {
		goto q
	}
	u = 0
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = al + 3
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = am & 776
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao != 1 {
		goto s
	}
	x = v
t:
	l = x << 4
	aq = *(*int32)(unsafe.Add(a, _consts[69]))
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(aq-n) < uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = n + l
	d = n
	y = w | 1114112
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if at&16 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	av = Fn3122(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	z = av
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ay != 0 {
		goto y
	}
z:
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if A != 0 {
		f = A
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	g = Fn4873(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if B == 0 {
		f = g
		goto h
	}
	base.MemoryFill(m, g, int32(0), B)
	f = g
h:
	if f&1 != 0 {
		goto A
	}
	C = f
B:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = C
	*(*int32)(unsafe.Add(a, _consts[62])) = d
	D = *(*int32)(unsafe.Add(a, _consts[76]))
	if D == 1718 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF | 131072
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aH&4 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = d
e:
	m.StepsLeft = b - 1
	Fn157(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn152(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4871(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a1 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if a2 != 149 {
		goto E
	}
	G = p
F:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3&6 == 0 {
		H = G
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = 0
	goto d
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ai
	goto r
s:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	x = ap + v
	goto t
u:
	m.StepsLeft = b - 1
	ar = Fn3126(m, l)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = ar
	y = w | 1376256
	goto v
w:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = au
	goto x
y:
	m.StepsLeft = b - 1
	Fn3123(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto z
A:
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+f)))
	C = aD
	goto B
C:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b
	return aE | 1
D:
	aI = 11295640
	e = *(*int32)(unsafe.Add(a, _consts[68]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, _consts[67])) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, _consts[69])) = aK
	*(*int32)(unsafe.Add(a, _consts[68])) = o
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = aL - e
	if E == 16384 {
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, _consts[70]))
	if 31 < uint32(aR) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[71]))
	if E == aS {
		aT = 11296748
		aU = *(*int32)(unsafe.Add(a, _consts[72]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
		*(*int32)(unsafe.Add(a, _consts[72])) = e
		aV = 11296752
		aW = *(*int32)(unsafe.Add(a, _consts[70]))
		*(*int32)(unsafe.Add(a, _consts[70])) = aW + 1
		goto e
	}
i:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
G:
	aM = *(*int32)(unsafe.Add(a, _consts[73]))
	if 31 < uint32(aM) {
		goto i
	}
	aN = 11296756
	aO = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int32)(unsafe.Add(a, _consts[74])) = e
	aP = 11296760
	aQ = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[73])) = aQ + 1
	goto e
E:
	*(*int32)(unsafe.Add(a, _consts[77])) = p
	F = 11296016
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	G = F
	goto F
}
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, d, y, c, f, Z, aa, q, ab, ac, z, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, A, am, an, ao, ap, aq, r, ar, B, as int32
	var at, s, au, av, aw, ax, C, ay, az, aA, aB, aC, aD, k, g, D int32
	var E, F, aE, G, aF, H, aG, aH, h, aI, aJ, aK, I, aL, aM, i int32
	var aN, J, K, L, aO, t, N, aP, o, aQ, aR, l, O, aS, aT, u int32
	var v, aU, P, aV, aW, Q, aX, aY, n, aZ, a0, R, S, a1, T, w int32
	var a2, a3, a4, a5, U, p, a6, a7 int32
	var j, V, x, W float64
	var a8, a9 int64
	X = m.G0
	e = X - 48
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = l3 + Y
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch y - 6 {
	case 0:
		goto o
	case 1:
		n = l0
		goto h
	case 2:
		goto p
	default:
	}
	if y != 0 {
		n = l0
		goto h
	}
	m.StepsLeft = b - 1
	Fn3165(m, l3)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	n = 11295328
h:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aZ == 0 {
		goto q
	}
r:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if R == 10 {
		goto s
	}
	T = n
	w = R
t:
	switch w {
	case 0:
		U = 8463158
		goto i
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	a5 = Fn656(m, w)
	a = m.M
	b = m.StepsLeft
	p = a5
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8430584, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn3163(m, f, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aJ != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3164(m, l3)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = 11295328
z:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	m.StepsLeft = b - 1
	i = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, I, 0, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if i != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
c:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = aW - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, h)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch Z {
	case 0:
		goto C
	case 1, 2, 3, 5:
		goto D
	case 4:
		goto E
	case 6:
		goto F
	default:
		goto x
	case 10:
		goto G
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
k:
	m.StepsLeft = b - 1
	Fn3163(m, f, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto j
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = 0
	if g < E {
		goto H
	}
	F = g + 1
I:
	if uint32(D) < uint32(F) {
		goto J
	}
	if g < 0 {
		goto K
	}
	G = g
L:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+G+16))))
	H = aF<<2 + 11293552
M:
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = k
	g = k
	goto l
E:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	k = aD
	goto d
N:
	m.StepsLeft = b - 1
	aB = Fn4559(m, f, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = aB
	goto d
G:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aA + 8
	goto B
f:
	if s&64 == 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8507241, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ax - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
D:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = at
	goto f
C:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&64 == 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	Fn3164(m, l3)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&64 != 0 {
		s = r
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ar - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		s = r
		goto f
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto b
F:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+43)) = uint8(aa)
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < ab {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	z = 0
	m.StepsLeft = b - 1
	ad = Fn4553(m, q+16, ac, e+44, z, 1, z, e+43)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 4 {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if af != 1 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 == 0 {
		goto S
	}
T:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ai
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8575782, e+32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	A = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4827(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
g:
	an = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g = an
	goto l
S:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	goto T
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
	goto R
O:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	goto P
m:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if az != 5 {
		goto N
	}
	j = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		k = 0
		goto d
	}
	if base.F64_lt(j, float64(-2.147483648e+09))|base.F64_gt(j, float64(2.147483647e+09)) == 0 {
		k = base.I32_trunc_sat_f64_s(j)
		goto d
	}
	V = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), V)), j)
	if base.F64_lt(x, float64(0)) != 0 {
		goto U
	}
	W = x
V:
	k = base.I32_trunc_sat_f64_u(W)
	goto d
U:
	W = base.F64_add(base.F64_ceil(x), V)
	goto V
H:
	F = E - g
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8516489, e+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = 11293488
	goto M
K:
	G = g + D
	goto L
y:
	I = l1
	goto z
A:
	if i != d {
		goto W
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aR != 10 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if O == 1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O - 1
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if P&65280 == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
	goto c
W:
	J = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if J&65280 == 0 {
		o = i
		goto n
	}
	if J&255 == 10 {
		goto Y
	}
	t = i
Z:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aP + 1
	o = t
n:
	a8 = *(*int64)(unsafe.Add(a, uint32(o)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(d))) = a8
	goto c
Y:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = K + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if aO == 0 {
		o = L
		goto n
	}
	t = L
	goto Z
X:
	a9 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(d))) = a9
	m.StepsLeft = b - 1
	Fn4869(m, l)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	Fn3164(m, l3)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto r
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	T = S + 8
	w = a1
	goto t
i:
	p = U
	goto e
v:
	U = 8477279
	goto i
u:
	p = 8481381
	goto e
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	p = a4 + 16
	goto e
}
func Fn3676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, l, P, Q, R, S, T, U, V, aJ, aK, aL, aM, W, e, aN int32
	var aO, aP, j, aQ, g, X, aR, h, aS, Y, aT, Z, aU, aV, aa, v int32
	var aW, w, aX, aY, d, ab, ac, aZ, x, a0, a1, ad, ae, af, y, ag int32
	var ah, a2, n, a3, f, ai, a4, a5, o, p, a6, a7, z, a8, aj, A int32
	var B, C, ak, al, am, D, an, E, a9, F, G, ao, ba, ap, H, aq int32
	var q, r, bb, ar, bc, bd, as, I, at, J, s, be, bf, au, av, bg int32
	var i, aw, ax, ay, bh, K, az, bi, t, bj, aA, bk, bl, bm, bn, bo int32
	var bp, c, bq, br, aB, aC, aD, bs, L, aE, bt, u, bu, aF, bv, bw int32
	var k, aG, bx, by, N, O, bz, aH, bA, bB int32
	var bC, bD, bE int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aI
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch P - 8 {
	case 0:
		W = l
		goto f
	default:
		U = l
		V = P
	case 2:
		goto n
	}
o:
	if V == 0 {
		goto p
	}
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn654(m, U, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 1
a:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bB + 28
f:
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = aO + aP&-2
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN != aQ {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 16 <= g {
		au = g
		goto g
	}
	if 0 < g {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	if g != -1 {
		goto s
	}
	F = n
t:
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(G+(ao|ba)<<2)))
	if ap == -1 {
		goto h
	}
	H = ap + G
	aq = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aq == f {
		J = H
		goto i
	}
	q = H
	r = aq
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(bb != ao) != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ar != bc {
		goto j
	}
	m.StepsLeft = b - 1
	bd = Fn6380(m, r+16, f+16, ar)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		J = q
		goto i
	}
j:
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if as == -1 {
		goto h
	}
	I = as + G
	at = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if at != f {
		q = I
		r = at
		goto u
	}
	J = I
i:
	s = J
v:
	if s == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bf - s - 2
	i = s
e:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aw&65280 == 0 {
		t = i
		goto k
	}
	if aw&255 == 10 {
		goto w
	}
	K = i
x:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bi + 1
	t = K
k:
	bC = *(*int64)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = l0 + bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(aA))) = bC
	m.StepsLeft = b
	return l1 + 28
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = 8
	S = Q + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if T == R {
		W = S
		goto f
	}
	U = S
	V = T
	goto o
p:
	m.StepsLeft = b - 1
	Fn3165(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		goto q
	}
c:
	m.StepsLeft = b
	return 0
b:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	m.StepsLeft = b - 1
	c = m.T0[bp].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, bm, 0, j, l0+bn)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+br {
		goto y
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bw != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if aG == 1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG - 1
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if aH&65280 == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bA + 1
	goto a
g:
	av = au + e
	bg = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bg == 0 {
		goto b
	}
	i = av
	goto e
r:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g&2 != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(X)))
		au = a2
		goto g
	}
	if g&8 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(X)+36))
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + Y
	aT = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Z = aT + 3
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aU != Y {
		goto A
	}
	aa = Z
B:
	v = aa << 4
	aW = *(*int32)(unsafe.Add(a, _consts[69]))
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(aW-w) < uint32(v) {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = w + v
	d = w
	ab = 2097928
D:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + aZ
	x = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if x&1 != 0 {
		goto E
	}
	ad = x
F:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ad
	*(*int32)(unsafe.Add(a, _consts[62])) = d
	ae = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if ae != 0 {
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	m.StepsLeft = b
	return ah | 1
A:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+60))
	aa = aV + Z
	goto B
C:
	m.StepsLeft = b - 1
	aX = Fn3126(m, v)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	d = aX
	ab = 2360072
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+x)))
	ad = a1
	goto F
G:
	af = ae
	y = d + 56
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	ag = af - 1
	if ag != 0 {
		af = ag
		y = y + 16
		goto I
	}
	goto H
s:
	ai = -2 - g
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(a4*24) <= uint32(ai) {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = a5 + ai
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == f {
		i = o
		goto e
	}
	if p == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a6 != a7 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != a8 {
		goto d
	}
	aj = 16
	A = 0
	if z == A {
		E = A
		goto l
	}
	B = p + aj
	C = f + aj
	ak = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if al == am {
		goto K
	}
	E = al - am
l:
	if E == 0 {
		i = o
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	F = a9
	goto t
K:
	D = 1
	an = ak - D
	if an != 0 {
		B = B + D
		C = C + D
		ak = an
		goto J
	}
	E = A
	goto l
h:
	s = 0
	goto v
w:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = ax + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+17)))
	if bh == 0 {
		t = ay
		goto k
	}
	K = ay
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aB&65280 == 0 {
		u = c
		goto m
	}
	if aB&255 == 10 {
		goto L
	}
	L = c
M:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	bt = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bt + 1
	u = L
m:
	bD = *(*int64)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = l0 + bu
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(aF))) = bD
	goto a
L:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = aC + 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+17)))
	if bs == 0 {
		u = aD
		goto m
	}
	L = aD
	goto M
z:
	bE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	m.StepsLeft = b - 1
	Fn4869(m, k)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, ab, c, Q, k, A, B, ac, ad, ae, af, ag, h, C, ah int32
	var ai, aj, ak, f, al, am, an, ao, R, D, ap, aq, d, ar, as, at int32
	var au, E, F, av, G, aw, ax, v, H, ay, az, aA, w, aB, aC, aD int32
	var r, aE, S, aF, l, aG, aH, aI, aJ, aK, T, aL, aM, aN, aO, i int32
	var s, aP, aQ, aR, aS, aT, n, j, U, aU, aV, o, aW, aX, g, I int32
	var J, aY, x, V, t, aZ, K, L, W, X, p, y, a0, a1, Y, q int32
	var a2, a3, a4, a5, a6, u, a7, a8, a9, N, z, ba, bb, bc, Z, bd int32
	var be, bf, O, P int32
	var bg int64
	_ = ai
	aa = m.G0
	e = aa - 48
	m.G0 = e
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + ab
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch Q - 7 {
	case 0:
		i = l0
		goto i
	default:
		h = l0
		C = Q
	case 3:
		goto s
	}
t:
	switch C - 6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if uint32(C) <= 2 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3361(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 == 0 {
		goto x
	}
	o = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch aW - 4 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 6:
		goto B
	}
	m.StepsLeft = b - 1
	a4 = Fn3167(m, j, o, e+32, l4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 - 4 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aP) < 2 {
		n = i
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn4433(m, s)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aS&64 != 0 {
		n = i
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aT - 1
	n = i
	goto c
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = k + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B == 7 {
		i = A
		goto i
	}
	if 2 < uint32(B) {
		h = A
		C = B
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ac == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	ad = Fn3168(m, k)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
F:
	m.StepsLeft = b - 1
	af = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
		n = A
		goto c
	}
a:
	m.StepsLeft = b
	return
v:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	if l1 == 0 {
		goto j
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 11295328
k:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	m.StepsLeft = b - 1
	d = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, D, 1, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if d == 11295328 {
		goto G
	}
	if d == 0 {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E != 10 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if aB != 1 {
		r = d
		goto f
	}
	bg = *(*int64)(unsafe.Add(a, uint32(w)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(d))) = bg
	m.StepsLeft = b - 1
	Fn4869(m, w)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = d
f:
	if r == c {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = r
g:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	S = aE - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, f)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
u:
	if l1 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	ai = Fn4252(m, l1, 1, l4)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3147(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
I:
	m.StepsLeft = b - 1
	Fn3370(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto J
j:
	if l2 != 1 {
		D = l1
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ao == 1 {
		goto K
	}
	R = 0
L:
	D = l1 + R
	goto k
K:
	R = 16
	goto L
G:
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8411189, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
H:
	if E == 0 {
		goto l
	}
	if d == c {
		v = d
		H = E
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if G&65280 == 0 {
		v = c
		H = G
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	v = c
	H = ax
m:
	if H&255 == 8 {
		r = v
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = az
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8411189, e+16)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = v
	goto f
w:
	m.StepsLeft = b - 1
	l = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	if aH != 2 {
		n = h
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	T = aK - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		n = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn4465(m, l)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if l1 == 0 {
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aM != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto b
x:
	m.StepsLeft = b - 1
	U = Fn4451(m, j, 11295328)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if U != 0 {
		P = U
		goto h
	}
	m.StepsLeft = b - 1
	Fn3161(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
o:
	if O != 0 {
		P = O
		goto h
	}
	goto E
p:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ba&4 == 0 {
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(bb) <= uint32(z) {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Z = bc + z<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if bd != 0 {
		P = Z
		goto h
	}
q:
	m.StepsLeft = b - 1
	be = Fn4455(m, j, z)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = be
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = N
	z = N
	goto p
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = a9
	goto r
e:
	m.StepsLeft = b - 1
	a7 = Fn4442(m, j, u)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	O = a7
	goto o
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	o = a3 + 8
	goto y
A:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < I {
		u = g
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I <= 47 {
		goto M
	}
N:
	x = g + 16
	V = e + 44
	t = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	K = base.B2i32(aZ == 45)
	L = int32(*(*int8)(unsafe.Add(a, uint32(x+K))))
	if base.B2i32(L == 48)&base.B2i32(2 <= uint32(J)) != 0 {
		q = t
		goto d
	}
	W = J - K
	X = 10
	if base.B2i32(X < W)|base.B2i32(W == X)&base.B2i32(51 <= L) != 0 {
		q = t
		goto d
	}
	p = L - 48
	y = K + 1
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = p
	if J == y {
		goto P
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	Y = (a1 - 48) & 255
	if 9 < uint32(Y) {
		q = t
		goto d
	}
	p = p*10 + Y
	y = y + 1
	goto O
z:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	N = aX
	goto r
M:
	if I != 45 {
		u = g
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((aY-58)&255) < 246 {
		u = g
		goto e
	}
	goto N
Q:
	if q == 0 {
		u = g
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = a2
	goto p
d:
	goto Q
P:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a0 == 45 {
		goto R
	}
	if p < 0 {
		q = t
		goto d
	}
S:
	q = 1
	goto d
R:
	if p-1 < 0 {
		q = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0 - p
	goto S
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	u = a6
	goto e
}
func Fn3785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, d, as, c, U, V, W, B, C, n, at, au, av, aw, g, ax int32
	var ay, az, aA, X, D, aB, aC, e, aD, aE, aF, aG, E, F, aH, G int32
	var aI, aJ, t, H, aK, aL, aM, u, aN, aO, aP, o, aQ, Y, aR, aS int32
	var aT, Z, aU, aV, aW, aa, aX, p, q, aY, aZ, a0, a1, a2, h, ab int32
	var a3, a4, j, a5, a6, i, I, J, a7, v, ac, r, a8, K, L, ad int32
	var ae, k, w, a9, ba, af, l, bb, bc, bd, be, bf, f, ag, bg, bh int32
	var N, O, bi, ah, P, ai, x, y, bj, aj, bk, bl, ak, Q, al, R int32
	var S, am, z, bm, bn, bo, an, bp, ao, bq, ap, aq, A, br, bs, T int32
	var s int32
	var bt int64
	_, _ = au, bg
	ar = m.G0
	d = ar - 48
	m.G0 = d
	as = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + as
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch U - 7 {
	case 0:
		p = l0
		goto j
	default:
		C = l0
		n = U
	case 3:
		goto w
	}
x:
	switch n - 6 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	if 2 < uint32(n) {
		goto A
	}
	if n != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3165(m, l4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	Z = aT
C:
	if Z != 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3153(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
k:
	if l1 == 0 {
		goto l
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aV != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aY) < 2 {
		goto m
	}
	m.StepsLeft = b - 1
	aZ = Fn4433(m, q)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if a1&64 != 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = a2 - 1
m:
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	if l1 == 0 {
		goto D
	}
	j = l1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch a5 - 4 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	case 6:
		goto H
	}
	m.StepsLeft = b - 1
	bc = Fn3166(m, h, j, d+32, l4)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	switch bc - 4 {
	case 0:
		goto I
	default:
	case 2:
		goto J
	}
f:
	s = 11295328
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto b
A:
	aa = 0
	m.StepsLeft = b - 1
	Fn4371(m, aa, 8490065, aa)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
w:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = V + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if B == 7 {
		p = W
		goto j
	}
	if uint32(B) < 3 {
		goto k
	}
	C = W
	n = B
	goto x
z:
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
	if l1 == 0 {
		goto n
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ay != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3164(m, l4)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	D = 11295328
o:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	m.StepsLeft = b - 1
	e = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, D, 5, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if e == 11295328 {
		goto K
	}
	if e == 0 {
		goto p
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if E != 10 {
		goto L
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if aN != 1 {
		o = e
		goto g
	}
	bt = *(*int64)(unsafe.Add(a, uint32(u)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	Fn4869(m, u)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = e
g:
	if o == c {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = o
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4270(m, g)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
y:
	if l1 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	au = Fn4252(m, l1, 5, l4)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3147(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
M:
	m.StepsLeft = b - 1
	Fn3370(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		goto N
	}
a:
	m.StepsLeft = b
	return
n:
	if l2 != 1 {
		D = l1
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aA == 1 {
		goto O
	}
	X = 0
P:
	D = l1 + X
	goto o
O:
	X = 16
	goto P
K:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8411189, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto h
L:
	if E == 0 {
		goto p
	}
	if e == c {
		t = e
		H = E
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if G&65280 == 0 {
		t = c
		H = G
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	t = c
	H = aJ
q:
	if H&255 == 8 {
		o = t
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aL
	m.StepsLeft = b - 1
	Fn4365(m, 8, 8411189, d+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	o = t
	goto g
B:
	Z = n
	goto C
D:
	m.StepsLeft = b - 1
	ab = Fn4451(m, h, 11295328)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if ab != 0 {
		s = ab
		goto e
	}
	m.StepsLeft = b - 1
	Fn3161(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bm&4 != 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = ao + (bq|z)<<2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto S
	}
	A = aq + ao
	br = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if z == br {
		goto T
	}
r:
	ap = A + 12
	goto R
d:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ag == 0 {
		goto U
	}
	N = ag
V:
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O+(bi|N)<<2)))
	if ah == -1 {
		goto s
	}
	P = ah + O
	ai = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ai == f {
		R = P
		goto t
	}
	x = P
	y = ai
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(bj != N) != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aj != bk {
		goto u
	}
	m.StepsLeft = b - 1
	bl = Fn6380(m, y+16, f+16, aj)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		R = x
		goto t
	}
u:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ak == -1 {
		goto s
	}
	Q = ak + O
	al = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if al != f {
		x = Q
		y = al
		goto W
	}
	R = Q
t:
	S = R
X:
	if S != 0 {
		goto Y
	}
	am = 11295328
Z:
	s = am
	goto e
H:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	j = bb + 8
	goto E
G:
	i = *(*int32)(unsafe.Add(a, uint32(j)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < I {
		f = i
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I <= 47 {
		goto aa
	}
ab:
	v = i + 16
	ac = d + 44
	r = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	K = base.B2i32(a8 == 45)
	L = int32(*(*int8)(unsafe.Add(a, uint32(v+K))))
	if base.B2i32(L == 48)&base.B2i32(2 <= uint32(J)) != 0 {
		l = r
		goto c
	}
	ad = J - K
	ae = 10
	if base.B2i32(ae < ad)|base.B2i32(ad == ae)&base.B2i32(51 <= L) != 0 {
		l = r
		goto c
	}
	k = L - 48
	w = K + 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = k
	if J == w {
		goto ad
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(v+w))))
	af = (ba - 48) & 255
	if 9 < uint32(af) {
		l = r
		goto c
	}
	k = k*10 + af
	w = w + 1
	goto ac
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a6
	goto i
aa:
	if I != 45 {
		f = i
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((a7-58)&255) < 246 {
		f = i
		goto d
	}
	goto ab
ae:
	if l != 0 {
		goto i
	}
	f = i
	goto d
c:
	goto ae
ad:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a9 == 45 {
		goto af
	}
	if k < 0 {
		l = r
		goto c
	}
ag:
	l = 1
	goto c
af:
	if k-1 < 0 {
		l = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0 - k
	goto ag
I:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bf
	goto i
J:
	be = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = be
	goto d
U:
	m.StepsLeft = b - 1
	bg = Fn4386(m, f)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = bh
	goto V
s:
	S = 0
	goto X
Y:
	am = S
	goto Z
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bn) <= uint32(z) {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = bo + z<<4
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if bp == 0 {
		goto f
	}
	s = an
	goto e
ah:
	if T != 0 {
		s = T
		goto e
	}
	goto f
v:
	goto ah
S:
	T = 0
	goto v
T:
	bs = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if bs == 0 {
		T = A
		goto v
	}
	goto r
	goto r
}
func Fn4032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, h, e, X, u, Y, Z, j, aa, v, ab, w, ac, ad, ae, af int32
	var ag, f, ah, ai, aj, x, ak, y, al, k, am, z, an, A, ao, ap int32
	var c, i, B, aq, ar, as, l, at, C, au, D, av, aw, ax, E, ay int32
	var az, aA, aB, aC, aD, F, aE, g, G, H, I, n, aF, aG, aH, o int32
	var J, aI, aJ, aK, aL, aM, p, aN, aO, q, K, aP, d, aQ, aR, r int32
	var aS, L, aT, N, aU, aV, O, P, aW, aX, aY, aZ, Q, a0, R, a1 int32
	var a2, a3, S, a4, a5, a6, a7, a8, T, a9, ba, s, bb, U, bc, V int32
	var bd, be, bf, bg, bh, bi, bj, bk, t int32
	var bl int64
	W = m.G0
	h = W - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+196)))
	if X&2 != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch ah - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
p:
	T = 0
	m.StepsLeft = b - 1
	Fn4371(m, T, 8425993, T)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if bb == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bc - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
d:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bf&6 == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bg)+8)) = 0
b:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = bk
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return t
m:
	u = 0
	m.StepsLeft = b - 1
	Fn4371(m, u, 8436112, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aa == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ab - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4546(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
c:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bi != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = 1
	goto e
s:
	m.StepsLeft = b - 1
	Fn201(m, e, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
o:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(i)+256))
	if B == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, _consts[78]))
	if aq == i {
		goto t
	}
	m.StepsLeft = b - 1
	d = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, i, f, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aS == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aT - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4546(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
g:
	O = *(*int32)(unsafe.Add(a, _consts[47]))
	if O != 0 {
		goto u
	}
	P = d
v:
	if P == 0 {
		goto w
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Q
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	R = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if R == Q {
		goto h
	}
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a2 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	S = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a5&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4530(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
i:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7&6 == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a8)+8)) = 0
	goto b
n:
	bl = *(*int64)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = bl
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aj != 0 {
		goto y
	}
z:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = y
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if am == y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	A = an - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4546(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
y:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
	goto z
t:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if at == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	D = au - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ax == 0 {
		goto A
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if aC == 0 {
		goto B
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + aO
	K = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if K&65280 == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aP + 1
k:
	t = l1 + 28
	goto e
A:
	E = 0
	m.StepsLeft = b - 1
	Fn4371(m, E, 8477341, E)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA&6 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	goto b
B:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if aD == 0 {
		o = c
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if F == 0 {
		goto C
	}
	n = F
D:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if aF != 0 {
		o = n
		goto l
	}
	m.StepsLeft = b - 1
	aG = Fn203(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	o = aG
l:
	if o != e {
		goto s
	}
	J = 0
	m.StepsLeft = b - 1
	Fn4371(m, J, 8447970, J)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK&6 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = 0
	goto b
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	g = aE
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if G != 0 {
		g = G
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if H != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	n = g
	goto D
F:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(H)+140)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = I
	goto G
u:
	P = 0
	goto v
w:
	if O == 0 {
		goto H
	}
I:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aY&6 == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = 0
	goto b
H:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	m.StepsLeft = b - 1
	Fn4371(m, 0, 8435786, h)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto I
h:
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 776
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = d
	goto c
x:
	m.StepsLeft = b - 1
	Fn4270(m, d)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto i
q:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bj)+8)) = 1
	goto r
}
func Fn4122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, V, A, f, i, l, W, X, n, B, Y, Z, c, g, j, o int32
	var aa, ab, p, C, ac, ad, d, h, k, q, ae, af, r, D, ag, ah int32
	var e, ai, aj, ak, s, al, E, am, F, an, ao, ap, aq, t, ar, G int32
	var as, H, at, au, av, aw, u, ax, I, ay, J, az, aA, aB, aC, K int32
	var L, v, aD, aE, N, aF, O, aG, aH, aI, aJ, aK, aL, aM, aN, w int32
	var aO, P, aP, Q, aQ, aR, aS, aT, aU, aV, x, aW, R, aX, S, aY int32
	var aZ, a0, a1, a2, a3, y, a4, T, a5, U, a6, a7, a8, a9, ba int32
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + V
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto l
	}
	if i != 8 {
		goto m
	}
	n = l0 + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if B != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3623(m, f, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = 11295328
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 != 0 {
		goto o
	}
	if j != 8 {
		goto p
	}
	p = l0 + g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3623(m, g, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = 11295328
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 != 0 {
		goto r
	}
	if k != 8 {
		goto s
	}
	r = l0 + h
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if D != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3171(m, h, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = 11295328
d:
	ai = *(*int32)(unsafe.Add(a, _consts[47]))
	if ai != 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, _consts[79]))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(aC+K<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if v&1 != 0 {
		goto v
	}
	N = v
w:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aF == 1 {
		goto x
	}
	O = 11200352
y:
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	aH = *(*int32)(unsafe.Add(a, uint32(N+aG<<2)))
	if aH != 3 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+K<<2)))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32))(m, A, c, d, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
A:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aM&6 == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aO == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aP - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4546(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
e:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aS&6 != 0 {
		goto B
	}
C:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aU&6 == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aW == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aX - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4546(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 != 0 {
		goto D
	}
E:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if a2&6 == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if a4 == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4546(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
g:
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if a8 == 1 {
		goto F
	}
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ba + 56
l:
	if i == 2 {
		goto G
	}
	l = l0 + f
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if W != 10 {
		c = l
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	c = X + 8
	goto b
G:
	c = l0 + f
	goto b
m:
	if i != 1 {
		c = z
		goto b
	}
	c = f
	goto b
n:
	if B != 10 {
		c = n
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	c = Y + 8
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	if j == 2 {
		goto H
	}
	o = l0 + g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aa != 10 {
		d = o
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	d = ab + 8
	goto c
H:
	d = l0 + g
	goto c
p:
	if j != 1 {
		d = z
		goto c
	}
	d = g
	goto c
q:
	if C != 10 {
		d = p
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	d = ac + 8
	goto c
r:
	if k == 2 {
		goto I
	}
	q = l0 + h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ae != 10 {
		e = q
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	e = af + 8
	goto d
I:
	e = l0 + h
	goto d
s:
	if k != 1 {
		e = 0
		goto d
	}
	e = h
	goto d
t:
	if D != 10 {
		e = r
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	e = ag + 8
	goto d
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aj&6 == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if al == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4546(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ap&6 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ar == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4546(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if av&6 == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ax == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4546(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aB
v:
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+v)))
	N = aE
	goto w
x:
	O = 11200356
	goto y
z:
	m.StepsLeft = b - 1
	Fn3144(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto A
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
	goto C
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	goto E
F:
	m.StepsLeft = b - 1
	Fn3180(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn4571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, g, h, i, s, G, H, I, c, J, K, d, t, u, L int32
	var e, j, v, k, l, n, o, w, N, O, P, Q, x, R, S, T int32
	var U, y, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, z, ag, ah int32
	var ai, A, p, q, r, B, aj, ak, al, am, f, an, C int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, D float64
	var aA, aB int64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	g = E | F<<4&240
	switch g - 68 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	switch g - 84 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if g != 119 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4572(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(D, base.F64_convert_i32_s(C))
	m.StepsLeft = b
	return 0
j:
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = H
	D = ar
	goto e
i:
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = G
	D = aq
	goto e
k:
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ap, ao)
	m.StepsLeft = b
	return 0
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = i + h
	if base.B2i32(h < 0) == base.B2i32(s < i) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = s
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(i), base.F64_convert_i32_s(h))
	m.StepsLeft = b
	return 0
l:
	I = m.G0
	c = I - 32
	m.G0 = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 10 {
		goto m
	}
	d = l1
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if t == 10 {
		goto o
	}
	e = l2
	j = t
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	k = (v<<4 | j) & 255
	switch k - 68 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	switch k - 84 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if k != 119 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4572(m, l0, d, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	f = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = K + 8
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	e = u + 8
	j = L
	goto p
s:
	av = *(*float64)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(av, base.F64_convert_i32_s(O))
	goto b
r:
	au = *(*float64)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(au, base.F64_convert_i32_s(N))
	goto b
t:
	as = *(*float64)(unsafe.Add(a, uint32(e)))
	at = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(at, as)
	goto b
q:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	w = o + n
	if base.B2i32(n < l) == base.B2i32(w < o) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		f = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(o), base.F64_convert_i32_s(n))
	f = l
	goto c
u:
	if v != 8 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if x == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	R = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, d, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X&254 == 4 {
		goto v
	}
	m.StepsLeft = b - 1
	Z = Fn4573(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto w
	}
x:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ab&254 == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	ad = Fn4573(m, e, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != -1 {
		goto g
	}
w:
	m.StepsLeft = b - 1
	Fn4574(m, 8566925, d, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = -1
	if l0 == d {
		f = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = z
	goto c
f:
	if j&255 != 8 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	y = *(*int32)(unsafe.Add(a, uint32(U)+92))
	if y == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	V = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, d, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	if l0 == d {
		goto z
	}
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	A = ah | ai<<4&240
	switch A - 68 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	switch A - 84 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	m.StepsLeft = b - 1
	Fn4572(m, l0, c+16, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
v:
	aA = *(*int64)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aA
	goto x
y:
	aB = *(*int64)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	goto g
z:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto A
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	az = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(az, base.F64_convert_i32_s(ak))
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	ay = *(*float64)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ay, base.F64_convert_i32_s(aj))
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	aw = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ax = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aw, ax)
	goto b
B:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = r + q
	if base.B2i32(q < p) == base.B2i32(B < r) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l0))) = B
		f = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(r), base.F64_convert_i32_s(q))
	f = p
	goto c
}
func Fn4601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, g, c, j, k, f, d, h, i, q, r, S, s, t, T, u int32
	var v, w, x, U, V, W, X, y, z, Y, Z, aa, ab, A, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var B, au, l, n, av, C, aw, D, ax, ay, az, aA, E, aB, aC, aD int32
	var aE, aF, F, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, G, a0, H, e int32
	var I, J, K, L, N, O, o, p, P, Q float64
	_ = au
	R = m.G0
	g = R - 48
	m.G0 = g
	c = l0
	j = l1
	k = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	d = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = f<<4 | h
	switch i - 17 {
	case 0, 1:
		goto c
	case 2, 7:
		goto g
	case 3, 4, 6:
		goto e
	case 5:
		goto j
	default:
	}
	switch i - 97 {
	case 0:
		goto k
	case 1, 2:
		goto e
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	switch i - 68 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	switch i - 84 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if uint32(i-33) < 2 {
		goto c
	}
	switch i - 49 {
	case 0:
		goto f
	case 1:
		goto e
	case 2:
		goto c
	default:
	}
	if i == 119 {
		goto u
	}
	if i != 129 {
		goto e
	}
f:
	e = 1
a:
	m.G0 = g + 48
	m.StepsLeft = b
	return e
c:
	e = 0
	goto a
v:
	if f == 7 {
		goto w
	}
	H = -1
x:
	e = H
	goto a
h:
	if uint32(f) <= 2 {
		goto y
	}
	if f == 3 {
		goto z
	}
	if uint32(h) <= 2 {
		goto A
	}
	if h == 3 {
		goto B
	}
	m.StepsLeft = b - 1
	aW = Fn4605(m, c, g+32)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aY = Fn4605(m, d, g+16)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	G = 1
	a0 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a0 == 0 {
		c = aW
		j = aY
		k = G
		goto d
	}
	e = G
	goto a
C:
	if h == 3 {
		goto c
	}
	if uint32(h) < 3 {
		goto f
	}
	if h == 5 {
		j = d
		k = 0
		goto d
	}
	m.StepsLeft = b - 1
	aM = Fn4605(m, d, g+16)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	j = aM
	k = 1
	goto d
D:
	if f == 3 {
		goto c
	}
	if f == 5 {
		j = d
		k = 0
		goto d
	}
	m.StepsLeft = b - 1
	aK = Fn4605(m, c, g+32)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	c = aK
	j = d
	k = 1
	goto d
g:
	e = -1
	goto a
E:
	B = 8
	if base.B2i32(f != B)&base.B2i32(h != B) == 0 {
		goto F
	}
	if k&1 != 0 {
		goto v
	}
	if f == 5 {
		goto G
	}
H:
	if h != 5 {
		goto h
	}
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(Q, Q) != 0 {
		goto h
	}
	if 3 <= uint32(f) {
		goto D
	}
	goto g
e:
	if base.B2i32(f != 10) == 0 {
		goto I
	}
	if h == 10 {
		goto J
	}
	goto E
m:
	p = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_ne(p, p) != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aq = Fn4604(m, p, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	e = 0 - aq
	goto a
t:
	o = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(o, o) != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	an = Fn4604(m, o, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	e = an
	goto a
l:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ak = Fn4603(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	e = 0 - ak
	goto a
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	ag = Fn4603(m, ae, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	e = ag
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	e = base.B2i32(ad != 0)
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 0 {
		goto K
	}
	A = 0
L:
	e = A
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == z {
		goto c
	}
	m.StepsLeft = b - 1
	Y = Fn4602(m, y, z)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = Y
	goto a
u:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	W = Fn4606(m, U, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	e = W
	goto a
s:
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	O = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(N, O) != 0 {
		goto M
	}
	w = 1
N:
	if base.F64_ne(N, O) != 0 {
		goto O
	}
	x = 0
P:
	e = x
	goto a
p:
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	L = base.F64_convert_i32_s(T)
	if base.F64_gt(K, L) != 0 {
		goto Q
	}
	u = 1
R:
	if base.F64_ne(K, L) != 0 {
		goto S
	}
	v = 0
T:
	e = v
	goto a
r:
	I = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	J = base.F64_convert_i32_s(S)
	if base.F64_lt(I, J) != 0 {
		goto U
	}
	s = 1
V:
	if base.F64_ne(I, J) != 0 {
		goto W
	}
	t = 0
X:
	e = t
	goto a
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = base.B2i32(r < q) - base.B2i32(q < r)
	goto a
U:
	s = -1
	goto V
W:
	t = s
	goto X
Q:
	u = -1
	goto R
S:
	v = u
	goto T
M:
	w = -1
	goto N
O:
	x = w
	goto P
b:
	m.StepsLeft = b
	return 0
K:
	A = -1
	goto L
I:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	c = as + 8
	goto d
J:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	d = at + 8
	goto i
F:
	au = base.B2i32(f == 8)
	if f == 8 {
		goto Y
	}
	l = d
Z:
	if f == 8 {
		goto aa
	}
	n = c
ab:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch av - 2 {
	case 0, 1:
		goto ac
	default:
	case 6:
		goto ad
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	F = aF
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+96))
	m.StepsLeft = b - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	e = aI
	goto a
Y:
	l = c
	goto Z
ac:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, D, g, 18)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == -1 {
		goto af
	}
	if c == l {
		goto ag
	}
	m.StepsLeft = b - 1
	aD = Fn4601(m, n, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	e = aD
	goto a
ad:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if C == aw {
		goto c
	}
	F = C
	goto ae
aa:
	n = d
	goto ab
af:
	if c == l {
		goto ah
	}
	E = -1
ai:
	e = E
	goto a
ah:
	E = 1
	goto ai
ag:
	m.StepsLeft = b - 1
	aB = Fn4601(m, g, n)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	e = aB
	goto a
G:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(P, P) != 0 {
		goto C
	}
	goto H
y:
	m.StepsLeft = b - 1
	aO = Fn4584(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	e = 0 - aO
	goto a
z:
	m.StepsLeft = b - 1
	aQ = Fn4584(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	e = aQ ^ 1
	goto a
A:
	m.StepsLeft = b - 1
	aS = Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	e = aS
	goto a
B:
	m.StepsLeft = b - 1
	aU = Fn4584(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	e = aU - 1
	goto a
w:
	H = 1
	goto x
}
func Fn4687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, al, f, am, an, O, o, y, z, k, A, g, ao, P, ap, aq int32
	var ar, B, as, Q, at, au, av, aw, R, ax, ay, az, p, S, aA, aB int32
	var q, aC, C, r, c, aD, aE, D, aF, aG, d, T, E, aH, aI, s int32
	var U, aJ, V, aK, aL, aM, aN, aO, W, aP, X, Y, aQ, Z, F, aR int32
	var aS, aT, aU, aa, t, aV, aW, ab, aX, h, aY, ac, l, G, H, aZ int32
	var u, ad, n, a0, I, J, ae, af, i, v, a1, a2, ag, j, a3, a4 int32
	var a5, a6, a7, w, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, ah, bm, ai, bn, bo, bp, bq, br, bs, bt, x int32
	var e, aj, K, ak, bu, L float64
	_, _, _, _, _, _, _ = aK, a4, a6, a9, bc, bf, bs
	N = 0
	al = m.G0
	f = al - 16
	m.G0 = f
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if am == 1 {
		goto n
	}
o:
	O = l1 + 12
	o = N
	y = O
	z = N
	k = 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(z) < uint32(A) {
		goto q
	}
	S = 0
	if k == S {
		x = S
		goto e
	}
	if A == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aA = Fn4409(m, A)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	q = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aC) <= uint32(q) {
		x = 1
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(O+q<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = r + 8
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aD == 258 {
		goto t
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aW != 0 {
		goto u
	}
v:
	h = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if h != 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bj = Fn4451(m, bi, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto b
	}
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if bl == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bm - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4546(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	x = 0
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return x
n:
	m.StepsLeft = b - 1
	Fn4365(m, 64, 8453532, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return 0
q:
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		goto x
	}
y:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	B = g + 8
	m.StepsLeft = b - 1
	Fn4682(m, B)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 258 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	p = base.B2i32(az == 64) & k
g:
	o = g
	y = y + 4
	z = z + 1
	k = p
	goto p
x:
	if o != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn4365(m, 64, 8412635, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto y
A:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ao&65534 == 64 {
		goto C
	}
	P = 4
D:
	ap = *(*int32)(unsafe.Add(a, uint32(o+P)))
	*(*int32)(unsafe.Add(a, _consts[82])) = ap
	goto B
C:
	P = 20
	goto D
z:
	Q = g + 12
	m.StepsLeft = b - 1
	Fn4682(m, Q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if au != 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if aw != 64 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		p = k
		goto g
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if ax == 64 {
		p = k
		goto g
	}
j:
	p = 0
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10215564
	x = 1
	goto e
b:
	q = q + 1
	goto s
E:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	bs = Fn4453(m, bq, br, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
t:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if aE == 7 {
		goto F
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X == 10 {
		goto G
	}
	Z = c
	F = X
H:
	switch F {
	case 0:
		aa = 8463158
		goto k
	default:
	case 2:
		goto I
	case 3:
		goto J
	case 8:
		goto K
	}
	m.StepsLeft = b - 1
	aU = Fn656(m, F)
	a = m.M
	b = m.StepsLeft
	t = aU
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8457171, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d = aG
	T = 0
	E = aF
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aH&4 != 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = aI
	U = d + 24
N:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	aM = Fn4451(m, V, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto f
	}
P:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aO == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
l:
	d = U
	T = s
	E = E - 1
	goto L
M:
	s = T
	U = d + 16
	goto N
O:
	m.StepsLeft = b - 1
	aK = Fn4437(m, V, s, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto P
G:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	Z = Y + 8
	F = aQ
	goto H
k:
	t = aa
	goto h
J:
	aa = 8477279
	goto k
I:
	t = 8481381
	goto h
K:
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	t = aT + 16
	goto h
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
	goto v
w:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	switch aY - 1 {
	case 0:
		goto i
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto E
	case 4:
		goto S
	case 5:
		goto T
	default:
	}
	m.StepsLeft = b - 1
	Fn4367(m, 64, 8483251, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bf = Fn4453(m, be, 1, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bc = Fn4453(m, bb, 0, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
S:
	e = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807) {
		goto U
	}
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto V
	}
	w = base.I32_trunc_sat_f64_s(e)
	L = e
m:
	if base.F64_ne(L, base.F64_convert_i32_s(w)) != 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a9 = Fn4453(m, a8, w, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if G <= 47 {
		goto W
	}
X:
	u = l + 16
	ad = f + 12
	n = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = base.B2i32(a0 == 45)
	J = int32(*(*int8)(unsafe.Add(a, uint32(u+I))))
	if base.B2i32(J == 48)&base.B2i32(2 <= uint32(H)) != 0 {
		j = n
		goto c
	}
	ae = H - I
	af = 10
	if base.B2i32(af < ae)|base.B2i32(ae == af)&base.B2i32(51 <= J) != 0 {
		j = n
		goto c
	}
	i = J - 48
	v = I + 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	if H == v {
		goto Z
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+v))))
	ag = (a2 - 48) & 255
	if 9 < uint32(ag) {
		j = n
		goto c
	}
	i = i*10 + ag
	v = v + 1
	goto Y
d:
	m.StepsLeft = b - 1
	a6 = Fn4437(m, ac, l, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
W:
	if G != 45 {
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((aZ-58)&255) < 246 {
		goto d
	}
	goto X
aa:
	if j == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	a4 = Fn4453(m, ac, a3, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
c:
	goto aa
Z:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a1 == 45 {
		goto ab
	}
	if i < 0 {
		j = n
		goto c
	}
ac:
	j = 1
	goto c
ab:
	if i-1 < 0 {
		j = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0 - i
	goto ac
U:
	w = 0
	L = e
	goto m
V:
	aj = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aj)), e)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ad
	}
	ak = K
ae:
	bu = *(*float64)(unsafe.Add(a, uint32(h)+8))
	w = base.I32_trunc_sat_f64_u(ak)
	L = bu
	goto m
ad:
	ak = base.F64_add(base.F64_ceil(K), aj)
	goto ae
}
func Fn4948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var y, z, l, A, c, s, B, V, C, d, W, q, X, Y, D, Z int32
	var aa, u, E, ab, F, ac, G, ad, h, ae, af, H, I, J, v, K int32
	var ag, e, t, w, g, ah, r, ai, aj, L, ak, N, al, x, O, am int32
	var P, an, Q, ao, i, ap, aq, ar, as, n, at, au, av, f, R, aw int32
	var o, S, p, ax, T, j, k, U int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y + 1
	if l3 != 125 {
		c = z
		goto e
	}
	l = z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(l) {
		c = l
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(A != 32)&base.B2i32(A != 9) != 0 {
		c = l
		goto e
	}
	l = l + 1
	goto i
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(l1) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l8)+28))
	*(*int32)(unsafe.Add(a, uint32(l4))) = c - V
	C = 0
	if base.B2i32(l2 == C)|base.B2i32(s == 42) == C {
		goto k
	}
	if s == 42 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((as-48)&255) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return k
j:
	if s != 42 {
		goto l
	}
	B = 160
m:
	*(*int32)(unsafe.Add(a, uint32(l7))) = B
	j = c
	k = 0
	goto a
l:
	B = 162
	goto m
d:
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	if uint32(R+128) < uint32(f) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = f - R
	if s == 42 {
		j = f
		k = 1
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aw == f {
		goto o
	}
	if l3 != 125 {
		p = f
		goto f
	}
	o = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(o) {
		p = o
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(S != 32)&base.B2i32(S != 9) != 0 {
		p = o
		goto f
	}
	o = o + 1
	goto p
q:
	f = e + 1
	goto d
k:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) < 192 {
		h = d
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	q = W & 63
	if d&32 == 0 {
		goto r
	}
	if d&16 == 0 {
		goto s
	}
	if d&8 == 0 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	u = 63
	E = aa & u
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	F = ab & u
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	G = ac & u
	if d&4 == 0 {
		goto u
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	h = ad&63 | (d<<30&1073741824 | q<<24 | G<<18 | F<<12 | E<<6)
b:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&33554430)+uint32(_consts[83]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<8+10263568+h&127<<1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(af*12)+uint32(_consts[84]))))
	if H != 13 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	j = c
	k = 0
	goto a
r:
	h = d<<6&1984 | q
	goto b
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = X&63 | (d<<12&61440 | q<<6)
	goto b
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	D = 63
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = Y&D | (d<<18&1835008 | q<<12 | Z&D<<6)
	goto b
u:
	h = d<<24&50331648 | q<<18 | G<<12 | F<<6 | E
	goto b
v:
	I = h
	J = H
	v = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J & 255
	if base.B2i32(K == 13)|base.B2i32(I == 95) == 0 {
		goto x
	}
y:
	e = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + 1
	if uint32(l1) <= uint32(t) {
		goto q
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if w < -64 {
		e = t
		goto z
	}
	g = w & 255
	if uint32(w) < 4294967232 {
		i = g
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	r = ah & 63
	if g&32 == 0 {
		i = r | g<<6&1984
		goto c
	}
	if g&16 == 0 {
		goto A
	}
	if g&8 == 0 {
		goto B
	}
	N = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	x = 63
	O = al & x
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	P = am & x
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+N))))
	Q = an & x
	if g&N == 0 {
		i = O | (g<<24&50331648 | r<<18 | P<<12 | Q<<6)
		goto c
	}
	U = 6
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	i = ao&63 | (g<<30&1073741824 | r<<24 | P<<18 | Q<<12 | O<<(uint(U)%32))
c:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&33554430)+uint32(_consts[83]))))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<8+10263568+i&127<<1))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq*12)+uint32(_consts[84]))))
	I = i
	J = ar
	v = t
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[85])))
	if ag != 1 {
		f = v
		goto d
	}
	goto y
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = ai&63 | (g<<12&61440 | r<<6)
	goto c
B:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	L = 63
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = aj&L | (g<<18&1835008 | r<<12 | ak&L<<6)
	goto c
g:
	n = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l1) <= uint32(n) {
		f = n
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+au))))
	if av&16 == 0 {
		f = n
		goto d
	}
	n = n + 1
	goto C
n:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 148
	j = f
	k = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 162
	j = f
	k = 0
	goto a
f:
	if uint32(p) < uint32(l1) {
		goto D
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 142
	j = p
	k = 0
	goto a
E:
	T = 1
	j = p + T
	k = T
	goto a
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l3 == ax {
		goto E
	}
	goto h
	goto h
}
func Fn4999(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, af, c, p, ag, q, ah, r, u, ai, aj, J, K, ak, L, al int32
	var s, l, v, am, an, N, ao, ap, w, x, aq, ar, O, as, at, y int32
	var z, A, B, C, D, E, au, j, av, aw, F, ax, ay, az, P, f int32
	var d, e, G, n, Q, aA, aB, t, R, aC, aD, k, S, aE, aF, aG int32
	var aH, T, aI, aJ, aK, aL, aM, aN, aO, aP, U, aQ, aR, V, aS, W int32
	var aT, aU, H, I, aV, X, Y, Z, o, aW, aX, aY, aZ, a0, a1, aa int32
	var g, h, a2, a3, ab, a4, ac, a5, ad, a6 int32
	var ae, a7 int64
	i = 0
	af = m.G0
	c = af - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-6) <= 4294967291 {
		goto l
	}
	q = 9
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah != 7 {
		goto m
	}
	r = l0 - -64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ai - 6 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	J = 2
	m.StepsLeft = b - 1
	K = Fn678(m, r, J)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if K == 0 {
		goto p
	}
	L = K
q:
	s = L
	l = 0
r:
	if p == 2 {
		j = i
		goto c
	}
	v = l0 + 80
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if am == 4 {
		goto s
	}
	N = 3
	m.StepsLeft = b - 1
	ao = Fn685(m, v, c+92, N)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		y = v
		z = N
		A = q
		goto f
	}
t:
	if uint32(p) < 4 {
		j = i
		goto c
	}
	w = l0 + 96
	if p != 5 {
		j = w
		goto c
	}
	x = l0 + 112
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aq == 4 {
		goto u
	}
	O = 5
	m.StepsLeft = b - 1
	as = Fn685(m, x, c+88, O)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		j = w
		goto c
	}
	y = x
	z = O
	A = q
f:
	B = y
	C = z
	D = A
	E = 0
g:
	m.StepsLeft = b - 1
	Fn661(m, D, C, 0, E, B)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
c:
	if l != 0 {
		goto v
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aw&64 != 0 {
		goto h
	}
	F = s
w:
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ax + 1
h:
	ay = *(*int32)(unsafe.Add(a, uint32(u)+20))
	az = *(*int32)(unsafe.Add(a, uint32(u)+16))
	P = 0
	f = az
	d = s
	e = l
	G = ay
	n = P
	Q = P
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto y
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aA&4 != 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = aB
	R = f + 24
A:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aC != 0 {
		goto B
	}
	X = d
	Y = e
	Z = n
C:
	f = R
	d = X
	e = Y
	G = G - 1
	n = Z
	Q = t
	goto x
l:
	m.StepsLeft = b - 1
	Fn660(m, 2, 5)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		y = i
		z = i
		A = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
m:
	B = l0 + 48
	C = 1
	D = q
	E = 6
	goto g
o:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	s = i
	l = al
	goto r
p:
	B = r
	C = J
	D = q
	E = 26
	goto g
n:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	L = aj
	goto q
s:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = an
	goto t
u:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ar
	j = w
	goto c
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if av&64 == 0 {
		F = l
		goto w
	}
	goto h
d:
	if h != 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac&64 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto b
	}
	if ac&128 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	g = d
	h = e
	goto d
y:
	if j == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aW != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4548(m, o+8)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
i:
	if e != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1&64 != 0 {
		goto I
	}
	aa = 262
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	goto b
K:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	t = Q
	R = f + 16
	goto A
B:
	if t == 0 {
		goto L
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ae
	S = 48
	base.MemoryFill(m, c+16, k, S)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	a7 = *(*int64)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7
	m.StepsLeft = b - 1
	aF = Fn753(m, f, k, k, k, c - -64, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto M
	}
	T = c - -64
	aI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	aK = Fn4997(m, c, t, 0, c+16, T, d, e, aI, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn697(m, T)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aN - 2 {
	case 0, 1, 2, 3:
		goto K
	case 4:
		goto N
	case 5:
		goto O
	default:
		goto F
	}
L:
	m.StepsLeft = b - 1
	Fn667(m, 1, 8412455, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = d
	h = e
	goto d
M:
	m.StepsLeft = b - 1
	Fn667(m, 1, 8422450, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = d
	h = e
	goto d
j:
	aV = *(*int32)(unsafe.Add(a, _consts[47]))
	if aV != 0 {
		g = H
		h = I
		goto d
	}
	X = H
	Y = I
	Z = n + aK
	goto C
N:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V&64 != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	W = aS - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto e
	}
	if V&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	H = aU
	I = e
	goto j
O:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aO&64 != 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	U = aP - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4465(m, e)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
k:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	H = d
	I = aR
	goto j
P:
	m.StepsLeft = b - 1
	Fn6405(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
G:
	m.StepsLeft = b - 1
	Fn758(m, o, n)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 == 0 {
		goto b
	}
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a0)
	goto b
I:
	aa = 6
	goto J
D:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a2&64 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4465(m, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
E:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5227(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Z, c, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, al int32
	var am, f, an, ao, ap, aq, ar, g, as, at, k, au, av, e, aw, ax int32
	var n, ay, az, aA, aB, aC, u, v, w, aD, aE, x, K, y, z, L int32
	var A, N, o, B, O, aF, P, p, aG, aH, l, aI, Q, aJ, h, R int32
	var S, aK, aL, aM, T, C, aN, aO, aP, aQ, aR, aS, q, D, E, aT int32
	var aU, aV, F, G, U, V, aW, W, aX, aY, aZ, a0, a1, a2, X, i int32
	var a3, Y, a4, r, s, t, H, a5, a6, I, a7, a8, a9, J, ba, bb int32
	j = 0
	Z = m.G0
	c = Z - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+51)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c+24))) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c + 51
	*(*int32)(unsafe.Add(a, uint32(c+32))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 72
	m.StepsLeft = b - 1
	ab = Fn698(m, aa, 8469454, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	d = Fn5200(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8460707, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if 2147483644 <= uint32(ah) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aj <= 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if al < 0 {
		goto j
	}
	m.StepsLeft = b - 1
	f = Fn5210(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32, int32))(m, f, ao)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	g = Fn4873(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	k = Fn4873(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	e = Fn4873(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	n = Fn4873(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn5214(m, g, d, f, az, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	u = k
	v = g
	w = aC
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if y == 0 {
		goto m
	}
	if K&1 != 0 {
		o = y
		goto c
	}
	A = y
n:
	N = base.I32_div_s(A, int32(2))
	o = N + (A - N<<1)
c:
	B = 1
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aF = base.I32_div_u_s(o-B, O)
	P = aF + B
	m.StepsLeft = b - 1
	p = Fn4876(m, P, O, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	l = Fn4876(m, aH, 1, 4)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Q != 0 {
		goto o
	}
p:
	h = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h <= P {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if U != 0 {
		goto s
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if V != 0 {
		goto u
	}
v:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	W = aW + 4
	if W != 0 {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5211(m, d, f)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	i = Fn4873(m, X&-8+24)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Y = i + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if a4 == 1 {
		goto y
	}
	s = Y
	t = p
	H = o
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	J = a9
d:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(i+J+16))) = uint8(ba)
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
e:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if af&1 != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn668(m, 3, 8424552, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn668(m, 4, 8564782, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn668(m, 5, 8564229, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
l:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aE = aD ^ 106
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aE)
	x = 1
	u = u + x
	v = v + x
	w = w - x
	goto k
m:
	z = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	if K&1 != 0 {
		o = z
		goto c
	}
	L = z << 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = L
	A = L
	goto n
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	base.MemoryCopy(m, l, aJ, Q)
	goto p
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)+52))
	S = 16711935
	*(*int32)(unsafe.Add(a, uint32(l+R))) = base.I32_rotr(h, int32(24))&S | base.I32_rotr(h&S, int32(8))
	m.StepsLeft = b - 1
	Fn5215(m, e, d, f, g, l, R+4)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn5215(m, e, d, f, k, e, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if T != 0 {
		goto B
	}
C:
	C = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if C < aN {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if G != 0 {
		goto F
	}
G:
	h = h + 1
	goto q
B:
	base.MemoryCopy(m, n, e, T)
	goto C
E:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn5215(m, e, d, f, g, e, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	Fn5215(m, e, d, f, k, e, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	q = n
	D = aS
	E = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		C = C + 1
		goto D
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aV)
	F = 1
	q = q + F
	D = D - F
	E = E + F
	goto H
F:
	base.MemoryCopy(m, p+G*(h-1), n, G)
	goto G
s:
	base.MemoryFill(m, g, int32(0), U)
	goto t
u:
	base.MemoryFill(m, k, int32(0), V)
	goto v
w:
	base.MemoryFill(m, l, int32(0), W)
	goto x
y:
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r == 0 {
		J = r
		goto d
	}
	base.MemoryCopy(m, Y, p, r)
	J = r
	goto d
A:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a5)>>4))+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a6)
	I = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7&15)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(s+I))) = uint8(a8)
	s = s + 2
	t = t + I
	H = H - I
	goto z
}
func Fn5368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ae, c, j, d, w, af, ag, x, ah, y, ai, aj, ak, al, am int32
	var an, q, z, ao, A, B, C, D, E, ap, aq, F, G, ar, as, at int32
	var H, I, k, r, e, au, av, aw, ax, ay, J, az, K, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, f, g, aJ, L, N, s, t, O, P, aK int32
	var aL, Q, l, R, n, S, aM, aN, aO, aP, aQ, aR, T, aS, aT, o int32
	var aU, aV, p, aW, U, V, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, W, ba, X, bb, bc, bd, be, h, Y, bf, bg, u, v int32
	var Z, bh, bi, bj, aa, ab, ac, ad, bk int32
	var bl, bm int64
	_, _, _, _ = am, aG, aO, a6
	i = 0
	ae = m.G0
	c = ae - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == i {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&64 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 76
	m.StepsLeft = b - 1
	ar = Fn698(m, q, 8469512, c+32)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = at
	I = i
	k = 0
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if H&16 != 0 {
		goto n
	}
	if r == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	f = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == g {
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aJ&1 != 0 {
		goto p
	}
	Q = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(l == g)
	if l == g {
		n = R
		goto e
	}
	if l != 0 {
		Q = l
		goto q
	}
	n = R
e:
	S = n
r:
	if S != 0 {
		goto h
	}
	if l2 == 0 {
		goto s
	}
t:
	aN = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	aO = Fn498(m, aN, 8455420, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
j:
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	if w != 0 {
		goto u
	}
v:
	x = 0
	m.StepsLeft = b - 1
	Fn4371(m, x, 8410174, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	af = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ag = *(*int32)(unsafe.Add(a, _consts[87]))
	if af == ag {
		goto b
	}
	goto v
a:
	m.StepsLeft = b
	return
k:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	al = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	am = Fn519(m, al, 0, 8572858, c+48)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn661(m, aa, ab, 0, ac, ad)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
l:
	if q == 0 {
		goto w
	}
	B = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 8 {
		goto x
	}
	D = B
y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	E = q - 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ap&8 != 0 {
		goto z
	}
	F = 0
A:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = F
	if E != 0 {
		goto B
	}
	G = 0
C:
	H = y
	I = E
	k = G
	goto m
w:
	z = 1
	m.StepsLeft = b - 1
	Fn660(m, z, -1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 0
	aa = z
	ab = A
	ac = A
	ad = i
	goto i
x:
	if C == 1 {
		D = 0
		goto y
	}
	aa = 9
	ab = 1
	ac = 19
	ad = B
	goto i
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = aq
	goto A
B:
	G = l0 - -64
	goto C
c:
	m.StepsLeft = b - 1
	a8 = Fn5309(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if W != 0 {
		goto D
	}
	X = 0
E:
	bb = *(*int32)(unsafe.Add(a, uint32(j-12)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn3107(m, a8, X, bb, c+56, I, k, bc, 0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if be != 10 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y - 1
	u = *(*int32)(unsafe.Add(a, uint32(c)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Z
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	if Z&65280 == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bi + 1
d:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bj
	bm = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bm
	goto b
n:
	if r == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8439063, c+16)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J&64 != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	K = az - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto f
	}
	if J&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	aB = *(*int32)(unsafe.Add(a, _consts[47]))
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	goto c
G:
	m.StepsLeft = b - 1
	Fn6405(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
o:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC
	aF = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	aG = Fn519(m, aF, 0, 8410231, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
h:
	aQ = *(*int32)(unsafe.Add(a, _consts[88]))
	if f != aQ {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j-24))))
	if aR == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j-32)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if T == aT {
		goto c
	}
	o = T + 48
	aU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	p = aV + 48
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	U = 8388608
	V = aW & U
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if V != aX&U {
		goto g
	}
	if V != 0 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if a2 == a3 {
		goto c
	}
g:
	if l2 == 0 {
		goto I
	}
J:
	a5 = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	a6 = Fn498(m, a5, 8482105, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
p:
	L = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if L == 0 {
		goto K
	}
	N = L + 1
	s = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = N - 1
	O = 0
	P = base.B2i32(t != O)
	if t == O {
		n = P
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+288))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+s)))
	if aL != g {
		N = t
		s = s + 4
		goto L
	}
	n = P
	goto e
K:
	S = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto t
H:
	aY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aY != aZ {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a0 == a1 {
		goto c
	}
	goto g
I:
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto J
D:
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	X = ba
	goto E
F:
	bl = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bl
	m.StepsLeft = b - 1
	Fn4869(m, h)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5436(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, c, bI, bJ, bK, U, f, aD, bL, bM, aE, bN, aF, o, aG, bO int32
	var bP, V, W, bQ, aH, X, aI, C, D, bR, aJ, bS, bT, aK, Y, aL int32
	var Z, aa, ab, bU, bV, bW, bX, bY, aM, bZ, b0, aN, b1, p, aO, b2 int32
	var b3, ac, ad, b4, aP, ae, aQ, E, F, b5, aR, b6, b7, aS, af, aT int32
	var ag, aU, b8, b9, ah, aV, G, aW, g, l, H, ca, aX, I, ai, J int32
	var cb, aY, K, aj, L, cc, ak, N, al, O, cd, aZ, a0, q, r, A int32
	var ce, P, am, cf, a1, a2, a3, a4, an, a5, ao, v, w, Q, a6, cg int32
	var a7, a8, x, ch, y, e, ci, a9, cj, ck, cl, h, cm, cn, co, cp int32
	var cq, cr, cs, ba, ct, cu, cv, bb, cw, bc, s, d, cx, bd, be, ap int32
	var aq, bf, bg, cy, cz, bh, R, bi, S, bj, bk, ar, cA, cB, bl, t int32
	var bm, cC, cD, cE, cF, cG, cH, cI, bn, bo, i, as, B, j, bp, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, n, bq, z, cR, br, at, cS, bs, au int32
	var cT, bt, av, cU, bu, aw, cV, bv, ax, cW, bw, bx, cX, ay, by, cY int32
	var bz, bA, T, cZ, az, c0, c1, aA, aB, c2, c3, k, c4, bB, c5, c6 int32
	var c7, c8, bC, c9, bD, aC, da, db, bE, u, bF, bG, dc, dd, de, df int32
	var dg, dh, di, dj, dk int32
	_, _, _, _, _, _ = bO, b2, cp, cG, de, dj
	bH = m.G0
	c = bH - 80
	m.G0 = c
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 76
	m.StepsLeft = b - 1
	bJ = Fn698(m, bI, 8532791, c - -64)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if f == 0 {
		goto A
	}
	aF = f + 88
	o = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aG == 0 {
		goto B
	}
	V = aG
C:
	W = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(W+(bQ|V)<<2)))
	if aH == -1 {
		goto h
	}
	X = aH + W
	aI = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aI == o {
		Z = X
		goto i
	}
	C = X
	D = aI
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if base.B2i32(D == 0)|base.B2i32(bR != V) != 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aJ != bS {
		goto j
	}
	m.StepsLeft = b - 1
	bT = Fn6380(m, D+16, o+16, aJ)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		Z = C
		goto i
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aK == -1 {
		goto h
	}
	Y = aK + W
	aL = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if aL != o {
		C = Y
		D = aL
		goto D
	}
	Z = Y
i:
	aa = Z
E:
	if aa == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if bU&4 != 0 {
		goto F
	}
G:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn5437(m, f, bW, ab, l1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
A:
	aD = *(*int32)(unsafe.Add(a, _consts[47]))
	if aD != 0 {
		goto H
	}
I:
	aE = 0
	m.StepsLeft = b - 1
	Fn4371(m, aE, 8410174, aE)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
H:
	bL = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	bM = *(*int32)(unsafe.Add(a, _consts[87]))
	if bL == bM {
		goto b
	}
	goto I
k:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(U-24))))
	if bY == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(U-32)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	m.StepsLeft = b - 1
	aN = m.T0[b0].(func(*base.Module, int32) int32)(m, aM)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aO == 0 {
		goto J
	}
	ac = aO
K:
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ad+(b4|ac)<<2)))
	if aP == -1 {
		goto m
	}
	ae = aP + ad
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if aQ == p {
		ag = ae
		goto n
	}
	E = ae
	F = aQ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if base.B2i32(F == 0)|base.B2i32(b5 != ac) != 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aR != b6 {
		goto o
	}
	m.StepsLeft = b - 1
	b7 = Fn6380(m, F+16, p+16, aR)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		ag = E
		goto n
	}
o:
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aS == -1 {
		goto m
	}
	af = aS + ad
	aT = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if aT != p {
		E = af
		F = aT
		goto L
	}
	ag = af
n:
	aU = ag
M:
	if aU == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	Fn5437(m, f, b8, 0, l1)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
B:
	m.StepsLeft = b - 1
	bO = Fn4386(m, o)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	V = bP
	goto C
h:
	aa = 0
	goto E
F:
	bV = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if bV != f {
		goto k
	}
	goto G
l:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if uint32(aV) < 2 {
		goto e
	}
	G = ah + 16
	aW = G + aV
	g = G
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aW-2) < uint32(g) {
		goto e
	}
	l = aW - 1 - g
	H = 0
	if base.B2i32(g&3 == H)|base.B2i32(l == H) == H {
		goto O
	}
	q = g
	r = l
	A = base.B2i32(l != H)
d:
	if A == 0 {
		goto p
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(58 == ce)|base.B2i32(uint32(r) < 4) == 0 {
		goto P
	}
	a5 = q
	ao = r
Q:
	if ao == 0 {
		goto p
	}
	v = a5
	w = ao
c:
	Q = v
	a6 = w
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 58 == cg {
		goto S
	}
	a7 = 1
	a8 = a6 - a7
	if a8 != 0 {
		Q = Q + a7
		a6 = a8
		goto R
	}
p:
	x = 0
T:
	if x == 0 {
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if ch != 58 {
		g = x + 1
		goto N
	}
	y = x - G
	m.StepsLeft = b - 1
	e = Fn4873(m, y&-8+24)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	a9 = e + 16
	if y != 0 {
		goto U
	}
V:
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(y+a9))) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	m.StepsLeft = b - 1
	h = Fn3112(m, e)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if h == 0 {
		goto W
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cu&64 != 0 {
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = cv - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
q:
	bc = 2
	s = x + bc
	d = cl - y - bc
	if f == h {
		goto r
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if cx&1 != 0 {
		goto X
	}
	bh = f
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = base.B2i32(R == h)
	if R == h {
		S = bi
		goto f
	}
	if R != 0 {
		bh = R
		goto Y
	}
	S = bi
f:
	bj = S
Z:
	if bj != 0 {
		goto r
	}
	bk = d & -8
	ar = bk + 24
	if 32769 <= uint32(ar) {
		goto aa
	}
	bl = c - (bk+39)&-16
	m.G0 = bl
	t = bl
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	bm = t + 16
	if d != 0 {
		goto ac
	}
ad:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(d+bm))) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cD
	cF = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	cG = Fn519(m, cF, -1, 8529814, c+48)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if uint32(ar) < 32769 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, t)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
J:
	m.StepsLeft = b - 1
	b2 = Fn4386(m, p)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = b3
	goto K
m:
	aU = 0
	goto M
e:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	di = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	dj = Fn519(m, di, 0, 8400201, c)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
O:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ca == 58 {
		goto ae
	}
	aX = 1
	I = l - aX
	ai = 0
	J = g + aX
	if base.B2i32(J&3 == ai)|base.B2i32(I == ai) != 0 {
		q = J
		r = I
		A = base.B2i32(I != ai)
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cb == 58 {
		v = J
		w = I
		goto c
	}
	aY = 2
	K = l - aY
	aj = 0
	L = g + aY
	if base.B2i32(L&3 == aj)|base.B2i32(K == aj) != 0 {
		q = L
		r = K
		A = base.B2i32(K != aj)
		goto d
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cc == 58 {
		v = L
		w = K
		goto c
	}
	ak = 3
	N = l - ak
	al = 0
	O = g + ak
	if base.B2i32(O&ak == al)|base.B2i32(N == al) != 0 {
		q = O
		r = N
		A = base.B2i32(N != al)
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cd == 58 {
		v = O
		w = N
		goto c
	}
	aZ = 4
	a0 = l - aZ
	q = g + aZ
	r = a0
	A = base.B2i32(a0 != 0)
	goto d
ae:
	v = g
	w = l
	goto c
P:
	P = q
	am = r
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	a1 = cf ^ 976894522
	a2 = -2139062144
	if (16843008-a1|a1)&a2 != a2 {
		v = P
		w = am
		goto c
	}
	a3 = 4
	a4 = P + a3
	an = am - a3
	if 3 < uint32(an) {
		P = a4
		am = an
		goto af
	}
	a5 = a4
	ao = an
	goto Q
S:
	x = Q
	goto T
U:
	base.MemoryCopy(m, a9, G, y)
	goto V
W:
	cn = *(*int32)(unsafe.Add(a, _consts[47]))
	if cn == 0 {
		goto ag
	}
ah:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cr&64 != 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = cs - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	co = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	cp = Fn519(m, co, -1, 8400389, c+16)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ah
r:
	bn = h + 88
	bo = 0
	i = 5381
	as = bo
	B = bo
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = s + as
	bp = d + B
	if 8 <= uint32(bp) {
		goto aj
	}
	z = s - B
	switch bp - 1 {
	case 0:
		goto ak
	case 1:
		bv = i
		ax = z
		goto s
	case 2:
		goto al
	case 3:
		bt = i
		av = z
		goto t
	case 4:
		goto am
	case 5:
		br = i
		at = z
		goto u
	case 6:
		goto an
	default:
		ay = i
	}
ao:
	by = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bz = by + (cY|ay)<<2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA == -1 {
		goto aq
	}
	T = bA + by
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cZ != ay|-2147483648 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if az == 0 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if c0 != d {
		goto g
	}
	m.StepsLeft = b - 1
	c1 = Fn6380(m, az+16, s, d)
	a = m.M
	b = m.StepsLeft
	if c1 == 0 {
		aA = T
		goto v
	}
g:
	bz = T + 12
	goto ap
X:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if bd == 0 {
		goto ar
	}
	be = bd + 1
	ap = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = be - 1
	bf = 0
	bg = base.B2i32(aq != bf)
	if aq == bf {
		S = bg
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+288))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+ap)))
	if cz != h {
		be = aq
		ap = ap + 4
		goto as
	}
	S = bg
	goto f
ar:
	bj = 0
	goto Z
aa:
	m.StepsLeft = b - 1
	cA = Fn4873(m, ar)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	t = cA
	goto ab
ac:
	base.MemoryCopy(m, bm, s, d)
	goto ad
w:
	bD = d & -8
	aC = bD + 24
	if 32769 <= uint32(aC) {
		goto at
	}
	bE = c - (bD+39)&-16
	m.G0 = bE
	u = bE
au:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	bF = u + 16
	if d != 0 {
		goto av
	}
aw:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(d+bF))) = uint8(bG)
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	dd = *(*int32)(unsafe.Add(a, _consts[87]))
	m.StepsLeft = b - 1
	de = Fn519(m, dd, bG, 8400201, c+32)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if uint32(aC) < 32769 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, u)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto b
ax:
	if aA == 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if c2&4 != 0 {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	k = Fn4873(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	bB = k + 16
	if d != 0 {
		goto aA
	}
aB:
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d+bB))) = uint8(c5)
	m.StepsLeft = b - 1
	Fn5437(m, h, k, aB, l1)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if c7&64 != 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	bC = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, k)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
aj:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(j+7))))
	cK = int32(*(*int8)(unsafe.Add(a, uint32(j+6))))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(j+5))))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(j+4))))
	cN = int32(*(*int8)(unsafe.Add(a, uint32(j+3))))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(j+2))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(j+1))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	n = 33
	bq = 8
	i = cJ + (cK+(cL+(cM+(cN+(cO+(cP+(cQ+i*n)*n)*n)*n)*n)*n)*n)*n
	as = as + bq
	B = B - bq
	goto ai
x:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	ay = cX + bw*33
	goto ao
s:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	bw = cW + bv*33
	bx = ax + 1
	goto x
y:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bv = cV + bu*33
	ax = aw + 1
	goto s
t:
	cU = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bu = cU + bt*33
	aw = av + 1
	goto y
z:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bt = cT + bs*33
	av = au + 1
	goto t
u:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bs = cS + br*33
	au = at + 1
	goto z
an:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	br = cR + i*33
	at = s - B + 1
	goto u
ak:
	bw = i
	bx = z
	goto x
al:
	bu = i
	aw = z
	goto y
am:
	bs = i
	au = z
	goto z
v:
	goto ax
aq:
	aA = 0
	goto v
ay:
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if c3 != h {
		goto w
	}
	goto az
aA:
	base.MemoryCopy(m, bB, s, d)
	goto aB
at:
	m.StepsLeft = b - 1
	da = Fn4873(m, aC)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	u = da
	goto au
av:
	base.MemoryCopy(m, bF, s, d)
	goto aw
}
func Fn5502(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, t, k, A, ag, ah, B, ai, C, aj, ak, D, al, am, an int32
	var ao, ap, aq, E, g, ar, as, F, at, G, au, av, h, aw, ax, H int32
	var ay, I, az, aA, o, aB, d, aC, e, aD, aE, aF, aG, aH, f, aI int32
	var aJ, J, aK, K, aL, aM, L, aN, aO, aP, N, aQ, i, aR, aS, u int32
	var aT, aU, O, aV, p, aW, l, aX, P, aY, aZ, a0, v, a1, a2, Q int32
	var a3, w, a4, x, q, R, n, a5, S, T, y, z, U, V, a6, a7 int32
	var W, r, X, s, Y, j, a8, a9, Z, ba, aa, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, ab, ac, ad, ae, bl int32
	var bm, bn, bo int64
	_, _, _ = aG, bd, bj
	af = m.G0
	c = af - 80
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if k == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C == 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if aj&16 == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	m.StepsLeft = b - 1
	al = Fn693(m, ak, 8389056, c - -64)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	h = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8504337, c+48)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if H&64 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto d
	}
	if H&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	aA = *(*int32)(unsafe.Add(a, _consts[47]))
	if aA != 0 {
		goto b
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(t-12)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aC = m.G0
	e = aC - 32
	m.G0 = e
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if aD&16 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aE = Fn703(m, o)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto j
	}
c:
	m.G0 = e + 32
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
p:
	A = *(*int32)(unsafe.Add(a, _consts[47]))
	if A != 0 {
		goto s
	}
t:
	B = 0
	m.StepsLeft = b - 1
	Fn4371(m, B, 8410174, B)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	ag = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ah = *(*int32)(unsafe.Add(a, _consts[87]))
	if ag == ah {
		goto b
	}
	goto t
a:
	m.StepsLeft = b
	return
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a2 != 2 {
		goto u
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a4 != 8 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(x)+16))
	R = t - 12
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	if q == n {
		goto k
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if a5&1 != 0 {
		goto w
	}
	W = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(r == n)
	if r == n {
		s = X
		goto e
	}
	if r != 0 {
		W = r
		goto x
	}
	s = X
e:
	Y = s
y:
	if Y != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	j = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8505265, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Z&64 != 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = ba - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto f
	}
	if Z&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4827(m, j)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
f:
	bc = *(*int32)(unsafe.Add(a, _consts[47]))
	if bc != 0 {
		goto b
	}
k:
	bd = 11295652
	be = *(*int32)(unsafe.Add(a, _consts[89]))
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, _consts[89])) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, bg, l0 - -64, k+8)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = be
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 72
	m.StepsLeft = b - 1
	ao = Fn698(m, an, 8388948, c+32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if base.B2i32(E == 1)|base.B2i32(E == 8) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	g = Fn3094(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4365(m, 8192, 8504388, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F&64 != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	G = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto g
	}
	if F&128 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	av = *(*int32)(unsafe.Add(a, _consts[47]))
	if av == 0 {
		goto i
	}
	goto b
A:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
r:
	m.StepsLeft = b - 1
	Fn6405(m, h)
	a = m.M
	b = m.StepsLeft
	goto d
j:
	aG = 11295652
	aH = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = o
	m.StepsLeft = b - 1
	f = Fn4332(m, o, aB, 1, e+12)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = aH
	if f == 0 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aJ != 0 {
		goto B
	}
C:
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if aL&33554431 == 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aM
	bm = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bm
	L = e + 16
	m.StepsLeft = b - 1
	aN = Fn3138(m, K, L, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		i = L
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aP == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ - 1
	goto c
B:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aK + 1
	goto C
l:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aR == 0 {
		v = f
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aS == 10 {
		goto E
	}
	p = f
F:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	bn = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = bn
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	P = aX - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P == 0 {
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aZ&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4530(m, l)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
D:
	i = d
	goto l
n:
	goto c
m:
	bo = *(*int64)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(v))) = bo
	goto n
E:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aT != 0 {
		goto H
	}
	O = u + 8
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if aV == 0 {
		v = O
		goto m
	}
	p = O
	goto F
H:
	m.StepsLeft = b - 1
	Fn3175(m, f, i, 2, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
G:
	m.StepsLeft = b - 1
	Fn4546(m, l)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn661(m, ab, ae, 0, ac, ad)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
u:
	Q = 2
	m.StepsLeft = b - 1
	Fn660(m, Q, Q)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	w = 0
	ab = 1
	ac = w
	ad = w
	ae = w
	goto o
v:
	ab = 9
	ac = 18
	ad = l0 + 48
	ae = 1
	goto o
w:
	S = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if S == 0 {
		goto I
	}
	T = S + 1
	y = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = T - 1
	U = 0
	V = base.B2i32(z != U)
	if z == U {
		s = V
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+288))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+y)))
	if a7 != n {
		T = z
		y = y + 4
		goto J
	}
	s = V
	goto e
I:
	Y = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn6405(m, j)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn5731(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, i, ab, ac, f, ad, v, ae, s, w, j, t, af, x, ag, l int32
	var ah, ai, aj, ak, n, al, am, an, ao, e, ap, y, aq, ar, d, as int32
	var o, at, c, au, h, av, aw, ax, ay, az, z, aA, A, aB, B, aC int32
	var C, aD, D, E, aE, aF, aG, aH, aI, aJ, F, k, aK, aL, aM, aN int32
	var aO, aP, p, aQ, G, aR, aS, aT, H, aU, aV, aW, aX, I, aY, aZ int32
	var a0, a1, a2, J, a3, a4, a5, a6, K, a7, L, N, a8, a9, u, ba int32
	var bb, q, bc, bd, be, bf, g, bg, bh, r, bi, O, bj, P, bk, bl int32
	var bm, Q, bn, bo, R, bp, bq, S, br, bs, T, U, bt, V, bu, bv int32
	var W, bw, X, bx, Y, by, bz, Z, bA int32
	aa = m.G0
	i = aa - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(f-48)))
	if ad == -1 {
		goto n
	}
	s = f - 80
	w = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if w == 0 {
		goto o
	}
	j = f - 88
	t = f - 40
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if af&1 != 0 {
		goto p
	}
	switch w - 6 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	m.StepsLeft = b - 1
	an = Fn4570(m, j)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	e = an
d:
	ap = *(*int32)(unsafe.Add(a, _consts[47]))
	if ap != 0 {
		goto c
	}
	y = f - 24
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	switch aq {
	case 0, 5:
		goto s
	case 1, 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	default:
	}
f:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bw&2 != 0 {
		goto w
	}
x:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if by&64 != 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = bz - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
c:
	m.G0 = i + 32
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
n:
	v = 0
	m.StepsLeft = b - 1
	Fn4371(m, v, 8508962, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	x = f - 72
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+-64))))
	if ag == 6 {
		goto y
	}
	m.StepsLeft = b - 1
	aj = Fn4570(m, x)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	e = aj
	goto d
y:
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ah&64 != 0 {
		e = l
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	e = l
	goto d
q:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if al&64 != 0 {
		e = n
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	e = n
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	u = Fn778(m, a8, a9, 8405968, 11, 1, i+8)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bb == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	be = Fn4567(m, u)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	g = be
k:
	bg = *(*int32)(unsafe.Add(a, uint32(f-32)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	r = Fn4989(m, bg, e, e+16, bh, g, -1, i+28)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if r == 0 {
		goto A
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bo&1 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4547(m, j)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	bs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bs&64 != 0 {
		goto C
	}
	T = 262
D:
	*(*int32)(unsafe.Add(a, uint32(s))) = T
E:
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U&64 != 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	V = bt - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto g
	}
	if U&128 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
g:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if bv != 0 {
		goto G
	}
	W = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto f
u:
	m.StepsLeft = b - 1
	Fn4547(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(f-32)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f-36)))
	m.StepsLeft = b - 1
	Fn5002(m, a4, e, j, -1, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	K = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if uint32(L) < uint32(K) {
		goto I
	}
	N = 3
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = L
	goto f
t:
	m.StepsLeft = b - 1
	Fn4547(m, j)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	aY = *(*int32)(unsafe.Add(a, uint32(f-32)))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f-36)))
	m.StepsLeft = b - 1
	Fn4977(m, aY, e, i+8, j, base.B2i32(aZ == 2), a0, I)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < a2 {
		goto K
	}
	J = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto f
s:
	ar = *(*int32)(unsafe.Add(a, uint32(f-32)))
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = m.G0
	o = as - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	at = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if at != 0 {
		goto h
	}
	c = o + 12
	if 0|c == 0 {
		goto M
	}
	if d == 0 {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if au != 1346589253 {
		goto O
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if h&1 == 0 {
		goto P
	}
	switch int32(4) {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	case 11:
		goto ab
	case 12:
		goto ac
	case 13:
		goto ad
	case 14:
		goto ae
	case 15:
		goto af
	case 16:
		goto ag
	case 17:
		goto ah
	case 18:
		goto ai
	case 19:
		goto aj
	case 20:
		goto ak
	case 21:
		goto al
	case 22:
		goto am
	case 23:
		goto an
	case 24:
		goto ao
	case 25:
		goto ap
	case 26:
		goto aq
	default:
		F = -34
	}
ar:
	k = F
e:
	if k < 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 32 < uint32(aK+1) {
		goto h
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[91]))
	p = aM
as:
	m.G0 = o + 16
	if p == 0 {
		goto at
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = 0
	aR = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	aS = Fn4970(m, d, e+16, aQ, G, G, p, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if 0 <= aS {
		goto au
	}
	H = 2
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	aU = *(*int32)(unsafe.Add(a, _consts[91]))
	if aU != p {
		goto aw
	}
	aW = 0
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(aW)
ax:
	goto f
h:
	aN = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	aO = Fn4966(m, d, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	p = aO
	goto as
M:
	k = 4
	goto e
N:
	k = -51
	goto e
O:
	k = -31
	goto e
P:
	k = -32
	goto e
i:
	k = -55
	goto e
a:
	F = 0
	goto ar
am:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	goto a
ak:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 112
	goto a
ah:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	goto a
ai:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	goto a
ag:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+102)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	goto a
af:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+100)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	goto a
ae:
	E = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == -1 {
		goto i
	}
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>13) & 1
	goto a
ab:
	if h&128 != 0 {
		goto ay
	}
	D = 0
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>7) & 1
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>10) & 1
	goto a
ap:
	C = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == -1 {
		goto i
	}
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>11) & 1
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>22) & 1
	goto a
ao:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC<<3 + 88
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = (d + 20) & (h << 25 >> 31)
	goto a
V:
	if h&16 != 0 {
		goto aA
	}
	B = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	goto a
W:
	if h&16 != 0 {
		goto aC
	}
	A = int32(uint32(h)>>8) & 2
aD:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	goto a
al:
	z = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != -1 {
		goto a
	}
	goto i
U:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	goto a
T:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	goto a
S:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	goto a
R:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	goto a
Q:
	av = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	goto a
aC:
	A = 1
	goto aD
aA:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+88))
	B = aB
	goto aB
ay:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+92))
	D = aD
	goto az
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
au:
	H = 3
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4967(m, p)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto ax
K:
	J = 3
	goto L
I:
	N = K
	goto J
z:
	q = *(*int32)(unsafe.Add(a, uint32(u)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bc&64 != 0 {
		g = q
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bd + 1
	g = q
	goto k
A:
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if O&64 != 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	P = bj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto j
	}
	if O&128 != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn4827(m, g)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
j:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bl&64 != 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bm - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
aE:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto j
B:
	R = f - 72
	m.StepsLeft = b - 1
	Fn4547(m, R)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	bq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bq&64 != 0 {
		goto aF
	}
	S = 262
aG:
	*(*int32)(unsafe.Add(a, uint32(f+-64))) = S
	goto E
aF:
	S = 6
	goto aG
C:
	T = 6
	goto D
F:
	m.StepsLeft = b - 1
	Fn6405(m, g)
	a = m.M
	b = m.StepsLeft
	goto g
G:
	W = 3
	goto H
w:
	X = 3
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bx == X {
		goto aH
	}
	Y = X
aI:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	goto x
aH:
	Y = 2
	goto aI
}
func Fn6130(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn6127(m, c, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, _consts[95]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn6127(m, j, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, _consts[96]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	Fn6127(m, o, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, _consts[97]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	Fn6127(m, s, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, _consts[98]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	Fn6127(m, w, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, _consts[99]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	Fn6127(m, A, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, _consts[100]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	Fn6127(m, E, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	Fn6127(m, I, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, _consts[102]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	Fn6127(m, N, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, _consts[103]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	Fn6127(m, R, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, _consts[104]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	Fn6127(m, V, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, _consts[105]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m.StepsLeft = b - 1
	Fn6127(m, Z, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, _consts[106]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.StepsLeft = b - 1
	Fn6127(m, ad, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, _consts[107]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	Fn6127(m, ah, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, _consts[108]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	Fn6127(m, al, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, _consts[109]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	Fn6127(m, ap, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, _consts[110]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.StepsLeft = b - 1
	Fn6127(m, at, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, _consts[111]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.StepsLeft = b - 1
	Fn6127(m, ax, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, _consts[112]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	Fn6127(m, aB, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, _consts[113]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.StepsLeft = b - 1
	Fn6127(m, aF, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, _consts[114]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.StepsLeft = b - 1
	Fn6127(m, aJ, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, _consts[115]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	m.StepsLeft = b - 1
	Fn6127(m, aN, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, _consts[116]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.StepsLeft = b - 1
	Fn6127(m, aR, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, _consts[117]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.StepsLeft = b - 1
	Fn6127(m, aV, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, _consts[118]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	Fn6127(m, aZ, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, _consts[119]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	m.StepsLeft = b - 1
	Fn6127(m, a3, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, _consts[120]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.StepsLeft = b - 1
	Fn6127(m, a7, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, _consts[121]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bb, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, _consts[122]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bf, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, _consts[123]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bj, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, _consts[124]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bn, bp)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, _consts[125]))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	m.StepsLeft = b - 1
	Fn6127(m, br, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, _consts[126]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bv, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, _consts[127]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bz, bB)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, _consts[128]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bD, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, _consts[129]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bH, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, _consts[130]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bL, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, _consts[131]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bP, bR)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, _consts[132]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bT, bV)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, _consts[133]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	m.StepsLeft = b - 1
	Fn6127(m, bX, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, _consts[134]))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	m.StepsLeft = b - 1
	Fn6127(m, b1, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, _consts[135]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	m.StepsLeft = b - 1
	Fn6127(m, b5, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, _consts[136]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	m.StepsLeft = b - 1
	Fn6127(m, b9, cb)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, _consts[137]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	m.StepsLeft = b - 1
	Fn6127(m, cd, cf)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, _consts[138]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	m.StepsLeft = b - 1
	Fn6127(m, ch, cj)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, _consts[139]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.StepsLeft = b - 1
	Fn6127(m, cl, cn)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, _consts[140]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	m.StepsLeft = b - 1
	Fn6127(m, cp, cr)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, _consts[141]))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	m.StepsLeft = b - 1
	Fn6127(m, ct, cv)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, _consts[142]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	m.StepsLeft = b - 1
	Fn6127(m, cx, cz)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, _consts[143]))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	m.StepsLeft = b - 1
	Fn6127(m, cB, cD)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, _consts[144]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	m.StepsLeft = b - 1
	Fn6127(m, cF, cH)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, _consts[145]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	m.StepsLeft = b - 1
	Fn6127(m, cJ, cL)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, _consts[146]))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	m.StepsLeft = b - 1
	Fn6127(m, cN, cP)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, _consts[147]))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	m.StepsLeft = b - 1
	Fn6127(m, cR, cT)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, _consts[148]))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	m.StepsLeft = b - 1
	Fn6127(m, cV, cX)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	e = m.ExcPending
	if e == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn6168(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, z, k, A, B, C, D, E, F, G, H, c, l, I, d int32
	var J, K, L, N, O, P, e, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, f, g, af, n, h, ag, ah, o, p, ai int32
	var q, r, i, aj, ak, al, am, an, ao, ap, aq, ar, j, as, at, au int32
	var s, t, av, u, aw, ax, ay, az, aA, aB, aC, aD, aE, v, aF, aG int32
	var aH, aI, w, aJ, aK, aL, aM, aN, aO, aP int32
	_, _, _, _, _, _ = B, E, Q, S, ak, aD
	x = 1
	*(*uint8)(unsafe.Add(b, _consts[149])) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(b, _consts[150])))
	if y != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, _consts[151])) = 2764
	*(*int32)(unsafe.Add(b, _consts[152])) = 2763
	*(*int32)(unsafe.Add(b, _consts[153])) = 2765
	m.StepsLeft = a - 1
	Fn1336(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[154]))
	if k != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn4467(m, 11295788)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 11202176
	F = *(*int32)(unsafe.Add(b, _consts[155]))
	m.StepsLeft = a - 1
	Fn6405(m, F)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[155])) = 0
	m.StepsLeft = a - 1
	Fn4467(m, 11202132)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1378(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 1024 {
		goto h
	}
	*(*int32)(unsafe.Add(b, _consts[156])) = 0
	K = *(*int32)(unsafe.Add(b, _consts[157]))
	m.StepsLeft = a - 1
	Fn6405(m, K)
	b = m.M
	a = m.StepsLeft
	L = *(*int32)(unsafe.Add(b, _consts[158]))
	m.StepsLeft = a - 1
	Fn4463(m, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, _consts[159]))
	m.StepsLeft = a - 1
	Fn4467(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(b, _consts[160])) = e
	*(*int32)(unsafe.Add(b, _consts[161])) = e
	Q = 11201160
	R = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	Fn6405(m, R)
	b = m.M
	a = m.StepsLeft
	S = 11201156
	T = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	Fn6405(m, T)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[80])) = e
	*(*int32)(unsafe.Add(b, _consts[79])) = e
	U = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	Fn4463(m, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	Fn6405(m, W)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn73(m, 11292156, 1721)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn72(m, 11292156)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, _consts[163]))
	m.StepsLeft = a - 1
	Fn6405(m, Z)
	b = m.M
	a = m.StepsLeft
	aa = *(*int32)(unsafe.Add(b, _consts[158]))
	m.StepsLeft = a - 1
	Fn6405(m, aa)
	b = m.M
	a = m.StepsLeft
	ab = *(*int32)(unsafe.Add(b, _consts[159]))
	m.StepsLeft = a - 1
	Fn6405(m, ab)
	b = m.M
	a = m.StepsLeft
	ac = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	Fn4463(m, ac)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, _consts[164]))
	m.StepsLeft = a - 1
	Fn6405(m, ae)
	b = m.M
	a = m.StepsLeft
	f = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 8 {
		goto b
	}
	n = f << 2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[165])))
	if h != 0 {
		goto k
	}
	f = f + 1
	goto i
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn4463(m, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 11292240
	C = *(*int32)(unsafe.Add(b, _consts[154]))
	m.StepsLeft = a - 1
	Fn6405(m, C)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[154])) = 0
	goto f
h:
	l = c << 2
	I = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[166])))
	d = I
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		*(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[166]))) = 0
		c = c + 1
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn6405(m, d)
	b = m.M
	a = m.StepsLeft
	d = J
	goto l
m:
	m.StepsLeft = a - 1
	Fn4463(m, 11200600)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[167]))
	if o != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(b, _consts[168]))
	if q != 0 {
		goto p
	}
q:
	r = *(*int32)(unsafe.Add(b, _consts[169]))
	if r != 0 {
		goto r
	}
s:
	i = 0
	*(*int32)(unsafe.Add(b, _consts[170])) = i
	*(*int32)(unsafe.Add(b, _consts[171])) = i
	*(*int32)(unsafe.Add(b, _consts[172])) = i
	m.StepsLeft = a - 1
	Fn4463(m, 11199636)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 11202188
	al = *(*int32)(unsafe.Add(b, _consts[173]))
	m.StepsLeft = a - 1
	Fn6405(m, al)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[173])) = 0
	am = *(*int32)(unsafe.Add(b, _consts[174]))
	if am != -1 {
		goto t
	}
u:
	ao = 0
	*(*uint8)(unsafe.Add(b, _consts[175])) = uint8(ao)
	m.StepsLeft = a - 1
	Fn4463(m, 11291900)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4463(m, 11203712)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4463(m, 11202192)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[176])) = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, _consts[177]))
	if j != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn314(m, 0, 1)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4463(m, 11207956)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[178]))
	if s != 0 {
		goto x
	}
y:
	t = *(*int32)(unsafe.Add(b, _consts[179]))
	if t != 0 {
		goto z
	}
A:
	m.StepsLeft = a - 1
	Fn6158(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, _consts[64]))
	m.StepsLeft = a - 1
	Fn4463(m, u)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6405(m, u)
	b = m.M
	a = m.StepsLeft
	ax = int32(*(*uint8)(unsafe.Add(b, _consts[180])))
	m.StepsLeft = a - 1
	Fn4893(m, ax, 1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[181])) = 501
	m.StepsLeft = a - 1
	Fn4463(m, 11203008)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4463(m, 11203052)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4463(m, 11203096)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4463(m, 11293496)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 11293492
	aE = *(*int32)(unsafe.Add(b, _consts[1]))
	m.StepsLeft = a - 1
	Fn6405(m, aE)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[1])) = 0
	v = *(*int32)(unsafe.Add(b, _consts[182]))
	if v != 0 {
		goto B
	}
C:
	aG = 0
	*(*uint8)(unsafe.Add(b, _consts[150])) = uint8(aG)
	aH = *(*int32)(unsafe.Add(b, _consts[183]))
	m.StepsLeft = a - 1
	Fn6405(m, aH)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn72(m, 11299020)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, _consts[184]))
	if w != 0 {
		goto D
	}
E:
	m.StepsLeft = a - 1
	Fn72(m, 11200156)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn72(m, 11200184)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn72(m, 11200212)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn72(m, 11200240)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn72(m, 11200268)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn72(m, 11200296)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn72(m, 11200324)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, _consts[185]))
	if g == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, _consts[185])) = af
	m.StepsLeft = a - 1
	Fn6405(m, g)
	b = m.M
	a = m.StepsLeft
	goto b
k:
	ag = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(n)+uint32(_consts[165]))) = ag
	m.StepsLeft = a - 1
	Fn6405(m, h)
	b = m.M
	a = m.StepsLeft
	goto j
n:
	m.StepsLeft = a - 1
	Fn6405(m, o)
	b = m.M
	a = m.StepsLeft
	p = 0
	*(*int32)(unsafe.Add(b, _consts[167])) = p
	*(*int32)(unsafe.Add(b, _consts[186])) = p
	ai = *(*int32)(unsafe.Add(b, _consts[170]))
	*(*int32)(unsafe.Add(b, _consts[2])) = ai<<2 - 1
	goto o
p:
	m.StepsLeft = a - 1
	Fn6405(m, q)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, _consts[168])) = 0
	goto q
r:
	m.StepsLeft = a - 1
	Fn6405(m, r)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[169])) = 0
	goto s
t:
	m.StepsLeft = a - 1
	Fn4463(m, 11293336)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[174])) = -1
	goto u
w:
	as = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, _consts[177])) = as
	m.StepsLeft = a - 1
	Fn6405(m, j)
	b = m.M
	a = m.StepsLeft
	goto v
x:
	m.StepsLeft = a - 1
	Fn6405(m, s)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[178])) = 0
	goto y
z:
	m.StepsLeft = a - 1
	Fn6405(m, t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[179])) = 0
	goto A
B:
	*(*int32)(unsafe.Add(b, _consts[182])) = 0
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module))(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = a - 1
	Fn6405(m, w)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[184])) = 0
	goto E
}
func Fn6305(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bX, en, c, eo, ep, eq, er, es, et, bY, W, bZ, X, b0, b1, Y int32
	var b2, q, a2, b3, a3, b4, b5, b6, a4, a5, b7, a6, b8, Z, b9, C int32
	var D, aa, eu, ev, ca, d, a7, cb, ab, cc, ac, cd, ce, ad, cf, r int32
	var a8, cg, a9, ch, ci, cj, ba, bb, ck, bc, cl, ae, cm, E, F, af int32
	var ew, ex, cn, e, bd, co, ag, cp, ah, cq, cr, ai, cs, s, be, ct int32
	var bf, cu, cv, cw, bg, bh, cx, bi, cy, aj, cz, G, H, ak, ey, ez int32
	var cA, f, bj, cB, al, cC, am, cD, cE, an, cF, t, bk, cG, bl, cH int32
	var cI, cJ, bm, bn, cK, bo, cL, ao, cM, I, J, ap, eA, eB, cN, g int32
	var bp, cO, aq, cP, ar, cQ, cR, as, cS, u, bq, cT, br, cU, cV, cW int32
	var bs, bt, cX, bu, cY, at, cZ, K, L, au, eC, eD, c0, h, bv, c1 int32
	var av, c2, aw, c3, c4, ax, c5, v, bw, c6, bx, c7, c8, c9, by, bz int32
	var da, bA, db, ay, dc, N, bB, az, eE, bC, p, aA, aB, aC, aD, aE int32
	var j, eF, aF, eG, aG, eH, dd, aH, eI, bD, w, de, df, dg, dh, bE int32
	var di, dj, dk, bF, dl, dm, eJ, O, P, eK, dn, k, eL, aI, eM, aJ int32
	var eN, do, aK, eO, bG, x, dp, dq, dr, ds, bH, dt, du, dv, bI, dw int32
	var dx, eP, Q, aL, dy, eQ, dz, l, eR, aM, eS, aN, eT, dA, aO, eU int32
	var bJ, y, dB, dC, dD, dE, bK, dF, dG, dH, bL, dI, dJ, eV, R, aP int32
	var dK, eW, dL, n, eX, aQ, eY, aR, eZ, dM, aS, e0, bM, z, dN, dO int32
	var dP, dQ, bN, dR, dS, dT, bO, dU, dV, e1, S, aT, dW, e2, dX, o int32
	var e3, aU, e4, aV, e5, dY, aW, e6, bP, A, dZ, d0, d1, d2, bQ, d3 int32
	var d4, d5, bR, d6, d7, e7, T, aX, d8, e8, d9, i, e9, aY, fa, aZ int32
	var fb, ea, a0, fc, bS, B, eb, ec, ed, ee, bT, ef, eg, eh, bU, ei int32
	var ej, fd, U, a1, fe, ek, el, bV, ff, bW, em, V int32
	var fg, fh, fi int64
	bX = 0
	en = m.G0
	c = en - 32
	m.G0 = c
	if 6 < uint32(l0) {
		V = bX
		goto n
	}
	if l0 == 6 {
		goto M
	}
	if l1 != 0 {
		goto N
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[187])))
	bW = ff
O:
	if bW != 0 {
		goto P
	}
	em = 8542104
Q:
	V = em
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return V
a:
	V = 0
	goto n
M:
	if l1 == 0 {
		goto R
	}
	fg = *(*int64)(unsafe.Add(a, _consts[188]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fg
	fh = *(*int64)(unsafe.Add(a, _consts[189]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(c))) = fi
	if l1&3 == 0 {
		q = l1
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bY == 0 {
		goto S
	}
	if bY != 59 {
		goto T
	}
	D = l1
A:
	aa = D - l1
	if aa <= 23 {
		goto U
	}
	d = l1
V:
	m.StepsLeft = b - 1
	a7 = Fn6304(m, 0, c)
	a = m.M
	b = m.StepsLeft
	if a7 == -1 {
		goto a
	}
	if d&3 == 0 {
		r = d
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cb == 0 {
		goto W
	}
	if cb != 59 {
		goto X
	}
	F = d
B:
	af = F - d
	if af <= 23 {
		goto Y
	}
	e = d
Z:
	m.StepsLeft = b - 1
	bd = Fn6304(m, 1, c)
	a = m.M
	b = m.StepsLeft
	if bd == -1 {
		goto a
	}
	if e&3 == 0 {
		s = e
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if co == 0 {
		goto aa
	}
	if co != 59 {
		goto ab
	}
	H = e
C:
	ak = H - e
	if ak <= 23 {
		goto ac
	}
	f = e
ad:
	m.StepsLeft = b - 1
	bj = Fn6304(m, 2, c)
	a = m.M
	b = m.StepsLeft
	if bj == -1 {
		goto a
	}
	if f&3 == 0 {
		t = f
		goto e
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cB == 0 {
		goto ae
	}
	if cB != 59 {
		goto af
	}
	J = f
D:
	ap = J - f
	if ap <= 23 {
		goto ag
	}
	g = f
ah:
	m.StepsLeft = b - 1
	bp = Fn6304(m, 3, c)
	a = m.M
	b = m.StepsLeft
	if bp == -1 {
		goto a
	}
	if g&3 == 0 {
		u = g
		goto f
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cO == 0 {
		goto ai
	}
	if cO != 59 {
		goto aj
	}
	L = g
E:
	au = L - g
	if au <= 23 {
		goto ak
	}
	h = g
al:
	m.StepsLeft = b - 1
	bv = Fn6304(m, 4, c)
	a = m.M
	b = m.StepsLeft
	if bv == -1 {
		goto a
	}
	if h&3 == 0 {
		v = h
		goto g
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c1 == 0 {
		goto am
	}
	if c1 != 59 {
		goto an
	}
	bB = h
F:
	az = bB - h
	if az <= 23 {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	bC = Fn6304(m, 5, c)
	a = m.M
	b = m.StepsLeft
	if bC == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[191])) = bC
	*(*int32)(unsafe.Add(a, _consts[192])) = bv
	*(*int32)(unsafe.Add(a, _consts[193])) = bp
	*(*int32)(unsafe.Add(a, _consts[194])) = bj
	*(*int32)(unsafe.Add(a, _consts[195])) = bd
	*(*int32)(unsafe.Add(a, _consts[187])) = a7
	p = a7
	aA = bC
	aB = bv
	aC = bd
	aD = bp
	aE = bj
aq:
	if p != 0 {
		goto ar
	}
	j = 8542104
as:
	if j&3 == 0 {
		w = j
		goto o
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eF == 0 {
		goto at
	}
	aF = j + 1
	if aF&3 == 0 {
		w = aF
		goto o
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eG == 0 {
		O = aF
		goto p
	}
	aG = j + 2
	if aG&3 == 0 {
		w = aG
		goto o
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if eH == 0 {
		O = aG
		goto p
	}
	dd = 3
	aH = j + dd
	if aH&dd == 0 {
		w = aH
		goto o
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eI == 0 {
		O = aH
		goto p
	}
	bD = j + 4
	if bD&3 != 0 {
		O = bD
		goto p
	}
	w = bD
o:
	de = w - 5
	df = w - 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = 4
	dh = de + dg
	bE = df + dg
	di = *(*int32)(unsafe.Add(a, uint32(bE)))
	dj = -2139062144
	if (16843008-di|di)&dj == dj {
		de = dh
		df = bE
		goto au
	}
	dk = dh
	bF = bE
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = 1
	dm = dk + dl
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if eJ != 0 {
		dk = dm
		bF = bF + dl
		goto av
	}
	O = dm
p:
	P = O - j
aw:
	if P != 0 {
		goto ax
	}
ay:
	eK = 59
	*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[196]))) = uint8(eK)
	dn = P + 28076769
	if aC != 0 {
		goto az
	}
	k = 8542104
aA:
	if k&3 == 0 {
		x = k
		goto q
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if eL == 0 {
		goto aB
	}
	aI = k + 1
	if aI&3 == 0 {
		x = aI
		goto q
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if eM == 0 {
		Q = aI
		goto r
	}
	aJ = k + 2
	if aJ&3 == 0 {
		x = aJ
		goto q
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if eN == 0 {
		Q = aJ
		goto r
	}
	do = 3
	aK = k + do
	if aK&do == 0 {
		x = aK
		goto q
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if eO == 0 {
		Q = aK
		goto r
	}
	bG = k + 4
	if bG&3 != 0 {
		Q = bG
		goto r
	}
	x = bG
q:
	dp = x - 5
	dq = x - 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = 4
	ds = dp + dr
	bH = dq + dr
	dt = *(*int32)(unsafe.Add(a, uint32(bH)))
	du = -2139062144
	if (16843008-dt|dt)&du == du {
		dp = ds
		dq = bH
		goto aC
	}
	dv = ds
	bI = bH
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = 1
	dx = dv + dw
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if eP != 0 {
		dv = dx
		bI = bI + dw
		goto aD
	}
	Q = dx
r:
	aL = Q - k
aE:
	if aL != 0 {
		goto aF
	}
aG:
	dy = dn + aL
	eQ = 59
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(eQ)
	dz = dy + 1
	if aE != 0 {
		goto aH
	}
	l = 8542104
aI:
	if l&3 == 0 {
		y = l
		goto s
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if eR == 0 {
		goto aJ
	}
	aM = l + 1
	if aM&3 == 0 {
		y = aM
		goto s
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if eS == 0 {
		R = aM
		goto t
	}
	aN = l + 2
	if aN&3 == 0 {
		y = aN
		goto s
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if eT == 0 {
		R = aN
		goto t
	}
	dA = 3
	aO = l + dA
	if aO&dA == 0 {
		y = aO
		goto s
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if eU == 0 {
		R = aO
		goto t
	}
	bJ = l + 4
	if bJ&3 != 0 {
		R = bJ
		goto t
	}
	y = bJ
s:
	dB = y - 5
	dC = y - 4
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = 4
	dE = dB + dD
	bK = dC + dD
	dF = *(*int32)(unsafe.Add(a, uint32(bK)))
	dG = -2139062144
	if (16843008-dF|dF)&dG == dG {
		dB = dE
		dC = bK
		goto aK
	}
	dH = dE
	bL = bK
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = 1
	dJ = dH + dI
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if eV != 0 {
		dH = dJ
		bL = bL + dI
		goto aL
	}
	R = dJ
t:
	aP = R - l
aM:
	if aP != 0 {
		goto aN
	}
aO:
	dK = dz + aP
	eW = 59
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(eW)
	dL = dK + 1
	if aD != 0 {
		goto aP
	}
	n = 8542104
aQ:
	if n&3 == 0 {
		z = n
		goto u
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if eX == 0 {
		goto aR
	}
	aQ = n + 1
	if aQ&3 == 0 {
		z = aQ
		goto u
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if eY == 0 {
		S = aQ
		goto v
	}
	aR = n + 2
	if aR&3 == 0 {
		z = aR
		goto u
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if eZ == 0 {
		S = aR
		goto v
	}
	dM = 3
	aS = n + dM
	if aS&dM == 0 {
		z = aS
		goto u
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if e0 == 0 {
		S = aS
		goto v
	}
	bM = n + 4
	if bM&3 != 0 {
		S = bM
		goto v
	}
	z = bM
u:
	dN = z - 5
	dO = z - 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = 4
	dQ = dN + dP
	bN = dO + dP
	dR = *(*int32)(unsafe.Add(a, uint32(bN)))
	dS = -2139062144
	if (16843008-dR|dR)&dS == dS {
		dN = dQ
		dO = bN
		goto aS
	}
	dT = dQ
	bO = bN
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = 1
	dV = dT + dU
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if e1 != 0 {
		dT = dV
		bO = bO + dU
		goto aT
	}
	S = dV
v:
	aT = S - n
aU:
	if aT != 0 {
		goto aV
	}
aW:
	dW = dL + aT
	e2 = 59
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(e2)
	dX = dW + 1
	if aB != 0 {
		goto aX
	}
	o = 8542104
aY:
	if o&3 == 0 {
		A = o
		goto w
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e3 == 0 {
		goto aZ
	}
	aU = o + 1
	if aU&3 == 0 {
		A = aU
		goto w
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if e4 == 0 {
		T = aU
		goto x
	}
	aV = o + 2
	if aV&3 == 0 {
		A = aV
		goto w
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if e5 == 0 {
		T = aV
		goto x
	}
	dY = 3
	aW = o + dY
	if aW&dY == 0 {
		A = aW
		goto w
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if e6 == 0 {
		T = aW
		goto x
	}
	bP = o + 4
	if bP&3 != 0 {
		T = bP
		goto x
	}
	A = bP
w:
	dZ = A - 5
	d0 = A - 4
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 4
	d2 = dZ + d1
	bQ = d0 + d1
	d3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d4 = -2139062144
	if (16843008-d3|d3)&d4 == d4 {
		dZ = d2
		d0 = bQ
		goto a0
	}
	d5 = d2
	bR = bQ
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = 1
	d7 = d5 + d6
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if e7 != 0 {
		d5 = d7
		bR = bR + d6
		goto a1
	}
	T = d7
x:
	aX = T - o
a2:
	if aX != 0 {
		goto a3
	}
a4:
	d8 = dX + aX
	e8 = 59
	*(*uint8)(unsafe.Add(a, uint32(d8))) = uint8(e8)
	d9 = d8 + 1
	if aA != 0 {
		goto a5
	}
	i = 8542104
a6:
	if i&3 == 0 {
		B = i
		goto y
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e9 == 0 {
		goto a7
	}
	aY = i + 1
	if aY&3 == 0 {
		B = aY
		goto y
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fa == 0 {
		U = aY
		goto z
	}
	aZ = i + 2
	if aZ&3 == 0 {
		B = aZ
		goto y
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if fb == 0 {
		U = aZ
		goto z
	}
	ea = 3
	a0 = i + ea
	if a0&ea == 0 {
		B = a0
		goto y
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if fc == 0 {
		U = a0
		goto z
	}
	bS = i + 4
	if bS&3 != 0 {
		U = bS
		goto z
	}
	B = bS
y:
	eb = B - 5
	ec = B - 4
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = 4
	ee = eb + ed
	bT = ec + ed
	ef = *(*int32)(unsafe.Add(a, uint32(bT)))
	eg = -2139062144
	if (16843008-ef|ef)&eg == eg {
		eb = ee
		ec = bT
		goto a8
	}
	eh = ee
	bU = bT
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = 1
	ej = eh + ei
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if fd != 0 {
		eh = ej
		bU = bU + ei
		goto a9
	}
	U = ej
z:
	a1 = U - i
ba:
	if a1 != 0 {
		goto bb
	}
bc:
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(d9+a1))) = uint8(fe)
	if p == aC {
		goto bd
	}
	ek = 1
be:
	if base.B2i32(p == aE)+ek+base.B2i32(p == aD)+base.B2i32(p == aB)+base.B2i32(p == aA) != 6 {
		goto bf
	}
	el = i
bg:
	V = el
	goto n
R:
	eo = *(*int32)(unsafe.Add(a, _consts[191]))
	ep = *(*int32)(unsafe.Add(a, _consts[192]))
	eq = *(*int32)(unsafe.Add(a, _consts[193]))
	er = *(*int32)(unsafe.Add(a, _consts[194]))
	es = *(*int32)(unsafe.Add(a, _consts[195]))
	et = *(*int32)(unsafe.Add(a, _consts[187]))
	p = et
	aA = eo
	aB = ep
	aC = es
	aD = eq
	aE = er
	goto aq
h:
	D = C
	goto A
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	b3 = -2139062144
	if (16843008-a2|a2)&b3 != b3 {
		a6 = q
		goto G
	}
	a3 = q
	b4 = a2
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = b4 ^ 993737531
	b6 = -2139062144
	if (16843008-b5|b5)&b6 != b6 {
		a6 = a3
		goto G
	}
	a4 = a3 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	b7 = -2139062144
	if (16843008-a5|a5)&b7 == b7 {
		a3 = a4
		b4 = a5
		goto bh
	}
	a6 = a4
G:
	b8 = a6 - 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = b8 + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if b9 == 0 {
		C = Z
		goto h
	}
	if b9 != 59 {
		b8 = Z
		goto bi
	}
	C = Z
	goto h
T:
	W = l1 + 1
	if W&3 == 0 {
		goto bj
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(bZ == 0)|base.B2i32(bZ == 59) != 0 {
		C = W
		goto h
	}
	X = l1 + 2
	if X&3 == 0 {
		goto bk
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(b0 == 0)|base.B2i32(b0 == 59) != 0 {
		C = X
		goto h
	}
	b1 = 3
	Y = l1 + b1
	if Y&b1 == 0 {
		goto bl
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(b2 == 0)|base.B2i32(b2 == 59) != 0 {
		C = Y
		goto h
	}
	q = l1 + 4
	goto b
S:
	D = l1
	goto A
bj:
	q = W
	goto b
bk:
	q = X
	goto b
bl:
	q = Y
	goto b
U:
	if aa != 0 {
		goto bm
	}
bn:
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+c))) = uint8(eu)
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ev != 0 {
		goto bo
	}
	ca = l1
bp:
	d = ca
	goto V
bm:
	base.MemoryCopy(m, c, l1, aa)
	goto bn
bo:
	ca = D + 1
	goto bp
i:
	F = E
	goto B
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	cg = -2139062144
	if (16843008-a8|a8)&cg != cg {
		bc = r
		goto H
	}
	a9 = r
	ch = a8
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = ch ^ 993737531
	cj = -2139062144
	if (16843008-ci|ci)&cj != cj {
		bc = a9
		goto H
	}
	ba = a9 + 4
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ck = -2139062144
	if (16843008-bb|bb)&ck == ck {
		a9 = ba
		ch = bb
		goto bq
	}
	bc = ba
H:
	cl = bc - 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = cl + 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cm == 0 {
		E = ae
		goto i
	}
	if cm != 59 {
		cl = ae
		goto br
	}
	E = ae
	goto i
X:
	ab = d + 1
	if ab&3 == 0 {
		goto bs
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(cc == 0)|base.B2i32(cc == 59) != 0 {
		E = ab
		goto i
	}
	ac = d + 2
	if ac&3 == 0 {
		goto bt
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(cd == 0)|base.B2i32(cd == 59) != 0 {
		E = ac
		goto i
	}
	ce = 3
	ad = d + ce
	if ad&ce == 0 {
		goto bu
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(cf == 0)|base.B2i32(cf == 59) != 0 {
		E = ad
		goto i
	}
	r = d + 4
	goto c
W:
	F = d
	goto B
bs:
	r = ab
	goto c
bt:
	r = ac
	goto c
bu:
	r = ad
	goto c
Y:
	if af != 0 {
		goto bv
	}
bw:
	ew = 0
	*(*uint8)(unsafe.Add(a, uint32(c+af))) = uint8(ew)
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ex != 0 {
		goto bx
	}
	cn = d
by:
	e = cn
	goto Z
bv:
	base.MemoryCopy(m, c, d, af)
	goto bw
bx:
	cn = F + 1
	goto by
j:
	H = G
	goto C
d:
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	ct = -2139062144
	if (16843008-be|be)&ct != ct {
		bi = s
		goto I
	}
	bf = s
	cu = be
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = cu ^ 993737531
	cw = -2139062144
	if (16843008-cv|cv)&cw != cw {
		bi = bf
		goto I
	}
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	cx = -2139062144
	if (16843008-bh|bh)&cx == cx {
		bf = bg
		cu = bh
		goto bz
	}
	bi = bg
I:
	cy = bi - 1
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = cy + 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cz == 0 {
		G = aj
		goto j
	}
	if cz != 59 {
		cy = aj
		goto bA
	}
	G = aj
	goto j
ab:
	ag = e + 1
	if ag&3 == 0 {
		goto bB
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if base.B2i32(cp == 0)|base.B2i32(cp == 59) != 0 {
		G = ag
		goto j
	}
	ah = e + 2
	if ah&3 == 0 {
		goto bC
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(cq == 0)|base.B2i32(cq == 59) != 0 {
		G = ah
		goto j
	}
	cr = 3
	ai = e + cr
	if ai&cr == 0 {
		goto bD
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if base.B2i32(cs == 0)|base.B2i32(cs == 59) != 0 {
		G = ai
		goto j
	}
	s = e + 4
	goto d
aa:
	H = e
	goto C
bB:
	s = ag
	goto d
bC:
	s = ah
	goto d
bD:
	s = ai
	goto d
ac:
	if ak != 0 {
		goto bE
	}
bF:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ak))) = uint8(ey)
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ez != 0 {
		goto bG
	}
	cA = e
bH:
	f = cA
	goto ad
bE:
	base.MemoryCopy(m, c, e, ak)
	goto bF
bG:
	cA = H + 1
	goto bH
k:
	J = I
	goto D
e:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	cG = -2139062144
	if (16843008-bk|bk)&cG != cG {
		bo = t
		goto J
	}
	bl = t
	cH = bk
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = cH ^ 993737531
	cJ = -2139062144
	if (16843008-cI|cI)&cJ != cJ {
		bo = bl
		goto J
	}
	bm = bl + 4
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	cK = -2139062144
	if (16843008-bn|bn)&cK == cK {
		bl = bm
		cH = bn
		goto bI
	}
	bo = bm
J:
	cL = bo - 1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = cL + 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if cM == 0 {
		I = ao
		goto k
	}
	if cM != 59 {
		cL = ao
		goto bJ
	}
	I = ao
	goto k
af:
	al = f + 1
	if al&3 == 0 {
		goto bK
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if base.B2i32(cC == 0)|base.B2i32(cC == 59) != 0 {
		I = al
		goto k
	}
	am = f + 2
	if am&3 == 0 {
		goto bL
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if base.B2i32(cD == 0)|base.B2i32(cD == 59) != 0 {
		I = am
		goto k
	}
	cE = 3
	an = f + cE
	if an&cE == 0 {
		goto bM
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if base.B2i32(cF == 0)|base.B2i32(cF == 59) != 0 {
		I = an
		goto k
	}
	t = f + 4
	goto e
ae:
	J = f
	goto D
bK:
	t = al
	goto e
bL:
	t = am
	goto e
bM:
	t = an
	goto e
ag:
	if ap != 0 {
		goto bN
	}
bO:
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ap))) = uint8(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if eB != 0 {
		goto bP
	}
	cN = f
bQ:
	g = cN
	goto ah
bN:
	base.MemoryCopy(m, c, f, ap)
	goto bO
bP:
	cN = J + 1
	goto bQ
l:
	L = K
	goto E
f:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	cT = -2139062144
	if (16843008-bq|bq)&cT != cT {
		bu = u
		goto K
	}
	br = u
	cU = bq
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = cU ^ 993737531
	cW = -2139062144
	if (16843008-cV|cV)&cW != cW {
		bu = br
		goto K
	}
	bs = br + 4
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	cX = -2139062144
	if (16843008-bt|bt)&cX == cX {
		br = bs
		cU = bt
		goto bR
	}
	bu = bs
K:
	cY = bu - 1
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = cY + 1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cZ == 0 {
		K = at
		goto l
	}
	if cZ != 59 {
		cY = at
		goto bS
	}
	K = at
	goto l
aj:
	aq = g + 1
	if aq&3 == 0 {
		goto bT
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if base.B2i32(cP == 0)|base.B2i32(cP == 59) != 0 {
		K = aq
		goto l
	}
	ar = g + 2
	if ar&3 == 0 {
		goto bU
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(cQ == 0)|base.B2i32(cQ == 59) != 0 {
		K = ar
		goto l
	}
	cR = 3
	as = g + cR
	if as&cR == 0 {
		goto bV
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if base.B2i32(cS == 0)|base.B2i32(cS == 59) != 0 {
		K = as
		goto l
	}
	u = g + 4
	goto f
ai:
	L = g
	goto E
bT:
	u = aq
	goto f
bU:
	u = ar
	goto f
bV:
	u = as
	goto f
ak:
	if au != 0 {
		goto bW
	}
bX:
	eC = 0
	*(*uint8)(unsafe.Add(a, uint32(c+au))) = uint8(eC)
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if eD != 0 {
		goto bY
	}
	c0 = g
bZ:
	h = c0
	goto al
bW:
	base.MemoryCopy(m, c, g, au)
	goto bX
bY:
	c0 = L + 1
	goto bZ
m:
	bB = N
	goto F
g:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	c6 = -2139062144
	if (16843008-bw|bw)&c6 != c6 {
		bA = v
		goto L
	}
	bx = v
	c7 = bw
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = c7 ^ 993737531
	c9 = -2139062144
	if (16843008-c8|c8)&c9 != c9 {
		bA = bx
		goto L
	}
	by = bx + 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	da = -2139062144
	if (16843008-bz|bz)&da == da {
		bx = by
		c7 = bz
		goto b0
	}
	bA = by
L:
	db = bA - 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = db + 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dc == 0 {
		N = ay
		goto m
	}
	if dc != 59 {
		db = ay
		goto b1
	}
	N = ay
	goto m
an:
	av = h + 1
	if av&3 == 0 {
		goto b2
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if base.B2i32(c2 == 0)|base.B2i32(c2 == 59) != 0 {
		N = av
		goto m
	}
	aw = h + 2
	if aw&3 == 0 {
		goto b3
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if base.B2i32(c3 == 0)|base.B2i32(c3 == 59) != 0 {
		N = aw
		goto m
	}
	c4 = 3
	ax = h + c4
	if ax&c4 == 0 {
		goto b4
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if base.B2i32(c5 == 0)|base.B2i32(c5 == 59) != 0 {
		N = ax
		goto m
	}
	v = h + 4
	goto g
am:
	bB = h
	goto F
b2:
	v = av
	goto g
b3:
	v = aw
	goto g
b4:
	v = ax
	goto g
ao:
	if az != 0 {
		goto b5
	}
b6:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(az+c))) = uint8(eE)
	goto ap
b5:
	base.MemoryCopy(m, c, h, az)
	goto b6
ar:
	j = p + 8
	goto as
at:
	P = 0
	goto aw
ax:
	base.MemoryCopy(m, int32(28076768), j, P)
	goto ay
az:
	k = aC + 8
	goto aA
aB:
	aL = 0
	goto aE
aF:
	base.MemoryCopy(m, dn, k, aL)
	goto aG
aH:
	l = aE + 8
	goto aI
aJ:
	aP = 0
	goto aM
aN:
	base.MemoryCopy(m, dz, l, aP)
	goto aO
aP:
	n = aD + 8
	goto aQ
aR:
	aT = 0
	goto aU
aV:
	base.MemoryCopy(m, dL, n, aT)
	goto aW
aX:
	o = aB + 8
	goto aY
aZ:
	aX = 0
	goto a2
a3:
	base.MemoryCopy(m, dX, o, aX)
	goto a4
a5:
	i = aA + 8
	goto a6
a7:
	a1 = 0
	goto ba
bb:
	base.MemoryCopy(m, d9, i, a1)
	goto bc
bd:
	ek = 2
	goto be
bf:
	el = 28076768
	goto bg
N:
	m.StepsLeft = b - 1
	bV = Fn6304(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bV == -1 {
		V = bX
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[187]))) = bV
	bW = bV
	goto O
P:
	em = bW + 8
	goto Q
}
func Fn6407(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, cA, i, x, y, z, cB, u, j, R, au, N, cC, g, a3, ao int32
	var s, e, cD, A, av, cE, cF, S, a4, a5, a6, a7, a8, aw, T, B int32
	var U, a9, ba, bb, bc, n, bd, be, cG, cH, cI, cJ, ax, ay, c, k int32
	var V, cK, cL, cM, bf, cN, bg, bh, cO, cP, ap, W, C, az, cQ, cR int32
	var X, bi, bj, bk, bl, bm, aA, Y, D, Z, bn, bo, o, bp, bq, cS int32
	var cT, cU, cV, aB, aC, v, aD, br, bs, bt, cW, aE, bu, bv, O, aF int32
	var bw, bx, by, cX, E, aG, cY, bz, bA, bB, cZ, c0, bC, bD, bE, bF int32
	var c1, c2, aa, aq, bG, bH, aH, c3, bI, bJ, c4, bK, bL, ar, ab, ac int32
	var F, aI, c5, c6, ad, bM, bN, bO, bP, bQ, G, ae, aJ, af, bR, bS int32
	var p, bT, bU, c7, c8, c9, da, aK, aL, bV, bW, db, aM, P, bX, dc int32
	var h, bY, as, t, f, dd, H, aN, de, df, ag, bZ, b0, b1, b2, b3 int32
	var aO, ah, I, ai, b4, b5, b6, b7, q, b8, b9, dg, dh, di, dj, aP int32
	var aQ, d, l, aj, dk, dl, dm, ca, dn, cb, cc, do, dp, at, ak, J int32
	var aR, dq, dr, al, cd, ce, cf, cg, ch, aS, am, K, an, ci, cj, r int32
	var ck, cl, ds, dt, du, dv, aT, aU, w, aV, cm, cn, co, dw, aW, cp int32
	var cq, Q, aX, cr, cs, ct, dx, L, aY, dy, cu, cv, cw, aZ, cx, cy int32
	var cz, a0, a1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cE, cH, cL, cO, cQ, cT, c5, c8, de, dh, dl, do, dq, dt
	a2 = 0
	if l0 == a2 {
		goto v
	}
	if 4294967232 <= uint32(l1) {
		goto w
	}
	if uint32(l1) < 11 {
		goto x
	}
	i = (l1 + 19) & -16
y:
	x = l0 - 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = y & -8
	if y&3 == 0 {
		goto z
	}
	u = l0 - 8
	j = u + z
	if uint32(i) <= uint32(z) {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[197]))
	if cZ == j {
		goto B
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[198]))
	if c1 == j {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ar&2 != 0 {
		goto g
	}
	ab = ar&-8 + z
	if uint32(ab) < uint32(i) {
		goto g
	}
	ac = ab - i
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(ar) <= 255 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if F != j {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bN != 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bO == 0 {
		goto G
	}
	bP = bO
	bQ = j + 16
H:
	ae = bP
	af = bQ
	G = ae
	aJ = af
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bR != 0 {
		ae = bR
		af = G + 20
		G = ae
		aJ = af
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bS != 0 {
		ae = bS
		af = G + 16
		G = ae
		aJ = af
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	p = G
q:
	if ad == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bU = bT << 2
	c7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[199])))
	if c7 == j {
		goto I
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if j == da {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = p
K:
	if p == 0 {
		goto h
	}
L:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ad
	aK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aK != 0 {
		goto M
	}
N:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aL == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = p
h:
	if uint32(ac) <= 15 {
		goto O
	}
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&aM | 2
	P = i + u
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ac | 3
	bX = u + ab
	dc = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dc | aM
	h = P + ac
	bY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bY&aM != 0 {
		d = P
		l = ac
		goto a
	}
	if bY&2 == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	t = as + ac
	f = P - as
	dd = *(*int32)(unsafe.Add(a, _consts[198]))
	if f != dd {
		goto P
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b7 = 3
	if b6&b7 != b7 {
		d = f
		l = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b6 & -2
	*(*int32)(unsafe.Add(a, _consts[200])) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t | 1
c:
	m.StepsLeft = b
	return l0
v:
	m.StepsLeft = b - 1
	cA = Fn6404(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return cA
w:
	*(*int32)(unsafe.Add(a, _consts[33])) = 48
	m.StepsLeft = b
	return 0
x:
	i = 16
	goto y
j:
	m.StepsLeft = b
	return a1
g:
	m.StepsLeft = b - 1
	aZ = Fn6404(m, l1)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		goto Q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if cx&3 != 0 {
		goto R
	}
	cy = -8
S:
	cz = cy + cx&-8
	if uint32(cz) < uint32(l1) {
		goto T
	}
	a0 = l1
U:
	if a0 != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn6405(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = aZ
	goto j
z:
	if base.B2i32(uint32(i) < 256)|base.B2i32(uint32(z) <= uint32(i)) != 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, _consts[201]))
	if uint32(z-i) <= uint32(cB<<1) {
		a1 = l0
		goto j
	}
	goto g
A:
	R = z - i
	if uint32(R) < 16 {
		a1 = l0
		goto j
	}
	au = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&au | 2
	N = i + u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = R | 3
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cC | au
	g = N + R
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if a3&au != 0 {
		c = N
		k = R
		goto b
	}
	if a3&2 == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	s = ao + R
	e = N - ao
	cD = *(*int32)(unsafe.Add(a, _consts[198]))
	if e != cD {
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = 3
	if bb&bc != bc {
		c = e
		k = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bb & -2
	*(*int32)(unsafe.Add(a, _consts[200])) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s | 1
d:
	m.StepsLeft = b
	return l0
k:
	goto d
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V&2 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V & -2
	*(*int32)(unsafe.Add(a, uint32(c+k))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | 1
	v = k
Z:
	if uint32(v) <= 255 {
		goto aa
	}
	if uint32(v) <= 16777215 {
		goto ab
	}
	O = 31
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aF = O << 2
	bw = *(*int32)(unsafe.Add(a, _consts[202]))
	bx = int32(1) << (uint(O) % 32)
	if bw&bx == 0 {
		goto ad
	}
	if O != 31 {
		goto ae
	}
	by = 0
af:
	cX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[199])))
	E = cX
	aG = v << (uint(by) % 32)
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cY&-8 == v {
		goto ah
	}
	bz = E + int32(uint32(aG)>>29)&4
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	if bA != 0 {
		E = bA
		aG = aG << 1
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bz+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto d
l:
	if S == 0 {
		c = e
		k = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	be = bd << 2
	cG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[199])))
	if cG == e {
		goto ai
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e == cJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = n
ak:
	if n == 0 {
		c = e
		k = s
		goto b
	}
al:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = S
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ax != 0 {
		goto am
	}
an:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ay == 0 {
		c = e
		k = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = n
	c = e
	k = s
	goto b
ao:
	n = 0
	goto l
ap:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = A
	c = e
	k = s
	goto b
X:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ao) <= 255 {
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != A {
		goto ar
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a5 != 0 {
		goto as
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a6 == 0 {
		goto ao
	}
	a7 = a6
	a8 = e + 16
at:
	T = a8
	U = a7
	aw = T
	B = U
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a9 != 0 {
		T = B + 20
		U = a9
		aw = T
		B = U
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ba != 0 {
		T = B + 16
		U = ba
		aw = T
		B = U
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	n = B
	goto l
aq:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A != av {
		goto ap
	}
	cE = 28079004
	cF = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = cF & base.I32_rotl(int32(-2), int32(uint32(ao)>>3))
	c = e
	k = s
	goto b
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a4
	n = A
	goto l
as:
	a7 = a5
	a8 = e + 20
	goto at
ai:
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[199]))) = n
	if n != 0 {
		goto al
	}
	cH = 28079008
	cI = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[202])) = cI & base.I32_rotl(int32(-2), bd)
	c = e
	k = s
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = n
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = n
	goto an
e:
	*(*int32)(unsafe.Add(a, uint32(c+W))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W | 1
	if c != bh {
		v = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[200])) = W
	goto d
m:
	if X == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bq = bp << 2
	cS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[199])))
	if cS == g {
		goto au
	}
	cV = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if g == cV {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = o
aw:
	if o == 0 {
		goto e
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aB != 0 {
		goto ay
	}
az:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aC == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = o
	goto e
aA:
	o = 0
	goto m
Y:
	cK = *(*int32)(unsafe.Add(a, _consts[197]))
	if cK == g {
		goto aB
	}
	bh = *(*int32)(unsafe.Add(a, _consts[198]))
	if bh == g {
		goto aC
	}
	W = V&-8 + k
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(V) <= 255 {
		goto aD
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if C != g {
		goto aE
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bj != 0 {
		goto aF
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bk == 0 {
		goto aA
	}
	bl = bk
	bm = g + 16
aG:
	Y = bm
	Z = bl
	aA = Y
	D = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bn != 0 {
		Y = D + 20
		Z = bn
		aA = Y
		D = Z
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bo != 0 {
		Y = D + 16
		Z = bo
		aA = Y
		D = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	o = D
	goto m
aB:
	*(*int32)(unsafe.Add(a, _consts[197])) = c
	cL = 28079016
	cM = *(*int32)(unsafe.Add(a, _consts[204]))
	bf = cM + k
	*(*int32)(unsafe.Add(a, _consts[204])) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bf | 1
	cN = *(*int32)(unsafe.Add(a, _consts[198]))
	if c != cN {
		goto k
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[200])) = bg
	*(*int32)(unsafe.Add(a, _consts[198])) = bg
	goto d
aC:
	*(*int32)(unsafe.Add(a, _consts[198])) = c
	cO = 28079012
	cP = *(*int32)(unsafe.Add(a, _consts[200]))
	ap = cP + k
	*(*int32)(unsafe.Add(a, _consts[200])) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap | 1
	*(*int32)(unsafe.Add(a, uint32(c+ap))) = ap
	goto d
aD:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az != C {
		*(*int32)(unsafe.Add(a, uint32(C)+8)) = az
		*(*int32)(unsafe.Add(a, uint32(az)+12)) = C
		goto e
	}
	cQ = 28079004
	cR = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = cR & base.I32_rotl(int32(-2), int32(uint32(V)>>3))
	goto e
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bi
	o = C
	goto m
aF:
	bl = bj
	bm = g + 20
	goto aG
au:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[199]))) = o
	if o != 0 {
		goto ax
	}
	cT = 28079008
	cU = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[202])) = cU & base.I32_rotl(int32(-2), bp)
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = o
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = o
	goto az
aa:
	aD = v & 248
	br = aD + 28079044
	bs = *(*int32)(unsafe.Add(a, _consts[203]))
	bt = int32(1) << (uint(int32(uint32(v)>>3)) % 32)
	if bs&bt == 0 {
		goto aH
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[205])))
	aE = cW
aI:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[205]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	goto d
aH:
	*(*int32)(unsafe.Add(a, _consts[203])) = int32(int64(bt) | int64(bs))
	aE = br
	goto aI
ab:
	bu = base.I32_clz(int32(uint32(v) >> 8))
	bv = 1
	O = int32(uint32(v)>>(uint(38-bu)%32))&bv | bu<<(uint(bv)%32) ^ 62
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[199]))) = c
	*(*int32)(unsafe.Add(a, _consts[202])) = int32(int64(bw) | int64(bx))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF + 28079308
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto d
ae:
	by = 25 - int32(uint32(O)>>1)
	goto af
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bB
	goto k
B:
	c0 = *(*int32)(unsafe.Add(a, _consts[204]))
	bC = c0 + z
	if uint32(bC) <= uint32(i) {
		goto g
	}
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&bD | 2
	bE = i + u
	*(*int32)(unsafe.Add(a, _consts[197])) = bE
	bF = bC - i
	*(*int32)(unsafe.Add(a, _consts[204])) = bF
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bF | bD
	m.StepsLeft = b
	return l0
C:
	c2 = *(*int32)(unsafe.Add(a, _consts[200]))
	aa = c2 + z
	if uint32(aa) < uint32(i) {
		goto g
	}
	aq = aa - i
	if 16 <= uint32(aq) {
		goto aJ
	}
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y&bI | aa | 2
	bJ = aa + u
	c4 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = c4 | bI
	bK = 0
	bL = a2
aK:
	*(*int32)(unsafe.Add(a, _consts[198])) = bL
	*(*int32)(unsafe.Add(a, _consts[200])) = bK
	m.StepsLeft = b
	return l0
aJ:
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = i | y&bG | 2
	bH = i + u
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aq | bG
	aH = aa + u
	*(*int32)(unsafe.Add(a, uint32(aH))) = aq
	c3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = c3 & -2
	bK = aq
	bL = bH
	goto aK
D:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aI != F {
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = aI
		*(*int32)(unsafe.Add(a, uint32(aI)+12)) = F
		goto h
	}
	c5 = 28079004
	c6 = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = c6 & base.I32_rotl(int32(-2), int32(uint32(ar)>>3))
	goto h
E:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bM
	p = F
	goto q
G:
	p = 0
	goto q
F:
	bP = bN
	bQ = j + 20
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[199]))) = p
	if p != 0 {
		goto L
	}
	c8 = 28079008
	c9 = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[202])) = c9 & base.I32_rotl(int32(-2), bT)
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = p
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = p
	goto N
O:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y&bV | ab | 2
	bW = u + ab
	db = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = db | bV
	m.StepsLeft = b
	return l0
i:
	goto c
a:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aj&2 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj & -2
	*(*int32)(unsafe.Add(a, uint32(d+l))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l | 1
	w = l
aM:
	if uint32(w) <= 255 {
		goto aN
	}
	if uint32(w) <= 16777215 {
		goto aO
	}
	Q = 31
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	aX = Q << 2
	cr = *(*int32)(unsafe.Add(a, _consts[202]))
	cs = int32(1) << (uint(Q) % 32)
	if cr&cs == 0 {
		goto aQ
	}
	if Q != 31 {
		goto aR
	}
	ct = 0
aS:
	dx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[199])))
	L = dx
	aY = w << (uint(ct) % 32)
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if dy&-8 == w {
		goto aU
	}
	cu = L + int32(uint32(aY)>>29)&4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if cv != 0 {
		L = cv
		aY = aY << 1
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cu+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto c
n:
	if ag == 0 {
		d = f
		l = t
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b9 = b8 << 2
	dg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[199])))
	if dg == f {
		goto aV
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if f == dj {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = q
aX:
	if q == 0 {
		d = f
		l = t
		goto a
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ag
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aP != 0 {
		goto aZ
	}
a0:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aQ == 0 {
		d = f
		l = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = q
	d = f
	l = t
	goto a
a1:
	q = 0
	goto n
a2:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = H
	d = f
	l = t
	goto a
P:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(as) <= 255 {
		goto a3
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != H {
		goto a4
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if b0 != 0 {
		goto a5
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b1 == 0 {
		goto a1
	}
	b2 = b1
	b3 = f + 16
a6:
	ah = b3
	ai = b2
	aO = ah
	I = ai
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if b4 != 0 {
		ah = I + 20
		ai = b4
		aO = ah
		I = ai
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if b5 != 0 {
		ah = I + 16
		ai = b5
		aO = ah
		I = ai
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	q = I
	goto n
a3:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H != aN {
		goto a2
	}
	de = 28079004
	df = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = df & base.I32_rotl(int32(-2), int32(uint32(as)>>3))
	d = f
	l = t
	goto a
a4:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bZ
	q = H
	goto n
a5:
	b2 = b0
	b3 = f + 20
	goto a6
aV:
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[199]))) = q
	if q != 0 {
		goto aY
	}
	dh = 28079008
	di = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[202])) = di & base.I32_rotl(int32(-2), b8)
	d = f
	l = t
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = q
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = q
	goto a0
f:
	*(*int32)(unsafe.Add(a, uint32(d+ak))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak | 1
	if d != cc {
		w = ak
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[200])) = ak
	goto c
o:
	if al == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cl = ck << 2
	ds = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[199])))
	if ds == h {
		goto a7
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if h == dv {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = r
a9:
	if r == 0 {
		goto f
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = al
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aT != 0 {
		goto bb
	}
bc:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aU == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = r
	goto f
bd:
	r = 0
	goto o
aL:
	dk = *(*int32)(unsafe.Add(a, _consts[197]))
	if dk == h {
		goto be
	}
	cc = *(*int32)(unsafe.Add(a, _consts[198]))
	if cc == h {
		goto bf
	}
	ak = aj&-8 + l
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aj) <= 255 {
		goto bg
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if J != h {
		goto bh
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ce != 0 {
		goto bi
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cf == 0 {
		goto bd
	}
	cg = cf
	ch = h + 16
bj:
	am = ch
	an = cg
	aS = am
	K = an
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ci != 0 {
		am = K + 20
		an = ci
		aS = am
		K = an
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cj != 0 {
		am = K + 16
		an = cj
		aS = am
		K = an
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	r = K
	goto o
be:
	*(*int32)(unsafe.Add(a, _consts[197])) = d
	dl = 28079016
	dm = *(*int32)(unsafe.Add(a, _consts[204]))
	ca = dm + l
	*(*int32)(unsafe.Add(a, _consts[204])) = ca
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ca | 1
	dn = *(*int32)(unsafe.Add(a, _consts[198]))
	if d != dn {
		goto i
	}
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[200])) = cb
	*(*int32)(unsafe.Add(a, _consts[198])) = cb
	goto c
bf:
	*(*int32)(unsafe.Add(a, _consts[198])) = d
	do = 28079012
	dp = *(*int32)(unsafe.Add(a, _consts[200]))
	at = dp + l
	*(*int32)(unsafe.Add(a, _consts[200])) = at
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at | 1
	*(*int32)(unsafe.Add(a, uint32(d+at))) = at
	goto c
bg:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aR != J {
		*(*int32)(unsafe.Add(a, uint32(J)+8)) = aR
		*(*int32)(unsafe.Add(a, uint32(aR)+12)) = J
		goto f
	}
	dq = 28079004
	dr = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = dr & base.I32_rotl(int32(-2), int32(uint32(aj)>>3))
	goto f
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cd
	r = J
	goto o
bi:
	cg = ce
	ch = h + 20
	goto bj
a7:
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[199]))) = r
	if r != 0 {
		goto ba
	}
	dt = 28079008
	du = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[202])) = du & base.I32_rotl(int32(-2), ck)
	goto f
a8:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = r
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = r
	goto bc
aN:
	aV = w & 248
	cm = aV + 28079044
	cn = *(*int32)(unsafe.Add(a, _consts[203]))
	co = int32(1) << (uint(int32(uint32(w)>>3)) % 32)
	if cn&co == 0 {
		goto bk
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[205])))
	aW = dw
bl:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[205]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW
	goto c
bk:
	*(*int32)(unsafe.Add(a, _consts[203])) = int32(int64(co) | int64(cn))
	aW = cm
	goto bl
aO:
	cp = base.I32_clz(int32(uint32(w) >> 8))
	cq = 1
	Q = int32(uint32(w)>>(uint(38-cp)%32))&cq | cp<<(uint(cq)%32) ^ 62
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[199]))) = d
	*(*int32)(unsafe.Add(a, _consts[202])) = int32(int64(cr) | int64(cs))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX + 28079308
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto c
aR:
	ct = 25 - int32(uint32(Q)>>1)
	goto aS
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cw
	goto i
Q:
	m.StepsLeft = b
	return 0
R:
	cy = -4
	goto S
T:
	a0 = cz
	goto U
V:
	base.MemoryCopy(m, aZ, l0, a0)
	goto W
}
