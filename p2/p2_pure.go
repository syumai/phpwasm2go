//go:build !arm64 && !amd64

package p2

import (
	base "github.com/syumai/phpwasm2go/base"
	"unsafe"
)

func Fn12164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var pr, bb1, eu, ae2, ae3, i2, y7, bb2, qH, ae4, bb3, ae5, I3, wl, bb4, bb5 int32
	var bb6, bb7, bb8, bb9, bca, bcb, I4, ix, qI, pO, wm, I5, ae6, pP, ae7, bcc int32
	var bcd, ae8, I6, bce, wn, y8, ae9, afa, qJ, bcf, afb, wo, gy, I7, gz, y9 int32
	var mM, afc, sc, afd, za, qK, I8, zb, bcg, bch, zc, bci, afe, bcj, bck, I9 int32
	var bcl, bcm, bcn, bco, Ja, bcp, Jb, Jc, zd, ze, hq, aff, afg, afh, afi, qL int32
	var bcq, zf, zg, sd, Jd, bcr, se, afj, Je, Jf, Jg, afk, afl, bcs, bct, afm int32
	var afn, bcu, bcv, bcw, bcx, bcy, afo, afp, zh, afq, afr, afs, aft, afu, afv, afw int32
	var bcz, zi, afx, Jh, afy, zj, bcA, bcB, bcC, bcD, bcE, bcF, bcG, bcH, Ji, bcI int32
	var afz, afA, Jj, afB, afC, afD, Jk, Jl, wp, zk, qM, Jm, bcJ, bcK, bcL, bcM int32
	var afE, afF, zl, zm, wq, zn, afG, qN, Jn, bcN, bcO, bcP, bcQ, zo, zp, afH int32
	var zq, afI, Jo, Jp, Jq, Jr, Js, Jt, zr, Ju, Jv, Jw, Jx, Jy, Jz, JA int32
	var JB, JC, JD, JE, JF, JG, JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ int32
	var JR, JS, zs, JT, JU, wr, pQ, ws, sf, wt, qO, ex, eB, sg, sh, wu int32
	var wv, ww, qP, wx, qQ, wy, wz, ps, kA, pt, oK, oL, qR, iS, wA, kB int32
	var si, sj, k6, k7, qS, wB, sk, sl, wC, wD, sm, sn, JV, bcR, iy, zt int32
	var afJ, mN, bcS, wE, bcT, bcU, afK, bcV, bcW, JW, afL, bcX, afM, bcY, afN, bcZ int32
	var pu, afO, bc0, afP, afQ, bc1, afR, afS, pR, afT, afU, afV, bc2, bc3, bc4, bc5 int32
	var so, bc6, iE, zu, afW, mO, bc7, wF, bc8, bc9, afX, bda, bdb, JX, afY, bdc int32
	var afZ, bdd, af0, bde, pv, af1, bdf, af2, af3, bdg, af4, af5, pS, af6, af7, af8 int32
	var bdh, bdi, bdj, bdk, iN, JY, zv, JZ, af9, bdl, hm, aga, zw, bdm, agb, zx int32
	var J0, zy, bdn, agc, zz, J1, zA, bdo, J2, zB, J3, zC, bdp, agd, age, qT int32
	var qU, wG, agf, bdq, zD, J4, bdr, agg, agh, agi, agj, J5, agk, J6, sp, sq int32
	var zE, agl, bds, agm, agn, zF, ago, agp, wH, J7, agq, zG, bdt, agr, zH, J8 int32
	var zI, bdu, ags, zJ, J9, zK, bdv, Ka, zL, Kb, zM, bdw, agt, agu, qV, qW int32
	var wI, agv, bdx, zN, Kc, bdy, agw, agx, agy, agz, Kd, agA, Ke, sr, ss, zO int32
	var agB, bdz, agC, agD, zP, agE, agF, st, Kf, agG, agH, agI, zQ, bdA, agJ, zR int32
	var Kg, zS, bdB, agK, zT, Kh, zU, bdC, Ki, zV, Kj, zW, bdD, agL, agM, qX int32
	var qY, wJ, agN, bdE, zX, Kk, bdF, agO, agP, agQ, agR, Kl, agS, Km, su, sv int32
	var zY, agT, bdG, agU, agV, Kn, agW, Ko, Kp, wK, agX, agY, bdH, kC, zZ, agZ int32
	var ag0, j5, k8, bdI, wL, bdJ, bdK, ag1, bdL, ag2, bdM, Kq, ag3, bdN, ag4, bdO int32
	var ag5, bdP, ag6, bdQ, oM, oN, ag7, ag8, bdR, ag9, aha, ahb, bdS, ahc, ahd, pT int32
	var ahe, ahf, Kr, ahg, bdT, bdU, bdV, bdW, sw, bdX, k9, z0, ahh, ahi, j6, la int32
	var bdY, wM, bdZ, bd0, ahj, bd1, ahk, bd2, Ks, ahl, bd3, ahm, bd4, ahn, bd5, aho int32
	var bd6, oO, oP, ahp, ahq, bd7, ahr, ahs, aht, bd8, ahu, ahv, pU, ahw, ahx, Kt int32
	var ahy, bd9, bea, beb, bec, qZ, ahz, ahA, bed, ahB, ahC, kD, bee, bef, ahD, beg int32
	var pV, beh, bei, Ku, oQ, sx, sy, kE, ahE, Kv, bej, iX, j7, z1, bek, ahF int32
	var z2, Kw, z3, bel, ahG, z4, Kx, z5, bem, Ky, z6, Kz, z7, ben, ahH, ahI int32
	var q0, q1, wN, ahJ, beo, z8, KA, bep, ahK, ahL, ahM, ahN, KB, ahO, KC, sz int32
	var sA, z9, ahP, beq, ahQ, ahR, wO, Aa, ber, ahS, Ab, KD, Ac, bes, ahT, Ad int32
	var KE, Ae, bet, KF, Af, KG, Ag, beu, ahU, ahV, q2, q3, wP, ahW, bev, Ah int32
	var KH, bew, ahX, ahY, ahZ, ah0, KI, ah1, KJ, sB, sC, Ai, ah2, bex, ah3, ah4 int32
	var KK, ah5, ah6, Aj, sD, sE, sF, Ak, Al, Am, An, pw, KL, KM, ah7, ah8 int32
	var ah9, lb, bey, bez, beA, beB, aia, beC, aib, KN, pW, aic, Ao, aid, aie, aif int32
	var Ap, Aq, Ar, As, wQ, At, wR, px, aig, KO, sG, aih, aii, aij, aik, ail int32
	var Au, aim, Av, Aw, ain, Ax, aio, aip, Ay, aiq, Az, AA, air, AB, wS, AC int32
	var AD, ais, AE, AF, AG, AH, AI, AJ, AK, AL, AM, ait, AN, AO, aiu, aiv int32
	var AP, AQ, AR, AS, AT, aiw, aix, aiy, aiz, AU, AV, AW, AX, AY, AZ, A0 int32
	var A1, aiA, aiB, aiC, beD, aiD, beE, beF, beG, h, ae, i, j, k, f, l int32
	var b, ah, g, W, X, Y, Z, aa, n, ad, o, p, ag, q, ar, af int32
	var e, ay, r, s, au, t, u, v, w, ai, x, y, z, A, B, C int32
	var D, E, F, aj, G, H, as, at, I, J, K, L, N, ak, al, aq int32
	var am, O, P, Q, R, S, T, U, V, an, ao, ap, av, eJ, lc, et int32
	var beH, beI, beJ, A2, aiE, aiF, beK, A3, aiG, beL, aiH, aiI, aiJ, aiK, beM, beN int32
	var beO, beP, beQ, KP, beR, beS, aiL, aiM, beT, beU, aiN, aiO, beV, KQ, q4, beW int32
	var beX, beY, beZ, be0, A4, be1, aiP, be2, be3, be4, be5, be6, aiQ, be7, be8, aiR int32
	var be9, bfa, bfb, bfc, bfd, aiS, KR, aiT, aiU, aiV, KS, KT, bfe, pX, i3, aiW int32
	var mP, bff, wT, bfg, bfh, aiX, bfi, bfj, KU, aiY, bfk, aiZ, bfl, ai0, bfm, py int32
	var ai1, bfn, ai2, ai3, bfo, ai4, ai5, pY, ai6, ai7, bfp, ai8, bfq, bfr, bfs, bft int32
	var mQ, ai9, aja, bfu, bfv, bfw, bfx, ajb, bfy, q5, KV, ajc, bfz, bfA, ajd, aje int32
	var A5, bfB, bfC, ajf, bfD, KW, bfE, ajg, bfF, bfG, ajh, aji, KX, wU, ajj, wV int32
	var KY, ajk, A6, A7, A8, KZ, ajl, bfH, ajm, bfI, ajn, ajo, bfJ, bfK, ajp, bfL int32
	var A9, ajq, bfM, bfN, ajr, bfO, bfP, hr, bfQ, ajs, bfR, bfS, ajt, K0, aju, mR int32
	var bfT, wW, bfU, bfV, ajv, bfW, bfX, K1, ajw, bfY, ajx, bfZ, ajy, bf0, ajz, wX int32
	var sH, q6, ajA, ajB, bf1, bf2, bf3, ajC, mS, bf4, bf5, Ba, bf6, bf7, bf8, ajD int32
	var bf9, K2, ajE, bga, ajF, bgb, ajG, bgc, ajH, q7, bgd, bge, bgf, K3, Bb, ajI int32
	var ajJ, bgg, bgh, bgi, bgj, bgk, ajK, bgl, bgm, bgn, bgo, iF, bgp, ajL, bgq, bgr int32
	var ajM, ajN, mT, bgs, bgt, Bc, bgu, bgv, bgw, ajO, bgx, K4, ajP, bgy, ajQ, bgz int32
	var ajR, ajS, bgA, mU, ajT, mV, bgB, bgC, Bd, bgD, bgE, bgF, ajU, bgG, K5, ajV int32
	var bgH, ajW, bgI, ajX, bgJ, ajY, q8, bgK, bgL, bgM, bgN, bgO, ajZ, wY, aj0, bgP int32
	var bgQ, bgR, bgS, bgT, aj1, aj2, aj3, bgU, bgV, bgW, bgX, aj4, Be, aj5, bgY, bgZ int32
	var aj6, aj7, aj8, bg0, bg1, aj9, aka, K6, bg2, bg3, akb, akc, akd, ake, akf, akg int32
	var akh, aki, bg4, akj, K7, akk, akl, bg5, kl, mW, iG, hn, mX, bg6, wZ, bg7 int32
	var bg8, akm, bg9, bha, K8, akn, bhb, ako, bhc, akp, akq, bhd, sI, q9, bhe, bhf int32
	var akr, aks, akt, K9, aku, La, Bf, Lb, bhg, Bg, Bh, Bi, bhh, bhi, bhj, akv int32
	var bhk, akw, Bj, mY, akx, Lc, ra, Ld, Bk, bhl, Le, Lf, Lg, aky, akz, akA int32
	var Lh, akB, Li, akC, Lj, Lk, Ll, akD, akE, akF, Lm, akG, Ln, Bl, akH, bhm int32
	var bhn, akI, akJ, akK, akL, akM, Lo, pZ, Lp, Bm, bho, Lq, Lr, Ls, akN, akO int32
	var akP, Lt, akQ, Lu, akR, Lv, Lw, Lx, akS, akT, akU, Ly, akV, Lz, akW, bhp int32
	var bhq, akX, akY, bhr, akZ, ak0, ak1, LA, bhs, bht, bhu, bhv, bhw, ak2, w0, bhx int32
	var ak3, bhy, bhz, bhA, bhB, ak4, LB, bhC, bhD, bhE, bhF, ak5, LC, bhG, bhH, bhI int32
	var bhJ, ak6, LD, bhK, bhL, bhM, ak7, LE, bhN, ak8, j8, ld, bhO, w1, bhP, bhQ int32
	var ak9, bhR, ala, bhS, LF, alb, bhT, alc, bhU, ald, bhV, ale, bhW, p0, oR, bhX int32
	var bhY, w2, bhZ, alf, bh0, alg, LG, bh1, bh2, bh3, Bn, w3, le, LH, Bo, alh int32
	var bh4, bh5, ali, LI, w4, bh6, rb, mZ, bh7, w5, bh8, bh9, alj, bia, bib, LJ int32
	var alk, bic, all, bid, alm, bie, bif, p1, oS, big, bih, aln, bii, alo, bij, alp int32
	var LK, bik, bil, bim, rc, alq, bin, bio, bip, biq, bir, bis, iY, Bp, alr, m0 int32
	var bit, w6, biu, biv, als, biw, bix, LL, alt, biy, alu, biz, alv, biA, pz, alw int32
	var biB, alx, aly, biC, alz, alA, p2, alB, alC, alD, biD, biE, biF, biG, alE, biH int32
	var alF, biI, biJ, biK, biL, alG, biM, alH, biN, biO, alI, biP, sJ, p3, biQ, biR int32
	var biS, biT, alJ, alK, j9, lf, biU, w7, biV, biW, alL, biX, alM, biY, LM, alN int32
	var biZ, alO, bi0, alP, bi1, alQ, bi2, oT, oU, alR, alS, bi3, alT, alU, alV, bi4 int32
	var alW, alX, p4, alY, alZ, bi5, LN, al0, bi6, bi7, bi8, bi9, Bq, bja, bjb, bjc int32
	var bjd, al1, al2, bje, al3, iT, sK, al4, m1, bjf, w8, bjg, bjh, al5, bji, bjj int32
	var LO, al6, bjk, al7, bjl, al8, bjm, pA, al9, bjn, ama, amb, bjo, amc, amd, p5 int32
	var ame, amf, bjp, bjq, bjr, LP, bjs, bjt, bju, bjv, LQ, LR, LS, amg, bjw, amh int32
	var bjx, bjy, bjz, bjA, ami, amj, amk, bjB, bjC, bjD, bjE, bjF, bjG, aml, bjH, bjI int32
	var sL, rd, bjJ, bjK, amm, amn, bjL, bjM, Br, sM, bjN, bjO, bjP, amo, amp, bjQ int32
	var bjR, bjS, km, amq, oV, bjT, bjU, amr, bjV, ams, sN, bjW, bjX, amt, amu, bjY int32
	var bjZ, bj0, bj1, bj2, bj3, bj4, amv, bj5, bj6, bj7, bj8, bj9, amw, bka, bkb, bkc int32
	var Bs, bkd, bke, LT, bkf, bkg, bkh, bki, Bt, ka, LU, kb, amx, amy, m2, bkj int32
	var bkk, Bu, bkl, bkm, amz, bkn, bko, LV, amA, bkp, amB, bkq, amC, bkr, amD, sO int32
	var re, Bv, amE, rf, iZ, p6, Bw, bks, bkt, LW, p7, amF, bku, amG, amH, amI int32
	var bkv, amJ, bkw, LX, LY, amK, bkx, bky, bkz, amL, Bx, amM, bkA, bkB, LZ, w9 int32
	var amN, bkC, bkD, bkE, bkF, m3, bkG, bkH, bkI, xa, By, L0, L2, bkJ, amO, amP int32
	var L3, L5, Bz, amQ, m4, bkK, BA, bkL, L7, amR, bkM, amS, bkN, amT, bkO, amU int32
	var amV, amW, bkP, amX, bkQ, amY, amZ, bkR, am0, am1, bkS, am2, am3, BB, am4, bkT int32
	var bkU, BC, bkV, xb, bkW, am5, am6, bkX, bkY, bkZ, bk0, am7, am8, am9, ana, bk1 int32
	var bk2, bk3, bk4, bk5, BD, bk6, anb, L9, BE, bk7, bk8, bk9, anc, and, BF, BG int32
	var BH, bla, blb, Ma, blc, bld, ble, ane, Mb, blf, blg, BI, BJ, Mc, xc, blh int32
	var BK, bli, anf, ang, blj, anh, ani, Md, xd, anj, blk, bll, Me, Mf, Mg, blm int32
	var ank, BL, bln, anl, blo, anm, Mh, blp, blq, ann, blr, bls, Mi, blt, ano, anp int32
	var Mj, blu, blv, blw, Mk, blx, bly, blz, iH, Ml, BM, anq, blA, blB, anr, ans int32
	var blC, blD, ant, blE, anu, blF, blG, Mm, BN, blH, blI, blJ, blK, anv, blL, blM int32
	var blN, blO, anw, blP, anx, blQ, blR, Mn, BO, anz, blS, blT, anA, blU, blV, anB int32
	var anC, Mo, blW, blX, blY, anD, blZ, anE, bl0, bl1, bl2, anF, bl3, xe, bl4, bl5 int32
	var BP, bl6, anG, anH, bl7, anI, Mp, bl8, bl9, bma, bmb, bmc, bmd, bme, bmf, bmg int32
	var bmh, bmi, bmj, BQ, anJ, BR, anK, xf, bmk, bml, BS, Mq, anL, BT, bmm, bmn int32
	var BU, bmo, anM, BV, bmp, bmq, BW, bmr, anN, anO, bms, bmt, anP, Mr, bmu, bmv int32
	var bmw, bmx, bmy, bmz, Ms, anQ, BX, Mt, bmA, bmB, Mu, bmC, bmD, bmE, Mv, m5 int32
	var bmF, bmG, bmH, anR, anS, bmI, bmJ, Mw, bmK, anT, bmL, bmM, anU, anV, anW, bmN int32
	var anX, anY, bmO, bmP, anZ, bmQ, bmR, bmS, Mx, bmT, an0, bmU, My, lg, an1, bmV int32
	var an2, an3, bmW, bmX, BY, Mz, bmY, bmZ, an4, an5, an6, bm0, an7, an8, bm1, bm2 int32
	var an9, bm3, bm4, bm5, aoa, bm6, bm7, aob, bm8, bm9, BZ, aoc, MA, bna, bnb, aod int32
	var aoe, bnc, bnd, aof, bne, aog, bnf, bng, aoh, bnh, aoi, bni, MB, bnj, aoj, bnk int32
	var aok, bnl, bnm, aol, aom, aon, MC, aoo, bnn, bno, bnp, aop, bnq, bnr, aoq, MD int32
	var ey, m6, ev, aor, ho, kk, m7, ME, xg, bns, aos, bnt, bnu, aot, xh, aou int32
	var B0, MF, i4, bnv, aov, bnw, bnx, aow, aox, m8, bny, bnz, B1, bnA, bnB, bnC int32
	var aoy, bnD, MG, aoz, bnE, aoA, bnF, aoB, bnG, aoC, rg, bnH, bnI, aoD, aoE, aoF int32
	var i5, bnJ, B2, aoG, bnK, bnL, aoH, aoI, m9, bnM, bnN, B3, bnO, bnP, bnQ, aoJ int32
	var bnR, MH, aoK, bnS, aoL, bnT, aoM, bnU, aoN, rh, bnV, bnW, bnX, bnY, aoO, aoP int32
	var i6, bnZ, B4, aoQ, bn0, bn1, aoR, aoS, na, bn2, bn3, B5, bn4, bn5, bn6, aoT int32
	var bn7, MI, aoU, bn8, aoV, bn9, aoW, boa, aoX, ri, bob, boc, bod, aoY, aoZ, i7 int32
	var boe, B6, ao0, bof, bog, ao1, ao2, nb, boh, boi, B7, boj, bok, bol, ao3, bom int32
	var MJ, ao4, bon, ao5, boo, ao6, bop, ao7, rj, boq, bor, bos, MK, i8, bot, ao8 int32
	var bou, bov, ao9, apa, nc, bow, box, B8, boy, boz, boA, apb, boB, ML, apc, boC int32
	var apd, boD, ape, boE, apf, rk, boF, boG, apg, boH, boI, boJ, aph, api, i9, boK int32
	var B9, apj, boL, boM, apk, apl, nd, boN, boO, Ca, boP, boQ, boR, apm, boS, MM int32
	var apn, boT, apo, boU, app, boV, apq, rl, boW, apr, boX, boY, boZ, MN, ja, bo0 int32
	var aps, bo1, bo2, apt, apu, ne, bo3, bo4, Cb, bo5, bo6, bo7, apv, bo8, MO, apw int32
	var bo9, apx, bpa, apy, bpb, apz, kc, apA, apB, apC, apD, apE, bpc, bpd, bpe, bpf int32
	var fo, apF, MP, jb, bpg, apG, bph, bpi, apH, MQ, nf, apI, bpj, bpk, Cc, bpl int32
	var apJ, bpm, bpn, apK, apL, bpo, MR, apM, bpp, apN, bpq, apO, apP, bpr, apQ, apR int32
	var sP, rm, bps, bpt, apS, apT, bpu, bpv, bpw, jc, apU, sQ, ng, bpx, xi, bpy int32
	var bpz, apV, bpA, bpB, MS, apW, bpC, apX, bpD, apY, bpE, apZ, rn, sR, bpF, bpG int32
	var MT, bpH, ro, ap0, ap1, ap2, MU, bpI, ap3, Cd, MV, ap4, kd, lh, bpJ, xj int32
	var bpK, bpL, ap5, bpM, ap6, bpN, MW, ap7, bpO, ap8, bpP, ap9, bpQ, aqa, bpR, rp int32
	var p8, bpS, bpT, bpU, MX, bpV, aqb, aqc, bpW, aqd, bpX, bpY, aqe, bpZ, aqf, MY int32
	var iI, Ce, aqg, bp0, bp1, aqh, aqi, nh, bp2, xk, bp3, bp4, aqj, bp5, bp6, MZ int32
	var aqk, bp7, aql, bp8, aqm, bp9, pB, aqn, bqa, aqo, aqp, bqb, aqq, aqr, p9, aqs int32
	var aqt, bqc, aqu, bqd, bqe, bqf, bqg, oW, aqv, bqh, bqi, bqj, bqk, bql, aqw, bqm int32
	var sS, xl, bqn, bqo, bqp, M0, M1, bqq, xm, bqr, bqs, aqx, bqt, bqu, aqy, aqz int32
	var bqv, M2, jd, bqw, aqA, bqx, bqy, aqB, M3, ni, aqC, bqz, bqA, Cf, bqB, aqD int32
	var bqC, bqD, aqE, aqF, bqE, M4, aqG, bqF, aqH, bqG, aqI, aqJ, bqH, aqK, aqL, qa int32
	var qb, bqI, bqJ, bqK, M5, je, bqL, aqM, bqM, bqN, aqN, aqO, nj, bqO, bqP, Cg int32
	var bqQ, bqR, bqS, aqP, bqT, M6, aqQ, bqU, aqR, bqV, aqS, bqW, aqT, kn, M7, jf int32
	var bqX, aqU, bqY, bqZ, aqV, aqW, nk, bq0, bq1, Ch, bq2, bq3, bq4, aqX, bq5, M8 int32
	var aqY, bq6, aqZ, bq7, aq0, bq8, aq1, ko, M9, jg, bq9, aq2, bra, brb, aq3, aq4 int32
	var nl, brc, brd, Ci, bre, brf, brg, aq5, brh, Na, aq6, bri, aq7, brj, aq8, brk int32
	var aq9, qc, Nb, jh, brl, ara, brm, brn, arb, arc, nm, bro, brp, Cj, brq, brr int32
	var brs, ard, brt, Nc, are, bru, arf, brv, arg, brw, arh, qd, Nd, ji, brx, ari int32
	var bry, brz, arj, ark, nn, brA, brB, Ck, brC, brD, brE, arl, brF, Ne, arm, brG int32
	var arn, brH, aro, brI, arp, rq, brJ, brK, Nf, Cl, brL, arq, brM, brN, arr, ars int32
	var brO, brP, art, Ng, Cm, brQ, aru, brR, brS, arv, arw, arx, brT, brU, xn, brV int32
	var brW, Nh, Cn, brX, ary, brY, brZ, arz, arA, br0, br1, arB, Ni, Co, br2, arC int32
	var br3, br4, arD, arE, arF, br5, br6, xo, br7, br8, Nj, Cp, br9, arG, bsa, bsb int32
	var arH, arI, bsc, bsd, arJ, arK, Nk, iJ, Cq, arL, bse, bsf, arM, arN, no, bsg int32
	var xp, bsh, bsi, arO, bsj, bsk, Nl, arP, bsl, arQ, bsm, arR, bsn, pC, arS, bso int32
	var arT, arU, bsp, arV, arW, qe, arX, arY, bsq, arZ, bsr, bss, bst, bsu, oX, ar0 int32
	var bsv, bsw, bsx, bsy, bsz, ar1, bsA, sT, ar2, bsB, Nm, bsC, ar3, bsD, bsE, ar4 int32
	var Nn, xq, bsF, ar5, bsG, bsH, ar6, No, ar7, bsI, bsJ, bsK, Np, Cr, bsL, ar8 int32
	var bsM, bsN, ar9, Nq, Nr, Cs, bsO, asa, bsP, bsQ, asb, Ns, Nt, Ct, bsR, asc int32
	var bsS, bsT, asd, ase, Nu, Cu, bsU, asf, bsV, bsW, asg, ash, Nv, Cv, bsX, asi int32
	var bsY, bsZ, asj, bs0, bs1, bs2, ask, Nw, Cw, bs3, asl, bs4, bs5, asm, bs6, bs7 int32
	var bs8, asn, Nx, Cx, bs9, aso, bta, btb, asp, btc, btd, bte, asq, Ny, Cy, btf int32
	var asr, btg, bth, ass, bti, btj, btk, ast, Nz, Cz, btl, asu, btm, btn, asv, bto int32
	var btp, btq, asw, NA, CA, btr, asx, bts, btt, asy, btu, btv, btw, asz, qf, CB int32
	var asA, asB, jj, btx, asC, bty, btz, asD, asE, np, btA, btB, CC, btC, btD, btE int32
	var asF, btF, NB, asG, btG, asH, btH, asI, btI, asJ, rr, asK, btJ, asL, btK, btL int32
	var btM, asM, asN, jk, btN, CD, asO, btO, btP, asP, asQ, nq, btQ, btR, CE, btS int32
	var btT, btU, asR, btV, NC, asS, btW, asT, btX, asU, btY, asV, rs, btZ, bt0, bt1 int32
	var ND, jl, bt2, asW, bt3, bt4, asX, asY, nr, bt5, bt6, CF, bt7, bt8, bt9, asZ int32
	var bua, NE, as0, bub, as1, buc, as2, bud, as3, oY, NF, jm, bue, as4, buf, bug int32
	var as5, as6, ns, buh, bui, CG, buj, buk, bul, as7, bum, NG, as8, bun, as9, buo int32
	var ata, bup, atb, rt, NH, atc, NI, jn, buq, atd, bur, bus, ate, atf, nt, but int32
	var buu, CH, buv, buw, bux, atg, buy, NJ, ath, buz, ati, buA, atj, buB, atk, ru int32
	var buC, buD, atl, NK, buE, eA, eH, eK, kp, buF, NL, eI, gv, xr, NM, buG int32
	var atm, buH, buI, atn, ato, xs, atp, sU, atq, kF, NN, buJ, atr, buK, buL, ats int32
	var li, buM, xt, buN, buO, att, buP, buQ, NO, atu, buR, atv, buS, atw, buT, atx int32
	var qg, rv, buU, buV, aty, atz, NP, atA, jo, buW, atB, buX, buY, atC, atD, buZ int32
	var bu0, NQ, nu, atE, bu1, bu2, CI, bu3, atF, bu4, bu5, atG, atH, bu6, NR, atI int32
	var bu7, atJ, bu8, atK, atL, bu9, atM, atN, sV, rw, bva, bvb, atO, atP, bvc, bvd int32
	var bve, jp, atQ, sW, nv, bvf, xu, bvg, bvh, atR, bvi, bvj, NS, atS, bvk, atT int32
	var bvl, atU, bvm, atV, rx, sX, bvn, bvo, NT, bvp, ry, atW, atX, atY, NU, bvq int32
	var atZ, CJ, NV, at0, ke, lj, bvr, xv, bvs, bvt, at1, bvu, at2, bvv, NW, at3 int32
	var bvw, at4, bvx, at5, bvy, at6, bvz, rz, qh, bvA, bvB, bvC, NX, bvD, at7, at8 int32
	var bvE, at9, bvF, bvG, aua, bvH, iz, NY, aub, CK, auc, bvI, bvJ, aud, aue, nw int32
	var bvK, xw, bvL, bvM, auf, bvN, bvO, NZ, aug, bvP, auh, bvQ, aui, bvR, pD, auj int32
	var bvS, auk, aul, bvT, aum, aun, qi, auo, aup, bvU, auq, bvV, bvW, bvX, bvY, oZ int32
	var aur, bvZ, bv0, bv1, bv2, bv3, aus, bv4, sY, sZ, bv5, bv6, bv7, CL, N0, bv8 int32
	var s0, bv9, bwa, aut, bwb, bwc, auu, auv, auw, bwd, bwe, aux, auy, N1, auz, bwf int32
	var bwg, auA, kq, N2, bwh, auB, bwi, bwj, auC, nx, bwk, xx, bwl, bwm, auD, bwn int32
	var bwo, N3, auE, bwp, auF, bwq, auG, bwr, auH, pE, qj, CM, bws, bwt, bwu, auI int32
	var CN, auJ, auK, auL, kG, N4, bwv, auM, bww, bwx, auN, ny, bwy, xy, bwz, bwA int32
	var auO, bwB, bwC, N5, auP, bwD, auQ, bwE, auR, bwF, auS, kr, s1, auT, auU, auV int32
	var kH, N6, bwG, auW, bwH, bwI, auX, nz, bwJ, xz, bwK, bwL, auY, bwM, bwN, N7 int32
	var auZ, bwO, au0, bwP, au1, bwQ, au2, qk, s2, au3, au4, kI, N8, bwR, au5, bwS int32
	var bwT, au6, nA, bwU, xA, bwV, bwW, au7, bwX, bwY, N9, au8, bwZ, au9, bw0, ava int32
	var bw1, avb, s3, s4, avc, avd, bw2, bw3, ave, avf, kJ, Oa, bw4, avg, bw5, bw6 int32
	var avh, nB, bw7, xB, bw8, bw9, avi, bxa, bxb, Ob, avj, bxc, avk, bxd, avl, bxe int32
	var avm, s5, xC, avn, avo, bxf, bxg, avp, kK, Oc, bxh, avq, bxi, bxj, avr, nC int32
	var bxk, xD, bxl, bxm, avs, bxn, bxo, Od, avt, bxp, avu, bxq, avv, bxr, avw, s6 int32
	var s7, avx, avy, bxs, bxt, avz, avA, kL, Oe, bxu, avB, bxv, bxw, avC, nD, bxx int32
	var xE, bxy, bxz, avD, bxA, bxB, Of, avE, bxC, avF, bxD, avG, bxE, avH, s8, xF int32
	var avI, avJ, bxF, bxG, avK, kM, Og, bxH, avL, bxI, bxJ, avM, nE, bxK, xG, bxL int32
	var bxM, avN, bxN, bxO, Oh, avO, bxP, avP, bxQ, avQ, bxR, avR, s9, ta, avS, avT int32
	var bxS, bxT, avU, avV, kN, Oi, bxU, avW, bxV, bxW, avX, nF, bxX, xH, bxY, bxZ int32
	var avY, bx0, bx1, Oj, avZ, bx2, av0, bx3, av1, bx4, av2, tb, xI, av3, av4, bx5 int32
	var bx6, av5, av6, bx7, iA, Ok, av7, CO, av8, bx8, bx9, av9, awa, nG, bya, xJ int32
	var byb, byc, awb, byd, bye, Ol, awc, byf, awd, byg, awe, byh, pF, awf, byi, awg int32
	var awh, byj, awi, awj, ql, awk, awl, byk, awm, byl, bym, byn, byo, o0, awn, byp int32
	var byq, byr, bys, byt, awo, byu, tc, awp, awq, byv, awr, Om, aws, byw, byx, awt int32
	var td, On, byy, awu, byz, byA, awv, Oo, Op, CP, byB, byC, byD, CQ, aww, awx int32
	var xK, Oq, byE, awy, byF, byG, awz, Or, awA, awB, xL, Os, byH, awC, byI, byJ int32
	var awD, Ot, awE, awF, xM, Ou, byK, awG, byL, byM, awH, awI, awJ, awK, xN, Ov int32
	var byN, awL, byO, byP, awM, awN, awO, awP, xO, Ow, byQ, awQ, byR, byS, awR, byT int32
	var byU, byV, awS, awT, xP, Ox, byW, awU, byX, byY, awV, byZ, by0, by1, awW, awX int32
	var xQ, Oy, by2, awY, by3, by4, awZ, by5, by6, by7, aw0, aw1, xR, Oz, by8, aw2 int32
	var by9, bza, aw3, bzb, bzc, bzd, aw4, aw5, xS, OA, bze, aw6, bzf, bzg, aw7, bzh int32
	var bzi, bzj, aw8, aw9, xT, OB, bzk, axa, bzl, bzm, axb, bzn, bzo, bzp, axc, axd int32
	var axe, bzq, kO, OC, bzr, axf, bzs, bzt, axg, lk, bzu, xU, bzv, bzw, axh, bzx int32
	var bzy, OD, axi, bzz, axj, bzA, axk, bzB, axl, qm, rA, bzC, axm, bzD, bzE, axn int32
	var bzF, axo, kP, OE, bzG, axp, bzH, bzI, axq, ll, bzJ, xV, bzK, bzL, axr, bzM int32
	var bzN, OF, axs, bzO, axt, bzP, axu, bzQ, axv, qn, rB, bzR, bzS, bzT, bzU, axw int32
	var kQ, OG, bzV, axx, bzW, bzX, axy, nH, bzY, xW, bzZ, bz0, axz, bz1, bz2, OH int32
	var axA, bz3, axB, bz4, axC, bz5, axD, o1, te, axE, kR, OI, bz6, axF, bz7, bz8 int32
	var axG, nI, bz9, xX, bAa, bAb, axH, bAc, bAd, OJ, axI, bAe, axJ, bAf, axK, bAg int32
	var axL, rC, tf, bAh, OK, axM, axN, kS, OL, bAi, axO, bAj, bAk, axP, lm, bAl int32
	var xY, bAm, bAn, axQ, bAo, bAp, OM, axR, bAq, axS, bAr, axT, bAs, axU, qo, rD int32
	var bAt, bAu, axV, ON, bAv, axW, kT, OO, bAw, axX, bAx, bAy, axY, nJ, bAz, xZ int32
	var bAA, bAB, axZ, bAC, bAD, OP, ax0, bAE, ax1, bAF, ax2, bAG, ax3, kf, tg, ax4 int32
	var ax5, ax6, ax7, ax8, bAH, bAI, bAJ, bAK, ax9, kU, OQ, bAL, aya, bAM, bAN, ayb int32
	var ln, bAO, x0, bAP, bAQ, ayc, bAR, bAS, OR, ayd, bAT, aye, bAU, ayf, bAV, ayg int32
	var qp, rE, bAW, ayh, bAX, bAY, bAZ, ayi, kV, OS, bA0, ayj, bA1, bA2, ayk, lo int32
	var bA3, x1, bA4, bA5, ayl, bA6, bA7, OT, aym, bA8, ayn, bA9, ayo, bBa, ayp, qq int32
	var rF, OU, bBb, bBc, ayq, bBd, bBe, bBf, ayr, kW, OV, bBg, ays, bBh, bBi, ayt int32
	var lp, bBj, x2, bBk, bBl, ayu, bBm, bBn, OW, ayv, bBo, ayw, bBp, ayx, bBq, ayy int32
	var qr, rG, bBr, bBs, bBt, bBu, ayz, kX, OX, bBv, ayA, bBw, bBx, ayB, lq, bBy int32
	var x3, bBz, bBA, ayC, bBB, bBC, OY, ayD, bBD, ayE, bBE, ayF, bBF, ayG, qs, rH int32
	var bBG, bBH, bBI, bBJ, ayH, kY, OZ, bBK, ayI, bBL, bBM, ayJ, lr, bBN, x4, bBO int32
	var bBP, ayK, bBQ, bBR, O0, ayL, bBS, ayM, bBT, ayN, bBU, ayO, qt, rI, bBV, bBW int32
	var bBX, bBY, bBZ, ayP, ayQ, bB0, kZ, jq, bB1, ayR, bB2, bB3, ayS, O1, nK, ayT int32
	var bB4, bB5, CR, bB6, ayU, bB7, bB8, ayV, ayW, bB9, O2, ayX, bCa, ayY, bCb, ayZ int32
	var ay0, bCc, ay1, ay2, th, rJ, bCd, bCe, ay3, ay4, bCf, bCg, bCh, jr, ay5, ti int32
	var nL, bCi, x5, bCj, bCk, ay6, bCl, bCm, O3, ay7, bCn, ay8, bCo, ay9, bCp, aza int32
	var rK, tj, bCq, bCr, O4, bCs, rL, azb, azc, azd, O5, bCt, aze, CS, O6, azf int32
	var kg, ls, bCu, x6, bCv, bCw, azg, bCx, azh, bCy, O7, azi, bCz, azj, bCA, azk int32
	var bCB, azl, bCC, rM, qu, bCD, bCE, bCF, O8, bCG, azm, azn, bCH, azo, bCI, bCJ int32
	var azp, bCK, js, bCL, azq, bCM, bCN, azr, azs, nM, bCO, bCP, CT, bCQ, bCR, bCS int32
	var azt, bCT, O9, azu, bCU, azv, bCV, azw, bCW, azx, hs, bCX, bCY, nN, bCZ, azy int32
	var bC0, bC1, bC2, bC3, bC4, bC5, bC6, Pa, bC7, bC8, bC9, bDa, azz, azA, Pb, azB int32
	var bDb, Pc, azC, bDc, bDd, bDe, azD, bDf, azE, azF, bDg, bDh, jt, bDi, azG, bDj int32
	var bDk, azH, azI, nO, bDl, bDm, CU, bDn, bDo, bDp, azJ, bDq, Pd, azK, bDr, azL int32
	var bDs, azM, bDt, azN, qv, ju, bDu, azO, bDv, bDw, azP, azQ, nP, bDx, bDy, CV int32
	var bDz, bDA, bDB, azR, bDC, Pe, azS, bDD, azT, bDE, azU, bDF, azV, qw, jv, bDG int32
	var azW, bDH, bDI, azX, azY, nQ, bDJ, bDK, CW, bDL, bDM, bDN, azZ, bDO, Pf, az0 int32
	var bDP, az1, bDQ, az2, bDR, az3, ks, jw, bDS, az4, bDT, bDU, az5, az6, nR, bDV int32
	var bDW, CX, bDX, bDY, bDZ, az7, bD0, Pg, az8, bD1, az9, bD2, aAa, bD3, aAb, kt int32
	var jx, bD4, aAc, bD5, bD6, aAd, Ph, nS, aAe, bD7, bD8, CY, bD9, aAf, bEa, bEb int32
	var aAg, aAh, bEc, Pi, aAi, bEd, aAj, bEe, aAk, aAl, bEf, aAm, aAn, pG, qx, bEg int32
	var bEh, aAo, bEi, bEj, aAp, bEk, bEl, rN, jy, bEm, aAq, bEn, bEo, aAr, aAs, aAt int32
	var nT, bEp, bEq, CZ, bEr, bEs, bEt, aAu, bEu, Pj, aAv, bEv, aAw, bEw, aAx, bEx int32
	var aAy, tk, aAz, bEy, bEz, jz, bEA, aAA, bEB, bEC, aAB, aAC, aAD, nU, bED, bEE int32
	var C0, bEF, bEG, bEH, aAE, bEI, Pk, aAF, bEJ, aAG, bEK, aAH, bEL, aAI, tl, aAJ int32
	var bEM, bEN, jA, bEO, aAK, bEP, bEQ, aAL, aAM, aAN, nV, bER, bES, C1, bET, bEU int32
	var bEV, aAO, bEW, Pl, aAP, bEX, aAQ, bEY, aAR, bEZ, aAS, tm, aAT, bE0, bE1, jB int32
	var bE2, aAU, bE3, bE4, aAV, aAW, aAX, nW, bE5, bE6, C2, bE7, bE8, bE9, aAY, bFa int32
	var Pm, aAZ, bFb, aA0, bFc, aA1, bFd, aA2, tn, aA3, bFe, bFf, jC, bFg, aA4, bFh int32
	var bFi, aA5, aA6, aA7, nX, bFj, bFk, C3, bFl, bFm, bFn, aA8, bFo, Pn, aA9, bFp int32
	var aBa, bFq, aBb, bFr, aBc, to, aBd, bFs, bFt, jD, bFu, aBe, bFv, bFw, aBf, aBg int32
	var aBh, nY, bFx, bFy, C4, bFz, bFA, bFB, aBi, bFC, Po, aBj, bFD, aBk, bFE, aBl int32
	var bFF, aBm, tp, aBn, bFG, bFH, bFI, bFJ, o2, bFK, aBo, bFL, Pp, bFM, bFN, bFO int32
	var bFP, bFQ, aBp, bFR, bFS, aBq, aBr, bFT, bFU, k0, aBs, aBt, Pq, jE, bFV, C5 int32
	var aBu, bFW, bFX, aBv, aBw, nZ, bFY, bFZ, C6, bF0, bF1, bF2, aBx, bF3, Pr, aBy int32
	var bF4, aBz, bF5, aBA, bF6, aBB, eL, C7, C8, C9, aBC, bF7, bF8, aBD, aBE, aBF int32
	var aBG, aBH, aBI, aBJ, aBK, aBL, eE, aBM, aBN, n0, bF9, bGa, Da, bGb, bGc, aBO int32
	var bGd, bGe, Ps, aBP, bGf, aBQ, bGg, aBR, aBS, bGh, tq, tr, aBT, n1, bGi, bGj int32
	var Db, bGk, bGl, aBU, bGm, bGn, Pt, aBV, bGo, aBW, bGp, aBX, aBY, bGq, ts, iO int32
	var aBZ, n2, bGr, bGs, Dc, bGt, bGu, aB0, bGv, bGw, Pu, aB1, bGx, aB2, bGy, aB3 int32
	var jF, bGz, bGA, ku, Pv, bGB, aB4, bGC, bGD, bGE, bGF, bGG, bGH, bGI, Pw, bGJ int32
	var bGK, bGL, bGM, aB5, Px, aB6, bGN, bGO, bGP, aB7, bGQ, aB8, aB9, Dd, Py, bGR int32
	var Pz, bGS, aCa, bGT, aCb, tt, tu, aCc, bGU, bGV, De, PA, aCd, aCe, PB, lt int32
	var aCf, bGW, aCg, bGX, bGY, aCh, n3, bGZ, x7, bG0, bG1, aCi, bG2, bG3, PC, aCj int32
	var bG4, aCk, bG5, aCl, bG6, aCm, eM, tv, Df, Dg, Dh, aCn, bG7, bG8, aCo, aCp int32
	var aCq, aCr, aCs, aCt, aCu, aCv, aCw, eF, aCx, aCy, n4, bG9, bHa, Di, bHb, bHc int32
	var aCz, bHd, bHe, PD, aCA, bHf, aCB, bHg, aCC, aCD, bHh, tw, tx, aCE, n5, bHi int32
	var bHj, Dj, bHk, bHl, aCF, bHm, bHn, PE, aCG, bHo, aCH, bHp, aCI, aCJ, bHq, ty int32
	var iP, aCK, n6, bHr, bHs, Dk, bHt, bHu, aCL, bHv, bHw, PF, aCM, bHx, aCN, bHy int32
	var aCO, jG, bHz, bHA, kv, PG, bHB, aCP, bHC, bHD, bHE, bHF, bHG, bHH, bHI, PH int32
	var bHJ, bHK, bHL, bHM, aCQ, PI, aCR, bHN, bHO, bHP, aCS, bHQ, aCT, aCU, Dl, PJ int32
	var bHR, PK, bHS, aCV, bHT, aCW, tz, tA, aCX, bHU, bHV, Dm, PL, bHW, aCY, bHX int32
	var aCZ, aC0, aC1, x8, bHY, aC2, aC3, bHZ, PM, aC4, aC5, bH0, bH1, bH2, aC6, aC7 int32
	var bH3, bH4, aC8, PN, bH5, aC9, bH6, PO, rO, x9, iQ, aDa, aDb, Dn, bH7, aDc int32
	var bH8, bH9, aDd, aDe, aDf, bIa, PP, Do, ya, PQ, jH, bIb, aDg, bIc, bId, aDh int32
	var aDi, n7, bIe, bIf, Dp, bIg, bIh, bIi, aDj, bIj, PR, aDk, bIk, aDl, bIl, aDm int32
	var bIm, aDn, tB, PS, bIn, aDo, PT, k1, PU, bIo, aDp, bIp, bIq, aDq, n8, bIr int32
	var yb, bIs, bIt, aDr, bIu, bIv, PV, aDs, bIw, aDt, bIx, aDu, aDv, bIy, tC, tD int32
	var aDw, PW, bIz, aDx, aDy, yc, PX, bIA, aDz, bIB, bIC, aDA, aDB, bID, aDC, aDD int32
	var PY, bIE, aDE, aDF, bIF, aDG, PZ, aDH, aDI, bIG, bIH, bII, aDJ, aDK, aDL, aDM int32
	var aDN, aDO, aDP, aDQ, bIJ, bIK, aDR, aDS, bIL, bIM, aDT, aDU, bIN, bIO, aDV, Dq int32
	var jI, k2, iB, gw, P0, lu, aDW, aDX, bIP, bIQ, Dr, bIR, aDY, bIS, bIT, aDZ int32
	var aD0, bIU, P1, aD1, bIV, aD2, bIW, aD3, aD4, bIX, aD5, aD6, yd, tE, kw, P2 int32
	var aD7, bIY, bIZ, bI0, bI1, bI2, tF, P3, Ds, bI3, aD8, bI4, bI5, aD9, aEa, aEb int32
	var aEc, aEd, Dt, bI6, Du, aEe, bI7, bI8, aEf, bI9, aEg, aEh, jJ, bJa, Dv, aEi int32
	var bJb, bJc, aEj, aEk, n9, bJd, bJe, Dw, bJf, bJg, bJh, aEl, bJi, P4, aEm, bJj int32
	var aEn, bJk, aEo, bJl, aEp, tG, aEq, P5, k3, P6, bJm, aEr, bJn, bJo, aEs, oa int32
	var bJp, ye, bJq, bJr, aEt, bJs, bJt, P7, aEu, bJu, aEv, bJv, aEw, bJw, aEx, tH int32
	var tI, aEy, yf, P8, bJx, aEz, bJy, bJz, aEA, bJA, aEB, aEC, aED, bJB, aEE, bJC int32
	var aEF, aEG, jK, bJD, Dx, aEH, bJE, bJF, aEI, aEJ, ob, bJG, bJH, Dy, bJI, bJJ int32
	var bJK, aEK, bJL, P9, aEL, bJM, aEM, bJN, aEN, bJO, aEO, rP, tJ, aEP, Qa, k4 int32
	var Qb, bJP, aEQ, bJQ, bJR, aER, oc, bJS, yg, bJT, bJU, aES, bJV, bJW, Qc, aET int32
	var bJX, aEU, bJY, aEV, bJZ, aEW, rQ, tK, aEX, yh, Qd, bJ0, aEY, bJ1, bJ2, aEZ int32
	var aE0, aE1, aE2, aE3, bJ3, aE4, bJ4, aE5, bJ5, aE6, od, Qe, aE7, aE8, Dz, bJ6 int32
	var DA, aE9, bJ7, bJ8, aFa, bJ9, aFb, aFc, Qf, yi, bKa, aFd, bKb, bKc, aFe, bKd int32
	var aFf, aFg, aFh, bKe, bKf, bKg, bKh, bKi, bKj, DB, Qg, DC, bKk, aFi, bKl, bKm int32
	var aFj, aFk, aFl, aFm, aFn, Qh, yj, bKn, aFo, bKo, bKp, aFp, aFq, aFr, aFs, aFt int32
	var bKq, yk, dn, do, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, ew, az, DD, aA, aB, aC, aD, aE int32
	var DE, DF, DG, aw, bd, be, bf, bg, bh, aF, bY, aG, aH, b1, aI, b3 int32
	var bZ, ax, fl, aJ, aK, b0, aL, aM, aN, aO, b4, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, b5, aY, aZ, DH, DI, a0, a1, a2, a3, a4, b6, b7 int32
	var b8, b9, a5, a6, a7, a8, a9, ba, bb, bc, ca, cb, cc, DJ, b2, Qi int32
	var yl, pH, jL, pI, bX, Qj, fm, Qk, cd, Ql, ce, Qm, bKr, bKs, bKt, aFu int32
	var bKu, bKv, bKw, aFv, bKx, d, Qn, aFw, ym, bKy, DK, bKz, aFx, bKA, bKB, aFy int32
	var aFz, bKC, bKD, bKE, aFA, yn, bKF, DL, bKG, aFB, bKH, bKI, aFC, bKJ, bKK, bKL int32
	var aFD, tL, bKM, DM, bKN, aFE, bKO, bKP, aFF, aFG, bKQ, bKR, bKS, aFH, yo, bKT int32
	var DN, bKU, aFI, bKV, bKW, aFJ, bKX, bKY, bKZ, aFK, yp, bK0, DO, bK1, aFL, bK2 int32
	var bK3, aFM, aFN, bK4, aFO, bK5, bK6, aFP, iK, bK7, iL, DP, aFQ, bK8, bK9, aFR int32
	var aFS, aFT, oe, bLa, yq, bLb, bLc, aFU, bLd, bLe, Qo, aFV, bLf, aFW, bLg, aFX int32
	var bLh, pJ, aFY, bLi, aFZ, aF0, bLj, aF1, aF2, qy, aF3, aF4, bLk, bLl, yr, aF5 int32
	var aF6, iU, aF7, bLm, bLn, bLo, bLp, aF8, bLq, aF9, aGa, aGb, bLr, bLs, bLt, bLu int32
	var aGc, aGd, bLv, bLw, bLx, bLy, bLz, bLA, bLB, bLC, bLD, bLE, bLF, bLG, bLH, bLI int32
	var bLJ, aGe, DQ, bLK, bLL, bLM, Qp, bLN, aGf, ys, bLO, bLP, bLQ, aGg, aGh, aGi int32
	var bLR, aGj, aGk, bLS, bLT, aGl, bLU, bLV, aGm, bLW, bLX, aGn, bLY, Qq, aGo, bLZ int32
	var bL0, bL1, bL2, bL3, bL4, DR, bL5, bL6, yt, bL7, bL8, Qr, bL9, bMa, bMb, aGp int32
	var bMc, aGq, bMd, bMe, aGr, DS, bMf, bMg, aGs, bMh, bMi, bMj, Qs, Qt, Qu, Qv int32
	var aGt, aGu, aGv, bMk, aGw, yu, bMl, rR, Qw, DT, bMm, Qx, Qy, Qz, aGx, aGy int32
	var aGz, QA, aGA, QB, yv, aGB, QC, QD, QE, aGC, aGD, aGE, QF, aGF, QG, aGG int32
	var bMn, bMo, aGH, bMp, DU, bMq, aGI, aGJ, tM, bMr, jM, bMs, aGK, bMt, bMu, aGL int32
	var aGM, of, bMv, bMw, DV, bMx, bMy, bMz, aGN, bMA, QH, aGO, bMB, aGP, bMC, aGQ int32
	var bMD, aGR, rS, bME, bMF, bMG, bMH, DW, bMI, aGS, aGT, yw, bMJ, jN, bMK, aGU int32
	var bML, bMM, aGV, aGW, og, bMN, bMO, DX, bMP, bMQ, bMR, aGX, bMS, QI, aGY, bMT int32
	var aGZ, bMU, aG0, bMV, aG1, tN, bMW, bMX, bMY, DY, bMZ, aG2, aG3, tO, bM0, jO int32
	var bM1, aG4, bM2, bM3, aG5, aG6, oh, bM4, bM5, DZ, bM6, bM7, bM8, aG7, bM9, QJ int32
	var aG8, bNa, aG9, bNb, aHa, bNc, aHb, tP, bNd, QK, bNe, bNf, bNg, QL, bNh, D0 int32
	var bNi, aHc, yx, bNj, yy, bNk, aHd, bNl, bNm, aHe, yz, aHf, D1, bNn, aHg, yA int32
	var bNo, jP, bNp, aHh, bNq, bNr, aHi, aHj, aHk, oi, bNs, bNt, D2, bNu, bNv, bNw int32
	var aHl, bNx, QM, aHm, bNy, aHn, bNz, aHo, bNA, aHp, rT, bNB, bNC, aHq, aHr, bND int32
	var aHs, yB, bNE, jQ, bNF, aHt, bNG, bNH, aHu, aHv, oj, bNI, bNJ, D3, bNK, bNL int32
	var bNM, aHw, bNN, QN, aHx, bNO, aHy, bNP, aHz, bNQ, aHA, rU, bNR, bNS, bNT, bNU int32
	var bNV, bNW, aHB, yC, bNX, jR, bNY, aHC, bNZ, bN0, aHD, aHE, ok, bN1, bN2, D4 int32
	var bN3, bN4, bN5, aHF, bN6, QO, aHG, bN7, aHH, bN8, aHI, bN9, aHJ, rV, bOa, bOb int32
	var bOc, bOd, bOe, aHK, yD, bOf, jS, bOg, aHL, bOh, bOi, aHM, aHN, ol, bOj, bOk int32
	var D5, bOl, bOm, bOn, aHO, bOo, QP, aHP, bOp, aHQ, bOq, aHR, bOr, aHS, rW, bOs int32
	var bOt, bOu, bOv, bOw, aHT, yE, bOx, jT, bOy, aHU, bOz, bOA, aHV, aHW, om, bOB int32
	var bOC, D6, bOD, bOE, bOF, aHX, bOG, QQ, aHY, bOH, aHZ, bOI, aH0, bOJ, aH1, rX int32
	var QR, bOK, bOL, aH2, bOM, bON, bOO, aH3, bOP, aH4, yF, bOQ, jU, bOR, aH5, bOS int32
	var bOT, aH6, aH7, on, bOU, bOV, D7, bOW, bOX, bOY, aH8, bOZ, QS, aH9, bO0, aIa int32
	var bO1, aIb, bO2, aIc, rY, bO3, aId, bO4, bO5, bO6, bO7, aIe, tQ, bO8, jV, bO9 int32
	var aIf, bPa, bPb, aIg, aIh, oo, bPc, bPd, D8, bPe, bPf, bPg, aIi, bPh, QT, aIj int32
	var bPi, aIk, bPj, aIl, bPk, aIm, kh, aIn, aIo, yG, bPl, jW, bPm, aIp, bPn, bPo int32
	var aIq, aIr, op, bPp, bPq, D9, bPr, bPs, bPt, aIs, bPu, QU, aIt, bPv, aIu, bPw int32
	var aIv, bPx, aIw, rZ, bPy, aIx, bPz, aIy, QV, bPA, bPB, aIz, tR, bPC, jX, bPD int32
	var aIA, bPE, bPF, aIB, aIC, oq, bPG, bPH, Ea, bPI, bPJ, bPK, aID, bPL, QW, aIE int32
	var bPM, aIF, bPN, aIG, bPO, aIH, r0, bPP, QX, aII, bPQ, bPR, aIJ, yH, bPS, jY int32
	var bPT, aIK, bPU, bPV, aIL, aIM, or, bPW, bPX, Eb, bPY, bPZ, bP0, aIN, bP1, QY int32
	var aIO, bP2, aIP, bP3, aIQ, bP4, aIR, o3, bP5, aIS, yI, bP6, jZ, bP7, aIT, bP8 int32
	var bP9, aIU, aIV, os, bQa, bQb, Ec, bQc, bQd, bQe, aIW, bQf, QZ, aIX, bQg, aIY int32
	var bQh, aIZ, bQi, aI0, r1, bQj, bQk, bQl, bQm, bQn, aI1, yJ, bQo, j0, bQp, aI2 int32
	var bQq, bQr, aI3, aI4, ot, bQs, bQt, Ed, bQu, bQv, bQw, aI5, bQx, Q0, aI6, bQy int32
	var aI7, bQz, aI8, bQA, aI9, r2, bQB, aJa, bQC, bQD, aJb, bQE, bQF, aJc, Ee, bQG int32
	var j1, bQH, aJd, bQI, bQJ, aJe, Q1, ou, aJf, bQK, bQL, Ef, bQM, aJg, bQN, bQO int32
	var aJh, aJi, bQP, Q2, aJj, bQQ, aJk, bQR, aJl, aJm, bQS, aJn, aJo, tS, r3, bQT int32
	var bQU, aJp, aJq, bQV, bQW, bQX, j2, aJr, tT, ov, bQY, yK, bQZ, bQ0, aJs, bQ1 int32
	var bQ2, Q3, aJt, bQ3, aJu, bQ4, aJv, bQ5, aJw, r4, tU, bQ6, bQ7, Q4, bQ8, r5 int32
	var aJx, aJy, aJz, Q5, bQ9, aJA, Eg, Q6, aJB, ki, lv, bRa, yL, bRb, bRc, aJC int32
	var bRd, aJD, bRe, Q7, aJE, bRf, aJF, bRg, aJG, bRh, aJH, bRi, r6, qz, bRj, bRk int32
	var bRl, Q8, bRm, aJI, aJJ, bRn, aJK, bRo, bRp, aJL, aJM, iC, bRq, iD, Eh, aJN int32
	var bRr, bRs, aJO, bRt, aJP, ow, bRu, yM, bRv, bRw, aJQ, bRx, bRy, Q9, aJR, bRz int32
	var aJS, bRA, aJT, bRB, pK, aJU, bRC, aJV, aJW, bRD, aJX, aJY, qA, aJZ, aJ0, bRE int32
	var aJ1, bRF, bRG, bRH, bRI, iV, Ra, ox, aJ2, bRJ, bRK, Ei, bRL, aJ3, bRM, bRN int32
	var aJ4, aJ5, bRO, Rb, aJ6, bRP, aJ7, bRQ, aJ8, aJ9, bRR, aKa, aKb, eC, pL, bRS int32
	var aKc, bRT, bRU, bRV, bRW, aKd, bRX, bRY, bRZ, bR0, bR1, bR2, bR3, bR4, bR5, bR6 int32
	var bR7, bR8, bR9, bSa, bSb, bSc, Rc, Ej, bSd, aKe, aKf, Rd, lw, r7, lx, bSe int32
	var yN, bSf, bSg, aKg, bSh, bSi, Re, aKh, bSj, aKi, bSk, aKj, bSl, bSm, Ek, yO int32
	var aKk, aKl, bSn, bSo, bSp, aKm, yP, bSq, j3, bSr, aKn, bSs, bSt, aKo, aKp, oy int32
	var bSu, bSv, El, bSw, bSx, bSy, aKq, bSz, Rf, aKr, bSA, aKs, bSB, aKt, bSC, aKu int32
	var eN, Em, En, Eo, aKv, bSD, bSE, aKw, aKx, aKy, aKz, aKA, aKB, aKC, aKD, aKE int32
	var eG, aKF, aKG, oz, bSF, bSG, Ep, bSH, bSI, aKH, bSJ, bSK, Rg, aKI, bSL, aKJ int32
	var bSM, aKK, aKL, bSN, tV, tW, aKM, oA, bSO, bSP, Eq, bSQ, bSR, aKN, bSS, bST int32
	var Rh, aKO, bSU, aKP, bSV, aKQ, aKR, bSW, tX, iR, aKS, oB, bSX, bSY, Er, bSZ int32
	var bS0, aKT, bS1, bS2, Ri, aKU, bS3, aKV, bS4, aKW, j4, bS5, bS6, kx, Rj, bS7 int32
	var aKX, bS8, bS9, bTa, bTb, bTc, bTd, bTe, Rk, bTf, bTg, bTh, bTi, aKY, Rl, aKZ int32
	var bTj, bTk, bTl, aK0, bTm, aK1, aK2, Es, Rm, bTn, Rn, bTo, aK3, bTp, aK4, tY int32
	var tZ, aK5, bTq, bTr, Et, Ro, Rp, bTs, Eu, bTt, aK6, aK7, t0, bTu, Rq, Rr int32
	var aK8, bTv, bTw, bTx, Rs, bTy, bTz, Rt, Ru, Rv, Rw, bTA, aK9, Rx, bTB, bTC int32
	var Ry, aLa, bTD, bTE, Rz, bTF, bTG, aLb, t1, bTH, RA, RB, aLc, bTI, bTJ, bTK int32
	var RC, bTL, bTM, RD, RE, RF, yQ, bTN, bTO, aLd, bTP, bTQ, bTR, bTS, bTT, bTU int32
	var bTV, bTW, bTX, bTY, bTZ, bT0, bT1, bT2, aLe, bT3, aLf, bT4, aLg, bT5, aLh, bT6 int32
	var aLi, bT7, aLj, bT8, aLk, aLl, bT9, aLm, bUa, bUb, bUc, bUd, bUe, ab, ac, bUf int32
	var Ev, Ew, RG, RH, RI, RJ, RK, RL, RM, RN, Ex, RO, RP, RQ, RR, RS int32
	var RT, RU, RV, RW, RX, RY, RZ, R0, R1, R2, R3, R4, R5, R6, R7, R8 int32
	var R9, Sa, Sb, Sc, Sd, Se, Sf, Sg, Sh, Si, Sj, Sk, Sl, Sm, Sn, So int32
	var Sp, Sq, Sr, Ss, St, Su, Sv, Sw, Sx, Sy, Sz, SA, SB, SC, SD, SE int32
	var SF, SG, SH, SI, SJ, SK, t2, t3, t4, t5, t6, t7, t8, r8, t9, ua int32
	var ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq int32
	var ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG int32
	var uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW int32
	var uX, uY, uZ, u0, u1, u2, u3, bUg, SL, bUh, bUi, SM, aLn, bUj, bUk, bUl int32
	var bUm, aLo, aLp, bUn, bUo, bUp, Ey, bUq, bUr, Ez, aLq, u4, u5, u6, u7, u8 int32
	var u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo int32
	var vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU int32
	var vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9, wa int32
	var bUs, bUt, bUu, aLr, aLs, aLt, aLu, aLv, aLw, aLx, aLy, aLz, aLA, aLB, aLC, aLD int32
	var aLE, aLF, aLG, aLH, aLI, aLJ, aLK, aLL, aLM, aLN, aLO, aLP, aLQ, aLR, aLS, aLT int32
	var aLU, aLV, aLW, aLX, aLY, aLZ, aL0, aL1, aL2, aL3, aL4, aL5, aL6, aL7, aL8, aL9 int32
	var aMa, aMb, aMc, aMd, aMe, aMf, aMg, aMh, aMi, aMj, aMk, aMl, aMm, aMn, aMo, aMp int32
	var aMq, aMr, aMs, aMt, aMu, aMv, aMw, bUv, ly, lz, lA, lB, lC, lD, lE, ky int32
	var lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU int32
	var lV, lW, lX, lY, lZ, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh int32
	var mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx int32
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, bUw, bUx, SN, SO, SP int32
	var SQ, SR, SS, ST, aMx, yR, aMy, SU, SV, SW, SX, SY, SZ, S0, S1, S2 int32
	var S3, S4, S5, S6, S7, S8, aMz, S9, Ta, Tb, Tc, Td, Te, Tf, Tg, Th int32
	var Ti, Tj, Tk, Tl, Tm, Tn, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx int32
	var Ty, Tz, TA, TB, TC, TD, TE, TF, TG, TH, TI, TJ, TK, TL, TM, TN int32
	var TO, aMA, aMB, bUy, bUz, EA, bUA, bUB, EB, bUC, TP, bUD, bUE, EC, aMC, bUF int32
	var bUG, aMD, aME, aMF, aMG, aMH, aMI, aMJ, aMK, aML, aMM, aMN, aMO, aMP, aMQ, aMR int32
	var aMS, aMT, aMU, aMV, aMW, aMX, aMY, aMZ, aM0, aM1, aM2, aM3, aM4, aM5, aM6, aM7 int32
	var aM8, aM9, aNa, aNb, aNc, aNd, aNe, aNf, aNg, aNh, aNi, aNj, aNk, aNl, aNm, aNn int32
	var aNo, aNp, aNq, aNr, aNs, aNt, aNu, aNv, aNw, aNx, aNy, aNz, aNA, aNB, aNC, aND int32
	var aNE, aNF, aNG, aNH, aNI, bUH, aNJ, bUI, aNK, aNL, bUJ, bUK, bUL, ED, bUM, bUN int32
	var EE, bUO, aNM, aNN, aNO, aNP, aNQ, aNR, aNS, aNT, aNU, aNV, aNW, aNX, aNY, aNZ int32
	var aN0, aN1, aN2, aN3, aN4, aN5, aN6, aN7, aN8, aN9, aOa, aOb, aOc, aOd, aOe, aOf int32
	var aOg, aOh, aOi, aOj, aOk, aOl, aOm, aOn, aOo, aOp, aOq, aOr, aOs, aOt, aOu, aOv int32
	var aOw, aOx, aOy, aOz, aOA, aOB, aOC, aOD, aOE, aOF, aOG, aOH, aOI, aOJ, aOK, aOL int32
	var aOM, aON, aOO, aOP, aOQ, aOR, bUP, bUQ, aOS, aOT, aOU, aOV, aOW, aOX, aOY, aOZ int32
	var aO0, aO1, aO2, aO3, aO4, aO5, aO6, aO7, aO8, aO9, aPa, aPb, aPc, aPd, aPe, aPf int32
	var aPg, aPh, aPi, aPj, aPk, aPl, aPm, aPn, aPo, aPp, aPq, aPr, aPs, aPt, aPu, aPv int32
	var aPw, aPx, aPy, aPz, aPA, aPB, aPC, aPD, aPE, aPF, aPG, aPH, aPI, aPJ, aPK, aPL int32
	var aPM, aPN, aPO, aPP, aPQ, aPR, aPS, aPT, aPU, aPV, aPW, aPX, bUR, bUS, aPY, aPZ int32
	var aP0, aP1, aP2, aP3, aP4, aP5, aP6, TQ, aP7, aP8, aP9, aQa, aQb, aQc, aQd, aQe int32
	var aQf, aQg, aQh, aQi, aQj, aQk, aQl, aQm, aQn, aQo, aQp, aQq, aQr, aQs, aQt, aQu int32
	var aQv, aQw, aQx, aQy, aQz, aQA, aQB, aQC, aQD, aQE, aQF, aQG, aQH, aQI, aQJ, aQK int32
	var aQL, aQM, aQN, aQO, aQP, aQQ, aQR, aQS, aQT, aQU, aQV, aQW, aQX, aQY, aQZ, aQ0 int32
	var aQ1, bUT, bUU, TR, TS, TT, TU, TV, TW, TX, yS, wb, aQ2, TY, TZ, T1 int32
	var T2, T3, T4, T5, T6, T7, T8, T9, Ua, Ub, Uc, Ud, aQ3, Ue, Uf, Ug int32
	var Uh, Ui, Uj, Uk, Ul, Um, Un, Uo, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw int32
	var Ux, Uy, Uz, UA, UB, UC, UD, UE, UF, UG, UH, UI, UJ, UK, UL, UM int32
	var UN, UO, UP, UQ, UR, US, UT, bUV, bUW, aQ4, bUX, bUY, aQ5, bUZ, bU0, bU1 int32
	var bU2, EF, bU3, bU4, EG, bU5, aQ6, UU, UV, UW, UX, UY, UZ, U0, U1, EH int32
	var wc, U2, U3, U4, U5, U6, U7, U8, U9, Va, Vb, Vc, Vd, Ve, Vf, Vg int32
	var Vh, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp, Vq, Vr, Vs, Vt, Vu, Vv, Vw int32
	var Vx, Vy, Vz, VA, VB, VC, VD, VE, VF, VG, VH, VI, VJ, VK, VL, VM int32
	var VN, VO, VP, VQ, VR, VS, VT, VU, VV, VW, bU6, bU7, bU8, bU9, EI, bVa int32
	var bVb, EJ, bVc, aQ7, aQ8, aQ9, aRa, aRb, aRc, aRd, VX, aRe, aRf, aRg, aRh, aRi int32
	var aRj, aRk, aRl, aRm, aRn, aRo, aRp, aRq, aRr, aRs, aRt, aRu, aRv, aRw, aRx, aRy int32
	var aRz, aRA, aRB, aRC, aRD, aRE, aRF, aRG, aRH, aRI, aRJ, aRK, aRL, aRM, aRN, aRO int32
	var aRP, aRQ, aRR, aRS, aRT, aRU, aRV, aRW, aRX, aRY, aRZ, aR0, aR1, aR2, aR3, aR4 int32
	var aR5, aR6, aR7, aR8, bVd, aR9, aSa, aSb, aSc, aSd, aSe, VY, aSf, aSg, aSh, aSi int32
	var aSj, aSk, aSl, aSm, aSn, aSo, aSp, aSq, aSr, aSs, aSt, aSu, aSv, aSw, aSx, aSy int32
	var aSz, aSA, aSB, aSC, aSD, aSE, aSF, aSG, aSH, aSI, aSJ, aSK, aSL, aSM, aSN, aSO int32
	var aSP, aSQ, aSR, aSS, aST, aSU, aSV, aSW, aSX, aSY, aSZ, aS0, aS1, aS2, aS3, aS4 int32
	var aS5, aS6, aS7, aS8, aS9, aTa, bVe, EK, EL, EM, EN, EO, EP, EQ, VZ, wd int32
	var V0, ER, ES, ET, EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5 int32
	var V1, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk int32
	var Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA int32
	var FB, FC, FD, FE, FF, FG, FH, FI, FJ, FK, FL, bVf, bVg, FM, FN, FO int32
	var FP, FQ, FR, FS, we, V2, V3, FT, FU, FV, FW, FX, FY, FZ, F0, F1 int32
	var F2, F3, F4, F5, F6, F7, V4, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg int32
	var Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw int32
	var Gx, Gy, Gz, GA, GB, GC, GD, GE, GF, GG, GH, GI, GJ, GK, GL, GM int32
	var GN, bVh, bVi, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, r9, qB, bVj, bVk int32
	var bVl, V5, wf, aTb, aTc, bVm, aTd, kj, mJ, bVn, yT, bVo, bVp, aTe, bVq, aTf int32
	var bVr, V6, aTg, bVs, aTh, bVt, aTi, bVu, qC, qD, bVv, aTj, bVw, aTk, bVx, GO int32
	var GP, GQ, GR, GS, GT, GU, V7, yU, V8, V9, GV, GW, GX, GY, GZ, G1 int32
	var G2, G3, G4, G5, G6, G7, G8, G9, Ha, Wa, Hb, Hc, Hd, He, Hf, Hg int32
	var Hh, Hi, Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu, Hv, Hw int32
	var Hx, Hy, Hz, HA, HB, HC, HD, HE, HF, HG, HH, HI, HJ, HK, HL, HM int32
	var HN, HO, HP, HQ, bVy, HR, HS, HT, HU, HV, HW, HX, Wb, wg, Wc, HY int32
	var HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, Ia, Ib, Ic, Wd, Id int32
	var Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir, Is, It int32
	var Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE, IF, IG, IH, II, IJ int32
	var IK, IL, IM, IN, IO, IP, IQ, IR, IS, bVz, bVA, ht, hu, hv, hw, hx int32
	var hy, hz, hp, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int32
	var ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, bVB, fr, fs, ft int32
	var fu, fv, fw, fx, fp, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, bVC, We int32
	var Wf, Wg, Wh, Wi, Wj, IT, Wk, Wl, Wm, Wn, Wo, Wp, Wq, Wr, Ws, Wt int32
	var Wu, Wv, Ww, Wx, Wy, Wz, WA, WB, WC, WD, WE, WF, WG, WH, WI, WJ int32
	var WK, WL, WM, WN, WO, WP, WQ, WR, WS, WT, WU, WV, WW, WX, WY, WZ int32
	var W0, W1, W2, W3, W4, W5, W6, W7, W8, W9, Xa, Xb, Xc, Xd, Xe, Xf int32
	var bVD, aTl, aTm, aTn, aTo, aTp, aTq, Xg, aTr, aTs, aTt, aTu, aTv, aTw, aTx, aTy int32
	var aTz, aTA, aTB, aTC, aTD, aTE, aTF, aTG, aTH, aTI, aTJ, aTK, aTL, aTM, aTN, aTO int32
	var aTP, aTQ, aTR, aTS, aTT, aTU, aTV, aTW, aTX, aTY, aTZ, aT0, aT1, aT2, aT3, aT4 int32
	var aT5, aT6, aT7, aT8, aT9, aUa, aUb, aUc, aUd, aUe, aUf, aUg, aUh, aUi, aUj, aUk int32
	var aUl, aUm, bVE, aUn, aUo, aUp, aUq, aUr, aUs, Xh, aUt, aUu, aUv, aUw, aUx, aUy int32
	var aUz, aUA, aUB, aUC, aUD, aUE, aUF, aUG, aUH, aUI, aUJ, aUK, aUL, aUM, aUN, aUO int32
	var aUP, aUQ, aUR, aUS, aUT, aUU, aUV, aUW, aUX, aUY, aUZ, aU0, aU1, aU2, aU3, aU4 int32
	var aU5, aU6, aU7, aU8, aU9, aVa, aVb, aVc, aVd, aVe, aVf, aVg, aVh, aVi, aVj, aVk int32
	var aVl, aVm, aVn, aVo, bVF, aVp, aVq, aVr, aVs, aVt, aVu, Xi, aVv, aVw, aVx, aVy int32
	var aVz, aVA, aVB, aVC, aVD, aVE, aVF, aVG, aVH, aVI, aVJ, aVK, aVL, aVM, aVN, aVO int32
	var aVP, aVQ, aVR, aVS, aVT, aVU, aVV, aVW, aVX, aVY, aVZ, aV0, aV1, aV2, aV3, aV4 int32
	var aV5, aV6, aV7, aV8, aV9, aWa, aWb, aWc, aWd, aWe, aWf, aWg, aWh, aWi, aWj, aWk int32
	var aWl, aWm, aWn, aWo, aWp, aWq, bVG, aWr, aWs, aWt, aWu, aWv, aWw, Xj, aWx, aWy int32
	var aWz, aWA, aWB, aWC, aWD, aWE, aWF, aWG, aWH, aWI, aWJ, aWK, aWL, aWM, aWN, aWO int32
	var aWP, aWQ, aWR, aWS, aWT, aWU, aWV, aWW, aWX, aWY, aWZ, aW0, aW1, aW2, aW3, aW4 int32
	var aW5, aW6, aW7, aW8, aW9, aXa, aXb, aXc, aXd, aXe, aXf, aXg, aXh, aXi, aXj, aXk int32
	var aXl, aXm, aXn, aXo, aXp, aXq, aXr, aXs, bVH, aXt, aXu, aXv, aXw, aXx, aXy, Xk int32
	var aXz, aXA, aXB, aXC, aXD, aXE, aXF, aXG, aXH, aXI, aXJ, aXK, aXL, aXM, aXN, aXO int32
	var aXP, aXQ, aXR, aXS, aXT, aXU, aXV, aXW, aXX, aXY, aXZ, aX0, aX1, aX2, aX3, aX4 int32
	var aX5, aX6, aX7, aX8, aX9, aYa, aYb, aYc, aYd, aYe, aYf, aYg, aYh, aYi, aYj, aYk int32
	var aYl, aYm, aYn, aYo, aYp, aYq, aYr, aYs, aYt, aYu, bVI, aYv, aYw, aYx, aYy, aYz int32
	var aYA, Xl, aYB, aYC, aYD, aYE, aYF, aYG, aYH, aYI, aYJ, aYK, aYL, aYM, aYN, aYO int32
	var aYP, aYQ, aYR, aYS, aYT, aYU, aYV, aYW, aYX, aYY, aYZ, aY0, aY1, aY2, aY3, aY4 int32
	var aY5, aY6, aY7, aY8, aY9, aZa, aZb, aZc, aZd, aZe, aZf, aZg, aZh, aZi, aZj, aZk int32
	var aZl, aZm, aZn, aZo, aZp, aZq, aZr, aZs, aZt, aZu, aZv, aZw, bVJ, aZx, aZy, aZz int32
	var aZA, aZB, aZC, Xm, aZD, aZE, aZF, aZG, aZH, aZI, aZJ, aZK, aZL, aZM, aZN, aZO int32
	var aZP, aZQ, aZR, aZS, aZT, aZU, aZV, aZW, aZX, aZY, aZZ, aZ0, aZ1, aZ2, aZ3, aZ4 int32
	var aZ5, aZ6, aZ7, aZ8, aZ9, a0a, a0b, a0c, a0d, a0e, a0f, a0g, a0h, a0i, a0j, a0k int32
	var a0l, a0m, a0n, a0o, a0p, a0q, a0r, a0s, a0t, a0u, a0v, a0w, a0x, a0y, bVK, a0z int32
	var a0A, a0B, a0C, a0D, a0E, Xn, a0F, a0G, a0H, a0I, a0J, a0K, a0L, a0M, a0N, a0O int32
	var a0P, a0Q, a0R, a0S, a0T, a0U, a0V, a0W, a0X, a0Y, a0Z, a00, a01, a02, a03, a04 int32
	var a05, a06, a07, a08, a09, a1a, a1b, a1c, a1d, a1e, a1f, a1g, a1h, a1i, a1j, a1k int32
	var a1l, a1m, a1n, a1o, a1p, a1q, a1r, a1s, a1t, a1u, a1v, a1w, a1x, a1y, a1z, a1A int32
	var bVL, a1B, a1C, a1D, a1E, a1F, a1G, Xo, a1H, a1I, a1J, a1K, a1L, a1M, a1N, a1O int32
	var a1P, a1Q, a1R, a1S, a1T, a1U, a1V, a1W, a1X, a1Y, a1Z, a10, a11, a12, a13, a14 int32
	var a15, a16, a17, a18, a19, a2a, a2b, a2c, a2d, a2e, a2f, a2g, a2h, a2i, a2j, a2k int32
	var a2l, a2m, a2n, a2o, a2p, a2q, a2r, a2s, a2t, a2u, a2v, a2w, a2x, a2y, a2z, a2A int32
	var a2B, a2C, bVM, a2D, a2E, a2F, a2G, a2H, a2I, Xp, a2J, a2K, a2L, a2M, a2N, a2O int32
	var a2P, a2Q, a2R, a2S, a2T, a2U, a2V, a2W, a2X, a2Y, a2Z, a20, a21, a22, a23, a24 int32
	var a25, a26, a27, a28, a29, a3a, a3b, a3c, a3d, a3e, a3f, a3g, a3h, a3i, a3j, a3k int32
	var a3l, a3m, a3n, a3o, a3p, a3q, a3r, a3s, a3t, a3u, a3v, a3w, a3x, a3y, a3z, a3A int32
	var a3B, a3C, a3D, a3E, bVN, a3F, a3G, a3H, a3I, a3J, a3K, Xq, a3L, a3M, a3N, a3O int32
	var a3P, a3Q, a3R, a3S, a3T, a3U, a3V, a3W, a3X, a3Y, a3Z, a30, a31, a32, a33, a34 int32
	var a35, a36, a37, a38, a39, a4a, a4b, a4c, a4d, a4e, a4f, a4g, a4h, a4i, a4j, a4k int32
	var a4l, a4m, a4n, a4o, a4p, a4q, a4r, a4s, a4t, a4u, a4v, a4w, a4x, a4y, a4z, a4A int32
	var a4B, a4C, a4D, a4E, a4F, a4G, bVO, a4H, a4I, a4J, a4K, a4L, a4M, Xr, a4N, a4O int32
	var a4P, a4Q, a4R, a4S, a4T, a4U, a4V, a4W, a4X, a4Y, a4Z, a40, a41, a42, a43, a44 int32
	var a45, a46, a47, a48, a49, a5a, a5b, a5c, a5d, a5e, a5f, a5g, a5h, a5i, a5j, a5k int32
	var a5l, a5m, a5n, a5o, a5p, a5q, a5r, a5s, a5t, a5u, a5v, a5w, a5x, a5y, a5z, a5A int32
	var a5B, a5C, a5D, a5E, a5F, a5G, a5H, a5I, bVP, a5J, a5K, a5L, a5M, a5N, a5O, Xs int32
	var a5P, a5Q, a5R, a5S, a5T, a5U, a5V, a5W, a5X, a5Y, a5Z, a50, a51, a52, a53, a54 int32
	var a55, a56, a57, a58, a59, a6a, a6b, a6c, a6d, a6e, a6f, a6g, a6h, a6i, a6j, a6k int32
	var a6l, a6m, a6n, a6o, a6p, a6q, a6r, a6s, a6t, a6u, a6v, a6w, a6x, a6y, a6z, a6A int32
	var a6B, a6C, a6D, a6E, a6F, a6G, a6H, a6I, a6J, a6K, bVQ, a6L, a6M, a6N, a6O, a6P int32
	var a6Q, Xt, a6R, a6S, a6T, a6U, a6V, a6W, a6X, a6Y, a6Z, a60, a61, a62, a63, a64 int32
	var a65, a66, a67, a68, a69, a7a, a7b, a7c, a7d, a7e, a7f, a7g, a7h, a7i, a7j, a7k int32
	var a7l, a7m, a7n, a7o, a7p, a7q, a7r, a7s, a7t, a7u, a7v, a7w, a7x, a7y, a7z, a7A int32
	var a7B, a7C, a7D, a7E, a7F, a7G, a7H, a7I, a7J, a7K, a7L, a7M, bVR, a7N, a7O, a7P int32
	var a7Q, a7R, a7S, Xu, a7T, a7U, a7V, a7W, a7X, a7Y, a7Z, a70, a71, a72, a73, a74 int32
	var a75, a76, a77, a78, a79, a8a, a8b, a8c, a8d, a8e, a8f, a8g, a8h, a8i, a8j, a8k int32
	var a8l, a8m, a8n, a8o, a8p, a8q, a8r, a8s, a8t, a8u, a8v, a8w, a8x, a8y, a8z, a8A int32
	var a8B, a8C, a8D, a8E, a8F, a8G, a8H, a8I, a8J, a8K, a8L, a8M, a8N, a8O, bVS, a8P int32
	var a8Q, a8R, a8S, a8T, a8U, Xv, a8V, a8W, a8X, a8Y, a8Z, a80, a81, a82, a83, a84 int32
	var a85, a86, a87, a88, a89, a9a, a9b, a9c, a9d, a9e, a9f, a9g, a9h, a9i, a9j, a9k int32
	var a9l, a9m, a9n, a9o, a9p, a9q, a9r, a9s, a9t, a9u, a9v, a9w, a9x, a9y, a9z, a9A int32
	var a9B, a9C, a9D, a9E, a9F, a9G, a9H, a9I, a9J, a9K, a9L, a9M, a9N, a9O, a9P, a9Q int32
	var bVT, Xw, Xx, Xy, Xz, XA, XB, XC, a9R, yV, a9S, XD, XE, XF, XG, XH int32
	var XI, XJ, XK, XL, XM, XN, XO, XP, XQ, XR, a9T, XS, XT, XU, XV, XW int32
	var XX, XY, XZ, X0, X1, X2, X3, X4, X5, X6, X7, X8, X9, Ya, Yb, Yc int32
	var Yd, Ye, Yf, Yg, Yh, Yi, Yj, Yk, Yl, Ym, Yn, Yo, Yp, Yq, Yr, Ys int32
	var Yt, Yu, Yv, Yw, Yx, bVU, bVV, Yy, Yz, YA, YB, YC, YD, YE, yW, a9U int32
	var YF, YG, YH, YI, YJ, YK, YL, YM, YN, YO, YP, YQ, YR, YS, YT, a9V int32
	var YU, YV, YW, YX, YY, YZ, Y0, Y1, Y2, Y3, Y4, Y5, Y6, Y7, Y8, Y9 int32
	var Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm, Zn, Zo, Zp int32
	var Zq, Zr, Zs, Zt, Zu, Zv, Zw, Zx, Zy, Zz, a9W, bVW, bVX, ZA, ZB, ZC int32
	var ZD, ZE, ZF, ZG, a9X, yX, a9Y, ZH, ZI, ZJ, ZK, ZL, ZM, ZN, ZO, ZP int32
	var ZQ, ZR, ZS, ZT, ZU, ZV, a9Z, ZW, ZX, ZY, ZZ, Z0, Z1, Z2, Z3, Z4 int32
	var Z5, Z6, Z7, Z8, Z9, aaa, aab, aac, aad, aae, aaf, aag, aah, aai, aaj, aak int32
	var aal, aam, aan, aao, aap, aaq, aar, aas, aat, aau, aav, aaw, aax, aay, aaz, aaA int32
	var aaB, bVY, bVZ, aaC, aaD, aaE, aaF, aaG, aaH, aaI, yY, a90, aaJ, aaK, aaL, aaM int32
	var aaN, aaO, aaP, aaQ, aaR, aaS, aaT, aaU, aaV, aaW, aaX, a91, aaY, aaZ, aa0, aa1 int32
	var aa2, aa3, aa4, aa5, aa6, aa7, aa8, aa9, aba, abb, abc, abd, abe, abf, abg, abh int32
	var abi, abj, abk, abl, abm, abn, abo, abp, abq, abr, abs, abt, abu, abv, abw, abx int32
	var aby, abz, abA, abB, abC, abD, a92, bV0, bV1, abE, abF, abG, abH, abI, abJ, abK int32
	var a93, yZ, a94, abL, abM, abN, abO, abP, abQ, abR, abS, abT, abU, abV, abW, abX int32
	var abY, abZ, a95, ab0, ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, acb, acc int32
	var acd, ace, acf, acg, ach, aci, acj, ack, acl, acm, acn, aco, acp, acq, acr, acs int32
	var act, acu, acv, acw, acx, acy, acz, acA, acB, acC, acD, acE, acF, bV2, bV3, acG int32
	var acH, acI, acJ, acK, acL, acM, a96, y0, a97, acN, acO, acP, acQ, acR, acS, acT int32
	var acU, acV, acW, acX, acY, acZ, ac0, ac1, a98, ac2, ac3, ac4, ac5, ac6, ac7, ac8 int32
	var ac9, ada, adb, adc, add, ade, adf, adg, adh, adi, adj, adk, adl, adm, adn, ado int32
	var adp, adq, adr, ads, adt, adu, adv, adw, adx, ady, adz, adA, adB, adC, adD, adE int32
	var adF, adG, adH, bV4, bV5, adI, adJ, adK, adL, adM, adN, adO, y1, a99, adP, adQ int32
	var adR, adS, adT, adU, adV, adW, adX, adY, adZ, ad0, ad1, ad2, ad3, baa, ad4, ad5 int32
	var ad6, ad7, ad8, ad9, aea, aeb, aec, aed, aee, aef, aeg, aeh, aei, aej, aek, ael int32
	var aem, aen, aeo, aep, aeq, aer, aes, aet, aeu, aev, aew, aex, aey, aez, aeA, aeB int32
	var aeC, aeD, aeE, aeF, aeG, aeH, aeI, aeJ, bab, bV6, bV7, bac, bad, bae, baf, bag int32
	var bah, bai, aeK, baj, bak, bal, bam, ban, bao, bap, baq, bar, bas, bat, bau, bav int32
	var baw, bax, bay, baz, baA, baB, baC, baD, baE, baF, baG, baH, baI, baJ, baK, baL int32
	var baM, baN, baO, baP, baQ, baR, baS, baT, baU, baV, baW, baX, baY, baZ, ba0, ba1 int32
	var ba2, ba3, ba4, ba5, ba6, ba7, ba8, ba9, bba, bbb, bbc, bbd, bbe, bV8, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bV9, dp, dq, dr, ds, dl, dt, d7, du int32
	var d8, d9, d4, ea, eb, ec, ed, ee, dv, ef, dw, dx, eg, dy, eh, ei int32
	var dz, dA, dB, ej, dC, dm, dD, dE, d5, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, ek, el, dR, dS, dT, dU, dV, em, en, d6, eo int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, ep, eq, er, es, aeL, bWa, sa, bbf int32
	var aeM, aeN, bbg, bbh, y2, IU, bWb, bWc, y3, bWd, bWe, bWf, bWg, bWh, bWi, bbi int32
	var aeO, y4, bbj, bbk, bWj, eR, eX, eY, eZ, e0, fq, gu, eD, ez, eP, e1 int32
	var hf, e2, hg, e3, e4, gx, eS, eT, e5, e6, eQ, eU, hh, hi, e7, e8 int32
	var eV, e9, fa, eW, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, hj, bbl int32
	var bWk, bbm, qE, bWl, qF, bbn, bbo, bbp, wh, bWm, bWn, mK, IV, bbq, oC, bWo int32
	var y5, bWp, bWq, bbr, bWr, bWs, aeP, bbs, bWt, bbt, bWu, bbu, bWv, pM, bbv, bWw int32
	var bbw, bbx, bWx, bby, bbz, qG, bbA, bbB, bbC, bWy, bWz, bWA, bWB, bbD, bWC, bWD int32
	var bWE, bWF, bbE, bWG, bbF, oD, k5, o4, oE, eO, oF, hk, o5, mL, iW, o6 int32
	var o7, kz, o8, pN, oG, o9, fn, pa, pb, pc, pd, pe, pf, pg, ph, pi int32
	var pj, pk, pl, oH, pm, pn, oI, po, pp, pq, wi, aeQ, bbG, bbH, y6, bWH int32
	var iw, aeR, hl, IW, oJ, bbI, wj, bbJ, IX, sb, aeS, IY, bWI, bWJ, IZ, bWK int32
	var bbK, bWL, bWM, aeT, bWN, bWO, bWP, bWQ, aeU, bWR, aeV, aeW, I0, I1, iM, bbL int32
	var bbM, bbN, bbO, wk, aeX, aeY, I2, bbP, bWS, bbQ, bWT, bWU, aeZ, bWV, bbR, bbS int32
	var bbT, ae0, bWW, bWX, ae1, bWY, bbU, bWZ, bW0, bW1, bW2, bbV, bbW, bbX, bbY, i0 int32
	var i1 int32
	var bW3, bW4, bbZ, bb0, bW5, bW6, bW7, bW8 int64
	_, _, _ = bkJ, bk9, bL1
	pr = 0
	bb1 = m.G0
	eu = bb1 - 240
	m.G0 = eu
	if l4&536584128 != 0 {
		i0 = -34
		i1 = eu
		goto y
	}
	ae2 = -51
	ae3 = 0
	if base.B2i32(l5 == ae3)|base.B2i32(l0 == ae3) != 0 {
		i0 = ae2
		i1 = eu
		goto y
	}
	if l1|l2 != 0 {
		goto gP
	}
	i2 = 9059171
gQ:
	if i2 == 0 {
		i0 = ae2
		i1 = eu
		goto y
	}
	if l2 == -1 {
		goto gR
	}
	qH = l2
	ae4 = pr
gS:
	if uint32(qH) < uint32(l3) {
		goto gT
	}
	bb3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bb3 != 1346589253 {
		goto gU
	}
	ae5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ae5&7 != 1 {
		goto gV
	}
	if l4&32 != 0 {
		goto gW
	}
	I3 = int32(uint32(l4)>>4) & 1
gX:
	*(*uint16)(unsafe.Add(a, uint32(eu)+68)) = uint16(I3)
	wl = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if I3 != 0 {
		goto gY
	}
gZ:
	if l6 == 0 {
		goto el
	}
	bb4 = *(*int32)(unsafe.Add(a, uint32(l6)+28))
	if wl&8388608|base.B2i32(bb4 == -1) != 0 {
		goto el
	}
	i0 = -56
	i1 = eu
y:
	m.G0 = i1 + 240
	m.StepsLeft = c
	return i0
gP:
	i2 = l1
	goto gQ
gR:
	y7 = 0
g0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bb2 = int32(*(*uint8)(unsafe.Add(a, uint32(i2+y7))))
	if bb2 == 0 {
		qH = y7
		ae4 = 1
		goto gS
	}
	y7 = y7 + 1
	goto g0
gT:
	i0 = -33
	i1 = eu
	goto y
gU:
	i0 = -31
	i1 = eu
	goto y
gV:
	i0 = -32
	i1 = eu
	goto y
gW:
	I3 = 2
	goto gX
gY:
	if (l4|wl)&536870912 != 0 {
		i0 = -34
		i1 = eu
		goto y
	}
	goto gZ
el:
	bb5 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+49)))
	if bb5&1 != 0 {
		goto g1
	}
g2:
	I4 = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+44)) = I4
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = I4
	*(*int32)(unsafe.Add(a, uint32(eu)+88)) = i2
	ix = l5 + 44
	qI = qH + i2
	pO = l3 + i2
	wm = wl & 524288
	if wm == I4 {
		zf = pr
		zg = pO
		sd = qI
		goto cw
	}
	I5 = wl & 67108864
	if I5 != 0 {
		goto g3
	}
	ae6 = l4 & 1073741824
g4:
	if ae6 != 0 {
		zf = pr
		zg = pO
		sd = qI
		goto cw
	}
	if I5 != 0 {
		goto g5
	}
	if uint32(qH) <= uint32(l3) {
		goto em
	}
	bcd = int32(*(*int8)(unsafe.Add(a, uint32(pO))))
	if -65 < bcd {
		goto em
	}
	if l3 != 0 {
		goto g6
	}
	ae8 = -22
g7:
	i0 = ae8
	i1 = eu
	goto y
g1:
	bb6 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	bb7 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bb8 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = c - 1
	m.T0[bb8].(func(*base.Module, int32, int32))(m, bb6, bb7)
	a = m.M
	c = m.StepsLeft
	bb9 = m.ExcPending
	if bb9 == 0 {
		bca = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+49)))
		bcb = bca & 254
		*(*uint8)(unsafe.Add(a, uint32(l5)+49)) = uint8(bcb)
		goto g2
	}
ad:
	m.StepsLeft = c
	return 0
cw:
	*(*int32)(unsafe.Add(a, uint32(eu)+200)) = i2
	*(*int32)(unsafe.Add(a, uint32(eu)+176)) = 2
	*(*int32)(unsafe.Add(a, uint32(eu)+84)) = i2
	*(*int32)(unsafe.Add(a, uint32(eu)+60)) = l3
	if l6 != 0 {
		goto g8
	}
	Jd = l0
g9:
	bcr = *(*int32)(unsafe.Add(a, uint32(Jd)+8))
	*(*int32)(unsafe.Add(a, uint32(eu)+16)) = bcr
	bW3 = *(*int64)(unsafe.Add(a, uint32(Jd)))
	*(*int64)(unsafe.Add(a, uint32(eu)+8)) = bW3
	*(*int32)(unsafe.Add(a, uint32(eu)+92)) = sd
	*(*int32)(unsafe.Add(a, uint32(eu)+204)) = sd - i2
	if l6 != 0 {
		goto ha
	}
	se = 10959488
hb:
	bW4 = *(*int64)(unsafe.Add(a, uint32(se)+12))
	*(*int64)(unsafe.Add(a, uint32(eu)+164)) = base.I64_rotl(bW4, int64(32))
	afj = *(*int32)(unsafe.Add(a, uint32(se)+28))
	Je = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(eu)+160)) = eu + 176
	*(*int32)(unsafe.Add(a, uint32(eu)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(eu)+96)) = qI
	Jf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Jg = 1
	*(*int32)(unsafe.Add(a, uint32(eu)+40)) = int32(uint32(Je)>>12) & Jg
	bbZ = 0
	*(*int64)(unsafe.Add(a, uint32(eu)+144)) = bbZ
	*(*int32)(unsafe.Add(a, uint32(eu)+136)) = Jf
	*(*int64)(unsafe.Add(a, uint32(eu)+112)) = bbZ
	afk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	*(*uint16)(unsafe.Add(a, uint32(eu)+72)) = uint16(afk)
	afl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	*(*uint16)(unsafe.Add(a, uint32(eu)+74)) = uint16(afl)
	bcs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+96)))
	*(*uint16)(unsafe.Add(a, uint32(eu)+70)) = uint16(bcs)
	bct = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if bct != 0 {
		goto hc
	}
	afm = int32(uint32(Je)>>13) & Jg
hd:
	*(*int32)(unsafe.Add(a, uint32(eu)+44)) = afm
	afn = l0 + 112
	*(*int32)(unsafe.Add(a, uint32(eu)+76)) = afn
	*(*int32)(unsafe.Add(a, uint32(eu)+80)) = afn + afl*afk
	bcu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
	switch bcu - 1 {
	case 0:
		goto he
	case 1:
		goto hf
	case 2:
		goto hg
	case 3:
		goto hh
	case 4:
		goto hi
	case 5:
		goto hj
	default:
		i0 = -44
		i1 = eu
		goto y
	}
g3:
	ae6 = 0
	goto g4
en:
	gy = afb
eo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	I7 = qH + i2 - gy
	gz = gy
hk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if I7 == 0 {
		goto hl
	}
	y9 = I7 - 1
	mM = int32(*(*int8)(unsafe.Add(a, uint32(gz))))
	if 0 <= mM {
		zd = y9
		ze = gz
		goto cx
	}
	if uint32(mM) <= 4294967231 {
		goto hm
	}
	if 4294967294 <= uint32(mM) {
		goto hn
	}
	afc = mM & 255
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(afc&63)+uint32(_consts[0]))))
	if uint32(y9) < uint32(sc) {
		goto ho
	}
hp:
	za = gz + 1
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+1)))
	if qK&192 != 128 {
		goto hq
	}
	I8 = y9 - sc
	switch sc - 1 {
	case 0:
		goto hr
	case 1:
		goto hs
	case 2:
		goto ht
	case 3:
		goto hu
	case 4:
		goto hv
	default:
	}
	if uint32(sc) < 4 {
		goto ep
	}
	Jb = za
	Jc = -14
eq:
	*(*int32)(unsafe.Add(a, uint32(ix))) = Jb - (gy + sc)
	hq = Jc
s:
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = hq
	if hq == 0 {
		goto hw
	}
	aff = *(*int32)(unsafe.Add(a, uint32(ix)))
	afg = aff + (gy - i2)
	*(*int32)(unsafe.Add(a, uint32(ix))) = afg
	afh = 0
	if base.B2i32(I5 == afh)|base.B2i32(afh < hq) != 0 {
		i0 = hq
		i1 = eu
		goto y
	}
	afi = afg + i2
	if uint32(wo) <= uint32(afi) {
		goto hx
	}
	qL = gy + aff + 1
hy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+88)) = qL
	if uint32(wo) <= uint32(qL) {
		goto hz
	}
	bcq = int32(*(*int8)(unsafe.Add(a, uint32(qL))))
	if bcq < -64 {
		qL = qL + 1
		goto hy
	}
	gy = qL
	goto eo
er:
	bce = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	wn = I6
	y8 = bce
es:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(y8 == 0)|base.B2i32(uint32(wn) <= uint32(i2)) != 0 {
		afb = wn
		wo = I6
		goto en
	}
	ae9 = 1
	afa = y8 - ae9
	qJ = wn - ae9
hA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+88)) = qJ
	if uint32(qJ) <= uint32(i2) {
		wn = qJ
		y8 = afa
		goto es
	}
	bcf = int32(*(*int8)(unsafe.Add(a, uint32(qJ))))
	if bcf < -64 {
		qJ = qJ - 1
		goto hA
	}
	wn = qJ
	y8 = afa
	goto es
et:
	*(*int32)(unsafe.Add(a, uint32(eu)+88)) = pP
	if ae7&1 == 0 {
		afb = pP
		wo = pP
		goto en
	}
	I6 = pP
	goto er
g5:
	pP = pO
	ae7 = 1
hB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(qI) <= uint32(pP) {
		goto et
	}
	bcc = int32(*(*int8)(unsafe.Add(a, uint32(pP))))
	if -65 < bcc {
		goto et
	}
	pP = pP + 1
	ae7 = 0
	goto hB
em:
	*(*int32)(unsafe.Add(a, uint32(eu)+88)) = pO
	I6 = pO
	goto er
g6:
	ae8 = -36
	goto g7
eu:
	*(*int32)(unsafe.Add(a, uint32(ix))) = gz - gy
	hq = -10
	goto s
hC:
	*(*int32)(unsafe.Add(a, uint32(ix))) = gz - gy
	hq = -9
	goto s
dq:
	goto hC
hl:
	hq = 0
	goto s
cx:
	I7 = zd
	gz = ze + 1
	goto hk
hm:
	*(*int32)(unsafe.Add(a, uint32(ix))) = gz - gy
	hq = -22
	goto s
hn:
	*(*int32)(unsafe.Add(a, uint32(ix))) = gz - gy
	hq = -23
	goto s
ep:
	zd = I8
	ze = za
	goto cx
hD:
	zd = I8
	ze = zb
	goto cx
hE:
	zd = I8
	ze = zc
	goto cx
hF:
	hq = -3 - afd&255
	goto s
ho:
	*(*int32)(unsafe.Add(a, uint32(ix))) = gz - gy
	afd = sc + (y9 ^ -1)
	if uint32(afd&255) < 5 {
		goto hF
	}
	goto hp
hq:
	*(*int32)(unsafe.Add(a, uint32(ix))) = za + (gy ^ -1)
	hq = -8
	goto s
hv:
	bcm = int32(*(*int8)(unsafe.Add(a, uint32(gz)+2)))
	if -64 <= bcm {
		goto dq
	}
	bcn = int32(*(*int8)(unsafe.Add(a, uint32(gz)+3)))
	if -64 <= bcn {
		goto eu
	}
	bco = int32(*(*int8)(unsafe.Add(a, uint32(gz)+4)))
	if -64 <= bco {
		goto hG
	}
	Ja = gz + 5
	bcp = int32(*(*int8)(unsafe.Add(a, uint32(gz)+5)))
	if -64 <= bcp {
		goto hH
	}
	if qK&60|base.B2i32(mM != -4) != 0 {
		Jb = Ja
		Jc = -14
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = Ja - gy - 5
	hq = -21
	goto s
hu:
	bcj = int32(*(*int8)(unsafe.Add(a, uint32(gz)+2)))
	if -64 <= bcj {
		goto dq
	}
	bck = int32(*(*int8)(unsafe.Add(a, uint32(gz)+3)))
	if -64 <= bck {
		goto eu
	}
	I9 = gz + 4
	bcl = int32(*(*int8)(unsafe.Add(a, uint32(gz)+4)))
	if -64 <= bcl {
		goto hI
	}
	if qK&56|base.B2i32(mM != -8) != 0 {
		Jb = I9
		Jc = -13
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = I9 - gy - 4
	hq = -20
	goto s
ht:
	bch = int32(*(*int8)(unsafe.Add(a, uint32(gz)+2)))
	if -64 <= bch {
		goto dq
	}
	zc = gz + 3
	bci = int32(*(*int8)(unsafe.Add(a, uint32(gz)+3)))
	if -64 <= bci {
		goto hJ
	}
	if qK&48|base.B2i32(mM != -16) == 0 {
		goto hK
	}
	afe = -12
	if (base.B2i32(mM != afe)|base.B2i32(uint32(qK) < 144))&base.B2i32(uint32(mM) <= uint32(afe)) != 0 {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = zc - gy - 3
	hq = -15
	goto s
hs:
	zb = gz + 2
	bcg = int32(*(*int8)(unsafe.Add(a, uint32(gz)+2)))
	if -64 <= bcg {
		goto hL
	}
	if qK&32|base.B2i32(mM != -32) == 0 {
		goto hM
	}
	if base.B2i32(mM != -19)|base.B2i32(uint32(qK) < 160) != 0 {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = zb - gy - 2
	hq = -16
	goto s
hr:
	if afc&62 != 0 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = za + (gy ^ -1)
	hq = -17
	goto s
hL:
	*(*int32)(unsafe.Add(a, uint32(ix))) = zb - gy - 2
	hq = -9
	goto s
hM:
	*(*int32)(unsafe.Add(a, uint32(ix))) = zb - gy - 2
	hq = -18
	goto s
hJ:
	*(*int32)(unsafe.Add(a, uint32(ix))) = zc - gy - 3
	hq = -10
	goto s
hK:
	*(*int32)(unsafe.Add(a, uint32(ix))) = zc - gy - 3
	hq = -19
	goto s
hI:
	*(*int32)(unsafe.Add(a, uint32(ix))) = I9 - gy - 4
	hq = -11
	goto s
hG:
	*(*int32)(unsafe.Add(a, uint32(ix))) = gz - gy
	hq = -11
	goto s
hH:
	*(*int32)(unsafe.Add(a, uint32(ix))) = Ja - gy - 5
	hq = -12
	goto s
hw:
	zf = pr
	zg = wo
	sd = qI
	goto cw
hx:
	zf = 2
	zg = wo
	sd = afi
	goto cw
hz:
	gy = qL
	goto eo
g8:
	Jd = l6
	goto g9
ha:
	se = l6
	goto hb
hc:
	afm = Jg
	goto hd
ah:
	afo = *(*int32)(unsafe.Add(a, uint32(se)+32))
	afp = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(afo) < uint32(afp) {
		goto hN
	}
	zh = afp
hO:
	*(*int32)(unsafe.Add(a, uint32(eu)+20)) = zh
	afq = *(*int32)(unsafe.Add(a, uint32(se)+36))
	afr = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(afq) < uint32(afr) {
		goto hP
	}
	afs = afr
hQ:
	*(*int32)(unsafe.Add(a, uint32(eu)+24)) = afs
	aft = *(*int32)(unsafe.Add(a, uint32(se)+40))
	afu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(aft) < uint32(afu) {
		goto hR
	}
	afv = afu
hS:
	*(*int32)(unsafe.Add(a, uint32(eu)+28)) = afv
	afw = 20480
	bcz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+104)))
	zi = (bcz<<3 + 91) & 1048568
	afx = zi * 10
	if uint32(afx) <= uint32(afw) {
		goto hT
	}
	Jh = afx
hU:
	if uint32(int32(uint32(Jh)>>10)) <= uint32(zh) {
		zj = Jh
		goto ev
	}
	afy = zh << 10
	if uint32(zi) <= uint32(afy) {
		zj = afy
		goto ev
	}
	i0 = -63
	i1 = eu
	goto y
hi:
	*(*int32)(unsafe.Add(a, uint32(eu)+148)) = 2
	goto ah
hh:
	*(*int32)(unsafe.Add(a, uint32(eu)+148)) = 1
	goto ah
hg:
	bcy = 2573
	*(*uint16)(unsafe.Add(a, uint32(eu)+156)) = uint16(bcy)
	*(*int32)(unsafe.Add(a, uint32(eu)+152)) = 2
	goto ah
hj:
	bcx = 0
	*(*uint8)(unsafe.Add(a, uint32(eu)+156)) = uint8(bcx)
	*(*int32)(unsafe.Add(a, uint32(eu)+152)) = 1
	goto ah
hf:
	bcw = 10
	*(*uint8)(unsafe.Add(a, uint32(eu)+156)) = uint8(bcw)
	*(*int32)(unsafe.Add(a, uint32(eu)+152)) = 1
	goto ah
he:
	bcv = 13
	*(*uint8)(unsafe.Add(a, uint32(eu)+156)) = uint8(bcv)
	*(*int32)(unsafe.Add(a, uint32(eu)+152)) = 1
	goto ah
hN:
	zh = afo
	goto hO
hP:
	afs = afq
	goto hQ
hR:
	afv = aft
	goto hS
ev:
	bcA = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	if uint32(zj) <= uint32(bcA) {
		goto hV
	}
	bcC = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	bcD = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bcE = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = c - 1
	m.T0[bcE].(func(*base.Module, int32, int32))(m, bcC, bcD)
	a = m.M
	c = m.StepsLeft
	bcF = m.ExcPending
	if bcF != 0 {
		goto ad
	}
	bcG = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bcH = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.StepsLeft = c - 1
	Ji = m.T0[bcH].(func(*base.Module, int32, int32) int32)(m, zj, bcG)
	a = m.M
	c = m.StepsLeft
	bcI = m.ExcPending
	if bcI != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+24)) = Ji
	if Ji == 0 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = zj
	afz = Ji
hX:
	afA = zi - 88
	if afA != 0 {
		goto hY
	}
hZ:
	Jj = l4 | Jf
	afB = 256
	afC = wl & 131072
	afD = Je & 512
	Jk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(eu)+48)) = Jk
	*(*int32)(unsafe.Add(a, uint32(eu)+56)) = Jk + 832
	Jl = Jk + afB
	*(*int32)(unsafe.Add(a, uint32(eu)+52)) = Jl
	wp = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	zk = wp & 16
	if zk != 0 {
		goto h0
	}
	afE = 0
	if afD != 0 {
		goto h1
	}
	afF = (l0 + 20) & (wp << 25 >> 31)
h2:
	zl = afE
	zm = pr
	wq = afF
dr:
	zn = 0
	afG = wp & 128
	if afG == zn {
		zo = zn
		zp = pr
		goto ds
	}
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if wp&256 == 0 {
		goto h3
	}
	Jn = qN & 255
	bcN = int32(*(*uint8)(unsafe.Add(a, uint32(Jl+Jn))))
	if wm|(base.B2i32(afC == 0)|base.B2i32(uint32(Jn) < 128)) != 0 {
		zo = qN
		zp = bcN
		goto ds
	}
	bcO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(Jn)>>6)&2)+uint32(_consts[1]))))
	bcP = int32(*(*uint16)(unsafe.Add(a, uint32(bcO<<8+11004208+qN&127<<1))))
	bcQ = *(*int32)(unsafe.Add(a, uint32(bcP*12)+uint32(_consts[2])))
	zo = qN
	zp = bcQ + qN
ds:
	if afj == -1 {
		goto h4
	}
	afH = afj + i2
h5:
	zq = 255
	afI = 0
	Jo = l0
	Jp = qH
	Jq = l3
	Jr = l4
	Js = l5
	Jt = zf
	zr = eu
	Ju = zg
	Jv = sd
	Jw = i2
	Jx = pO - 1
	Jy = qI
	Jz = zi
	JA = wm
	JB = pO
	JC = ix
	JD = wq
	JE = int32(uint32(wm) >> 19)
	JF = eu + 152
	JG = zk
	JH = zl & zq
	JI = Jj
	JJ = zm & zq
	JK = afD
	JL = base.B2i32(Jf&afB == zn) | base.B2i32(Jj < zn)
	JM = zp & zq
	JN = zo & zq
	JO = base.B2i32(afI <= Jj)
	JP = ae4
	JQ = afG
	JR = afH
	JS = qH + i2
	zs = l4 | int32(uint32(ae5)>>14)&12
	JT = int32(uint32(zk) >> 4)
	JU = base.B2i32(wq|zk != afI)
ew:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wr = 0
	*(*int32)(unsafe.Add(a, uint32(zr)+36)) = wr
	pQ = Jo
	ws = Jp
	sf = Jq
	wt = Jr
	qO = Js
	ex = zr
	eB = Ju
	sg = Jv
	sh = Jw
	wu = Jx
	wv = wr
	ww = Jy
	qP = Jz
	wx = wr
	qQ = JA
	wy = JB
	wz = JC
	ps = JD
	kA = JE
	pt = JF
	oK = wr
	oL = wr
	qR = JG
	iS = JH
	wA = JI
	kB = JJ
	si = JK
	sj = JL
	k6 = JM
	k7 = JN
	qS = JO
	wB = JP
	sk = JQ
	sl = JR
	wC = JS
	wD = zs
	sm = JT
	sn = JU
	JV = Jt | zs
h6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bcR = int32(*(*uint8)(unsafe.Add(a, uint32(pQ)+66)))
	if bcR&1 != 0 {
		Ak = eB
		Al = sg
		Am = oK
		An = oL
		goto cy
	}
	if sj != 0 {
		iN = sg
		goto dt
	}
	if qQ != 0 {
		goto h7
	}
	iE = eB
h8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(sg) <= uint32(iE) {
		goto cz
	}
	zu = *(*int32)(unsafe.Add(a, uint32(ex)+92))
	afW = *(*int32)(unsafe.Add(a, uint32(ex)+148))
	if afW != 0 {
		goto h9
	}
	af8 = *(*int32)(unsafe.Add(a, uint32(ex)+152))
	if uint32(zu-af8) < uint32(iE) {
		goto cA
	}
	bdh = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	bdi = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+156)))
	if bdh != bdi {
		goto cA
	}
	if af8 == 1 {
		goto cz
	}
	bdj = int32(*(*uint8)(unsafe.Add(a, uint32(iE+1))))
	bdk = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+157)))
	if bdj == bdk {
		goto cz
	}
cA:
	iE = iE + 1
	goto h8
hT:
	Jh = afw
	goto hU
ia:
	bW2 = *(*int32)(unsafe.Add(a, uint32(hk)+116))
	*(*int32)(unsafe.Add(a, uint32(eO)+20)) = bW2
	switch wk + 2 {
	case 0, 2:
		goto ib
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(eO)+52)) = wk
	i0 = wk
	i1 = hk
	goto y
ic:
	*(*int32)(unsafe.Add(a, uint32(eO)+16)) = iW
	i0 = aeZ
	i1 = hk
	goto y
id:
	if ae0 != 0 {
		goto ie
	}
ig:
	bWZ = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+49)))
	bW0 = bWZ | 1
	*(*uint8)(unsafe.Add(a, uint32(eO)+49)) = uint8(bW0)
	bW1 = *(*int32)(unsafe.Add(a, uint32(eO)+52))
	i0 = bW1
	i1 = hk
	goto y
ex:
	i0 = -48
	i1 = bbU
	goto y
hV:
	bcB = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	afz = bcB
	goto hX
hW:
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = 0
	bbU = eu
	goto ex
hY:
	base.MemoryFill(m, afz+88, int32(255), afA)
	goto hZ
h0:
	qM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if wp&32 == 0 {
		goto ih
	}
	Jm = qM & 255
	bcJ = int32(*(*uint8)(unsafe.Add(a, uint32(Jl+Jm))))
	if wm|(base.B2i32(afC == 0)|base.B2i32(uint32(Jm) < 128)) != 0 {
		zl = qM
		zm = bcJ
		wq = pr
		goto dr
	}
	bcK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(Jm)>>6)&2)+uint32(_consts[1]))))
	bcL = int32(*(*uint16)(unsafe.Add(a, uint32(bcK<<8+11004208+qM&127<<1))))
	bcM = *(*int32)(unsafe.Add(a, uint32(bcL*12)+uint32(_consts[2])))
	zl = qM
	zm = bcM + qM
	wq = pr
	goto dr
ih:
	zl = qM
	zm = qM
	wq = pr
	goto dr
h1:
	afF = afE
	goto h2
h3:
	zo = qN
	zp = qN
	goto ds
h4:
	afH = qI
	goto h5
du:
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = oD
	bbP = 0
	*(*uint8)(unsafe.Add(a, uint32(eO)+48)) = uint8(bbP)
	bWS = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	*(*int32)(unsafe.Add(a, uint32(eO)+20)) = bWS
	if wk != 1 {
		goto ia
	}
	bbQ = *(*int32)(unsafe.Add(a, uint32(hk)+64))
	bWT = int32(*(*uint16)(unsafe.Add(a, uint32(eO)+50)))
	if bbQ < bWT<<1 {
		goto ii
	}
	aeZ = bbP
ij:
	*(*int32)(unsafe.Add(a, uint32(eO)+32)) = k5
	*(*int32)(unsafe.Add(a, uint32(eO)+52)) = aeZ
	*(*int32)(unsafe.Add(a, uint32(eO)+44)) = aeX - iW
	bWV = *(*int32)(unsafe.Add(a, uint32(hk)+104))
	*(*int32)(unsafe.Add(a, uint32(eO)+36)) = bWV - iW
	bbR = *(*int32)(unsafe.Add(a, uint32(hk)+108))
	bbS = *(*int32)(unsafe.Add(a, uint32(hk)+100))
	if uint32(bbS) < uint32(bbR) {
		goto ik
	}
	bbT = bbS
il:
	*(*int32)(unsafe.Add(a, uint32(eO)+40)) = bbT - iW
	if oE&16384 == 0 {
		goto ic
	}
	ae0 = k5 + oH
	bWW = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	bWX = *(*int32)(unsafe.Add(a, uint32(eO)))
	m.StepsLeft = c - 1
	ae1 = m.T0[bWX].(func(*base.Module, int32, int32) int32)(m, ae0, bWW)
	a = m.M
	c = m.StepsLeft
	bWY = m.ExcPending
	if bWY != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(eO)+16)) = ae1
	if ae1 != 0 {
		goto id
	}
	bbU = hk
	goto ex
im:
	bbO = 0
	wk = bbO
	aeX = bbG + 1
	aeY = wi
	I2 = bbO
	goto du
H:
	if base.B2i32(oG == 0)|base.B2i32(mL == kz) != 0 {
		wk = oF
		aeX = o5
		aeY = mL
		I2 = o7
		goto du
	}
	switch oF + 2 {
	case 0, 2:
		goto in
	default:
		wk = oF
		aeX = o5
		aeY = mL
		I2 = o7
		goto du
	}
io:
	oD = eR
	k5 = eX
	o4 = eY
	oE = eZ
	eO = e0
	oF = fq
	hk = eD
	o5 = mK
	mL = eP
	iW = e1
	o6 = e2
	o7 = qE
	kz = e3
	o8 = e4
	pN = qF
	oG = eS
	o9 = eT
	fn = e5
	pa = e6
	pb = eQ
	pc = eU
	pd = e7
	pe = e8
	pf = eV
	pg = e9
	ph = fa
	pi = eW
	pj = fb
	pk = fc
	pl = fd
	oH = fe
	pm = ff
	pn = fg
	oI = fh
	po = fi
	pp = fj
	pq = fk
	goto H
ey:
	ah9 = 0
	if uint32(sl) < uint32(pw) {
		oD = pQ
		k5 = ws
		o4 = sf
		oE = wt
		eO = qO
		oF = ah9
		hk = ex
		o5 = pw
		mL = KL
		iW = sh
		o6 = KM
		o7 = wv
		kz = ww
		o8 = qP
		pN = wx
		oG = qQ
		o9 = wy
		fn = wz
		pa = ps
		pb = kA
		pc = pt
		pd = qR
		pe = iS
		pf = wA
		pg = kB
		ph = si
		pi = sj
		pj = k6
		pk = k7
		pl = qS
		oH = wB
		pm = sk
		pn = sl
		oI = wC
		po = wD
		pp = sm
		pq = sn
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ex)+132)) = JV
	*(*int32)(unsafe.Add(a, uint32(ex)+108)) = pw
	*(*int32)(unsafe.Add(a, uint32(ex)+104)) = pw
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(ex)+140)) = lb
	*(*int32)(unsafe.Add(a, uint32(ex)+64)) = lb
	*(*int32)(unsafe.Add(a, uint32(ex)+32)) = lb
	*(*int32)(unsafe.Add(a, uint32(ex)+208)) = pw - sh
	bey = *(*int32)(unsafe.Add(a, uint32(ex)+236))
	*(*int32)(unsafe.Add(a, uint32(ex)+236)) = bey | 1
	bez = *(*int32)(unsafe.Add(a, uint32(ex)+80))
	beA = int32(*(*uint16)(unsafe.Add(a, uint32(pQ)+104)))
	beB = m.G0
	aia = beB - 16
	m.G0 = aia
	beC = *(*int32)(unsafe.Add(a, uint32(qO)+28))
	aib = ex + 8
	KN = *(*int32)(unsafe.Add(a, uint32(aib)+128))
	pW = *(*int32)(unsafe.Add(a, uint32(qO)+24))
	*(*int32)(unsafe.Add(a, uint32(pW)+24)) = lb
	bb0 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(pW)+72)) = bb0
	*(*int32)(unsafe.Add(a, uint32(pW)+64)) = lb
	*(*int32)(unsafe.Add(a, uint32(pW)+60)) = pw
	*(*int32)(unsafe.Add(a, uint32(pW)+56)) = pw
	*(*int64)(unsafe.Add(a, uint32(pW)+80)) = bb0
	aic = KN & 524288
	Ao = int32(uint32(aic) >> 19)
	if Ao != 0 {
		goto ip
	}
	aid = 29
iq:
	if Ao != 0 {
		goto ir
	}
	aie = 31
is:
	if Ao != 0 {
		goto it
	}
	aif = 23
iu:
	Ap = pQ
	Aq = ws
	Ar = sf
	As = wt
	wQ = qO
	At = ah9
	wR = lb
	px = pW
	aig = bez
	KO = lb
	sG = aib
	aih = ex + 92
	aii = ex + 36
	aij = ex + 68
	aik = ex + 104
	ail = ex + 44
	Au = ex
	aim = aic
	Av = pw
	Aw = KL
	ain = ex + 152
	Ax = sh
	aio = lb
	aip = Ao
	Ay = aia
	aiq = lb
	Az = KM
	AA = wv
	air = lb
	AB = ww
	wS = qP
	AC = wx
	AD = qQ
	ais = 0 - qP
	AE = wy
	AF = wz
	AG = ps
	AH = kA
	AI = pt
	AJ = ah7
	AK = ah8
	AL = qR
	AM = iS
	ait = qP - 56
	AN = wA
	AO = kB
	aiu = lb
	aiv = lb
	AP = si
	AQ = sj
	AR = k6
	AS = k7
	AT = qS
	aiw = beA
	aix = KN & 655360
	aiy = pW + beC
	aiz = KN & 131072
	AU = wB
	AV = sk
	AW = sl
	AX = wC
	AY = wD
	AZ = sm
	A0 = sn
	A1 = JV
	aiA = aid
	aiB = aie
	aiC = aif
iv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(px)+16)) = wS
	*(*int32)(unsafe.Add(a, uint32(px))) = aig
	*(*int32)(unsafe.Add(a, uint32(px)+28)) = wR
	if wR == 0 {
		goto ez
	}
	beD = *(*int32)(unsafe.Add(a, uint32(wQ)+24))
	*(*int32)(unsafe.Add(a, uint32(px)+80)) = px - beD
	if wR&-65536 != 262144 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(px)+72)) = wR & 65535
ez:
	aiD = *(*int32)(unsafe.Add(a, uint32(sG)+24))
	*(*int32)(unsafe.Add(a, uint32(sG)+24)) = aiD + 1
	beE = *(*int32)(unsafe.Add(a, uint32(sG)+16))
	if uint32(beE) <= uint32(aiD) {
		goto iw
	}
	beF = *(*int32)(unsafe.Add(a, uint32(px)+24))
	beG = *(*int32)(unsafe.Add(a, uint32(sG)+20))
	if uint32(beG) <= uint32(beF) {
		goto ix
	}
	h = Ap
	ae = KO
	i = Aq
	j = Ar
	k = As
	f = wQ
	l = At
	b = px
	ah = KO
	g = sG
	W = aih
	X = aii
	Y = aij
	Z = aik
	aa = ail
	n = Au
	ad = aim
	o = Av
	p = Aw
	ag = ain
	q = Ax
	ar = aio
	af = aip
	e = Ay
	ay = aiq
	r = Az
	s = AA
	au = air
	t = AB
	u = wS
	v = AC
	w = AD
	ai = ais
	x = AE
	y = AF
	z = AG
	A = AH
	B = AI
	C = AJ
	D = AK
	E = AL
	F = AM
	aj = ait
	G = AN
	H = AO
	as = aiu
	at = aiv
	I = AP
	J = AQ
	K = AR
	L = AS
	N = AT
	ak = aiw
	al = aix
	aq = aiy
	am = aiz
	O = AU
	P = AV
	Q = AW
	R = AX
	S = AY
	T = AZ
	U = A0
	V = A1
	an = aiA
	ao = aiB
	ap = aiC
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(eJ)
	lc = -44
	et = 0
	switch eJ {
	case 0:
		goto eA
	case 1:
		goto iy
	case 2:
		goto iz
	case 3:
		goto iA
	case 4, 5, 169, 170:
		goto iB
	case 6:
		goto iC
	case 7:
		goto iD
	case 8:
		goto iE
	case 9:
		goto iF
	case 10:
		goto iG
	case 11:
		goto iH
	case 12:
		goto iI
	case 13:
		goto iJ
	case 14:
		goto iK
	case 15, 16:
		goto iL
	case 17:
		goto iM
	case 18:
		goto iN
	case 19:
		goto iO
	case 20:
		goto iP
	case 21:
		goto iQ
	case 22:
		goto iR
	case 23:
		goto eB
	case 24:
		goto eC
	case 25:
		goto iS
	case 26:
		goto iT
	case 27:
		goto iU
	case 28:
		goto iV
	case 29:
		goto iW
	case 30:
		goto iX
	case 31, 32:
		goto iY
	case 33, 34, 35, 36, 37, 38, 46, 47, 48, 49, 50, 51:
		goto iZ
	case 39, 52:
		goto i0
	case 40, 53:
		goto i1
	case 41, 54:
		goto i2
	case 42, 55:
		goto i3
	case 43, 56:
		goto i4
	case 44, 57:
		goto i5
	case 45, 58:
		goto i6
	case 59, 60, 61, 62, 63, 64, 72, 73, 74, 75, 76, 77:
		goto i7
	case 65, 78:
		goto i8
	case 66, 79:
		goto i9
	case 67, 80:
		goto ja
	case 68, 81:
		goto jb
	case 69, 82:
		goto jc
	case 70, 83:
		goto jd
	case 71, 84:
		goto je
	case 85, 86, 87, 88, 89, 90:
		goto jf
	case 91, 92:
		goto jg
	case 93:
		goto jh
	case 94:
		goto ji
	case 95:
		goto jj
	case 96:
		goto jk
	case 97:
		goto jl
	default:
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
	case 110, 111:
		goto jm
	case 112:
		goto jn
	case 113, 114:
		goto jo
	case 115, 116:
		goto jp
	case 117:
		goto jq
	case 118, 119:
		goto jr
	case 120:
		goto js
	case 121, 122, 123, 124:
		goto jt
	case 125:
		goto ju
	case 126:
		goto jv
	case 127, 129, 131, 132:
		goto jw
	case 128, 130:
		goto jx
	case 133, 134, 140:
		goto jy
	case 135:
		goto jz
	case 136, 141:
		goto jA
	case 137, 142:
		goto jB
	case 138, 143:
		goto jC
	case 139, 144:
		goto jD
	case 151:
		goto jE
	case 152:
		goto jF
	case 153:
		goto jG
	case 154:
		goto jH
	case 155:
		goto jI
	case 156:
		goto jJ
	case 157:
		goto jK
	case 158:
		goto jL
	case 159:
		goto jM
	case 160:
		goto jN
	case 161:
		goto jO
	case 162:
		goto jP
	case 163:
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	case 164:
		goto jQ
	case 165:
		goto jR
	case 166:
		goto jS
	case 167:
		goto jT
	}
p:
	m.G0 = hf + 16
	bbl = 0
	bWk = *(*int32)(unsafe.Add(a, uint32(eD)+36))
	bbm = base.B2i32(gx == bbl) & base.B2i32(bWk != bbl)
	if bbm != 0 {
		goto jU
	}
	qE = hg
jV:
	bWl = *(*int32)(unsafe.Add(a, uint32(eD)+104))
	if bbm != 0 {
		goto jW
	}
	qF = gx
jX:
	switch gu + 997 {
	case 0:
		oD = eR
		k5 = eX
		o4 = eY
		oE = eZ
		eO = e0
		oF = fq
		hk = eD
		o5 = ez
		mL = eP
		iW = e1
		o6 = e2
		o7 = qE
		kz = e3
		o8 = e4
		pN = qF
		oG = eS
		o9 = eT
		fn = e5
		pa = e6
		pb = eQ
		pc = eU
		pd = e7
		pe = e8
		pf = eV
		pg = e9
		ph = fa
		pi = eW
		pj = fb
		pk = fc
		pl = fd
		oH = fe
		pm = ff
		pn = fg
		oI = fh
		po = fi
		pp = fj
		pq = fk
		goto H
	case 1, 4:
		goto dv
	case 2:
		goto jY
	case 3:
		goto jZ
	default:
	}
	if gu == 0 {
		goto dv
	}
	oD = eR
	k5 = eX
	o4 = eY
	oE = eZ
	eO = e0
	oF = gu
	hk = eD
	o5 = ez
	mL = eP
	iW = e1
	o6 = e2
	o7 = qE
	kz = e3
	o8 = e4
	pN = qF
	oG = eS
	o9 = eT
	fn = e5
	pa = e6
	pb = eQ
	pc = eU
	pd = e7
	pe = e8
	pf = eV
	pg = e9
	ph = fa
	pi = eW
	pj = fb
	pk = fc
	pl = fd
	oH = fe
	pm = ff
	pn = fg
	oI = fh
	po = fi
	pp = fj
	pq = fk
	goto H
cy:
	pw = Ak
	KL = Al
	KM = wu
	ah7 = Am
	ah8 = An
	goto ey
dt:
	if qS == 0 {
		goto j0
	}
	if qR != 0 {
		goto j1
	}
	if si != 0 {
		goto j2
	}
	if ps == 0 {
		pV = eB
		goto J
	}
	qZ = eB
j3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(qZ) < uint32(iN) {
		goto j4
	}
j5:
	ahB = int32(*(*uint16)(unsafe.Add(a, uint32(ex)+68)))
	ahC = *(*int32)(unsafe.Add(a, uint32(ex)+92))
	if ahB|base.B2i32(uint32(qZ) < uint32(ahC)) == 0 {
		goto j6
	}
	Ku = ahB
	oQ = qZ
	sx = oK
	sy = oL
	kE = ahC
eD:
	if Ku&65535 != 0 {
		Ak = oQ
		Al = kE
		Am = sx
		An = sy
		goto cy
	}
	ahE = 0
	Kv = kE - oQ
	bej = int32(*(*uint16)(unsafe.Add(a, uint32(pQ)+102)))
	if Kv < bej {
		sD = ahE
		sE = oQ
		sF = kE
		goto aK
	}
	if sk == 0 {
		Ak = oQ
		Al = kE
		Am = sx
		An = sy
		goto cy
	}
	iX = oQ + sm
	if base.B2i32(qS&base.B2i32(uint32(Kv) < 5000000) == 0)&base.B2i32(5000 <= uint32(Kv))|base.B2i32(uint32(iX) <= uint32(wu)) != 0 {
		Ak = oQ
		Al = kE
		Am = sx
		An = sy
		goto cy
	}
	j7 = kE - iX
	z1 = 0
	if base.B2i32(iX&3 == z1)|base.B2i32(j7 == z1) == z1 {
		goto j7
	}
	q0 = iX
	q1 = j7
	wN = base.B2i32(j7 != z1)
cB:
	if wN == 0 {
		goto eE
	}
	ahJ = k7 & 255
	beo = int32(*(*uint8)(unsafe.Add(a, uint32(q0))))
	if base.B2i32(ahJ == beo)|base.B2i32(uint32(q1) < 4) == 0 {
		goto j8
	}
	ahO = q0
	KC = q1
j9:
	if KC == 0 {
		goto eE
	}
	sz = ahO
	sA = KC
aL:
	z9 = sz
	ahP = sA
ka:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	beq = int32(*(*uint8)(unsafe.Add(a, uint32(z9))))
	if k7&255 == beq {
		goto kb
	}
	ahQ = 1
	ahR = ahP - ahQ
	if ahR != 0 {
		z9 = z9 + ahQ
		ahP = ahR
		goto ka
	}
eE:
	wO = 0
kc:
	if k6 != k7 {
		goto kd
	}
	if wO != 0 {
		goto ke
	}
	ah6 = kE
kf:
	Aj = ah6
eF:
	if uint32(Aj) < uint32(kE) {
		pw = oQ
		KL = kE
		KM = Aj
		ah7 = sx
		ah8 = sy
		goto ey
	}
	sD = ahE
	sE = oQ
	sF = kE
aK:
	oD = pQ
	k5 = ws
	o4 = sf
	oE = wt
	eO = qO
	oF = sD
	hk = ex
	o5 = sE
	mL = sF
	iW = sh
	o6 = wu
	o7 = wv
	kz = ww
	o8 = qP
	pN = wx
	oG = qQ
	o9 = wy
	fn = wz
	pa = ps
	pb = kA
	pc = pt
	pd = qR
	pe = iS
	pf = wA
	pg = kB
	ph = si
	pi = sj
	pj = k6
	pk = k7
	pl = qS
	oH = wB
	pm = sk
	pn = sl
	oI = wC
	po = wD
	pp = sm
	pq = sn
	goto H
cC:
	iN = iy
	goto dt
h7:
	iy = eB
eG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(sg) <= uint32(iy) {
		goto cC
	}
	zt = *(*int32)(unsafe.Add(a, uint32(ex)+92))
	afJ = *(*int32)(unsafe.Add(a, uint32(ex)+148))
	if afJ != 0 {
		goto kg
	}
	afV = *(*int32)(unsafe.Add(a, uint32(ex)+152))
	if uint32(zt-afV) < uint32(iy) {
		goto cD
	}
	bc2 = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	bc3 = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+156)))
	if bc2 != bc3 {
		goto cD
	}
	if afV == 1 {
		goto cC
	}
	bc4 = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+1)))
	bc5 = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+157)))
	if bc4 == bc5 {
		goto cC
	}
cD:
	so = iy + 1
kh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(sg) <= uint32(so) {
		goto ki
	}
	bc6 = int32(*(*int8)(unsafe.Add(a, uint32(so))))
	if bc6 < -64 {
		so = so + 1
		goto kh
	}
	iy = so
	goto eG
kg:
	if uint32(zt) <= uint32(iy) {
		goto cD
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	if base.B2i32(kA == 0)|base.B2i32(uint32(mN) < 192) != 0 {
		pu = mN
		goto aM
	}
	bcS = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+1)))
	wE = bcS & 63
	if mN&32 == 0 {
		goto kj
	}
	if mN&16 == 0 {
		goto kk
	}
	if mN&8 == 0 {
		goto kl
	}
	bcW = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+4)))
	JW = 63
	afL = bcW & JW
	bcX = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+3)))
	afM = bcX & JW
	bcY = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+2)))
	afN = bcY & JW
	if mN&4 == 0 {
		goto km
	}
	bcZ = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+5)))
	pu = bcZ&63 | (mN<<30&1073741824 | wE<<24 | afN<<18 | afM<<12 | afL<<6)
aM:
	if afJ == 2 {
		goto kn
	}
	afQ = 1
	switch pu - 10 {
	case 0, 1, 2:
		pR = afQ
		goto K
	case 3:
		goto ko
	default:
	}
	if uint32(pu-8232) < 2 {
		goto kp
	}
	if pu == 133 {
		goto kq
	}
	afU = 0
kr:
	if afU != 0 {
		goto cC
	}
	goto cD
kj:
	pu = mN<<6&1984 | wE
	goto aM
kk:
	bcT = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+2)))
	pu = bcT&63 | (mN<<12&61440 | wE<<6)
	goto aM
kl:
	bcU = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+3)))
	afK = 63
	bcV = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+2)))
	pu = bcU&afK | (mN<<18&1835008 | wE<<12 | bcV&afK<<6)
	goto aM
km:
	pu = mN<<24&50331648 | wE<<18 | afN<<12 | afM<<6 | afL
	goto aM
eH:
	afU = afT
	goto kr
K:
	*(*int32)(unsafe.Add(a, uint32(pt))) = pR
	afT = 1
	goto eH
kn:
	afO = 1
	switch pu - 10 {
	case 0:
		pR = afO
		goto K
	default:
		afT = 0
		goto eH
	case 3:
	}
	if uint32(zt-1) <= uint32(iy) {
		pR = afO
		goto K
	}
	bc0 = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+1)))
	if bc0 == 10 {
		goto ks
	}
	afP = 1
kt:
	pR = afP
	goto K
ks:
	afP = 2
	goto kt
kp:
	pR = 3
	goto K
kq:
	if kA != 0 {
		goto ku
	}
	afS = 1
kv:
	pR = afS
	goto K
ko:
	if uint32(zt-1) <= uint32(iy) {
		pR = afQ
		goto K
	}
	bc1 = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+1)))
	if bc1 == 10 {
		goto kw
	}
	afR = 1
kx:
	pR = afR
	goto K
kw:
	afR = 2
	goto kx
ku:
	afS = 2
	goto kv
ki:
	iy = so
	goto eG
ky:
	iN = iE
	goto dt
cz:
	goto ky
h9:
	if uint32(zu) <= uint32(iE) {
		goto cA
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	if base.B2i32(kA == 0)|base.B2i32(uint32(mO) < 192) != 0 {
		pv = mO
		goto aN
	}
	bc7 = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+1)))
	wF = bc7 & 63
	if mO&32 == 0 {
		goto kz
	}
	if mO&16 == 0 {
		goto kA
	}
	if mO&8 == 0 {
		goto kB
	}
	bdb = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+4)))
	JX = 63
	afY = bdb & JX
	bdc = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+3)))
	afZ = bdc & JX
	bdd = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+2)))
	af0 = bdd & JX
	if mO&4 == 0 {
		goto kC
	}
	bde = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+5)))
	pv = bde&63 | (mO<<30&1073741824 | wF<<24 | af0<<18 | afZ<<12 | afY<<6)
aN:
	if afW == 2 {
		goto kD
	}
	af3 = 1
	switch pv - 10 {
	case 0, 1, 2:
		pS = af3
		goto L
	case 3:
		goto kE
	default:
	}
	if uint32(pv-8232) < 2 {
		goto kF
	}
	if pv == 133 {
		goto kG
	}
	af7 = 0
kH:
	if af7 != 0 {
		goto cz
	}
	goto cA
kz:
	pv = mO<<6&1984 | wF
	goto aN
kA:
	bc8 = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+2)))
	pv = bc8&63 | (mO<<12&61440 | wF<<6)
	goto aN
kB:
	bc9 = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+3)))
	afX = 63
	bda = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+2)))
	pv = bc9&afX | (mO<<18&1835008 | wF<<12 | bda&afX<<6)
	goto aN
kC:
	pv = mO<<24&50331648 | wF<<18 | af0<<12 | afZ<<6 | afY
	goto aN
eI:
	af7 = af6
	goto kH
L:
	*(*int32)(unsafe.Add(a, uint32(pt))) = pS
	af6 = 1
	goto eI
kD:
	af1 = 1
	switch pv - 10 {
	case 0:
		pS = af1
		goto L
	default:
		af6 = 0
		goto eI
	case 3:
	}
	if uint32(zu-1) <= uint32(iE) {
		pS = af1
		goto L
	}
	bdf = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+1)))
	if bdf == 10 {
		goto kI
	}
	af2 = 1
kJ:
	pS = af2
	goto L
kI:
	af2 = 2
	goto kJ
kF:
	pS = 3
	goto L
kG:
	if kA != 0 {
		goto kK
	}
	af5 = 1
kL:
	pS = af5
	goto L
kE:
	if uint32(zu-1) <= uint32(iE) {
		pS = af3
		goto L
	}
	bdg = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+1)))
	if bdg == 10 {
		goto kM
	}
	af4 = 1
kN:
	pS = af4
	goto L
kM:
	af4 = 2
	goto kN
kK:
	af5 = 2
	goto kL
kO:
	Ku = agX
	oQ = wK
	sx = Ko
	sy = Kp
	kE = agY
	goto eD
J:
	beh = int32(*(*uint16)(unsafe.Add(a, uint32(ex)+68)))
	bei = *(*int32)(unsafe.Add(a, uint32(ex)+92))
	Ku = beh
	oQ = pV
	sx = oK
	sy = oL
	kE = bei
	goto eD
j0:
	if sn == 0 {
		pV = eB
		goto J
	}
	JY = 0
	if uint32(iN) <= uint32(eB) {
		sD = JY
		sE = eB
		sF = iN
		goto aK
	}
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	JZ = 0
	af9 = (base.B2i32(zv == iS) | base.B2i32(zv == kB)) & base.B2i32(qR != JZ)
	if af9|base.B2i32(ps == JZ) == JZ {
		goto kP
	}
	if af9 == 0 {
		sD = JY
		sE = eB
		sF = iN
		goto aK
	}
	pV = eB
	goto J
kP:
	bdl = int32(*(*uint8)(unsafe.Add(a, uint32(ps+int32(uint32(zv)>>3)))))
	if int32(uint32(bdl)>>(uint(zv&7)%32))&1 == 0 {
		sD = JY
		sE = eB
		sF = iN
		goto aK
	}
	pV = eB
	goto J
j1:
	hm = iN - eB
	if iS != kB {
		goto kQ
	}
	zQ = 0
	if base.B2i32(eB&3 == zQ)|base.B2i32(hm == zQ) == zQ {
		goto kR
	}
	qX = eB
	qY = hm
	wJ = base.B2i32(hm != zQ)
cE:
	if wJ == 0 {
		goto eJ
	}
	agN = iS & 255
	bdE = int32(*(*uint8)(unsafe.Add(a, uint32(qX))))
	if base.B2i32(agN == bdE)|base.B2i32(uint32(qY) < 4) == 0 {
		goto kS
	}
	agS = qX
	Km = qY
kT:
	if Km == 0 {
		goto eJ
	}
	su = agS
	sv = Km
aO:
	zY = su
	agT = sv
kU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bdG = int32(*(*uint8)(unsafe.Add(a, uint32(zY))))
	if iS&255 == bdG {
		goto kV
	}
	agU = 1
	agV = agT - agU
	if agV != 0 {
		zY = zY + agU
		agT = agV
		goto kU
	}
eJ:
	Kn = 0
kW:
	if Kn != 0 {
		goto kX
	}
	agW = iN
kY:
	Ko = oK
	Kp = oL
	wK = agW
eK:
	agX = int32(*(*uint16)(unsafe.Add(a, uint32(ex)+68)))
	agY = *(*int32)(unsafe.Add(a, uint32(ex)+92))
	if agX|base.B2i32(uint32(wK) < uint32(agY)) != 0 {
		goto kO
	}
	sD = 0
	sE = wK
	sF = iN
	goto aK
kQ:
	if uint32(eB) <= uint32(oL) {
		goto kZ
	}
	aga = 0
k0:
	if aga == 0 {
		goto k1
	}
	if iN != oL {
		goto k2
	}
	agp = 0
k3:
	wH = agp
	J7 = oL
k4:
	if uint32(eB) <= uint32(oK) {
		goto k5
	}
	agq = 0
k6:
	if agq == 0 {
		goto k7
	}
	if iN != oK {
		goto k8
	}
	agF = 0
k9:
	st = agF
	Kf = oK
la:
	if st != 0 {
		goto lb
	}
	agG = iN
lc:
	if wH == 0 {
		Ko = Kf
		Kp = J7
		wK = agG
		goto eK
	}
	if uint32(wH) < uint32(st) {
		goto ld
	}
	agH = st
le:
	if st != 0 {
		goto lf
	}
	agI = wH
lg:
	Ko = Kf
	Kp = J7
	wK = agI
	goto eK
kZ:
	aga = oL
	goto k0
k1:
	zw = 0
	if base.B2i32(eB&3 == zw)|base.B2i32(hm == zw) == zw {
		goto lh
	}
	qT = eB
	qU = hm
	wG = base.B2i32(hm != zw)
cF:
	if wG == 0 {
		goto eL
	}
	agf = iS & 255
	bdq = int32(*(*uint8)(unsafe.Add(a, uint32(qT))))
	if base.B2i32(agf == bdq)|base.B2i32(uint32(qU) < 4) == 0 {
		goto li
	}
	agk = qT
	J6 = qU
lj:
	if J6 == 0 {
		goto eL
	}
	sp = agk
	sq = J6
aP:
	zE = sp
	agl = sq
lk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bds = int32(*(*uint8)(unsafe.Add(a, uint32(zE))))
	if iS&255 == bds {
		goto ll
	}
	agm = 1
	agn = agl - agm
	if agn != 0 {
		zE = zE + agm
		agl = agn
		goto lk
	}
eL:
	zF = 0
lm:
	if zF != 0 {
		goto ln
	}
	ago = iN
lo:
	wH = zF
	J7 = ago
	goto k4
lh:
	bdm = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if bdm == iS&255 {
		goto lp
	}
	agb = 1
	zx = hm - agb
	J0 = 0
	zy = eB + agb
	if base.B2i32(zy&3 == J0)|base.B2i32(zx == J0) != 0 {
		qT = zy
		qU = zx
		wG = base.B2i32(zx != J0)
		goto cF
	}
	bdn = int32(*(*uint8)(unsafe.Add(a, uint32(zy))))
	if bdn == iS&255 {
		sp = zy
		sq = zx
		goto aP
	}
	agc = 2
	zz = hm - agc
	J1 = 0
	zA = eB + agc
	if base.B2i32(zA&3 == J1)|base.B2i32(zz == J1) != 0 {
		qT = zA
		qU = zz
		wG = base.B2i32(zz != J1)
		goto cF
	}
	bdo = int32(*(*uint8)(unsafe.Add(a, uint32(zA))))
	if bdo == iS&255 {
		sp = zA
		sq = zz
		goto aP
	}
	J2 = 3
	zB = hm - J2
	J3 = 0
	zC = eB + J2
	if base.B2i32(zC&J2 == J3)|base.B2i32(zB == J3) != 0 {
		qT = zC
		qU = zB
		wG = base.B2i32(zB != J3)
		goto cF
	}
	bdp = int32(*(*uint8)(unsafe.Add(a, uint32(zC))))
	if bdp == iS&255 {
		sp = zC
		sq = zB
		goto aP
	}
	agd = 4
	age = hm - agd
	qT = eB + agd
	qU = age
	wG = base.B2i32(age != 0)
	goto cF
lp:
	sp = eB
	sq = hm
	goto aP
li:
	zD = qT
	J4 = qU
lq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bdr = *(*int32)(unsafe.Add(a, uint32(zD)))
	agg = bdr ^ agf*16843009
	agh = -2139062144
	if (16843008-agg|agg)&agh != agh {
		sp = zD
		sq = J4
		goto aP
	}
	agi = 4
	agj = zD + agi
	J5 = J4 - agi
	if 3 < uint32(J5) {
		zD = agj
		J4 = J5
		goto lq
	}
	agk = agj
	J6 = J5
	goto lj
ll:
	zF = zE
	goto lm
ln:
	ago = zF
	goto lo
k2:
	agp = oL
	goto k3
k5:
	agq = oK
	goto k6
k7:
	zG = 0
	if base.B2i32(eB&3 == zG)|base.B2i32(hm == zG) == zG {
		goto lr
	}
	qV = eB
	qW = hm
	wI = base.B2i32(hm != zG)
cG:
	if wI == 0 {
		goto eM
	}
	agv = kB & 255
	bdx = int32(*(*uint8)(unsafe.Add(a, uint32(qV))))
	if base.B2i32(agv == bdx)|base.B2i32(uint32(qW) < 4) == 0 {
		goto ls
	}
	agA = qV
	Ke = qW
lt:
	if Ke == 0 {
		goto eM
	}
	sr = agA
	ss = Ke
aQ:
	zO = sr
	agB = ss
lu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bdz = int32(*(*uint8)(unsafe.Add(a, uint32(zO))))
	if kB&255 == bdz {
		goto lv
	}
	agC = 1
	agD = agB - agC
	if agD != 0 {
		zO = zO + agC
		agB = agD
		goto lu
	}
eM:
	zP = 0
lw:
	if zP != 0 {
		goto lx
	}
	agE = iN
ly:
	st = zP
	Kf = agE
	goto la
lr:
	bdt = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if bdt == kB&255 {
		goto lz
	}
	agr = 1
	zH = hm - agr
	J8 = 0
	zI = eB + agr
	if base.B2i32(zI&3 == J8)|base.B2i32(zH == J8) != 0 {
		qV = zI
		qW = zH
		wI = base.B2i32(zH != J8)
		goto cG
	}
	bdu = int32(*(*uint8)(unsafe.Add(a, uint32(zI))))
	if bdu == kB&255 {
		sr = zI
		ss = zH
		goto aQ
	}
	ags = 2
	zJ = hm - ags
	J9 = 0
	zK = eB + ags
	if base.B2i32(zK&3 == J9)|base.B2i32(zJ == J9) != 0 {
		qV = zK
		qW = zJ
		wI = base.B2i32(zJ != J9)
		goto cG
	}
	bdv = int32(*(*uint8)(unsafe.Add(a, uint32(zK))))
	if bdv == kB&255 {
		sr = zK
		ss = zJ
		goto aQ
	}
	Ka = 3
	zL = hm - Ka
	Kb = 0
	zM = eB + Ka
	if base.B2i32(zM&Ka == Kb)|base.B2i32(zL == Kb) != 0 {
		qV = zM
		qW = zL
		wI = base.B2i32(zL != Kb)
		goto cG
	}
	bdw = int32(*(*uint8)(unsafe.Add(a, uint32(zM))))
	if bdw == kB&255 {
		sr = zM
		ss = zL
		goto aQ
	}
	agt = 4
	agu = hm - agt
	qV = eB + agt
	qW = agu
	wI = base.B2i32(agu != 0)
	goto cG
lz:
	sr = eB
	ss = hm
	goto aQ
ls:
	zN = qV
	Kc = qW
lA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bdy = *(*int32)(unsafe.Add(a, uint32(zN)))
	agw = bdy ^ agv*16843009
	agx = -2139062144
	if (16843008-agw|agw)&agx != agx {
		sr = zN
		ss = Kc
		goto aQ
	}
	agy = 4
	agz = zN + agy
	Kd = Kc - agy
	if 3 < uint32(Kd) {
		zN = agz
		Kc = Kd
		goto lA
	}
	agA = agz
	Ke = Kd
	goto lt
lv:
	zP = zO
	goto lw
lx:
	agE = zP
	goto ly
k8:
	agF = oK
	goto k9
lb:
	agG = st
	goto lc
ld:
	agH = wH
	goto le
lf:
	agI = agH
	goto lg
kR:
	bdA = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if bdA == iS&255 {
		goto lB
	}
	agJ = 1
	zR = hm - agJ
	Kg = 0
	zS = eB + agJ
	if base.B2i32(zS&3 == Kg)|base.B2i32(zR == Kg) != 0 {
		qX = zS
		qY = zR
		wJ = base.B2i32(zR != Kg)
		goto cE
	}
	bdB = int32(*(*uint8)(unsafe.Add(a, uint32(zS))))
	if bdB == iS&255 {
		su = zS
		sv = zR
		goto aO
	}
	agK = 2
	zT = hm - agK
	Kh = 0
	zU = eB + agK
	if base.B2i32(zU&3 == Kh)|base.B2i32(zT == Kh) != 0 {
		qX = zU
		qY = zT
		wJ = base.B2i32(zT != Kh)
		goto cE
	}
	bdC = int32(*(*uint8)(unsafe.Add(a, uint32(zU))))
	if bdC == iS&255 {
		su = zU
		sv = zT
		goto aO
	}
	Ki = 3
	zV = hm - Ki
	Kj = 0
	zW = eB + Ki
	if base.B2i32(zW&Ki == Kj)|base.B2i32(zV == Kj) != 0 {
		qX = zW
		qY = zV
		wJ = base.B2i32(zV != Kj)
		goto cE
	}
	bdD = int32(*(*uint8)(unsafe.Add(a, uint32(zW))))
	if bdD == iS&255 {
		su = zW
		sv = zV
		goto aO
	}
	agL = 4
	agM = hm - agL
	qX = eB + agL
	qY = agM
	wJ = base.B2i32(agM != 0)
	goto cE
lB:
	su = eB
	sv = hm
	goto aO
kS:
	zX = qX
	Kk = qY
lC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bdF = *(*int32)(unsafe.Add(a, uint32(zX)))
	agO = bdF ^ agN*16843009
	agP = -2139062144
	if (16843008-agO|agO)&agP != agP {
		su = zX
		sv = Kk
		goto aO
	}
	agQ = 4
	agR = zX + agQ
	Kl = Kk - agQ
	if 3 < uint32(Kl) {
		zX = agR
		Kk = Kl
		goto lC
	}
	agS = agR
	Km = Kl
	goto kT
kV:
	Kn = zY
	goto kW
kX:
	agW = Kn
	goto kY
M:
	bee = int32(*(*uint8)(unsafe.Add(a, uint32(kD-1))))
	if bee != 13 {
		pV = kD
		goto J
	}
	bef = *(*int32)(unsafe.Add(a, uint32(ex)+148))
	ahD = 1
	if base.B2i32(uint32(ahD) < uint32(bef-ahD))|base.B2i32(uint32(iN) <= uint32(kD)) != 0 {
		pV = kD
		goto J
	}
	beg = int32(*(*uint8)(unsafe.Add(a, uint32(kD))))
	pV = kD + base.B2i32(beg == 10)
	goto J
j2:
	bdH = *(*int32)(unsafe.Add(a, uint32(ex)+84))
	if uint32(eB) <= uint32(bdH+sf) {
		pV = eB
		goto J
	}
	if qQ != 0 {
		goto lD
	}
	k9 = eB
lE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(iN) <= uint32(k9) {
		kD = k9
		goto M
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(ex)+84))
	ahh = *(*int32)(unsafe.Add(a, uint32(ex)+148))
	if ahh != 0 {
		goto lF
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(ex)+152))
	if uint32(k9) < uint32(z0+Kt) {
		goto cH
	}
	ahy = k9 - Kt
	bd9 = int32(*(*uint8)(unsafe.Add(a, uint32(ahy))))
	bea = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+156)))
	if bd9 != bea {
		goto cH
	}
	if Kt == 1 {
		kD = k9
		goto M
	}
	beb = int32(*(*uint8)(unsafe.Add(a, uint32(ahy+1))))
	bec = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+157)))
	if beb == bec {
		kD = k9
		goto M
	}
cH:
	k9 = k9 + 1
	goto lE
lD:
	kC = eB
eN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(iN) <= uint32(kC) {
		kD = kC
		goto M
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(ex)+84))
	agZ = *(*int32)(unsafe.Add(a, uint32(ex)+148))
	if agZ != 0 {
		goto lG
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(ex)+152))
	if uint32(kC) < uint32(zZ+Kr) {
		goto cI
	}
	ahg = kC - Kr
	bdT = int32(*(*uint8)(unsafe.Add(a, uint32(ahg))))
	bdU = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+156)))
	if bdT != bdU {
		goto cI
	}
	if Kr == 1 {
		kD = kC
		goto M
	}
	bdV = int32(*(*uint8)(unsafe.Add(a, uint32(ahg)+1)))
	bdW = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+157)))
	if bdV == bdW {
		kD = kC
		goto M
	}
cI:
	sw = kC + 1
lH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(iN) <= uint32(sw) {
		goto lI
	}
	bdX = int32(*(*int8)(unsafe.Add(a, uint32(sw))))
	if bdX < -64 {
		sw = sw + 1
		goto lH
	}
	kC = sw
	goto eN
lG:
	if uint32(kC) <= uint32(zZ) {
		goto cI
	}
	if kA != 0 {
		goto lJ
	}
	ag6 = kC - 1
	bdQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag6))))
	oM = ag6
	oN = bdQ
ai:
	if agZ == 2 {
		goto lK
	}
	aha = 1
	switch oN - 10 {
	case 0:
		goto lL
	case 1, 2, 3:
		pT = aha
		goto N
	default:
	}
	if uint32(oN-8232) < 2 {
		goto lM
	}
	if oN == 133 {
		goto lN
	}
	ahf = 0
lO:
	if ahf == 0 {
		goto cI
	}
	kD = kC
	goto M
lJ:
	ag0 = kC
lP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j5 = ag0 - 1
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	if k8&192 == 128 {
		ag0 = j5
		goto lP
	}
	if uint32(k8) < 192 {
		oM = j5
		oN = k8
		goto ai
	}
	bdI = int32(*(*uint8)(unsafe.Add(a, uint32(j5+1))))
	wL = bdI & 63
	if k8&32 == 0 {
		goto lQ
	}
	if k8&16 == 0 {
		goto lR
	}
	if k8&8 == 0 {
		goto lS
	}
	ag2 = 4
	bdM = int32(*(*uint8)(unsafe.Add(a, uint32(j5+ag2))))
	Kq = 63
	ag3 = bdM & Kq
	bdN = int32(*(*uint8)(unsafe.Add(a, uint32(j5+3))))
	ag4 = bdN & Kq
	bdO = int32(*(*uint8)(unsafe.Add(a, uint32(j5+2))))
	ag5 = bdO & Kq
	if k8&ag2 == 0 {
		goto lT
	}
	bdP = int32(*(*uint8)(unsafe.Add(a, uint32(j5+5))))
	oM = j5
	oN = bdP&63 | (k8<<30&1073741824 | wL<<24 | ag5<<18 | ag4<<12 | ag3<<6)
	goto ai
lQ:
	oM = j5
	oN = k8<<6&1984 | wL
	goto ai
lR:
	bdJ = int32(*(*uint8)(unsafe.Add(a, uint32(j5+2))))
	oM = j5
	oN = bdJ&63 | (k8<<12&61440 | wL<<6)
	goto ai
lS:
	bdK = int32(*(*uint8)(unsafe.Add(a, uint32(j5+3))))
	ag1 = 63
	bdL = int32(*(*uint8)(unsafe.Add(a, uint32(j5+2))))
	oM = j5
	oN = bdK&ag1 | (k8<<18&1835008 | wL<<12 | bdL&ag1<<6)
	goto ai
lT:
	oM = j5
	oN = k8<<24&50331648 | wL<<18 | ag5<<12 | ag4<<6 | ag3
	goto ai
eO:
	ahf = ahe
	goto lO
N:
	*(*int32)(unsafe.Add(a, uint32(pt))) = pT
	ahe = 1
	goto eO
lK:
	ag7 = 1
	switch oN - 10 {
	case 0:
	default:
		ahe = 0
		goto eO
	case 3:
		pT = ag7
		goto N
	}
	if uint32(oM) <= uint32(zZ) {
		pT = ag7
		goto N
	}
	ag8 = 1
	bdR = int32(*(*uint8)(unsafe.Add(a, uint32(oM-ag8))))
	if bdR == 13 {
		goto lU
	}
	ag9 = ag8
lV:
	pT = ag9
	goto N
lU:
	ag9 = 2
	goto lV
lM:
	pT = 3
	goto N
lN:
	if kA != 0 {
		goto lW
	}
	ahd = 1
lX:
	pT = ahd
	goto N
lL:
	if uint32(oM) <= uint32(zZ) {
		pT = aha
		goto N
	}
	ahb = 1
	bdS = int32(*(*uint8)(unsafe.Add(a, uint32(oM-ahb))))
	if bdS == 13 {
		goto lY
	}
	ahc = ahb
lZ:
	pT = ahc
	goto N
lY:
	ahc = 2
	goto lZ
lW:
	ahd = 2
	goto lX
lI:
	kC = sw
	goto eN
lF:
	if uint32(k9) <= uint32(z0) {
		goto cH
	}
	if kA != 0 {
		goto l0
	}
	aho = k9 - 1
	bd6 = int32(*(*uint8)(unsafe.Add(a, uint32(aho))))
	oO = aho
	oP = bd6
aj:
	if ahh == 2 {
		goto l1
	}
	ahs = 1
	switch oP - 10 {
	case 0:
		goto l2
	case 1, 2, 3:
		pU = ahs
		goto O
	default:
	}
	if uint32(oP-8232) < 2 {
		goto l3
	}
	if oP == 133 {
		goto l4
	}
	ahx = 0
l5:
	if ahx != 0 {
		kD = k9
		goto M
	}
	goto cH
l0:
	ahi = k9
l6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j6 = ahi - 1
	la = int32(*(*uint8)(unsafe.Add(a, uint32(j6))))
	if la&192 == 128 {
		ahi = j6
		goto l6
	}
	if uint32(la) < 192 {
		oO = j6
		oP = la
		goto aj
	}
	bdY = int32(*(*uint8)(unsafe.Add(a, uint32(j6+1))))
	wM = bdY & 63
	if la&32 == 0 {
		goto l7
	}
	if la&16 == 0 {
		goto l8
	}
	if la&8 == 0 {
		goto l9
	}
	ahk = 4
	bd2 = int32(*(*uint8)(unsafe.Add(a, uint32(j6+ahk))))
	Ks = 63
	ahl = bd2 & Ks
	bd3 = int32(*(*uint8)(unsafe.Add(a, uint32(j6+3))))
	ahm = bd3 & Ks
	bd4 = int32(*(*uint8)(unsafe.Add(a, uint32(j6+2))))
	ahn = bd4 & Ks
	if la&ahk == 0 {
		goto ma
	}
	bd5 = int32(*(*uint8)(unsafe.Add(a, uint32(j6+5))))
	oO = j6
	oP = bd5&63 | (la<<30&1073741824 | wM<<24 | ahn<<18 | ahm<<12 | ahl<<6)
	goto aj
l7:
	oO = j6
	oP = la<<6&1984 | wM
	goto aj
l8:
	bdZ = int32(*(*uint8)(unsafe.Add(a, uint32(j6+2))))
	oO = j6
	oP = bdZ&63 | (la<<12&61440 | wM<<6)
	goto aj
l9:
	bd0 = int32(*(*uint8)(unsafe.Add(a, uint32(j6+3))))
	ahj = 63
	bd1 = int32(*(*uint8)(unsafe.Add(a, uint32(j6+2))))
	oO = j6
	oP = bd0&ahj | (la<<18&1835008 | wM<<12 | bd1&ahj<<6)
	goto aj
ma:
	oO = j6
	oP = la<<24&50331648 | wM<<18 | ahn<<12 | ahm<<6 | ahl
	goto aj
eP:
	ahx = ahw
	goto l5
O:
	*(*int32)(unsafe.Add(a, uint32(pt))) = pU
	ahw = 1
	goto eP
l1:
	ahp = 1
	switch oP - 10 {
	case 0:
	default:
		ahw = 0
		goto eP
	case 3:
		pU = ahp
		goto O
	}
	if uint32(oO) <= uint32(z0) {
		pU = ahp
		goto O
	}
	ahq = 1
	bd7 = int32(*(*uint8)(unsafe.Add(a, uint32(oO-ahq))))
	if bd7 == 13 {
		goto mb
	}
	ahr = ahq
mc:
	pU = ahr
	goto O
mb:
	ahr = 2
	goto mc
l3:
	pU = 3
	goto O
l4:
	if kA != 0 {
		goto md
	}
	ahv = 1
me:
	pU = ahv
	goto O
l2:
	if uint32(oO) <= uint32(z0) {
		pU = ahs
		goto O
	}
	aht = 1
	bd8 = int32(*(*uint8)(unsafe.Add(a, uint32(oO-aht))))
	if bd8 == 13 {
		goto mf
	}
	ahu = aht
mg:
	pU = ahu
	goto O
mf:
	ahu = 2
	goto mg
md:
	ahv = 2
	goto me
j4:
	ahz = 1
	ahA = int32(*(*uint8)(unsafe.Add(a, uint32(qZ))))
	bed = int32(*(*uint8)(unsafe.Add(a, uint32(ps+int32(uint32(ahA)>>3)))))
	if int32(uint32(bed)>>(uint(ahA&7)%32))&ahz == 0 {
		qZ = qZ + ahz
		goto j3
	}
	goto j5
j6:
	oD = pQ
	k5 = ws
	o4 = sf
	oE = wt
	eO = qO
	oF = 0
	hk = ex
	o5 = qZ
	mL = iN
	iW = sh
	o6 = wu
	o7 = wv
	kz = ww
	o8 = qP
	pN = wx
	oG = qQ
	o9 = wy
	fn = wz
	pa = ps
	pb = kA
	pc = pt
	pd = qR
	pe = iS
	pf = wA
	pg = kB
	ph = si
	pi = sj
	pj = k6
	pk = k7
	pl = qS
	oH = wB
	pm = sk
	pn = sl
	oI = wC
	po = wD
	pp = sm
	pq = sn
	goto H
j7:
	bek = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	if bek == k7&255 {
		goto mh
	}
	ahF = 1
	z2 = j7 - ahF
	Kw = 0
	z3 = iX + ahF
	if base.B2i32(z3&3 == Kw)|base.B2i32(z2 == Kw) != 0 {
		q0 = z3
		q1 = z2
		wN = base.B2i32(z2 != Kw)
		goto cB
	}
	bel = int32(*(*uint8)(unsafe.Add(a, uint32(z3))))
	if bel == k7&255 {
		sz = z3
		sA = z2
		goto aL
	}
	ahG = 2
	z4 = j7 - ahG
	Kx = 0
	z5 = iX + ahG
	if base.B2i32(z5&3 == Kx)|base.B2i32(z4 == Kx) != 0 {
		q0 = z5
		q1 = z4
		wN = base.B2i32(z4 != Kx)
		goto cB
	}
	bem = int32(*(*uint8)(unsafe.Add(a, uint32(z5))))
	if bem == k7&255 {
		sz = z5
		sA = z4
		goto aL
	}
	Ky = 3
	z6 = j7 - Ky
	Kz = 0
	z7 = iX + Ky
	if base.B2i32(z7&Ky == Kz)|base.B2i32(z6 == Kz) != 0 {
		q0 = z7
		q1 = z6
		wN = base.B2i32(z6 != Kz)
		goto cB
	}
	ben = int32(*(*uint8)(unsafe.Add(a, uint32(z7))))
	if ben == k7&255 {
		sz = z7
		sA = z6
		goto aL
	}
	ahH = 4
	ahI = j7 - ahH
	q0 = iX + ahH
	q1 = ahI
	wN = base.B2i32(ahI != 0)
	goto cB
mh:
	sz = iX
	sA = j7
	goto aL
j8:
	z8 = q0
	KA = q1
mi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bep = *(*int32)(unsafe.Add(a, uint32(z8)))
	ahK = bep ^ ahJ*16843009
	ahL = -2139062144
	if (16843008-ahK|ahK)&ahL != ahL {
		sz = z8
		sA = KA
		goto aL
	}
	ahM = 4
	ahN = z8 + ahM
	KB = KA - ahM
	if 3 < uint32(KB) {
		z8 = ahN
		KA = KB
		goto mi
	}
	ahO = ahN
	KC = KB
	goto j9
kb:
	wO = z9
	goto kc
kd:
	if wO != 0 {
		Aj = wO
		goto eF
	}
	Aa = 0
	if base.B2i32(iX&3 == Aa)|base.B2i32(j7 == Aa) == Aa {
		goto mj
	}
	q2 = iX
	q3 = j7
	wP = base.B2i32(j7 != Aa)
cJ:
	if wP == 0 {
		goto eQ
	}
	ahW = k6 & 255
	bev = int32(*(*uint8)(unsafe.Add(a, uint32(q2))))
	if base.B2i32(ahW == bev)|base.B2i32(uint32(q3) < 4) == 0 {
		goto mk
	}
	ah1 = q2
	KJ = q3
ml:
	if KJ == 0 {
		goto eQ
	}
	sB = ah1
	sC = KJ
aR:
	Ai = sB
	ah2 = sC
mm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bex = int32(*(*uint8)(unsafe.Add(a, uint32(Ai))))
	if k6&255 == bex {
		goto mn
	}
	ah3 = 1
	ah4 = ah2 - ah3
	if ah4 != 0 {
		Ai = Ai + ah3
		ah2 = ah4
		goto mm
	}
eQ:
	KK = 0
mo:
	if KK != 0 {
		goto mp
	}
	ah5 = kE
mq:
	Aj = ah5
	goto eF
mj:
	ber = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	if ber == k6&255 {
		goto mr
	}
	ahS = 1
	Ab = j7 - ahS
	KD = 0
	Ac = iX + ahS
	if base.B2i32(Ac&3 == KD)|base.B2i32(Ab == KD) != 0 {
		q2 = Ac
		q3 = Ab
		wP = base.B2i32(Ab != KD)
		goto cJ
	}
	bes = int32(*(*uint8)(unsafe.Add(a, uint32(Ac))))
	if bes == k6&255 {
		sB = Ac
		sC = Ab
		goto aR
	}
	ahT = 2
	Ad = j7 - ahT
	KE = 0
	Ae = iX + ahT
	if base.B2i32(Ae&3 == KE)|base.B2i32(Ad == KE) != 0 {
		q2 = Ae
		q3 = Ad
		wP = base.B2i32(Ad != KE)
		goto cJ
	}
	bet = int32(*(*uint8)(unsafe.Add(a, uint32(Ae))))
	if bet == k6&255 {
		sB = Ae
		sC = Ad
		goto aR
	}
	KF = 3
	Af = j7 - KF
	KG = 0
	Ag = iX + KF
	if base.B2i32(Ag&KF == KG)|base.B2i32(Af == KG) != 0 {
		q2 = Ag
		q3 = Af
		wP = base.B2i32(Af != KG)
		goto cJ
	}
	beu = int32(*(*uint8)(unsafe.Add(a, uint32(Ag))))
	if beu == k6&255 {
		sB = Ag
		sC = Af
		goto aR
	}
	ahU = 4
	ahV = j7 - ahU
	q2 = iX + ahU
	q3 = ahV
	wP = base.B2i32(ahV != 0)
	goto cJ
mr:
	sB = iX
	sC = j7
	goto aR
mk:
	Ah = q2
	KH = q3
ms:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bew = *(*int32)(unsafe.Add(a, uint32(Ah)))
	ahX = bew ^ ahW*16843009
	ahY = -2139062144
	if (16843008-ahX|ahX)&ahY != ahY {
		sB = Ah
		sC = KH
		goto aR
	}
	ahZ = 4
	ah0 = Ah + ahZ
	KI = KH - ahZ
	if 3 < uint32(KI) {
		Ah = ah0
		KH = KI
		goto ms
	}
	ah1 = ah0
	KJ = KI
	goto ml
mn:
	KK = Ai
	goto mo
mp:
	ah5 = KK
	goto mq
ke:
	ah6 = wO
	goto kf
ip:
	aid = -52
	goto iq
ir:
	aie = -50
	goto is
it:
	aif = -56
	goto iu
eR:
	eR = dp
	eX = dq
	eY = dr
	eZ = ds
	e0 = dl
	fq = dt
	gu = -48
	eD = dv
	ez = dw
	eP = dx
	e1 = dy
	hf = dz
	e2 = dA
	hg = dB
	e3 = dC
	e4 = dm
	gx = dD
	eS = dE
	eT = dF
	e5 = dG
	e6 = dH
	eQ = dI
	eU = dJ
	hh = dK
	hi = dL
	e7 = dM
	e8 = dN
	eV = dP
	e9 = dQ
	fa = dR
	eW = dS
	fb = dT
	fc = dU
	fd = dV
	fe = dW
	ff = dX
	fg = dY
	fh = dZ
	fi = d0
	fj = d1
	fk = d2
	hj = d3
	goto p
mt:
	eR = dp
	eX = dq
	eY = dr
	eZ = ds
	e0 = dl
	fq = dt
	gu = -63
	eD = dv
	ez = dw
	eP = dx
	e1 = dy
	hf = dz
	e2 = dA
	hg = dB
	e3 = dC
	e4 = dm
	gx = dD
	eS = dE
	eT = dF
	e5 = dG
	e6 = dH
	eQ = dI
	eU = dJ
	hh = dK
	hi = dL
	e7 = dM
	e8 = dN
	eV = dP
	e9 = dQ
	fa = dR
	eW = dS
	fb = dT
	fc = dU
	fd = dV
	fe = dW
	ff = dX
	fg = dY
	fh = dZ
	fi = d0
	fj = d1
	fk = d2
	hj = d3
	goto p
iw:
	eR = Ap
	eX = Aq
	eY = Ar
	eZ = As
	e0 = wQ
	fq = At
	gu = -47
	eD = Au
	ez = Av
	eP = Aw
	e1 = Ax
	hf = Ay
	e2 = Az
	hg = AA
	e3 = AB
	e4 = wS
	gx = AC
	eS = AD
	eT = AE
	e5 = AF
	e6 = AG
	eQ = AH
	eU = AI
	hh = AJ
	hi = AK
	e7 = AL
	e8 = AM
	eV = AN
	e9 = AO
	fa = AP
	eW = AQ
	fb = AR
	fc = AS
	fd = AT
	fe = AU
	ff = AV
	fg = AW
	fh = AX
	fi = AY
	fj = AZ
	fk = A0
	hj = A1
	goto p
ix:
	eR = Ap
	eX = Aq
	eY = Ar
	eZ = As
	e0 = wQ
	fq = At
	gu = -53
	eD = Au
	ez = Av
	eP = Aw
	e1 = Ax
	hf = Ay
	e2 = Az
	hg = AA
	e3 = AB
	e4 = wS
	gx = AC
	eS = AD
	eT = AE
	e5 = AF
	e6 = AG
	eQ = AH
	eU = AI
	hh = AJ
	hi = AK
	e7 = AL
	e8 = AM
	eV = AN
	e9 = AO
	fa = AP
	eW = AQ
	fb = AR
	fc = AS
	fd = AT
	fe = AU
	ff = AV
	fg = AW
	fh = AX
	fi = AY
	fj = AZ
	fk = A0
	hj = A1
	goto p
g:
	*(*uint8)(unsafe.Add(a, uint32(du)+48)) = uint8(es)
	aeL = du + dm
	if uint32(d6) <= uint32(aeL+dm) {
		goto mu
	}
	aeO = du
	y4 = aeL
	bbj = d6
mv:
	if dO != 0 {
		goto mw
	}
mx:
	bWj = *(*int32)(unsafe.Add(a, uint32(aeO)+24))
	*(*int32)(unsafe.Add(a, uint32(y4)+24)) = bWj + 1
	Ap = dp
	Aq = dq
	Ar = dr
	As = ds
	wQ = dl
	At = dt
	wR = d7
	px = y4
	aig = d8
	KO = d9
	sG = d4
	aih = ea
	aii = eb
	aij = ec
	aik = ed
	ail = ee
	Au = dv
	aim = ef
	Av = dw
	Aw = dx
	ain = eg
	Ax = dy
	aio = eh
	aip = ei
	Ay = dz
	aiq = y4
	Az = dA
	AA = dB
	air = ej
	AB = dC
	wS = dm
	AC = dD
	AD = dE
	ais = d5
	AE = dF
	AF = dG
	AG = dH
	AH = dI
	AI = dJ
	AJ = dK
	AK = dL
	AL = dM
	AM = dN
	ait = dO
	AN = dP
	AO = dQ
	aiu = ek
	aiv = el
	AP = dR
	AQ = dS
	AR = dT
	AS = dU
	AT = dV
	aiw = em
	aix = en
	aiy = bbj
	aiz = eo
	AU = dW
	AV = dX
	AW = dY
	AX = dZ
	AY = d0
	AZ = d1
	A0 = d2
	A1 = d3
	aiA = ep
	aiB = eq
	aiC = er
	goto iv
my:
	bV9 = *(*int32)(unsafe.Add(a, uint32(jL)))
	dp = az
	dq = aA
	dr = aB
	ds = aC
	dl = aD
	dt = aE
	d7 = 0
	du = jL
	d8 = bV9
	d9 = fm
	d4 = aw
	ea = bd
	eb = be
	ec = bf
	ed = bg
	ee = bh
	dv = aF
	ef = bY
	dw = aG
	dx = aH
	eg = b1
	dy = aI
	eh = b3
	ei = bZ
	dz = ax
	dA = aJ
	dB = aK
	ej = b0
	dC = aL
	dm = aM
	dD = aN
	dE = aO
	d5 = b4
	dF = aP
	dG = aQ
	dH = aR
	dI = aS
	dJ = aT
	dK = aU
	dL = aV
	dM = aW
	dN = aX
	dO = b5
	dP = aY
	dQ = aZ
	ek = cd
	el = ce
	dR = a0
	dS = a1
	dT = a2
	dU = a3
	dV = a4
	em = b6
	en = b7
	d6 = b8
	eo = b9
	dW = a5
	dX = a6
	dY = a7
	dZ = a8
	d0 = a9
	d1 = ba
	d2 = bb
	d3 = bc
	ep = ca
	eq = cb
	er = cc
	es = 24
	goto g
b:
	eR = bi
	eX = bj
	eY = bk
	eZ = bl
	e0 = bm
	fq = bn
	gu = -2
	eD = bo
	ez = bp
	eP = bq
	e1 = br
	hf = bs
	e2 = bt
	hg = bu
	e3 = bv
	e4 = bw
	gx = bx
	eS = by
	eT = bz
	e5 = bA
	e6 = bB
	eQ = bC
	eU = bD
	hh = bE
	hi = bF
	e7 = bG
	e8 = bH
	eV = bI
	e9 = bJ
	fa = bK
	eW = bL
	fb = bM
	fc = bN
	fd = bO
	fe = bP
	ff = bQ
	fg = bR
	fh = bS
	fi = bT
	fj = bU
	fk = bV
	hj = bW
	goto p
eS:
	bV8 = *(*int32)(unsafe.Add(a, uint32(aeK)))
	dp = bad
	dq = bae
	dr = baf
	ds = bag
	dl = bah
	dt = bai
	d7 = 0
	du = aeK
	d8 = bV8
	d9 = bbe
	d4 = baj
	ea = bak
	eb = bal
	ec = bam
	ed = ban
	ee = bao
	dv = bap
	ef = baq
	dw = bar
	dx = bas
	eg = bat
	dy = bau
	eh = bav
	ei = baw
	dz = bax
	dA = bay
	dB = baz
	ej = baA
	dC = baB
	dm = baC
	dD = baD
	dE = baE
	d5 = baF
	dF = baG
	dG = baH
	dH = baI
	dI = baJ
	dJ = baK
	dK = baL
	dL = baM
	dM = baN
	dN = baO
	dO = baP
	dP = baQ
	dQ = baR
	ek = baS
	el = baT
	dR = baU
	dS = baV
	dT = baW
	dU = baX
	dV = baY
	em = baZ
	en = ba0
	d6 = ba1
	eo = ba2
	dW = ba3
	dX = ba4
	dY = ba5
	dZ = ba6
	d0 = ba7
	d1 = ba8
	d2 = ba9
	d3 = bba
	ep = bbb
	eq = bbc
	er = bbd
	es = 202
	goto g
eT:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bac + rR
	bad = az
	bae = aA
	baf = aB
	bag = aC
	bah = aD
	bai = aE
	aeK = d
	baj = aw
	bak = bd
	bal = be
	bam = bf
	ban = bg
	bao = bh
	bap = aF
	baq = bY
	bar = aG
	bas = aH
	bat = b1
	bau = aI
	bav = b3
	baw = bZ
	bax = ax
	bay = aJ
	baz = aK
	baA = b0
	baB = aL
	baC = aM
	baD = aN
	baE = aO
	baF = b4
	baG = aP
	baH = aQ
	baI = aR
	baJ = aS
	baK = aT
	baL = aU
	baM = aV
	baN = aW
	baO = aX
	baP = b5
	baQ = aY
	baR = aZ
	baS = cd
	baT = ce
	baU = a0
	baV = a1
	baW = a2
	baX = a3
	baY = a4
	baZ = b6
	ba0 = b7
	ba1 = b8
	ba2 = b9
	ba3 = a5
	ba4 = a6
	ba5 = a7
	ba6 = a8
	ba7 = a9
	ba8 = ba
	ba9 = bb
	bba = bc
	bbb = ca
	bbc = cb
	bbd = cc
	bbe = b2
	goto eS
mz:
	bV7 = *(*int32)(unsafe.Add(a, uint32(y1)))
	dp = adI
	dq = adK
	dr = adL
	ds = adM
	dl = adN
	dt = adO
	d7 = 0
	du = y1
	d8 = bV7
	d9 = adJ
	d4 = adP
	ea = adQ
	eb = adR
	ec = adS
	ed = adT
	ee = adU
	dv = adV
	ef = adW
	dw = adX
	dx = adY
	eg = adZ
	dy = ad0
	eh = ad1
	ei = ad2
	dz = ad3
	dA = ad4
	dB = ad5
	ej = ad6
	dC = ad7
	dm = ad8
	dD = ad9
	dE = aea
	d5 = aeb
	dF = aec
	dG = aed
	dH = aee
	dI = aef
	dJ = aeg
	dK = aeh
	dL = aei
	dM = aej
	dN = aek
	dO = ael
	dP = aem
	dQ = aen
	ek = aeo
	el = aep
	dR = aeq
	dS = aer
	dT = aes
	dU = aet
	dV = aeu
	em = aev
	en = aew
	d6 = aex
	eo = aey
	dW = aez
	dX = aeA
	dY = aeB
	dZ = aeC
	d0 = aeD
	d1 = aeE
	d2 = aeF
	d3 = aeG
	ep = aeH
	eq = aeI
	er = aeJ
	es = 203
	goto g
eU:
	bV6 = *(*int32)(unsafe.Add(a, uint32(y1)+4))
	if uint32(bab) <= uint32(bV6) {
		h = adI
		ae = adJ
		i = adK
		j = adL
		k = adM
		f = adN
		l = adO
		b = y1
		ah = a99
		g = adP
		W = adQ
		X = adR
		Y = adS
		Z = adT
		aa = adU
		n = adV
		ad = adW
		o = adX
		p = adY
		ag = adZ
		q = ad0
		ar = ad1
		af = ad2
		e = ad3
		ay = baa
		r = ad4
		s = ad5
		au = ad6
		t = ad7
		u = ad8
		v = ad9
		w = aea
		ai = aeb
		x = aec
		y = aed
		z = aee
		A = aef
		B = aeg
		C = aeh
		D = aei
		E = aej
		F = aek
		aj = ael
		G = aem
		H = aen
		as = aeo
		at = aep
		I = aeq
		J = aer
		K = aes
		L = aet
		N = aeu
		ak = aev
		al = aew
		aq = aex
		am = aey
		O = aez
		P = aeA
		Q = aeB
		R = aeC
		S = aeD
		T = aeE
		U = aeF
		V = aeG
		an = aeH
		ao = aeI
		ap = aeJ
		goto d
	}
	goto mz
mA:
	adI = az
	adJ = b2
	adK = aA
	adL = aB
	adM = aC
	adN = aD
	adO = aE
	y1 = d
	a99 = fm
	adP = aw
	adQ = bd
	adR = be
	adS = bf
	adT = bg
	adU = bh
	adV = aF
	adW = bY
	adX = aG
	adY = aH
	adZ = b1
	ad0 = aI
	ad1 = b3
	ad2 = bZ
	ad3 = ax
	baa = fl
	ad4 = aJ
	ad5 = aK
	ad6 = b0
	ad7 = aL
	ad8 = aM
	ad9 = aN
	aea = aO
	aeb = b4
	aec = aP
	aed = aQ
	aee = aR
	aef = aS
	aeg = aT
	aeh = aU
	aei = aV
	aej = aW
	aek = aX
	ael = b5
	aem = aY
	aen = aZ
	aeo = cd
	aep = ce
	aeq = a0
	aer = a1
	aes = a2
	aet = a3
	aeu = a4
	aev = b6
	aew = b7
	aex = b8
	aey = b9
	aez = a5
	aeA = a6
	aeB = a7
	aeC = a8
	aeD = a9
	aeE = ba
	aeF = bb
	aeG = bc
	aeH = ca
	aeI = cb
	aeJ = cc
	bab = aGI + 1
	goto eU
eV:
	bV4 = *(*int32)(unsafe.Add(a, uint32(y0)+4))
	if a96 == bV4 {
		h = acG
		ae = acH
		i = acI
		j = acJ
		k = acK
		f = acL
		l = acM
		b = y0
		ah = a97
		g = acN
		W = acO
		X = acP
		Y = acQ
		Z = acR
		aa = acS
		n = acT
		ad = acU
		o = acV
		p = acW
		ag = acX
		q = acY
		ar = acZ
		af = ac0
		e = ac1
		ay = a98
		r = ac2
		s = ac3
		au = ac4
		t = ac5
		u = ac6
		v = ac7
		w = ac8
		ai = ac9
		x = ada
		y = adb
		z = adc
		A = add
		B = ade
		C = adf
		D = adg
		E = adh
		F = adi
		aj = adj
		G = adk
		H = adl
		as = adm
		at = adn
		I = ado
		J = adp
		K = adq
		L = adr
		N = ads
		ak = adt
		al = adu
		aq = adv
		am = adw
		O = adx
		P = ady
		Q = adz
		R = adA
		S = adB
		T = adC
		U = adD
		V = adE
		an = adF
		ao = adG
		ap = adH
		goto d
	}
	bV5 = *(*int32)(unsafe.Add(a, uint32(y0)))
	dp = acG
	dq = acI
	dr = acJ
	ds = acK
	dl = acL
	dt = acM
	d7 = 0
	du = y0
	d8 = bV5
	d9 = acH
	d4 = acN
	ea = acO
	eb = acP
	ec = acQ
	ed = acR
	ee = acS
	dv = acT
	ef = acU
	dw = acV
	dx = acW
	eg = acX
	dy = acY
	eh = acZ
	ei = ac0
	dz = ac1
	dA = ac2
	dB = ac3
	ej = ac4
	dC = ac5
	dm = ac6
	dD = ac7
	dE = ac8
	d5 = ac9
	dF = ada
	dG = adb
	dH = adc
	dI = add
	dJ = ade
	dK = adf
	dL = adg
	dM = adh
	dN = adi
	dO = adj
	dP = adk
	dQ = adl
	ek = adm
	el = adn
	dR = ado
	dS = adp
	dT = adq
	dU = adr
	dV = ads
	em = adt
	en = adu
	d6 = adv
	eo = adw
	dW = adx
	dX = ady
	dY = adz
	dZ = adA
	d0 = adB
	d1 = adC
	d2 = adD
	d3 = adE
	ep = adF
	eq = adG
	er = adH
	es = 26
	goto g
eW:
	bV2 = *(*int32)(unsafe.Add(a, uint32(yZ)+4))
	if uint32(a93) <= uint32(bV2) {
		h = abE
		ae = abF
		i = abG
		j = abH
		k = abI
		f = abJ
		l = abK
		b = yZ
		ah = a94
		g = abL
		W = abM
		X = abN
		Y = abO
		Z = abP
		aa = abQ
		n = abR
		ad = abS
		o = abT
		p = abU
		ag = abV
		q = abW
		ar = abX
		af = abY
		e = abZ
		ay = a95
		r = ab0
		s = ab1
		au = ab2
		t = ab3
		u = ab4
		v = ab5
		w = ab6
		ai = ab7
		x = ab8
		y = ab9
		z = aca
		A = acb
		B = acc
		C = acd
		D = ace
		E = acf
		F = acg
		aj = ach
		G = aci
		H = acj
		as = ack
		at = acl
		I = acm
		J = acn
		K = aco
		L = acp
		N = acq
		ak = acr
		al = acs
		aq = act
		am = acu
		O = acv
		P = acw
		Q = acx
		R = acy
		S = acz
		T = acA
		U = acB
		V = acC
		an = acD
		ao = acE
		ap = acF
		goto d
	}
	bV3 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	dp = abE
	dq = abG
	dr = abH
	ds = abI
	dl = abJ
	dt = abK
	d7 = 0
	du = yZ
	d8 = bV3
	d9 = abF
	d4 = abL
	ea = abM
	eb = abN
	ec = abO
	ed = abP
	ee = abQ
	dv = abR
	ef = abS
	dw = abT
	dx = abU
	eg = abV
	dy = abW
	eh = abX
	ei = abY
	dz = abZ
	dA = ab0
	dB = ab1
	ej = ab2
	dC = ab3
	dm = ab4
	dD = ab5
	dE = ab6
	d5 = ab7
	dF = ab8
	dG = ab9
	dH = aca
	dI = acb
	dJ = acc
	dK = acd
	dL = ace
	dM = acf
	dN = acg
	dO = ach
	dP = aci
	dQ = acj
	ek = ack
	el = acl
	dR = acm
	dS = acn
	dT = aco
	dU = acp
	dV = acq
	em = acr
	en = acs
	d6 = act
	eo = acu
	dW = acv
	dX = acw
	dY = acx
	dZ = acy
	d0 = acz
	d1 = acA
	d2 = acB
	d3 = acC
	ep = acD
	eq = acE
	er = acF
	es = 28
	goto g
eX:
	bV0 = *(*int32)(unsafe.Add(a, uint32(yY)+4))
	if uint32(a92) <= uint32(bV0) {
		h = aaC
		ae = aaD
		i = aaE
		j = aaF
		k = aaG
		f = aaH
		l = aaI
		b = yY
		ah = a90
		g = aaJ
		W = aaK
		X = aaL
		Y = aaM
		Z = aaN
		aa = aaO
		n = aaP
		ad = aaQ
		o = aaR
		p = aaS
		ag = aaT
		q = aaU
		ar = aaV
		af = aaW
		e = aaX
		ay = a91
		r = aaY
		s = aaZ
		au = aa0
		t = aa1
		u = aa2
		v = aa3
		w = aa4
		ai = aa5
		x = aa6
		y = aa7
		z = aa8
		A = aa9
		B = aba
		C = abb
		D = abc
		E = abd
		F = abe
		aj = abf
		G = abg
		H = abh
		as = abi
		at = abj
		I = abk
		J = abl
		K = abm
		L = abn
		N = abo
		ak = abp
		al = abq
		aq = abr
		am = abs
		O = abt
		P = abu
		Q = abv
		R = abw
		S = abx
		T = aby
		U = abz
		V = abA
		an = abB
		ao = abC
		ap = abD
		goto d
	}
	bV1 = *(*int32)(unsafe.Add(a, uint32(yY)))
	dp = aaC
	dq = aaE
	dr = aaF
	ds = aaG
	dl = aaH
	dt = aaI
	d7 = 0
	du = yY
	d8 = bV1
	d9 = aaD
	d4 = aaJ
	ea = aaK
	eb = aaL
	ec = aaM
	ed = aaN
	ee = aaO
	dv = aaP
	ef = aaQ
	dw = aaR
	dx = aaS
	eg = aaT
	dy = aaU
	eh = aaV
	ei = aaW
	dz = aaX
	dA = aaY
	dB = aaZ
	ej = aa0
	dC = aa1
	dm = aa2
	dD = aa3
	dE = aa4
	d5 = aa5
	dF = aa6
	dG = aa7
	dH = aa8
	dI = aa9
	dJ = aba
	dK = abb
	dL = abc
	dM = abd
	dN = abe
	dO = abf
	dP = abg
	dQ = abh
	ek = abi
	el = abj
	dR = abk
	dS = abl
	dT = abm
	dU = abn
	dV = abo
	em = abp
	en = abq
	d6 = abr
	eo = abs
	dW = abt
	dX = abu
	dY = abv
	dZ = abw
	d0 = abx
	d1 = aby
	d2 = abz
	d3 = abA
	ep = abB
	eq = abC
	er = abD
	es = 205
	goto g
mB:
	aaC = az
	aaD = b2
	aaE = aA
	aaF = aB
	aaG = aC
	aaH = aD
	aaI = aE
	yY = d
	a90 = fm
	aaJ = aw
	aaK = bd
	aaL = be
	aaM = bf
	aaN = bg
	aaO = bh
	aaP = aF
	aaQ = bY
	aaR = aG
	aaS = aH
	aaT = b1
	aaU = aI
	aaV = b3
	aaW = bZ
	aaX = ax
	a91 = fl
	aaY = aJ
	aaZ = aK
	aa0 = b0
	aa1 = aL
	aa2 = aM
	aa3 = aN
	aa4 = aO
	aa5 = b4
	aa6 = aP
	aa7 = aQ
	aa8 = aR
	aa9 = aS
	aba = aT
	abb = aU
	abc = aV
	abd = aW
	abe = aX
	abf = b5
	abg = aY
	abh = aZ
	abi = cd
	abj = ce
	abk = a0
	abl = a1
	abm = a2
	abn = a3
	abo = a4
	abp = b6
	abq = b7
	abr = b8
	abs = b9
	abt = a5
	abu = a6
	abv = a7
	abw = a8
	abx = a9
	aby = ba
	abz = bb
	abA = bc
	abB = ca
	abC = cb
	abD = cc
	a92 = aGS + 1
	goto eX
eY:
	bVY = *(*int32)(unsafe.Add(a, uint32(yX)+4))
	if a9X == bVY {
		h = ZA
		ae = ZB
		i = ZC
		j = ZD
		k = ZE
		f = ZF
		l = ZG
		b = yX
		ah = a9Y
		g = ZH
		W = ZI
		X = ZJ
		Y = ZK
		Z = ZL
		aa = ZM
		n = ZN
		ad = ZO
		o = ZP
		p = ZQ
		ag = ZR
		q = ZS
		ar = ZT
		af = ZU
		e = ZV
		ay = a9Z
		r = ZW
		s = ZX
		au = ZY
		t = ZZ
		u = Z0
		v = Z1
		w = Z2
		ai = Z3
		x = Z4
		y = Z5
		z = Z6
		A = Z7
		B = Z8
		C = Z9
		D = aaa
		E = aab
		F = aac
		aj = aad
		G = aae
		H = aaf
		as = aag
		at = aah
		I = aai
		J = aaj
		K = aak
		L = aal
		N = aam
		ak = aan
		al = aao
		aq = aap
		am = aaq
		O = aar
		P = aas
		Q = aat
		R = aau
		S = aav
		T = aaw
		U = aax
		V = aay
		an = aaz
		ao = aaA
		ap = aaB
		goto d
	}
	bVZ = *(*int32)(unsafe.Add(a, uint32(yX)))
	dp = ZA
	dq = ZC
	dr = ZD
	ds = ZE
	dl = ZF
	dt = ZG
	d7 = 0
	du = yX
	d8 = bVZ
	d9 = ZB
	d4 = ZH
	ea = ZI
	eb = ZJ
	ec = ZK
	ed = ZL
	ee = ZM
	dv = ZN
	ef = ZO
	dw = ZP
	dx = ZQ
	eg = ZR
	dy = ZS
	eh = ZT
	ei = ZU
	dz = ZV
	dA = ZW
	dB = ZX
	ej = ZY
	dC = ZZ
	dm = Z0
	dD = Z1
	dE = Z2
	d5 = Z3
	dF = Z4
	dG = Z5
	dH = Z6
	dI = Z7
	dJ = Z8
	dK = Z9
	dL = aaa
	dM = aab
	dN = aac
	dO = aad
	dP = aae
	dQ = aaf
	ek = aag
	el = aah
	dR = aai
	dS = aaj
	dT = aak
	dU = aal
	dV = aam
	em = aan
	en = aao
	d6 = aap
	eo = aaq
	dW = aar
	dX = aas
	dY = aat
	dZ = aau
	d0 = aav
	d1 = aaw
	d2 = aax
	d3 = aay
	ep = aaz
	eq = aaA
	er = aaB
	es = 30
	goto g
eZ:
	bVW = *(*int32)(unsafe.Add(a, uint32(yW)+4))
	if uint32(a9W) <= uint32(bVW) {
		h = Yy
		ae = Yz
		i = YA
		j = YB
		k = YC
		f = YD
		l = YE
		b = yW
		ah = a9U
		g = YF
		W = YG
		X = YH
		Y = YI
		Z = YJ
		aa = YK
		n = YL
		ad = YM
		o = YN
		p = YO
		ag = YP
		q = YQ
		ar = YR
		af = YS
		e = YT
		ay = a9V
		r = YU
		s = YV
		au = YW
		t = YX
		u = YY
		v = YZ
		w = Y0
		ai = Y1
		x = Y2
		y = Y3
		z = Y4
		A = Y5
		B = Y6
		C = Y7
		D = Y8
		E = Y9
		F = Za
		aj = Zb
		G = Zc
		H = Zd
		as = Ze
		at = Zf
		I = Zg
		J = Zh
		K = Zi
		L = Zj
		N = Zk
		ak = Zl
		al = Zm
		aq = Zn
		am = Zo
		O = Zp
		P = Zq
		Q = Zr
		R = Zs
		S = Zt
		T = Zu
		U = Zv
		V = Zw
		an = Zx
		ao = Zy
		ap = Zz
		goto d
	}
	bVX = *(*int32)(unsafe.Add(a, uint32(yW)))
	dp = Yy
	dq = YA
	dr = YB
	ds = YC
	dl = YD
	dt = YE
	d7 = 0
	du = yW
	d8 = bVX
	d9 = Yz
	d4 = YF
	ea = YG
	eb = YH
	ec = YI
	ed = YJ
	ee = YK
	dv = YL
	ef = YM
	dw = YN
	dx = YO
	eg = YP
	dy = YQ
	eh = YR
	ei = YS
	dz = YT
	dA = YU
	dB = YV
	ej = YW
	dC = YX
	dm = YY
	dD = YZ
	dE = Y0
	d5 = Y1
	dF = Y2
	dG = Y3
	dH = Y4
	dI = Y5
	dJ = Y6
	dK = Y7
	dL = Y8
	dM = Y9
	dN = Za
	dO = Zb
	dP = Zc
	dQ = Zd
	ek = Ze
	el = Zf
	dR = Zg
	dS = Zh
	dT = Zi
	dU = Zj
	dV = Zk
	em = Zl
	en = Zm
	d6 = Zn
	eo = Zo
	dW = Zp
	dX = Zq
	dY = Zr
	dZ = Zs
	d0 = Zt
	d1 = Zu
	d2 = Zv
	d3 = Zw
	ep = Zx
	eq = Zy
	er = Zz
	es = 207
	goto g
mC:
	Yy = az
	Yz = b2
	YA = aA
	YB = aB
	YC = aC
	YD = aD
	YE = aE
	yW = d
	a9U = fm
	YF = aw
	YG = bd
	YH = be
	YI = bf
	YJ = bg
	YK = bh
	YL = aF
	YM = bY
	YN = aG
	YO = aH
	YP = b1
	YQ = aI
	YR = b3
	YS = bZ
	YT = ax
	a9V = fl
	YU = aJ
	YV = aK
	YW = b0
	YX = aL
	YY = aM
	YZ = aN
	Y0 = aO
	Y1 = b4
	Y2 = aP
	Y3 = aQ
	Y4 = aR
	Y5 = aS
	Y6 = aT
	Y7 = aU
	Y8 = aV
	Y9 = aW
	Za = aX
	Zb = b5
	Zc = aY
	Zd = aZ
	Ze = cd
	Zf = ce
	Zg = a0
	Zh = a1
	Zi = a2
	Zj = a3
	Zk = a4
	Zl = b6
	Zm = b7
	Zn = b8
	Zo = b9
	Zp = a5
	Zq = a6
	Zr = a7
	Zs = a8
	Zt = a9
	Zu = ba
	Zv = bb
	Zw = bc
	Zx = ca
	Zy = cb
	Zz = cc
	a9W = aG2 + 1
	goto eZ
e0:
	bVU = *(*int32)(unsafe.Add(a, uint32(yV)+4))
	if a9R == bVU {
		h = Xw
		ae = Xx
		i = Xy
		j = Xz
		k = XA
		f = XB
		l = XC
		b = yV
		ah = a9S
		g = XD
		W = XE
		X = XF
		Y = XG
		Z = XH
		aa = XI
		n = XJ
		ad = XK
		o = XL
		p = XM
		ag = XN
		q = XO
		ar = XP
		af = XQ
		e = XR
		ay = a9T
		r = XS
		s = XT
		au = XU
		t = XV
		u = XW
		v = XX
		w = XY
		ai = XZ
		x = X0
		y = X1
		z = X2
		A = X3
		B = X4
		C = X5
		D = X6
		E = X7
		F = X8
		aj = X9
		G = Ya
		H = Yb
		as = Yc
		at = Yd
		I = Ye
		J = Yf
		K = Yg
		L = Yh
		N = Yi
		ak = Yj
		al = Yk
		aq = Yl
		am = Ym
		O = Yn
		P = Yo
		Q = Yp
		R = Yq
		S = Yr
		T = Ys
		U = Yt
		V = Yu
		an = Yv
		ao = Yw
		ap = Yx
		goto d
	}
	bVV = *(*int32)(unsafe.Add(a, uint32(yV)))
	dp = Xw
	dq = Xy
	dr = Xz
	ds = XA
	dl = XB
	dt = XC
	d7 = 0
	du = yV
	d8 = bVV
	d9 = Xx
	d4 = XD
	ea = XE
	eb = XF
	ec = XG
	ed = XH
	ee = XI
	dv = XJ
	ef = XK
	dw = XL
	dx = XM
	eg = XN
	dy = XO
	eh = XP
	ei = XQ
	dz = XR
	dA = XS
	dB = XT
	ej = XU
	dC = XV
	dm = XW
	dD = XX
	dE = XY
	d5 = XZ
	dF = X0
	dG = X1
	dH = X2
	dI = X3
	dJ = X4
	dK = X5
	dL = X6
	dM = X7
	dN = X8
	dO = X9
	dP = Ya
	dQ = Yb
	ek = Yc
	el = Yd
	dR = Ye
	dS = Yf
	dT = Yg
	dU = Yh
	dV = Yi
	em = Yj
	en = Yk
	d6 = Yl
	eo = Ym
	dW = Yn
	dX = Yo
	dY = Yp
	dZ = Yq
	d0 = Yr
	d1 = Ys
	d2 = Yt
	d3 = Yu
	ep = Yv
	eq = Yw
	er = Yx
	es = 32
	goto g
e1:
	bVT = *(*int32)(unsafe.Add(a, uint32(Xv)))
	dp = a8P
	dq = a8Q
	dr = a8R
	ds = a8S
	dl = a8T
	dt = a8U
	d7 = 0
	du = Xv
	d8 = bVT
	d9 = a8V
	d4 = a8W
	ea = a8X
	eb = a8Y
	ec = a8Z
	ed = a80
	ee = a81
	dv = a82
	ef = a83
	dw = a84
	dx = a85
	eg = a86
	dy = a87
	eh = a88
	ei = a89
	dz = a9a
	dA = a9b
	dB = a9c
	ej = a9d
	dC = a9e
	dm = a9f
	dD = a9g
	dE = a9h
	d5 = a9i
	dF = a9j
	dG = a9k
	dH = a9l
	dI = a9m
	dJ = a9n
	dK = a9o
	dL = a9p
	dM = a9q
	dN = a9r
	dO = a9s
	dP = a9t
	dQ = a9u
	ek = a9v
	el = a9w
	dR = a9x
	dS = a9y
	dT = a9z
	dU = a9A
	dV = a9B
	em = a9C
	en = a9D
	d6 = a9E
	eo = a9F
	dW = a9G
	dX = a9H
	dY = a9I
	dZ = a9J
	d0 = a9K
	d1 = a9L
	d2 = a9M
	d3 = a9N
	ep = a9O
	eq = a9P
	er = a9Q
	es = 201
	goto g
e2:
	bVS = *(*int32)(unsafe.Add(a, uint32(Xu)))
	dp = a7N
	dq = a7O
	dr = a7P
	ds = a7Q
	dl = a7R
	dt = a7S
	d7 = 0
	du = Xu
	d8 = bVS
	d9 = a7T
	d4 = a7U
	ea = a7V
	eb = a7W
	ec = a7X
	ed = a7Y
	ee = a7Z
	dv = a70
	ef = a71
	dw = a72
	dx = a73
	eg = a74
	dy = a75
	eh = a76
	ei = a77
	dz = a78
	dA = a79
	dB = a8a
	ej = a8b
	dC = a8c
	dm = a8d
	dD = a8e
	dE = a8f
	d5 = a8g
	dF = a8h
	dG = a8i
	dH = a8j
	dI = a8k
	dJ = a8l
	dK = a8m
	dL = a8n
	dM = a8o
	dN = a8p
	dO = a8q
	dP = a8r
	dQ = a8s
	ek = a8t
	el = a8u
	dR = a8v
	dS = a8w
	dT = a8x
	dU = a8y
	dV = a8z
	em = a8A
	en = a8B
	d6 = a8C
	eo = a8D
	dW = a8E
	dX = a8F
	dY = a8G
	dZ = a8H
	d0 = a8I
	d1 = a8J
	d2 = a8K
	d3 = a8L
	ep = a8M
	eq = a8N
	er = a8O
	es = 100
	goto g
e3:
	bVR = *(*int32)(unsafe.Add(a, uint32(Xt)))
	dp = a6L
	dq = a6M
	dr = a6N
	ds = a6O
	dl = a6P
	dt = a6Q
	d7 = 0
	du = Xt
	d8 = bVR
	d9 = a6R
	d4 = a6S
	ea = a6T
	eb = a6U
	ec = a6V
	ed = a6W
	ee = a6X
	dv = a6Y
	ef = a6Z
	dw = a60
	dx = a61
	eg = a62
	dy = a63
	eh = a64
	ei = a65
	dz = a66
	dA = a67
	dB = a68
	ej = a69
	dC = a7a
	dm = a7b
	dD = a7c
	dE = a7d
	d5 = a7e
	dF = a7f
	dG = a7g
	dH = a7h
	dI = a7i
	dJ = a7j
	dK = a7k
	dL = a7l
	dM = a7m
	dN = a7n
	dO = a7o
	dP = a7p
	dQ = a7q
	ek = a7r
	el = a7s
	dR = a7t
	dS = a7u
	dT = a7v
	dU = a7w
	dV = a7x
	em = a7y
	en = a7z
	d6 = a7A
	eo = a7B
	dW = a7C
	dX = a7D
	dY = a7E
	dZ = a7F
	d0 = a7G
	d1 = a7H
	d2 = a7I
	d3 = a7J
	ep = a7K
	eq = a7L
	er = a7M
	es = 101
	goto g
e4:
	a6L = az
	a6M = aA
	a6N = aB
	a6O = aC
	a6P = aD
	a6Q = aE
	Xt = d
	a6R = b2
	a6S = aw
	a6T = bd
	a6U = be
	a6V = bf
	a6W = bg
	a6X = bh
	a6Y = aF
	a6Z = bY
	a60 = aG
	a61 = aH
	a62 = b1
	a63 = aI
	a64 = b3
	a65 = bZ
	a66 = ax
	a67 = aJ
	a68 = aK
	a69 = b0
	a7a = aL
	a7b = aM
	a7c = aN
	a7d = aO
	a7e = b4
	a7f = aP
	a7g = aQ
	a7h = aR
	a7i = aS
	a7j = aT
	a7k = aU
	a7l = aV
	a7m = aW
	a7n = aX
	a7o = b5
	a7p = aY
	a7q = aZ
	a7r = cd
	a7s = ce
	a7t = a0
	a7u = a1
	a7v = a2
	a7w = a3
	a7x = a4
	a7y = b6
	a7z = b7
	a7A = b8
	a7B = b9
	a7C = a5
	a7D = a6
	a7E = a7
	a7F = a8
	a7G = a9
	a7H = ba
	a7I = bb
	a7J = bc
	a7K = ca
	a7L = cb
	a7M = cc
	goto e3
e5:
	bVQ = *(*int32)(unsafe.Add(a, uint32(Xs)))
	dp = a5J
	dq = a5K
	dr = a5L
	ds = a5M
	dl = a5N
	dt = a5O
	d7 = 0
	du = Xs
	d8 = bVQ
	d9 = a5P
	d4 = a5Q
	ea = a5R
	eb = a5S
	ec = a5T
	ed = a5U
	ee = a5V
	dv = a5W
	ef = a5X
	dw = a5Y
	dx = a5Z
	eg = a50
	dy = a51
	eh = a52
	ei = a53
	dz = a54
	dA = a55
	dB = a56
	ej = a57
	dC = a58
	dm = a59
	dD = a6a
	dE = a6b
	d5 = a6c
	dF = a6d
	dG = a6e
	dH = a6f
	dI = a6g
	dJ = a6h
	dK = a6i
	dL = a6j
	dM = a6k
	dN = a6l
	dO = a6m
	dP = a6n
	dQ = a6o
	ek = a6p
	el = a6q
	dR = a6r
	dS = a6s
	dT = a6t
	dU = a6u
	dV = a6v
	em = a6w
	en = a6x
	d6 = a6y
	eo = a6z
	dW = a6A
	dX = a6B
	dY = a6C
	dZ = a6D
	d0 = a6E
	d1 = a6F
	d2 = a6G
	d3 = a6H
	ep = a6I
	eq = a6J
	er = a6K
	es = 208
	goto g
e6:
	bVP = *(*int32)(unsafe.Add(a, uint32(Xr)))
	dp = a4H
	dq = a4I
	dr = a4J
	ds = a4K
	dl = a4L
	dt = a4M
	d7 = 0
	du = Xr
	d8 = bVP
	d9 = a4N
	d4 = a4O
	ea = a4P
	eb = a4Q
	ec = a4R
	ed = a4S
	ee = a4T
	dv = a4U
	ef = a4V
	dw = a4W
	dx = a4X
	eg = a4Y
	dy = a4Z
	eh = a40
	ei = a41
	dz = a42
	dA = a43
	dB = a44
	ej = a45
	dC = a46
	dm = a47
	dD = a48
	dE = a49
	d5 = a5a
	dF = a5b
	dG = a5c
	dH = a5d
	dI = a5e
	dJ = a5f
	dK = a5g
	dL = a5h
	dM = a5i
	dN = a5j
	dO = a5k
	dP = a5l
	dQ = a5m
	ek = a5n
	el = a5o
	dR = a5p
	dS = a5q
	dT = a5r
	dU = a5s
	dV = a5t
	em = a5u
	en = a5v
	d6 = a5w
	eo = a5x
	dW = a5y
	dX = a5z
	dY = a5A
	dZ = a5B
	d0 = a5C
	d1 = a5D
	d2 = a5E
	d3 = a5F
	ep = a5G
	eq = a5H
	er = a5I
	es = 209
	goto g
e7:
	bVO = *(*int32)(unsafe.Add(a, uint32(Xq)))
	dp = a3F
	dq = a3G
	dr = a3H
	ds = a3I
	dl = a3J
	dt = a3K
	d7 = 0
	du = Xq
	d8 = bVO
	d9 = a3L
	d4 = a3M
	ea = a3N
	eb = a3O
	ec = a3P
	ed = a3Q
	ee = a3R
	dv = a3S
	ef = a3T
	dw = a3U
	dx = a3V
	eg = a3W
	dy = a3X
	eh = a3Y
	ei = a3Z
	dz = a30
	dA = a31
	dB = a32
	ej = a33
	dC = a34
	dm = a35
	dD = a36
	dE = a37
	d5 = a38
	dF = a39
	dG = a4a
	dH = a4b
	dI = a4c
	dJ = a4d
	dK = a4e
	dL = a4f
	dM = a4g
	dN = a4h
	dO = a4i
	dP = a4j
	dQ = a4k
	ek = a4l
	el = a4m
	dR = a4n
	dS = a4o
	dT = a4p
	dU = a4q
	dV = a4r
	em = a4s
	en = a4t
	d6 = a4u
	eo = a4v
	dW = a4w
	dX = a4x
	dY = a4y
	dZ = a4z
	d0 = a4A
	d1 = a4B
	d2 = a4C
	d3 = a4D
	ep = a4E
	eq = a4F
	er = a4G
	es = 210
	goto g
e8:
	bVN = *(*int32)(unsafe.Add(a, uint32(Xp)))
	dp = a2D
	dq = a2E
	dr = a2F
	ds = a2G
	dl = a2H
	dt = a2I
	d7 = 0
	du = Xp
	d8 = bVN
	d9 = a2J
	d4 = a2K
	ea = a2L
	eb = a2M
	ec = a2N
	ed = a2O
	ee = a2P
	dv = a2Q
	ef = a2R
	dw = a2S
	dx = a2T
	eg = a2U
	dy = a2V
	eh = a2W
	ei = a2X
	dz = a2Y
	dA = a2Z
	dB = a20
	ej = a21
	dC = a22
	dm = a23
	dD = a24
	dE = a25
	d5 = a26
	dF = a27
	dG = a28
	dH = a29
	dI = a3a
	dJ = a3b
	dK = a3c
	dL = a3d
	dM = a3e
	dN = a3f
	dO = a3g
	dP = a3h
	dQ = a3i
	ek = a3j
	el = a3k
	dR = a3l
	dS = a3m
	dT = a3n
	dU = a3o
	dV = a3p
	em = a3q
	en = a3r
	d6 = a3s
	eo = a3t
	dW = a3u
	dX = a3v
	dY = a3w
	dZ = a3x
	d0 = a3y
	d1 = a3z
	d2 = a3A
	d3 = a3B
	ep = a3C
	eq = a3D
	er = a3E
	es = 211
	goto g
e9:
	bVM = *(*int32)(unsafe.Add(a, uint32(Xo)))
	dp = a1B
	dq = a1C
	dr = a1D
	ds = a1E
	dl = a1F
	dt = a1G
	d7 = 0
	du = Xo
	d8 = bVM
	d9 = a1H
	d4 = a1I
	ea = a1J
	eb = a1K
	ec = a1L
	ed = a1M
	ee = a1N
	dv = a1O
	ef = a1P
	dw = a1Q
	dx = a1R
	eg = a1S
	dy = a1T
	eh = a1U
	ei = a1V
	dz = a1W
	dA = a1X
	dB = a1Y
	ej = a1Z
	dC = a10
	dm = a11
	dD = a12
	dE = a13
	d5 = a14
	dF = a15
	dG = a16
	dH = a17
	dI = a18
	dJ = a19
	dK = a2a
	dL = a2b
	dM = a2c
	dN = a2d
	dO = a2e
	dP = a2f
	dQ = a2g
	ek = a2h
	el = a2i
	dR = a2j
	dS = a2k
	dT = a2l
	dU = a2m
	dV = a2n
	em = a2o
	en = a2p
	d6 = a2q
	eo = a2r
	dW = a2s
	dX = a2t
	dY = a2u
	dZ = a2v
	d0 = a2w
	d1 = a2x
	d2 = a2y
	d3 = a2z
	ep = a2A
	eq = a2B
	er = a2C
	es = 212
	goto g
fa:
	bVL = *(*int32)(unsafe.Add(a, uint32(Xn)))
	dp = a0z
	dq = a0A
	dr = a0B
	ds = a0C
	dl = a0D
	dt = a0E
	d7 = 0
	du = Xn
	d8 = bVL
	d9 = a0F
	d4 = a0G
	ea = a0H
	eb = a0I
	ec = a0J
	ed = a0K
	ee = a0L
	dv = a0M
	ef = a0N
	dw = a0O
	dx = a0P
	eg = a0Q
	dy = a0R
	eh = a0S
	ei = a0T
	dz = a0U
	dA = a0V
	dB = a0W
	ej = a0X
	dC = a0Y
	dm = a0Z
	dD = a00
	dE = a01
	d5 = a02
	dF = a03
	dG = a04
	dH = a05
	dI = a06
	dJ = a07
	dK = a08
	dL = a09
	dM = a1a
	dN = a1b
	dO = a1c
	dP = a1d
	dQ = a1e
	ek = a1f
	el = a1g
	dR = a1h
	dS = a1i
	dT = a1j
	dU = a1k
	dV = a1l
	em = a1m
	en = a1n
	d6 = a1o
	eo = a1p
	dW = a1q
	dX = a1r
	dY = a1s
	dZ = a1t
	d0 = a1u
	d1 = a1v
	d2 = a1w
	d3 = a1x
	ep = a1y
	eq = a1z
	er = a1A
	es = 225
	goto g
fb:
	bVK = *(*int32)(unsafe.Add(a, uint32(Xm)))
	dp = aZx
	dq = aZy
	dr = aZz
	ds = aZA
	dl = aZB
	dt = aZC
	d7 = 0
	du = Xm
	d8 = bVK
	d9 = aZD
	d4 = aZE
	ea = aZF
	eb = aZG
	ec = aZH
	ed = aZI
	ee = aZJ
	dv = aZK
	ef = aZL
	dw = aZM
	dx = aZN
	eg = aZO
	dy = aZP
	eh = aZQ
	ei = aZR
	dz = aZS
	dA = aZT
	dB = aZU
	ej = aZV
	dC = aZW
	dm = aZX
	dD = aZY
	dE = aZZ
	d5 = aZ0
	dF = aZ1
	dG = aZ2
	dH = aZ3
	dI = aZ4
	dJ = aZ5
	dK = aZ6
	dL = aZ7
	dM = aZ8
	dN = aZ9
	dO = a0a
	dP = a0b
	dQ = a0c
	ek = a0d
	el = a0e
	dR = a0f
	dS = a0g
	dT = a0h
	dU = a0i
	dV = a0j
	em = a0k
	en = a0l
	d6 = a0m
	eo = a0n
	dW = a0o
	dX = a0p
	dY = a0q
	dZ = a0r
	d0 = a0s
	d1 = a0t
	d2 = a0u
	d3 = a0v
	ep = a0w
	eq = a0x
	er = a0y
	es = 213
	goto g
fc:
	bVJ = *(*int32)(unsafe.Add(a, uint32(Xl)))
	dp = aYv
	dq = aYw
	dr = aYx
	ds = aYy
	dl = aYz
	dt = aYA
	d7 = 0
	du = Xl
	d8 = bVJ
	d9 = aYB
	d4 = aYC
	ea = aYD
	eb = aYE
	ec = aYF
	ed = aYG
	ee = aYH
	dv = aYI
	ef = aYJ
	dw = aYK
	dx = aYL
	eg = aYM
	dy = aYN
	eh = aYO
	ei = aYP
	dz = aYQ
	dA = aYR
	dB = aYS
	ej = aYT
	dC = aYU
	dm = aYV
	dD = aYW
	dE = aYX
	d5 = aYY
	dF = aYZ
	dG = aY0
	dH = aY1
	dI = aY2
	dJ = aY3
	dK = aY4
	dL = aY5
	dM = aY6
	dN = aY7
	dO = aY8
	dP = aY9
	dQ = aZa
	ek = aZb
	el = aZc
	dR = aZd
	dS = aZe
	dT = aZf
	dU = aZg
	dV = aZh
	em = aZi
	en = aZj
	d6 = aZk
	eo = aZl
	dW = aZm
	dX = aZn
	dY = aZo
	dZ = aZp
	d0 = aZq
	d1 = aZr
	d2 = aZs
	d3 = aZt
	ep = aZu
	eq = aZv
	er = aZw
	es = 214
	goto g
fd:
	aYv = az
	aYw = aA
	aYx = aB
	aYy = aC
	aYz = aD
	aYA = aE
	Xl = d
	aYB = b2
	aYC = aw
	aYD = bd
	aYE = be
	aYF = bf
	aYG = bg
	aYH = bh
	aYI = aF
	aYJ = bY
	aYK = aG
	aYL = aH
	aYM = b1
	aYN = aI
	aYO = b3
	aYP = bZ
	aYQ = ax
	aYR = aJ
	aYS = aK
	aYT = b0
	aYU = aL
	aYV = aM
	aYW = aN
	aYX = aO
	aYY = b4
	aYZ = aP
	aY0 = aQ
	aY1 = aR
	aY2 = aS
	aY3 = aT
	aY4 = aU
	aY5 = aV
	aY6 = aW
	aY7 = aX
	aY8 = b5
	aY9 = aY
	aZa = aZ
	aZb = cd
	aZc = ce
	aZd = a0
	aZe = a1
	aZf = a2
	aZg = a3
	aZh = a4
	aZi = b6
	aZj = b7
	aZk = b8
	aZl = b9
	aZm = a5
	aZn = a6
	aZo = a7
	aZp = a8
	aZq = a9
	aZr = ba
	aZs = bb
	aZt = bc
	aZu = ca
	aZv = cb
	aZw = cc
	goto fc
fe:
	bVI = *(*int32)(unsafe.Add(a, uint32(Xk)))
	dp = aXt
	dq = aXu
	dr = aXv
	ds = aXw
	dl = aXx
	dt = aXy
	d7 = 0
	du = Xk
	d8 = bVI
	d9 = aXz
	d4 = aXA
	ea = aXB
	eb = aXC
	ec = aXD
	ed = aXE
	ee = aXF
	dv = aXG
	ef = aXH
	dw = aXI
	dx = aXJ
	eg = aXK
	dy = aXL
	eh = aXM
	ei = aXN
	dz = aXO
	dA = aXP
	dB = aXQ
	ej = aXR
	dC = aXS
	dm = aXT
	dD = aXU
	dE = aXV
	d5 = aXW
	dF = aXX
	dG = aXY
	dH = aXZ
	dI = aX0
	dJ = aX1
	dK = aX2
	dL = aX3
	dM = aX4
	dN = aX5
	dO = aX6
	dP = aX7
	dQ = aX8
	ek = aX9
	el = aYa
	dR = aYb
	dS = aYc
	dT = aYd
	dU = aYe
	dV = aYf
	em = aYg
	en = aYh
	d6 = aYi
	eo = aYj
	dW = aYk
	dX = aYl
	dY = aYm
	dZ = aYn
	d0 = aYo
	d1 = aYp
	d2 = aYq
	d3 = aYr
	ep = aYs
	eq = aYt
	er = aYu
	es = 215
	goto g
ff:
	bVH = *(*int32)(unsafe.Add(a, uint32(Xj)))
	dp = aWr
	dq = aWs
	dr = aWt
	ds = aWu
	dl = aWv
	dt = aWw
	d7 = 0
	du = Xj
	d8 = bVH
	d9 = aWx
	d4 = aWy
	ea = aWz
	eb = aWA
	ec = aWB
	ed = aWC
	ee = aWD
	dv = aWE
	ef = aWF
	dw = aWG
	dx = aWH
	eg = aWI
	dy = aWJ
	eh = aWK
	ei = aWL
	dz = aWM
	dA = aWN
	dB = aWO
	ej = aWP
	dC = aWQ
	dm = aWR
	dD = aWS
	dE = aWT
	d5 = aWU
	dF = aWV
	dG = aWW
	dH = aWX
	dI = aWY
	dJ = aWZ
	dK = aW0
	dL = aW1
	dM = aW2
	dN = aW3
	dO = aW4
	dP = aW5
	dQ = aW6
	ek = aW7
	el = aW8
	dR = aW9
	dS = aXa
	dT = aXb
	dU = aXc
	dV = aXd
	em = aXe
	en = aXf
	d6 = aXg
	eo = aXh
	dW = aXi
	dX = aXj
	dY = aXk
	dZ = aXl
	d0 = aXm
	d1 = aXn
	d2 = aXo
	d3 = aXp
	ep = aXq
	eq = aXr
	er = aXs
	es = 216
	goto g
fg:
	bVG = *(*int32)(unsafe.Add(a, uint32(Xi)))
	dp = aVp
	dq = aVq
	dr = aVr
	ds = aVs
	dl = aVt
	dt = aVu
	d7 = 0
	du = Xi
	d8 = bVG
	d9 = aVv
	d4 = aVw
	ea = aVx
	eb = aVy
	ec = aVz
	ed = aVA
	ee = aVB
	dv = aVC
	ef = aVD
	dw = aVE
	dx = aVF
	eg = aVG
	dy = aVH
	eh = aVI
	ei = aVJ
	dz = aVK
	dA = aVL
	dB = aVM
	ej = aVN
	dC = aVO
	dm = aVP
	dD = aVQ
	dE = aVR
	d5 = aVS
	dF = aVT
	dG = aVU
	dH = aVV
	dI = aVW
	dJ = aVX
	dK = aVY
	dL = aVZ
	dM = aV0
	dN = aV1
	dO = aV2
	dP = aV3
	dQ = aV4
	ek = aV5
	el = aV6
	dR = aV7
	dS = aV8
	dT = aV9
	dU = aWa
	dV = aWb
	em = aWc
	en = aWd
	d6 = aWe
	eo = aWf
	dW = aWg
	dX = aWh
	dY = aWi
	dZ = aWj
	d0 = aWk
	d1 = aWl
	d2 = aWm
	d3 = aWn
	ep = aWo
	eq = aWp
	er = aWq
	es = 217
	goto g
fh:
	bVF = *(*int32)(unsafe.Add(a, uint32(Xh)))
	dp = aUn
	dq = aUo
	dr = aUp
	ds = aUq
	dl = aUr
	dt = aUs
	d7 = 0
	du = Xh
	d8 = bVF
	d9 = aUt
	d4 = aUu
	ea = aUv
	eb = aUw
	ec = aUx
	ed = aUy
	ee = aUz
	dv = aUA
	ef = aUB
	dw = aUC
	dx = aUD
	eg = aUE
	dy = aUF
	eh = aUG
	ei = aUH
	dz = aUI
	dA = aUJ
	dB = aUK
	ej = aUL
	dC = aUM
	dm = aUN
	dD = aUO
	dE = aUP
	d5 = aUQ
	dF = aUR
	dG = aUS
	dH = aUT
	dI = aUU
	dJ = aUV
	dK = aUW
	dL = aUX
	dM = aUY
	dN = aUZ
	dO = aU0
	dP = aU1
	dQ = aU2
	ek = aU3
	el = aU4
	dR = aU5
	dS = aU6
	dT = aU7
	dU = aU8
	dV = aU9
	em = aVa
	en = aVb
	d6 = aVc
	eo = aVd
	dW = aVe
	dX = aVf
	dY = aVg
	dZ = aVh
	d0 = aVi
	d1 = aVj
	d2 = aVk
	d3 = aVl
	ep = aVm
	eq = aVn
	er = aVo
	es = 224
	goto g
fi:
	bVE = *(*int32)(unsafe.Add(a, uint32(Xg)))
	dp = aTl
	dq = aTm
	dr = aTn
	ds = aTo
	dl = aTp
	dt = aTq
	d7 = 0
	du = Xg
	d8 = bVE
	d9 = aTr
	d4 = aTs
	ea = aTt
	eb = aTu
	ec = aTv
	ed = aTw
	ee = aTx
	dv = aTy
	ef = aTz
	dw = aTA
	dx = aTB
	eg = aTC
	dy = aTD
	eh = aTE
	ei = aTF
	dz = aTG
	dA = aTH
	dB = aTI
	ej = aTJ
	dC = aTK
	dm = aTL
	dD = aTM
	dE = aTN
	d5 = aTO
	dF = aTP
	dG = aTQ
	dH = aTR
	dI = aTS
	dJ = aTT
	dK = aTU
	dL = aTV
	dM = aTW
	dN = aTX
	dO = aTY
	dP = aTZ
	dQ = aT0
	ek = aT1
	el = aT2
	dR = aT3
	dS = aT4
	dT = aT5
	dU = aT6
	dV = aT7
	em = aT8
	en = aT9
	d6 = aUa
	eo = aUb
	dW = aUc
	dX = aUd
	dY = aUe
	dZ = aUf
	d0 = aUg
	d1 = aUh
	d2 = aUi
	d3 = aUj
	ep = aUk
	eq = aUl
	er = aUm
	es = 223
	goto g
dw:
	bVD = *(*int32)(unsafe.Add(a, uint32(IT)))
	dp = We
	dq = Wf
	dr = Wg
	ds = Wh
	dl = Wi
	dt = Wj
	d7 = 0
	du = IT
	d8 = bVD
	d9 = Wk
	d4 = Wl
	ea = Wm
	eb = Wn
	ec = Wo
	ed = Wp
	ee = Wq
	dv = Wr
	ef = Ws
	dw = Wt
	dx = Wu
	eg = Wv
	dy = Ww
	eh = Wx
	ei = Wy
	dz = Wz
	dA = WA
	dB = WB
	ej = WC
	dC = WD
	dm = WE
	dD = WF
	dE = WG
	d5 = WH
	dF = WI
	dG = WJ
	dH = WK
	dI = WL
	dJ = WM
	dK = WN
	dL = WO
	dM = WP
	dN = WQ
	dO = WR
	dP = WS
	dQ = WT
	ek = WU
	el = WV
	dR = WW
	dS = WX
	dT = WY
	dU = WZ
	dV = W0
	em = W1
	en = W2
	d6 = W3
	eo = W4
	dW = W5
	dX = W6
	dY = W7
	dZ = W8
	d0 = W9
	d1 = Xa
	d2 = Xb
	d3 = Xc
	ep = Xd
	eq = Xe
	er = Xf
	es = 218
	goto g
dx:
	We = az
	Wf = aA
	Wg = aB
	Wh = aC
	Wi = aD
	Wj = aE
	IT = d
	Wk = b2
	Wl = aw
	Wm = bd
	Wn = be
	Wo = bf
	Wp = bg
	Wq = bh
	Wr = aF
	Ws = bY
	Wt = aG
	Wu = aH
	Wv = b1
	Ww = aI
	Wx = b3
	Wy = bZ
	Wz = ax
	WA = aJ
	WB = aK
	WC = b0
	WD = aL
	WE = aM
	WF = aN
	WG = aO
	WH = b4
	WI = aP
	WJ = aQ
	WK = aR
	WL = aS
	WM = aT
	WN = aU
	WO = aV
	WP = aW
	WQ = aX
	WR = b5
	WS = aY
	WT = aZ
	WU = cd
	WV = ce
	WW = a0
	WX = a1
	WY = a2
	WZ = a3
	W0 = a4
	W1 = b6
	W2 = b7
	W3 = b8
	W4 = b9
	W5 = a5
	W6 = a6
	W7 = a7
	W8 = a8
	W9 = a9
	Xa = ba
	Xb = bb
	Xc = bc
	Xd = ca
	Xe = cb
	Xf = cc
	goto dw
n:
	bVC = *(*int32)(unsafe.Add(a, uint32(fp)))
	dp = fr
	dq = ft
	dr = fu
	ds = fv
	dl = fw
	dt = fx
	d7 = 0
	du = fp
	d8 = bVC
	d9 = fs
	d4 = fy
	ea = fz
	eb = fA
	ec = fB
	ed = fC
	ee = fD
	dv = fE
	ef = fF
	dw = fG
	dx = fH
	eg = fI
	dy = fJ
	eh = fK
	ei = fL
	dz = fM
	dA = fN
	dB = fO
	ej = fP
	dC = fQ
	dm = fR
	dD = fS
	dE = fT
	d5 = fU
	dF = fV
	dG = fW
	dH = fX
	dI = fY
	dJ = fZ
	dK = f0
	dL = f1
	dM = f2
	dN = f3
	dO = f4
	dP = f5
	dQ = f6
	ek = f7
	el = f8
	dR = f9
	dS = ga
	dT = gb
	dU = gc
	dV = gd
	em = ge
	en = gf
	d6 = gg
	eo = gh
	dW = gi
	dX = gj
	dY = gk
	dZ = gl
	d0 = gm
	d1 = gn
	d2 = gp
	d3 = gq
	ep = gr
	eq = gs
	er = gt
	es = 219
	goto g
q:
	bVB = *(*int32)(unsafe.Add(a, uint32(hp)))
	dp = ht
	dq = hv
	dr = hw
	ds = hx
	dl = hy
	dt = hz
	d7 = 0
	du = hp
	d8 = bVB
	d9 = hu
	d4 = hA
	ea = hB
	eb = hC
	ec = hD
	ed = hE
	ee = hF
	dv = hG
	ef = hH
	dw = hI
	dx = hJ
	eg = hK
	dy = hL
	eh = hM
	ei = hN
	dz = hO
	dA = hP
	dB = hQ
	ej = hR
	dC = hS
	dm = hT
	dD = hU
	dE = hV
	d5 = hW
	dF = hX
	dG = hY
	dH = hZ
	dI = h0
	dJ = h1
	dK = h2
	dL = h3
	dM = h4
	dN = h5
	dO = h6
	dP = h7
	dQ = h8
	ek = h9
	el = ia
	dR = ib
	dS = ic
	dT = id
	dU = ie
	dV = ig
	em = ih
	en = ii
	d6 = ij
	eo = ik
	dW = il
	dX = im
	dY = in
	dZ = io
	d0 = ip
	d1 = iq
	d2 = ir
	d3 = is
	ep = it
	eq = iu
	er = iv
	es = 33
	goto g
dy:
	bVz = *(*int32)(unsafe.Add(a, uint32(wg)+4))
	if uint32(Wb) <= uint32(bVz) {
		h = HR
		ae = HS
		i = HT
		j = HU
		k = HV
		f = HW
		l = HX
		b = wg
		ah = Wc
		g = HY
		W = HZ
		X = H0
		Y = H1
		Z = H2
		aa = H3
		n = H4
		ad = H5
		o = H6
		p = H7
		ag = H8
		q = H9
		ar = Ia
		af = Ib
		e = Ic
		ay = Wd
		r = Id
		s = Ie
		au = If
		t = Ig
		u = Ih
		v = Ii
		w = Ij
		ai = Ik
		x = Il
		y = Im
		z = In
		A = Io
		B = Ip
		C = Iq
		D = Ir
		E = Is
		F = It
		aj = Iu
		G = Iv
		H = Iw
		as = Ix
		at = Iy
		I = Iz
		J = IA
		K = IB
		L = IC
		N = ID
		ak = IE
		al = IF
		aq = IG
		am = IH
		O = II
		P = IJ
		Q = IK
		R = IL
		S = IM
		T = IN
		U = IO
		V = IP
		an = IQ
		ao = IR
		ap = IS
		goto d
	}
	bVA = *(*int32)(unsafe.Add(a, uint32(wg)))
	dp = HR
	dq = HT
	dr = HU
	ds = HV
	dl = HW
	dt = HX
	d7 = 0
	du = wg
	d8 = bVA
	d9 = HS
	d4 = HY
	ea = HZ
	eb = H0
	ec = H1
	ed = H2
	ee = H3
	dv = H4
	ef = H5
	dw = H6
	dx = H7
	eg = H8
	dy = H9
	eh = Ia
	ei = Ib
	dz = Ic
	dA = Id
	dB = Ie
	ej = If
	dC = Ig
	dm = Ih
	dD = Ii
	dE = Ij
	d5 = Ik
	dF = Il
	dG = Im
	dH = In
	dI = Io
	dJ = Ip
	dK = Iq
	dL = Ir
	dM = Is
	dN = It
	dO = Iu
	dP = Iv
	dQ = Iw
	ek = Ix
	el = Iy
	dR = Iz
	dS = IA
	dT = IB
	dU = IC
	dV = ID
	em = IE
	en = IF
	d6 = IG
	eo = IH
	dW = II
	dX = IJ
	dY = IK
	dZ = IL
	d0 = IM
	d1 = IN
	d2 = IO
	d3 = IP
	ep = IQ
	eq = IR
	er = IS
	es = 222
	goto g
dz:
	if uint32(V7) <= uint32(V8) {
		h = GO
		ae = GP
		i = GQ
		j = GR
		k = GS
		f = GT
		l = GU
		b = yU
		ah = V9
		g = GV
		W = GW
		X = GX
		Y = GY
		Z = GZ
		aa = G1
		n = G2
		ad = G3
		o = G4
		p = G5
		ag = G6
		q = G7
		ar = G8
		af = G9
		e = Ha
		ay = Wa
		r = Hb
		s = Hc
		au = Hd
		t = He
		u = Hf
		v = Hg
		w = Hh
		ai = Hi
		x = Hj
		y = Hk
		z = Hl
		A = Hm
		B = Hn
		C = Ho
		D = Hp
		E = Hq
		F = Hr
		aj = Hs
		G = Ht
		H = Hu
		as = Hv
		at = Hw
		I = Hx
		J = Hy
		K = Hz
		L = HA
		N = HB
		ak = HC
		al = HD
		aq = HE
		am = HF
		O = HG
		P = HH
		Q = HI
		R = HJ
		S = HK
		T = HL
		U = HM
		V = HN
		an = HO
		ao = HP
		ap = HQ
		goto d
	}
	bVy = *(*int32)(unsafe.Add(a, uint32(yU)))
	dp = GO
	dq = GQ
	dr = GR
	ds = GS
	dl = GT
	dt = GU
	d7 = 0
	du = yU
	d8 = bVy
	d9 = GP
	d4 = GV
	ea = GW
	eb = GX
	ec = GY
	ed = GZ
	ee = G1
	dv = G2
	ef = G3
	dw = G4
	dx = G5
	eg = G6
	dy = G7
	eh = G8
	ei = G9
	dz = Ha
	dA = Hb
	dB = Hc
	ej = Hd
	dC = He
	dm = Hf
	dD = Hg
	dE = Hh
	d5 = Hi
	dF = Hj
	dG = Hk
	dH = Hl
	dI = Hm
	dJ = Hn
	dK = Ho
	dL = Hp
	dM = Hq
	dN = Hr
	dO = Hs
	dP = Ht
	dQ = Hu
	ek = Hv
	el = Hw
	dR = Hx
	dS = Hy
	dT = Hz
	dU = HA
	dV = HB
	em = HC
	en = HD
	d6 = HE
	eo = HF
	dW = HG
	dX = HH
	dY = HI
	dZ = HJ
	d0 = HK
	d1 = HL
	d2 = HM
	d3 = HN
	ep = HO
	eq = HP
	er = HQ
	es = 220
	goto g
ae:
	bVj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qB)>>6)&33554430)+uint32(_consts[1]))))
	bVk = int32(*(*uint16)(unsafe.Add(a, uint32(bVj<<8+11004208+qB&127<<1))))
	bVl = int32(*(*uint8)(unsafe.Add(a, uint32(bVk*12)+uint32(_consts[3]))))
	V5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wf = r9
	aTb = bVl
mD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(wf) <= uint32(V5) {
		GO = az
		GP = b2
		GQ = aA
		GR = aB
		GS = aC
		GT = aD
		GU = aE
		V7 = wf
		yU = d
		V8 = V5
		V9 = fm
		GV = aw
		GW = bd
		GX = be
		GY = bf
		GZ = bg
		G1 = bh
		G2 = aF
		G3 = bY
		G4 = aG
		G5 = aH
		G6 = b1
		G7 = aI
		G8 = b3
		G9 = bZ
		Ha = ax
		Wa = fl
		Hb = aJ
		Hc = aK
		Hd = b0
		He = aL
		Hf = aM
		Hg = aN
		Hh = aO
		Hi = b4
		Hj = aP
		Hk = aQ
		Hl = aR
		Hm = aS
		Hn = aT
		Ho = aU
		Hp = aV
		Hq = aW
		Hr = aX
		Hs = b5
		Ht = aY
		Hu = aZ
		Hv = cd
		Hw = ce
		Hx = a0
		Hy = a1
		Hz = a2
		HA = a3
		HB = a4
		HC = b6
		HD = b7
		HE = b8
		HF = b9
		HG = a5
		HH = a6
		HI = a7
		HJ = a8
		HK = a9
		HL = ba
		HM = bb
		HN = bc
		HO = ca
		HP = cb
		HQ = cc
		goto dz
	}
	if bY == 0 {
		goto mE
	}
	aTd = wf
mF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kj = aTd - 1
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	if mJ&192 == 128 {
		aTd = kj
		goto mF
	}
	if uint32(mJ) < 192 {
		qC = kj
		qD = mJ
		goto ak
	}
	bVn = int32(*(*uint8)(unsafe.Add(a, uint32(kj+1))))
	yT = bVn & 63
	if mJ&32 == 0 {
		goto mG
	}
	if mJ&16 == 0 {
		goto mH
	}
	if mJ&8 == 0 {
		goto mI
	}
	aTf = 4
	bVr = int32(*(*uint8)(unsafe.Add(a, uint32(kj+aTf))))
	V6 = 63
	aTg = bVr & V6
	bVs = int32(*(*uint8)(unsafe.Add(a, uint32(kj+3))))
	aTh = bVs & V6
	bVt = int32(*(*uint8)(unsafe.Add(a, uint32(kj+2))))
	aTi = bVt & V6
	if mJ&aTf == 0 {
		goto mJ
	}
	bVu = int32(*(*uint8)(unsafe.Add(a, uint32(kj+5))))
	qC = kj
	qD = bVu&63 | (mJ<<30&1073741824 | yT<<24 | aTi<<18 | aTh<<12 | aTg<<6)
ak:
	bVv = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qD)>>6)&33554430)+uint32(_consts[1]))))
	aTj = 1
	bVw = int32(*(*uint16)(unsafe.Add(a, uint32(bVv<<8+11004208+qD&127<<(uint(aTj)%32)))))
	aTk = int32(*(*uint8)(unsafe.Add(a, uint32(bVw*12)+uint32(_consts[3]))))
	bVx = *(*int32)(unsafe.Add(a, uint32(aTk<<2)+uint32(_consts[4])))
	if int32(uint32(bVx)>>(uint(aTb)%32))&aTj == 0 {
		GO = az
		GP = b2
		GQ = aA
		GR = aB
		GS = aC
		GT = aD
		GU = aE
		V7 = wf
		yU = d
		V8 = V5
		V9 = fm
		GV = aw
		GW = bd
		GX = be
		GY = bf
		GZ = bg
		G1 = bh
		G2 = aF
		G3 = bY
		G4 = aG
		G5 = aH
		G6 = b1
		G7 = aI
		G8 = b3
		G9 = bZ
		Ha = ax
		Wa = fl
		Hb = aJ
		Hc = aK
		Hd = b0
		He = aL
		Hf = aM
		Hg = aN
		Hh = aO
		Hi = b4
		Hj = aP
		Hk = aQ
		Hl = aR
		Hm = aS
		Hn = aT
		Ho = aU
		Hp = aV
		Hq = aW
		Hr = aX
		Hs = b5
		Ht = aY
		Hu = aZ
		Hv = cd
		Hw = ce
		Hx = a0
		Hy = a1
		Hz = a2
		HA = a3
		HB = a4
		HC = b6
		HD = b7
		HE = b8
		HF = b9
		HG = a5
		HH = a6
		HI = a7
		HJ = a8
		HK = a9
		HL = ba
		HM = bb
		HN = bc
		HO = ca
		HP = cb
		HQ = cc
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = qC
	wf = qC
	aTb = aTk
	goto mD
o:
	eR = gA
	eX = gB
	eY = gC
	eZ = gD
	e0 = gE
	fq = gF
	gu = -2
	eD = gG
	ez = gH
	eP = gI
	e1 = gJ
	hf = gK
	e2 = gL
	hg = gM
	e3 = gN
	e4 = gO
	gx = gP
	eS = gQ
	eT = gR
	e5 = gS
	e6 = gT
	eQ = gU
	eU = gV
	hh = gW
	hi = gX
	e7 = gY
	e8 = gZ
	eV = g0
	e9 = g1
	fa = g2
	eW = g3
	fb = g4
	fc = g5
	fd = g6
	fe = g7
	ff = g8
	fg = g9
	fh = ha
	fi = hb
	fj = hc
	fk = hd
	hj = he
	goto p
dA:
	bVh = *(*int32)(unsafe.Add(a, uint32(we)+4))
	if uint32(V2) <= uint32(bVh) {
		h = FM
		ae = FN
		i = FO
		j = FP
		k = FQ
		f = FR
		l = FS
		b = we
		ah = V3
		g = FT
		W = FU
		X = FV
		Y = FW
		Z = FX
		aa = FY
		n = FZ
		ad = F0
		o = F1
		p = F2
		ag = F3
		q = F4
		ar = F5
		af = F6
		e = F7
		ay = V4
		r = F8
		s = F9
		au = Ga
		t = Gb
		u = Gc
		v = Gd
		w = Ge
		ai = Gf
		x = Gg
		y = Gh
		z = Gi
		A = Gj
		B = Gk
		C = Gl
		D = Gm
		E = Gn
		F = Go
		aj = Gp
		G = Gq
		H = Gr
		as = Gs
		at = Gt
		I = Gu
		J = Gv
		K = Gw
		L = Gx
		N = Gy
		ak = Gz
		al = GA
		aq = GB
		am = GC
		O = GD
		P = GE
		Q = GF
		R = GG
		S = GH
		T = GI
		U = GJ
		V = GK
		an = GL
		ao = GM
		ap = GN
		goto d
	}
	bVi = *(*int32)(unsafe.Add(a, uint32(we)))
	dp = FM
	dq = FO
	dr = FP
	ds = FQ
	dl = FR
	dt = FS
	d7 = 0
	du = we
	d8 = bVi
	d9 = FN
	d4 = FT
	ea = FU
	eb = FV
	ec = FW
	ed = FX
	ee = FY
	dv = FZ
	ef = F0
	dw = F1
	dx = F2
	eg = F3
	dy = F4
	eh = F5
	ei = F6
	dz = F7
	dA = F8
	dB = F9
	ej = Ga
	dC = Gb
	dm = Gc
	dD = Gd
	dE = Ge
	d5 = Gf
	dF = Gg
	dG = Gh
	dH = Gi
	dI = Gj
	dJ = Gk
	dK = Gl
	dL = Gm
	dM = Gn
	dN = Go
	dO = Gp
	dP = Gq
	dQ = Gr
	ek = Gs
	el = Gt
	dR = Gu
	dS = Gv
	dT = Gw
	dU = Gx
	dV = Gy
	em = Gz
	en = GA
	d6 = GB
	eo = GC
	dW = GD
	dX = GE
	dY = GF
	dZ = GG
	d0 = GH
	d1 = GI
	d2 = GJ
	d3 = GK
	ep = GL
	eq = GM
	er = GN
	es = 221
	goto g
dB:
	FM = az
	FN = b2
	FO = aA
	FP = aB
	FQ = aC
	FR = aD
	FS = aE
	we = d
	V2 = aKl
	V3 = fm
	FT = aw
	FU = bd
	FV = be
	FW = bf
	FX = bg
	FY = bh
	FZ = aF
	F0 = bY
	F1 = aG
	F2 = aH
	F3 = b1
	F4 = aI
	F5 = b3
	F6 = bZ
	F7 = ax
	V4 = fl
	F8 = aJ
	F9 = aK
	Ga = b0
	Gb = aL
	Gc = aM
	Gd = aN
	Ge = aO
	Gf = b4
	Gg = aP
	Gh = aQ
	Gi = aR
	Gj = aS
	Gk = aT
	Gl = aU
	Gm = aV
	Gn = aW
	Go = aX
	Gp = b5
	Gq = aY
	Gr = aZ
	Gs = cd
	Gt = ce
	Gu = a0
	Gv = a1
	Gw = a2
	Gx = a3
	Gy = a4
	Gz = b6
	GA = b7
	GB = b8
	GC = b9
	GD = a5
	GE = a6
	GF = a7
	GG = a8
	GH = a9
	GI = ba
	GJ = bb
	GK = bc
	GL = ca
	GM = cb
	GN = cc
	goto dA
dC:
	bVf = *(*int32)(unsafe.Add(a, uint32(wd)+4))
	if VZ == bVf {
		h = EK
		ae = EL
		i = EM
		j = EN
		k = EO
		f = EP
		l = EQ
		b = wd
		ah = V0
		g = ER
		W = ES
		X = ET
		Y = EU
		Z = EV
		aa = EW
		n = EX
		ad = EY
		o = EZ
		p = E0
		ag = E1
		q = E2
		ar = E3
		af = E4
		e = E5
		ay = V1
		r = E6
		s = E7
		au = E8
		t = E9
		u = Fa
		v = Fb
		w = Fc
		ai = Fd
		x = Fe
		y = Ff
		z = Fg
		A = Fh
		B = Fi
		C = Fj
		D = Fk
		E = Fl
		F = Fm
		aj = Fn
		G = Fo
		H = Fp
		as = Fq
		at = Fr
		I = Fs
		J = Ft
		K = Fu
		L = Fv
		N = Fw
		ak = Fx
		al = Fy
		aq = Fz
		am = FA
		O = FB
		P = FC
		Q = FD
		R = FE
		S = FF
		T = FG
		U = FH
		V = FI
		an = FJ
		ao = FK
		ap = FL
		goto d
	}
	bVg = *(*int32)(unsafe.Add(a, uint32(wd)))
	dp = EK
	dq = EM
	dr = EN
	ds = EO
	dl = EP
	dt = EQ
	d7 = 0
	du = wd
	d8 = bVg
	d9 = EL
	d4 = ER
	ea = ES
	eb = ET
	ec = EU
	ed = EV
	ee = EW
	dv = EX
	ef = EY
	dw = EZ
	dx = E0
	eg = E1
	dy = E2
	eh = E3
	ei = E4
	dz = E5
	dA = E6
	dB = E7
	ej = E8
	dC = E9
	dm = Fa
	dD = Fb
	dE = Fc
	d5 = Fd
	dF = Fe
	dG = Ff
	dH = Fg
	dI = Fh
	dJ = Fi
	dK = Fj
	dL = Fk
	dM = Fl
	dN = Fm
	dO = Fn
	dP = Fo
	dQ = Fp
	ek = Fq
	el = Fr
	dR = Fs
	dS = Ft
	dT = Fu
	dU = Fv
	dV = Fw
	em = Fx
	en = Fy
	d6 = Fz
	eo = FA
	dW = FB
	dX = FC
	dY = FD
	dZ = FE
	d0 = FF
	d1 = FG
	d2 = FH
	d3 = FI
	ep = FJ
	eq = FK
	er = FL
	es = 34
	goto g
cK:
	EK = az
	EL = b2
	EM = aA
	EN = aB
	EO = aC
	EP = aD
	EQ = aE
	VZ = DQ
	wd = d
	V0 = fm
	ER = aw
	ES = bd
	ET = be
	EU = bf
	EV = bg
	EW = bh
	EX = aF
	EY = bY
	EZ = aG
	E0 = aH
	E1 = b1
	E2 = aI
	E3 = b3
	E4 = bZ
	E5 = ax
	V1 = fl
	E6 = aJ
	E7 = aK
	E8 = b0
	E9 = aL
	Fa = aM
	Fb = aN
	Fc = aO
	Fd = b4
	Fe = aP
	Ff = aQ
	Fg = aR
	Fh = aS
	Fi = aT
	Fj = aU
	Fk = aV
	Fl = aW
	Fm = aX
	Fn = b5
	Fo = aY
	Fp = aZ
	Fq = cd
	Fr = ce
	Fs = a0
	Ft = a1
	Fu = a2
	Fv = a3
	Fw = a4
	Fx = b6
	Fy = b7
	Fz = b8
	FA = b9
	FB = a5
	FC = a6
	FD = a7
	FE = a8
	FF = a9
	FG = ba
	FH = bb
	FI = bc
	FJ = ca
	FK = cb
	FL = cc
	goto dC
fj:
	bVe = *(*int32)(unsafe.Add(a, uint32(VY)))
	dp = aR9
	dq = aSa
	dr = aSb
	ds = aSc
	dl = aSd
	dt = aSe
	d7 = 0
	du = VY
	d8 = bVe
	d9 = aSf
	d4 = aSg
	ea = aSh
	eb = aSi
	ec = aSj
	ed = aSk
	ee = aSl
	dv = aSm
	ef = aSn
	dw = aSo
	dx = aSp
	eg = aSq
	dy = aSr
	eh = aSs
	ei = aSt
	dz = aSu
	dA = aSv
	dB = aSw
	ej = aSx
	dC = aSy
	dm = aSz
	dD = aSA
	dE = aSB
	d5 = aSC
	dF = aSD
	dG = aSE
	dH = aSF
	dI = aSG
	dJ = aSH
	dK = aSI
	dL = aSJ
	dM = aSK
	dN = aSL
	dO = aSM
	dP = aSN
	dQ = aSO
	ek = aSP
	el = aSQ
	dR = aSR
	dS = aSS
	dT = aST
	dU = aSU
	dV = aSV
	em = aSW
	en = aSX
	d6 = aSY
	eo = aSZ
	dW = aS0
	dX = aS1
	dY = aS2
	dZ = aS3
	d0 = aS4
	d1 = aS5
	d2 = aS6
	d3 = aS7
	ep = aS8
	eq = aS9
	er = aTa
	es = 20
	goto g
fk:
	bVd = *(*int32)(unsafe.Add(a, uint32(VX)))
	dp = aQ7
	dq = aQ9
	dr = aRa
	ds = aRb
	dl = aRc
	dt = aRd
	d7 = 0
	du = VX
	d8 = bVd
	d9 = aQ8
	d4 = aRe
	ea = aRf
	eb = aRg
	ec = aRh
	ed = aRi
	ee = aRj
	dv = aRk
	ef = aRl
	dw = aRm
	dx = aRn
	eg = aRo
	dy = aRp
	eh = aRq
	ei = aRr
	dz = aRs
	dA = aRt
	dB = aRu
	ej = aRv
	dC = aRw
	dm = aRx
	dD = aRy
	dE = aRz
	d5 = aRA
	dF = aRB
	dG = aRC
	dH = aRD
	dI = aRE
	dJ = aRF
	dK = aRG
	dL = aRH
	dM = aRI
	dN = aRJ
	dO = aRK
	dP = aRL
	dQ = aRM
	ek = aRN
	el = aRO
	dR = aRP
	dS = aRQ
	dT = aRR
	dU = aRS
	dV = aRT
	em = aRU
	en = aRV
	d6 = aRW
	eo = aRX
	dW = aRY
	dX = aRZ
	dY = aR0
	dZ = aR1
	d0 = aR2
	d1 = aR3
	d2 = aR4
	d3 = aR5
	ep = aR6
	eq = aR7
	er = aR8
	es = 22
	goto g
mK:
	EI = bTQ
mL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bVa = int32(*(*uint8)(unsafe.Add(a, uint32(EI)+2)))
	bVb = int32(*(*uint8)(unsafe.Add(a, uint32(EI)+1)))
	EJ = bVa + (EI + bVb<<8)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = EJ
	bVc = int32(*(*uint8)(unsafe.Add(a, uint32(EJ))))
	if bVc == 120 {
		EI = EJ
		goto mL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = EJ + 3
	h = az
	ae = b2
	i = aA
	j = aB
	k = aC
	f = aD
	l = aE
	b = d
	ah = fm
	g = aw
	W = bd
	X = be
	Y = bf
	Z = bg
	aa = bh
	n = aF
	ad = bY
	o = aG
	p = aH
	ag = b1
	q = aI
	ar = b3
	af = bZ
	e = ax
	ay = fl
	r = aJ
	s = aK
	au = b0
	t = aL
	u = aM
	v = aN
	w = aO
	ai = b4
	x = aP
	y = aQ
	z = aR
	A = aS
	B = aT
	C = aU
	D = aV
	E = aW
	F = aX
	aj = b5
	G = aY
	H = aZ
	as = cd
	at = ce
	I = a0
	J = a1
	K = a2
	L = a3
	N = a4
	ak = b6
	al = b7
	aq = b8
	am = b9
	O = a5
	P = a6
	Q = a7
	R = a8
	S = a9
	T = ba
	U = bb
	V = bc
	an = ca
	ao = cb
	ap = cc
	goto d
dD:
	bU6 = *(*int32)(unsafe.Add(a, uint32(wc)+56))
	*(*int32)(unsafe.Add(a, uint32(wc)+4)) = bU6
	bU7 = int32(*(*uint8)(unsafe.Add(a, uint32(EH))))
	bU8 = int32(*(*uint8)(unsafe.Add(a, uint32(bU7)+uint32(_consts[5]))))
	bU9 = *(*int32)(unsafe.Add(a, uint32(wc)+32))
	dp = UV
	dq = UX
	dr = UY
	ds = UZ
	dl = U0
	dt = U1
	d7 = bU9
	du = wc
	d8 = EH + bU8
	d9 = UW
	d4 = U2
	ea = U3
	eb = U4
	ec = U5
	ed = U6
	ee = U7
	dv = U8
	ef = U9
	dw = Va
	dx = Vb
	eg = Vc
	dy = Vd
	eh = Ve
	ei = Vf
	dz = Vg
	dA = Vh
	dB = Vi
	ej = Vj
	dC = Vk
	dm = Vl
	dD = Vm
	dE = Vn
	d5 = Vo
	dF = Vp
	dG = Vq
	dH = Vr
	dI = Vs
	dJ = Vt
	dK = Vu
	dL = Vv
	dM = Vw
	dN = Vx
	dO = Vy
	dP = Vz
	dQ = VA
	ek = VB
	el = VC
	dR = VD
	dS = VE
	dT = VF
	dU = VG
	dV = VH
	em = VI
	en = VJ
	d6 = VK
	eo = VL
	dW = VM
	dX = VN
	dY = VO
	dZ = VP
	d0 = VQ
	d1 = VR
	d2 = VS
	d3 = VT
	ep = VU
	eq = VV
	er = VW
	es = 8
	goto g
dE:
	*(*int32)(unsafe.Add(a, uint32(d))) = UU + 3
	h = az
	ae = b2
	i = aA
	j = aB
	k = aC
	f = aD
	l = aE
	b = d
	ah = fm
	g = aw
	W = bd
	X = be
	Y = bf
	Z = bg
	aa = bh
	n = aF
	ad = bY
	o = aG
	p = aH
	ag = b1
	q = aI
	ar = b3
	af = bZ
	e = ax
	ay = fl
	r = aJ
	s = aK
	au = b0
	t = aL
	u = aM
	v = aN
	w = aO
	ai = b4
	x = aP
	y = aQ
	z = aR
	A = aS
	B = aT
	C = aU
	D = aV
	E = aW
	F = aX
	aj = b5
	G = aY
	H = aZ
	as = cd
	at = ce
	I = a0
	J = a1
	K = a2
	L = a3
	N = a4
	ak = b6
	al = b7
	aq = b8
	am = b9
	O = a5
	P = a6
	Q = a7
	R = a8
	S = a9
	T = ba
	U = bb
	V = bc
	an = ca
	ao = cb
	ap = cc
	goto d
mM:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 1
	bU0 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bU1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bU0 == bU1 {
		goto mN
	}
	aQ6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ6
	UV = az
	UW = b2
	UX = aA
	UY = aB
	UZ = aC
	U0 = aD
	U1 = aE
	EH = aQ6
	wc = d
	U2 = aw
	U3 = bd
	U4 = be
	U5 = bf
	U6 = bg
	U7 = bh
	U8 = aF
	U9 = bY
	Va = aG
	Vb = aH
	Vc = b1
	Vd = aI
	Ve = b3
	Vf = bZ
	Vg = ax
	Vh = aJ
	Vi = aK
	Vj = b0
	Vk = aL
	Vl = aM
	Vm = aN
	Vn = aO
	Vo = b4
	Vp = aP
	Vq = aQ
	Vr = aR
	Vs = aS
	Vt = aT
	Vu = aU
	Vv = aV
	Vw = aW
	Vx = aX
	Vy = b5
	Vz = aY
	VA = aZ
	VB = cd
	VC = ce
	VD = a0
	VE = a1
	VF = a2
	VG = a3
	VH = a4
	VI = b6
	VJ = b7
	VK = b8
	VL = b9
	VM = a5
	VN = a6
	VO = a7
	VP = a8
	VQ = a9
	VR = ba
	VS = bb
	VT = bc
	VU = ca
	VV = cb
	VW = cc
	goto dD
fl:
	bUV = int32(*(*uint8)(unsafe.Add(a, uint32(wb)+2)))
	bUW = int32(*(*uint8)(unsafe.Add(a, uint32(wb)+1)))
	aQ4 = bUV + (wb + bUW<<8)
	*(*int32)(unsafe.Add(a, uint32(yS)+4)) = aQ4
	bUX = int32(*(*uint8)(unsafe.Add(a, uint32(wb))))
	bUY = int32(*(*uint8)(unsafe.Add(a, uint32(bUX)+uint32(_consts[5]))))
	aQ5 = wb + bUY
	bUZ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ4))))
	if bUZ == 120 {
		goto mO
	}
	*(*int32)(unsafe.Add(a, uint32(yS))) = aQ5
	h = TR
	ae = TS
	i = TT
	j = TU
	k = TV
	f = TW
	l = TX
	b = yS
	ah = aQ2
	g = TY
	W = TZ
	X = T1
	Y = T2
	Z = T3
	aa = T4
	n = T5
	ad = T6
	o = T7
	p = T8
	ag = T9
	q = Ua
	ar = Ub
	af = Uc
	e = Ud
	ay = aQ3
	r = Ue
	s = Uf
	au = Ug
	t = Uh
	u = Ui
	v = Uj
	w = Uk
	ai = Ul
	x = Um
	y = Un
	z = Uo
	A = Up
	B = Uq
	C = Ur
	D = Us
	E = Ut
	F = Uu
	aj = Uv
	G = Uw
	H = Ux
	as = Uy
	at = Uz
	I = UA
	J = UB
	K = UC
	L = UD
	N = UE
	ak = UF
	al = UG
	aq = UH
	am = UI
	O = UJ
	P = UK
	Q = UL
	R = UM
	S = UN
	T = UO
	U = UP
	V = UQ
	an = UR
	ao = US
	ap = UT
	goto d
fm:
	bUT = int32(*(*uint8)(unsafe.Add(a, uint32(TQ))))
	bUU = int32(*(*uint8)(unsafe.Add(a, uint32(bUT)+uint32(_consts[5]))))
	dp = aPY
	dq = aP0
	dr = aP1
	ds = aP2
	dl = aP3
	dt = aP4
	d7 = aP5
	du = aP6
	d8 = TQ + bUU
	d9 = aPZ
	d4 = aP7
	ea = aP8
	eb = aP9
	ec = aQa
	ed = aQb
	ee = aQc
	dv = aQd
	ef = aQe
	dw = aQf
	dx = aQg
	eg = aQh
	dy = aQi
	eh = aQj
	ei = aQk
	dz = aQl
	dA = aQm
	dB = aQn
	ej = aQo
	dC = aQp
	dm = aQq
	dD = aQr
	dE = aQs
	d5 = aQt
	dF = aQu
	dG = aQv
	dH = aQw
	dI = aQx
	dJ = aQy
	dK = aQz
	dL = aQA
	dM = aQB
	dN = aQC
	dO = aQD
	dP = aQE
	dQ = aQF
	ek = aQG
	el = aQH
	dR = aQI
	dS = aQJ
	dT = aQK
	dU = aQL
	dV = aQM
	em = aQN
	en = aQO
	d6 = aQP
	eo = aQQ
	dW = aQR
	dX = aQS
	dY = aQT
	dZ = aQU
	d0 = aQV
	d1 = aQW
	d2 = aQX
	d3 = aQY
	ep = aQZ
	eq = aQ0
	er = aQ1
	es = 2
	goto g
mP:
	bUS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aPY = az
	aPZ = b2
	aP0 = aA
	aP1 = aB
	aP2 = aC
	aP3 = aD
	aP4 = aE
	aP5 = bUS
	aP6 = d
	TQ = Rw
	aP7 = aw
	aP8 = bd
	aP9 = be
	aQa = bf
	aQb = bg
	aQc = bh
	aQd = aF
	aQe = bY
	aQf = aG
	aQg = aH
	aQh = b1
	aQi = aI
	aQj = b3
	aQk = bZ
	aQl = ax
	aQm = aJ
	aQn = aK
	aQo = b0
	aQp = aL
	aQq = aM
	aQr = aN
	aQs = aO
	aQt = b4
	aQu = aP
	aQv = aQ
	aQw = aR
	aQx = aS
	aQy = aT
	aQz = aU
	aQA = aV
	aQB = aW
	aQC = aX
	aQD = b5
	aQE = aY
	aQF = aZ
	aQG = cd
	aQH = ce
	aQI = a0
	aQJ = a1
	aQK = a2
	aQL = a3
	aQM = a4
	aQN = b6
	aQO = b7
	aQP = b8
	aQQ = b9
	aQR = a5
	aQS = a6
	aQT = a7
	aQU = a8
	aQV = a9
	aQW = ba
	aQX = bb
	aQY = bc
	aQZ = ca
	aQ0 = cb
	aQ1 = cc
	goto fm
fn:
	bUR = int32(*(*uint8)(unsafe.Add(a, uint32(aO2)+uint32(_consts[5]))))
	dp = aOS
	dq = aOU
	dr = aOV
	ds = aOW
	dl = aOX
	dt = aOY
	d7 = aOZ
	du = aO1
	d8 = aO0 + bUR
	d9 = aOT
	d4 = aO3
	ea = aO4
	eb = aO5
	ec = aO6
	ed = aO7
	ee = aO8
	dv = aO9
	ef = aPa
	dw = aPb
	dx = aPc
	eg = aPd
	dy = aPe
	eh = aPf
	ei = aPg
	dz = aPh
	dA = aPi
	dB = aPj
	ej = aPk
	dC = aPl
	dm = aPm
	dD = aPn
	dE = aPo
	d5 = aPp
	dF = aPq
	dG = aPr
	dH = aPs
	dI = aPt
	dJ = aPu
	dK = aPv
	dL = aPw
	dM = aPx
	dN = aPy
	dO = aPz
	dP = aPA
	dQ = aPB
	ek = aPC
	el = aPD
	dR = aPE
	dS = aPF
	dT = aPG
	dU = aPH
	dV = aPI
	em = aPJ
	en = aPK
	d6 = aPL
	eo = aPM
	dW = aPN
	dX = aPO
	dY = aPP
	dZ = aPQ
	d0 = aPR
	d1 = aPS
	d2 = aPT
	d3 = aPU
	ep = aPV
	eq = aPW
	er = aPX
	es = 11
	goto g
mQ:
	bUQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aOS = az
	aOT = b2
	aOU = aA
	aOV = aB
	aOW = aC
	aOX = aD
	aOY = aE
	aOZ = bUQ
	aO0 = yt
	aO1 = d
	aO2 = aGp
	aO3 = aw
	aO4 = bd
	aO5 = be
	aO6 = bf
	aO7 = bg
	aO8 = bh
	aO9 = aF
	aPa = bY
	aPb = aG
	aPc = aH
	aPd = b1
	aPe = aI
	aPf = b3
	aPg = bZ
	aPh = ax
	aPi = aJ
	aPj = aK
	aPk = b0
	aPl = aL
	aPm = aM
	aPn = aN
	aPo = aO
	aPp = b4
	aPq = aP
	aPr = aQ
	aPs = aR
	aPt = aS
	aPu = aT
	aPv = aU
	aPw = aV
	aPx = aW
	aPy = aX
	aPz = b5
	aPA = aY
	aPB = aZ
	aPC = cd
	aPD = ce
	aPE = a0
	aPF = a1
	aPG = a2
	aPH = a3
	aPI = a4
	aPJ = b6
	aPK = b7
	aPL = b8
	aPM = b9
	aPN = a5
	aPO = a6
	aPP = a7
	aPQ = a8
	aPR = a9
	aPS = ba
	aPT = bb
	aPU = bc
	aPV = ca
	aPW = cb
	aPX = cc
	goto fn
fo:
	bUP = int32(*(*uint8)(unsafe.Add(a, uint32(aNU)+uint32(_consts[5]))))
	dp = aNM
	dq = aNO
	dr = aNP
	ds = aNQ
	dl = aNR
	dt = aNS
	d7 = aNT
	du = aNV
	d8 = aNW + bUP
	d9 = aNN
	d4 = aNX
	ea = aNY
	eb = aNZ
	ec = aN0
	ed = aN1
	ee = aN2
	dv = aN3
	ef = aN4
	dw = aN5
	dx = aN6
	eg = aN7
	dy = aN8
	eh = aN9
	ei = aOa
	dz = aOb
	dA = aOc
	dB = aOd
	ej = aOe
	dC = aOf
	dm = aOg
	dD = aOh
	dE = aOi
	d5 = aOj
	dF = aOk
	dG = aOl
	dH = aOm
	dI = aOn
	dJ = aOo
	dK = aOp
	dL = aOq
	dM = aOr
	dN = aOs
	dO = aOt
	dP = aOu
	dQ = aOv
	ek = aOw
	el = aOx
	dR = aOy
	dS = aOz
	dT = aOA
	dU = aOB
	dV = aOC
	em = aOD
	en = aOE
	d6 = aOF
	eo = aOG
	dW = aOH
	dX = aOI
	dY = aOJ
	dZ = aOK
	d0 = aOL
	d1 = aOM
	d2 = aON
	d3 = aOO
	ep = aOP
	eq = aOQ
	er = aOR
	es = 3
	goto g
mR:
	bUI = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	aNK = bUI << 2
	if aNK != 0 {
		goto mS
	}
mT:
	bUJ = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bUJ
	bUK = *(*int32)(unsafe.Add(a, uint32(b0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bUK
	bUL = *(*int32)(unsafe.Add(a, uint32(d)))
	ED = bUL
mU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bUM = int32(*(*uint8)(unsafe.Add(a, uint32(ED)+2)))
	bUN = int32(*(*uint8)(unsafe.Add(a, uint32(ED)+1)))
	EE = bUM + (ED + bUN<<8)
	*(*int32)(unsafe.Add(a, uint32(d))) = EE
	bUO = int32(*(*uint8)(unsafe.Add(a, uint32(EE))))
	if bUO == 120 {
		ED = EE
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = EE + 3
	h = az
	ae = b2
	i = aA
	j = aB
	k = aC
	f = aD
	l = aE
	b = d
	ah = fm
	g = aw
	W = bd
	X = be
	Y = bf
	Z = bg
	aa = bh
	n = aF
	ad = bY
	o = aG
	p = aH
	ag = b1
	q = aI
	ar = b3
	af = bZ
	e = ax
	ay = fl
	r = aJ
	s = aK
	au = b0
	t = aL
	u = aM
	v = aN
	w = aO
	ai = b4
	x = aP
	y = aQ
	z = aR
	A = aS
	B = aT
	C = aU
	D = aV
	E = aW
	F = aX
	aj = b5
	G = aY
	H = aZ
	as = cd
	at = ce
	I = a0
	J = a1
	K = a2
	L = a3
	N = a4
	ak = b6
	al = b7
	aq = b8
	am = b9
	O = a5
	P = a6
	Q = a7
	R = a8
	S = a9
	T = ba
	U = bb
	V = bc
	an = ca
	ao = cb
	ap = cc
	goto d
fp:
	*(*int32)(unsafe.Add(a, uint32(d))) = aNJ + 3
	h = az
	ae = b2
	i = aA
	j = aB
	k = aC
	f = aD
	l = aE
	b = d
	ah = fm
	g = aw
	W = bd
	X = be
	Y = bf
	Z = bg
	aa = bh
	n = aF
	ad = bY
	o = aG
	p = aH
	ag = b1
	q = aI
	ar = b3
	af = bZ
	e = ax
	ay = fl
	r = aJ
	s = aK
	au = b0
	t = aL
	u = aM
	v = aN
	w = aO
	ai = b4
	x = aP
	y = aQ
	z = aR
	A = aS
	B = aT
	C = aU
	D = aV
	E = aW
	F = aX
	aj = b5
	G = aY
	H = aZ
	as = cd
	at = ce
	I = a0
	J = a1
	K = a2
	L = a3
	N = a4
	ak = b6
	al = b7
	aq = b8
	am = b9
	O = a5
	P = a6
	Q = a7
	R = a8
	S = a9
	T = ba
	U = bb
	V = bc
	an = ca
	ao = cb
	ap = cc
	goto d
fq:
	bUH = int32(*(*uint8)(unsafe.Add(a, uint32(aMM)+uint32(_consts[5]))))
	dp = aMD
	dq = aMF
	dr = aMG
	ds = aMH
	dl = aMI
	dt = aMJ
	d7 = aMK
	du = aML
	d8 = aMN + bUH
	d9 = aME
	d4 = aMO
	ea = aMP
	eb = aMQ
	ec = aMR
	ed = aMS
	ee = aMT
	dv = aMU
	ef = aMV
	dw = aMW
	dx = aMX
	eg = aMY
	dy = aMZ
	eh = aM0
	ei = aM1
	dz = aM2
	dA = aM3
	dB = aM4
	ej = aM5
	dC = aM6
	dm = aM7
	dD = aM8
	dE = aM9
	d5 = aNa
	dF = aNb
	dG = aNc
	dH = aNd
	dI = aNe
	dJ = aNf
	dK = aNg
	dL = aNh
	dM = aNi
	dN = aNj
	dO = aNk
	dP = aNl
	dQ = aNm
	ek = aNn
	el = aNo
	dR = aNp
	dS = aNq
	dT = aNr
	dU = aNs
	dV = aNt
	em = aNu
	en = aNv
	d6 = aNw
	eo = aNx
	dW = aNy
	dX = aNz
	dY = aNA
	dZ = aNB
	d0 = aNC
	d1 = aND
	d2 = aNE
	d3 = aNF
	ep = aNG
	eq = aNH
	er = aNI
	es = 4
	goto g
fr:
	TP = *(*int32)(unsafe.Add(a, uint32(d)))
	bUD = int32(*(*uint8)(unsafe.Add(a, uint32(TP)+1)))
	bUE = int32(*(*uint8)(unsafe.Add(a, uint32(TP)+2)))
	EC = TP + bUD<<8 + bUE
	*(*int32)(unsafe.Add(a, uint32(d))) = EC
	aMC = 120
	bUF = int32(*(*uint8)(unsafe.Add(a, uint32(EC))))
	if bUF != aMC {
		aNJ = EC
		goto fp
	}
	bUG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aMD = az
	aME = b2
	aMF = aA
	aMG = aB
	aMH = aC
	aMI = aD
	aMJ = aE
	aMK = bUG
	aML = d
	aMM = aMC
	aMN = EC
	aMO = aw
	aMP = bd
	aMQ = be
	aMR = bf
	aMS = bg
	aMT = bh
	aMU = aF
	aMV = bY
	aMW = aG
	aMX = aH
	aMY = b1
	aMZ = aI
	aM0 = b3
	aM1 = bZ
	aM2 = ax
	aM3 = aJ
	aM4 = aK
	aM5 = b0
	aM6 = aL
	aM7 = aM
	aM8 = aN
	aM9 = aO
	aNa = b4
	aNb = aP
	aNc = aQ
	aNd = aR
	aNe = aS
	aNf = aT
	aNg = aU
	aNh = aV
	aNi = aW
	aNj = aX
	aNk = b5
	aNl = aY
	aNm = aZ
	aNn = cd
	aNo = ce
	aNp = a0
	aNq = a1
	aNr = a2
	aNs = a3
	aNt = a4
	aNu = b6
	aNv = b7
	aNw = b8
	aNx = b9
	aNy = a5
	aNz = a6
	aNA = a7
	aNB = a8
	aNC = a9
	aND = ba
	aNE = bb
	aNF = bc
	aNG = ca
	aNH = cb
	aNI = cc
	goto fq
mV:
	bUz = *(*int32)(unsafe.Add(a, uint32(d)))
	EA = bUz
mW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bUA = int32(*(*uint8)(unsafe.Add(a, uint32(EA)+2)))
	bUB = int32(*(*uint8)(unsafe.Add(a, uint32(EA)+1)))
	EB = bUA + (EA + bUB<<8)
	*(*int32)(unsafe.Add(a, uint32(d))) = EB
	bUC = int32(*(*uint8)(unsafe.Add(a, uint32(EB))))
	if bUC == 120 {
		EA = EB
		goto mW
	}
	aNJ = EB
	goto fp
fs:
	aMB = aMx + aMA
	*(*int32)(unsafe.Add(a, uint32(yR))) = aMB
	bUy = int32(*(*uint8)(unsafe.Add(a, uint32(yR)+49)))
	if bUy != 144 {
		h = SN
		ae = SO
		i = SP
		j = SQ
		k = SR
		f = SS
		l = ST
		b = yR
		ah = aMy
		g = SU
		W = SV
		X = SW
		Y = SX
		Z = SY
		aa = SZ
		n = S0
		ad = S1
		o = S2
		p = S3
		ag = S4
		q = S5
		ar = S6
		af = S7
		e = S8
		ay = aMz
		r = S9
		s = Ta
		au = Tb
		t = Tc
		u = Td
		v = Te
		w = Tf
		ai = Tg
		x = Th
		y = Ti
		z = Tj
		A = Tk
		B = Tl
		C = Tm
		D = Tn
		E = To
		F = Tp
		aj = Tq
		G = Tr
		H = Ts
		as = Tt
		at = Tu
		I = Tv
		J = Tw
		K = Tx
		L = Ty
		N = Tz
		ak = TA
		al = TB
		aq = TC
		am = TD
		O = TE
		P = TF
		Q = TG
		R = TH
		S = TI
		T = TJ
		U = TK
		V = TL
		an = TM
		ao = TN
		ap = TO
		goto d
	}
	dp = SN
	dq = SP
	dr = SQ
	ds = SR
	dl = SS
	dt = ST
	d7 = 131216
	du = yR
	d8 = aMB
	d9 = SO
	d4 = SU
	ea = SV
	eb = SW
	ec = SX
	ed = SY
	ee = SZ
	dv = S0
	ef = S1
	dw = S2
	dx = S3
	eg = S4
	dy = S5
	eh = S6
	ei = S7
	dz = S8
	dA = S9
	dB = Ta
	ej = Tb
	dC = Tc
	dm = Td
	dD = Te
	dE = Tf
	d5 = Tg
	dF = Th
	dG = Ti
	dH = Tj
	dI = Tk
	dJ = Tl
	dK = Tm
	dL = Tn
	dM = To
	dN = Tp
	dO = Tq
	dP = Tr
	dQ = Ts
	ek = Tt
	el = Tu
	dR = Tv
	dS = Tw
	dT = Tx
	dU = Ty
	dV = Tz
	em = TA
	en = TB
	d6 = TC
	eo = TD
	dW = TE
	dX = TF
	dY = TG
	dZ = TH
	d0 = TI
	d1 = TJ
	d2 = TK
	d3 = TL
	ep = TM
	eq = TN
	er = TO
	es = 35
	goto g
D:
	bUw = *(*int32)(unsafe.Add(a, uint32(ky)))
	bUx = *(*int32)(unsafe.Add(a, uint32(ky)+12))
	SN = ly
	SO = lz
	SP = lA
	SQ = lB
	SR = lC
	SS = lD
	ST = lE
	aMx = bUw
	yR = ky
	aMy = lF
	SU = lG
	SV = lH
	SW = lI
	SX = lJ
	SY = lK
	SZ = lL
	S0 = lM
	S1 = lN
	S2 = lO
	S3 = lP
	S4 = lQ
	S5 = lR
	S6 = lS
	S7 = lT
	S8 = lU
	aMz = lV
	S9 = lW
	Ta = lX
	Tb = lY
	Tc = lZ
	Td = l7
	Te = l8
	Tf = l9
	Tg = ma
	Th = mb
	Ti = mc
	Tj = md
	Tk = me
	Tl = mf
	Tm = mg
	Tn = mh
	To = mi
	Tp = mj
	Tq = mk
	Tr = ml
	Ts = mm
	Tt = mn
	Tu = mo
	Tv = mp
	Tw = mq
	Tx = mr
	Ty = ms
	Tz = mt
	TA = mu
	TB = mv
	TC = mw
	TD = mx
	TE = my
	TF = mz
	TG = mA
	TH = mB
	TI = mC
	TJ = mD
	TK = mE
	TL = mF
	TM = mG
	TN = mH
	TO = mI
	aMA = bUx
	goto fs
ft:
	bUv = int32(*(*uint8)(unsafe.Add(a, uint32(aLB)+uint32(_consts[5]))))
	dp = aLr
	dq = aLt
	dr = aLu
	ds = aLv
	dl = aLw
	dt = aLx
	d7 = aLz&255 | 196608
	du = aLA
	d8 = aLy + bUv
	d9 = aLs
	d4 = aLC
	ea = aLD
	eb = aLE
	ec = aLF
	ed = aLG
	ee = aLH
	dv = aLI
	ef = aLJ
	dw = aLK
	dx = aLL
	eg = aLM
	dy = aLN
	eh = aLO
	ei = aLP
	dz = aLQ
	dA = aLR
	dB = aLS
	ej = aLT
	dC = aLU
	dm = aLV
	dD = aLW
	dE = aLX
	d5 = aLY
	dF = aLZ
	dG = aL0
	dH = aL1
	dI = aL2
	dJ = aL3
	dK = aL4
	dL = aL5
	dM = aL6
	dN = aL7
	dO = aL8
	dP = aL9
	dQ = aMa
	ek = aMb
	el = aMc
	dR = aMd
	dS = aMe
	dT = aMf
	dU = aMg
	dV = aMh
	em = aMi
	en = aMj
	d6 = aMk
	eo = aMl
	dW = aMm
	dX = aMn
	dY = aMo
	dZ = aMp
	d0 = aMq
	d1 = aMr
	d2 = aMs
	d3 = aMt
	ep = aMu
	eq = aMv
	er = aMw
	es = 5
	goto g
mX:
	bUt = *(*int32)(unsafe.Add(a, uint32(d)))
	bUu = int32(*(*uint8)(unsafe.Add(a, uint32(bUt))))
	aLr = az
	aLs = b2
	aLt = aA
	aLu = aB
	aLv = aC
	aLw = aD
	aLx = aE
	aLy = SM
	aLz = bUu
	aLA = d
	aLB = aLn
	aLC = aw
	aLD = bd
	aLE = be
	aLF = bf
	aLG = bg
	aLH = bh
	aLI = aF
	aLJ = bY
	aLK = aG
	aLL = aH
	aLM = b1
	aLN = aI
	aLO = b3
	aLP = bZ
	aLQ = ax
	aLR = aJ
	aLS = aK
	aLT = b0
	aLU = aL
	aLV = aM
	aLW = aN
	aLX = aO
	aLY = b4
	aLZ = aP
	aL0 = aQ
	aL1 = aR
	aL2 = aS
	aL3 = aT
	aL4 = aU
	aL5 = aV
	aL6 = aW
	aL7 = aX
	aL8 = b5
	aL9 = aY
	aMa = aZ
	aMb = cd
	aMc = ce
	aMd = a0
	aMe = a1
	aMf = a2
	aMg = a3
	aMh = a4
	aMi = b6
	aMj = b7
	aMk = b8
	aMl = b9
	aMm = a5
	aMn = a6
	aMo = a7
	aMp = a8
	aMq = a9
	aMr = ba
	aMs = bb
	aMt = bc
	aMu = ca
	aMv = cb
	aMw = cc
	goto ft
al:
	bUs = int32(*(*uint8)(unsafe.Add(a, uint32(vd)+uint32(_consts[5]))))
	SN = u4
	SO = u5
	SP = u6
	SQ = u7
	SR = u8
	SS = u9
	ST = va
	aMx = vb
	yR = vc
	aMy = ve
	SU = vf
	SV = vg
	SW = vh
	SX = vi
	SY = vj
	SZ = vk
	S0 = vl
	S1 = vm
	S2 = vn
	S3 = vo
	S4 = vp
	S5 = vq
	S6 = vr
	S7 = vs
	S8 = vt
	aMz = vu
	S9 = vv
	Ta = vw
	Tb = vx
	Tc = vy
	Td = vz
	Te = vA
	Tf = vB
	Tg = vC
	Th = vD
	Ti = vE
	Tj = vF
	Tk = vG
	Tl = vH
	Tm = vI
	Tn = vJ
	To = vK
	Tp = vL
	Tq = vM
	Tr = vN
	Ts = vO
	Tt = vP
	Tu = vQ
	Tv = vR
	Tw = vS
	Tx = vT
	Ty = vU
	Tz = vV
	TA = vW
	TB = vX
	TC = vY
	TD = vZ
	TE = v0
	TF = v1
	TG = v2
	TH = v3
	TI = v4
	TJ = v5
	TK = v6
	TL = v7
	TM = v8
	TN = v9
	TO = wa
	aMA = bUs
	goto fs
dF:
	bUp = *(*int32)(unsafe.Add(a, uint32(d)))
	Ey = bUp
mY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bUq = int32(*(*uint8)(unsafe.Add(a, uint32(Ey)+2)))
	bUr = int32(*(*uint8)(unsafe.Add(a, uint32(Ey)+1)))
	Ez = bUq + (Ey + bUr<<8)
	*(*int32)(unsafe.Add(a, uint32(d))) = Ez
	aLq = int32(*(*uint8)(unsafe.Add(a, uint32(Ez))))
	if aLq == 120 {
		Ey = Ez
		goto mY
	}
	u4 = az
	u5 = b2
	u6 = aA
	u7 = aB
	u8 = aC
	u9 = aD
	va = aE
	vb = Ez
	vc = d
	vd = aLq
	ve = fm
	vf = aw
	vg = bd
	vh = be
	vi = bf
	vj = bg
	vk = bh
	vl = aF
	vm = bY
	vn = aG
	vo = aH
	vp = b1
	vq = aI
	vr = b3
	vs = bZ
	vt = ax
	vu = fl
	vv = aJ
	vw = aK
	vx = b0
	vy = aL
	vz = aM
	vA = aN
	vB = aO
	vC = b4
	vD = aP
	vE = aQ
	vF = aR
	vG = aS
	vH = aT
	vI = aU
	vJ = aV
	vK = aW
	vL = aX
	vM = b5
	vN = aY
	vO = aZ
	vP = cd
	vQ = ce
	vR = a0
	vS = a1
	vT = a2
	vU = a3
	vV = a4
	vW = b6
	vX = b7
	vY = b8
	vZ = b9
	v0 = a5
	v1 = a6
	v2 = a7
	v3 = a8
	v4 = a9
	v5 = ba
	v6 = bb
	v7 = bc
	v8 = ca
	v9 = cb
	wa = cc
	goto al
fu:
	bUo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bUo == 0 {
		ly = az
		lz = b2
		lA = aA
		lB = aB
		lC = aC
		lD = aD
		lE = aE
		ky = d
		lF = fm
		lG = aw
		lH = bd
		lI = be
		lJ = bf
		lK = bg
		lL = bh
		lM = aF
		lN = bY
		lO = aG
		lP = aH
		lQ = b1
		lR = aI
		lS = b3
		lT = bZ
		lU = ax
		lV = fl
		lW = aJ
		lX = aK
		lY = b0
		lZ = aL
		l7 = aM
		l8 = aN
		l9 = aO
		ma = b4
		mb = aP
		mc = aQ
		md = aR
		me = aS
		mf = aT
		mg = aU
		mh = aV
		mi = aW
		mj = aX
		mk = b5
		ml = aY
		mm = aZ
		mn = cd
		mo = ce
		mp = a0
		mq = a1
		mr = a2
		ms = a3
		mt = a4
		mu = b6
		mv = b7
		mw = b8
		mx = b9
		my = a5
		mz = a6
		mA = a7
		mB = a8
		mC = a9
		mD = ba
		mE = bb
		mF = bc
		mG = ca
		mH = cb
		mI = cc
		goto D
	}
	goto dF
mZ:
	bUm = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	aLo = bUm << 2
	if aLo != 0 {
		goto m0
	}
m1:
	bUn = *(*int32)(unsafe.Add(a, uint32(b0)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bUn
	goto fu
m2:
	bUl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bUl != 0 {
		ly = az
		lz = b2
		lA = aA
		lB = aB
		lC = aC
		lD = aD
		lE = aE
		ky = d
		lF = fm
		lG = aw
		lH = bd
		lI = be
		lJ = bf
		lK = bg
		lL = bh
		lM = aF
		lN = bY
		lO = aG
		lP = aH
		lQ = b1
		lR = aI
		lS = b3
		lT = bZ
		lU = ax
		lV = fl
		lW = aJ
		lX = aK
		lY = b0
		lZ = aL
		l7 = aM
		l8 = aN
		l9 = aO
		ma = b4
		mb = aP
		mc = aQ
		md = aR
		me = aS
		mf = aT
		mg = aU
		mh = aV
		mi = aW
		mj = aX
		mk = b5
		ml = aY
		mm = aZ
		mn = cd
		mo = ce
		mp = a0
		mq = a1
		mr = a2
		ms = a3
		mt = a4
		mu = b6
		mv = b7
		mw = b8
		mx = b9
		my = a5
		mz = a6
		mA = a7
		mB = a8
		mC = a9
		mD = ba
		mE = bb
		mF = bc
		mG = ca
		mH = cb
		mI = cc
		goto D
	}
	goto dF
fv:
	SL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bUh = int32(*(*uint8)(unsafe.Add(a, uint32(SL)+1)))
	bUi = int32(*(*uint8)(unsafe.Add(a, uint32(SL)+2)))
	SM = SL + bUh<<8 + bUi
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = SM
	aLn = 120
	bUj = int32(*(*uint8)(unsafe.Add(a, uint32(SM))))
	if bUj == aLn {
		goto mX
	}
	bUk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bUk != 0 {
		ly = az
		lz = b2
		lA = aA
		lB = aB
		lC = aC
		lD = aD
		lE = aE
		ky = d
		lF = fm
		lG = aw
		lH = bd
		lI = be
		lJ = bf
		lK = bg
		lL = bh
		lM = aF
		lN = bY
		lO = aG
		lP = aH
		lQ = b1
		lR = aI
		lS = b3
		lT = bZ
		lU = ax
		lV = fl
		lW = aJ
		lX = aK
		lY = b0
		lZ = aL
		l7 = aM
		l8 = aN
		l9 = aO
		ma = b4
		mb = aP
		mc = aQ
		md = aR
		me = aS
		mf = aT
		mg = aU
		mh = aV
		mi = aW
		mj = aX
		mk = b5
		ml = aY
		mm = aZ
		mn = cd
		mo = ce
		mp = a0
		mq = a1
		mr = a2
		ms = a3
		mt = a4
		mu = b6
		mv = b7
		mw = b8
		mx = b9
		my = a5
		mz = a6
		mA = a7
		mB = a8
		mC = a9
		mD = ba
		mE = bb
		mF = bc
		mG = ca
		mH = cb
		mI = cc
		goto D
	}
	goto dF
am:
	bUg = *(*int32)(unsafe.Add(a, uint32(r8)))
	dp = t2
	dq = t4
	dr = t5
	ds = t6
	dl = t7
	dt = t8
	d7 = 0
	du = r8
	d8 = bUg + 5
	d9 = t3
	d4 = t9
	ea = ua
	eb = ub
	ec = uc
	ed = ud
	ee = ue
	dv = uf
	ef = ug
	dw = uh
	dx = ui
	eg = uj
	dy = uk
	eh = ul
	ei = um
	dz = un
	dA = uo
	dB = up
	ej = uq
	dC = ur
	dm = us
	dD = ut
	dE = uu
	d5 = uv
	dF = uw
	dG = ux
	dH = uy
	dI = uz
	dJ = uA
	dK = uB
	dL = uC
	dM = uD
	dN = uE
	dO = uF
	dP = uG
	dQ = uH
	ek = uI
	el = uJ
	dR = uK
	dS = uL
	dT = uM
	dU = uN
	dV = uO
	em = uP
	en = uQ
	d6 = uR
	eo = uS
	dW = uT
	dX = uU
	dY = uV
	dZ = uW
	d0 = uX
	d1 = uY
	d2 = uZ
	d3 = u0
	ep = u1
	eq = u2
	er = u3
	es = 37
	goto g
dG:
	*(*int32)(unsafe.Add(a, uint32(Ex))) = RN + 3
	h = RG
	ae = RH
	i = RI
	j = RJ
	k = RK
	f = RL
	l = RM
	b = Ex
	ah = RO
	g = RP
	W = RQ
	X = RR
	Y = RS
	Z = RT
	aa = RU
	n = RV
	ad = RW
	o = RX
	p = RY
	ag = RZ
	q = R0
	ar = R1
	af = R2
	e = R3
	ay = R4
	r = R5
	s = R6
	au = R7
	t = R8
	u = R9
	v = Sa
	w = Sb
	ai = Sc
	x = Sd
	y = Se
	z = Sf
	A = Sg
	B = Sh
	C = Si
	D = Sj
	E = Sk
	F = Sl
	aj = Sm
	G = Sn
	H = So
	as = Sp
	at = Sq
	I = Sr
	J = Ss
	K = St
	L = Su
	N = Sv
	ak = Sw
	al = Sx
	aq = Sy
	am = Sz
	O = SA
	P = SB
	Q = SC
	R = SD
	S = SE
	T = SF
	U = SG
	V = SH
	an = SI
	ao = SJ
	ap = SK
	goto d
cL:
	Qi = DD
	pH = DJ
	pI = DE
	Qj = DF
	Qk = DG
	Ql = DH
	Qm = DI
	b2 = Qi
	yl = pH
	jL = pI
	bX = Qj
	fm = Qk
	cd = Ql
	ce = Qm
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch yl {
	case 0:
		goto m3
	case 1:
		goto m4
	case 2:
		goto m5
	default:
	}
	aFu = *(*int32)(unsafe.Add(a, uint32(jL)+56))
	bKu = *(*int32)(unsafe.Add(a, uint32(aw)+100))
	if uint32(bKu) < uint32(aFu) {
		goto m6
	}
m7:
	bKv = *(*int32)(unsafe.Add(a, uint32(jL)+24))
	if bKv == 0 {
		goto m8
	}
	bKw = *(*int32)(unsafe.Add(a, uint32(jL)+16))
	aFv = *(*int32)(unsafe.Add(a, uint32(aw)+152))
	bKx = *(*int32)(unsafe.Add(a, uint32(aFv)+60))
	*(*int32)(unsafe.Add(a, uint32(aFv)+60)) = bKx | 2
	d = jL - bKw
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	switch Qn - 1 {
	case 0:
		goto m9
	case 1:
		goto na
	case 2:
		goto nb
	case 3:
		goto nc
	case 4:
		goto nd
	case 5:
		goto ne
	case 6:
		goto nf
	case 7:
		goto ng
	case 8:
		goto nh
	case 9:
		goto ni
	case 10:
		goto nj
	case 11:
		goto nk
	case 12:
		goto nl
	case 13:
		goto nm
	case 14:
		goto nn
	case 15:
		goto no
	case 16:
		goto np
	case 17, 18:
		goto nq
	case 19:
		goto nr
	case 20:
		goto ns
	case 21:
		goto nt
	case 22:
		goto nu
	case 23:
		goto nv
	case 24:
		goto nw
	case 25:
		goto nx
	case 26:
		goto ny
	case 27:
		goto nz
	case 28:
		goto nA
	case 29:
		goto nB
	case 30:
		goto nC
	case 31:
		goto nD
	case 32:
		goto nE
	case 33:
		goto nF
	case 34:
		ab = d
		ac = bX
		goto a
	case 35:
		goto nG
	case 36:
		goto nH
	default:
	}
	switch Qn - 200 {
	case 0:
		goto nI
	case 1:
		goto nJ
	case 2:
		goto nK
	case 3:
		goto nL
	case 4:
		goto nM
	case 5:
		goto nN
	case 6:
		goto nO
	case 7:
		goto nP
	case 8:
		goto nQ
	case 9:
		goto nR
	case 10:
		goto nS
	case 11:
		goto nT
	case 12:
		goto nU
	case 13:
		goto nV
	case 14:
		goto nW
	case 15:
		goto nX
	case 16:
		goto nY
	case 17:
		goto nZ
	case 18:
		goto n0
	case 19:
		goto n1
	case 20:
		goto n2
	case 21:
		goto n3
	case 22:
		goto n4
	case 23:
		goto n5
	case 24:
		goto n6
	case 25:
		goto n7
	default:
	}
	switch Qn - 100 {
	case 0:
		goto n8
	case 1:
		goto n9
	default:
		eR = az
		eX = aA
		eY = aB
		eZ = aC
		e0 = aD
		fq = aE
		gu = -44
		eD = aF
		ez = aG
		eP = aH
		e1 = aI
		hf = ax
		e2 = aJ
		hg = aK
		e3 = aL
		e4 = aM
		gx = aN
		eS = aO
		eT = aP
		e5 = aQ
		e6 = aR
		eQ = aS
		eU = aT
		hh = aU
		hi = aV
		e7 = aW
		e8 = aX
		eV = aY
		e9 = aZ
		fa = a0
		eW = a1
		fb = a2
		fc = a3
		fd = a4
		fe = a5
		ff = a6
		fg = a7
		fh = a8
		fi = a9
		fj = ba
		fk = bb
		hj = bc
		goto p
	}
k:
	az = h
	DD = ew
	aA = i
	aB = j
	aC = k
	aD = f
	aE = l
	DE = b
	DF = et
	DG = ah
	aw = g
	bd = W
	be = X
	bf = Y
	bg = Z
	bh = aa
	aF = n
	bY = ad
	aG = o
	aH = p
	b1 = ag
	aI = q
	b3 = ar
	bZ = af
	ax = e
	fl = ay
	aJ = r
	aK = s
	b0 = au
	aL = t
	aM = u
	aN = v
	aO = w
	b4 = ai
	aP = x
	aQ = y
	aR = z
	aS = A
	aT = B
	aU = C
	aV = D
	aW = E
	aX = F
	b5 = aj
	aY = G
	aZ = H
	DH = as
	DI = at
	a0 = I
	a1 = J
	a2 = K
	a3 = L
	a4 = N
	b6 = ak
	b7 = al
	b8 = aq
	b9 = am
	a5 = O
	a6 = P
	a7 = Q
	a8 = R
	a9 = S
	ba = T
	bb = U
	bc = V
	ca = an
	cb = ao
	cc = ap
	DJ = 0
	goto cL
c:
	az = cf
	DD = cg
	aA = ch
	aB = ci
	aC = cj
	aD = ck
	aE = cl
	DE = cm
	DF = cn
	DG = co
	aw = cp
	bd = cq
	be = cr
	bf = cs
	bg = ct
	bh = cu
	aF = cv
	bY = cw
	aG = cx
	aH = cy
	b1 = cz
	aI = cA
	b3 = cB
	bZ = cC
	ax = cD
	fl = cE
	aJ = cF
	aK = cG
	b0 = cH
	aL = cI
	aM = cJ
	aN = cK
	aO = cL
	b4 = cM
	aP = cN
	aQ = cO
	aR = cP
	aS = cQ
	aT = cR
	aU = cS
	aV = cT
	aW = cU
	aX = cV
	b5 = cW
	aY = cX
	aZ = cY
	DH = cZ
	DI = c0
	a0 = c1
	a1 = c2
	a2 = c3
	a3 = c4
	a4 = c5
	b6 = c6
	b7 = c7
	b8 = c8
	b9 = c9
	a5 = da
	a6 = db
	a7 = dc
	a8 = dd
	a9 = de
	ba = df
	bb = dg
	bc = dh
	ca = di
	cb = dj
	cc = dk
	DJ = 3
	goto cL
e:
	cf = h
	cg = dn
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = 0
	co = do
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
aS:
	cf = h
	cg = hn
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = yk
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = od
	if uint32(eJ) <= 45 {
		goto oa
	}
	if base.B2i32(al != 131072)|base.B2i32(uint32(od) < 128) == 0 {
		goto ob
	}
	bKi = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bKj = int32(*(*uint8)(unsafe.Add(a, uint32(bKi+od))))
	DB = bKj
oc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = DB
	Qg = 1
od:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(Qg) <= uint32(kl) {
		goto oe
	}
	if kl == mW {
		ae = hn
		goto d
	}
	if hn == 0 {
		goto of
	}
	aFn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aFn
	Qh = kl
	yj = aFn
og:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(mW) <= uint32(Qh) {
		goto aT
	}
	bKn = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bKn) <= uint32(yj) {
		goto oh
	}
	aFq = int32(*(*uint8)(unsafe.Add(a, uint32(yj))))
	if base.B2i32(aFq != od)&base.B2i32(aFq != DB) != 0 {
		goto aT
	}
	aFr = 1
	aFs = yj + aFr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aFs
	Qh = Qh + aFr
	yj = aFs
	goto og
oi:
	aE6 = iG + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE6
	od = mX
	Qe = aE6
	goto fw
oj:
	aE5 = iG + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE5
	bJ5 = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	od = bJ5
	Qe = aE5
	goto fw
P:
	P0 = iB + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P0
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lu
	aDW = 0
	if base.B2i32(ad == aDW)|base.B2i32(uint32(lu) < 192) == aDW {
		goto ok
	}
	kw = lu
	P2 = P0
ol:
	if 72 <= uint32(eJ) {
		goto om
	}
	if ad == 0 {
		goto on
	}
	aEg = 0
oo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aEh = aEg + 1
	if uint32(jI) < uint32(aEh) {
		goto fx
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bJa = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bJa) <= uint32(jJ) {
		goto op
	}
	aEk = jJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEk
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	if uint32(n9) < 192 {
		tG = n9
		goto aU
	}
	if n9&32 == 0 {
		goto oq
	}
	bJe = int32(*(*uint8)(unsafe.Add(a, uint32(aEk))))
	Dw = bJe & 63
	if n9&16 == 0 {
		goto or
	}
	if n9&8 == 0 {
		goto os
	}
	bJi = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+4)))
	P4 = 63
	aEm = bJi & P4
	bJj = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+3)))
	aEn = bJj & P4
	bJk = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+2)))
	aEo = bJk & P4
	if n9&4 == 0 {
		goto ot
	}
	bJl = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+5)))
	aEp = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jJ + aEp
	tG = bJl&63 | (n9<<30&1073741824 | Dw<<24 | aEo<<18 | aEn<<12 | aEm<<(uint(aEp)%32))
aU:
	if tG != kw {
		aEg = aEh
		goto oo
	}
ou:
	cf = h
	cg = gw
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = 0
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
ja:
	bIN = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bIO = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aDV = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aDV
	Dq = bIN | bIO<<8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Dq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Dq
	jI = Dq
	k2 = Dq
	iB = aDV
	gw = ae
	goto P
i8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bIL = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bIM = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aDT = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aDT
	aDU = bIL | bIM<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aDU
	jI = et
	k2 = aDU
	iB = aDT
	gw = 1
	goto P
i9:
	aDQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aDQ
	bIJ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bIK = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aDR = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aDR
	aDS = bIJ | bIK<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aDS
	jI = et
	k2 = aDS
	iB = aDR
	gw = aDQ
	goto P
jb:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967296
	aDP = av + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aDP
	jI = et
	k2 = -1
	iB = aDP
	gw = 2
	goto P
jc:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967295
	aDN = 1
	aDO = av + aDN
	*(*int32)(unsafe.Add(a, uint32(b))) = aDO
	jI = aDN
	k2 = -1
	iB = aDO
	gw = 2
	goto P
jd:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	aDL = 1
	aDM = av + aDL
	*(*int32)(unsafe.Add(a, uint32(b))) = aDM
	jI = et
	k2 = aDL
	iB = aDM
	gw = 2
	goto P
je:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bIH = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bII = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aDJ = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aDJ
	aDK = bIH | bII<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aDK
	jI = et
	k2 = aDK
	iB = aDJ
	gw = 2
	goto P
i7:
	aDF = av + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aDF
	bIF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if 71 < uint32(eJ) {
		goto ov
	}
	aDG = -59
ow:
	PZ = (bIF + aDG) << 2
	aDH = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aDH
	aDI = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aDI
	bIG = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[8])))
	jI = aDI
	k2 = aDH
	iB = aDF
	gw = bIG
	goto P
fy:
	if rO == x9 {
		ae = iQ
		ah = iQ
		goto d
	}
	if iQ == 0 {
		goto ox
	}
	PT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = PT
	if ad != 0 {
		goto oy
	}
	yc = PT
	PX = rO
oz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(x9) <= uint32(PX) {
		goto aV
	}
	bIA = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bIA) <= uint32(yc) {
		goto oA
	}
	aDB = int32(*(*uint8)(unsafe.Add(a, uint32(yc))))
	bID = int32(*(*uint8)(unsafe.Add(a, uint32(x8+int32(uint32(aDB)>>3)))))
	if int32(uint32(bID)>>(uint(aDB&7)%32))&1 == 0 {
		goto aV
	}
	aDC = 1
	aDD = yc + aDC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aDD
	yc = aDD
	PX = PX + aDC
	goto oz
oB:
	PQ = 1
oC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(rO) < uint32(PQ) {
		goto fy
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bIb = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bIb) <= uint32(jH) {
		goto oD
	}
	aDi = jH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aDi
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(jH))))
	if uint32(n7) < 192 {
		PS = n7
		goto fz
	}
	if n7&32 == 0 {
		goto oE
	}
	bIf = int32(*(*uint8)(unsafe.Add(a, uint32(aDi))))
	Dp = bIf & 63
	if n7&16 == 0 {
		goto oF
	}
	if n7&8 == 0 {
		goto oG
	}
	bIj = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+4)))
	PR = 63
	aDk = bIj & PR
	bIk = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+3)))
	aDl = bIk & PR
	bIl = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+2)))
	aDm = bIl & PR
	if n7&4 == 0 {
		goto oH
	}
	bIm = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+5)))
	aDn = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH + aDn
	tB = bIm&63 | (n7<<30&1073741824 | Dp<<24 | aDm<<18 | aDl<<12 | aDk<<(uint(aDn)%32))
cN:
	if uint32(tB) < 256 {
		PS = tB
		goto fz
	}
	if eJ == 110 {
		goto cO
	}
oI:
	PQ = PQ + 1
	goto oC
cP:
	cf = h
	cg = ya
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = Do
	co = ya
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
fA:
	cf = h
	cg = PP
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = 0
	co = PP
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
jm:
	aC0 = av + 33
	*(*int32)(unsafe.Add(a, uint32(b))) = aC0
	aC1 = 1
	x8 = av + aC1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x8
	bHY = int32(*(*uint8)(unsafe.Add(a, uint32(av)+33)))
	aC2 = bHY - 98
	if uint32(aC2) <= 11 {
		goto oJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967297
	PO = aC0
	rO = aC1
	x9 = 1
	iQ = ae
fB:
	if ad != 0 {
		goto oB
	}
	aDa = 0
oK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aDb = aDa + 1
	if uint32(rO) < uint32(aDb) {
		goto fy
	}
	Dn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bH7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bH7) <= uint32(Dn) {
		goto oL
	}
	aDe = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Dn + aDe
	aDf = int32(*(*uint8)(unsafe.Add(a, uint32(Dn))))
	bIa = int32(*(*uint8)(unsafe.Add(a, uint32(x8+int32(uint32(aDf)>>3)))))
	if int32(uint32(bIa)>>(uint(aDf&7)%32))&aDe != 0 {
		aDa = aDb
		goto oK
	}
	PP = iQ
	goto fA
jn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av + 3
	bFI = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bFJ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	o2 = bFI + (av + bFJ<<8)
	*(*int32)(unsafe.Add(a, uint32(b))) = o2
	bFK = int32(*(*uint8)(unsafe.Add(a, uint32(o2))))
	aBo = bFK - 98
	if uint32(aBo) <= 11 {
		goto oM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967297
	k0 = ae
fC:
	aBs = et
oN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aBt = aBs + 1
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(aBt) <= uint32(Pq) {
		goto oO
	}
	aCd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Pq == aCd {
		ae = k0
		ah = k0
		goto d
	}
	if k0 == 0 {
		goto oP
	}
	aCe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aCe
	PB = Pq
	lt = aCe
	aCf = aCd
oQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aCf) <= uint32(PB) {
		goto aW
	}
	bGW = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bGW) <= uint32(lt) {
		goto oR
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(lt))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(n3) < 192) != 0 {
		eM = n3
		tv = 1
		goto aX
	}
	bGZ = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+1)))
	x7 = bGZ & 63
	if n3&32 == 0 {
		goto oS
	}
	if n3&16 == 0 {
		goto oT
	}
	if n3&8 == 0 {
		goto oU
	}
	bG3 = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+4)))
	PC = 63
	aCj = bG3 & PC
	bG4 = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+3)))
	aCk = bG4 & PC
	bG5 = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+2)))
	aCl = bG5 & PC
	if n3&4 == 0 {
		goto oV
	}
	bG6 = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+5)))
	aCm = 6
	eM = bG6&63 | (n3<<30&1073741824 | x7<<24 | aCl<<18 | aCk<<12 | aCj<<(uint(aCm)%32))
	tv = aCm
aX:
	Df = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(Df))))
	Dh = Dg & 1
	if 255 < uint32(eM) {
		goto dH
	}
	aCn = Dg & 2
	if Dg&4 == 0 {
		goto oW
	}
	if aCn == 0 {
		goto dH
	}
	bG8 = int32(*(*uint8)(unsafe.Add(a, uint32(Df+int32(uint32(eM)>>3))+1)))
	if int32(uint32(bG8)>>(uint(eM&7)%32))&1 == 0 {
		goto dH
	}
	PL = base.B2i32(Dh == 0)
fD:
	if PL == 0 {
		goto aW
	}
	bHW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aCY = bHW + tv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aCY
	bHX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	PB = PB + 1
	lt = aCY
	aCf = bHX
	goto oQ
iC:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bFu = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bFu) <= uint32(jD) {
		goto oX
	}
	aBg = jD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aBg
	aBh = 0
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if base.B2i32(ad == aBh)|base.B2i32(uint32(nY) < 192) == aBh {
		goto oY
	}
	aBn = nY
oZ:
	bFG = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bFH = int32(*(*uint8)(unsafe.Add(a, uint32(bFG+aBn))))
	if bFH&8 != 0 {
		dn = ae
		do = ah
		goto e
	}
o0:
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iD:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bFg = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bFg) <= uint32(jC) {
		goto o1
	}
	aA6 = jC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA6
	aA7 = 0
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	if base.B2i32(ad == aA7)|base.B2i32(uint32(nX) < 192) == aA7 {
		goto o2
	}
	aBd = nX
o3:
	bFs = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bFt = int32(*(*uint8)(unsafe.Add(a, uint32(bFs+aBd))))
	if bFt&8 == 0 {
		dn = ae
		do = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iE:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bE2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bE2) <= uint32(jB) {
		goto o4
	}
	aAW = jB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aAW
	aAX = 0
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	if base.B2i32(ad == aAX)|base.B2i32(uint32(nW) < 192) == aAX {
		goto o5
	}
	aA3 = nW
o6:
	bFe = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bFf = int32(*(*uint8)(unsafe.Add(a, uint32(bFe+aA3))))
	if bFf&1 != 0 {
		dn = ae
		do = ah
		goto e
	}
o7:
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iF:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bEO = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bEO) <= uint32(jA) {
		goto o8
	}
	aAM = jA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aAM
	aAN = 0
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	if base.B2i32(ad == aAN)|base.B2i32(uint32(nV) < 192) == aAN {
		goto o9
	}
	aAT = nV
pa:
	bE0 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bE1 = int32(*(*uint8)(unsafe.Add(a, uint32(bE0+aAT))))
	if bE1&1 == 0 {
		dn = ae
		do = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iG:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bEA = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bEA) <= uint32(jz) {
		goto pb
	}
	aAC = jz + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aAC
	aAD = 0
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	if base.B2i32(ad == aAD)|base.B2i32(uint32(nU) < 192) == aAD {
		goto pc
	}
	aAJ = nU
pd:
	bEM = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bEN = int32(*(*uint8)(unsafe.Add(a, uint32(bEM+aAJ))))
	if bEN&16 != 0 {
		dn = ae
		do = ah
		goto e
	}
pe:
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iH:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bEm = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bEm) <= uint32(jy) {
		goto pf
	}
	aAs = jy + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aAs
	aAt = 0
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	if base.B2i32(ad == aAt)|base.B2i32(uint32(nT) < 192) == aAt {
		goto pg
	}
	aAz = nT
ph:
	bEy = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bEz = int32(*(*uint8)(unsafe.Add(a, uint32(bEy+aAz))))
	if bEz&16 == 0 {
		dn = ae
		do = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iM:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bD4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bD4) <= uint32(jx) {
		goto pi
	}
	Ph = jx + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ph
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nS) < 192) != 0 {
		pG = Ph
		qx = nS
		goto aY
	}
	if nS&32 == 0 {
		goto pj
	}
	bD8 = int32(*(*uint8)(unsafe.Add(a, uint32(Ph))))
	CY = bD8 & 63
	if nS&16 == 0 {
		goto pk
	}
	if nS&8 == 0 {
		goto pl
	}
	bEc = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+4)))
	Pi = 63
	aAi = bEc & Pi
	bEd = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+3)))
	aAj = bEd & Pi
	bEe = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+2)))
	aAk = bEe & Pi
	if nS&4 == 0 {
		goto pm
	}
	bEf = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+5)))
	aAm = 6
	aAn = jx + aAm
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aAn
	pG = aAn
	qx = bEf&63 | (nS<<30&1073741824 | CY<<24 | aAk<<18 | aAj<<12 | aAi<<(uint(aAm)%32))
aY:
	switch qx - 10 {
	case 0:
		rN = av
		goto an
	case 1, 2:
		goto fE
	case 3:
		goto pn
	default:
	}
	if uint32(qx-8232) < 2 {
		goto fE
	}
	if qx != 133 {
		dn = ae
		do = ah
		goto e
	}
fE:
	bEg = int32(*(*uint16)(unsafe.Add(a, uint32(g)+62)))
	if bEg == 2 {
		dn = ae
		do = ah
		goto e
	}
	rN = av
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = rN + 1
	goto d
iN:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bDS = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bDS) <= uint32(jw) {
		goto po
	}
	az6 = jw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az6
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nR) < 192) != 0 {
		kt = nR
		goto aZ
	}
	if nR&32 == 0 {
		goto pp
	}
	bDW = int32(*(*uint8)(unsafe.Add(a, uint32(az6))))
	CX = bDW & 63
	if nR&16 == 0 {
		goto pq
	}
	if nR&8 == 0 {
		goto pr
	}
	bD0 = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+4)))
	Pg = 63
	az8 = bD0 & Pg
	bD1 = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+3)))
	az9 = bD1 & Pg
	bD2 = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+2)))
	aAa = bD2 & Pg
	if nR&4 == 0 {
		goto ps
	}
	bD3 = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+5)))
	aAb = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw + aAb
	kt = bD3&63 | (nR<<30&1073741824 | CX<<24 | aAa<<18 | az9<<12 | az8<<(uint(aAb)%32))
aZ:
	if base.B2i32(kt == 9)|base.B2i32(uint32(kt+-8192) < 11)|(base.B2i32(kt == 32)|base.B2i32(kt == 160))|(base.B2i32(kt == 5760)|base.B2i32(kt == 6158)|(base.B2i32(kt == 8239)|base.B2i32(kt == 8287)))|base.B2i32(kt == 12288) != 0 {
		dn = ae
		do = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iO:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bDG = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bDG) <= uint32(jv) {
		goto pt
	}
	azY = jv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = azY
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nQ) < 192) != 0 {
		ks = nQ
		goto a0
	}
	if nQ&32 == 0 {
		goto pu
	}
	bDK = int32(*(*uint8)(unsafe.Add(a, uint32(azY))))
	CW = bDK & 63
	if nQ&16 == 0 {
		goto pv
	}
	if nQ&8 == 0 {
		goto pw
	}
	bDO = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+4)))
	Pf = 63
	az0 = bDO & Pf
	bDP = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+3)))
	az1 = bDP & Pf
	bDQ = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+2)))
	az2 = bDQ & Pf
	if nQ&4 == 0 {
		goto px
	}
	bDR = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+5)))
	az3 = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jv + az3
	ks = bDR&63 | (nQ<<30&1073741824 | CW<<24 | az2<<18 | az1<<12 | az0<<(uint(az3)%32))
a0:
	if base.B2i32(base.B2i32(ks == 9)|base.B2i32(uint32(ks+-8192) < 11)|(base.B2i32(ks == 32)|base.B2i32(ks == 160))|(base.B2i32(ks == 5760)|base.B2i32(ks == 6158)|(base.B2i32(ks == 8239)|base.B2i32(ks == 12288))) == 0)&base.B2i32(ks != 8287) != 0 {
		dn = ae
		do = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iP:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bDu = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bDu) <= uint32(ju) {
		goto py
	}
	azQ = ju + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = azQ
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(ju))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nP) < 192) != 0 {
		qw = nP
		goto a1
	}
	if nP&32 == 0 {
		goto pz
	}
	bDy = int32(*(*uint8)(unsafe.Add(a, uint32(azQ))))
	CV = bDy & 63
	if nP&16 == 0 {
		goto pA
	}
	if nP&8 == 0 {
		goto pB
	}
	bDC = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+4)))
	Pe = 63
	azS = bDC & Pe
	bDD = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+3)))
	azT = bDD & Pe
	bDE = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+2)))
	azU = bDE & Pe
	if nP&4 == 0 {
		goto pC
	}
	bDF = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+5)))
	azV = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ju + azV
	qw = bDF&63 | (nP<<30&1073741824 | CV<<24 | azU<<18 | azT<<12 | azS<<(uint(azV)%32))
a1:
	if base.B2i32(uint32(qw-10) < 4)|base.B2i32(uint32(qw-8232) < 2)|base.B2i32(qw == 133) != 0 {
		dn = ae
		do = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iQ:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bDi = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bDi) <= uint32(jt) {
		goto pD
	}
	azI = jt + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = azI
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(jt))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nO) < 192) != 0 {
		qv = nO
		goto a2
	}
	if nO&32 == 0 {
		goto pE
	}
	bDm = int32(*(*uint8)(unsafe.Add(a, uint32(azI))))
	CU = bDm & 63
	if nO&16 == 0 {
		goto pF
	}
	if nO&8 == 0 {
		goto pG
	}
	bDq = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+4)))
	Pd = 63
	azK = bDq & Pd
	bDr = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+3)))
	azL = bDr & Pd
	bDs = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+2)))
	azM = bDs & Pd
	if nO&4 == 0 {
		goto pH
	}
	bDt = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+5)))
	azN = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jt + azN
	qv = bDt&63 | (nO<<30&1073741824 | CU<<24 | azM<<18 | azL<<12 | azK<<(uint(azN)%32))
a2:
	if base.B2i32(base.B2i32(uint32(qv-10) < 4)|base.B2i32(uint32(qv-8232) < 2) == 0)&base.B2i32(qv != 133) != 0 {
		dn = ae
		do = ah
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iL:
	js = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bCL = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bCL) <= uint32(js) {
		goto pI
	}
	azs = js + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = azs
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nM) < 192) != 0 {
		hs = nM
		goto a3
	}
	if nM&32 == 0 {
		goto pJ
	}
	bCP = int32(*(*uint8)(unsafe.Add(a, uint32(azs))))
	CT = bCP & 63
	if nM&16 == 0 {
		goto pK
	}
	if nM&8 == 0 {
		goto pL
	}
	bCT = int32(*(*uint8)(unsafe.Add(a, uint32(js)+4)))
	O9 = 63
	azu = bCT & O9
	bCU = int32(*(*uint8)(unsafe.Add(a, uint32(js)+3)))
	azv = bCU & O9
	bCV = int32(*(*uint8)(unsafe.Add(a, uint32(js)+2)))
	azw = bCV & O9
	if nM&4 == 0 {
		goto pM
	}
	bCW = int32(*(*uint8)(unsafe.Add(a, uint32(js)+5)))
	azx = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = js + azx
	hs = bCW&63 | (nM<<30&1073741824 | CT<<24 | azw<<18 | azv<<12 | azu<<(uint(azx)%32))
a3:
	bCX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(hs)>>6)&33554430)+uint32(_consts[1]))))
	bCY = int32(*(*uint16)(unsafe.Add(a, uint32(bCX<<8+11004208+hs&127<<1))))
	nN = bCY * 12
	bCZ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	switch bCZ {
	case 0:
		goto pN
	case 1:
		goto pO
	case 2:
		goto pP
	case 3:
		goto pQ
	case 4:
		goto pR
	case 5:
		goto pS
	case 6:
		goto pT
	case 7, 8:
		goto pU
	case 9:
		goto pV
	case 10:
		goto pW
	case 11:
		goto pX
	case 12:
		goto pY
	case 13:
		goto pZ
	default:
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	}
iR:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bB1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bB1) <= uint32(jq) {
		goto p0
	}
	O1 = jq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O1
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nK) < 192) != 0 {
		th = O1
		rJ = nK
		goto a4
	}
	if nK&32 == 0 {
		goto p1
	}
	bB5 = int32(*(*uint8)(unsafe.Add(a, uint32(O1))))
	CR = bB5 & 63
	if nK&16 == 0 {
		goto p2
	}
	if nK&8 == 0 {
		goto p3
	}
	bB9 = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+4)))
	O2 = 63
	ayX = bB9 & O2
	bCa = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+3)))
	ayY = bCa & O2
	bCb = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+2)))
	ayZ = bCb & O2
	if nK&4 == 0 {
		goto p4
	}
	bCc = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+5)))
	ay1 = 6
	ay2 = jq + ay1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay2
	th = ay2
	rJ = bCc&63 | (nK<<30&1073741824 | CR<<24 | ayZ<<18 | ayY<<12 | ayX<<(uint(ay1)%32))
a4:
	bCd = *(*int32)(unsafe.Add(a, uint32(g)+76))
	bCe = *(*int32)(unsafe.Add(a, uint32(g)+84))
	ay3 = base.I32_div_s(rJ, int32(128))
	ay4 = 1
	bCf = int32(*(*uint16)(unsafe.Add(a, uint32(ay3<<(uint(ay4)%32))+uint32(_consts[1]))))
	bCg = int32(*(*uint16)(unsafe.Add(a, uint32(bCf<<8+11004208+(rJ-ay3<<7)<<(uint(ay4)%32)))))
	bCh = int32(*(*uint8)(unsafe.Add(a, uint32(bCg*12)+uint32(_consts[3]))))
	jr = th
	ay5 = 0
	ti = bCh
p5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bCe) <= uint32(jr) {
		goto dI
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(jr))))
	if base.B2i32(af == 0)|base.B2i32(uint32(nL) < 192) != 0 {
		rK = nL
		tj = 1
		goto a5
	}
	bCi = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+1)))
	x5 = bCi & 63
	if nL&32 == 0 {
		goto p6
	}
	if nL&16 == 0 {
		goto p7
	}
	if nL&8 == 0 {
		goto p8
	}
	bCm = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+4)))
	O3 = 63
	ay7 = bCm & O3
	bCn = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+3)))
	ay8 = bCn & O3
	bCo = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+2)))
	ay9 = bCo & O3
	if nL&4 == 0 {
		goto p9
	}
	bCp = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+5)))
	aza = 6
	rK = bCp&63 | (nL<<30&1073741824 | x5<<24 | ay9<<18 | ay8<<12 | ay7<<(uint(aza)%32))
	tj = aza
a5:
	bCq = *(*int32)(unsafe.Add(a, uint32(ti<<2)+uint32(_consts[4])))
	bCr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rK)>>6)&33554430)+uint32(_consts[1]))))
	O4 = 1
	bCs = int32(*(*uint16)(unsafe.Add(a, uint32(bCr<<8+11004208+rK&127<<(uint(O4)%32)))))
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(bCs*12)+uint32(_consts[3]))))
	azb = 0
	if base.B2i32(int32(uint32(bCq)>>(uint(rL)%32))&O4 == azb)|base.B2i32((base.B2i32(ti != 13)|base.B2i32(rL != 14)|ay5)&O4 == azb) != 0 {
		goto dI
	}
	azc = 11
	if base.B2i32(ti != azc)|base.B2i32(rL != azc) == 0 {
		goto qa
	}
qb:
	O8 = 14
	bCG = base.B2i32(ti == O8)
	if ti == O8 {
		goto qc
	}
	azm = rL
qd:
	if rL != 3 {
		goto qe
	}
	azn = azm
qf:
	jr = jr + tj
	ay5 = bCG & base.B2i32(rL == 13)
	ti = azn
	goto p5
ao:
	aor = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = m6 + aor
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(m6))))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ho
	if uint32((ho-15)&255) <= uint32(aor) {
		goto qg
	}
	fo = -1
	if ey == 0 {
		eA = fo
		goto l
	}
	if ho == 22 {
		goto qh
	}
	if ad != 0 {
		goto qi
	}
	switch ho - 6 {
	case 0:
		goto qj
	case 1:
		goto qk
	case 2:
		goto ql
	case 3:
		goto qm
	case 4:
		goto qn
	case 5:
		goto qo
	case 6:
		goto qp
	case 7:
		goto qq
	default:
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	case 11:
		goto qr
	case 12:
		goto qs
	case 13:
		goto qt
	case 14:
		goto qu
	case 15:
		goto qv
	}
jh:
	bnq = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bnr = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aoq = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aoq
	MD = bnq | bnr<<8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = MD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = MD
	ey = MD
	m6 = aoq
	ev = ae
	goto ao
jg:
	aoo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aoo
	bnn = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bno = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bnn | bno<<8
	bnp = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aop = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aop
	ey = aoo
	m6 = aop
	ev = base.B2i32(bnp != 92)
	goto ao
fF:
	*(*int32)(unsafe.Add(a, uint32(b))) = MC
	ey = 0
	m6 = MC
	ev = 2
	goto ao
ji:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967296
	MC = av + 1
	goto fF
jj:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967295
	aom = 1
	aon = av + aom
	*(*int32)(unsafe.Add(a, uint32(b))) = aon
	ey = aom
	m6 = aon
	ev = 2
	goto ao
jk:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	MC = av + 1
	goto fF
jl:
	aok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aok
	bnl = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bnm = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aol = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aol
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bnl | bnm<<8
	ey = aok
	m6 = aol
	ev = 2
	goto ao
jf:
	aoi = av + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aoi
	bni = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	MB = bni << 2
	bnj = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bnj
	aoj = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aoj
	bnk = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[11])))
	ey = aoj
	m6 = aoi
	ev = bnk
	goto ao
dJ:
	bmF = int32(*(*uint8)(unsafe.Add(a, uint32(m5))))
	switch bmF - 98 {
	case 0, 1, 2, 3, 4, 5:
		goto qw
	case 6, 7:
		goto qx
	default:
	}
	bmM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	anU = Fn12166(m, bmM, Mv, b, g, e+12)
	a = m.M
	c = m.StepsLeft
	if anU != 0 {
		goto qy
	}
	bmQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bmR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bmQ + bmR
	goto d
jp:
	Mr = base.B2i32(eJ == 116)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Mr
	bmu = *(*int32)(unsafe.Add(a, uint32(g)+68))
	bmv = int32(*(*uint16)(unsafe.Add(a, uint32(g)+66)))
	bmw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bmx = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	bmy = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	bmz = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	Ms = av + 5
	*(*int32)(unsafe.Add(a, uint32(b))) = Ms
	anQ = 8
	BX = bmu + bmv*(bmw|bmx<<(uint(anQ)%32))
	Mt = bmy | bmz<<(uint(anQ)%32)
qz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Mt <= 0 {
		Mv = Mr
		m5 = Ms
		goto dJ
	}
	bmA = int32(*(*uint8)(unsafe.Add(a, uint32(BX)+1)))
	bmB = int32(*(*uint8)(unsafe.Add(a, uint32(BX))))
	Mu = bmA<<1 | bmB<<9 - 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Mu
	bmC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(Mu) < uint32(bmC) {
		goto qA
	}
qB:
	bmE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+66)))
	BX = BX + bmE
	Mt = Mt - 1
	goto qz
jo:
	anO = base.B2i32(eJ == 114)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = anO
	bms = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bmt = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	anP = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = anP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bms<<1 | bmt<<9 - 2
	Mv = anO
	m5 = anP
	goto dJ
jE:
	anN = av + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = anN
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = anN
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 9
	goto g
jF:
	anM = av + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = anM
	BV = anM
qC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bmp = int32(*(*uint8)(unsafe.Add(a, uint32(BV)+2)))
	bmq = int32(*(*uint8)(unsafe.Add(a, uint32(BV)+1)))
	BW = bmp + (BV + bmq<<8)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = BW
	bmr = int32(*(*uint8)(unsafe.Add(a, uint32(BW))))
	if bmr == 120 {
		BV = BW
		goto qC
	}
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = BW + 3
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 10
	goto g
jT:
	anL = av + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = anL
	BT = anL
qD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bmm = int32(*(*uint8)(unsafe.Add(a, uint32(BT)+2)))
	bmn = int32(*(*uint8)(unsafe.Add(a, uint32(BT)+1)))
	BU = bmm + (BT + bmn<<8)
	*(*int32)(unsafe.Add(a, uint32(b))) = BU
	bmo = int32(*(*uint8)(unsafe.Add(a, uint32(BU))))
	if bmo == 120 {
		BT = BU
		goto qD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = BU + 3
	goto d
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Mq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = BS
	UV = h
	UW = ae
	UX = i
	UY = j
	UZ = k
	U0 = f
	U1 = l
	EH = BS
	wc = b
	U2 = g
	U3 = W
	U4 = X
	U5 = Y
	U6 = Z
	U7 = aa
	U8 = n
	U9 = ad
	Va = o
	Vb = p
	Vc = ag
	Vd = q
	Ve = ar
	Vf = af
	Vg = e
	Vh = r
	Vi = s
	Vj = au
	Vk = t
	Vl = u
	Vm = v
	Vn = w
	Vo = ai
	Vp = x
	Vq = y
	Vr = z
	Vs = A
	Vt = B
	Vu = C
	Vv = D
	Vw = E
	Vx = F
	Vy = aj
	Vz = G
	VA = H
	VB = as
	VC = at
	VD = I
	VE = J
	VF = K
	VG = L
	VH = N
	VI = ak
	VJ = al
	VK = aq
	VL = am
	VM = O
	VN = P
	VO = Q
	VP = R
	VQ = S
	VR = T
	VS = U
	VT = V
	VU = an
	VV = ao
	VW = ap
	goto dD
dL:
	bmk = int32(*(*uint8)(unsafe.Add(a, uint32(xf)+4)))
	bml = int32(*(*uint8)(unsafe.Add(a, uint32(xf)+3)))
	BS = xf
	Mq = bmk | bml<<8 | 65536
	goto dK
jG:
	anJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = anJ
	BR = av + anJ
	*(*int32)(unsafe.Add(a, uint32(b))) = BR
	anK = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if anK == 138 {
		xf = BR
		goto dL
	}
	if anK != 143 {
		BS = BR
		Mq = 131072
		goto dK
	}
	xf = BR
	goto dL
jA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	BS = av
	Mq = 131072
	goto dK
jC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	xf = av
	goto dL
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = BQ
	aPY = h
	aPZ = ae
	aP0 = i
	aP1 = j
	aP2 = k
	aP3 = f
	aP4 = l
	aP5 = BQ
	aP6 = b
	TQ = av
	aP7 = g
	aP8 = W
	aP9 = X
	aQa = Y
	aQb = Z
	aQc = aa
	aQd = n
	aQe = ad
	aQf = o
	aQg = p
	aQh = ag
	aQi = q
	aQj = ar
	aQk = af
	aQl = e
	aQm = r
	aQn = s
	aQo = au
	aQp = t
	aQq = u
	aQr = v
	aQs = w
	aQt = ai
	aQu = x
	aQv = y
	aQw = z
	aQx = A
	aQy = B
	aQz = C
	aQA = D
	aQB = E
	aQC = F
	aQD = aj
	aQE = G
	aQF = H
	aQG = as
	aQH = at
	aQI = I
	aQJ = J
	aQK = K
	aQL = L
	aQM = N
	aQN = ak
	aQO = al
	aQP = aq
	aQQ = am
	aQR = O
	aQS = P
	aQT = Q
	aQU = R
	aQV = S
	aQW = T
	aQX = U
	aQY = V
	aQZ = an
	aQ0 = ao
	aQ1 = ap
	goto fm
jz:
	bmi = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bmi == 0 {
		goto qE
	}
qF:
	BQ = 0
	goto dM
jB:
	bmg = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	bmh = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	BQ = bmg | bmh<<8 | 65536
	goto dM
jy:
	BQ = eJ | 131072
	goto dM
jq:
	bl1 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bl2 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	anF = bl1 | bl2<<8
	bl3 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	xe = anF + bl3
	if anF != 0 {
		goto qG
	}
	BP = 262144
qH:
	bl6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bl6 == -1 {
		goto a6
	}
	anG = b
qI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	anH = *(*int32)(unsafe.Add(a, uint32(anG)+80))
	if anH == -1 {
		goto a6
	}
	bl7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	anI = bl7 + anH
	Mp = anI + ai
	bl8 = *(*int32)(unsafe.Add(a, uint32(anI)+28))
	if bl8 != BP {
		anG = Mp
		goto qI
	}
	bl9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bma = *(*int32)(unsafe.Add(a, uint32(Mp)+56))
	if bl9 != bma {
		goto a6
	}
	bmb = *(*int32)(unsafe.Add(a, uint32(g)+100))
	bmc = *(*int32)(unsafe.Add(a, uint32(Mp)+68))
	if bmb != bmc {
		goto a6
	}
	bmd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+126)))
	if bmd&4 != 0 {
		goto a6
	}
	eR = h
	eX = i
	eY = j
	eZ = k
	e0 = f
	fq = l
	gu = -52
	eD = n
	ez = o
	eP = p
	e1 = q
	hf = e
	e2 = r
	hg = s
	e3 = t
	e4 = u
	gx = v
	eS = w
	eT = x
	e5 = y
	e6 = z
	eQ = A
	eU = B
	hh = C
	hi = D
	e7 = E
	e8 = F
	eV = G
	e9 = H
	fa = I
	eW = J
	fb = K
	fc = L
	fd = N
	fe = O
	ff = P
	fg = Q
	fh = R
	fi = S
	fj = T
	fk = U
	hj = V
	goto p
jw:
	anE = eJ | 131072
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = anE
	bl0 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aNM = h
	aNN = ae
	aNO = i
	aNP = j
	aNQ = k
	aNR = f
	aNS = l
	aNT = anE
	aNU = bl0
	aNV = b
	aNW = av
	aNX = g
	aNY = W
	aNZ = X
	aN0 = Y
	aN1 = Z
	aN2 = aa
	aN3 = n
	aN4 = ad
	aN5 = o
	aN6 = p
	aN7 = ag
	aN8 = q
	aN9 = ar
	aOa = af
	aOb = e
	aOc = r
	aOd = s
	aOe = au
	aOf = t
	aOg = u
	aOh = v
	aOi = w
	aOj = ai
	aOk = x
	aOl = y
	aOm = z
	aOn = A
	aOo = B
	aOp = C
	aOq = D
	aOr = E
	aOs = F
	aOt = aj
	aOu = G
	aOv = H
	aOw = as
	aOx = at
	aOy = I
	aOz = J
	aOA = K
	aOB = L
	aOC = N
	aOD = ak
	aOE = al
	aOF = aq
	aOG = am
	aOH = O
	aOI = P
	aOJ = Q
	aOK = R
	aOL = S
	aOM = T
	aON = U
	aOO = V
	aOP = an
	aOQ = ao
	aOR = ap
	goto fo
jx:
	anD = eJ | 131072
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = anD
	blZ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aMD = h
	aME = ae
	aMF = i
	aMG = j
	aMH = k
	aMI = f
	aMJ = l
	aMK = anD
	aML = b
	aMM = blZ
	aMN = av
	aMO = g
	aMP = W
	aMQ = X
	aMR = Y
	aMS = Z
	aMT = aa
	aMU = n
	aMV = ad
	aMW = o
	aMX = p
	aMY = ag
	aMZ = q
	aM0 = ar
	aM1 = af
	aM2 = e
	aM3 = r
	aM4 = s
	aM5 = au
	aM6 = t
	aM7 = u
	aM8 = v
	aM9 = w
	aNa = ai
	aNb = x
	aNc = y
	aNd = z
	aNe = A
	aNf = B
	aNg = C
	aNh = D
	aNi = E
	aNj = F
	aNk = aj
	aNl = G
	aNm = H
	aNn = as
	aNo = at
	aNp = I
	aNq = J
	aNr = K
	aNs = L
	aNt = N
	aNu = ak
	aNv = al
	aNw = aq
	aNx = am
	aNy = O
	aNz = P
	aNA = Q
	aNB = R
	aNC = S
	aND = T
	aNE = U
	aNF = V
	aNG = an
	aNH = ao
	aNI = ap
	goto fq
jr:
	m.StepsLeft = c - 1
	Mo = Fn12165(m, b, g, e+12)
	a = m.M
	c = m.StepsLeft
	blW = m.ExcPending
	if blW != 0 {
		goto ad
	}
	if 0 < Mo {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	if Mo < 0 {
		goto qJ
	}
	blX = *(*int32)(unsafe.Add(a, uint32(b)))
	blY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = blX + blY
	goto d
jD:
	blr = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bls = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	Mi = blr | bls<<8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Mi
	blt = int32(*(*uint8)(unsafe.Add(a, uint32(Mi+av))))
	if blt != 120 {
		goto qK
	}
qL:
	ano = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = ano
	anp = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	if anp&254 == 118 {
		goto qM
	}
	iH = ano
	Ml = anp
qN:
	BM = Ml & 255
	switch BM - 145 {
	case 0:
		goto qO
	case 1:
		goto qP
	case 2:
		goto qQ
	case 3:
		goto qR
	case 4:
		ly = h
		lz = ae
		lA = i
		lB = j
		lC = k
		lD = f
		lE = l
		ky = b
		lF = ah
		lG = g
		lH = W
		lI = X
		lJ = Y
		lK = Z
		lL = aa
		lM = n
		lN = ad
		lO = o
		lP = p
		lQ = ag
		lR = q
		lS = ar
		lT = af
		lU = e
		lV = ay
		lW = r
		lX = s
		lY = au
		lZ = t
		l7 = u
		l8 = v
		l9 = w
		ma = ai
		mb = x
		mc = y
		md = z
		me = A
		mf = B
		mg = C
		mh = D
		mi = E
		mj = F
		mk = aj
		ml = G
		mm = H
		mn = as
		mo = at
		mp = I
		mq = J
		mr = K
		ms = L
		mt = N
		mu = ak
		mv = al
		mw = aq
		mx = am
		my = O
		mz = P
		mA = Q
		mB = R
		mC = S
		mD = T
		mE = U
		mF = V
		mG = an
		mH = ao
		mI = ap
		goto D
	case 5:
		u4 = h
		u5 = ae
		u6 = i
		u7 = j
		u8 = k
		u9 = f
		va = l
		vb = iH
		vc = b
		vd = BM
		ve = ah
		vf = g
		vg = W
		vh = X
		vi = Y
		vj = Z
		vk = aa
		vl = n
		vm = ad
		vn = o
		vo = p
		vp = ag
		vq = q
		vr = ar
		vs = af
		vt = e
		vu = ay
		vv = r
		vw = s
		vx = au
		vy = t
		vz = u
		vA = v
		vB = w
		vC = ai
		vD = x
		vE = y
		vF = z
		vG = A
		vH = B
		vI = C
		vJ = D
		vK = E
		vL = F
		vM = aj
		vN = G
		vO = H
		vP = as
		vQ = at
		vR = I
		vS = J
		vT = K
		vU = L
		vV = N
		vW = ak
		vX = al
		vY = aq
		vZ = am
		v0 = O
		v1 = P
		v2 = Q
		v3 = R
		v4 = S
		v5 = T
		v6 = U
		v7 = V
		v8 = an
		v9 = ao
		wa = ap
		goto al
	default:
	}
	if BM == 163 {
		ly = h
		lz = ae
		lA = i
		lB = j
		lC = k
		lD = f
		lE = l
		ky = b
		lF = ah
		lG = g
		lH = W
		lI = X
		lJ = Y
		lK = Z
		lL = aa
		lM = n
		lN = ad
		lO = o
		lP = p
		lQ = ag
		lR = q
		lS = ar
		lT = af
		lU = e
		lV = ay
		lW = r
		lX = s
		lY = au
		lZ = t
		l7 = u
		l8 = v
		l9 = w
		ma = ai
		mb = x
		mc = y
		md = z
		me = A
		mf = B
		mg = C
		mh = D
		mi = E
		mj = F
		mk = aj
		ml = G
		mm = H
		mn = as
		mo = at
		mp = I
		mq = J
		mr = K
		ms = L
		mt = N
		mu = ak
		mv = al
		mw = aq
		mx = am
		my = O
		mz = P
		mA = Q
		mB = R
		mC = S
		mD = T
		mE = U
		mF = V
		mG = an
		mH = ao
		mI = ap
		goto D
	}
	if BM == 127 {
		goto qS
	}
	anB = base.B2i32(Ml&255 == 129)
qT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = anB
	anC = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	aLr = h
	aLs = ae
	aLt = i
	aLu = j
	aLv = k
	aLw = f
	aLx = l
	aLy = iH
	aLz = anC
	aLA = b
	aLB = anC
	aLC = g
	aLD = W
	aLE = X
	aLF = Y
	aLG = Z
	aLH = aa
	aLI = n
	aLJ = ad
	aLK = o
	aLL = p
	aLM = ag
	aLN = q
	aLO = ar
	aLP = af
	aLQ = e
	aLR = r
	aLS = s
	aLT = au
	aLU = t
	aLV = u
	aLW = v
	aLX = w
	aLY = ai
	aLZ = x
	aL0 = y
	aL1 = z
	aL2 = A
	aL3 = B
	aL4 = C
	aL5 = D
	aL6 = E
	aL7 = F
	aL8 = aj
	aL9 = G
	aMa = H
	aMb = as
	aMc = at
	aMd = I
	aMe = J
	aMf = K
	aMg = L
	aMh = N
	aMi = ak
	aMj = al
	aMk = aq
	aMl = am
	aMm = O
	aMn = P
	aMo = Q
	aMp = R
	aMq = S
	aMr = T
	aMs = U
	aMt = V
	aMu = an
	aMv = ao
	aMw = ap
	goto ft
ju:
	blk = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bll = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	Me = blk | bll<<8
	if ad != 0 {
		goto qU
	}
	anl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	blo = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if anl-blo < Me {
		ew = ae
		goto k
	}
	anm = anl - Me
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = anm
	Mh = anm
qV:
	blp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Mh) < uint32(blp) {
		goto qW
	}
	ann = av
qX:
	*(*int32)(unsafe.Add(a, uint32(b))) = ann + 3
	goto d
jv:
	bld = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	ble = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	ane = 8
	Mb = bld | ble<<(uint(ane)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Mb
	blf = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	blg = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	BI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = BI
	BJ = blf | blg<<(uint(ane)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = BJ
	if ad != 0 {
		goto qY
	}
	blj = *(*int32)(unsafe.Add(a, uint32(g)+76))
	anh = BI - blj
	ani = 0
	if ani < anh {
		goto qZ
	}
	Md = ani
q0:
	if 65535 <= Md {
		goto q1
	}
	xd = Md
q2:
	if uint32(xd) < uint32(Mb) {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	if uint32(xd) < uint32(BJ) {
		goto q3
	}
	anj = BJ
q4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BI - anj
	t2 = h
	t3 = ae
	t4 = i
	t5 = j
	t6 = k
	t7 = f
	t8 = l
	r8 = b
	t9 = g
	ua = W
	ub = X
	uc = Y
	ud = Z
	ue = aa
	uf = n
	ug = ad
	uh = o
	ui = p
	uj = ag
	uk = q
	ul = ar
	um = af
	un = e
	uo = r
	up = s
	uq = au
	ur = t
	us = u
	ut = v
	uu = w
	uv = ai
	uw = x
	ux = y
	uy = z
	uz = A
	uA = B
	uB = C
	uC = D
	uD = E
	uE = F
	uF = aj
	uG = G
	uH = H
	uI = as
	uJ = at
	uK = I
	uL = J
	uM = K
	uN = L
	uO = N
	uP = ak
	uQ = al
	uR = aq
	uS = am
	uT = O
	uU = P
	uV = Q
	uW = R
	uX = S
	uY = T
	uZ = U
	u0 = V
	u1 = an
	u2 = ao
	u3 = ap
	goto am
js:
	BH = av
q5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bla = int32(*(*uint8)(unsafe.Add(a, uint32(BH)+2)))
	blb = int32(*(*uint8)(unsafe.Add(a, uint32(BH)+1)))
	Ma = bla + (BH + blb<<8)
	*(*int32)(unsafe.Add(a, uint32(b))) = Ma
	blc = int32(*(*uint8)(unsafe.Add(a, uint32(Ma))))
	if blc == 120 {
		BH = Ma
		goto q5
	}
	ar = av
	goto d
jt:
	if ar != 0 {
		goto q6
	}
	aml = av
q7:
	bjH = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bjI = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	sL = av - (bjH | bjI<<8)
	rd = sL
q8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bjJ = int32(*(*uint8)(unsafe.Add(a, uint32(rd)+2)))
	bjK = int32(*(*uint8)(unsafe.Add(a, uint32(rd)+1)))
	amm = bjJ + (rd + bjK<<8)
	if amm != aml {
		rd = amm
		goto q8
	}
	amn = int32(*(*uint8)(unsafe.Add(a, uint32(sL))))
	switch amn - 135 {
	case 0, 4:
		km = 0
		amq = amn
		oV = ay
		goto q9
	default:
	}
	bjL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bjM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Br = bjL + bjM
	sM = Br + ai
	bjN = *(*int32)(unsafe.Add(a, uint32(sM)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bjN
	bjO = int32(*(*uint16)(unsafe.Add(a, uint32(Br)+30)))
	if bjO<<16 == 196608 {
		goto ra
	}
	bjS = int32(*(*uint8)(unsafe.Add(a, uint32(sL))))
	km = sM
	amq = bjS
	oV = Br
q9:
	switch amq&255 - 127 {
	case 0:
		goto dN
	case 1:
		BG = oV
		goto cQ
	case 2:
		goto rb
	case 3:
		goto rc
	case 4:
		goto dO
	case 5:
		goto rd
	case 6:
		goto fG
	case 7:
		goto re
	case 8:
		goto rf
	default:
	case 10, 11, 15, 16:
		goto rg
	}
af:
	BD = *(*int32)(unsafe.Add(a, uint32(b)))
	bk6 = int32(*(*uint8)(unsafe.Add(a, uint32(BD))))
	if bk6 == 124 {
		goto rh
	}
	L9 = 0
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if BE == 121 {
		RG = h
		RH = ae
		RI = i
		RJ = j
		RK = k
		RL = f
		RM = l
		RN = BD
		Ex = b
		RO = ah
		RP = g
		RQ = W
		RR = X
		RS = Y
		RT = Z
		RU = aa
		RV = n
		RW = ad
		RX = o
		RY = p
		RZ = ag
		R0 = q
		R1 = L9
		R2 = af
		R3 = e
		R4 = oV
		R5 = r
		R6 = s
		R7 = au
		R8 = t
		R9 = u
		Sa = v
		Sb = w
		Sc = ai
		Sd = x
		Se = y
		Sf = z
		Sg = A
		Sh = B
		Si = C
		Sj = D
		Sk = E
		Sl = F
		Sm = aj
		Sn = G
		So = H
		Sp = as
		Sq = at
		Sr = I
		Ss = J
		St = K
		Su = L
		Sv = N
		Sw = ak
		Sx = al
		Sy = aq
		Sz = am
		SA = O
		SB = P
		SC = Q
		SD = R
		SE = S
		SF = T
		SG = U
		SH = V
		SI = an
		SJ = ao
		SK = ap
		goto dG
	}
	if km != 0 {
		goto ri
	}
rj:
	bk9 = base.B2i32(BE == 123)
	if BE == 123 {
		goto rk
	}
	anc = sL
rl:
	if BE == 123 {
		goto rm
	}
	and = 7
rn:
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = anc
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = L9
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = and
	goto g
iU:
	bjE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bjF = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if bjE != bjF {
		ew = ae
		goto k
	}
	bjG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+124)))
	if bjG&1 != 0 {
		ew = ae
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iy:
	bjC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bjD = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if bjC != bjD {
		ew = ae
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
eB:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sK = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(sK) <= uint32(iT) {
		goto fH
	}
	al4 = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if al4 != 0 {
		goto ro
	}
	LP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(sK-LP) < uint32(iT) {
		goto cR
	}
	bjs = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	bjt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bjs != bjt {
		goto cR
	}
	if LP == 1 {
		goto rp
	}
	bju = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+1)))
	bjv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+149)))
	if bju != bjv {
		goto cR
	}
	LQ = iT
	LR = sK
	LS = LP
fI:
	if LQ == LR-LS {
		goto fH
	}
cR:
	amg = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if amg == 0 {
		ew = ae
		goto k
	}
	bjw = *(*int32)(unsafe.Add(a, uint32(W)))
	amh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(amh+1) < uint32(bjw) {
		ew = ae
		goto k
	}
	bjx = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if bjx != 0 {
		ew = ae
		goto k
	}
	bjy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bjy != 2 {
		ew = ae
		goto k
	}
	bjz = int32(*(*uint8)(unsafe.Add(a, uint32(amh))))
	bjA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bjz != bjA {
		ew = ae
		goto k
	}
	ami = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ami
	if amg == ami {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	gA = h
	gB = i
	gC = j
	gD = k
	gE = f
	gF = l
	gG = n
	gH = o
	gI = p
	gJ = q
	gK = e
	gL = r
	gM = s
	gN = t
	gO = u
	gP = v
	gQ = w
	gR = x
	gS = y
	gT = z
	gU = A
	gV = B
	gW = C
	gX = D
	gY = E
	gZ = F
	g0 = G
	g1 = H
	g2 = I
	g3 = J
	g4 = K
	g5 = L
	g6 = N
	g7 = O
	g8 = P
	g9 = Q
	ha = R
	hb = S
	hc = T
	hd = U
	he = V
	goto o
eC:
	bjc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bjd = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if uint32(bjc) < uint32(bjd) {
		ew = ae
		goto k
	}
	al1 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if al1 != 0 {
		goto rq
	}
	al3 = av
rr:
	*(*int32)(unsafe.Add(a, uint32(b))) = al3 + 1
	goto d
iS:
	bja = int32(*(*uint8)(unsafe.Add(a, uint32(g)+124)))
	if bja&2 != 0 {
		ew = ae
		goto k
	}
	bjb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+128)))
	if bjb&16 == 0 {
		goto eB
	}
	goto eC
iV:
	sJ = *(*int32)(unsafe.Add(a, uint32(g)+76))
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	biQ = base.B2i32(sJ == p3)
	biR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+124)))
	if biQ&(biR&1) != 0 {
		ew = ae
		goto k
	}
	if sJ == p3 {
		Bq = av
		goto dP
	}
	biS = *(*int32)(unsafe.Add(a, uint32(W)))
	if biS == p3 {
		goto rs
	}
rt:
	alJ = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if alJ != 0 {
		goto ru
	}
	LN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(p3) < uint32(sJ+LN) {
		ew = ae
		goto k
	}
	al0 = p3 - LN
	bi6 = int32(*(*uint8)(unsafe.Add(a, uint32(al0))))
	bi7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bi6 != bi7 {
		ew = ae
		goto k
	}
	if LN == 1 {
		Bq = av
		goto dP
	}
	bi8 = int32(*(*uint8)(unsafe.Add(a, uint32(al0)+1)))
	bi9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+149)))
	if bi8 != bi9 {
		ew = ae
		goto k
	}
	Bq = av
dP:
	*(*int32)(unsafe.Add(a, uint32(b))) = Bq + 1
	goto d
iT:
	iY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(iY) < uint32(Bp) {
		goto rv
	}
	biM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+124)))
	if biM&2 != 0 {
		ew = ae
		goto k
	}
	alH = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if alH == 0 {
		goto a7
	}
	biN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(iY) <= uint32(biN) {
		goto rw
	}
rx:
	alI = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = alI
	if alH != alI {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
a7:
	biP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = biP + 1
	goto d
iz:
	biq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bir = *(*int32)(unsafe.Add(a, uint32(g)+76))
	bis = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if biq != bir+bis {
		ew = ae
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iA:
	bip = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bip
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	goto d
iB:
	ak7 = 0
	LE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bhN = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if LE == bhN {
		Bn = eJ
		w3 = ak7
		goto dQ
	}
	if ad != 0 {
		goto ry
	}
	ale = LE - 1
	bhW = int32(*(*uint8)(unsafe.Add(a, uint32(ale))))
	p0 = ale
	oR = bhW
ap:
	bhX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(p0) < uint32(bhX) {
		goto rz
	}
	w2 = eJ
rA:
	if uint32((w2+87)&255) <= 1 {
		goto rB
	}
	if 255 < uint32(oR) {
		Bn = w2
		w3 = ak7
		goto dQ
	}
	bh2 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bh3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh2+oR))))
	Bn = w2
	w3 = int32(uint32(bh3)>>4) & 1
dQ:
	le = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LH = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(LH) <= uint32(le) {
		goto rC
	}
	LI = le + 1
	if ad != 0 {
		goto rD
	}
	bif = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	p1 = LI
	oS = bif
aq:
	big = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(big) < uint32(p1) {
		goto rE
	}
	aln = Bn
rF:
	if uint32((aln+87)&255) <= 1 {
		goto rG
	}
	if 255 < uint32(oS) {
		rc = 0
		goto a8
	}
	bil = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bim = int32(*(*uint8)(unsafe.Add(a, uint32(bil+oS))))
	rc = int32(uint32(bim)>>4) & 1
a8:
	alq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = alq + 1
	bin = int32(*(*uint8)(unsafe.Add(a, uint32(alq))))
	if bin != 5 {
		goto rH
	}
rI:
	if rc != w3 {
		goto d
	}
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = 0
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
jH:
	ak6 = av + 2
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = ak6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak6
	LD = *(*int32)(unsafe.Add(a, uint32(b)))
	bhK = int32(*(*uint8)(unsafe.Add(a, uint32(LD))))
	bhL = int32(*(*uint8)(unsafe.Add(a, uint32(bhK)+uint32(_consts[5]))))
	bhM = int32(*(*uint8)(unsafe.Add(a, uint32(LD)+1)))
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = LD + bhL + bhM
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 12
	goto g
jO:
	bhJ = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = av + bhJ
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 13
	goto g
jP:
	ak5 = av + 2
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = ak5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak5
	LC = *(*int32)(unsafe.Add(a, uint32(b)))
	bhG = int32(*(*uint8)(unsafe.Add(a, uint32(LC))))
	bhH = int32(*(*uint8)(unsafe.Add(a, uint32(bhG)+uint32(_consts[5]))))
	bhI = int32(*(*uint8)(unsafe.Add(a, uint32(LC)+1)))
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = LC + bhH + bhI
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 36
	goto g
jI:
	bhF = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = av + bhF
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 14
	goto g
jJ:
	ak4 = av + 2
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = ak4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak4
	LB = *(*int32)(unsafe.Add(a, uint32(b)))
	bhC = int32(*(*uint8)(unsafe.Add(a, uint32(LB))))
	bhD = int32(*(*uint8)(unsafe.Add(a, uint32(bhC)+uint32(_consts[5]))))
	bhE = int32(*(*uint8)(unsafe.Add(a, uint32(LB)+1)))
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = LB + bhD + bhE
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 15
	goto g
jK:
	bhB = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = av + bhB
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 16
	goto g
jL:
	bhw = *(*int32)(unsafe.Add(a, uint32(g)+132))
	ak2 = bhw + 1
	*(*int32)(unsafe.Add(a, uint32(g)+132)) = ak2
	w0 = *(*int32)(unsafe.Add(a, uint32(b)))
	bhx = int32(*(*uint8)(unsafe.Add(a, uint32(w0))))
	ak3 = int32(*(*uint8)(unsafe.Add(a, uint32(bhx)+uint32(_consts[5]))))
	bhy = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if uint32(ak2) <= uint32(bhy) {
		goto rJ
	}
	bhA = int32(*(*uint8)(unsafe.Add(a, uint32(w0)+1)))
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = bhA + (ak3 + w0)
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 17
	goto g
jM:
	bhv = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = av + bhv
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 18
	goto g
jN:
	ak1 = av + 2
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = ak1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak1
	LA = *(*int32)(unsafe.Add(a, uint32(b)))
	bhs = int32(*(*uint8)(unsafe.Add(a, uint32(LA))))
	bht = int32(*(*uint8)(unsafe.Add(a, uint32(bhs)+uint32(_consts[5]))))
	bhu = int32(*(*uint8)(unsafe.Add(a, uint32(LA)+1)))
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = 0
	du = b
	d8 = LA + bht + bhu
	d9 = ae
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 19
	goto g
Q:
	if ad == 0 {
		goto oj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	if uint32(mX) < 192 {
		goto oi
	}
	bg6 = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+1)))
	wZ = bg6 & 63
	if mX&32 == 0 {
		goto rK
	}
	if mX&16 == 0 {
		goto rL
	}
	if mX&8 == 0 {
		goto rM
	}
	bha = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+4)))
	K8 = 63
	akn = bha & K8
	bhb = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+3)))
	ako = bhb & K8
	bhc = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+2)))
	akp = bhc & K8
	if mX&4 == 0 {
		goto rN
	}
	akq = 6
	bhd = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+5)))
	sI = akq
	q9 = bhd&63 | (mX<<30&1073741824 | wZ<<24 | akp<<18 | ako<<12 | akn<<(uint(akq)%32))
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sI
	*(*int32)(unsafe.Add(a, uint32(b))) = sI + iG
	if uint32(eJ) < 46 {
		goto fJ
	}
	bhe = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q9)>>6)&33554430)+uint32(_consts[1]))))
	bhf = int32(*(*uint16)(unsafe.Add(a, uint32(bhe<<8+11004208+q9&127<<1))))
	akr = *(*int32)(unsafe.Add(a, uint32(bhf*12)+uint32(_consts[2])))
	if akr == 0 {
		goto fJ
	}
	aks = akr + q9
	akt = b + 50
	K9 = 0
	aku = *(*int32)(unsafe.Add(a, _consts[16]))
	if K9 < aku {
		goto rO
	}
	La = K9
rP:
	Bf = K9
	Lb = 10959920
rQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Bf != La {
		goto rR
	}
	Bg = La
rS:
	Bh = aks
	Bi = Bg
rT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 < Bi {
		goto rU
	}
	bhi = *(*int32)(unsafe.Add(a, uint32(Bg<<2)+uint32(_consts[17])))
	bhj = bhi | Bh
	*(*uint8)(unsafe.Add(a, uint32(akt))) = uint8(bhj)
	akv = Bg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = akv
	bhk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Bj = bhk
	mY = akv
rV:
	akx = b + 50
	Lc = 1
rW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(Lc) <= uint32(Bj) {
		goto rX
	}
	akK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Bj == akK {
		ae = hn
		goto d
	}
	akL = 0
	if hn == akL {
		bad = h
		bae = i
		baf = j
		bag = k
		bah = f
		bai = l
		aeK = b
		baj = g
		bak = W
		bal = X
		bam = Y
		ban = Z
		bao = aa
		bap = n
		baq = ad
		bar = o
		bas = p
		bat = ag
		bau = q
		bav = ar
		baw = af
		bax = e
		bay = r
		baz = s
		baA = au
		baB = t
		baC = u
		baD = v
		baE = w
		baF = ai
		baG = x
		baH = y
		baI = z
		baJ = A
		baK = B
		baL = C
		baM = D
		baN = E
		baO = F
		baP = aj
		baQ = G
		baR = H
		baS = as
		baT = at
		baU = I
		baV = J
		baW = K
		baX = L
		baY = N
		baZ = ak
		ba0 = al
		ba1 = aq
		ba2 = am
		ba3 = O
		ba4 = P
		ba5 = Q
		ba6 = R
		ba7 = S
		ba8 = T
		ba9 = U
		bba = V
		bbb = an
		bbc = ao
		bbd = ap
		bbe = akL
		goto eS
	}
	akM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = akM
	Lo = Bj
	pZ = akM
rY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(akK) <= uint32(Lo) {
		goto cT
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(W)))
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(pZ) <= uint32(Lp-Bm) {
		goto rZ
	}
r0:
	akR = 0
	if base.B2i32(mY == akR)|base.B2i32(uint32(Lp+(0-mY)) < uint32(pZ)) == akR {
		goto r1
	}
r2:
	if uint32(pZ) < uint32(Lp) {
		goto cT
	}
	akW = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if akW == 0 {
		goto cT
	}
	bhp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(pZ) <= uint32(bhp) {
		goto r3
	}
r4:
	akX = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = akX
	if akW != akX {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
cT:
	akY = 2
	if hn == akY {
		ae = akY
		goto d
	}
	bhr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adI = h
	adJ = hn
	adK = i
	adL = j
	adM = k
	adN = f
	adO = l
	y1 = b
	a99 = ah
	adP = g
	adQ = W
	adR = X
	adS = Y
	adT = Z
	adU = aa
	adV = n
	adW = ad
	adX = o
	adY = p
	adZ = ag
	ad0 = q
	ad1 = ar
	ad2 = af
	ad3 = e
	baa = ay
	ad4 = r
	ad5 = s
	ad6 = au
	ad7 = t
	ad8 = u
	ad9 = v
	aea = w
	aeb = ai
	aec = x
	aed = y
	aee = z
	aef = A
	aeg = B
	aeh = C
	aei = D
	aej = E
	aek = F
	ael = aj
	aem = G
	aen = H
	aeo = as
	aep = at
	aeq = I
	aer = J
	aes = K
	aet = L
	aeu = N
	aev = ak
	aew = al
	aex = aq
	aey = am
	aez = O
	aeA = P
	aeB = Q
	aeC = R
	aeD = S
	aeE = T
	aeF = U
	aeG = V
	aeH = an
	aeI = ao
	aeJ = ap
	bab = bhr
	goto eU
iZ:
	aki = av + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aki
	bg4 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32(eJ) < 46 {
		goto r5
	}
	akj = -46
r6:
	K7 = (bg4 + akj) << 2
	akk = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = akk
	akl = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = akl
	bg5 = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[8])))
	kl = akl
	mW = akk
	iG = aki
	hn = bg5
	goto Q
i5:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	akg = 1
	akh = av + akg
	*(*int32)(unsafe.Add(a, uint32(b))) = akh
	kl = 0
	mW = akg
	iG = akh
	hn = 2
	goto Q
i4:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967295
	ake = 1
	akf = av + ake
	*(*int32)(unsafe.Add(a, uint32(b))) = akf
	kl = ake
	mW = -1
	iG = akf
	hn = 2
	goto Q
i3:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967296
	akd = av + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = akd
	kl = 0
	mW = -1
	iG = akd
	hn = 2
	goto Q
i1:
	K6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K6
	bg2 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bg3 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	akb = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = akb
	akc = bg2 | bg3<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = akc
	kl = K6
	mW = akc
	iG = akb
	hn = K6
	goto Q
i0:
	aj8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj8
	bg0 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bg1 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aj9 = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aj9
	aka = bg0 | bg1<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aka
	kl = aj8
	mW = aka
	iG = aj9
	hn = 1
	goto Q
i6:
	aj5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj5
	bgY = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bgZ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aj6 = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aj6
	aj7 = bgY | bgZ<<8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj7
	kl = aj5
	mW = aj7
	iG = aj6
	hn = 2
	goto Q
i2:
	bgW = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bgX = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aj4 = av + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aj4
	Be = bgW | bgX<<8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Be
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Be
	kl = Be
	mW = Be
	iG = aj4
	hn = ae
	goto Q
iY:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bgp = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bgp) <= uint32(iF) {
		goto r7
	}
	if ad != 0 {
		goto r8
	}
	if am != 0 {
		goto r9
	}
	aj2 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF + 1
	aj3 = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	if aj2 == aj3 {
		dn = ae
		do = ah
		goto e
	}
	if eJ == 32 {
		goto sa
	}
sb:
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 2
	goto d
iX:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bfQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bfQ) <= uint32(hr) {
		goto sc
	}
	if ad != 0 {
		goto sd
	}
	if am != 0 {
		goto se
	}
	ajK = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bgl = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	bgm = int32(*(*uint8)(unsafe.Add(a, uint32(ajK+bgl))))
	bgn = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	bgo = int32(*(*uint8)(unsafe.Add(a, uint32(ajK+bgn))))
	if bgm != bgo {
		ew = ae
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr + 1
	goto d
iW:
	if ad != 0 {
		goto sf
	}
	bfL = *(*int32)(unsafe.Add(a, uint32(W)))
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bfL-A9 <= 0 {
		goto sg
	}
	bfO = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A9 + 1
	bfP = int32(*(*uint8)(unsafe.Add(a, uint32(A9))))
	if bfO != bfP {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 2
	goto d
iK:
	KW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bfE = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bfE) <= uint32(KW) {
		goto sh
	}
	aji = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + aji
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = KW + aji
	goto d
ag:
	KV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(q5) <= uint32(KV) {
		goto si
	}
	aje = KV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aje
	if ad == 0 {
		goto dR
	}
	A5 = aje
sj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bfB = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bfB) <= uint32(A5) {
		goto dR
	}
	bfC = int32(*(*int8)(unsafe.Add(a, uint32(A5))))
	if -65 < bfC {
		goto dR
	}
	ajf = A5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajf
	A5 = ajf
	goto sj
iJ:
	bfy = *(*int32)(unsafe.Add(a, uint32(W)))
	q5 = bfy
	goto ag
iI:
	pX = *(*int32)(unsafe.Add(a, uint32(g)+84))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiW = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if aiW != 0 {
		goto sk
	}
	ai8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(pX-ai8) < uint32(i3) {
		mQ = pX
		goto cU
	}
	bfq = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	bfr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bfq != bfr {
		mQ = pX
		goto cU
	}
	if ai8 == 1 {
		ew = ae
		goto k
	}
	bfs = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+1)))
	bft = int32(*(*uint8)(unsafe.Add(a, uint32(g)+149)))
	if bfs == bft {
		ew = ae
		goto k
	}
	mQ = pX
cU:
	ai9 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ai9 == 0 {
		q5 = mQ
		goto ag
	}
	aja = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aja != mQ-1 {
		q5 = mQ
		goto ag
	}
	bfu = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if bfu != 0 {
		q5 = mQ
		goto ag
	}
	bfv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bfv != 2 {
		q5 = mQ
		goto ag
	}
	bfw = int32(*(*uint8)(unsafe.Add(a, uint32(aja))))
	bfx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bfw != bfx {
		q5 = mQ
		goto ag
	}
	ajb = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ajb
	if ai9 == ajb {
		q5 = mQ
		goto ag
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
eA:
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A4 != be1 {
		goto fK
	}
	aiP = *(*int32)(unsafe.Add(a, uint32(g)+124))
	if aiP&4 != 0 {
		ew = ae
		goto k
	}
	if aiP&8 == 0 {
		goto fK
	}
	be2 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	be3 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if A4 == be2+be3 {
		ew = ae
		goto k
	}
fK:
	be4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(be4) <= uint32(A4) {
		goto fL
	}
	be5 = *(*int32)(unsafe.Add(a, uint32(g)+128))
	be6 = *(*int32)(unsafe.Add(a, uint32(g)+124))
	if (be5|be6)&536870912 == 0 {
		goto fL
	}
	aiQ = 0
	if eJ == aiQ {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	eR = h
	eX = i
	eY = j
	eZ = k
	e0 = f
	fq = l
	gu = aiQ
	eD = n
	ez = o
	eP = p
	e1 = q
	hf = e
	e2 = r
	hg = s
	e3 = t
	e4 = u
	gx = v
	eS = w
	eT = x
	e5 = y
	e6 = z
	eQ = A
	eU = B
	hh = C
	hi = D
	e7 = E
	e8 = F
	eV = G
	e9 = H
	fa = I
	eW = J
	fb = K
	fc = L
	fd = N
	fe = O
	ff = P
	fg = Q
	fh = R
	fi = S
	fj = T
	fk = U
	hj = V
	goto p
jQ:
	beU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if beU == -1 {
		goto eA
	}
	aiN = b
sl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aiO = *(*int32)(unsafe.Add(a, uint32(aiN)+80))
	if aiO == -1 {
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	}
	beV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	KQ = beV + aiO
	q4 = KQ + ai
	beW = int32(*(*uint16)(unsafe.Add(a, uint32(KQ)+30)))
	if beW<<16 != 262144 {
		aiN = q4
		goto sl
	}
	beX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(q4)+56)) = beX
	beY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(q4)+64)) = beY
	beZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(q4)+60)) = beZ
	be0 = *(*int32)(unsafe.Add(a, uint32(q4)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = be0 + 3
	b = q4
	ay = KQ
	goto d
jR:
	aiL = -999
	aiM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	beT = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(aiM) <= uint32(beT) {
		goto sm
	}
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = aiM
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = aiL
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = b
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
jS:
	beH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if beH != -1 {
		KP = ay
		goto fM
	}
	beI = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	beJ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	A2 = beI | beJ<<8
	aiE = b
sn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aiF = *(*int32)(unsafe.Add(a, uint32(aiE)+80))
	if aiF == -1 {
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	}
	beK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	A3 = beK + aiF
	aiG = A3 + ai
	beL = *(*int32)(unsafe.Add(a, uint32(A3)+28))
	if beL != A2|65536 {
		aiE = aiG
		goto sn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A2
	aiH = b + 88
	aiI = A2 << 1
	aiJ = 2
	aiK = aiI - aiJ
	beM = *(*int32)(unsafe.Add(a, uint32(aiG)+56))
	beN = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(aiH+aiK<<(uint(aiJ)%32)))) = beM - beN
	beO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	beP = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(aiH+A2<<3-4))) = beO - beP
	beQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(aiK) < uint32(beQ) {
		KP = A3
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aiI
	KP = A3
fM:
	beR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	beS = int32(*(*uint8)(unsafe.Add(a, uint32(beR)+uint32(_consts[5]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = av + beS
	ay = KP
	goto d
sm:
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = aiL
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = b
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
fL:
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = A4
	be7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = be7
	be8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = be8
	aiR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be9 = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(be9) < uint32(aiR) {
		goto so
	}
sp:
	bfa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bfb = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bfa - bfb
	bfc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bfd = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bfc - bfd
	aiS = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	if uint32(ak) < uint32(aiS) {
		goto sq
	}
	KR = aiS
sr:
	aiT = KR << 3
	aiU = aiT - 8
	if aiU != 0 {
		goto ss
	}
st:
	aiV = 1
	KS = f + aiT + 52
	KT = KR<<(uint(aiV)%32) - aiV
su:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bfe = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(KT) < uint32(bfe+2) {
		goto sv
	}
	*(*int32)(unsafe.Add(a, uint32(KS))) = -1
	KS = KS - 4
	KT = KT - 1
	goto su
so:
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = aiR
	goto sp
sq:
	KR = ak + 1
	goto sr
ss:
	base.MemoryCopy(m, f - -64, b+88, aiU)
	goto st
sv:
	eR = h
	eX = i
	eY = j
	eZ = k
	e0 = f
	fq = l
	gu = 1
	eD = n
	ez = o
	eP = p
	e1 = q
	hf = e
	e2 = r
	hg = s
	e3 = t
	e4 = u
	gx = v
	eS = w
	eT = x
	e5 = y
	e6 = z
	eQ = A
	eU = B
	hh = C
	hi = D
	e7 = E
	e8 = F
	eV = G
	e9 = H
	fa = I
	eW = J
	fb = K
	fc = L
	fd = N
	fe = O
	ff = P
	fg = Q
	fh = R
	fi = S
	fj = T
	fk = U
	hj = V
	goto p
sk:
	if uint32(pX) <= uint32(i3) {
		mQ = pX
		goto cU
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	if base.B2i32(af == 0)|base.B2i32(uint32(mP) < 192) != 0 {
		py = mP
		goto a9
	}
	bff = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+1)))
	wT = bff & 63
	if mP&32 == 0 {
		goto sw
	}
	if mP&16 == 0 {
		goto sx
	}
	if mP&8 == 0 {
		goto sy
	}
	bfj = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+4)))
	KU = 63
	aiY = bfj & KU
	bfk = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+3)))
	aiZ = bfk & KU
	bfl = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+2)))
	ai0 = bfl & KU
	if mP&4 == 0 {
		goto sz
	}
	bfm = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+5)))
	py = bfm&63 | (mP<<30&1073741824 | wT<<24 | ai0<<18 | aiZ<<12 | aiY<<6)
a9:
	if aiW == 2 {
		goto sA
	}
	ai3 = 1
	switch py - 10 {
	case 0, 1, 2:
		pY = ai3
		goto R
	case 3:
		goto sB
	default:
	}
	if uint32(py-8232) < 2 {
		goto sC
	}
	if py == 133 {
		goto sD
	}
	ai7 = 0
sE:
	if ai7 != 0 {
		ew = ae
		goto k
	}
	bfp = *(*int32)(unsafe.Add(a, uint32(W)))
	mQ = bfp
	goto cU
sw:
	py = mP<<6&1984 | wT
	goto a9
sx:
	bfg = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+2)))
	py = bfg&63 | (mP<<12&61440 | wT<<6)
	goto a9
sy:
	bfh = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+3)))
	aiX = 63
	bfi = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+2)))
	py = bfh&aiX | (mP<<18&1835008 | wT<<12 | bfi&aiX<<6)
	goto a9
sz:
	py = mP<<24&50331648 | wT<<18 | ai0<<12 | aiZ<<6 | aiY
	goto a9
fN:
	ai7 = ai6
	goto sE
R:
	*(*int32)(unsafe.Add(a, uint32(ag))) = pY
	ai6 = 1
	goto fN
sA:
	ai1 = 1
	switch py - 10 {
	case 0:
		pY = ai1
		goto R
	default:
		ai6 = 0
		goto fN
	case 3:
	}
	if uint32(pX-1) <= uint32(i3) {
		pY = ai1
		goto R
	}
	bfn = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+1)))
	if bfn == 10 {
		goto sF
	}
	ai2 = 1
sG:
	pY = ai2
	goto R
sF:
	ai2 = 2
	goto sG
sC:
	pY = 3
	goto R
sD:
	if af != 0 {
		goto sH
	}
	ai5 = 1
sI:
	pY = ai5
	goto R
sB:
	if uint32(pX-1) <= uint32(i3) {
		pY = ai3
		goto R
	}
	bfo = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+1)))
	if bfo == 10 {
		goto sJ
	}
	ai4 = 1
sK:
	pY = ai4
	goto R
sJ:
	ai4 = 2
	goto sK
sH:
	ai5 = 2
	goto sI
si:
	ajc = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ajc == 0 {
		ew = ae
		goto k
	}
	bfz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(KV) <= uint32(bfz) {
		goto sL
	}
sM:
	ajd = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ajd
	if ajc == ajd {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
sL:
	bfA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bfA == 0 {
		ew = ae
		goto k
	}
	goto sM
dR:
	bfD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bfD + 1
	goto d
sh:
	ajg = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ajg == 0 {
		ew = ae
		goto k
	}
	bfF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(KW) <= uint32(bfF) {
		goto sN
	}
sO:
	ajh = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ajh
	if ajg == ajh {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
sN:
	bfG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bfG == 0 {
		ew = ae
		goto k
	}
	goto sO
sf:
	KX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = KX
	*(*int32)(unsafe.Add(a, uint32(b))) = av + KX
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if 192 <= uint32(wU) {
		goto sP
	}
	KY = KX
sQ:
	ajk = *(*int32)(unsafe.Add(a, uint32(W)))
	A6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(KY) <= uint32(ajk-A6) {
		goto sR
	}
	if uint32(A6) < uint32(ajk) {
		ew = ae
		goto k
	}
	ajo = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ajo == 0 {
		ew = ae
		goto k
	}
	bfJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(A6) <= uint32(bfJ) {
		goto sS
	}
sT:
	ajp = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ajp
	if ajo == ajp {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
sP:
	if wU&32 == 0 {
		wV = 2
		goto dS
	}
	if wU&16 == 0 {
		wV = 3
		goto dS
	}
	if wU&8 == 0 {
		wV = 4
		goto dS
	}
	if wU&4 != 0 {
		goto sU
	}
	ajj = 5
sV:
	wV = ajj
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = wV
	KY = wV
	goto sQ
sU:
	ajj = 6
	goto sV
sR:
	A7 = av + 2
	A8 = KY - 1
	KZ = A6
sW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if A8 == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A7
	ajl = 1
	bfH = int32(*(*uint8)(unsafe.Add(a, uint32(A7-ajl))))
	ajm = KZ + ajl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajm
	bfI = int32(*(*uint8)(unsafe.Add(a, uint32(KZ))))
	if bfH != bfI {
		ew = ae
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A8
	ajn = 1
	A7 = A7 + ajn
	A8 = A8 - ajn
	KZ = ajm
	goto sW
sS:
	bfK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bfK == 0 {
		ew = ae
		goto k
	}
	goto sT
sg:
	ajq = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ajq == 0 {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bfM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(A9) <= uint32(bfM) {
		goto sX
	}
sY:
	ajr = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ajr
	if ajq == ajr {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
sX:
	bfN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bfN == 0 {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	goto sY
sc:
	ajs = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ajs == 0 {
		dn = ae
		do = ah
		goto e
	}
	bfR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(hr) <= uint32(bfR) {
		goto sZ
	}
s0:
	ajt = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ajt
	if ajs == ajt {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
sZ:
	bfS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bfS == 0 {
		ew = ae
		goto k
	}
	goto s0
sd:
	K0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K0
	aju = av + K0
	*(*int32)(unsafe.Add(a, uint32(b))) = aju
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if 192 <= uint32(mR) {
		goto s1
	}
	q6 = mR
	ajA = K0
s2:
	if uint32(q6) <= 127 {
		goto s3
	}
	ajC = hr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajC
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if uint32(mS) < 192 {
		q7 = mS
		goto ba
	}
	if mS&32 == 0 {
		goto s4
	}
	bf5 = int32(*(*uint8)(unsafe.Add(a, uint32(ajC))))
	Ba = bf5 & 63
	if mS&16 == 0 {
		goto s5
	}
	if mS&8 == 0 {
		goto s6
	}
	bf9 = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+4)))
	K2 = 63
	ajE = bf9 & K2
	bga = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+3)))
	ajF = bga & K2
	bgb = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+2)))
	ajG = bgb & K2
	if mS&4 == 0 {
		goto s7
	}
	bgc = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+5)))
	ajH = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr + ajH
	q7 = bgc&63 | (mS<<30&1073741824 | Ba<<24 | ajG<<18 | ajF<<12 | ajE<<(uint(ajH)%32))
ba:
	*(*int32)(unsafe.Add(a, uint32(b))) = ajA + aju
	if q6 == q7 {
		goto d
	}
	bgd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q6)>>6)&33554430)+uint32(_consts[1]))))
	bge = int32(*(*uint16)(unsafe.Add(a, uint32(bgd<<8+11004208+q6&127<<1))))
	bgf = *(*int32)(unsafe.Add(a, uint32(bge*12)+uint32(_consts[2])))
	if q7 == bgf+q6 {
		goto d
	}
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = 0
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
s1:
	bfT = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	wW = bfT & 63
	if mR&32 == 0 {
		goto s8
	}
	if mR&16 == 0 {
		goto s9
	}
	if mR&8 == 0 {
		goto ta
	}
	bfX = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	K1 = 63
	ajw = bfX & K1
	bfY = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	ajx = bfY & K1
	bfZ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	ajy = bfZ & K1
	if mR&4 == 0 {
		goto tb
	}
	bf0 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+6)))
	ajz = 6
	wX = bf0&63 | (mR<<30&1073741824 | wW<<24 | ajy<<18 | ajx<<12 | ajw<<(uint(ajz)%32))
	sH = ajz
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sH
	q6 = wX
	ajA = sH
	goto s2
s8:
	wX = mR<<6&1984 | wW
	sH = 2
	goto cV
s9:
	bfU = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	wX = bfU&63 | (mR<<12&61440 | wW<<6)
	sH = 3
	goto cV
ta:
	bfV = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	ajv = 63
	bfW = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	wX = bfV&ajv | (mR<<18&1835008 | wW<<12 | bfW&ajv<<6)
	sH = 4
	goto cV
tb:
	wX = mR<<24&50331648 | wW<<18 | ajy<<12 | ajx<<6 | ajw
	sH = 5
	goto cV
s3:
	ajB = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bf1 = int32(*(*uint8)(unsafe.Add(a, uint32(ajB+q6))))
	bf2 = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	bf3 = int32(*(*uint8)(unsafe.Add(a, uint32(ajB+bf2))))
	if bf1 != bf3 {
		ew = ae
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 2
	goto d
s4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr + 2
	bf4 = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+1)))
	q7 = mS<<6&1984 | bf4&63
	goto ba
s5:
	bf6 = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr + 3
	q7 = bf6&63 | (mS<<12&61440 | Ba<<6)
	goto ba
s6:
	bf7 = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+3)))
	bf8 = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr + 4
	ajD = 63
	q7 = bf7&ajD | (mS<<18&1835008 | Ba<<12 | bf8&ajD<<6)
	goto ba
s7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr + 5
	q7 = mS<<24&50331648 | Ba<<18 | ajG<<12 | ajF<<6 | ajE
	goto ba
se:
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	Bb = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	ajI = base.I32_extend8_s(Bb)
	if 0 <= ajI {
		goto tc
	}
	if K3 == ajI&255 {
		goto fO
	}
	bgi = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	bgj = int32(*(*uint16)(unsafe.Add(a, uint32(bgi<<8+11004208+Bb&127<<1))))
	bgk = *(*int32)(unsafe.Add(a, uint32(bgj*12)+uint32(_consts[2])))
	if bgk+Bb != K3 {
		ew = ae
		goto k
	}
fO:
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr + 1
	goto d
tc:
	ajJ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bgg = int32(*(*uint8)(unsafe.Add(a, uint32(Bb+ajJ))))
	bgh = int32(*(*uint8)(unsafe.Add(a, uint32(K3+ajJ))))
	if bgg != bgh {
		ew = ae
		goto k
	}
	goto fO
r7:
	ajL = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ajL == 0 {
		dn = ae
		do = ah
		goto e
	}
	bgq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(iF) <= uint32(bgq) {
		goto td
	}
te:
	ajM = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ajM
	if ajL == ajM {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
td:
	bgr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bgr == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto te
r8:
	ajN = av + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ajN
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if uint32(mT) < 192 {
		mU = mT
		goto bb
	}
	if mT&32 == 0 {
		goto tf
	}
	bgt = int32(*(*uint8)(unsafe.Add(a, uint32(ajN))))
	Bc = bgt & 63
	if mT&16 == 0 {
		goto tg
	}
	if mT&8 == 0 {
		goto th
	}
	bgx = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	K4 = 63
	ajP = bgx & K4
	bgy = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	ajQ = bgy & K4
	bgz = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	ajR = bgz & K4
	if mT&4 == 0 {
		goto ti
	}
	bgA = int32(*(*uint8)(unsafe.Add(a, uint32(av)+6)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 7
	mU = bgA&63 | (mT<<30&1073741824 | Bc<<24 | ajR<<18 | ajQ<<12 | ajP<<6)
bb:
	ajT = iF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajT
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	if uint32(mV) < 192 {
		q8 = mV
		goto bc
	}
	if mV&32 == 0 {
		goto tj
	}
	bgC = int32(*(*uint8)(unsafe.Add(a, uint32(ajT))))
	Bd = bgC & 63
	if mV&16 == 0 {
		goto tk
	}
	if mV&8 == 0 {
		goto tl
	}
	bgG = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+4)))
	K5 = 63
	ajV = bgG & K5
	bgH = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+3)))
	ajW = bgH & K5
	bgI = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+2)))
	ajX = bgI & K5
	if mV&4 == 0 {
		goto tm
	}
	bgJ = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+5)))
	ajY = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF + ajY
	q8 = bgJ&63 | (mV<<30&1073741824 | Bd<<24 | ajX<<18 | ajW<<12 | ajV<<(uint(ajY)%32))
bc:
	if mU == q8 {
		dn = ae
		do = ah
		goto e
	}
	if eJ != 32 {
		goto d
	}
	if 128 <= uint32(mU) {
		goto tn
	}
	bgN = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bgO = int32(*(*uint8)(unsafe.Add(a, uint32(bgN+mU))))
	ajZ = bgO
to:
	if ajZ != q8 {
		goto d
	}
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = 0
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
tf:
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 3
	bgs = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	mU = mT<<6&1984 | bgs&63
	goto bb
tg:
	bgu = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 4
	mU = bgu&63 | (mT<<12&61440 | Bc<<6)
	goto bb
th:
	bgv = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	bgw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 5
	ajO = 63
	mU = bgv&ajO | (mT<<18&1835008 | Bc<<12 | bgw&ajO<<6)
	goto bb
ti:
	ajS = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = av + ajS
	mU = mT<<24&50331648 | Bc<<18 | ajR<<12 | ajQ<<(uint(ajS)%32) | ajP
	goto bb
tj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF + 2
	bgB = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+1)))
	q8 = mV<<6&1984 | bgB&63
	goto bc
tk:
	bgD = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF + 3
	q8 = bgD&63 | (mV<<12&61440 | Bd<<6)
	goto bc
tl:
	bgE = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+3)))
	bgF = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF + 4
	ajU = 63
	q8 = bgE&ajU | (mV<<18&1835008 | Bd<<12 | bgF&ajU<<6)
	goto bc
tm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF + 5
	q8 = mV<<24&50331648 | Bd<<18 | ajX<<12 | ajW<<6 | ajV
	goto bc
tn:
	bgK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(mU)>>6)&33554430)+uint32(_consts[1]))))
	bgL = int32(*(*uint16)(unsafe.Add(a, uint32(bgK<<8+11004208+mU&127<<1))))
	bgM = *(*int32)(unsafe.Add(a, uint32(bgL*12)+uint32(_consts[2])))
	ajZ = bgM + mU
	goto to
r9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF + 1
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aj0 = int32(*(*uint8)(unsafe.Add(a, uint32(iF))))
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 2
	if wY == aj0 {
		dn = ae
		do = ah
		goto e
	}
	if eJ != 32 {
		goto d
	}
	if base.I32_extend8_s(wY) < 0 {
		goto tp
	}
	bgS = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bgT = int32(*(*uint8)(unsafe.Add(a, uint32(bgS+wY))))
	aj1 = bgT
tq:
	if aj1 != aj0 {
		goto d
	}
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = et
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
tp:
	bgP = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	bgQ = int32(*(*uint16)(unsafe.Add(a, uint32(bgP<<8+11004208+wY&127<<1))))
	bgR = *(*int32)(unsafe.Add(a, uint32(bgQ*12)+uint32(_consts[2])))
	aj1 = bgR + wY
	goto tq
sa:
	bgU = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bgV = int32(*(*uint8)(unsafe.Add(a, uint32(bgU+aj2))))
	if bgV == aj3 {
		dn = ae
		do = ah
		goto e
	}
	goto sb
r5:
	akj = -33
	goto r6
rK:
	sI = 2
	q9 = mX<<6&1984 | wZ
	goto cS
rL:
	bg7 = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+2)))
	sI = 3
	q9 = bg7&63 | (mX<<12&61440 | wZ<<6)
	goto cS
rM:
	bg8 = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+3)))
	akm = 63
	bg9 = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+2)))
	sI = 4
	q9 = bg8&akm | (mX<<18&1835008 | wZ<<12 | bg9&akm<<6)
	goto cS
rN:
	sI = 5
	q9 = mX<<24&50331648 | wZ<<18 | akp<<12 | ako<<6 | akn
	goto cS
fJ:
	akw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = akw
	Bj = kl
	mY = akw
	goto rV
rO:
	La = aku
	goto rP
tr:
	Bf = Bf + 1
	Lb = Lb + 4
	goto rQ
rR:
	bhg = *(*int32)(unsafe.Add(a, uint32(Lb)))
	if bhg < aks {
		goto tr
	}
	Bg = Bf
	goto rS
rU:
	bhh = Bh&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(akt+Bi))) = uint8(bhh)
	Bh = int32(uint32(Bh) >> 6)
	Bi = Bi - 1
	goto rT
rX:
	ra = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ld = *(*int32)(unsafe.Add(a, uint32(W)))
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ra) <= uint32(Ld-Bk) {
		goto ts
	}
tt:
	akC = 0
	if base.B2i32(mY == akC)|base.B2i32(uint32(Ld+(0-mY)) < uint32(ra)) == akC {
		goto tu
	}
tv:
	Bl = 0
	if uint32(ra) < uint32(Ld) {
		yk = Bl
		goto aS
	}
	akH = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if akH == 0 {
		yk = Bl
		goto aS
	}
	bhm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ra) <= uint32(bhm) {
		goto tw
	}
tx:
	akI = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = akI
	if akH == akI {
		cf = h
		cg = hn
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = Bl
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ra + akJ
	Lc = Lc + 1
	goto rW
ts:
	bhl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Le = 0
	if Bk == Le {
		Li = Le
		goto fQ
	}
	Lf = ra
	Lg = bhl
	aky = Bk
ty:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	akz = int32(*(*uint8)(unsafe.Add(a, uint32(Lf))))
	akA = int32(*(*uint8)(unsafe.Add(a, uint32(Lg))))
	if akz == akA {
		goto tz
	}
	Li = akz - akA
fQ:
	if Li == 0 {
		akJ = Bk
		goto fP
	}
	goto tt
tz:
	Lh = 1
	akB = aky - Lh
	if akB != 0 {
		Lf = Lf + Lh
		Lg = Lg + Lh
		aky = akB
		goto ty
	}
	Li = Le
	goto fQ
tu:
	Lj = 0
	if mY == Lj {
		Ln = Lj
		goto fR
	}
	Lk = ra
	Ll = akx
	akD = mY
tA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	akE = int32(*(*uint8)(unsafe.Add(a, uint32(Lk))))
	akF = int32(*(*uint8)(unsafe.Add(a, uint32(Ll))))
	if akE == akF {
		goto tB
	}
	Ln = akE - akF
fR:
	if Ln == 0 {
		akJ = mY
		goto fP
	}
	goto tv
tB:
	Lm = 1
	akG = akD - Lm
	if akG != 0 {
		Lk = Lk + Lm
		Ll = Ll + Lm
		akD = akG
		goto tA
	}
	Ln = Lj
	goto fR
tw:
	bhn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bhn == 0 {
		yk = Bl
		goto aS
	}
	goto tx
fS:
	ak0 = akZ + pZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak0
	Lo = Lo + 1
	pZ = ak0
	goto rY
rZ:
	bho = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Lq = 0
	if Bm == Lq {
		Lu = Lq
		goto fT
	}
	Lr = pZ
	Ls = bho
	akN = Bm
tC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	akO = int32(*(*uint8)(unsafe.Add(a, uint32(Lr))))
	akP = int32(*(*uint8)(unsafe.Add(a, uint32(Ls))))
	if akO == akP {
		goto tD
	}
	Lu = akO - akP
fT:
	if Lu == 0 {
		akZ = Bm
		goto fS
	}
	goto r0
tD:
	Lt = 1
	akQ = akN - Lt
	if akQ != 0 {
		Lr = Lr + Lt
		Ls = Ls + Lt
		akN = akQ
		goto tC
	}
	Lu = Lq
	goto fT
r1:
	Lv = 0
	if mY == Lv {
		Lz = Lv
		goto fU
	}
	Lw = pZ
	Lx = akx
	akS = mY
tE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	akT = int32(*(*uint8)(unsafe.Add(a, uint32(Lw))))
	akU = int32(*(*uint8)(unsafe.Add(a, uint32(Lx))))
	if akT == akU {
		goto tF
	}
	Lz = akT - akU
fU:
	if Lz == 0 {
		akZ = mY
		goto fS
	}
	goto r2
tF:
	Ly = 1
	akV = akS - Ly
	if akV != 0 {
		Lw = Lw + Ly
		Lx = Lx + Ly
		akS = akV
		goto tE
	}
	Lz = Lv
	goto fU
r3:
	bhq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bhq == 0 {
		goto cT
	}
	goto r4
rJ:
	bhz = int32(*(*uint8)(unsafe.Add(a, uint32(w0)+1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bhz + (ak3 + w0)
	goto d
ry:
	ak8 = LE
tG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j8 = ak8 - 1
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(j8))))
	if ld&192 == 128 {
		ak8 = j8
		goto tG
	}
	if uint32(ld) < 192 {
		p0 = j8
		oR = ld
		goto ap
	}
	bhO = int32(*(*uint8)(unsafe.Add(a, uint32(j8+1))))
	w1 = bhO & 63
	if ld&32 == 0 {
		goto tH
	}
	if ld&16 == 0 {
		goto tI
	}
	if ld&8 == 0 {
		goto tJ
	}
	ala = 4
	bhS = int32(*(*uint8)(unsafe.Add(a, uint32(j8+ala))))
	LF = 63
	alb = bhS & LF
	bhT = int32(*(*uint8)(unsafe.Add(a, uint32(j8+3))))
	alc = bhT & LF
	bhU = int32(*(*uint8)(unsafe.Add(a, uint32(j8+2))))
	ald = bhU & LF
	if ld&ala == 0 {
		goto tK
	}
	bhV = int32(*(*uint8)(unsafe.Add(a, uint32(j8+5))))
	p0 = j8
	oR = bhV&63 | (ld<<30&1073741824 | w1<<24 | ald<<18 | alc<<12 | alb<<6)
	goto ap
tH:
	p0 = j8
	oR = ld<<6&1984 | w1
	goto ap
tI:
	bhP = int32(*(*uint8)(unsafe.Add(a, uint32(j8+2))))
	p0 = j8
	oR = bhP&63 | (ld<<12&61440 | w1<<6)
	goto ap
tJ:
	bhQ = int32(*(*uint8)(unsafe.Add(a, uint32(j8+3))))
	ak9 = 63
	bhR = int32(*(*uint8)(unsafe.Add(a, uint32(j8+2))))
	p0 = j8
	oR = bhQ&ak9 | (ld<<18&1835008 | w1<<12 | bhR&ak9<<6)
	goto ap
tK:
	p0 = j8
	oR = ld<<24&50331648 | w1<<18 | ald<<12 | alc<<6 | alb
	goto ap
rz:
	*(*int32)(unsafe.Add(a, uint32(Z))) = p0
	bhY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	w2 = bhY
	goto rA
rB:
	bhZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(oR)>>6)&33554430)+uint32(_consts[1]))))
	alf = 1
	bh0 = int32(*(*uint16)(unsafe.Add(a, uint32(bhZ<<8+11004208+oR&127<<(uint(alf)%32)))))
	alg = 12
	LG = int32(*(*uint8)(unsafe.Add(a, uint32(bh0*alg)+uint32(_consts[19]))))
	bh1 = *(*int32)(unsafe.Add(a, uint32(LG<<2)+uint32(_consts[20])))
	Bn = w2
	w3 = base.B2i32(LG == 16) | (base.B2i32(LG == alg) | base.B2i32(bh1&-3 == alf))
	goto dQ
rC:
	Bo = 0
	alh = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if alh == Bo {
		rc = Bo
		goto a8
	}
	bh4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(le) <= uint32(bh4) {
		goto tL
	}
tM:
	ali = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ali
	if alh != ali {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	rc = Bo
	goto a8
tL:
	bh5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bh5 == 0 {
		rc = Bo
		goto a8
	}
	goto tM
rD:
	w4 = LI
tN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(w4) < uint32(LH) {
		goto tO
	}
	rb = LH
tP:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	if uint32(mZ) < 192 {
		p1 = rb
		oS = mZ
		goto aq
	}
	bh7 = int32(*(*uint8)(unsafe.Add(a, uint32(LI))))
	w5 = bh7 & 63
	if mZ&32 == 0 {
		goto tQ
	}
	if mZ&16 == 0 {
		goto tR
	}
	if mZ&8 == 0 {
		goto tS
	}
	bib = int32(*(*uint8)(unsafe.Add(a, uint32(le)+4)))
	LJ = 63
	alk = bib & LJ
	bic = int32(*(*uint8)(unsafe.Add(a, uint32(le)+3)))
	all = bic & LJ
	bid = int32(*(*uint8)(unsafe.Add(a, uint32(le)+2)))
	alm = bid & LJ
	if mZ&4 == 0 {
		goto tT
	}
	bie = int32(*(*uint8)(unsafe.Add(a, uint32(le)+5)))
	p1 = rb
	oS = bie&63 | (mZ<<30&1073741824 | w5<<24 | alm<<18 | all<<12 | alk<<6)
	goto aq
tU:
	w4 = w4 + 1
	goto tN
tO:
	bh6 = int32(*(*int8)(unsafe.Add(a, uint32(w4))))
	if bh6 <= -65 {
		goto tU
	}
	rb = w4
	goto tP
tQ:
	p1 = rb
	oS = mZ<<6&1984 | w5
	goto aq
tR:
	bh8 = int32(*(*uint8)(unsafe.Add(a, uint32(le)+2)))
	p1 = rb
	oS = bh8&63 | (mZ<<12&61440 | w5<<6)
	goto aq
tS:
	bh9 = int32(*(*uint8)(unsafe.Add(a, uint32(le)+3)))
	alj = 63
	bia = int32(*(*uint8)(unsafe.Add(a, uint32(le)+2)))
	p1 = rb
	oS = bh9&alj | (mZ<<18&1835008 | w5<<12 | bia&alj<<6)
	goto aq
tT:
	p1 = rb
	oS = mZ<<24&50331648 | w5<<18 | alm<<12 | all<<6 | alk
	goto aq
rE:
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = p1
	bih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	aln = bih
	goto rF
rG:
	bii = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(oS)>>6)&33554430)+uint32(_consts[1]))))
	alo = 1
	bij = int32(*(*uint16)(unsafe.Add(a, uint32(bii<<8+11004208+oS&127<<(uint(alo)%32)))))
	alp = 12
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(bij*alp)+uint32(_consts[19]))))
	bik = *(*int32)(unsafe.Add(a, uint32(LK<<2)+uint32(_consts[20])))
	rc = base.B2i32(LK == 16) | (base.B2i32(LK == alp) | base.B2i32(bik&-3 == alo))
	goto a8
tV:
	if rc == w3 {
		goto d
	}
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = 0
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
rH:
	bio = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if bio != 170 {
		goto tV
	}
	goto rI
rv:
	alr = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if alr != 0 {
		goto tW
	}
	alD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(Bp-alD) < uint32(iY) {
		goto dT
	}
	biD = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	biE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if biD != biE {
		goto dT
	}
	if alD == 1 {
		goto a7
	}
	biF = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+1)))
	biG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+149)))
	if biF == biG {
		goto a7
	}
dT:
	alE = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if alE == 0 {
		ew = ae
		goto k
	}
	biH = *(*int32)(unsafe.Add(a, uint32(W)))
	alF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(alF+1) < uint32(biH) {
		ew = ae
		goto k
	}
	biI = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if biI != 0 {
		ew = ae
		goto k
	}
	biJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if biJ != 2 {
		ew = ae
		goto k
	}
	biK = int32(*(*uint8)(unsafe.Add(a, uint32(alF))))
	biL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if biK != biL {
		ew = ae
		goto k
	}
	alG = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = alG
	if alE == alG {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	gA = h
	gB = i
	gC = j
	gD = k
	gE = f
	gF = l
	gG = n
	gH = o
	gI = p
	gJ = q
	gK = e
	gL = r
	gM = s
	gN = t
	gO = u
	gP = v
	gQ = w
	gR = x
	gS = y
	gT = z
	gU = A
	gV = B
	gW = C
	gX = D
	gY = E
	gZ = F
	g0 = G
	g1 = H
	g2 = I
	g3 = J
	g4 = K
	g5 = L
	g6 = N
	g7 = O
	g8 = P
	g9 = Q
	ha = R
	hb = S
	hc = T
	hd = U
	he = V
	goto o
tW:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	if base.B2i32(af == 0)|base.B2i32(uint32(m0) < 192) != 0 {
		pz = m0
		goto bd
	}
	bit = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+1)))
	w6 = bit & 63
	if m0&32 == 0 {
		goto tX
	}
	if m0&16 == 0 {
		goto tY
	}
	if m0&8 == 0 {
		goto tZ
	}
	bix = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+4)))
	LL = 63
	alt = bix & LL
	biy = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+3)))
	alu = biy & LL
	biz = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+2)))
	alv = biz & LL
	if m0&4 == 0 {
		goto t0
	}
	biA = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+5)))
	pz = biA&63 | (m0<<30&1073741824 | w6<<24 | alv<<18 | alu<<12 | alt<<6)
bd:
	if alr == 2 {
		goto t1
	}
	aly = 1
	switch pz - 10 {
	case 0, 1, 2:
		p2 = aly
		goto S
	case 3:
		goto t2
	default:
	}
	if uint32(pz-8232) < 2 {
		goto t3
	}
	if pz == 133 {
		goto t4
	}
	alC = 0
t5:
	if alC == 0 {
		goto dT
	}
	goto a7
tX:
	pz = m0<<6&1984 | w6
	goto bd
tY:
	biu = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+2)))
	pz = biu&63 | (m0<<12&61440 | w6<<6)
	goto bd
tZ:
	biv = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+3)))
	als = 63
	biw = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+2)))
	pz = biv&als | (m0<<18&1835008 | w6<<12 | biw&als<<6)
	goto bd
t0:
	pz = m0<<24&50331648 | w6<<18 | alv<<12 | alu<<6 | alt
	goto bd
fV:
	alC = alB
	goto t5
S:
	*(*int32)(unsafe.Add(a, uint32(ag))) = p2
	alB = 1
	goto fV
t1:
	alw = 1
	switch pz - 10 {
	case 0:
		p2 = alw
		goto S
	default:
		alB = 0
		goto fV
	case 3:
	}
	if uint32(Bp-1) <= uint32(iY) {
		p2 = alw
		goto S
	}
	biB = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+1)))
	if biB == 10 {
		goto t6
	}
	alx = 1
t7:
	p2 = alx
	goto S
t6:
	alx = 2
	goto t7
t3:
	p2 = 3
	goto S
t4:
	if af != 0 {
		goto t8
	}
	alA = 1
t9:
	p2 = alA
	goto S
t2:
	if uint32(Bp-1) <= uint32(iY) {
		p2 = aly
		goto S
	}
	biC = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+1)))
	if biC == 10 {
		goto ua
	}
	alz = 1
ub:
	p2 = alz
	goto S
ua:
	alz = 2
	goto ub
t8:
	alA = 2
	goto t9
rw:
	biO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if biO == 0 {
		goto a7
	}
	goto rx
rs:
	biT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+130)))
	if biT&32 == 0 {
		ew = ae
		goto k
	}
	goto rt
ru:
	if uint32(p3) <= uint32(sJ) {
		ew = ae
		goto k
	}
	if af != 0 {
		goto uc
	}
	alQ = p3 - 1
	bi2 = int32(*(*uint8)(unsafe.Add(a, uint32(alQ))))
	oT = alQ
	oU = bi2
ar:
	if alJ == 2 {
		goto ud
	}
	alU = 1
	switch oU - 10 {
	case 0:
		goto ue
	case 1, 2, 3:
		p4 = alU
		goto T
	default:
	}
	if uint32(oU-8232) < 2 {
		goto uf
	}
	if oU == 133 {
		goto ug
	}
	alZ = 0
uh:
	if alZ == 0 {
		ew = ae
		goto k
	}
	bi5 = *(*int32)(unsafe.Add(a, uint32(b)))
	Bq = bi5
	goto dP
uc:
	alK = p3
ui:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j9 = alK - 1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(j9))))
	if lf&192 == 128 {
		alK = j9
		goto ui
	}
	if uint32(lf) < 192 {
		oT = j9
		oU = lf
		goto ar
	}
	biU = int32(*(*uint8)(unsafe.Add(a, uint32(j9+1))))
	w7 = biU & 63
	if lf&32 == 0 {
		goto uj
	}
	if lf&16 == 0 {
		goto uk
	}
	if lf&8 == 0 {
		goto ul
	}
	alM = 4
	biY = int32(*(*uint8)(unsafe.Add(a, uint32(j9+alM))))
	LM = 63
	alN = biY & LM
	biZ = int32(*(*uint8)(unsafe.Add(a, uint32(j9+3))))
	alO = biZ & LM
	bi0 = int32(*(*uint8)(unsafe.Add(a, uint32(j9+2))))
	alP = bi0 & LM
	if lf&alM == 0 {
		goto um
	}
	bi1 = int32(*(*uint8)(unsafe.Add(a, uint32(j9+5))))
	oT = j9
	oU = bi1&63 | (lf<<30&1073741824 | w7<<24 | alP<<18 | alO<<12 | alN<<6)
	goto ar
uj:
	oT = j9
	oU = lf<<6&1984 | w7
	goto ar
uk:
	biV = int32(*(*uint8)(unsafe.Add(a, uint32(j9+2))))
	oT = j9
	oU = biV&63 | (lf<<12&61440 | w7<<6)
	goto ar
ul:
	biW = int32(*(*uint8)(unsafe.Add(a, uint32(j9+3))))
	alL = 63
	biX = int32(*(*uint8)(unsafe.Add(a, uint32(j9+2))))
	oT = j9
	oU = biW&alL | (lf<<18&1835008 | w7<<12 | biX&alL<<6)
	goto ar
um:
	oT = j9
	oU = lf<<24&50331648 | w7<<18 | alP<<12 | alO<<6 | alN
	goto ar
fW:
	alZ = alY
	goto uh
T:
	*(*int32)(unsafe.Add(a, uint32(ag))) = p4
	alY = 1
	goto fW
ud:
	alR = 1
	switch oU - 10 {
	case 0:
	default:
		alY = 0
		goto fW
	case 3:
		p4 = alR
		goto T
	}
	if uint32(oT) <= uint32(sJ) {
		p4 = alR
		goto T
	}
	alS = 1
	bi3 = int32(*(*uint8)(unsafe.Add(a, uint32(oT-alS))))
	if bi3 == 13 {
		goto un
	}
	alT = alS
uo:
	p4 = alT
	goto T
un:
	alT = 2
	goto uo
uf:
	p4 = 3
	goto T
ug:
	if af != 0 {
		goto up
	}
	alX = 1
uq:
	p4 = alX
	goto T
ue:
	if uint32(oT) <= uint32(sJ) {
		p4 = alU
		goto T
	}
	alV = 1
	bi4 = int32(*(*uint8)(unsafe.Add(a, uint32(oT-alV))))
	if bi4 == 13 {
		goto ur
	}
	alW = alV
us:
	p4 = alW
	goto T
ur:
	alW = 2
	goto us
up:
	alX = 2
	goto uq
rq:
	al2 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = al2
	if al1 != al2 {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	bje = *(*int32)(unsafe.Add(a, uint32(b)))
	al3 = bje
	goto rr
fH:
	amj = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if amj != 0 {
		goto ut
	}
uu:
	bjB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bjB + 1
	goto d
ro:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	if base.B2i32(af == 0)|base.B2i32(uint32(m1) < 192) != 0 {
		pA = m1
		goto be
	}
	bjf = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+1)))
	w8 = bjf & 63
	if m1&32 == 0 {
		goto uv
	}
	if m1&16 == 0 {
		goto uw
	}
	if m1&8 == 0 {
		goto ux
	}
	bjj = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+4)))
	LO = 63
	al6 = bjj & LO
	bjk = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+3)))
	al7 = bjk & LO
	bjl = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+2)))
	al8 = bjl & LO
	if m1&4 == 0 {
		goto uy
	}
	bjm = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+5)))
	pA = bjm&63 | (m1<<30&1073741824 | w8<<24 | al8<<18 | al7<<12 | al6<<6)
be:
	if al4 == 2 {
		goto uz
	}
	amb = 1
	switch pA - 10 {
	case 0, 1, 2:
		p5 = amb
		goto U
	case 3:
		goto uA
	default:
	}
	if uint32(pA-8232) < 2 {
		goto uB
	}
	if pA == 133 {
		goto uC
	}
	amf = 0
uD:
	if amf == 0 {
		goto cR
	}
	bjp = *(*int32)(unsafe.Add(a, uint32(ag)))
	bjq = *(*int32)(unsafe.Add(a, uint32(W)))
	bjr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LQ = bjr
	LR = bjq
	LS = bjp
	goto fI
uv:
	pA = m1<<6&1984 | w8
	goto be
uw:
	bjg = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+2)))
	pA = bjg&63 | (m1<<12&61440 | w8<<6)
	goto be
ux:
	bjh = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+3)))
	al5 = 63
	bji = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+2)))
	pA = bjh&al5 | (m1<<18&1835008 | w8<<12 | bji&al5<<6)
	goto be
uy:
	pA = m1<<24&50331648 | w8<<18 | al8<<12 | al7<<6 | al6
	goto be
fX:
	amf = ame
	goto uD
U:
	*(*int32)(unsafe.Add(a, uint32(ag))) = p5
	ame = 1
	goto fX
uz:
	al9 = 1
	switch pA - 10 {
	case 0:
		p5 = al9
		goto U
	default:
		ame = 0
		goto fX
	case 3:
	}
	if uint32(sK-1) <= uint32(iT) {
		p5 = al9
		goto U
	}
	bjn = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+1)))
	if bjn == 10 {
		goto uE
	}
	ama = 1
uF:
	p5 = ama
	goto U
uE:
	ama = 2
	goto uF
uB:
	p5 = 3
	goto U
uC:
	if af != 0 {
		goto uG
	}
	amd = 1
uH:
	p5 = amd
	goto U
uA:
	if uint32(sK-1) <= uint32(iT) {
		p5 = amb
		goto U
	}
	bjo = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+1)))
	if bjo == 10 {
		goto uI
	}
	amc = 1
uJ:
	p5 = amc
	goto U
uI:
	amc = 2
	goto uJ
uG:
	amd = 2
	goto uH
rp:
	LQ = iT
	LR = sK
	LS = 1
	goto fI
ut:
	amk = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = amk
	if amj != amk {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto uu
q6:
	aml = ar
	goto q7
cQ:
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = 1
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = 0
	cC = af
	cD = e
	cE = BG
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
ra:
	bjP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	amo = bjP << 2
	if amo != 0 {
		goto uK
	}
uL:
	bjQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(sM)+84)) = bjQ
	bjR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(sM)+64)) = bjR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - sM
	BG = Br
	goto cQ
uK:
	amp = 88
	base.MemoryCopy(m, sM+amp, b+amp, amo)
	goto uL
cW:
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = BF
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = 0
	cC = af
	cD = e
	cE = oV
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
rg:
	bkT = int32(*(*uint8)(unsafe.Add(a, uint32(sL)+4)))
	bkU = int32(*(*uint8)(unsafe.Add(a, uint32(sL)+3)))
	BC = bkT | bkU<<8
	bkV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if BC == bkV {
		goto uM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = BC
	am7 = b + 88
	am8 = BC << 1
	am9 = 2
	ana = am8 - am9
	bk1 = *(*int32)(unsafe.Add(a, uint32(km)+56))
	bk2 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(am7+ana<<(uint(am9)%32)))) = bk1 - bk2
	bk3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk4 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(am7+BC<<3-4))) = bk3 - bk4
	bk5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(ana) < uint32(bk5) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am8
	goto af
re:
	Bt = m.G0
	ka = Bt + -64
	LU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kb = *(*int32)(unsafe.Add(a, uint32(km)+56))
	if uint32(LU) <= uint32(kb) {
		goto fY
	}
	amx = 1
	amy = kb + amx
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(kb))))
	if base.B2i32(af == 0)|base.B2i32(uint32(m2) < 192) != 0 {
		sO = m2
		re = amy
		goto bf
	}
	if m2&32 == 0 {
		goto uN
	}
	bkk = int32(*(*uint8)(unsafe.Add(a, uint32(amy))))
	Bu = bkk & 63
	if m2&16 == 0 {
		goto uO
	}
	if m2&8 == 0 {
		goto uP
	}
	bko = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+4)))
	LV = 63
	amA = bko & LV
	bkp = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+3)))
	amB = bkp & LV
	bkq = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+2)))
	amC = bkq & LV
	if m2&4 == 0 {
		goto uQ
	}
	bkr = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+5)))
	amD = 6
	sO = bkr&63 | (m2<<30&1073741824 | Bu<<24 | amC<<18 | amB<<12 | amA<<(uint(amD)%32))
	re = kb + amD
bf:
	if uint32(LU) <= uint32(re) {
		BB = amx
		goto cX
	}
	Bv = 0
uR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Bv == 24 {
		goto uS
	}
	*(*int32)(unsafe.Add(a, uint32(Bt+-32+Bv))) = 0
	Bv = Bv + 4
	goto uR
rc:
	bkg = int32(*(*uint8)(unsafe.Add(a, uint32(rd)+3)))
	if bkg != 126 {
		BG = oV
		goto cQ
	}
	bkh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bki = *(*int32)(unsafe.Add(a, uint32(km)+56))
	if bkh == bki {
		BG = oV
		goto cQ
	}
	BF = 0
	goto cW
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - km
	bkc = *(*int32)(unsafe.Add(a, uint32(km)))
	Bs = bkc
uT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bkd = int32(*(*uint8)(unsafe.Add(a, uint32(Bs)+2)))
	bke = int32(*(*uint8)(unsafe.Add(a, uint32(Bs)+1)))
	LT = bkd + (Bs + bke<<8)
	bkf = int32(*(*uint8)(unsafe.Add(a, uint32(LT))))
	if bkf != 120 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = LT
	Bs = LT
	goto uT
dN:
	amw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bka = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(bka) < uint32(amw) {
		goto uU
	}
uV:
	bkb = *(*int32)(unsafe.Add(a, uint32(km)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bkb
	goto fG
rb:
	bj7 = int32(*(*uint8)(unsafe.Add(a, uint32(rd)+3)))
	if bj7 != 126 {
		goto dN
	}
	bj8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj9 = *(*int32)(unsafe.Add(a, uint32(km)+56))
	if bj8 != bj9 {
		BF = 0
		goto cW
	}
	goto dN
dO:
	amv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj5 = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(bj5) < uint32(amv) {
		goto uW
	}
uX:
	bj6 = *(*int32)(unsafe.Add(a, uint32(km)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj6
	goto af
rd:
	bj2 = int32(*(*uint8)(unsafe.Add(a, uint32(rd)+3)))
	if bj2 != 126 {
		goto dO
	}
	bj3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj4 = *(*int32)(unsafe.Add(a, uint32(km)+56))
	if bj3 != bj4 {
		BF = 0
		goto cW
	}
	goto dO
rf:
	bjT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bjT != 0 {
		goto af
	}
	bjU = int32(*(*uint8)(unsafe.Add(a, uint32(av)+3)))
	if bjU != 0 {
		goto af
	}
	amr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if amr == -1 {
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	}
	bjV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ams = bjV + amr
	sN = ams + ai
	bjW = *(*int32)(unsafe.Add(a, uint32(sN)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bjW
	bjX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	amt = bjX << 2
	if amt != 0 {
		goto uY
	}
uZ:
	bjY = *(*int32)(unsafe.Add(a, uint32(sN)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bjY
	bjZ = *(*int32)(unsafe.Add(a, uint32(sN)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bjZ
	bj0 = *(*int32)(unsafe.Add(a, uint32(sN)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj0
	bj1 = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj1 + 3
	ar = 0
	ay = ams
	goto d
uY:
	amu = 88
	base.MemoryCopy(m, b+amu, sN+amu, amt)
	goto uZ
uW:
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = amv
	goto uX
uU:
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = amw
	goto uV
fZ:
	if am4 != 0 {
		goto af
	}
	BF = 0
	goto cW
cX:
	am4 = BB
	goto fZ
fY:
	BB = 1
	goto cX
uN:
	bkj = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+1)))
	sO = m2<<6&1984 | bkj&63
	re = kb + 2
	goto bf
uO:
	bkl = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+2)))
	sO = bkl&63 | (m2<<12&61440 | Bu<<6)
	re = kb + 3
	goto bf
uP:
	bkm = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+3)))
	amz = 63
	bkn = int32(*(*uint8)(unsafe.Add(a, uint32(kb)+2)))
	sO = bkm&amz | (m2<<18&1835008 | Bu<<12 | bkn&amz<<6)
	re = kb + 4
	goto bf
uQ:
	sO = m2<<24&50331648 | Bu<<18 | amC<<12 | amB<<6 | amA
	re = kb + 5
	goto bf
u0:
	am4 = 0
	goto fZ
uS:
	amE = ka | 12
	rf = 0
	iZ = re
	p6 = sO
	Bw = 0
f0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bks = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p6)>>6)&67108862)+uint32(_consts[1]))))
	bkt = int32(*(*uint16)(unsafe.Add(a, uint32(bks<<8+11004208+p6&127<<1))))
	LW = bkt * 12
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(LW)+uint32(_consts[21]))))
	if p7 == 68 {
		goto bg
	}
	amF = base.B2i32(p7 == 69) | base.B2i32(p7 == 84)
	bku = int32(*(*uint16)(unsafe.Add(a, uint32(LW)+uint32(_consts[22]))))
	amG = bku & 1023
	if amF&base.B2i32(amG == 0) != 0 {
		m3 = Bw
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(amE))) = 0
	amH = 0
	*(*int32)(unsafe.Add(a, uint32(amE)+8)) = amH
	amI = amG << 2
	bW5 = *(*int64)(unsafe.Add(a, uint32(amI)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(ka))) = bW5
	bkv = *(*int32)(unsafe.Add(a, uint32(amI)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(ka)+8)) = bkv
	if amF == amH {
		goto u1
	}
u2:
	switch Bw - 1 {
	case 0:
		goto u3
	case 1:
		goto u4
	case 2:
		goto u5
	case 3:
		goto u6
	case 4:
		goto u7
	default:
	}
	LX = (p7 - 18) & 255
	if base.B2i32(uint32(LX) <= 5)&(int32(base.Ui32(int32(61))>>(uint(LX)%32))&1) != 0 {
		goto u8
	}
	bW6 = *(*int64)(unsafe.Add(a, uint32(ka)+16))
	*(*int64)(unsafe.Add(a, uint32(ka)+48)) = bW6
	bW7 = *(*int64)(unsafe.Add(a, uint32(ka)+8))
	*(*int64)(unsafe.Add(a, uint32(ka)+40)) = bW7
	bW8 = *(*int64)(unsafe.Add(a, uint32(ka)))
	*(*int64)(unsafe.Add(a, uint32(ka)+32)) = bW8
u9:
	m3 = 1
I:
	bkG = int32(*(*uint8)(unsafe.Add(a, uint32(LW)+uint32(_consts[19]))))
	if bkG != 13 {
		goto va
	}
	bkH = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(p6) <= uint32(bkH) {
		L3 = 1
		goto f1
	}
	bkI = *(*int32)(unsafe.Add(a, _consts[26]))
	xa = bkI
	By = 1
vb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if xa <= By+1 {
		L3 = xa
		goto f1
	}
	L0 = int32(uint32(xa+By) >> 1)
	L2 = *(*int32)(unsafe.Add(a, uint32(L0<<2)+uint32(_consts[26])))
	bkJ = base.B2i32(uint32(L2) < uint32(p6))
	if uint32(L2) < uint32(p6) {
		goto vc
	}
	amO = L0
vd:
	if uint32(L2) < uint32(p6) {
		goto ve
	}
	amP = By
vf:
	xa = amO
	By = amP
	goto vb
bg:
	goto u0
u1:
	amJ = ka + int32(uint32(p7)>>3)&28
	bkw = *(*int32)(unsafe.Add(a, uint32(amJ)))
	*(*int32)(unsafe.Add(a, uint32(amJ))) = int32(int64(bkw) | int64(int32(1)<<(uint(p7)%32)))
	goto u2
vg:
	bkF = *(*int32)(unsafe.Add(a, uint32(LZ<<2)+uint32(_consts[27])))
	m3 = bkF
	goto I
u8:
	bkE = *(*int32)(unsafe.Add(a, uint32(LX<<2)+uint32(_consts[27])))
	m3 = bkE
	goto I
u3:
	amL = 0
	Bx = amL
vh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	amM = Bx + 4
	if amM == 28 {
		BB = amL
		goto cX
	}
	bkA = *(*int32)(unsafe.Add(a, uint32(Bx+ka)))
	bkB = *(*int32)(unsafe.Add(a, uint32(Bt+-32+Bx)))
	if bkA&bkB == 0 {
		Bx = amM
		goto vh
	}
	LZ = (p7 - 18) & 255
	if base.B2i32(uint32(LZ) <= 5)&(int32(base.Ui32(int32(61))>>(uint(LZ)%32))&1) != 0 {
		goto vg
	}
	w9 = 0
vi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w9 == 24 {
		goto u9
	}
	amN = Bt + -32 + w9
	bkC = *(*int32)(unsafe.Add(a, uint32(amN)))
	bkD = *(*int32)(unsafe.Add(a, uint32(w9+ka)))
	*(*int32)(unsafe.Add(a, uint32(amN))) = bkC & bkD
	w9 = w9 + 4
	goto vi
u7:
	bkz = int32(*(*uint8)(unsafe.Add(a, uint32(ka)+2)))
	if bkz&132 == 0 {
		goto bg
	}
	m3 = 5
	goto I
u6:
	bky = int32(*(*uint8)(unsafe.Add(a, uint32(ka)+2)))
	if bky&192 == 0 {
		goto bg
	}
	m3 = 4
	goto I
f2:
	m3 = 3
	goto I
u5:
	bkx = int32(*(*uint8)(unsafe.Add(a, uint32(ka)+2)))
	if bkx&176 == 0 {
		goto bg
	}
	goto f2
u4:
	if p7 == 23 {
		m3 = 2
		goto I
	}
	LY = *(*int32)(unsafe.Add(a, uint32(ka)))
	amK = int32(uint32(LY)>>22)&1 | int32(uint32(LY)>>19)&6 | int32(uint32(LY)>>15)&8
	switch amK {
	case 0:
		BB = amK
		goto cX
	case 1:
		m3 = 4
		goto I
	default:
	case 6:
		goto f2
	}
	m3 = 2
	goto I
dU:
	if uint32(LU) <= uint32(iZ) {
		goto fY
	}
	amQ = iZ + 1
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(iZ))))
	if base.B2i32(af == 0)|base.B2i32(uint32(m4) < 192) != 0 {
		rf = Bz
		iZ = amQ
		p6 = m4
		Bw = m3
		goto f0
	}
	if m4&32 != 0 {
		goto vj
	}
	bkS = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+1)))
	am2 = m4<<6&1984 | bkS&63
	am3 = iZ + 2
vk:
	rf = Bz
	iZ = am3
	p6 = am2
	Bw = m3
	goto f0
va:
	Bz = rf
	goto dU
f1:
	if rf != 0 {
		goto vl
	}
	L5 = L3
vm:
	if rf == 0 {
		Bz = L5
		goto dU
	}
	if rf != L3 {
		goto bg
	}
	Bz = L5
	goto dU
vc:
	amO = xa
	goto vd
ve:
	amP = L0
	goto vf
vl:
	L5 = rf
	goto vm
vj:
	bkK = int32(*(*uint8)(unsafe.Add(a, uint32(amQ))))
	BA = bkK & 63
	if m4&16 != 0 {
		goto vn
	}
	bkR = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+2)))
	am0 = bkR&63 | (m4<<12&61440 | BA<<6)
	am1 = iZ + 3
vo:
	am2 = am0
	am3 = am1
	goto vk
vn:
	if m4&8 != 0 {
		goto vp
	}
	bkP = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+3)))
	amX = 63
	bkQ = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+2)))
	amY = bkP&amX | (m4<<18&1835008 | BA<<12 | bkQ&amX<<6)
	amZ = iZ + 4
vq:
	am0 = amY
	am1 = amZ
	goto vo
vp:
	bkL = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+4)))
	L7 = 63
	amR = bkL & L7
	bkM = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+3)))
	amS = bkM & L7
	bkN = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+2)))
	amT = bkN & L7
	if m4&4 != 0 {
		goto vr
	}
	amV = m4<<24&50331648 | BA<<18 | amT<<12 | amS<<6 | amR
	amW = iZ + 5
vs:
	amY = amV
	amZ = amW
	goto vq
vr:
	bkO = int32(*(*uint8)(unsafe.Add(a, uint32(iZ)+5)))
	amU = 6
	amV = bkO&63 | (m4<<30&1073741824 | BA<<24 | amT<<18 | amS<<12 | amR<<(uint(amU)%32))
	amW = iZ + amU
	goto vs
uM:
	xb = oV + ai
	bkW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	am5 = bkW << 2
	if am5 != 0 {
		goto vt
	}
vu:
	bkX = *(*int32)(unsafe.Add(a, uint32(xb)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bkX
	bkY = *(*int32)(unsafe.Add(a, uint32(xb)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bkY
	bkZ = *(*int32)(unsafe.Add(a, uint32(xb)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bkZ
	bk0 = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk0 + 3
	ar = 0
	ay = oV
	goto d
vt:
	am6 = 88
	base.MemoryCopy(m, b+am6, xb+am6, am5)
	goto vu
rh:
	if aj != 0 {
		goto vv
	}
vw:
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = -998
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = 0
	cC = af
	cD = e
	cE = oV
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
vv:
	anb = 56
	base.MemoryCopy(m, km+anb, b+anb, aj)
	goto vw
ri:
	bk7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bk8 = *(*int32)(unsafe.Add(a, uint32(km)+56))
	if bk7 == bk8 {
		RG = h
		RH = ae
		RI = i
		RJ = j
		RK = k
		RL = f
		RM = l
		RN = BD
		Ex = b
		RO = ah
		RP = g
		RQ = W
		RR = X
		RS = Y
		RT = Z
		RU = aa
		RV = n
		RW = ad
		RX = o
		RY = p
		RZ = ag
		R0 = q
		R1 = L9
		R2 = af
		R3 = e
		R4 = oV
		R5 = r
		R6 = s
		R7 = au
		R8 = t
		R9 = u
		Sa = v
		Sb = w
		Sc = ai
		Sd = x
		Se = y
		Sf = z
		Sg = A
		Sh = B
		Si = C
		Sj = D
		Sk = E
		Sl = F
		Sm = aj
		Sn = G
		So = H
		Sp = as
		Sq = at
		Sr = I
		Ss = J
		St = K
		Su = L
		Sv = N
		Sw = ak
		Sx = al
		Sy = aq
		Sz = am
		SA = O
		SB = P
		SC = Q
		SD = R
		SE = S
		SF = T
		SG = U
		SH = V
		SI = an
		SJ = ao
		SK = ap
		goto dG
	}
	goto rj
rk:
	anc = BD + 3
	goto rl
rm:
	and = 6
	goto rn
qY:
	Mc = BI
	xc = 0
vx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(BJ) <= uint32(xc) {
		t2 = h
		t3 = ae
		t4 = i
		t5 = j
		t6 = k
		t7 = f
		t8 = l
		r8 = b
		t9 = g
		ua = W
		ub = X
		uc = Y
		ud = Z
		ue = aa
		uf = n
		ug = ad
		uh = o
		ui = p
		uj = ag
		uk = q
		ul = ar
		um = af
		un = e
		uo = r
		up = s
		uq = au
		ur = t
		us = u
		ut = v
		uu = w
		uv = ai
		uw = x
		ux = y
		uy = z
		uz = A
		uA = B
		uB = C
		uC = D
		uD = E
		uE = F
		uF = aj
		uG = G
		uH = H
		uI = as
		uJ = at
		uK = I
		uL = J
		uM = K
		uN = L
		uO = N
		uP = ak
		uQ = al
		uR = aq
		uS = am
		uT = O
		uU = P
		uV = Q
		uW = R
		uX = S
		uY = T
		uZ = U
		u0 = V
		u1 = an
		u2 = ao
		u3 = ap
		goto am
	}
	blh = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if blh != Mc {
		goto vy
	}
	if uint32(xc) < uint32(Mb) {
		ew = ae
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = xc
	t2 = h
	t3 = ae
	t4 = i
	t5 = j
	t6 = k
	t7 = f
	t8 = l
	r8 = b
	t9 = g
	ua = W
	ub = X
	uc = Y
	ud = Z
	ue = aa
	uf = n
	ug = ad
	uh = o
	ui = p
	uj = ag
	uk = q
	ul = ar
	um = af
	un = e
	uo = r
	up = s
	uq = au
	ur = t
	us = u
	ut = v
	uu = w
	uv = ai
	uw = x
	ux = y
	uy = z
	uz = A
	uA = B
	uB = C
	uC = D
	uD = E
	uE = F
	uF = aj
	uG = G
	uH = H
	uI = as
	uJ = at
	uK = I
	uL = J
	uM = K
	uN = L
	uO = N
	uP = ak
	uQ = al
	uR = aq
	uS = am
	uT = O
	uU = P
	uV = Q
	uW = R
	uX = S
	uY = T
	uZ = U
	u0 = V
	u1 = an
	u2 = ao
	u3 = ap
	goto am
vy:
	BK = Mc - 1
vz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BK
	bli = int32(*(*int8)(unsafe.Add(a, uint32(BK))))
	anf = BK - 1
	if bli < -64 {
		BK = anf
		goto vz
	}
	ang = 1
	Mc = anf + ang
	xc = xc + ang
	goto vx
qZ:
	Md = anh
	goto q0
q1:
	xd = 65535
	goto q2
q3:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = xd
	anj = xd
	goto q4
qU:
	Mf = Me
vA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Mf == 0 {
		Mh = Mg
		goto qV
	}
	blm = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if uint32(Mg) <= uint32(blm) {
		ew = ae
		goto k
	}
	ank = 1
	BL = Mg - ank
vB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BL
	bln = int32(*(*int8)(unsafe.Add(a, uint32(BL))))
	if bln < -64 {
		BL = BL - 1
		goto vB
	}
	Mf = Mf - ank
	goto vA
qW:
	*(*int32)(unsafe.Add(a, uint32(Z))) = Mh
	blq = *(*int32)(unsafe.Add(a, uint32(b)))
	ann = blq
	goto qX
qK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Mi - 3
	goto qL
qM:
	m.StepsLeft = c - 1
	Mj = Fn12165(m, b, g, e+12)
	a = m.M
	c = m.StepsLeft
	blu = m.ExcPending
	if blu != 0 {
		goto ad
	}
	if 0 < Mj {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	if !(Mj < 0) {
		blv = *(*int32)(unsafe.Add(a, uint32(b)))
		blw = *(*int32)(unsafe.Add(a, uint32(e)+12))
		Mk = blv + blw
		*(*int32)(unsafe.Add(a, uint32(b))) = Mk
		blx = *(*int32)(unsafe.Add(a, uint32(b)+12))
		bly = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = blx - bly
		blz = int32(*(*uint8)(unsafe.Add(a, uint32(Mk))))
		iH = Mk
		Ml = blz
		goto qN
	}
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = Mj
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
qS:
	anB = 1
	goto qT
qP:
	blN = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+4)))
	blO = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+3)))
	anw = 8
	blP = *(*int32)(unsafe.Add(a, uint32(g)+68))
	anx = int32(*(*uint16)(unsafe.Add(a, uint32(g)+66)))
	blQ = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+2)))
	blR = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+1)))
	Mn = blN | blO<<(uint(anw)%32)
	BO = blP + anx*(blQ|blR<<(uint(anw)%32))
vC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Mn <= 0 {
		ly = h
		lz = ae
		lA = i
		lB = j
		lC = k
		lD = f
		lE = l
		ky = b
		lF = ah
		lG = g
		lH = W
		lI = X
		lJ = Y
		lK = Z
		lL = aa
		lM = n
		lN = ad
		lO = o
		lP = p
		lQ = ag
		lR = q
		lS = ar
		lT = af
		lU = e
		lV = ay
		lW = r
		lX = s
		lY = au
		lZ = t
		l7 = u
		l8 = v
		l9 = w
		ma = ai
		mb = x
		mc = y
		md = z
		me = A
		mf = B
		mg = C
		mh = D
		mi = E
		mj = F
		mk = aj
		ml = G
		mm = H
		mn = as
		mo = at
		mp = I
		mq = J
		mr = K
		ms = L
		mt = N
		mu = ak
		mv = al
		mw = aq
		mx = am
		my = O
		mz = P
		mA = Q
		mB = R
		mC = S
		mD = T
		mE = U
		mF = V
		mG = an
		mH = ao
		mI = ap
		goto D
	}
	anz = 1
	blS = int32(*(*uint8)(unsafe.Add(a, uint32(BO+anz))))
	blT = int32(*(*uint8)(unsafe.Add(a, uint32(BO))))
	anA = blS<<(uint(anz)%32) | blT<<9 - 2
	blU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(blU) <= uint32(anA) {
		goto f3
	}
	blV = *(*int32)(unsafe.Add(a, uint32(b+88+anA<<2)))
	if blV == -1 {
		goto f3
	}
	u4 = h
	u5 = ae
	u6 = i
	u7 = j
	u8 = k
	u9 = f
	va = l
	vb = iH
	vc = b
	vd = 146
	ve = ah
	vf = g
	vg = W
	vh = X
	vi = Y
	vj = Z
	vk = aa
	vl = n
	vm = ad
	vn = o
	vo = p
	vp = ag
	vq = q
	vr = ar
	vs = af
	vt = e
	vu = ay
	vv = r
	vw = s
	vx = au
	vy = t
	vz = u
	vA = v
	vB = w
	vC = ai
	vD = x
	vE = y
	vF = z
	vG = A
	vH = B
	vI = C
	vJ = D
	vK = E
	vL = F
	vM = aj
	vN = G
	vO = H
	vP = as
	vQ = at
	vR = I
	vS = J
	vT = K
	vU = L
	vV = N
	vW = ak
	vX = al
	vY = aq
	vZ = am
	v0 = O
	v1 = P
	v2 = Q
	v3 = R
	v4 = S
	v5 = T
	v6 = U
	v7 = V
	v8 = an
	v9 = ao
	wa = ap
	goto al
qO:
	blJ = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+2)))
	blK = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+1)))
	anv = blJ<<1 | blK<<9 - 2
	blL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(blL) <= uint32(anv) {
		ly = h
		lz = ae
		lA = i
		lB = j
		lC = k
		lD = f
		lE = l
		ky = b
		lF = ah
		lG = g
		lH = W
		lI = X
		lJ = Y
		lK = Z
		lL = aa
		lM = n
		lN = ad
		lO = o
		lP = p
		lQ = ag
		lR = q
		lS = ar
		lT = af
		lU = e
		lV = ay
		lW = r
		lX = s
		lY = au
		lZ = t
		l7 = u
		l8 = v
		l9 = w
		ma = ai
		mb = x
		mc = y
		md = z
		me = A
		mf = B
		mg = C
		mh = D
		mi = E
		mj = F
		mk = aj
		ml = G
		mm = H
		mn = as
		mo = at
		mp = I
		mq = J
		mr = K
		ms = L
		mt = N
		mu = ak
		mv = al
		mw = aq
		mx = am
		my = O
		mz = P
		mA = Q
		mB = R
		mC = S
		mD = T
		mE = U
		mF = V
		mG = an
		mH = ao
		mI = ap
		goto D
	}
	blM = *(*int32)(unsafe.Add(a, uint32(b+anv<<2)+88))
	if blM == -1 {
		ly = h
		lz = ae
		lA = i
		lB = j
		lC = k
		lD = f
		lE = l
		ky = b
		lF = ah
		lG = g
		lH = W
		lI = X
		lJ = Y
		lK = Z
		lL = aa
		lM = n
		lN = ad
		lO = o
		lP = p
		lQ = ag
		lR = q
		lS = ar
		lT = af
		lU = e
		lV = ay
		lW = r
		lX = s
		lY = au
		lZ = t
		l7 = u
		l8 = v
		l9 = w
		ma = ai
		mb = x
		mc = y
		md = z
		me = A
		mf = B
		mg = C
		mh = D
		mi = E
		mj = F
		mk = aj
		ml = G
		mm = H
		mn = as
		mo = at
		mp = I
		mq = J
		mr = K
		ms = L
		mt = N
		mu = ak
		mv = al
		mw = aq
		mx = am
		my = O
		mz = P
		mA = Q
		mB = R
		mC = S
		mD = T
		mE = U
		mF = V
		mG = an
		mH = ao
		mI = ap
		goto D
	}
	u4 = h
	u5 = ae
	u6 = i
	u7 = j
	u8 = k
	u9 = f
	va = l
	vb = iH
	vc = b
	vd = 145
	ve = ah
	vf = g
	vg = W
	vh = X
	vi = Y
	vj = Z
	vk = aa
	vl = n
	vm = ad
	vn = o
	vo = p
	vp = ag
	vq = q
	vr = ar
	vs = af
	vt = e
	vu = ay
	vv = r
	vw = s
	vx = au
	vy = t
	vz = u
	vA = v
	vB = w
	vC = ai
	vD = x
	vE = y
	vF = z
	vG = A
	vH = B
	vI = C
	vJ = D
	vK = E
	vL = F
	vM = aj
	vN = G
	vO = H
	vP = as
	vQ = at
	vR = I
	vS = J
	vT = K
	vU = L
	vV = N
	vW = ak
	vX = al
	vY = aq
	vZ = am
	v0 = O
	v1 = P
	v2 = Q
	v3 = R
	v4 = S
	v5 = T
	v6 = U
	v7 = V
	v8 = an
	v9 = ao
	wa = ap
	goto al
qR:
	ans = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ans == -1 {
		ly = h
		lz = ae
		lA = i
		lB = j
		lC = k
		lD = f
		lE = l
		ky = b
		lF = ah
		lG = g
		lH = W
		lI = X
		lJ = Y
		lK = Z
		lL = aa
		lM = n
		lN = ad
		lO = o
		lP = p
		lQ = ag
		lR = q
		lS = ar
		lT = af
		lU = e
		lV = ay
		lW = r
		lX = s
		lY = au
		lZ = t
		l7 = u
		l8 = v
		l9 = w
		ma = ai
		mb = x
		mc = y
		md = z
		me = A
		mf = B
		mg = C
		mh = D
		mi = E
		mj = F
		mk = aj
		ml = G
		mm = H
		mn = as
		mo = at
		mp = I
		mq = J
		mr = K
		ms = L
		mt = N
		mu = ak
		mv = al
		mw = aq
		mx = am
		my = O
		mz = P
		mA = Q
		mB = R
		mC = S
		mD = T
		mE = U
		mF = V
		mG = an
		mH = ao
		mI = ap
		goto D
	}
	blC = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+4)))
	blD = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+3)))
	ant = 8
	blE = *(*int32)(unsafe.Add(a, uint32(g)+68))
	anu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+66)))
	blF = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+2)))
	blG = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+1)))
	Mm = blC | blD<<(uint(ant)%32)
	BN = blE + anu*(blF|blG<<(uint(ant)%32))
vD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Mm <= 0 {
		ly = h
		lz = ae
		lA = i
		lB = j
		lC = k
		lD = f
		lE = l
		ky = b
		lF = ah
		lG = g
		lH = W
		lI = X
		lJ = Y
		lK = Z
		lL = aa
		lM = n
		lN = ad
		lO = o
		lP = p
		lQ = ag
		lR = q
		lS = ar
		lT = af
		lU = e
		lV = ay
		lW = r
		lX = s
		lY = au
		lZ = t
		l7 = u
		l8 = v
		l9 = w
		ma = ai
		mb = x
		mc = y
		md = z
		me = A
		mf = B
		mg = C
		mh = D
		mi = E
		mj = F
		mk = aj
		ml = G
		mm = H
		mn = as
		mo = at
		mp = I
		mq = J
		mr = K
		ms = L
		mt = N
		mu = ak
		mv = al
		mw = aq
		mx = am
		my = O
		mz = P
		mA = Q
		mB = R
		mC = S
		mD = T
		mE = U
		mF = V
		mG = an
		mH = ao
		mI = ap
		goto D
	}
	blH = int32(*(*uint8)(unsafe.Add(a, uint32(BN+1))))
	blI = int32(*(*uint8)(unsafe.Add(a, uint32(BN))))
	if ans == blH|blI<<8 {
		goto vE
	}
	Mm = Mm - 1
	BN = BN + anu
	goto vD
qQ:
	anq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if anq == -1 {
		ly = h
		lz = ae
		lA = i
		lB = j
		lC = k
		lD = f
		lE = l
		ky = b
		lF = ah
		lG = g
		lH = W
		lI = X
		lJ = Y
		lK = Z
		lL = aa
		lM = n
		lN = ad
		lO = o
		lP = p
		lQ = ag
		lR = q
		lS = ar
		lT = af
		lU = e
		lV = ay
		lW = r
		lX = s
		lY = au
		lZ = t
		l7 = u
		l8 = v
		l9 = w
		ma = ai
		mb = x
		mc = y
		md = z
		me = A
		mf = B
		mg = C
		mh = D
		mi = E
		mj = F
		mk = aj
		ml = G
		mm = H
		mn = as
		mo = at
		mp = I
		mq = J
		mr = K
		ms = L
		mt = N
		mu = ak
		mv = al
		mw = aq
		mx = am
		my = O
		mz = P
		mA = Q
		mB = R
		mC = S
		mD = T
		mE = U
		mF = V
		mG = an
		mH = ao
		mI = ap
		goto D
	}
	blA = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+2)))
	blB = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+1)))
	anr = blA | blB<<8
	if base.B2i32(anr == 65535)|base.B2i32(anr == anq) != 0 {
		u4 = h
		u5 = ae
		u6 = i
		u7 = j
		u8 = k
		u9 = f
		va = l
		vb = iH
		vc = b
		vd = 147
		ve = ah
		vf = g
		vg = W
		vh = X
		vi = Y
		vj = Z
		vk = aa
		vl = n
		vm = ad
		vn = o
		vo = p
		vp = ag
		vq = q
		vr = ar
		vs = af
		vt = e
		vu = ay
		vv = r
		vw = s
		vx = au
		vy = t
		vz = u
		vA = v
		vB = w
		vC = ai
		vD = x
		vE = y
		vF = z
		vG = A
		vH = B
		vI = C
		vJ = D
		vK = E
		vL = F
		vM = aj
		vN = G
		vO = H
		vP = as
		vQ = at
		vR = I
		vS = J
		vT = K
		vU = L
		vV = N
		vW = ak
		vX = al
		vY = aq
		vZ = am
		v0 = O
		v1 = P
		v2 = Q
		v3 = R
		v4 = S
		v5 = T
		v6 = U
		v7 = V
		v8 = an
		v9 = ao
		wa = ap
		goto al
	}
	ly = h
	lz = ae
	lA = i
	lB = j
	lC = k
	lD = f
	lE = l
	ky = b
	lF = ah
	lG = g
	lH = W
	lI = X
	lJ = Y
	lK = Z
	lL = aa
	lM = n
	lN = ad
	lO = o
	lP = p
	lQ = ag
	lR = q
	lS = ar
	lT = af
	lU = e
	lV = ay
	lW = r
	lX = s
	lY = au
	lZ = t
	l7 = u
	l8 = v
	l9 = w
	ma = ai
	mb = x
	mc = y
	md = z
	me = A
	mf = B
	mg = C
	mh = D
	mi = E
	mj = F
	mk = aj
	ml = G
	mm = H
	mn = as
	mo = at
	mp = I
	mq = J
	mr = K
	ms = L
	mt = N
	mu = ak
	mv = al
	mw = aq
	mx = am
	my = O
	mz = P
	mA = Q
	mB = R
	mC = S
	mD = T
	mE = U
	mF = V
	mG = an
	mH = ao
	mI = ap
	goto D
vE:
	u4 = h
	u5 = ae
	u6 = i
	u7 = j
	u8 = k
	u9 = f
	va = l
	vb = iH
	vc = b
	vd = 148
	ve = ah
	vf = g
	vg = W
	vh = X
	vi = Y
	vj = Z
	vk = aa
	vl = n
	vm = ad
	vn = o
	vo = p
	vp = ag
	vq = q
	vr = ar
	vs = af
	vt = e
	vu = ay
	vv = r
	vw = s
	vx = au
	vy = t
	vz = u
	vA = v
	vB = w
	vC = ai
	vD = x
	vE = y
	vF = z
	vG = A
	vH = B
	vI = C
	vJ = D
	vK = E
	vL = F
	vM = aj
	vN = G
	vO = H
	vP = as
	vQ = at
	vR = I
	vS = J
	vT = K
	vU = L
	vV = N
	vW = ak
	vX = al
	vY = aq
	vZ = am
	v0 = O
	v1 = P
	v2 = Q
	v3 = R
	v4 = S
	v5 = T
	v6 = U
	v7 = V
	v8 = an
	v9 = ao
	wa = ap
	goto al
f3:
	Mn = Mn - 1
	BO = BO + anx
	goto vC
qJ:
	cf = h
	cg = ae
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = Mo
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
qG:
	bl4 = int32(*(*uint8)(unsafe.Add(a, uint32(xe)+4)))
	bl5 = int32(*(*uint8)(unsafe.Add(a, uint32(xe)+3)))
	BP = bl4 | bl5<<8 | 262144
	goto qH
a6:
	bme = *(*int32)(unsafe.Add(a, uint32(g)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = BP
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = xe
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bme
	bmf = int32(*(*uint8)(unsafe.Add(a, uint32(xe))))
	aOS = h
	aOT = ae
	aOU = i
	aOV = j
	aOW = k
	aOX = f
	aOY = l
	aOZ = BP
	aO0 = xe
	aO1 = b
	aO2 = bmf
	aO3 = g
	aO4 = W
	aO5 = X
	aO6 = Y
	aO7 = Z
	aO8 = aa
	aO9 = n
	aPa = ad
	aPb = o
	aPc = p
	aPd = ag
	aPe = q
	aPf = ar
	aPg = af
	aPh = e
	aPi = r
	aPj = s
	aPk = au
	aPl = t
	aPm = u
	aPn = v
	aPo = w
	aPp = ai
	aPq = x
	aPr = y
	aPs = z
	aPt = A
	aPu = B
	aPv = C
	aPw = D
	aPx = E
	aPy = F
	aPz = aj
	aPA = G
	aPB = H
	aPC = as
	aPD = at
	aPE = I
	aPF = J
	aPG = K
	aPH = L
	aPI = N
	aPJ = ak
	aPK = al
	aPL = aq
	aPM = am
	aPN = O
	aPO = P
	aPP = Q
	aPQ = R
	aPR = S
	aPS = T
	aPT = U
	aPU = V
	aPV = an
	aPW = ao
	aPX = ap
	goto fn
qE:
	bmj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bmj != 0 {
		TR = h
		TS = ae
		TT = i
		TU = j
		TV = k
		TW = f
		TX = l
		yS = b
		wb = av
		aQ2 = ah
		TY = g
		TZ = W
		T1 = X
		T2 = Y
		T3 = Z
		T4 = aa
		T5 = n
		T6 = ad
		T7 = o
		T8 = p
		T9 = ag
		Ua = q
		Ub = ar
		Uc = af
		Ud = e
		aQ3 = ay
		Ue = r
		Uf = s
		Ug = au
		Uh = t
		Ui = u
		Uj = v
		Uk = w
		Ul = ai
		Um = x
		Un = y
		Uo = z
		Up = A
		Uq = B
		Ur = C
		Us = D
		Ut = E
		Uu = F
		Uv = aj
		Uw = G
		Ux = H
		Uy = as
		Uz = at
		UA = I
		UB = J
		UC = K
		UD = L
		UE = N
		UF = ak
		UG = al
		UH = aq
		UI = am
		UJ = O
		UK = P
		UL = Q
		UM = R
		UN = S
		UO = T
		UP = U
		UQ = V
		UR = an
		US = ao
		UT = ap
		goto fl
	}
	goto qF
qA:
	bmD = *(*int32)(unsafe.Add(a, uint32(b+88+Mu<<2)))
	if bmD != -1 {
		Mv = Mr
		m5 = Ms
		goto dJ
	}
	goto qB
f4:
	an1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bmV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if uint32(bmV) <= uint32(an1) {
		goto f5
	}
	an2 = b + an1<<2
	an3 = *(*int32)(unsafe.Add(a, uint32(an2)+88))
	if an3 == -1 {
		goto f5
	}
	bmW = *(*int32)(unsafe.Add(a, uint32(an2+92)))
	if an3 == bmW {
		ae = lg
		goto d
	}
vF:
	BY = My
	Mz = 1
vG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(Mz) <= uint32(BY) {
		goto vH
	}
	aoa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if BY == aoa {
		ae = lg
		goto d
	}
	if lg == 0 {
		goto vI
	}
	bm6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm6
	bm7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aob = b + bm7<<2
	bm8 = *(*int32)(unsafe.Add(a, uint32(aob+92)))
	bm9 = *(*int32)(unsafe.Add(a, uint32(aob+88)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm8 - bm9
	BZ = BY
	aoc = aoa
	MA = 1
vJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aoc) <= uint32(BZ) {
		goto cY
	}
	bna = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bnb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	aod = Fn12166(m, bna, bnb, b, g, e+8)
	a = m.M
	c = m.StepsLeft
	if aod == 0 {
		goto vK
	}
	if aod <= 0 {
		goto cY
	}
	aoe = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aoe == 0 {
		goto cY
	}
	bnc = *(*int32)(unsafe.Add(a, uint32(W)))
	bnd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(bnc) <= uint32(bnd) {
		goto cY
	}
	aof = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aof
	if aoe != aof {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
cY:
	if MA != 0 {
		goto vL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = BZ
	aQ7 = h
	aQ8 = lg
	aQ9 = i
	aRa = j
	aRb = k
	aRc = f
	aRd = l
	VX = b
	aRe = g
	aRf = W
	aRg = X
	aRh = Y
	aRi = Z
	aRj = aa
	aRk = n
	aRl = ad
	aRm = o
	aRn = p
	aRo = ag
	aRp = q
	aRq = ar
	aRr = af
	aRs = e
	aRt = r
	aRu = s
	aRv = au
	aRw = t
	aRx = u
	aRy = v
	aRz = w
	aRA = ai
	aRB = x
	aRC = y
	aRD = z
	aRE = A
	aRF = B
	aRG = C
	aRH = D
	aRI = E
	aRJ = F
	aRK = aj
	aRL = G
	aRM = H
	aRN = as
	aRO = at
	aRP = I
	aRQ = J
	aRR = K
	aRS = L
	aRT = N
	aRU = ak
	aRV = al
	aRW = aq
	aRX = am
	aRY = O
	aRZ = P
	aR0 = Q
	aR1 = R
	aR2 = S
	aR3 = T
	aR4 = U
	aR5 = V
	aR6 = an
	aR7 = ao
	aR8 = ap
	goto fk
qw:
	*(*int32)(unsafe.Add(a, uint32(b))) = m5 + 1
	bmS = int32(*(*uint8)(unsafe.Add(a, uint32(m5))))
	Mx = bmS << 2
	bmT = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bmT
	an0 = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an0
	bmU = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[30])))
	My = an0
	lg = bmU
	goto f4
qx:
	bmG = int32(*(*uint8)(unsafe.Add(a, uint32(m5)+2)))
	bmH = int32(*(*uint8)(unsafe.Add(a, uint32(m5)+1)))
	anR = 8
	anS = bmG | bmH<<(uint(anR)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = anS
	bmI = int32(*(*uint8)(unsafe.Add(a, uint32(m5)+4)))
	bmJ = int32(*(*uint8)(unsafe.Add(a, uint32(m5)+3)))
	Mw = bmI | bmJ<<(uint(anR)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Mw
	bmK = int32(*(*uint8)(unsafe.Add(a, uint32(m5))))
	*(*int32)(unsafe.Add(a, uint32(b))) = m5 + 5
	if Mw != 0 {
		goto vM
	}
	anT = -1
vN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = anT
	bmL = *(*int32)(unsafe.Add(a, uint32(bmK<<2)+uint32(_consts[30])))
	My = anS
	lg = bmL
	goto f4
vM:
	anT = Mw
	goto vN
qy:
	if 0 < anU {
		goto vO
	}
	anW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bmN = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(anW) < uint32(bmN) {
		ew = ae
		goto k
	}
	anX = anW
vP:
	anY = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if anY == 0 {
		ew = ae
		goto k
	}
	bmO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(anX) <= uint32(bmO) {
		goto vQ
	}
vR:
	anZ = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = anZ
	if anY == anZ {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	gA = h
	gB = i
	gC = j
	gD = k
	gE = f
	gF = l
	gG = n
	gH = o
	gI = p
	gJ = q
	gK = e
	gL = r
	gM = s
	gN = t
	gO = u
	gP = v
	gQ = w
	gR = x
	gS = y
	gT = z
	gU = A
	gV = B
	gW = C
	gX = D
	gY = E
	gZ = F
	g0 = G
	g1 = H
	g2 = I
	g3 = J
	g4 = K
	g5 = L
	g6 = N
	g7 = O
	g8 = P
	g9 = Q
	ha = R
	hb = S
	hc = T
	hd = U
	he = V
	goto o
vO:
	anV = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = anV
	anX = anV
	goto vP
vQ:
	bmP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bmP == 0 {
		ew = ae
		goto k
	}
	goto vR
f5:
	if My == 0 {
		ae = lg
		goto d
	}
	bmX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+129)))
	if bmX&2 != 0 {
		ae = lg
		goto d
	}
	goto vF
vH:
	bmY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bmZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	an4 = Fn12166(m, bmY, bmZ, b, g, e+8)
	a = m.M
	c = m.StepsLeft
	if an4 == 0 {
		bm3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
		bm4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm3 + bm4
		bm5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
		BY = bm5
		Mz = Mz + 1
		goto vG
	}
	if 0 < an4 {
		goto vS
	}
	an6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bm0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(an6) < uint32(bm0) {
		ew = lg
		goto k
	}
	an7 = an6
vT:
	an8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if an8 == 0 {
		ew = lg
		goto k
	}
	bm1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(an7) <= uint32(bm1) {
		goto vU
	}
vV:
	an9 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = an9
	if an8 == an9 {
		ew = lg
		goto k
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
vS:
	an5 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an5
	an7 = an5
	goto vT
vU:
	bm2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bm2 == 0 {
		ew = lg
		goto k
	}
	goto vV
vI:
	aR9 = h
	aSa = i
	aSb = j
	aSc = k
	aSd = f
	aSe = l
	VY = b
	aSf = 0
	aSg = g
	aSh = W
	aSi = X
	aSj = Y
	aSk = Z
	aSl = aa
	aSm = n
	aSn = ad
	aSo = o
	aSp = p
	aSq = ag
	aSr = q
	aSs = ar
	aSt = af
	aSu = e
	aSv = r
	aSw = s
	aSx = au
	aSy = t
	aSz = u
	aSA = v
	aSB = w
	aSC = ai
	aSD = x
	aSE = y
	aSF = z
	aSG = A
	aSH = B
	aSI = C
	aSJ = D
	aSK = E
	aSL = F
	aSM = aj
	aSN = G
	aSO = H
	aSP = as
	aSQ = at
	aSR = I
	aSS = J
	aST = K
	aSU = L
	aSV = N
	aSW = ak
	aSX = al
	aSY = aq
	aSZ = am
	aS0 = O
	aS1 = P
	aS2 = Q
	aS3 = R
	aS4 = S
	aS5 = T
	aS6 = U
	aS7 = V
	aS8 = an
	aS9 = ao
	aTa = ap
	goto fj
vK:
	aog = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bnf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aog + bnf
	bng = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aog == bng {
		goto vW
	}
	aoh = 0
vX:
	bnh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	BZ = BZ + 1
	aoc = bnh
	MA = aoh
	goto vJ
vL:
	bne = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = h
	DD = lg
	aA = i
	aB = j
	aC = k
	aD = f
	aE = l
	DE = b
	DF = et
	DG = ah
	aw = g
	bd = W
	be = X
	bf = Y
	bg = Z
	bh = aa
	aF = n
	bY = ad
	aG = o
	aH = p
	b1 = ag
	aI = q
	b3 = ar
	bZ = af
	ax = e
	fl = ay
	aJ = r
	aK = s
	b0 = au
	aL = t
	aM = u
	aN = v
	aO = w
	b4 = ai
	aP = x
	aQ = y
	aR = z
	aS = A
	aT = B
	aU = C
	aV = D
	aW = E
	aX = F
	b5 = aj
	aY = G
	aZ = H
	DH = bne
	DI = at
	a0 = I
	a1 = J
	a2 = K
	a3 = L
	a4 = N
	b6 = ak
	b7 = al
	b8 = aq
	b9 = am
	a5 = O
	a6 = P
	a7 = Q
	a8 = R
	a9 = S
	ba = T
	bb = U
	bc = V
	ca = an
	cb = ao
	cc = ap
	DJ = 2
	goto cL
vW:
	aoh = MA
	goto vX
m:
	dn = ev
	do = ah
	goto e
C:
	cf = h
	cg = ev
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = kZ
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
bh:
	cf = h
	cg = ev
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = 0
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
l:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if eH == eK {
		ae = ev
		goto d
	}
	if ev == 0 {
		goto vY
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	gv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= eA {
		goto vZ
	}
	if gv == 22 {
		goto v0
	}
	if ad != 0 {
		goto v1
	}
	switch gv - 6 {
	case 0:
		goto v2
	case 1:
		goto v3
	case 2:
		goto v4
	case 3:
		goto v5
	case 4:
		goto v6
	case 5:
		goto v7
	case 6:
		goto v8
	case 7, 8:
		goto v9
	default:
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	case 11:
		goto wa
	case 12:
		goto wb
	case 13:
		goto wc
	case 14:
		goto wd
	case 15:
		goto we
	}
wf:
	NI = 1
wg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(NI) {
		eA = kk
		goto l
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	buq = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(buq) <= uint32(jn) {
		goto wh
	}
	atf = jn + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atf
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nt) < 192) != 0 {
		ru = nt
		goto bi
	}
	if nt&32 == 0 {
		goto wi
	}
	buu = int32(*(*uint8)(unsafe.Add(a, uint32(atf))))
	CH = buu & 63
	if nt&16 == 0 {
		goto wj
	}
	if nt&8 == 0 {
		goto wk
	}
	buy = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+4)))
	NJ = 63
	ath = buy & NJ
	buz = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+3)))
	ati = buz & NJ
	buA = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+2)))
	atj = buA & NJ
	if nt&4 == 0 {
		goto wl
	}
	buB = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+5)))
	atk = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jn + atk
	ru = buB&63 | (nt<<30&1073741824 | CH<<24 | atj<<18 | ati<<12 | ath<<(uint(atk)%32))
bi:
	buC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ru)>>6)&33554430)+uint32(_consts[1]))))
	buD = int32(*(*uint16)(unsafe.Add(a, uint32(buC<<8+11004208+ru&127<<1))))
	atl = 12
	NK = int32(*(*uint8)(unsafe.Add(a, uint32(buD*atl)+uint32(_consts[19]))))
	if NK == atl {
		goto f6
	}
	buE = *(*int32)(unsafe.Add(a, uint32(NK<<2)+uint32(_consts[20])))
	if buE&-3 == 1 {
		goto f6
	}
	if base.B2i32(ho == 15)^base.B2i32(NK != 16) != 0 {
		goto m
	}
wm:
	NI = NI + 1
	goto wg
wn:
	NF = 1
wo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(NF) {
		eA = kk
		goto l
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bue = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bue) <= uint32(jm) {
		goto wp
	}
	as6 = jm + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as6
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(ns) < 192) != 0 {
		rt = ns
		goto bj
	}
	if ns&32 == 0 {
		goto wq
	}
	bui = int32(*(*uint8)(unsafe.Add(a, uint32(as6))))
	CG = bui & 63
	if ns&16 == 0 {
		goto wr
	}
	if ns&8 == 0 {
		goto ws
	}
	bum = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+4)))
	NG = 63
	as8 = bum & NG
	bun = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+3)))
	as9 = bun & NG
	buo = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+2)))
	ata = buo & NG
	if ns&4 == 0 {
		goto wt
	}
	bup = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+5)))
	atb = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jm + atb
	rt = bup&63 | (ns<<30&1073741824 | CG<<24 | ata<<18 | as9<<12 | as8<<(uint(atb)%32))
bj:
	NH = m7<<2 + 10966784
wu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	atc = *(*int32)(unsafe.Add(a, uint32(NH)))
	if uint32(rt) < uint32(atc) {
		goto wv
	}
	if rt != atc {
		NH = NH + 4
		goto wu
	}
	if ho == 15 {
		goto m
	}
ww:
	NF = NF + 1
	goto wo
wx:
	ND = 1
wy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(ND) {
		eA = kk
		goto l
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bt2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bt2) <= uint32(jl) {
		goto wz
	}
	asY = jl + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asY
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nr) < 192) != 0 {
		oY = nr
		goto bk
	}
	if nr&32 == 0 {
		goto wA
	}
	bt6 = int32(*(*uint8)(unsafe.Add(a, uint32(asY))))
	CF = bt6 & 63
	if nr&16 == 0 {
		goto wB
	}
	if nr&8 == 0 {
		goto wC
	}
	bua = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+4)))
	NE = 63
	as0 = bua & NE
	bub = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+3)))
	as1 = bub & NE
	buc = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+2)))
	as2 = buc & NE
	if nr&4 == 0 {
		goto wD
	}
	bud = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+5)))
	as3 = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jl + as3
	oY = bud&63 | (nr<<30&1073741824 | CF<<24 | as2<<18 | as1<<12 | as0<<(uint(as3)%32))
bk:
	if base.B2i32(oY == 36)|base.B2i32(oY == 64)|(base.B2i32(oY == 96)|base.B2i32(uint32(oY-160) < 55136)) == 0 {
		goto wE
	}
	if ho == 15 {
		goto m
	}
wF:
	ND = ND + 1
	goto wy
wG:
	asM = 0
wH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	asN = asM + 1
	if uint32(ey) < uint32(asN) {
		eA = kk
		goto l
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	btN = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(btN) <= uint32(jk) {
		goto wI
	}
	asQ = jk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asQ
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nq) < 192) != 0 {
		rs = nq
		goto bl
	}
	if nq&32 == 0 {
		goto wJ
	}
	btR = int32(*(*uint8)(unsafe.Add(a, uint32(asQ))))
	CE = btR & 63
	if nq&16 == 0 {
		goto wK
	}
	if nq&8 == 0 {
		goto wL
	}
	btV = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+4)))
	NC = 63
	asS = btV & NC
	btW = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+3)))
	asT = btW & NC
	btX = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+2)))
	asU = btX & NC
	if nq&4 == 0 {
		goto wM
	}
	btY = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+5)))
	asV = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jk + asV
	rs = btY&63 | (nq<<30&1073741824 | CE<<24 | asU<<18 | asT<<12 | asS<<(uint(asV)%32))
bl:
	btZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rs)>>6)&33554430)+uint32(_consts[1]))))
	bt0 = int32(*(*uint16)(unsafe.Add(a, uint32(btZ<<8+11004208+rs&127<<1))))
	bt1 = int32(*(*uint16)(unsafe.Add(a, uint32(bt0*12)+uint32(_consts[22]))))
	if base.B2i32(ho == 15)^base.B2i32(int32(uint32(bt1)>>11) != m7) == 0 {
		asM = asN
		goto wH
	}
	goto bh
wN:
	CB = et
	asA = 0
wO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	asB = asA + 1
	if uint32(ey) < uint32(asB) {
		eA = kk
		goto l
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	btx = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(btx) <= uint32(jj) {
		goto wP
	}
	asE = jj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = asE
	np = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(np) < 192) != 0 {
		rr = np
		goto bm
	}
	if np&32 == 0 {
		goto wQ
	}
	btB = int32(*(*uint8)(unsafe.Add(a, uint32(asE))))
	CC = btB & 63
	if np&16 == 0 {
		goto wR
	}
	if np&8 == 0 {
		goto wS
	}
	btF = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+4)))
	NB = 63
	asG = btF & NB
	btG = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+3)))
	asH = btG & NB
	btH = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+2)))
	asI = btH & NB
	if np&4 == 0 {
		goto wT
	}
	btI = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+5)))
	asJ = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jj + asJ
	rr = btI&63 | (np<<30&1073741824 | CC<<24 | asI<<18 | asH<<12 | asG<<(uint(asJ)%32))
bm:
	asK = 0
	btJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rr)>>6)&33554430)+uint32(_consts[1]))))
	asL = 1
	btK = int32(*(*uint16)(unsafe.Add(a, uint32(btJ<<8+11004208+rr&127<<(uint(asL)%32)))))
	btL = int32(*(*uint16)(unsafe.Add(a, uint32(btK*12)+uint32(_consts[31]))))
	btM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(m7)>>3)&28+10968288+btL&4095<<2)))
	if (int32(uint32(btM)>>(uint(m7&31)%32))^base.B2i32(ho == 15))&asL != 0 {
		CB = asK
		asA = asB
		goto wO
	}
	kZ = asK
	goto C
qg:
	*(*int32)(unsafe.Add(a, uint32(b))) = m6 + 2
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(m6)+1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = m6 + 3
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(m6)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = m7
	if ey == 0 {
		eA = kk
		goto l
	}
	switch kk {
	case 0:
		goto wU
	case 1:
		goto wV
	case 2:
		goto wW
	case 3:
		goto wX
	case 4:
		goto wY
	case 5:
		goto wZ
	case 6:
		goto w0
	case 7, 8:
	case 9:
		goto wf
	case 10:
		goto wn
	case 11:
		goto wx
	case 12:
		goto wG
	case 13:
		goto wN
	default:
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	}
	MN = 1
w1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(MN) {
		eA = kk
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bo0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bo0) <= uint32(ja) {
		goto w2
	}
	apu = ja + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = apu
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(ja))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(ne) < 192) != 0 {
		kc = ne
		goto bn
	}
	if ne&32 == 0 {
		goto w3
	}
	bo4 = int32(*(*uint8)(unsafe.Add(a, uint32(apu))))
	Cb = bo4 & 63
	if ne&16 == 0 {
		goto w4
	}
	if ne&8 == 0 {
		goto w5
	}
	bo8 = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+4)))
	MO = 63
	apw = bo8 & MO
	bo9 = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+3)))
	apx = bo9 & MO
	bpa = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+2)))
	apy = bpa & MO
	if ne&4 == 0 {
		goto w6
	}
	bpb = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+5)))
	apz = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ja + apz
	kc = bpb&63 | (ne<<30&1073741824 | Cb<<24 | apy<<18 | apx<<12 | apw<<(uint(apz)%32))
bn:
	if uint32(kc+-8192) < 11 {
		goto dV
	}
	apA = kc - 9
	if int32(1)<<(uint(apA)%32)&8388639 != 0 {
		goto w7
	}
	apB = 0
w8:
	if apB != 0 {
		goto dV
	}
	apC = kc - 8232
	if int32(1)<<(uint(apC)%32)&131 != 0 {
		goto w9
	}
	apD = 0
xa:
	if base.B2i32(kc == 133)|base.B2i32(kc == 160)|apD|(base.B2i32(kc == 5760)|base.B2i32(kc == 6158)|base.B2i32(kc == 12288)) != 0 {
		goto dV
	}
	if kc != 8287 {
		goto xb
	}
dV:
	if ho == 15 {
		goto m
	}
xc:
	MN = MN + 1
	goto w1
w0:
	aph = 0
xd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	api = aph + 1
	if uint32(ey) < uint32(api) {
		eA = kk
		goto l
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	boK = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(boK) <= uint32(i9) {
		goto xe
	}
	apl = i9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = apl
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nd) < 192) != 0 {
		rl = nd
		goto bo
	}
	if nd&32 == 0 {
		goto xf
	}
	boO = int32(*(*uint8)(unsafe.Add(a, uint32(apl))))
	Ca = boO & 63
	if nd&16 == 0 {
		goto xg
	}
	if nd&8 == 0 {
		goto xh
	}
	boS = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+4)))
	MM = 63
	apn = boS & MM
	boT = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+3)))
	apo = boT & MM
	boU = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+2)))
	app = boU & MM
	if nd&4 == 0 {
		goto xi
	}
	boV = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+5)))
	apq = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i9 + apq
	rl = boV&63 | (nd<<30&1073741824 | Ca<<24 | app<<18 | apo<<12 | apn<<(uint(apq)%32))
bo:
	boW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rl)>>6)&33554430)+uint32(_consts[1]))))
	apr = 1
	boX = int32(*(*uint16)(unsafe.Add(a, uint32(boW<<8+11004208+rl&127<<(uint(apr)%32)))))
	boY = int32(*(*uint8)(unsafe.Add(a, uint32(boX*12)+uint32(_consts[19]))))
	boZ = *(*int32)(unsafe.Add(a, uint32(boY<<2)+uint32(_consts[20])))
	if base.B2i32(ho == 15)^base.B2i32(boZ&-3 != apr) == 0 {
		aph = api
		goto xd
	}
	goto bh
wZ:
	MK = 1
xj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(MK) {
		eA = kk
		goto l
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bot = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bot) <= uint32(i8) {
		goto xk
	}
	apa = i8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = apa
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nc) < 192) != 0 {
		rk = nc
		goto bp
	}
	if nc&32 == 0 {
		goto xl
	}
	box = int32(*(*uint8)(unsafe.Add(a, uint32(apa))))
	B8 = box & 63
	if nc&16 == 0 {
		goto xm
	}
	if nc&8 == 0 {
		goto xn
	}
	boB = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+4)))
	ML = 63
	apc = boB & ML
	boC = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+3)))
	apd = boC & ML
	boD = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+2)))
	ape = boD & ML
	if nc&4 == 0 {
		goto xo
	}
	boE = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+5)))
	apf = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i8 + apf
	rk = boE&63 | (nc<<30&1073741824 | B8<<24 | ape<<18 | apd<<12 | apc<<(uint(apf)%32))
bp:
	boF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rk)>>6)&33554430)+uint32(_consts[1]))))
	boG = int32(*(*uint16)(unsafe.Add(a, uint32(boF<<8+11004208+rk&127<<1))))
	apg = boG * 12
	boH = int32(*(*uint8)(unsafe.Add(a, uint32(apg)+uint32(_consts[21]))))
	if boH != m7 {
		goto xp
	}
	if ho == 15 {
		goto m
	}
xq:
	MK = MK + 1
	goto xj
wY:
	aoY = 0
xr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aoZ = aoY + 1
	if uint32(ey) < uint32(aoZ) {
		eA = kk
		goto l
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	boe = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(boe) <= uint32(i7) {
		goto xs
	}
	ao2 = i7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao2
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(i7))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nb) < 192) != 0 {
		rj = nb
		goto bq
	}
	if nb&32 == 0 {
		goto xt
	}
	boi = int32(*(*uint8)(unsafe.Add(a, uint32(ao2))))
	B7 = boi & 63
	if nb&16 == 0 {
		goto xu
	}
	if nb&8 == 0 {
		goto xv
	}
	bom = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+4)))
	MJ = 63
	ao4 = bom & MJ
	bon = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+3)))
	ao5 = bon & MJ
	boo = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+2)))
	ao6 = boo & MJ
	if nb&4 == 0 {
		goto xw
	}
	bop = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+5)))
	ao7 = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7 + ao7
	rj = bop&63 | (nb<<30&1073741824 | B7<<24 | ao6<<18 | ao5<<12 | ao4<<(uint(ao7)%32))
bq:
	boq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rj)>>6)&33554430)+uint32(_consts[1]))))
	bor = int32(*(*uint16)(unsafe.Add(a, uint32(boq<<8+11004208+rj&127<<1))))
	bos = int32(*(*uint8)(unsafe.Add(a, uint32(bor*12)+uint32(_consts[21]))))
	if base.B2i32(ho == 15)^base.B2i32(m7 != bos) == 0 {
		aoY = aoZ
		goto xr
	}
	goto bh
wX:
	aoO = 0
xx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aoP = aoO + 1
	if uint32(ey) < uint32(aoP) {
		eA = kk
		goto l
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bnZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bnZ) <= uint32(i6) {
		goto xy
	}
	aoS = i6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aoS
	na = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(na) < 192) != 0 {
		ri = na
		goto br
	}
	if na&32 == 0 {
		goto xz
	}
	bn3 = int32(*(*uint8)(unsafe.Add(a, uint32(aoS))))
	B5 = bn3 & 63
	if na&16 == 0 {
		goto xA
	}
	if na&8 == 0 {
		goto xB
	}
	bn7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+4)))
	MI = 63
	aoU = bn7 & MI
	bn8 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+3)))
	aoV = bn8 & MI
	bn9 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+2)))
	aoW = bn9 & MI
	if na&4 == 0 {
		goto xC
	}
	boa = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+5)))
	aoX = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i6 + aoX
	ri = boa&63 | (na<<30&1073741824 | B5<<24 | aoW<<18 | aoV<<12 | aoU<<(uint(aoX)%32))
br:
	bob = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ri)>>6)&33554430)+uint32(_consts[1]))))
	boc = int32(*(*uint16)(unsafe.Add(a, uint32(bob<<8+11004208+ri&127<<1))))
	bod = int32(*(*uint8)(unsafe.Add(a, uint32(boc*12)+uint32(_consts[19]))))
	if base.B2i32(ho == 15)^base.B2i32(m7 != bod) == 0 {
		aoO = aoP
		goto xx
	}
	goto bh
wW:
	aoE = 0
xD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aoF = aoE + 1
	if uint32(ey) < uint32(aoF) {
		eA = kk
		goto l
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bnJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bnJ) <= uint32(i5) {
		goto xE
	}
	aoI = i5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aoI
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(m9) < 192) != 0 {
		rh = m9
		goto bs
	}
	if m9&32 == 0 {
		goto xF
	}
	bnN = int32(*(*uint8)(unsafe.Add(a, uint32(aoI))))
	B3 = bnN & 63
	if m9&16 == 0 {
		goto xG
	}
	if m9&8 == 0 {
		goto xH
	}
	bnR = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+4)))
	MH = 63
	aoK = bnR & MH
	bnS = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+3)))
	aoL = bnS & MH
	bnT = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+2)))
	aoM = bnT & MH
	if m9&4 == 0 {
		goto xI
	}
	bnU = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+5)))
	aoN = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i5 + aoN
	rh = bnU&63 | (m9<<30&1073741824 | B3<<24 | aoM<<18 | aoL<<12 | aoK<<(uint(aoN)%32))
bs:
	bnV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rh)>>6)&33554430)+uint32(_consts[1]))))
	bnW = int32(*(*uint16)(unsafe.Add(a, uint32(bnV<<8+11004208+rh&127<<1))))
	bnX = int32(*(*uint8)(unsafe.Add(a, uint32(bnW*12)+uint32(_consts[19]))))
	bnY = *(*int32)(unsafe.Add(a, uint32(bnX<<2)+uint32(_consts[20])))
	if base.B2i32(ho == 15)^base.B2i32(bnY != m7) == 0 {
		aoE = aoF
		goto xD
	}
	goto bh
wV:
	MF = 1
xJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(MF) {
		eA = kk
		goto l
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bnv = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bnv) <= uint32(i4) {
		goto xK
	}
	aox = i4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aox
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(i4))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(m8) < 192) != 0 {
		rg = m8
		goto bt
	}
	if m8&32 == 0 {
		goto xL
	}
	bnz = int32(*(*uint8)(unsafe.Add(a, uint32(aox))))
	B1 = bnz & 63
	if m8&16 == 0 {
		goto xM
	}
	if m8&8 == 0 {
		goto xN
	}
	bnD = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+4)))
	MG = 63
	aoz = bnD & MG
	bnE = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+3)))
	aoA = bnE & MG
	bnF = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+2)))
	aoB = bnF & MG
	if m8&4 == 0 {
		goto xO
	}
	bnG = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+5)))
	aoC = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4 + aoC
	rg = bnG&63 | (m8<<30&1073741824 | B1<<24 | aoB<<18 | aoA<<12 | aoz<<(uint(aoC)%32))
bt:
	bnH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rg)>>6)&33554430)+uint32(_consts[1]))))
	bnI = int32(*(*uint16)(unsafe.Add(a, uint32(bnH<<8+11004208+rg&127<<1))))
	aoD = int32(*(*uint8)(unsafe.Add(a, uint32(bnI*12)+uint32(_consts[19]))))
	switch aoD - 5 {
	case 0, 4:
		goto xP
	default:
	}
	if base.B2i32(ho == 15)^base.B2i32(aoD != 8) != 0 {
		goto m
	}
xQ:
	MF = MF + 1
	goto xJ
wU:
	if ho == 15 {
		goto m
	}
	ME = 1
xR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(ME) {
		eA = kk
		goto l
	}
	xg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bns = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bns) <= uint32(xg) {
		goto xS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xg + 1
	if ad == 0 {
		goto f7
	}
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(xg))))
	if uint32(xh) < 192 {
		goto f7
	}
	if xh&32 == 0 {
		B0 = 2
		goto dW
	}
	if xh&16 == 0 {
		B0 = 3
		goto dW
	}
	if xh&8 == 0 {
		B0 = 4
		goto dW
	}
	if xh&4 != 0 {
		goto xT
	}
	aou = 5
xU:
	B0 = aou
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B0 + xg
f7:
	ME = ME + 1
	goto xR
xS:
	aos = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aos == 0 {
		goto m
	}
	bnt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xg) <= uint32(bnt) {
		goto xV
	}
xW:
	aot = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aot
	if aos == aot {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
xV:
	bnu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bnu == 0 {
		goto m
	}
	goto xW
xT:
	aou = 6
	goto xU
xK:
	aov = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aov == 0 {
		goto m
	}
	bnw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(i4) <= uint32(bnw) {
		goto xX
	}
xY:
	aow = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aow
	if aov == aow {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
xX:
	bnx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bnx == 0 {
		goto m
	}
	goto xY
xL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4 + 2
	bny = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+1)))
	rg = m8<<6&1984 | bny&63
	goto bt
xM:
	bnA = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4 + 3
	rg = bnA&63 | (m8<<12&61440 | B1<<6)
	goto bt
xN:
	bnB = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+3)))
	bnC = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4 + 4
	aoy = 63
	rg = bnB&aoy | (m8<<18&1835008 | B1<<12 | bnC&aoy<<6)
	goto bt
xO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4 + 5
	rg = m8<<24&50331648 | B1<<18 | aoB<<12 | aoA<<6 | aoz
	goto bt
xP:
	if ho == 15 {
		goto m
	}
	goto xQ
xE:
	B2 = 0
	aoG = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aoG == B2 {
		kZ = B2
		goto C
	}
	bnK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(i5) <= uint32(bnK) {
		goto xZ
	}
x0:
	aoH = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aoH
	if aoG == aoH {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = B2
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
xZ:
	bnL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bnL == 0 {
		kZ = B2
		goto C
	}
	goto x0
xF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i5 + 2
	bnM = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+1)))
	rh = m9<<6&1984 | bnM&63
	goto bs
xG:
	bnO = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i5 + 3
	rh = bnO&63 | (m9<<12&61440 | B3<<6)
	goto bs
xH:
	bnP = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+3)))
	bnQ = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i5 + 4
	aoJ = 63
	rh = bnP&aoJ | (m9<<18&1835008 | B3<<12 | bnQ&aoJ<<6)
	goto bs
xI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i5 + 5
	rh = m9<<24&50331648 | B3<<18 | aoM<<12 | aoL<<6 | aoK
	goto bs
xy:
	B4 = 0
	aoQ = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aoQ == B4 {
		kZ = B4
		goto C
	}
	bn0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(i6) <= uint32(bn0) {
		goto x1
	}
x2:
	aoR = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aoR
	if aoQ == aoR {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = B4
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
x1:
	bn1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bn1 == 0 {
		kZ = B4
		goto C
	}
	goto x2
xz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i6 + 2
	bn2 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+1)))
	ri = na<<6&1984 | bn2&63
	goto br
xA:
	bn4 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i6 + 3
	ri = bn4&63 | (na<<12&61440 | B5<<6)
	goto br
xB:
	bn5 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+3)))
	bn6 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i6 + 4
	aoT = 63
	ri = bn5&aoT | (na<<18&1835008 | B5<<12 | bn6&aoT<<6)
	goto br
xC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i6 + 5
	ri = na<<24&50331648 | B5<<18 | aoW<<12 | aoV<<6 | aoU
	goto br
xs:
	B6 = 0
	ao0 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ao0 == B6 {
		kZ = B6
		goto C
	}
	bof = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(i7) <= uint32(bof) {
		goto x3
	}
x4:
	ao1 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ao1
	if ao0 == ao1 {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = B6
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
x3:
	bog = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bog == 0 {
		kZ = B6
		goto C
	}
	goto x4
xt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7 + 2
	boh = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+1)))
	rj = nb<<6&1984 | boh&63
	goto bq
xu:
	boj = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7 + 3
	rj = boj&63 | (nb<<12&61440 | B7<<6)
	goto bq
xv:
	bok = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+3)))
	bol = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7 + 4
	ao3 = 63
	rj = bok&ao3 | (nb<<18&1835008 | B7<<12 | bol&ao3<<6)
	goto bq
xw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7 + 5
	rj = nb<<24&50331648 | B7<<18 | ao6<<12 | ao5<<6 | ao4
	goto bq
xk:
	ao8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ao8 == 0 {
		goto m
	}
	bou = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(i8) <= uint32(bou) {
		goto x5
	}
x6:
	ao9 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ao9
	if ao8 == ao9 {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
x5:
	bov = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bov == 0 {
		goto m
	}
	goto x6
xl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i8 + 2
	bow = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+1)))
	rk = nc<<6&1984 | bow&63
	goto bp
xm:
	boy = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i8 + 3
	rk = boy&63 | (nc<<12&61440 | B8<<6)
	goto bp
xn:
	boz = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+3)))
	boA = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i8 + 4
	apb = 63
	rk = boz&apb | (nc<<18&1835008 | B8<<12 | boA&apb<<6)
	goto bp
xo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i8 + 5
	rk = nc<<24&50331648 | B8<<18 | ape<<12 | apd<<6 | apc
	goto bp
xp:
	boI = int32(*(*uint16)(unsafe.Add(a, uint32(apg)+uint32(_consts[22]))))
	boJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(m7)>>3)&28+10967520+boI&1023<<2)))
	if (int32(uint32(boJ)>>(uint(m7&31)%32))^base.B2i32(ho == 15))&1 == 0 {
		goto m
	}
	goto xq
xe:
	B9 = 0
	apj = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if apj == B9 {
		kZ = B9
		goto C
	}
	boL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(i9) <= uint32(boL) {
		goto x7
	}
x8:
	apk = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = apk
	if apj == apk {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = B9
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
x7:
	boM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if boM == 0 {
		kZ = B9
		goto C
	}
	goto x8
xf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i9 + 2
	boN = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+1)))
	rl = nd<<6&1984 | boN&63
	goto bo
xg:
	boP = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i9 + 3
	rl = boP&63 | (nd<<12&61440 | Ca<<6)
	goto bo
xh:
	boQ = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+3)))
	boR = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i9 + 4
	apm = 63
	rl = boQ&apm | (nd<<18&1835008 | Ca<<12 | boR&apm<<6)
	goto bo
xi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i9 + 5
	rl = nd<<24&50331648 | Ca<<18 | app<<12 | apo<<6 | apn
	goto bo
w2:
	aps = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aps == 0 {
		goto m
	}
	bo1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ja) <= uint32(bo1) {
		goto x9
	}
ya:
	apt = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = apt
	if aps == apt {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
x9:
	bo2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bo2 == 0 {
		goto m
	}
	goto ya
w3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ja + 2
	bo3 = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+1)))
	kc = ne<<6&1984 | bo3&63
	goto bn
w4:
	bo5 = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ja + 3
	kc = bo5&63 | (ne<<12&61440 | Cb<<6)
	goto bn
w5:
	bo6 = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+3)))
	bo7 = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ja + 4
	apv = 63
	kc = bo6&apv | (ne<<18&1835008 | Cb<<12 | bo7&apv<<6)
	goto bn
w6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ja + 5
	kc = ne<<24&50331648 | Cb<<18 | apy<<12 | apx<<6 | apw
	goto bn
xb:
	apE = 6
	bpc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(kc)>>(uint(apE)%32))&33554430)+uint32(_consts[1]))))
	bpd = int32(*(*uint16)(unsafe.Add(a, uint32(bpc<<8+11004208+kc&127<<1))))
	bpe = int32(*(*uint8)(unsafe.Add(a, uint32(bpd*12)+uint32(_consts[19]))))
	bpf = *(*int32)(unsafe.Add(a, uint32(bpe<<2)+uint32(_consts[20])))
	if base.B2i32(ho == 15)^base.B2i32(bpf != apE) != 0 {
		goto m
	}
	goto xc
w7:
	apB = base.B2i32(uint32(apA) <= 23)
	goto w8
w9:
	apD = base.B2i32(uint32(apC) <= 7)
	goto xa
qh:
	apF = ey
	MP = 1
yb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(apF) < uint32(MP) {
		eA = fo
		goto l
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bpg = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bpg) <= uint32(jb) {
		goto yc
	}
	MQ = jb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = MQ
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nf) < 192) != 0 {
		sP = MQ
		rm = nf
		goto bu
	}
	if nf&32 == 0 {
		goto yd
	}
	bpk = int32(*(*uint8)(unsafe.Add(a, uint32(MQ))))
	Cc = bpk & 63
	if nf&16 == 0 {
		goto ye
	}
	if nf&8 == 0 {
		goto yf
	}
	bpo = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+4)))
	MR = 63
	apM = bpo & MR
	bpp = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+3)))
	apN = bpp & MR
	bpq = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+2)))
	apO = bpq & MR
	if nf&4 == 0 {
		goto yg
	}
	bpr = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+5)))
	apQ = 6
	apR = jb + apQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = apR
	sP = apR
	rm = bpr&63 | (nf<<30&1073741824 | Cc<<24 | apO<<18 | apN<<12 | apM<<(uint(apQ)%32))
bu:
	bps = *(*int32)(unsafe.Add(a, uint32(g)+76))
	bpt = *(*int32)(unsafe.Add(a, uint32(g)+84))
	apS = base.I32_div_s(rm, int32(128))
	apT = 1
	bpu = int32(*(*uint16)(unsafe.Add(a, uint32(apS<<(uint(apT)%32))+uint32(_consts[1]))))
	bpv = int32(*(*uint16)(unsafe.Add(a, uint32(bpu<<8+11004208+(rm-apS<<7)<<(uint(apT)%32)))))
	bpw = int32(*(*uint8)(unsafe.Add(a, uint32(bpv*12)+uint32(_consts[3]))))
	jc = sP
	apU = 0
	sQ = bpw
yh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bpt) <= uint32(jc) {
		goto dX
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	if base.B2i32(af == 0)|base.B2i32(uint32(ng) < 192) != 0 {
		rn = ng
		sR = 1
		goto bv
	}
	bpx = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+1)))
	xi = bpx & 63
	if ng&32 == 0 {
		goto yi
	}
	if ng&16 == 0 {
		goto yj
	}
	if ng&8 == 0 {
		goto yk
	}
	bpB = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+4)))
	MS = 63
	apW = bpB & MS
	bpC = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+3)))
	apX = bpC & MS
	bpD = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+2)))
	apY = bpD & MS
	if ng&4 == 0 {
		goto yl
	}
	bpE = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+5)))
	apZ = 6
	rn = bpE&63 | (ng<<30&1073741824 | xi<<24 | apY<<18 | apX<<12 | apW<<(uint(apZ)%32))
	sR = apZ
bv:
	bpF = *(*int32)(unsafe.Add(a, uint32(sQ<<2)+uint32(_consts[4])))
	bpG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rn)>>6)&33554430)+uint32(_consts[1]))))
	MT = 1
	bpH = int32(*(*uint16)(unsafe.Add(a, uint32(bpG<<8+11004208+rn&127<<(uint(MT)%32)))))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(bpH*12)+uint32(_consts[3]))))
	ap0 = 0
	if base.B2i32(int32(uint32(bpF)>>(uint(ro)%32))&MT == ap0)|base.B2i32((base.B2i32(sQ != 13)|base.B2i32(ro != 14)|apU)&MT == ap0) != 0 {
		goto dX
	}
	ap1 = 11
	if base.B2i32(sQ != ap1)|base.B2i32(ro != ap1) == 0 {
		goto ym
	}
yn:
	MX = 14
	bpV = base.B2i32(sQ == MX)
	if sQ == MX {
		goto yo
	}
	aqb = ro
yp:
	if ro != 3 {
		goto yq
	}
	aqc = aqb
yr:
	jc = jc + sR
	apU = bpV & base.B2i32(ro == 13)
	sQ = aqc
	goto yh
yc:
	apG = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if apG == 0 {
		goto m
	}
	bph = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jb) <= uint32(bph) {
		goto ys
	}
yt:
	apH = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = apH
	if apG == apH {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
ys:
	bpi = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bpi == 0 {
		goto m
	}
	goto yt
yd:
	apI = jb + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = apI
	bpj = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+1)))
	sP = apI
	rm = nf<<6&1984 | bpj&63
	goto bu
ye:
	bpl = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+2)))
	apJ = jb + 3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = apJ
	sP = apJ
	rm = bpl&63 | (nf<<12&61440 | Cc<<6)
	goto bu
yf:
	bpm = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+3)))
	bpn = int32(*(*uint8)(unsafe.Add(a, uint32(jb)+2)))
	apK = jb + 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = apK
	apL = 63
	sP = apK
	rm = bpm&apL | (nf<<18&1835008 | Cc<<12 | bpn&apL<<6)
	goto bu
yg:
	apP = jb + 5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = apP
	sP = apP
	rm = nf<<24&50331648 | Cc<<18 | apO<<12 | apN<<6 | apM
	goto bu
yu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jc
	bpW = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if uint32(jc) < uint32(bpW) {
		goto dY
	}
	aqd = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aqd == 0 {
		goto dY
	}
	bpX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jc) <= uint32(bpX) {
		goto yv
	}
yw:
	aqe = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aqe
	if aqd != aqe {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
dY:
	bpZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	apF = bpZ
	MP = MP + 1
	goto yb
dX:
	goto yu
yi:
	rn = ng<<6&1984 | xi
	sR = 2
	goto bv
yj:
	bpy = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+2)))
	rn = bpy&63 | (ng<<12&61440 | xi<<6)
	sR = 3
	goto bv
yk:
	bpz = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+3)))
	apV = 63
	bpA = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+2)))
	rn = bpz&apV | (ng<<18&1835008 | xi<<12 | bpA&apV<<6)
	sR = 4
	goto bv
yl:
	rn = ng<<24&50331648 | xi<<18 | apY<<12 | apX<<6 | apW
	sR = 5
	goto bv
ym:
	if af == 0 {
		goto yx
	}
	ap2 = jc
yy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	MU = ap2 - 1
	bpI = int32(*(*int8)(unsafe.Add(a, uint32(MU))))
	if bpI < -64 {
		ap2 = MU
		goto yy
	}
	ap3 = MU
yz:
	Cd = ap3
	MV = 0
yA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(Cd) <= uint32(bps) {
		goto f8
	}
	if af != 0 {
		goto yB
	}
	aqa = Cd - 1
	bpR = int32(*(*uint8)(unsafe.Add(a, uint32(aqa))))
	rp = aqa
	p8 = bpR
as:
	bpS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p8)>>6)&33554430)+uint32(_consts[1]))))
	bpT = int32(*(*uint16)(unsafe.Add(a, uint32(bpS<<8+11004208+p8&127<<1))))
	bpU = int32(*(*uint8)(unsafe.Add(a, uint32(bpT*12)+uint32(_consts[3]))))
	if bpU != 11 {
		goto f8
	}
	Cd = rp
	MV = MV + 1
	goto yA
yx:
	ap3 = jc - 1
	goto yz
yC:
	if MV&1 != 0 {
		goto dX
	}
	goto yn
f8:
	goto yC
yB:
	ap4 = Cd
yD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kd = ap4 - 1
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	if lh&192 == 128 {
		ap4 = kd
		goto yD
	}
	if uint32(lh) < 192 {
		rp = kd
		p8 = lh
		goto as
	}
	bpJ = int32(*(*uint8)(unsafe.Add(a, uint32(kd+1))))
	xj = bpJ & 63
	if lh&32 == 0 {
		goto yE
	}
	if lh&16 == 0 {
		goto yF
	}
	if lh&8 == 0 {
		goto yG
	}
	ap6 = 4
	bpN = int32(*(*uint8)(unsafe.Add(a, uint32(kd+ap6))))
	MW = 63
	ap7 = bpN & MW
	bpO = int32(*(*uint8)(unsafe.Add(a, uint32(kd+3))))
	ap8 = bpO & MW
	bpP = int32(*(*uint8)(unsafe.Add(a, uint32(kd+2))))
	ap9 = bpP & MW
	if lh&ap6 == 0 {
		goto yH
	}
	bpQ = int32(*(*uint8)(unsafe.Add(a, uint32(kd+5))))
	rp = kd
	p8 = bpQ&63 | (lh<<30&1073741824 | xj<<24 | ap9<<18 | ap8<<12 | ap7<<6)
	goto as
yE:
	rp = kd
	p8 = lh<<6&1984 | xj
	goto as
yF:
	bpK = int32(*(*uint8)(unsafe.Add(a, uint32(kd+2))))
	rp = kd
	p8 = bpK&63 | (lh<<12&61440 | xj<<6)
	goto as
yG:
	bpL = int32(*(*uint8)(unsafe.Add(a, uint32(kd+3))))
	ap5 = 63
	bpM = int32(*(*uint8)(unsafe.Add(a, uint32(kd+2))))
	rp = kd
	p8 = bpL&ap5 | (lh<<18&1835008 | xj<<12 | bpM&ap5<<6)
	goto as
yH:
	rp = kd
	p8 = lh<<24&50331648 | xj<<18 | ap9<<12 | ap8<<6 | ap7
	goto as
yo:
	aqb = MX
	goto yp
yq:
	aqc = ro
	goto yr
yv:
	bpY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bpY == 0 {
		goto dY
	}
	goto yw
j:
	cf = h
	cg = ev
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = 0
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
V:
	cf = h
	cg = ev
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = qf
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
x:
	ew = ev
	goto k
qi:
	switch ho - 6 {
	case 0:
		goto yI
	case 1:
		goto yJ
	case 2:
		goto yK
	case 3:
		goto yL
	case 4:
		goto yM
	case 5:
	case 6:
		goto yN
	case 7:
		goto yO
	case 8:
		goto yP
	default:
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	case 11:
		goto yQ
	case 12:
		goto yR
	case 13:
		goto yS
	case 14:
		goto yT
	case 15:
		goto yU
	}
	Nj = 1
yV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nj) {
		eA = fo
		goto l
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	br9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(br9) <= uint32(Cp) {
		goto yW
	}
	arI = int32(*(*int8)(unsafe.Add(a, uint32(Cp))))
	if arI < 0 {
		qf = et
		goto V
	}
	bsc = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bsd = int32(*(*uint8)(unsafe.Add(a, uint32(bsc+arI))))
	if bsd&16 == 0 {
		qf = et
		goto V
	}
	arJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cp + arJ
	Nj = Nj + arJ
	goto yV
yM:
	Ni = 1
yX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Ni) {
		eA = fo
		goto l
	}
	Co = *(*int32)(unsafe.Add(a, uint32(b)+56))
	br2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(br2) <= uint32(Co) {
		goto yY
	}
	arE = 0
	arF = int32(*(*int8)(unsafe.Add(a, uint32(Co))))
	if arE <= arF {
		goto yZ
	}
y0:
	xo = Co + 1
y1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xo
	br7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(br7) <= uint32(xo) {
		goto y2
	}
	br8 = int32(*(*int8)(unsafe.Add(a, uint32(xo))))
	if br8 < -64 {
		xo = xo + 1
		goto y1
	}
y2:
	Ni = Ni + 1
	goto yX
yL:
	Nh = 1
y3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nh) {
		eA = fo
		goto l
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	brX = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(brX) <= uint32(Cn) {
		goto y4
	}
	arA = int32(*(*int8)(unsafe.Add(a, uint32(Cn))))
	if arA < 0 {
		qf = et
		goto V
	}
	br0 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	br1 = int32(*(*uint8)(unsafe.Add(a, uint32(br0+arA))))
	if br1&1 == 0 {
		qf = et
		goto V
	}
	arB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cn + arB
	Nh = Nh + arB
	goto y3
yK:
	Ng = 1
y5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Ng) {
		eA = fo
		goto l
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	brQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(brQ) <= uint32(Cm) {
		goto y6
	}
	arw = 0
	arx = int32(*(*int8)(unsafe.Add(a, uint32(Cm))))
	if arw <= arx {
		goto y7
	}
y8:
	xn = Cm + 1
y9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xn
	brV = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(brV) <= uint32(xn) {
		goto za
	}
	brW = int32(*(*int8)(unsafe.Add(a, uint32(xn))))
	if brW < -64 {
		xn = xn + 1
		goto y9
	}
za:
	Ng = Ng + 1
	goto y5
yJ:
	Nf = 1
zb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nf) {
		eA = fo
		goto l
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	brL = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(brL) <= uint32(Cl) {
		goto zc
	}
	ars = int32(*(*int8)(unsafe.Add(a, uint32(Cl))))
	if ars < 0 {
		qf = et
		goto V
	}
	brO = *(*int32)(unsafe.Add(a, uint32(g)+48))
	brP = int32(*(*uint8)(unsafe.Add(a, uint32(brO+ars))))
	if brP&8 == 0 {
		qf = et
		goto V
	}
	art = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cl + art
	Nf = Nf + art
	goto zb
yI:
	Nd = 1
zd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nd) {
		eA = fo
		goto l
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+56))
	brx = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(brx) <= uint32(ji) {
		goto ze
	}
	ark = ji + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ark
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	if uint32(nn) < 192 {
		rq = nn
		goto bw
	}
	if nn&32 == 0 {
		goto zf
	}
	brB = int32(*(*uint8)(unsafe.Add(a, uint32(ark))))
	Ck = brB & 63
	if nn&16 == 0 {
		goto zg
	}
	if nn&8 == 0 {
		goto zh
	}
	brF = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+4)))
	Ne = 63
	arm = brF & Ne
	brG = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+3)))
	arn = brG & Ne
	brH = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+2)))
	aro = brH & Ne
	if nn&4 == 0 {
		goto zi
	}
	brI = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+5)))
	arp = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ji + arp
	rq = brI&63 | (nn<<30&1073741824 | Ck<<24 | aro<<18 | arn<<12 | arm<<(uint(arp)%32))
bw:
	if uint32(rq) <= 127 {
		goto zj
	}
zk:
	Nd = Nd + 1
	goto zd
yU:
	Nb = 1
zl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nb) {
		eA = fo
		goto l
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	brl = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(brl) <= uint32(jh) {
		goto zm
	}
	arc = jh + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = arc
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	if uint32(nm) < 192 {
		qd = nm
		goto bx
	}
	if nm&32 == 0 {
		goto zn
	}
	brp = int32(*(*uint8)(unsafe.Add(a, uint32(arc))))
	Cj = brp & 63
	if nm&16 == 0 {
		goto zo
	}
	if nm&8 == 0 {
		goto zp
	}
	brt = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+4)))
	Nc = 63
	are = brt & Nc
	bru = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+3)))
	arf = bru & Nc
	brv = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+2)))
	arg = brv & Nc
	if nm&4 == 0 {
		goto zq
	}
	brw = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+5)))
	arh = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh + arh
	qd = brw&63 | (nm<<30&1073741824 | Cj<<24 | arg<<18 | arf<<12 | are<<(uint(arh)%32))
bx:
	if base.B2i32(base.B2i32(uint32(qd-10) < 4)|base.B2i32(uint32(qd-8232) < 2) == 0)&base.B2i32(qd != 133) != 0 {
		goto x
	}
	Nb = Nb + 1
	goto zl
yT:
	M9 = 1
zr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(M9) {
		eA = fo
		goto l
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bq9) <= uint32(jg) {
		goto zs
	}
	aq4 = jg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq4
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(jg))))
	if uint32(nl) < 192 {
		qc = nl
		goto by
	}
	if nl&32 == 0 {
		goto zt
	}
	brd = int32(*(*uint8)(unsafe.Add(a, uint32(aq4))))
	Ci = brd & 63
	if nl&16 == 0 {
		goto zu
	}
	if nl&8 == 0 {
		goto zv
	}
	brh = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+4)))
	Na = 63
	aq6 = brh & Na
	bri = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+3)))
	aq7 = bri & Na
	brj = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+2)))
	aq8 = brj & Na
	if nl&4 == 0 {
		goto zw
	}
	brk = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+5)))
	aq9 = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg + aq9
	qc = brk&63 | (nl<<30&1073741824 | Ci<<24 | aq8<<18 | aq7<<12 | aq6<<(uint(aq9)%32))
by:
	if base.B2i32(uint32(qc-10) < 4)|base.B2i32(uint32(qc-8232) < 2)|base.B2i32(qc == 133) != 0 {
		goto x
	}
	M9 = M9 + 1
	goto zr
yS:
	M7 = 1
zx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(M7) {
		eA = fo
		goto l
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bqX = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bqX) <= uint32(jf) {
		goto zy
	}
	aqW = jf + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aqW
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(jf))))
	if uint32(nk) < 192 {
		ko = nk
		goto bz
	}
	if nk&32 == 0 {
		goto zz
	}
	bq1 = int32(*(*uint8)(unsafe.Add(a, uint32(aqW))))
	Ch = bq1 & 63
	if nk&16 == 0 {
		goto zA
	}
	if nk&8 == 0 {
		goto zB
	}
	bq5 = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+4)))
	M8 = 63
	aqY = bq5 & M8
	bq6 = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+3)))
	aqZ = bq6 & M8
	bq7 = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+2)))
	aq0 = bq7 & M8
	if nk&4 == 0 {
		goto zC
	}
	bq8 = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+5)))
	aq1 = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jf + aq1
	ko = bq8&63 | (nk<<30&1073741824 | Ch<<24 | aq0<<18 | aqZ<<12 | aqY<<(uint(aq1)%32))
bz:
	if base.B2i32(base.B2i32(ko == 9)|base.B2i32(uint32(ko+-8192) < 11)|(base.B2i32(ko == 32)|base.B2i32(ko == 160))|(base.B2i32(ko == 5760)|base.B2i32(ko == 6158)|(base.B2i32(ko == 8239)|base.B2i32(ko == 12288))) == 0)&base.B2i32(ko != 8287) != 0 {
		goto x
	}
	M7 = M7 + 1
	goto zx
yR:
	M5 = 1
zD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(M5) {
		eA = fo
		goto l
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bqL = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bqL) <= uint32(je) {
		goto zE
	}
	aqO = je + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aqO
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(je))))
	if uint32(nj) < 192 {
		kn = nj
		goto bA
	}
	if nj&32 == 0 {
		goto zF
	}
	bqP = int32(*(*uint8)(unsafe.Add(a, uint32(aqO))))
	Cg = bqP & 63
	if nj&16 == 0 {
		goto zG
	}
	if nj&8 == 0 {
		goto zH
	}
	bqT = int32(*(*uint8)(unsafe.Add(a, uint32(je)+4)))
	M6 = 63
	aqQ = bqT & M6
	bqU = int32(*(*uint8)(unsafe.Add(a, uint32(je)+3)))
	aqR = bqU & M6
	bqV = int32(*(*uint8)(unsafe.Add(a, uint32(je)+2)))
	aqS = bqV & M6
	if nj&4 == 0 {
		goto zI
	}
	bqW = int32(*(*uint8)(unsafe.Add(a, uint32(je)+5)))
	aqT = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je + aqT
	kn = bqW&63 | (nj<<30&1073741824 | Cg<<24 | aqS<<18 | aqR<<12 | aqQ<<(uint(aqT)%32))
bA:
	if base.B2i32(kn == 9)|base.B2i32(uint32(kn+-8192) < 11)|(base.B2i32(kn == 32)|base.B2i32(kn == 160))|(base.B2i32(kn == 5760)|base.B2i32(kn == 6158)|(base.B2i32(kn == 8239)|base.B2i32(kn == 8287)))|base.B2i32(kn == 12288) != 0 {
		goto x
	}
	M5 = M5 + 1
	goto zD
yQ:
	M2 = 1
zJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(M2) {
		eA = fo
		goto l
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bqw = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bqw) <= uint32(jd) {
		goto zK
	}
	M3 = jd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = M3
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	if uint32(ni) < 192 {
		qa = ni
		qb = M3
		goto bB
	}
	if ni&32 == 0 {
		goto zL
	}
	bqA = int32(*(*uint8)(unsafe.Add(a, uint32(M3))))
	Cf = bqA & 63
	if ni&16 == 0 {
		goto zM
	}
	if ni&8 == 0 {
		goto zN
	}
	bqE = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+4)))
	M4 = 63
	aqG = bqE & M4
	bqF = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+3)))
	aqH = bqF & M4
	bqG = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+2)))
	aqI = bqG & M4
	if ni&4 == 0 {
		goto zO
	}
	bqH = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+5)))
	aqK = 6
	aqL = jd + aqK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aqL
	qa = bqH&63 | (ni<<30&1073741824 | Cf<<24 | aqI<<18 | aqH<<12 | aqG<<(uint(aqK)%32))
	qb = aqL
bB:
	switch qa - 10 {
	case 0:
		goto cZ
	case 1, 2:
		goto f9
	case 3:
		goto zP
	default:
	}
	if uint32(qa-8232) < 2 {
		goto f9
	}
	if qa != 133 {
		goto j
	}
f9:
	bqI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+62)))
	if bqI == 2 {
		goto j
	}
cZ:
	M2 = M2 + 1
	goto zJ
yP:
	aqz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bqv = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bqv-ey) < uint32(aqz) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aqz + ey
	eA = fo
	goto l
yO:
	M0 = 1
zQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(M0) {
		eA = fo
		goto l
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bqq = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(M1) < uint32(bqq) {
		goto zR
	}
	aqx = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aqx == 0 {
		goto j
	}
	bqt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(M1) <= uint32(bqt) {
		goto zS
	}
zT:
	aqy = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aqy
	if aqx == aqy {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
yN:
	aqf = ey
	MY = 1
zU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aqf) < uint32(MY) {
		eA = fo
		goto l
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(Ce) <= uint32(iI) {
		goto zV
	}
	aqi = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if aqi != 0 {
		goto zW
	}
	aqu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(Ce-aqu) < uint32(iI) {
		oW = iI
		goto dZ
	}
	bqd = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	bqe = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bqd != bqe {
		oW = iI
		goto dZ
	}
	if aqu == 1 {
		goto j
	}
	bqf = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+1)))
	bqg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+149)))
	if bqf == bqg {
		goto m
	}
	oW = iI
dZ:
	aqv = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aqv == 0 {
		sS = oW
		goto bC
	}
	bqh = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(oW+1) < uint32(bqh) {
		sS = oW
		goto bC
	}
	bqi = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if bqi != 0 {
		sS = oW
		goto bC
	}
	bqj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bqj != 2 {
		sS = oW
		goto bC
	}
	bqk = int32(*(*uint8)(unsafe.Add(a, uint32(oW))))
	bql = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bqk != bql {
		sS = oW
		goto bC
	}
	aqw = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aqw
	if aqv != aqw {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	bqm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sS = bqm
bC:
	xl = sS + 1
zX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xl
	bqn = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bqn) <= uint32(xl) {
		goto zY
	}
	bqo = int32(*(*int8)(unsafe.Add(a, uint32(xl))))
	if bqo < -64 {
		xl = xl + 1
		goto zX
	}
zY:
	bqp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aqf = bqp
	MY = MY + 1
	goto zU
zV:
	aqg = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aqg == 0 {
		goto j
	}
	bp0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(iI) <= uint32(bp0) {
		goto zZ
	}
z0:
	aqh = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aqh
	if aqg == aqh {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
zZ:
	bp1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bp1 == 0 {
		goto j
	}
	goto z0
zW:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	if base.B2i32(af == 0)|base.B2i32(uint32(nh) < 192) != 0 {
		pB = nh
		goto bD
	}
	bp2 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+1)))
	xk = bp2 & 63
	if nh&32 == 0 {
		goto z1
	}
	if nh&16 == 0 {
		goto z2
	}
	if nh&8 == 0 {
		goto z3
	}
	bp6 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+4)))
	MZ = 63
	aqk = bp6 & MZ
	bp7 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+3)))
	aql = bp7 & MZ
	bp8 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+2)))
	aqm = bp8 & MZ
	if nh&4 == 0 {
		goto z4
	}
	bp9 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+5)))
	pB = bp9&63 | (nh<<30&1073741824 | xk<<24 | aqm<<18 | aql<<12 | aqk<<6)
bD:
	if aqi == 2 {
		goto z5
	}
	aqp = 1
	switch pB - 10 {
	case 0, 1, 2:
		p9 = aqp
		goto W
	case 3:
		goto z6
	default:
	}
	if uint32(pB-8232) < 2 {
		goto z7
	}
	if pB == 133 {
		goto z8
	}
	aqt = 0
z9:
	if aqt != 0 {
		goto j
	}
	bqc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oW = bqc
	goto dZ
z1:
	pB = nh<<6&1984 | xk
	goto bD
z2:
	bp3 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+2)))
	pB = bp3&63 | (nh<<12&61440 | xk<<6)
	goto bD
z3:
	bp4 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+3)))
	aqj = 63
	bp5 = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+2)))
	pB = bp4&aqj | (nh<<18&1835008 | xk<<12 | bp5&aqj<<6)
	goto bD
z4:
	pB = nh<<24&50331648 | xk<<18 | aqm<<12 | aql<<6 | aqk
	goto bD
ga:
	aqt = aqs
	goto z9
W:
	*(*int32)(unsafe.Add(a, uint32(ag))) = p9
	aqs = 1
	goto ga
z5:
	aqn = 1
	switch pB - 10 {
	case 0:
		p9 = aqn
		goto W
	default:
		aqs = 0
		goto ga
	case 3:
	}
	if uint32(Ce-1) <= uint32(iI) {
		p9 = aqn
		goto W
	}
	bqa = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+1)))
	if bqa == 10 {
		goto Aa
	}
	aqo = 1
Ab:
	p9 = aqo
	goto W
Aa:
	aqo = 2
	goto Ab
z7:
	p9 = 3
	goto W
z8:
	if af != 0 {
		goto Ac
	}
	aqr = 1
Ad:
	p9 = aqr
	goto W
z6:
	if uint32(Ce-1) <= uint32(iI) {
		p9 = aqp
		goto W
	}
	bqb = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+1)))
	if bqb == 10 {
		goto Ae
	}
	aqq = 1
Af:
	p9 = aqq
	goto W
Ae:
	aqq = 2
	goto Af
Ac:
	aqr = 2
	goto Ad
zR:
	xm = M1 + 1
Ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xm
	bqr = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bqr) <= uint32(xm) {
		goto Ah
	}
	bqs = int32(*(*int8)(unsafe.Add(a, uint32(xm))))
	if bqs < -64 {
		xm = xm + 1
		goto Ag
	}
Ah:
	M0 = M0 + 1
	goto zQ
zS:
	bqu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bqu == 0 {
		goto j
	}
	goto zT
zK:
	aqA = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aqA == 0 {
		goto j
	}
	bqx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jd) <= uint32(bqx) {
		goto Ai
	}
Aj:
	aqB = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aqB
	if aqA == aqB {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Ai:
	bqy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bqy == 0 {
		goto j
	}
	goto Aj
zL:
	aqC = jd + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aqC
	bqz = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+1)))
	qa = ni<<6&1984 | bqz&63
	qb = aqC
	goto bB
zM:
	bqB = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+2)))
	aqD = jd + 3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aqD
	qa = bqB&63 | (ni<<12&61440 | Cf<<6)
	qb = aqD
	goto bB
zN:
	bqC = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+3)))
	bqD = int32(*(*uint8)(unsafe.Add(a, uint32(jd)+2)))
	aqE = jd + 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aqE
	aqF = 63
	qa = bqC&aqF | (ni<<18&1835008 | Cf<<12 | bqD&aqF<<6)
	qb = aqE
	goto bB
zO:
	aqJ = jd + 5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aqJ
	qa = ni<<24&50331648 | Cf<<18 | aqI<<12 | aqH<<6 | aqG
	qb = aqJ
	goto bB
zP:
	bqJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bqJ) <= uint32(qb) {
		goto cZ
	}
	bqK = int32(*(*uint8)(unsafe.Add(a, uint32(qb))))
	if bqK != 10 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qb + 1
	goto cZ
zE:
	aqM = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aqM == 0 {
		goto j
	}
	bqM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(je) <= uint32(bqM) {
		goto Ak
	}
Al:
	aqN = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aqN
	if aqM == aqN {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Ak:
	bqN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bqN == 0 {
		goto j
	}
	goto Al
zF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je + 2
	bqO = int32(*(*uint8)(unsafe.Add(a, uint32(je)+1)))
	kn = nj<<6&1984 | bqO&63
	goto bA
zG:
	bqQ = int32(*(*uint8)(unsafe.Add(a, uint32(je)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je + 3
	kn = bqQ&63 | (nj<<12&61440 | Cg<<6)
	goto bA
zH:
	bqR = int32(*(*uint8)(unsafe.Add(a, uint32(je)+3)))
	bqS = int32(*(*uint8)(unsafe.Add(a, uint32(je)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je + 4
	aqP = 63
	kn = bqR&aqP | (nj<<18&1835008 | Cg<<12 | bqS&aqP<<6)
	goto bA
zI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je + 5
	kn = nj<<24&50331648 | Cg<<18 | aqS<<12 | aqR<<6 | aqQ
	goto bA
zy:
	aqU = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aqU == 0 {
		goto j
	}
	bqY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jf) <= uint32(bqY) {
		goto Am
	}
An:
	aqV = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aqV
	if aqU == aqV {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Am:
	bqZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bqZ == 0 {
		goto j
	}
	goto An
zz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jf + 2
	bq0 = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+1)))
	ko = nk<<6&1984 | bq0&63
	goto bz
zA:
	bq2 = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jf + 3
	ko = bq2&63 | (nk<<12&61440 | Ch<<6)
	goto bz
zB:
	bq3 = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+3)))
	bq4 = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jf + 4
	aqX = 63
	ko = bq3&aqX | (nk<<18&1835008 | Ch<<12 | bq4&aqX<<6)
	goto bz
zC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jf + 5
	ko = nk<<24&50331648 | Ch<<18 | aq0<<12 | aqZ<<6 | aqY
	goto bz
zs:
	aq2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aq2 == 0 {
		goto j
	}
	bra = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jg) <= uint32(bra) {
		goto Ao
	}
Ap:
	aq3 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aq3
	if aq2 == aq3 {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Ao:
	brb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if brb == 0 {
		goto j
	}
	goto Ap
zt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg + 2
	brc = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+1)))
	qc = nl<<6&1984 | brc&63
	goto by
zu:
	bre = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg + 3
	qc = bre&63 | (nl<<12&61440 | Ci<<6)
	goto by
zv:
	brf = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+3)))
	brg = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg + 4
	aq5 = 63
	qc = brf&aq5 | (nl<<18&1835008 | Ci<<12 | brg&aq5<<6)
	goto by
zw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg + 5
	qc = nl<<24&50331648 | Ci<<18 | aq8<<12 | aq7<<6 | aq6
	goto by
zm:
	ara = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ara == 0 {
		goto j
	}
	brm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jh) <= uint32(brm) {
		goto Aq
	}
Ar:
	arb = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = arb
	if ara == arb {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Aq:
	brn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if brn == 0 {
		goto j
	}
	goto Ar
zn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh + 2
	bro = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+1)))
	qd = nm<<6&1984 | bro&63
	goto bx
zo:
	brq = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh + 3
	qd = brq&63 | (nm<<12&61440 | Cj<<6)
	goto bx
zp:
	brr = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+3)))
	brs = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh + 4
	ard = 63
	qd = brr&ard | (nm<<18&1835008 | Cj<<12 | brs&ard<<6)
	goto bx
zq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh + 5
	qd = nm<<24&50331648 | Cj<<18 | arg<<12 | arf<<6 | are
	goto bx
ze:
	ari = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ari == 0 {
		goto j
	}
	bry = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ji) <= uint32(bry) {
		goto As
	}
At:
	arj = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = arj
	if ari == arj {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
As:
	brz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if brz == 0 {
		goto j
	}
	goto At
zf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ji + 2
	brA = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+1)))
	rq = nn<<6&1984 | brA&63
	goto bw
zg:
	brC = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ji + 3
	rq = brC&63 | (nn<<12&61440 | Ck<<6)
	goto bw
zh:
	brD = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+3)))
	brE = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ji + 4
	arl = 63
	rq = brD&arl | (nn<<18&1835008 | Ck<<12 | brE&arl<<6)
	goto bw
zi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ji + 5
	rq = nn<<24&50331648 | Ck<<18 | aro<<12 | arn<<6 | arm
	goto bw
zj:
	brJ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	brK = int32(*(*uint8)(unsafe.Add(a, uint32(brJ+rq))))
	if brK&8 != 0 {
		goto j
	}
	goto zk
zc:
	arq = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if arq == 0 {
		goto j
	}
	brM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cl) <= uint32(brM) {
		goto Au
	}
Av:
	arr = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = arr
	if arq == arr {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Au:
	brN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if brN == 0 {
		goto j
	}
	goto Av
y6:
	aru = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aru == 0 {
		goto j
	}
	brR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cm) <= uint32(brR) {
		goto Aw
	}
Ax:
	arv = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = arv
	if aru == arv {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Aw:
	brS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if brS == 0 {
		goto j
	}
	goto Ax
y7:
	brT = *(*int32)(unsafe.Add(a, uint32(g)+48))
	brU = int32(*(*uint8)(unsafe.Add(a, uint32(brT+arx))))
	if brU&1 != 0 {
		qf = arw
		goto V
	}
	goto y8
y4:
	ary = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ary == 0 {
		goto j
	}
	brY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cn) <= uint32(brY) {
		goto Ay
	}
Az:
	arz = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = arz
	if ary == arz {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Ay:
	brZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if brZ == 0 {
		goto j
	}
	goto Az
yY:
	arC = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if arC == 0 {
		goto j
	}
	br3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Co) <= uint32(br3) {
		goto AA
	}
AB:
	arD = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = arD
	if arC == arD {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
AA:
	br4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if br4 == 0 {
		goto j
	}
	goto AB
yZ:
	br5 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	br6 = int32(*(*uint8)(unsafe.Add(a, uint32(br5+arF))))
	if br6&16 != 0 {
		qf = arE
		goto V
	}
	goto y0
yW:
	arG = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if arG == 0 {
		goto j
	}
	bsa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cp) <= uint32(bsa) {
		goto AC
	}
AD:
	arH = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = arH
	if arG == arH {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
AC:
	bsb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bsb == 0 {
		goto j
	}
	goto AD
qo:
	NA = 1
AE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(NA) {
		eA = fo
		goto l
	}
	CA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	btr = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(btr) <= uint32(CA) {
		goto AF
	}
	btu = *(*int32)(unsafe.Add(a, uint32(g)+48))
	btv = int32(*(*uint8)(unsafe.Add(a, uint32(CA))))
	btw = int32(*(*uint8)(unsafe.Add(a, uint32(btu+btv))))
	if btw&16 == 0 {
		goto x
	}
	asz = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = CA + asz
	NA = NA + asz
	goto AE
qn:
	Nz = 1
AG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nz) {
		eA = fo
		goto l
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	btl = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(btl) <= uint32(Cz) {
		goto AH
	}
	bto = *(*int32)(unsafe.Add(a, uint32(g)+48))
	btp = int32(*(*uint8)(unsafe.Add(a, uint32(Cz))))
	btq = int32(*(*uint8)(unsafe.Add(a, uint32(bto+btp))))
	if btq&16 != 0 {
		goto x
	}
	asw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cz + asw
	Nz = Nz + asw
	goto AG
qm:
	Ny = 1
AI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Ny) {
		eA = fo
		goto l
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	btf = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(btf) <= uint32(Cy) {
		goto AJ
	}
	bti = *(*int32)(unsafe.Add(a, uint32(g)+48))
	btj = int32(*(*uint8)(unsafe.Add(a, uint32(Cy))))
	btk = int32(*(*uint8)(unsafe.Add(a, uint32(bti+btj))))
	if btk&1 == 0 {
		goto x
	}
	ast = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cy + ast
	Ny = Ny + ast
	goto AI
ql:
	Nx = 1
AK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nx) {
		eA = fo
		goto l
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bs9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bs9) <= uint32(Cx) {
		goto AL
	}
	btc = *(*int32)(unsafe.Add(a, uint32(g)+48))
	btd = int32(*(*uint8)(unsafe.Add(a, uint32(Cx))))
	bte = int32(*(*uint8)(unsafe.Add(a, uint32(btc+btd))))
	if bte&1 != 0 {
		goto j
	}
	asq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cx + asq
	Nx = Nx + asq
	goto AK
qk:
	Nw = 1
AM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nw) {
		eA = fo
		goto l
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bs3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bs3) <= uint32(Cw) {
		goto AN
	}
	bs6 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bs7 = int32(*(*uint8)(unsafe.Add(a, uint32(Cw))))
	bs8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs6+bs7))))
	if bs8&8 == 0 {
		goto j
	}
	asn = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cw + asn
	Nw = Nw + asn
	goto AM
qj:
	Nv = 1
AO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nv) {
		eA = fo
		goto l
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bsX = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bsX) <= uint32(Cv) {
		goto AP
	}
	bs0 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bs1 = int32(*(*uint8)(unsafe.Add(a, uint32(Cv))))
	bs2 = int32(*(*uint8)(unsafe.Add(a, uint32(bs0+bs1))))
	if bs2&8 != 0 {
		goto j
	}
	ask = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cv + ask
	Nv = Nv + ask
	goto AO
qv:
	Nu = 1
AQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nu) {
		eA = fo
		goto l
	}
	Cu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bsU = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bsU) <= uint32(Cu) {
		goto AR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cu + 1
	ash = int32(*(*uint8)(unsafe.Add(a, uint32(Cu))))
	if base.B2i32(4 <= uint32(ash-10))&base.B2i32(ash != 133) != 0 {
		goto x
	}
	Nu = Nu + 1
	goto AQ
qu:
	Nt = 1
AS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nt) {
		eA = fo
		goto l
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bsR = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bsR) <= uint32(Ct) {
		goto AT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ct + 1
	ase = int32(*(*uint8)(unsafe.Add(a, uint32(Ct))))
	if base.B2i32(uint32(ase-10) < 4)|base.B2i32(ase == 133) != 0 {
		goto x
	}
	Nt = Nt + 1
	goto AS
qt:
	Nr = 1
AU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nr) {
		eA = fo
		goto l
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bsO = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bsO) <= uint32(Cs) {
		goto AV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cs + 1
	Ns = int32(*(*uint8)(unsafe.Add(a, uint32(Cs))))
	if base.B2i32(base.B2i32(Ns == 9)|base.B2i32(Ns == 160) == 0)&base.B2i32(Ns != 32) != 0 {
		goto x
	}
	Nr = Nr + 1
	goto AU
qs:
	Np = 1
AW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Np) {
		eA = fo
		goto l
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bsL = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bsL) <= uint32(Cr) {
		goto AX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cr + 1
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(Cr))))
	if base.B2i32(Nq == 9)|base.B2i32(Nq == 32)|base.B2i32(Nq == 160) != 0 {
		goto x
	}
	Np = Np + 1
	goto AW
qr:
	Nn = 1
AY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ey) < uint32(Nn) {
		eA = fo
		goto l
	}
	xq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bsF = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bsF) <= uint32(xq) {
		goto AZ
	}
	No = xq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = No
	ar7 = int32(*(*uint8)(unsafe.Add(a, uint32(xq))))
	switch ar7 - 10 {
	case 0:
		goto c0
	case 1, 2:
		goto A0
	case 3:
		goto A1
	default:
	}
	if ar7 != 133 {
		goto j
	}
A0:
	bsI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+62)))
	if bsI == 2 {
		goto j
	}
c0:
	Nn = Nn + 1
	goto AY
qq:
	Nm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bsC = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bsC-ey) < uint32(Nm) {
		goto A2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nm + ey
	eA = fo
	goto l
qp:
	arK = ey
	Nk = 1
A3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(arK) < uint32(Nk) {
		eA = fo
		goto l
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(Cq) <= uint32(iJ) {
		goto A4
	}
	arN = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if arN != 0 {
		goto A5
	}
	arZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(Cq-arZ) < uint32(iJ) {
		oX = iJ
		goto d0
	}
	bsr = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	bss = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bsr != bss {
		oX = iJ
		goto d0
	}
	if arZ == 1 {
		goto j
	}
	bst = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+1)))
	bsu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+149)))
	if bst == bsu {
		goto j
	}
	oX = iJ
d0:
	ar0 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ar0 == 0 {
		sT = oX
		goto bE
	}
	bsv = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(oX+1) < uint32(bsv) {
		sT = oX
		goto bE
	}
	bsw = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if bsw != 0 {
		sT = oX
		goto bE
	}
	bsx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bsx != 2 {
		sT = oX
		goto bE
	}
	bsy = int32(*(*uint8)(unsafe.Add(a, uint32(oX))))
	bsz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bsy != bsz {
		sT = oX
		goto bE
	}
	ar1 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ar1
	if ar0 != ar1 {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	bsA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sT = bsA
bE:
	ar2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sT + ar2
	bsB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	arK = bsB
	Nk = Nk + ar2
	goto A3
A4:
	arL = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if arL == 0 {
		goto j
	}
	bse = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(iJ) <= uint32(bse) {
		goto A6
	}
A7:
	arM = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = arM
	if arL == arM {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
A6:
	bsf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bsf == 0 {
		goto j
	}
	goto A7
A5:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	if base.B2i32(af == 0)|base.B2i32(uint32(no) < 192) != 0 {
		pC = no
		goto bF
	}
	bsg = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+1)))
	xp = bsg & 63
	if no&32 == 0 {
		goto A8
	}
	if no&16 == 0 {
		goto A9
	}
	if no&8 == 0 {
		goto Ba
	}
	bsk = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+4)))
	Nl = 63
	arP = bsk & Nl
	bsl = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+3)))
	arQ = bsl & Nl
	bsm = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+2)))
	arR = bsm & Nl
	if no&4 == 0 {
		goto Bb
	}
	bsn = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+5)))
	pC = bsn&63 | (no<<30&1073741824 | xp<<24 | arR<<18 | arQ<<12 | arP<<6)
bF:
	if arN == 2 {
		goto Bc
	}
	arU = 1
	switch pC - 10 {
	case 0, 1, 2:
		qe = arU
		goto X
	case 3:
		goto Bd
	default:
	}
	if uint32(pC-8232) < 2 {
		goto Be
	}
	if pC == 133 {
		goto Bf
	}
	arY = 0
Bg:
	if arY != 0 {
		goto j
	}
	bsq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oX = bsq
	goto d0
A8:
	pC = no<<6&1984 | xp
	goto bF
A9:
	bsh = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+2)))
	pC = bsh&63 | (no<<12&61440 | xp<<6)
	goto bF
Ba:
	bsi = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+3)))
	arO = 63
	bsj = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+2)))
	pC = bsi&arO | (no<<18&1835008 | xp<<12 | bsj&arO<<6)
	goto bF
Bb:
	pC = no<<24&50331648 | xp<<18 | arR<<12 | arQ<<6 | arP
	goto bF
gb:
	arY = arX
	goto Bg
X:
	*(*int32)(unsafe.Add(a, uint32(ag))) = qe
	arX = 1
	goto gb
Bc:
	arS = 1
	switch pC - 10 {
	case 0:
		qe = arS
		goto X
	default:
		arX = 0
		goto gb
	case 3:
	}
	if uint32(Cq-1) <= uint32(iJ) {
		qe = arS
		goto X
	}
	bso = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+1)))
	if bso == 10 {
		goto Bh
	}
	arT = 1
Bi:
	qe = arT
	goto X
Bh:
	arT = 2
	goto Bi
Be:
	qe = 3
	goto X
Bf:
	if af != 0 {
		goto Bj
	}
	arW = 1
Bk:
	qe = arW
	goto X
Bd:
	if uint32(Cq-1) <= uint32(iJ) {
		qe = arU
		goto X
	}
	bsp = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+1)))
	if bsp == 10 {
		goto Bl
	}
	arV = 1
Bm:
	qe = arV
	goto X
Bl:
	arV = 2
	goto Bm
Bj:
	arW = 2
	goto Bk
A2:
	ar3 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ar3 == 0 {
		goto j
	}
	bsD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Nm) <= uint32(bsD) {
		goto Bn
	}
Bo:
	ar4 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ar4
	if ar3 == ar4 {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Bn:
	bsE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bsE == 0 {
		goto j
	}
	goto Bo
AZ:
	ar5 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ar5 == 0 {
		goto j
	}
	bsG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xq) <= uint32(bsG) {
		goto Bp
	}
Bq:
	ar6 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ar6
	if ar5 == ar6 {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Bp:
	bsH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bsH == 0 {
		goto j
	}
	goto Bq
A1:
	bsJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bsJ) <= uint32(No) {
		goto c0
	}
	bsK = int32(*(*uint8)(unsafe.Add(a, uint32(No))))
	if bsK != 10 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xq + 2
	goto c0
AX:
	ar8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ar8 == 0 {
		goto j
	}
	bsM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cr) <= uint32(bsM) {
		goto Br
	}
Bs:
	ar9 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ar9
	if ar8 == ar9 {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Br:
	bsN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bsN == 0 {
		goto j
	}
	goto Bs
AV:
	asa = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asa == 0 {
		goto j
	}
	bsP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cs) <= uint32(bsP) {
		goto Bt
	}
Bu:
	asb = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asb
	if asa == asb {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Bt:
	bsQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bsQ == 0 {
		goto j
	}
	goto Bu
AT:
	asc = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asc == 0 {
		goto j
	}
	bsS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Ct) <= uint32(bsS) {
		goto Bv
	}
Bw:
	asd = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asd
	if asc == asd {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Bv:
	bsT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bsT == 0 {
		goto j
	}
	goto Bw
AR:
	asf = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asf == 0 {
		goto j
	}
	bsV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cu) <= uint32(bsV) {
		goto Bx
	}
By:
	asg = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asg
	if asf == asg {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Bx:
	bsW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bsW == 0 {
		goto j
	}
	goto By
AP:
	asi = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asi == 0 {
		goto j
	}
	bsY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cv) <= uint32(bsY) {
		goto Bz
	}
BA:
	asj = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asj
	if asi == asj {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Bz:
	bsZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bsZ == 0 {
		goto j
	}
	goto BA
AN:
	asl = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asl == 0 {
		goto j
	}
	bs4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cw) <= uint32(bs4) {
		goto BB
	}
BC:
	asm = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asm
	if asl == asm {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
BB:
	bs5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bs5 == 0 {
		goto j
	}
	goto BC
AL:
	aso = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aso == 0 {
		goto x
	}
	bta = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cx) <= uint32(bta) {
		goto BD
	}
BE:
	asp = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asp
	if aso == asp {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
BD:
	btb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if btb == 0 {
		goto j
	}
	goto BE
AJ:
	asr = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asr == 0 {
		goto x
	}
	btg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cy) <= uint32(btg) {
		goto BF
	}
BG:
	ass = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ass
	if asr == ass {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
BF:
	bth = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bth == 0 {
		goto x
	}
	goto BG
AH:
	asu = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asu == 0 {
		goto x
	}
	btm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Cz) <= uint32(btm) {
		goto BH
	}
BI:
	asv = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asv
	if asu == asv {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
BH:
	btn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if btn == 0 {
		goto x
	}
	goto BI
AF:
	asx = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asx == 0 {
		goto x
	}
	bts = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(CA) <= uint32(bts) {
		goto BJ
	}
BK:
	asy = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asy
	if asx == asy {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
BJ:
	btt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if btt == 0 {
		goto x
	}
	goto BK
wP:
	asC = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asC == 0 {
		kZ = CB
		goto C
	}
	bty = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jj) <= uint32(bty) {
		goto BL
	}
BM:
	asD = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asD
	if asC == asD {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = CB
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
BL:
	btz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if btz == 0 {
		kZ = CB
		goto C
	}
	goto BM
wQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jj + 2
	btA = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+1)))
	rr = np<<6&1984 | btA&63
	goto bm
wR:
	btC = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jj + 3
	rr = btC&63 | (np<<12&61440 | CC<<6)
	goto bm
wS:
	btD = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+3)))
	btE = int32(*(*uint8)(unsafe.Add(a, uint32(jj)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jj + 4
	asF = 63
	rr = btD&asF | (np<<18&1835008 | CC<<12 | btE&asF<<6)
	goto bm
wT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jj + 5
	rr = np<<24&50331648 | CC<<18 | asI<<12 | asH<<6 | asG
	goto bm
wI:
	CD = 0
	asO = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asO == CD {
		kZ = CD
		goto C
	}
	btO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jk) <= uint32(btO) {
		goto BN
	}
BO:
	asP = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asP
	if asO == asP {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = CD
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
BN:
	btP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if btP == 0 {
		kZ = CD
		goto C
	}
	goto BO
wJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jk + 2
	btQ = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+1)))
	rs = nq<<6&1984 | btQ&63
	goto bl
wK:
	btS = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jk + 3
	rs = btS&63 | (nq<<12&61440 | CE<<6)
	goto bl
wL:
	btT = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+3)))
	btU = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jk + 4
	asR = 63
	rs = btT&asR | (nq<<18&1835008 | CE<<12 | btU&asR<<6)
	goto bl
wM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jk + 5
	rs = nq<<24&50331648 | CE<<18 | asU<<12 | asT<<6 | asS
	goto bl
wz:
	asW = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if asW == 0 {
		goto m
	}
	bt3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jl) <= uint32(bt3) {
		goto BP
	}
BQ:
	asX = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = asX
	if asW == asX {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
BP:
	bt4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bt4 == 0 {
		goto m
	}
	goto BQ
wA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jl + 2
	bt5 = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+1)))
	oY = nr<<6&1984 | bt5&63
	goto bk
wB:
	bt7 = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jl + 3
	oY = bt7&63 | (nr<<12&61440 | CF<<6)
	goto bk
wC:
	bt8 = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+3)))
	bt9 = int32(*(*uint8)(unsafe.Add(a, uint32(jl)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jl + 4
	asZ = 63
	oY = bt8&asZ | (nr<<18&1835008 | CF<<12 | bt9&asZ<<6)
	goto bk
wD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jl + 5
	oY = nr<<24&50331648 | CF<<18 | as2<<12 | as1<<6 | as0
	goto bk
wE:
	if base.B2i32(ho == 15)^base.B2i32(uint32(oY) < 57344) != 0 {
		goto m
	}
	goto wF
wp:
	as4 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if as4 == 0 {
		goto m
	}
	buf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jm) <= uint32(buf) {
		goto BR
	}
BS:
	as5 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = as5
	if as4 == as5 {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
BR:
	bug = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bug == 0 {
		goto m
	}
	goto BS
wq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jm + 2
	buh = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+1)))
	rt = ns<<6&1984 | buh&63
	goto bj
wr:
	buj = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jm + 3
	rt = buj&63 | (ns<<12&61440 | CG<<6)
	goto bj
ws:
	buk = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+3)))
	bul = int32(*(*uint8)(unsafe.Add(a, uint32(jm)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jm + 4
	as7 = 63
	rt = buk&as7 | (ns<<18&1835008 | CG<<12 | bul&as7<<6)
	goto bj
wt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jm + 5
	rt = ns<<24&50331648 | CG<<18 | ata<<12 | as9<<6 | as8
	goto bj
wv:
	if ho != 15 {
		goto m
	}
	goto ww
wh:
	atd = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if atd == 0 {
		goto m
	}
	bur = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jn) <= uint32(bur) {
		goto BT
	}
BU:
	ate = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ate
	if atd == ate {
		cf = h
		cg = ev
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
BT:
	bus = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bus == 0 {
		goto m
	}
	goto BU
wi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jn + 2
	but = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+1)))
	ru = nt<<6&1984 | but&63
	goto bi
wj:
	buv = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jn + 3
	ru = buv&63 | (nt<<12&61440 | CH<<6)
	goto bi
wk:
	buw = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+3)))
	bux = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jn + 4
	atg = 63
	ru = buw&atg | (nt<<18&1835008 | CH<<12 | bux&atg<<6)
	goto bi
wl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jn + 5
	ru = nt<<24&50331648 | CH<<18 | atj<<12 | ati<<6 | ath
	goto bi
f6:
	if ho == 15 {
		goto m
	}
	goto wm
vY:
	kp = 0
	if kp <= eA {
		goto BV
	}
	buF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if buF == 22 {
		We = h
		Wf = i
		Wg = j
		Wh = k
		Wi = f
		Wj = l
		IT = b
		Wk = kp
		Wl = g
		Wm = W
		Wn = X
		Wo = Y
		Wp = Z
		Wq = aa
		Wr = n
		Ws = ad
		Wt = o
		Wu = p
		Wv = ag
		Ww = q
		Wx = ar
		Wy = af
		Wz = e
		WA = r
		WB = s
		WC = au
		WD = t
		WE = u
		WF = v
		WG = w
		WH = ai
		WI = x
		WJ = y
		WK = z
		WL = A
		WM = B
		WN = C
		WO = D
		WP = E
		WQ = F
		WR = aj
		WS = G
		WT = H
		WU = as
		WV = at
		WW = I
		WX = J
		WY = K
		WZ = L
		W0 = N
		W1 = ak
		W2 = al
		W3 = aq
		W4 = am
		W5 = O
		W6 = P
		W7 = Q
		W8 = R
		W9 = S
		Xa = T
		Xb = U
		Xc = V
		Xd = an
		Xe = ao
		Xf = ap
		goto dw
	}
	NL = 0
	if ad == NL {
		ht = h
		hu = NL
		hv = i
		hw = j
		hx = k
		hy = f
		hz = l
		hp = b
		hA = g
		hB = W
		hC = X
		hD = Y
		hE = Z
		hF = aa
		hG = n
		hH = ad
		hI = o
		hJ = p
		hK = ag
		hL = q
		hM = ar
		hN = af
		hO = e
		hP = r
		hQ = s
		hR = au
		hS = t
		hT = u
		hU = v
		hV = w
		hW = ai
		hX = x
		hY = y
		hZ = z
		h0 = A
		h1 = B
		h2 = C
		h3 = D
		h4 = E
		h5 = F
		h6 = aj
		h7 = G
		h8 = H
		h9 = as
		ia = at
		ib = I
		ic = J
		id = K
		ie = L
		ig = N
		ih = ak
		ii = al
		ij = aq
		ik = am
		il = O
		im = P
		in = Q
		io = R
		ip = S
		iq = T
		ir = U
		is = V
		it = an
		iu = ao
		iv = ap
		goto q
	}
	fr = h
	fs = NL
	ft = i
	fu = j
	fv = k
	fw = f
	fx = l
	fp = b
	fy = g
	fz = W
	fA = X
	fB = Y
	fC = Z
	fD = aa
	fE = n
	fF = ad
	fG = o
	fH = p
	fI = ag
	fJ = q
	fK = ar
	fL = af
	fM = e
	fN = r
	fO = s
	fP = au
	fQ = t
	fR = u
	fS = v
	fT = w
	fU = ai
	fV = x
	fW = y
	fX = z
	fY = A
	fZ = B
	f0 = C
	f1 = D
	f2 = E
	f3 = F
	f4 = aj
	f5 = G
	f6 = H
	f7 = as
	f8 = at
	f9 = I
	ga = J
	gb = K
	gc = L
	gd = N
	ge = ak
	gf = al
	gg = aq
	gh = am
	gi = O
	gj = P
	gk = Q
	gl = R
	gm = S
	gn = T
	gp = U
	gq = V
	gr = an
	gs = ao
	gt = ap
	goto n
BV:
	switch eA {
	case 0:
		a5J = h
		a5K = i
		a5L = j
		a5M = k
		a5N = f
		a5O = l
		Xs = b
		a5P = eA
		a5Q = g
		a5R = W
		a5S = X
		a5T = Y
		a5U = Z
		a5V = aa
		a5W = n
		a5X = ad
		a5Y = o
		a5Z = p
		a50 = ag
		a51 = q
		a52 = ar
		a53 = af
		a54 = e
		a55 = r
		a56 = s
		a57 = au
		a58 = t
		a59 = u
		a6a = v
		a6b = w
		a6c = ai
		a6d = x
		a6e = y
		a6f = z
		a6g = A
		a6h = B
		a6i = C
		a6j = D
		a6k = E
		a6l = F
		a6m = aj
		a6n = G
		a6o = H
		a6p = as
		a6q = at
		a6r = I
		a6s = J
		a6t = K
		a6u = L
		a6v = N
		a6w = ak
		a6x = al
		a6y = aq
		a6z = am
		a6A = O
		a6B = P
		a6C = Q
		a6D = R
		a6E = S
		a6F = T
		a6G = U
		a6H = V
		a6I = an
		a6J = ao
		a6K = ap
		goto e5
	case 1:
		a4H = h
		a4I = i
		a4J = j
		a4K = k
		a4L = f
		a4M = l
		Xr = b
		a4N = kp
		a4O = g
		a4P = W
		a4Q = X
		a4R = Y
		a4S = Z
		a4T = aa
		a4U = n
		a4V = ad
		a4W = o
		a4X = p
		a4Y = ag
		a4Z = q
		a40 = ar
		a41 = af
		a42 = e
		a43 = r
		a44 = s
		a45 = au
		a46 = t
		a47 = u
		a48 = v
		a49 = w
		a5a = ai
		a5b = x
		a5c = y
		a5d = z
		a5e = A
		a5f = B
		a5g = C
		a5h = D
		a5i = E
		a5j = F
		a5k = aj
		a5l = G
		a5m = H
		a5n = as
		a5o = at
		a5p = I
		a5q = J
		a5r = K
		a5s = L
		a5t = N
		a5u = ak
		a5v = al
		a5w = aq
		a5x = am
		a5y = O
		a5z = P
		a5A = Q
		a5B = R
		a5C = S
		a5D = T
		a5E = U
		a5F = V
		a5G = an
		a5H = ao
		a5I = ap
		goto e6
	case 2:
		a3F = h
		a3G = i
		a3H = j
		a3I = k
		a3J = f
		a3K = l
		Xq = b
		a3L = kp
		a3M = g
		a3N = W
		a3O = X
		a3P = Y
		a3Q = Z
		a3R = aa
		a3S = n
		a3T = ad
		a3U = o
		a3V = p
		a3W = ag
		a3X = q
		a3Y = ar
		a3Z = af
		a30 = e
		a31 = r
		a32 = s
		a33 = au
		a34 = t
		a35 = u
		a36 = v
		a37 = w
		a38 = ai
		a39 = x
		a4a = y
		a4b = z
		a4c = A
		a4d = B
		a4e = C
		a4f = D
		a4g = E
		a4h = F
		a4i = aj
		a4j = G
		a4k = H
		a4l = as
		a4m = at
		a4n = I
		a4o = J
		a4p = K
		a4q = L
		a4r = N
		a4s = ak
		a4t = al
		a4u = aq
		a4v = am
		a4w = O
		a4x = P
		a4y = Q
		a4z = R
		a4A = S
		a4B = T
		a4C = U
		a4D = V
		a4E = an
		a4F = ao
		a4G = ap
		goto e7
	case 3:
		a2D = h
		a2E = i
		a2F = j
		a2G = k
		a2H = f
		a2I = l
		Xp = b
		a2J = kp
		a2K = g
		a2L = W
		a2M = X
		a2N = Y
		a2O = Z
		a2P = aa
		a2Q = n
		a2R = ad
		a2S = o
		a2T = p
		a2U = ag
		a2V = q
		a2W = ar
		a2X = af
		a2Y = e
		a2Z = r
		a20 = s
		a21 = au
		a22 = t
		a23 = u
		a24 = v
		a25 = w
		a26 = ai
		a27 = x
		a28 = y
		a29 = z
		a3a = A
		a3b = B
		a3c = C
		a3d = D
		a3e = E
		a3f = F
		a3g = aj
		a3h = G
		a3i = H
		a3j = as
		a3k = at
		a3l = I
		a3m = J
		a3n = K
		a3o = L
		a3p = N
		a3q = ak
		a3r = al
		a3s = aq
		a3t = am
		a3u = O
		a3v = P
		a3w = Q
		a3x = R
		a3y = S
		a3z = T
		a3A = U
		a3B = V
		a3C = an
		a3D = ao
		a3E = ap
		goto e8
	case 4:
		a1B = h
		a1C = i
		a1D = j
		a1E = k
		a1F = f
		a1G = l
		Xo = b
		a1H = kp
		a1I = g
		a1J = W
		a1K = X
		a1L = Y
		a1M = Z
		a1N = aa
		a1O = n
		a1P = ad
		a1Q = o
		a1R = p
		a1S = ag
		a1T = q
		a1U = ar
		a1V = af
		a1W = e
		a1X = r
		a1Y = s
		a1Z = au
		a10 = t
		a11 = u
		a12 = v
		a13 = w
		a14 = ai
		a15 = x
		a16 = y
		a17 = z
		a18 = A
		a19 = B
		a2a = C
		a2b = D
		a2c = E
		a2d = F
		a2e = aj
		a2f = G
		a2g = H
		a2h = as
		a2i = at
		a2j = I
		a2k = J
		a2l = K
		a2m = L
		a2n = N
		a2o = ak
		a2p = al
		a2q = aq
		a2r = am
		a2s = O
		a2t = P
		a2u = Q
		a2v = R
		a2w = S
		a2x = T
		a2y = U
		a2z = V
		a2A = an
		a2B = ao
		a2C = ap
		goto e9
	case 5:
		a0z = h
		a0A = i
		a0B = j
		a0C = k
		a0D = f
		a0E = l
		Xn = b
		a0F = kp
		a0G = g
		a0H = W
		a0I = X
		a0J = Y
		a0K = Z
		a0L = aa
		a0M = n
		a0N = ad
		a0O = o
		a0P = p
		a0Q = ag
		a0R = q
		a0S = ar
		a0T = af
		a0U = e
		a0V = r
		a0W = s
		a0X = au
		a0Y = t
		a0Z = u
		a00 = v
		a01 = w
		a02 = ai
		a03 = x
		a04 = y
		a05 = z
		a06 = A
		a07 = B
		a08 = C
		a09 = D
		a1a = E
		a1b = F
		a1c = aj
		a1d = G
		a1e = H
		a1f = as
		a1g = at
		a1h = I
		a1i = J
		a1j = K
		a1k = L
		a1l = N
		a1m = ak
		a1n = al
		a1o = aq
		a1p = am
		a1q = O
		a1r = P
		a1s = Q
		a1t = R
		a1u = S
		a1v = T
		a1w = U
		a1x = V
		a1y = an
		a1z = ao
		a1A = ap
		goto fa
	case 6:
		aZx = h
		aZy = i
		aZz = j
		aZA = k
		aZB = f
		aZC = l
		Xm = b
		aZD = kp
		aZE = g
		aZF = W
		aZG = X
		aZH = Y
		aZI = Z
		aZJ = aa
		aZK = n
		aZL = ad
		aZM = o
		aZN = p
		aZO = ag
		aZP = q
		aZQ = ar
		aZR = af
		aZS = e
		aZT = r
		aZU = s
		aZV = au
		aZW = t
		aZX = u
		aZY = v
		aZZ = w
		aZ0 = ai
		aZ1 = x
		aZ2 = y
		aZ3 = z
		aZ4 = A
		aZ5 = B
		aZ6 = C
		aZ7 = D
		aZ8 = E
		aZ9 = F
		a0a = aj
		a0b = G
		a0c = H
		a0d = as
		a0e = at
		a0f = I
		a0g = J
		a0h = K
		a0i = L
		a0j = N
		a0k = ak
		a0l = al
		a0m = aq
		a0n = am
		a0o = O
		a0p = P
		a0q = Q
		a0r = R
		a0s = S
		a0t = T
		a0u = U
		a0v = V
		a0w = an
		a0x = ao
		a0y = ap
		goto fb
	case 7, 8:
		aYv = h
		aYw = i
		aYx = j
		aYy = k
		aYz = f
		aYA = l
		Xl = b
		aYB = kp
		aYC = g
		aYD = W
		aYE = X
		aYF = Y
		aYG = Z
		aYH = aa
		aYI = n
		aYJ = ad
		aYK = o
		aYL = p
		aYM = ag
		aYN = q
		aYO = ar
		aYP = af
		aYQ = e
		aYR = r
		aYS = s
		aYT = au
		aYU = t
		aYV = u
		aYW = v
		aYX = w
		aYY = ai
		aYZ = x
		aY0 = y
		aY1 = z
		aY2 = A
		aY3 = B
		aY4 = C
		aY5 = D
		aY6 = E
		aY7 = F
		aY8 = aj
		aY9 = G
		aZa = H
		aZb = as
		aZc = at
		aZd = I
		aZe = J
		aZf = K
		aZg = L
		aZh = N
		aZi = ak
		aZj = al
		aZk = aq
		aZl = am
		aZm = O
		aZn = P
		aZo = Q
		aZp = R
		aZq = S
		aZr = T
		aZs = U
		aZt = V
		aZu = an
		aZv = ao
		aZw = ap
		goto fc
	case 9:
		aXt = h
		aXu = i
		aXv = j
		aXw = k
		aXx = f
		aXy = l
		Xk = b
		aXz = kp
		aXA = g
		aXB = W
		aXC = X
		aXD = Y
		aXE = Z
		aXF = aa
		aXG = n
		aXH = ad
		aXI = o
		aXJ = p
		aXK = ag
		aXL = q
		aXM = ar
		aXN = af
		aXO = e
		aXP = r
		aXQ = s
		aXR = au
		aXS = t
		aXT = u
		aXU = v
		aXV = w
		aXW = ai
		aXX = x
		aXY = y
		aXZ = z
		aX0 = A
		aX1 = B
		aX2 = C
		aX3 = D
		aX4 = E
		aX5 = F
		aX6 = aj
		aX7 = G
		aX8 = H
		aX9 = as
		aYa = at
		aYb = I
		aYc = J
		aYd = K
		aYe = L
		aYf = N
		aYg = ak
		aYh = al
		aYi = aq
		aYj = am
		aYk = O
		aYl = P
		aYm = Q
		aYn = R
		aYo = S
		aYp = T
		aYq = U
		aYr = V
		aYs = an
		aYt = ao
		aYu = ap
		goto fe
	case 10:
		aWr = h
		aWs = i
		aWt = j
		aWu = k
		aWv = f
		aWw = l
		Xj = b
		aWx = kp
		aWy = g
		aWz = W
		aWA = X
		aWB = Y
		aWC = Z
		aWD = aa
		aWE = n
		aWF = ad
		aWG = o
		aWH = p
		aWI = ag
		aWJ = q
		aWK = ar
		aWL = af
		aWM = e
		aWN = r
		aWO = s
		aWP = au
		aWQ = t
		aWR = u
		aWS = v
		aWT = w
		aWU = ai
		aWV = x
		aWW = y
		aWX = z
		aWY = A
		aWZ = B
		aW0 = C
		aW1 = D
		aW2 = E
		aW3 = F
		aW4 = aj
		aW5 = G
		aW6 = H
		aW7 = as
		aW8 = at
		aW9 = I
		aXa = J
		aXb = K
		aXc = L
		aXd = N
		aXe = ak
		aXf = al
		aXg = aq
		aXh = am
		aXi = O
		aXj = P
		aXk = Q
		aXl = R
		aXm = S
		aXn = T
		aXo = U
		aXp = V
		aXq = an
		aXr = ao
		aXs = ap
		goto ff
	case 11:
		aVp = h
		aVq = i
		aVr = j
		aVs = k
		aVt = f
		aVu = l
		Xi = b
		aVv = kp
		aVw = g
		aVx = W
		aVy = X
		aVz = Y
		aVA = Z
		aVB = aa
		aVC = n
		aVD = ad
		aVE = o
		aVF = p
		aVG = ag
		aVH = q
		aVI = ar
		aVJ = af
		aVK = e
		aVL = r
		aVM = s
		aVN = au
		aVO = t
		aVP = u
		aVQ = v
		aVR = w
		aVS = ai
		aVT = x
		aVU = y
		aVV = z
		aVW = A
		aVX = B
		aVY = C
		aVZ = D
		aV0 = E
		aV1 = F
		aV2 = aj
		aV3 = G
		aV4 = H
		aV5 = as
		aV6 = at
		aV7 = I
		aV8 = J
		aV9 = K
		aWa = L
		aWb = N
		aWc = ak
		aWd = al
		aWe = aq
		aWf = am
		aWg = O
		aWh = P
		aWi = Q
		aWj = R
		aWk = S
		aWl = T
		aWm = U
		aWn = V
		aWo = an
		aWp = ao
		aWq = ap
		goto fg
	case 12:
		aUn = h
		aUo = i
		aUp = j
		aUq = k
		aUr = f
		aUs = l
		Xh = b
		aUt = kp
		aUu = g
		aUv = W
		aUw = X
		aUx = Y
		aUy = Z
		aUz = aa
		aUA = n
		aUB = ad
		aUC = o
		aUD = p
		aUE = ag
		aUF = q
		aUG = ar
		aUH = af
		aUI = e
		aUJ = r
		aUK = s
		aUL = au
		aUM = t
		aUN = u
		aUO = v
		aUP = w
		aUQ = ai
		aUR = x
		aUS = y
		aUT = z
		aUU = A
		aUV = B
		aUW = C
		aUX = D
		aUY = E
		aUZ = F
		aU0 = aj
		aU1 = G
		aU2 = H
		aU3 = as
		aU4 = at
		aU5 = I
		aU6 = J
		aU7 = K
		aU8 = L
		aU9 = N
		aVa = ak
		aVb = al
		aVc = aq
		aVd = am
		aVe = O
		aVf = P
		aVg = Q
		aVh = R
		aVi = S
		aVj = T
		aVk = U
		aVl = V
		aVm = an
		aVn = ao
		aVo = ap
		goto fh
	case 13:
		aTl = h
		aTm = i
		aTn = j
		aTo = k
		aTp = f
		aTq = l
		Xg = b
		aTr = kp
		aTs = g
		aTt = W
		aTu = X
		aTv = Y
		aTw = Z
		aTx = aa
		aTy = n
		aTz = ad
		aTA = o
		aTB = p
		aTC = ag
		aTD = q
		aTE = ar
		aTF = af
		aTG = e
		aTH = r
		aTI = s
		aTJ = au
		aTK = t
		aTL = u
		aTM = v
		aTN = w
		aTO = ai
		aTP = x
		aTQ = y
		aTR = z
		aTS = A
		aTT = B
		aTU = C
		aTV = D
		aTW = E
		aTX = F
		aTY = aj
		aTZ = G
		aT0 = H
		aT1 = as
		aT2 = at
		aT3 = I
		aT4 = J
		aT5 = K
		aT6 = L
		aT7 = N
		aT8 = ak
		aT9 = al
		aUa = aq
		aUb = am
		aUc = O
		aUd = P
		aUe = Q
		aUf = R
		aUg = S
		aUh = T
		aUi = U
		aUj = V
		aUk = an
		aUl = ao
		aUm = ap
		goto fi
	default:
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	}
f:
	ayQ = 2
	if ev == ayQ {
		ae = ayQ
		goto d
	}
	bB0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HR = h
	HS = ev
	HT = i
	HU = j
	HV = k
	HW = f
	HX = l
	Wb = bB0
	wg = b
	Wc = ah
	HY = g
	HZ = W
	H0 = X
	H1 = Y
	H2 = Z
	H3 = aa
	H4 = n
	H5 = ad
	H6 = o
	H7 = p
	H8 = ag
	H9 = q
	Ia = ar
	Ib = af
	Ic = e
	Wd = ay
	Id = r
	Ie = s
	If = au
	Ig = t
	Ih = u
	Ii = v
	Ij = w
	Ik = ai
	Il = x
	Im = y
	In = z
	Io = A
	Ip = B
	Iq = C
	Ir = D
	Is = E
	It = F
	Iu = aj
	Iv = G
	Iw = H
	Ix = as
	Iy = at
	Iz = I
	IA = J
	IB = K
	IC = L
	ID = N
	IE = ak
	IF = al
	IG = aq
	IH = am
	II = O
	IJ = P
	IK = Q
	IL = R
	IM = S
	IN = T
	IO = U
	IP = V
	IQ = an
	IR = ao
	IS = ap
	goto dy
BW:
	kY = eI
	OZ = eK
BX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OZ) {
		goto f
	}
	bBK = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bBK) <= uint32(kY) {
		goto BY
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(kY))))
	if ad == 0 {
		qt = lr
		rI = 1
		goto at
	}
	if uint32(lr) < 192 {
		qt = lr
		rI = 1
		goto at
	}
	bBN = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+1)))
	x4 = bBN & 63
	if lr&32 == 0 {
		goto BZ
	}
	if lr&16 == 0 {
		goto B0
	}
	if lr&8 == 0 {
		goto B1
	}
	bBR = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+4)))
	O0 = 63
	ayL = bBR & O0
	bBS = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+3)))
	ayM = bBS & O0
	bBT = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+2)))
	ayN = bBT & O0
	if lr&4 == 0 {
		goto B2
	}
	bBU = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+5)))
	ayO = 6
	qt = bBU&63 | (lr<<30&1073741824 | x4<<24 | ayN<<18 | ayM<<12 | ayL<<(uint(ayO)%32))
	rI = ayO
at:
	bBV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qt)>>6)&33554430)+uint32(_consts[1]))))
	bBW = int32(*(*uint16)(unsafe.Add(a, uint32(bBV<<8+11004208+qt&127<<1))))
	bBX = int32(*(*uint8)(unsafe.Add(a, uint32(bBW*12)+uint32(_consts[19]))))
	bBY = *(*int32)(unsafe.Add(a, uint32(bBX<<2)+uint32(_consts[20])))
	bBZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if base.B2i32(gv == 15)^base.B2i32(bBY != bBZ) != 0 {
		goto f
	}
	ayP = rI + kY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ayP
	kY = ayP
	OZ = OZ + 1
	goto BX
B3:
	kX = eI
	OX = eK
B4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OX) {
		goto f
	}
	bBv = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bBv) <= uint32(kX) {
		goto B5
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(kX))))
	if ad == 0 {
		qs = lq
		rH = 1
		goto au
	}
	if uint32(lq) < 192 {
		qs = lq
		rH = 1
		goto au
	}
	bBy = int32(*(*uint8)(unsafe.Add(a, uint32(kX)+1)))
	x3 = bBy & 63
	if lq&32 == 0 {
		goto B6
	}
	if lq&16 == 0 {
		goto B7
	}
	if lq&8 == 0 {
		goto B8
	}
	bBC = int32(*(*uint8)(unsafe.Add(a, uint32(kX)+4)))
	OY = 63
	ayD = bBC & OY
	bBD = int32(*(*uint8)(unsafe.Add(a, uint32(kX)+3)))
	ayE = bBD & OY
	bBE = int32(*(*uint8)(unsafe.Add(a, uint32(kX)+2)))
	ayF = bBE & OY
	if lq&4 == 0 {
		goto B9
	}
	bBF = int32(*(*uint8)(unsafe.Add(a, uint32(kX)+5)))
	ayG = 6
	qs = bBF&63 | (lq<<30&1073741824 | x3<<24 | ayF<<18 | ayE<<12 | ayD<<(uint(ayG)%32))
	rH = ayG
au:
	bBG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qs)>>6)&33554430)+uint32(_consts[1]))))
	bBI = int32(*(*uint16)(unsafe.Add(a, uint32(bBH<<8+11004208+qs&127<<1))))
	bBJ = int32(*(*uint8)(unsafe.Add(a, uint32(bBI*12)+uint32(_consts[19]))))
	if base.B2i32(gv == 15)^base.B2i32(bBG != bBJ) != 0 {
		goto f
	}
	ayH = rH + kX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ayH
	kX = ayH
	OX = OX + 1
	goto B4
Ca:
	kW = eI
	OV = eK
Cb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OV) {
		goto f
	}
	bBg = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bBg) <= uint32(kW) {
		goto Cc
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	if ad == 0 {
		qr = lp
		rG = 1
		goto av
	}
	if uint32(lp) < 192 {
		qr = lp
		rG = 1
		goto av
	}
	bBj = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+1)))
	x2 = bBj & 63
	if lp&32 == 0 {
		goto Cd
	}
	if lp&16 == 0 {
		goto Ce
	}
	if lp&8 == 0 {
		goto Cf
	}
	bBn = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+4)))
	OW = 63
	ayv = bBn & OW
	bBo = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+3)))
	ayw = bBo & OW
	bBp = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+2)))
	ayx = bBp & OW
	if lp&4 == 0 {
		goto Cg
	}
	bBq = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+5)))
	ayy = 6
	qr = bBq&63 | (lp<<30&1073741824 | x2<<24 | ayx<<18 | ayw<<12 | ayv<<(uint(ayy)%32))
	rG = ayy
av:
	bBr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qr)>>6)&33554430)+uint32(_consts[1]))))
	bBt = int32(*(*uint16)(unsafe.Add(a, uint32(bBs<<8+11004208+qr&127<<1))))
	bBu = int32(*(*uint8)(unsafe.Add(a, uint32(bBt*12)+uint32(_consts[21]))))
	if base.B2i32(gv == 15)^base.B2i32(bBr != bBu) != 0 {
		goto f
	}
	ayz = rG + kW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ayz
	kW = ayz
	OV = OV + 1
	goto Cb
Ch:
	kV = eI
	OS = eK
Ci:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OS) {
		goto f
	}
	bA0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bA0) <= uint32(kV) {
		goto Cj
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(kV))))
	if ad == 0 {
		qq = lo
		rF = 1
		goto aw
	}
	if uint32(lo) < 192 {
		qq = lo
		rF = 1
		goto aw
	}
	bA3 = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+1)))
	x1 = bA3 & 63
	if lo&32 == 0 {
		goto Ck
	}
	if lo&16 == 0 {
		goto Cl
	}
	if lo&8 == 0 {
		goto Cm
	}
	bA7 = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+4)))
	OT = 63
	aym = bA7 & OT
	bA8 = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+3)))
	ayn = bA8 & OT
	bA9 = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+2)))
	ayo = bA9 & OT
	if lo&4 == 0 {
		goto Cn
	}
	bBa = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+5)))
	ayp = 6
	qq = bBa&63 | (lo<<30&1073741824 | x1<<24 | ayo<<18 | ayn<<12 | aym<<(uint(ayp)%32))
	rF = ayp
aw:
	OU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bBb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qq)>>6)&33554430)+uint32(_consts[1]))))
	bBc = int32(*(*uint16)(unsafe.Add(a, uint32(bBb<<8+11004208+qq&127<<1))))
	ayq = bBc * 12
	bBd = int32(*(*uint8)(unsafe.Add(a, uint32(ayq)+uint32(_consts[21]))))
	if OU != bBd {
		goto Co
	}
	if gv == 15 {
		goto f
	}
Cp:
	ayr = kV + rF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ayr
	kV = ayr
	OS = OS + 1
	goto Ci
Cq:
	kU = eI
	OQ = eK
Cr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OQ) {
		goto f
	}
	bAL = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bAL) <= uint32(kU) {
		goto Cs
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(kU))))
	if ad == 0 {
		qp = ln
		rE = 1
		goto ax
	}
	if uint32(ln) < 192 {
		qp = ln
		rE = 1
		goto ax
	}
	bAO = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+1)))
	x0 = bAO & 63
	if ln&32 == 0 {
		goto Ct
	}
	if ln&16 == 0 {
		goto Cu
	}
	if ln&8 == 0 {
		goto Cv
	}
	bAS = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+4)))
	OR = 63
	ayd = bAS & OR
	bAT = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+3)))
	aye = bAT & OR
	bAU = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+2)))
	ayf = bAU & OR
	if ln&4 == 0 {
		goto Cw
	}
	bAV = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+5)))
	ayg = 6
	qp = bAV&63 | (ln<<30&1073741824 | x0<<24 | ayf<<18 | aye<<12 | ayd<<(uint(ayg)%32))
	rE = ayg
ax:
	bAW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qp)>>6)&33554430)+uint32(_consts[1]))))
	ayh = 1
	bAX = int32(*(*uint16)(unsafe.Add(a, uint32(bAW<<8+11004208+qp&127<<(uint(ayh)%32)))))
	bAY = int32(*(*uint8)(unsafe.Add(a, uint32(bAX*12)+uint32(_consts[19]))))
	bAZ = *(*int32)(unsafe.Add(a, uint32(bAY<<2)+uint32(_consts[20])))
	if base.B2i32(gv == 15)^base.B2i32(bAZ&-3 != ayh) != 0 {
		goto f
	}
	ayi = rE + kU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ayi
	kU = ayi
	OQ = OQ + 1
	goto Cr
Cx:
	kT = eI
	OO = eK
Cy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OO) {
		goto f
	}
	bAw = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bAw) <= uint32(kT) {
		goto Cz
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nJ) < 192) != 0 {
		kf = nJ
		tg = 1
		goto bG
	}
	bAz = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+1)))
	xZ = bAz & 63
	if nJ&32 == 0 {
		goto CA
	}
	if nJ&16 == 0 {
		goto CB
	}
	if nJ&8 == 0 {
		goto CC
	}
	bAD = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+4)))
	OP = 63
	ax0 = bAD & OP
	bAE = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+3)))
	ax1 = bAE & OP
	bAF = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+2)))
	ax2 = bAF & OP
	if nJ&4 == 0 {
		goto CD
	}
	bAG = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+5)))
	ax3 = 6
	kf = bAG&63 | (nJ<<30&1073741824 | xZ<<24 | ax2<<18 | ax1<<12 | ax0<<(uint(ax3)%32))
	tg = ax3
bG:
	if uint32(kf+-8192) < 11 {
		goto d1
	}
	ax4 = kf - 9
	if int32(1)<<(uint(ax4)%32)&8388639 != 0 {
		goto CE
	}
	ax5 = 0
CF:
	if ax5 != 0 {
		goto d1
	}
	ax6 = kf - 8232
	if int32(1)<<(uint(ax6)%32)&131 != 0 {
		goto CG
	}
	ax7 = 0
CH:
	if base.B2i32(kf == 133)|base.B2i32(kf == 160)|ax7|(base.B2i32(kf == 5760)|base.B2i32(kf == 6158)|base.B2i32(kf == 12288)) != 0 {
		goto d1
	}
	if kf != 8287 {
		goto CI
	}
d1:
	if gv != 15 {
		goto gc
	}
	goto f
CJ:
	kS = eI
	OL = eK
CK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OL) {
		goto f
	}
	bAi = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bAi) <= uint32(kS) {
		goto CL
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(kS))))
	if ad == 0 {
		qo = lm
		rD = 1
		goto ay
	}
	if uint32(lm) < 192 {
		qo = lm
		rD = 1
		goto ay
	}
	bAl = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+1)))
	xY = bAl & 63
	if lm&32 == 0 {
		goto CM
	}
	if lm&16 == 0 {
		goto CN
	}
	if lm&8 == 0 {
		goto CO
	}
	bAp = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+4)))
	OM = 63
	axR = bAp & OM
	bAq = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+3)))
	axS = bAq & OM
	bAr = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+2)))
	axT = bAr & OM
	if lm&4 == 0 {
		goto CP
	}
	bAs = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+5)))
	axU = 6
	qo = bAs&63 | (lm<<30&1073741824 | xY<<24 | axT<<18 | axS<<12 | axR<<(uint(axU)%32))
	rD = axU
ay:
	bAt = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qo)>>6)&33554430)+uint32(_consts[1]))))
	bAu = int32(*(*uint16)(unsafe.Add(a, uint32(bAt<<8+11004208+qo&127<<1))))
	axV = 12
	ON = int32(*(*uint8)(unsafe.Add(a, uint32(bAu*axV)+uint32(_consts[19]))))
	if ON == axV {
		goto gd
	}
	bAv = *(*int32)(unsafe.Add(a, uint32(ON<<2)+uint32(_consts[20])))
	if bAv&-3 == 1 {
		goto gd
	}
	if base.B2i32(gv == 15)^base.B2i32(ON != 16) == 0 {
		goto ge
	}
	goto f
CQ:
	kR = eI
	OI = eK
CR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OI) {
		goto f
	}
	bz6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bz6) <= uint32(kR) {
		goto CS
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nI) < 192) != 0 {
		rC = nI
		tf = 1
		goto bH
	}
	bz9 = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+1)))
	xX = bz9 & 63
	if nI&32 == 0 {
		goto CT
	}
	if nI&16 == 0 {
		goto CU
	}
	if nI&8 == 0 {
		goto CV
	}
	bAd = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+4)))
	OJ = 63
	axI = bAd & OJ
	bAe = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+3)))
	axJ = bAe & OJ
	bAf = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+2)))
	axK = bAf & OJ
	if nI&4 == 0 {
		goto CW
	}
	bAg = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+5)))
	axL = 6
	rC = bAg&63 | (nI<<30&1073741824 | xX<<24 | axK<<18 | axJ<<12 | axI<<(uint(axL)%32))
	tf = axL
bH:
	bAh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	OK = bAh<<2 + 10966784
CX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	axM = *(*int32)(unsafe.Add(a, uint32(OK)))
	if uint32(rC) < uint32(axM) {
		goto CY
	}
	if rC != axM {
		OK = OK + 4
		goto CX
	}
	if gv == 15 {
		goto f
	}
CZ:
	axN = kR + tf
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = axN
	kR = axN
	OI = OI + 1
	goto CR
C0:
	kQ = eI
	OG = eK
C1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OG) {
		goto f
	}
	bzV = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bzV) <= uint32(kQ) {
		goto C2
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(kQ))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nH) < 192) != 0 {
		o1 = nH
		te = 1
		goto bI
	}
	bzY = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+1)))
	xW = bzY & 63
	if nH&32 == 0 {
		goto C3
	}
	if nH&16 == 0 {
		goto C4
	}
	if nH&8 == 0 {
		goto C5
	}
	bz2 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+4)))
	OH = 63
	axA = bz2 & OH
	bz3 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+3)))
	axB = bz3 & OH
	bz4 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+2)))
	axC = bz4 & OH
	if nH&4 == 0 {
		goto C6
	}
	bz5 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+5)))
	axD = 6
	o1 = bz5&63 | (nH<<30&1073741824 | xW<<24 | axC<<18 | axB<<12 | axA<<(uint(axD)%32))
	te = axD
bI:
	if base.B2i32(o1 == 36)|base.B2i32(o1 == 64)|(base.B2i32(o1 == 96)|base.B2i32(uint32(o1-160) < 55136)) == 0 {
		goto C7
	}
	if gv == 15 {
		goto f
	}
C8:
	axE = te + kQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = axE
	kQ = axE
	OG = OG + 1
	goto C1
C9:
	kP = eI
	OE = eK
Da:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OE) {
		goto f
	}
	bzG = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bzG) <= uint32(kP) {
		goto Db
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	if ad == 0 {
		qn = ll
		rB = 1
		goto az
	}
	if uint32(ll) < 192 {
		qn = ll
		rB = 1
		goto az
	}
	bzJ = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+1)))
	xV = bzJ & 63
	if ll&32 == 0 {
		goto Dc
	}
	if ll&16 == 0 {
		goto Dd
	}
	if ll&8 == 0 {
		goto De
	}
	bzN = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+4)))
	OF = 63
	axs = bzN & OF
	bzO = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+3)))
	axt = bzO & OF
	bzP = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+2)))
	axu = bzP & OF
	if ll&4 == 0 {
		goto Df
	}
	bzQ = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+5)))
	axv = 6
	qn = bzQ&63 | (ll<<30&1073741824 | xV<<24 | axu<<18 | axt<<12 | axs<<(uint(axv)%32))
	rB = axv
az:
	bzR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bzS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qn)>>6)&33554430)+uint32(_consts[1]))))
	bzT = int32(*(*uint16)(unsafe.Add(a, uint32(bzS<<8+11004208+qn&127<<1))))
	bzU = int32(*(*uint16)(unsafe.Add(a, uint32(bzT*12)+uint32(_consts[22]))))
	if base.B2i32(gv == 15)^base.B2i32(bzR != int32(uint32(bzU)>>11)) != 0 {
		goto f
	}
	axw = rB + kP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = axw
	kP = axw
	OE = OE + 1
	goto Da
Dg:
	kO = eI
	OC = eK
Dh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OC) {
		goto f
	}
	bzr = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bzr) <= uint32(kO) {
		goto Di
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	if ad == 0 {
		qm = lk
		rA = 1
		goto aA
	}
	if uint32(lk) < 192 {
		qm = lk
		rA = 1
		goto aA
	}
	bzu = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+1)))
	xU = bzu & 63
	if lk&32 == 0 {
		goto Dj
	}
	if lk&16 == 0 {
		goto Dk
	}
	if lk&8 == 0 {
		goto Dl
	}
	bzy = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+4)))
	OD = 63
	axi = bzy & OD
	bzz = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+3)))
	axj = bzz & OD
	bzA = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+2)))
	axk = bzA & OD
	if lk&4 == 0 {
		goto Dm
	}
	bzB = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+5)))
	axl = 6
	qm = bzB&63 | (lk<<30&1073741824 | xU<<24 | axk<<18 | axj<<12 | axi<<(uint(axl)%32))
	rA = axl
aA:
	bzC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qm)>>6)&33554430)+uint32(_consts[1]))))
	axm = 1
	bzD = int32(*(*uint16)(unsafe.Add(a, uint32(bzC<<8+11004208+qm&127<<(uint(axm)%32)))))
	bzE = int32(*(*uint16)(unsafe.Add(a, uint32(bzD*12)+uint32(_consts[31]))))
	axn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bzF = *(*int32)(unsafe.Add(a, uint32(bzE&4095<<2+10968288+int32(uint32(axn)>>3)&536870908)))
	if int32(uint32(bzF)>>(uint(axn)%32))&axm == base.B2i32(gv == 15) {
		goto f
	}
	axo = rA + kO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = axo
	kO = axo
	OC = OC + 1
	goto Dh
vZ:
	switch eA {
	case 0:
		goto Dn
	case 1:
	case 2:
		goto BW
	case 3:
		goto B3
	case 4:
		goto Ca
	case 5:
		goto Ch
	case 6:
		goto Cq
	case 7, 8:
		goto Cx
	case 9:
		goto CJ
	case 10:
		goto CQ
	case 11:
		goto C0
	case 12:
		goto C9
	case 13:
		goto Dg
	default:
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	}
	kF = eI
	NN = eK
Do:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(NN) {
		goto f
	}
	buJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(buJ) <= uint32(kF) {
		goto Dp
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	if ad == 0 {
		qg = li
		rv = 1
		goto aB
	}
	if uint32(li) < 192 {
		qg = li
		rv = 1
		goto aB
	}
	buM = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+1)))
	xt = buM & 63
	if li&32 == 0 {
		goto Dq
	}
	if li&16 == 0 {
		goto Dr
	}
	if li&8 == 0 {
		goto Ds
	}
	buQ = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+4)))
	NO = 63
	atu = buQ & NO
	buR = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+3)))
	atv = buR & NO
	buS = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+2)))
	atw = buS & NO
	if li&4 == 0 {
		goto Dt
	}
	buT = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+5)))
	atx = 6
	qg = buT&63 | (li<<30&1073741824 | xt<<24 | atw<<18 | atv<<12 | atu<<(uint(atx)%32))
	rv = atx
aB:
	buU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qg)>>6)&33554430)+uint32(_consts[1]))))
	buV = int32(*(*uint16)(unsafe.Add(a, uint32(buU<<8+11004208+qg&127<<1))))
	aty = int32(*(*uint8)(unsafe.Add(a, uint32(buV*12)+uint32(_consts[19]))))
	switch aty - 5 {
	case 0, 4:
		goto Du
	default:
	}
	if base.B2i32(gv == 15)^base.B2i32(aty != 8) != 0 {
		goto f
	}
Dv:
	atz = rv + kF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atz
	kF = atz
	NN = NN + 1
	goto Do
Dn:
	xr = eI
	NM = eK
Dw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(NM) {
		goto f
	}
	buG = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(buG) <= uint32(xr) {
		goto Dx
	}
	ato = 1
	if ad == 0 {
		sU = ato
		goto bJ
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(xr))))
	if uint32(xs) < 192 {
		sU = ato
		goto bJ
	}
	if xs&32 == 0 {
		goto Dy
	}
	if xs&16 == 0 {
		goto Dz
	}
	if xs&8 == 0 {
		goto DA
	}
	if xs&4 != 0 {
		goto DB
	}
	atp = 5
DC:
	sU = atp
bJ:
	if gv == 15 {
		goto f
	}
	atq = xr + sU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atq
	xr = atq
	NM = NM + 1
	goto Dw
Dx:
	atm = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if atm == 0 {
		goto f
	}
	buH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xr) <= uint32(buH) {
		goto DD
	}
DE:
	atn = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = atn
	if atm != atn {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
DD:
	buI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if buI == 0 {
		goto f
	}
	goto DE
Dy:
	sU = 2
	goto bJ
Dz:
	sU = 3
	goto bJ
DA:
	sU = 4
	goto bJ
DB:
	atp = 6
	goto DC
Dp:
	atr = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if atr == 0 {
		goto f
	}
	buK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kF) <= uint32(buK) {
		goto DF
	}
DG:
	ats = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ats
	if atr != ats {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
DF:
	buL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if buL == 0 {
		goto f
	}
	goto DG
Dq:
	qg = li<<6&1984 | xt
	rv = 2
	goto aB
Dr:
	buN = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+2)))
	qg = buN&63 | (li<<12&61440 | xt<<6)
	rv = 3
	goto aB
Ds:
	buO = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+3)))
	att = 63
	buP = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+2)))
	qg = buO&att | (li<<18&1835008 | xt<<12 | buP&att<<6)
	rv = 4
	goto aB
Dt:
	qg = li<<24&50331648 | xt<<18 | atw<<12 | atv<<6 | atu
	rv = 5
	goto aB
Du:
	if gv == 15 {
		goto f
	}
	goto Dv
v0:
	NP = eK
	atA = eH
DH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(atA) <= uint32(NP) {
		goto d2
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	buW = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(jo) < uint32(buW) {
		goto DI
	}
	atB = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if atB == 0 {
		goto d2
	}
	buX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jo) <= uint32(buX) {
		goto DJ
	}
DK:
	atC = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = atC
	if atB != atC {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
d2:
	atD = 2
	if ev == atD {
		ae = atD
		goto d
	}
	buZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	GO = h
	GP = ev
	GQ = i
	GR = j
	GS = k
	GT = f
	GU = l
	V7 = bu0
	yU = b
	V8 = buZ
	V9 = ah
	GV = g
	GW = W
	GX = X
	GY = Y
	GZ = Z
	G1 = aa
	G2 = n
	G3 = ad
	G4 = o
	G5 = p
	G6 = ag
	G7 = q
	G8 = ar
	G9 = af
	Ha = e
	Wa = ay
	Hb = r
	Hc = s
	Hd = au
	He = t
	Hf = u
	Hg = v
	Hh = w
	Hi = ai
	Hj = x
	Hk = y
	Hl = z
	Hm = A
	Hn = B
	Ho = C
	Hp = D
	Hq = E
	Hr = F
	Hs = aj
	Ht = G
	Hu = H
	Hv = as
	Hw = at
	Hx = I
	Hy = J
	Hz = K
	HA = L
	HB = N
	HC = ak
	HD = al
	HE = aq
	HF = am
	HG = O
	HH = P
	HI = Q
	HJ = R
	HK = S
	HL = T
	HM = U
	HN = V
	HO = an
	HP = ao
	HQ = ap
	goto dz
DI:
	NQ = jo + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NQ
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nu) < 192) != 0 {
		sV = NQ
		rw = nu
		goto bK
	}
	if nu&32 == 0 {
		goto DL
	}
	bu2 = int32(*(*uint8)(unsafe.Add(a, uint32(NQ))))
	CI = bu2 & 63
	if nu&16 == 0 {
		goto DM
	}
	if nu&8 == 0 {
		goto DN
	}
	bu6 = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+4)))
	NR = 63
	atI = bu6 & NR
	bu7 = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+3)))
	atJ = bu7 & NR
	bu8 = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+2)))
	atK = bu8 & NR
	if nu&4 == 0 {
		goto DO
	}
	bu9 = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+5)))
	atM = 6
	atN = jo + atM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atN
	sV = atN
	rw = bu9&63 | (nu<<30&1073741824 | CI<<24 | atK<<18 | atJ<<12 | atI<<(uint(atM)%32))
bK:
	bva = *(*int32)(unsafe.Add(a, uint32(g)+76))
	bvb = *(*int32)(unsafe.Add(a, uint32(g)+84))
	atO = base.I32_div_s(rw, int32(128))
	atP = 1
	bvc = int32(*(*uint16)(unsafe.Add(a, uint32(atO<<(uint(atP)%32))+uint32(_consts[1]))))
	bvd = int32(*(*uint16)(unsafe.Add(a, uint32(bvc<<8+11004208+(rw-atO<<7)<<(uint(atP)%32)))))
	bve = int32(*(*uint8)(unsafe.Add(a, uint32(bvd*12)+uint32(_consts[3]))))
	jp = sV
	atQ = 0
	sW = bve
DP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bvb) <= uint32(jp) {
		goto d3
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	if base.B2i32(af == 0)|base.B2i32(uint32(nv) < 192) != 0 {
		rx = nv
		sX = 1
		goto bL
	}
	bvf = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+1)))
	xu = bvf & 63
	if nv&32 == 0 {
		goto DQ
	}
	if nv&16 == 0 {
		goto DR
	}
	if nv&8 == 0 {
		goto DS
	}
	bvj = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+4)))
	NS = 63
	atS = bvj & NS
	bvk = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+3)))
	atT = bvk & NS
	bvl = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+2)))
	atU = bvl & NS
	if nv&4 == 0 {
		goto DT
	}
	bvm = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+5)))
	atV = 6
	rx = bvm&63 | (nv<<30&1073741824 | xu<<24 | atU<<18 | atT<<12 | atS<<(uint(atV)%32))
	sX = atV
bL:
	bvn = *(*int32)(unsafe.Add(a, uint32(sW<<2)+uint32(_consts[4])))
	bvo = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rx)>>6)&33554430)+uint32(_consts[1]))))
	NT = 1
	bvp = int32(*(*uint16)(unsafe.Add(a, uint32(bvo<<8+11004208+rx&127<<(uint(NT)%32)))))
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(bvp*12)+uint32(_consts[3]))))
	atW = 0
	if base.B2i32(int32(uint32(bvn)>>(uint(ry)%32))&NT == atW)|base.B2i32((base.B2i32(sW != 13)|base.B2i32(ry != 14)|atQ)&NT == atW) != 0 {
		goto d3
	}
	atX = 11
	if base.B2i32(sW != atX)|base.B2i32(ry != atX) == 0 {
		goto DU
	}
DV:
	NX = 14
	bvD = base.B2i32(sW == NX)
	if sW == NX {
		goto DW
	}
	at7 = ry
DX:
	if ry != 3 {
		goto DY
	}
	at8 = at7
DZ:
	jp = jp + sX
	atQ = bvD & base.B2i32(ry == 13)
	sW = at8
	goto DP
DJ:
	buY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if buY == 0 {
		goto d2
	}
	goto DK
DL:
	atE = jo + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atE
	bu1 = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+1)))
	sV = atE
	rw = nu<<6&1984 | bu1&63
	goto bK
DM:
	bu3 = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+2)))
	atF = jo + 3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atF
	sV = atF
	rw = bu3&63 | (nu<<12&61440 | CI<<6)
	goto bK
DN:
	bu4 = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+3)))
	bu5 = int32(*(*uint8)(unsafe.Add(a, uint32(jo)+2)))
	atG = jo + 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atG
	atH = 63
	sV = atG
	rw = bu4&atH | (nu<<18&1835008 | CI<<12 | bu5&atH<<6)
	goto bK
DO:
	atL = jo + 5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = atL
	sV = atL
	rw = nu<<24&50331648 | CI<<18 | atK<<12 | atJ<<6 | atI
	goto bK
D0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jp
	bvE = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if uint32(jp) < uint32(bvE) {
		goto d4
	}
	at9 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if at9 == 0 {
		goto d4
	}
	bvF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jp) <= uint32(bvF) {
		goto D1
	}
D2:
	aua = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aua
	if at9 != aua {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
d4:
	bvH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	NP = NP + 1
	atA = bvH
	goto DH
d3:
	goto D0
DQ:
	rx = nv<<6&1984 | xu
	sX = 2
	goto bL
DR:
	bvg = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+2)))
	rx = bvg&63 | (nv<<12&61440 | xu<<6)
	sX = 3
	goto bL
DS:
	bvh = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+3)))
	atR = 63
	bvi = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+2)))
	rx = bvh&atR | (nv<<18&1835008 | xu<<12 | bvi&atR<<6)
	sX = 4
	goto bL
DT:
	rx = nv<<24&50331648 | xu<<18 | atU<<12 | atT<<6 | atS
	sX = 5
	goto bL
DU:
	if af == 0 {
		goto D3
	}
	atY = jp
D4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	NU = atY - 1
	bvq = int32(*(*int8)(unsafe.Add(a, uint32(NU))))
	if bvq < -64 {
		atY = NU
		goto D4
	}
	atZ = NU
D5:
	CJ = atZ
	NV = 0
D6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(CJ) <= uint32(bva) {
		goto gf
	}
	if af != 0 {
		goto D7
	}
	at6 = CJ - 1
	bvz = int32(*(*uint8)(unsafe.Add(a, uint32(at6))))
	rz = at6
	qh = bvz
aC:
	bvA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qh)>>6)&33554430)+uint32(_consts[1]))))
	bvB = int32(*(*uint16)(unsafe.Add(a, uint32(bvA<<8+11004208+qh&127<<1))))
	bvC = int32(*(*uint8)(unsafe.Add(a, uint32(bvB*12)+uint32(_consts[3]))))
	if bvC != 11 {
		goto gf
	}
	CJ = rz
	NV = NV + 1
	goto D6
D3:
	atZ = jp - 1
	goto D5
D8:
	if NV&1 != 0 {
		goto d3
	}
	goto DV
gf:
	goto D8
D7:
	at0 = CJ
D9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ke = at0 - 1
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(ke))))
	if lj&192 == 128 {
		at0 = ke
		goto D9
	}
	if uint32(lj) < 192 {
		rz = ke
		qh = lj
		goto aC
	}
	bvr = int32(*(*uint8)(unsafe.Add(a, uint32(ke+1))))
	xv = bvr & 63
	if lj&32 == 0 {
		goto Ea
	}
	if lj&16 == 0 {
		goto Eb
	}
	if lj&8 == 0 {
		goto Ec
	}
	at2 = 4
	bvv = int32(*(*uint8)(unsafe.Add(a, uint32(ke+at2))))
	NW = 63
	at3 = bvv & NW
	bvw = int32(*(*uint8)(unsafe.Add(a, uint32(ke+3))))
	at4 = bvw & NW
	bvx = int32(*(*uint8)(unsafe.Add(a, uint32(ke+2))))
	at5 = bvx & NW
	if lj&at2 == 0 {
		goto Ed
	}
	bvy = int32(*(*uint8)(unsafe.Add(a, uint32(ke+5))))
	rz = ke
	qh = bvy&63 | (lj<<30&1073741824 | xv<<24 | at5<<18 | at4<<12 | at3<<6)
	goto aC
Ea:
	rz = ke
	qh = lj<<6&1984 | xv
	goto aC
Eb:
	bvs = int32(*(*uint8)(unsafe.Add(a, uint32(ke+2))))
	rz = ke
	qh = bvs&63 | (lj<<12&61440 | xv<<6)
	goto aC
Ec:
	bvt = int32(*(*uint8)(unsafe.Add(a, uint32(ke+3))))
	at1 = 63
	bvu = int32(*(*uint8)(unsafe.Add(a, uint32(ke+2))))
	rz = ke
	qh = bvt&at1 | (lj<<18&1835008 | xv<<12 | bvu&at1<<6)
	goto aC
Ed:
	rz = ke
	qh = lj<<24&50331648 | xv<<18 | at5<<12 | at4<<6 | at3
	goto aC
DW:
	at7 = NX
	goto DX
DY:
	at8 = ry
	goto DZ
D1:
	bvG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bvG == 0 {
		goto d4
	}
	goto D2
v1:
	switch gv - 6 {
	case 0:
		goto Ee
	case 1:
		goto Ef
	case 2:
		goto Eg
	case 3:
		goto Eh
	case 4:
		goto Ei
	case 5:
		goto Ej
	case 6:
		goto Ek
	case 7:
		goto El
	case 8:
		goto Em
	default:
		eR = h
		eX = i
		eY = j
		eZ = k
		e0 = f
		fq = l
		gu = lc
		eD = n
		ez = o
		eP = p
		e1 = q
		hf = e
		e2 = r
		hg = s
		e3 = t
		e4 = u
		gx = v
		eS = w
		eT = x
		e5 = y
		e6 = z
		eQ = A
		eU = B
		hh = C
		hi = D
		e7 = E
		e8 = F
		eV = G
		e9 = H
		fa = I
		eW = J
		fb = K
		fc = L
		fd = N
		fe = O
		ff = P
		fg = Q
		fh = R
		fi = S
		fj = T
		fk = U
		hj = V
		goto p
	case 11:
		goto En
	case 12, 13:
		goto Eo
	case 14, 15:
		goto Ep
	}
h:
	av6 = 2
	if ev == av6 {
		ae = av6
		goto d
	}
	bx7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FM = h
	FN = ev
	FO = i
	FP = j
	FQ = k
	FR = f
	FS = l
	we = b
	V2 = bx7
	V3 = ah
	FT = g
	FU = W
	FV = X
	FW = Y
	FX = Z
	FY = aa
	FZ = n
	F0 = ad
	F1 = o
	F2 = p
	F3 = ag
	F4 = q
	F5 = ar
	F6 = af
	F7 = e
	V4 = ay
	F8 = r
	F9 = s
	Ga = au
	Gb = t
	Gc = u
	Gd = v
	Ge = w
	Gf = ai
	Gg = x
	Gh = y
	Gi = z
	Gj = A
	Gk = B
	Gl = C
	Gm = D
	Gn = E
	Go = F
	Gp = aj
	Gq = G
	Gr = H
	Gs = as
	Gt = at
	Gu = I
	Gv = J
	Gw = K
	Gx = L
	Gy = N
	Gz = ak
	GA = al
	GB = aq
	GC = am
	GD = O
	GE = P
	GF = Q
	GG = R
	GH = S
	GI = T
	GJ = U
	GK = V
	GL = an
	GM = ao
	GN = ap
	goto dA
Eq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI + auy
	goto h
Ej:
	kN = eI
	Oi = eK
Er:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Oi) {
		goto h
	}
	bxU = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bxU) <= uint32(kN) {
		goto Es
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	if 192 <= uint32(nF) {
		goto Et
	}
	av3 = 1
	av4 = nF
Eu:
	bx5 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bx6 = int32(*(*uint8)(unsafe.Add(a, uint32(bx5+av4))))
	if bx6&16 == 0 {
		goto h
	}
	av5 = av3 + kN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av5
	kN = av5
	Oi = Oi + 1
	goto Er
Ei:
	kM = eI
	Og = eK
Ev:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Og) {
		goto h
	}
	bxH = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bxH) <= uint32(kM) {
		goto Ew
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(kM))))
	if 192 <= uint32(nE) {
		goto Ex
	}
	avS = 1
	avT = nE
Ey:
	bxS = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bxT = int32(*(*uint8)(unsafe.Add(a, uint32(bxS+avT))))
	if bxT&16 != 0 {
		goto h
	}
	avU = avS
Ez:
	avV = avU + kM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = avV
	kM = avV
	Og = Og + 1
	goto Ev
Eh:
	kL = eI
	Oe = eK
EA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Oe) {
		goto h
	}
	bxu = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bxu) <= uint32(kL) {
		goto EB
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	if uint32(nD) < 192 {
		goto EC
	}
	bxx = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+1)))
	xE = bxx & 63
	if nD&32 == 0 {
		goto ED
	}
	if nD&16 == 0 {
		goto EE
	}
	if nD&8 == 0 {
		goto EF
	}
	bxB = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+4)))
	Of = 63
	avE = bxB & Of
	bxC = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+3)))
	avF = bxC & Of
	bxD = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+2)))
	avG = bxD & Of
	if nD&4 == 0 {
		goto EG
	}
	bxE = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+5)))
	avH = 6
	s8 = bxE&63 | (nD<<30&1073741824 | xE<<24 | avG<<18 | avF<<12 | avE<<(uint(avH)%32))
	xF = avH
c1:
	if 255 < uint32(s8) {
		goto h
	}
	avI = xF
	avJ = s8
EH:
	bxF = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bxG = int32(*(*uint8)(unsafe.Add(a, uint32(bxF+avJ))))
	if bxG&1 == 0 {
		goto h
	}
	avK = avI + kL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = avK
	kL = avK
	Oe = Oe + 1
	goto EA
Eg:
	kK = eI
	Oc = eK
EI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Oc) {
		goto h
	}
	bxh = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bxh) <= uint32(kK) {
		goto EJ
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	if uint32(nC) < 192 {
		goto EK
	}
	bxk = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+1)))
	xD = bxk & 63
	if nC&32 == 0 {
		goto EL
	}
	if nC&16 == 0 {
		goto EM
	}
	if nC&8 == 0 {
		goto EN
	}
	bxo = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+4)))
	Od = 63
	avt = bxo & Od
	bxp = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+3)))
	avu = bxp & Od
	bxq = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+2)))
	avv = bxq & Od
	if nC&4 == 0 {
		goto EO
	}
	bxr = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+5)))
	avw = 6
	s6 = bxr&63 | (nC<<30&1073741824 | xD<<24 | avv<<18 | avu<<12 | avt<<(uint(avw)%32))
	s7 = avw
c2:
	if 255 < uint32(s6) {
		avz = s7
		goto EP
	}
	avx = s7
	avy = s6
EQ:
	bxs = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bxt = int32(*(*uint8)(unsafe.Add(a, uint32(bxs+avy))))
	if bxt&1 != 0 {
		goto h
	}
	avz = avx
EP:
	avA = avz + kK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = avA
	kK = avA
	Oc = Oc + 1
	goto EI
Ef:
	kJ = eI
	Oa = eK
ER:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Oa) {
		goto h
	}
	bw4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bw4) <= uint32(kJ) {
		goto ES
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	if 192 <= uint32(nB) {
		goto ET
	}
	avn = 1
	avo = nB
EU:
	bxf = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bxg = int32(*(*uint8)(unsafe.Add(a, uint32(bxf+avo))))
	if bxg&8 == 0 {
		goto h
	}
	avp = avn + kJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = avp
	kJ = avp
	Oa = Oa + 1
	goto ER
Ee:
	kI = eI
	N8 = eK
EV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(N8) {
		goto h
	}
	bwR = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bwR) <= uint32(kI) {
		goto EW
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	if 192 <= uint32(nA) {
		goto EX
	}
	avc = 1
	avd = nA
EY:
	bw2 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bw3 = int32(*(*uint8)(unsafe.Add(a, uint32(bw2+avd))))
	if bw3&8 != 0 {
		goto h
	}
	ave = avc
EZ:
	avf = ave + kI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = avf
	kI = avf
	N8 = N8 + 1
	goto EV
Ep:
	auV = 20
	kH = eI
	N6 = eK
E0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(N6) {
		goto h
	}
	bwG = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bwG) <= uint32(kH) {
		goto E1
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	if uint32(nz) < 192 {
		qk = nz
		s2 = 1
		goto bM
	}
	bwJ = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+1)))
	xz = bwJ & 63
	if nz&32 == 0 {
		goto E2
	}
	if nz&16 == 0 {
		goto E3
	}
	if nz&8 == 0 {
		goto E4
	}
	bwN = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+4)))
	N7 = 63
	auZ = bwN & N7
	bwO = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+3)))
	au0 = bwO & N7
	bwP = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+2)))
	au1 = bwP & N7
	if nz&4 == 0 {
		goto E5
	}
	bwQ = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+5)))
	au2 = 6
	qk = bwQ&63 | (nz<<30&1073741824 | xz<<24 | au1<<18 | au0<<12 | auZ<<(uint(au2)%32))
	s2 = au2
bM:
	if base.B2i32(uint32(qk-10) < 4)|base.B2i32(uint32(qk-8232) < 2)|base.B2i32(qk == 133) != 0 {
		goto E6
	}
	au3 = base.B2i32(gv != auV)
E7:
	if au3 != 0 {
		goto h
	}
	au4 = s2 + kH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au4
	kH = au4
	N6 = N6 + 1
	goto E0
Eo:
	auL = 18
	kG = eI
	N4 = eK
E8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(N4) {
		goto h
	}
	bwv = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bwv) <= uint32(kG) {
		goto E9
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(kG))))
	if uint32(ny) < 192 {
		kr = ny
		s1 = 1
		goto bN
	}
	bwy = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+1)))
	xy = bwy & 63
	if ny&32 == 0 {
		goto Fa
	}
	if ny&16 == 0 {
		goto Fb
	}
	if ny&8 == 0 {
		goto Fc
	}
	bwC = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+4)))
	N5 = 63
	auP = bwC & N5
	bwD = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+3)))
	auQ = bwD & N5
	bwE = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+2)))
	auR = bwE & N5
	if ny&4 == 0 {
		goto Fd
	}
	bwF = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+5)))
	auS = 6
	kr = bwF&63 | (ny<<30&1073741824 | xy<<24 | auR<<18 | auQ<<12 | auP<<(uint(auS)%32))
	s1 = auS
bN:
	if base.B2i32(kr == 9)|base.B2i32(uint32(kr+-8192) < 11)|(base.B2i32(kr == 32)|base.B2i32(kr == 160))|(base.B2i32(kr == 5760)|base.B2i32(kr == 6158)|(base.B2i32(kr == 8239)|base.B2i32(kr == 8287)))|base.B2i32(kr == 12288) != 0 {
		goto Fe
	}
	auT = base.B2i32(gv != auL)
Ff:
	if auT != 0 {
		goto h
	}
	auU = s1 + kG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = auU
	kG = auU
	N4 = N4 + 1
	goto E8
En:
	kq = eI
	N2 = eK
Fg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(N2) {
		goto h
	}
	bwh = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bwh) <= uint32(kq) {
		goto Fh
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(kq))))
	if uint32(nx) < 192 {
		pE = nx
		qj = 1
		goto bO
	}
	bwk = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+1)))
	xx = bwk & 63
	if nx&32 == 0 {
		goto Fi
	}
	if nx&16 == 0 {
		goto Fj
	}
	if nx&8 == 0 {
		goto Fk
	}
	bwo = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+4)))
	N3 = 63
	auE = bwo & N3
	bwp = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+3)))
	auF = bwp & N3
	bwq = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+2)))
	auG = bwq & N3
	if nx&4 == 0 {
		goto Fl
	}
	bwr = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+5)))
	auH = 6
	pE = bwr&63 | (nx<<30&1073741824 | xx<<24 | auG<<18 | auF<<12 | auE<<(uint(auH)%32))
	qj = auH
bO:
	switch pE - 10 {
	case 0:
		CN = qj
		goto d5
	default:
	case 3:
		goto Fm
	}
	bwu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+62)))
	if bwu == 2 {
		goto h
	}
	auI = 2
	if base.B2i32(uint32(pE-11) < uint32(auI))|base.B2i32(uint32(pE-8232) < uint32(auI)) != 0 {
		CN = qj
		goto d5
	}
	if pE != 133 {
		goto h
	}
	CN = qj
d5:
	auJ = CN + kq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = auJ
	auK = auJ
Fn:
	kq = auK
	N2 = N2 + 1
	goto Fg
Em:
	auy = eH - eK
	N1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(auy) <= uint32(N1-eI) {
		goto Eq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N1
	auz = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if auz == 0 {
		goto h
	}
	bwf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(N1) <= uint32(bwf) {
		goto Fo
	}
Fp:
	auA = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = auA
	if auz != auA {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto h
El:
	if eH != -1 {
		goto Fq
	}
	auv = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = auv
	auw = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if auw == 0 {
		goto h
	}
	bwd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(auv) <= uint32(bwd) {
		goto Fr
	}
Fs:
	aux = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aux
	if auw != aux {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto h
Ek:
	iz = eI
	NY = eK
	aub = eH
Ft:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aub) <= uint32(NY) {
		goto h
	}
	CK = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(CK) <= uint32(iz) {
		goto Fu
	}
	aue = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if aue != 0 {
		goto Fv
	}
	auq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(CK-auq) < uint32(iz) {
		oZ = iz
		goto d6
	}
	bvV = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	bvW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bvV != bvW {
		oZ = iz
		goto d6
	}
	if auq == 1 {
		goto h
	}
	bvX = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+1)))
	bvY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+149)))
	if bvX == bvY {
		goto h
	}
	oZ = iz
d6:
	aur = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aur == 0 {
		sY = oZ
		goto bP
	}
	bvZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(oZ+1) < uint32(bvZ) {
		sY = oZ
		goto bP
	}
	bv0 = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if bv0 != 0 {
		sY = oZ
		goto bP
	}
	bv1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bv1 != 2 {
		sY = oZ
		goto bP
	}
	bv2 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ))))
	bv3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bv2 != bv3 {
		sY = oZ
		goto bP
	}
	aus = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aus
	if aur != aus {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	bv4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sY = bv4
bP:
	sZ = sY + 1
Fw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sZ
	bv5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bv5) <= uint32(sZ) {
		goto Fx
	}
	bv6 = int32(*(*int8)(unsafe.Add(a, uint32(sZ))))
	if bv6 < -64 {
		sZ = sZ + 1
		goto Fw
	}
Fx:
	bv7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	iz = sZ
	NY = NY + 1
	aub = bv7
	goto Ft
Fu:
	auc = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if auc == 0 {
		goto h
	}
	bvI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(iz) <= uint32(bvI) {
		goto Fy
	}
Fz:
	aud = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aud
	if auc != aud {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto h
Fy:
	bvJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bvJ == 0 {
		goto h
	}
	goto Fz
Fv:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if base.B2i32(af == 0)|base.B2i32(uint32(nw) < 192) != 0 {
		pD = nw
		goto bQ
	}
	bvK = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+1)))
	xw = bvK & 63
	if nw&32 == 0 {
		goto FA
	}
	if nw&16 == 0 {
		goto FB
	}
	if nw&8 == 0 {
		goto FC
	}
	bvO = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+4)))
	NZ = 63
	aug = bvO & NZ
	bvP = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+3)))
	auh = bvP & NZ
	bvQ = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+2)))
	aui = bvQ & NZ
	if nw&4 == 0 {
		goto FD
	}
	bvR = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+5)))
	pD = bvR&63 | (nw<<30&1073741824 | xw<<24 | aui<<18 | auh<<12 | aug<<6)
bQ:
	if aue == 2 {
		goto FE
	}
	aul = 1
	switch pD - 10 {
	case 0, 1, 2:
		qi = aul
		goto Y
	case 3:
		goto FF
	default:
	}
	if uint32(pD-8232) < 2 {
		goto FG
	}
	if pD == 133 {
		goto FH
	}
	aup = 0
FI:
	if aup != 0 {
		goto h
	}
	bvU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oZ = bvU
	goto d6
FA:
	pD = nw<<6&1984 | xw
	goto bQ
FB:
	bvL = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+2)))
	pD = bvL&63 | (nw<<12&61440 | xw<<6)
	goto bQ
FC:
	bvM = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+3)))
	auf = 63
	bvN = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+2)))
	pD = bvM&auf | (nw<<18&1835008 | xw<<12 | bvN&auf<<6)
	goto bQ
FD:
	pD = nw<<24&50331648 | xw<<18 | aui<<12 | auh<<6 | aug
	goto bQ
gg:
	aup = auo
	goto FI
Y:
	*(*int32)(unsafe.Add(a, uint32(ag))) = qi
	auo = 1
	goto gg
FE:
	auj = 1
	switch pD - 10 {
	case 0:
		qi = auj
		goto Y
	default:
		auo = 0
		goto gg
	case 3:
	}
	if uint32(CK-1) <= uint32(iz) {
		qi = auj
		goto Y
	}
	bvS = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+1)))
	if bvS == 10 {
		goto FJ
	}
	auk = 1
FK:
	qi = auk
	goto Y
FJ:
	auk = 2
	goto FK
FG:
	qi = 3
	goto Y
FH:
	if af != 0 {
		goto FL
	}
	aun = 1
FM:
	qi = aun
	goto Y
FF:
	if uint32(CK-1) <= uint32(iz) {
		qi = aul
		goto Y
	}
	bvT = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+1)))
	if bvT == 10 {
		goto FN
	}
	aum = 1
FO:
	qi = aum
	goto Y
FN:
	aum = 2
	goto FO
FL:
	aun = 2
	goto FM
Fq:
	CL = eI
	N0 = eK
FP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(N0) {
		goto h
	}
	bv8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(CL) < uint32(bv8) {
		goto FQ
	}
	aut = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aut == 0 {
		goto h
	}
	bwb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(CL) <= uint32(bwb) {
		goto FR
	}
FS:
	auu = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = auu
	if aut != auu {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto h
FQ:
	s0 = CL + 1
FT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s0
	bv9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bv9) <= uint32(s0) {
		goto FU
	}
	bwa = int32(*(*int8)(unsafe.Add(a, uint32(s0))))
	if bwa < -64 {
		s0 = s0 + 1
		goto FT
	}
FU:
	CL = s0
	N0 = N0 + 1
	goto FP
FR:
	bwc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bwc == 0 {
		goto h
	}
	goto FS
Fr:
	bwe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bwe == 0 {
		goto h
	}
	goto Fs
Fo:
	bwg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bwg == 0 {
		goto h
	}
	goto Fp
Fh:
	auB = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if auB == 0 {
		goto h
	}
	bwi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kq) <= uint32(bwi) {
		goto FV
	}
FW:
	auC = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = auC
	if auB != auC {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto h
FV:
	bwj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bwj == 0 {
		goto h
	}
	goto FW
Fi:
	pE = nx<<6&1984 | xx
	qj = 2
	goto bO
Fj:
	bwl = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+2)))
	pE = bwl&63 | (nx<<12&61440 | xx<<6)
	qj = 3
	goto bO
Fk:
	bwm = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+3)))
	auD = 63
	bwn = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+2)))
	pE = bwm&auD | (nx<<18&1835008 | xx<<12 | bwn&auD<<6)
	qj = 4
	goto bO
Fl:
	pE = nx<<24&50331648 | xx<<18 | auG<<12 | auF<<6 | auE
	qj = 5
	goto bO
Fm:
	CM = kq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = CM
	bws = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bws) <= uint32(CM) {
		goto h
	}
	bwt = int32(*(*uint8)(unsafe.Add(a, uint32(CM))))
	if bwt == 10 {
		CN = 2
		goto d5
	}
	auK = CM
	goto Fn
E9:
	auM = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if auM == 0 {
		goto h
	}
	bww = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kG) <= uint32(bww) {
		goto FX
	}
FY:
	auN = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = auN
	if auM != auN {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto h
FX:
	bwx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bwx == 0 {
		goto h
	}
	goto FY
Fa:
	kr = ny<<6&1984 | xy
	s1 = 2
	goto bN
Fb:
	bwz = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+2)))
	kr = bwz&63 | (ny<<12&61440 | xy<<6)
	s1 = 3
	goto bN
Fc:
	bwA = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+3)))
	auO = 63
	bwB = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+2)))
	kr = bwA&auO | (ny<<18&1835008 | xy<<12 | bwB&auO<<6)
	s1 = 4
	goto bN
Fd:
	kr = ny<<24&50331648 | xy<<18 | auR<<12 | auQ<<6 | auP
	s1 = 5
	goto bN
Fe:
	auT = base.B2i32(gv == auL)
	goto Ff
E1:
	auW = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if auW == 0 {
		goto h
	}
	bwH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kH) <= uint32(bwH) {
		goto FZ
	}
F0:
	auX = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = auX
	if auW != auX {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto h
FZ:
	bwI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bwI == 0 {
		goto h
	}
	goto F0
E2:
	qk = nz<<6&1984 | xz
	s2 = 2
	goto bM
E3:
	bwK = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+2)))
	qk = bwK&63 | (nz<<12&61440 | xz<<6)
	s2 = 3
	goto bM
E4:
	bwL = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+3)))
	auY = 63
	bwM = int32(*(*uint8)(unsafe.Add(a, uint32(kH)+2)))
	qk = bwL&auY | (nz<<18&1835008 | xz<<12 | bwM&auY<<6)
	s2 = 4
	goto bM
E5:
	qk = nz<<24&50331648 | xz<<18 | au1<<12 | au0<<6 | auZ
	s2 = 5
	goto bM
E6:
	au3 = base.B2i32(gv == auV)
	goto E7
EW:
	au5 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if au5 == 0 {
		goto h
	}
	bwS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kI) <= uint32(bwS) {
		goto F1
	}
F2:
	au6 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = au6
	if au5 != au6 {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto h
F1:
	bwT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bwT == 0 {
		goto h
	}
	goto F2
EX:
	bwU = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+1)))
	xA = bwU & 63
	if nA&32 == 0 {
		goto F3
	}
	if nA&16 == 0 {
		goto F4
	}
	if nA&8 == 0 {
		goto F5
	}
	bwY = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+4)))
	N9 = 63
	au8 = bwY & N9
	bwZ = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+3)))
	au9 = bwZ & N9
	bw0 = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+2)))
	ava = bw0 & N9
	if nA&4 == 0 {
		goto F6
	}
	bw1 = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+5)))
	avb = 6
	s3 = bw1&63 | (nA<<30&1073741824 | xA<<24 | ava<<18 | au9<<12 | au8<<(uint(avb)%32))
	s4 = avb
c3:
	if 255 < uint32(s3) {
		ave = s4
		goto EZ
	}
	avc = s4
	avd = s3
	goto EY
F3:
	s3 = nA<<6&1984 | xA
	s4 = 2
	goto c3
F4:
	bwV = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+2)))
	s3 = bwV&63 | (nA<<12&61440 | xA<<6)
	s4 = 3
	goto c3
F5:
	bwW = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+3)))
	au7 = 63
	bwX = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+2)))
	s3 = bwW&au7 | (nA<<18&1835008 | xA<<12 | bwX&au7<<6)
	s4 = 4
	goto c3
F6:
	s3 = nA<<24&50331648 | xA<<18 | ava<<12 | au9<<6 | au8
	s4 = 5
	goto c3
ES:
	avg = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if avg == 0 {
		goto h
	}
	bw5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kJ) <= uint32(bw5) {
		goto F7
	}
F8:
	avh = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = avh
	if avg != avh {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto h
F7:
	bw6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bw6 == 0 {
		goto h
	}
	goto F8
ET:
	bw7 = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+1)))
	xB = bw7 & 63
	if nB&32 == 0 {
		goto F9
	}
	if nB&16 == 0 {
		goto Ga
	}
	if nB&8 == 0 {
		goto Gb
	}
	bxb = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+4)))
	Ob = 63
	avj = bxb & Ob
	bxc = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+3)))
	avk = bxc & Ob
	bxd = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+2)))
	avl = bxd & Ob
	if nB&4 == 0 {
		goto Gc
	}
	bxe = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+5)))
	avm = 6
	s5 = bxe&63 | (nB<<30&1073741824 | xB<<24 | avl<<18 | avk<<12 | avj<<(uint(avm)%32))
	xC = avm
c4:
	if 255 < uint32(s5) {
		goto h
	}
	avn = xC
	avo = s5
	goto EU
F9:
	s5 = nB<<6&1984 | xB
	xC = 2
	goto c4
Ga:
	bw8 = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+2)))
	s5 = bw8&63 | (nB<<12&61440 | xB<<6)
	xC = 3
	goto c4
Gb:
	bw9 = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+3)))
	avi = 63
	bxa = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+2)))
	s5 = bw9&avi | (nB<<18&1835008 | xB<<12 | bxa&avi<<6)
	xC = 4
	goto c4
Gc:
	s5 = nB<<24&50331648 | xB<<18 | avl<<12 | avk<<6 | avj
	xC = 5
	goto c4
EJ:
	avq = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if avq == 0 {
		goto h
	}
	bxi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kK) <= uint32(bxi) {
		goto Gd
	}
Ge:
	avr = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = avr
	if avq != avr {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto h
Gd:
	bxj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bxj == 0 {
		goto h
	}
	goto Ge
EK:
	avx = 1
	avy = nC
	goto EQ
EL:
	s6 = nC<<6&1984 | xD
	s7 = 2
	goto c2
EM:
	bxl = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+2)))
	s6 = bxl&63 | (nC<<12&61440 | xD<<6)
	s7 = 3
	goto c2
EN:
	bxm = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+3)))
	avs = 63
	bxn = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+2)))
	s6 = bxm&avs | (nC<<18&1835008 | xD<<12 | bxn&avs<<6)
	s7 = 4
	goto c2
EO:
	s6 = nC<<24&50331648 | xD<<18 | avv<<12 | avu<<6 | avt
	s7 = 5
	goto c2
EB:
	avB = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if avB == 0 {
		goto h
	}
	bxv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kL) <= uint32(bxv) {
		goto Gf
	}
Gg:
	avC = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = avC
	if avB == avC {
		goto h
	}
	gA = h
	gB = i
	gC = j
	gD = k
	gE = f
	gF = l
	gG = n
	gH = o
	gI = p
	gJ = q
	gK = e
	gL = r
	gM = s
	gN = t
	gO = u
	gP = v
	gQ = w
	gR = x
	gS = y
	gT = z
	gU = A
	gV = B
	gW = C
	gX = D
	gY = E
	gZ = F
	g0 = G
	g1 = H
	g2 = I
	g3 = J
	g4 = K
	g5 = L
	g6 = N
	g7 = O
	g8 = P
	g9 = Q
	ha = R
	hb = S
	hc = T
	hd = U
	he = V
	goto o
Gf:
	bxw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bxw == 0 {
		goto h
	}
	goto Gg
EC:
	avI = 1
	avJ = nD
	goto EH
ED:
	s8 = nD<<6&1984 | xE
	xF = 2
	goto c1
EE:
	bxy = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+2)))
	s8 = bxy&63 | (nD<<12&61440 | xE<<6)
	xF = 3
	goto c1
EF:
	bxz = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+3)))
	avD = 63
	bxA = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+2)))
	s8 = bxz&avD | (nD<<18&1835008 | xE<<12 | bxA&avD<<6)
	xF = 4
	goto c1
EG:
	s8 = nD<<24&50331648 | xE<<18 | avG<<12 | avF<<6 | avE
	xF = 5
	goto c1
Ew:
	avL = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if avL == 0 {
		goto h
	}
	bxI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kM) <= uint32(bxI) {
		goto Gh
	}
Gi:
	avM = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = avM
	if avL != avM {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto h
Gh:
	bxJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bxJ == 0 {
		goto h
	}
	goto Gi
Ex:
	bxK = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+1)))
	xG = bxK & 63
	if nE&32 == 0 {
		goto Gj
	}
	if nE&16 == 0 {
		goto Gk
	}
	if nE&8 == 0 {
		goto Gl
	}
	bxO = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+4)))
	Oh = 63
	avO = bxO & Oh
	bxP = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+3)))
	avP = bxP & Oh
	bxQ = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+2)))
	avQ = bxQ & Oh
	if nE&4 == 0 {
		goto Gm
	}
	bxR = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+5)))
	avR = 6
	s9 = bxR&63 | (nE<<30&1073741824 | xG<<24 | avQ<<18 | avP<<12 | avO<<(uint(avR)%32))
	ta = avR
c5:
	if 255 < uint32(s9) {
		avU = ta
		goto Ez
	}
	avS = ta
	avT = s9
	goto Ey
Gj:
	s9 = nE<<6&1984 | xG
	ta = 2
	goto c5
Gk:
	bxL = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+2)))
	s9 = bxL&63 | (nE<<12&61440 | xG<<6)
	ta = 3
	goto c5
Gl:
	bxM = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+3)))
	avN = 63
	bxN = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+2)))
	s9 = bxM&avN | (nE<<18&1835008 | xG<<12 | bxN&avN<<6)
	ta = 4
	goto c5
Gm:
	s9 = nE<<24&50331648 | xG<<18 | avQ<<12 | avP<<6 | avO
	ta = 5
	goto c5
Es:
	avW = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if avW == 0 {
		goto h
	}
	bxV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kN) <= uint32(bxV) {
		goto Gn
	}
Go:
	avX = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = avX
	if avW != avX {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto h
Gn:
	bxW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bxW == 0 {
		goto h
	}
	goto Go
Et:
	bxX = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+1)))
	xH = bxX & 63
	if nF&32 == 0 {
		goto Gp
	}
	if nF&16 == 0 {
		goto Gq
	}
	if nF&8 == 0 {
		goto Gr
	}
	bx1 = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+4)))
	Oj = 63
	avZ = bx1 & Oj
	bx2 = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+3)))
	av0 = bx2 & Oj
	bx3 = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+2)))
	av1 = bx3 & Oj
	if nF&4 == 0 {
		goto Gs
	}
	bx4 = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+5)))
	av2 = 6
	tb = bx4&63 | (nF<<30&1073741824 | xH<<24 | av1<<18 | av0<<12 | avZ<<(uint(av2)%32))
	xI = av2
c6:
	if 255 < uint32(tb) {
		goto h
	}
	av3 = xI
	av4 = tb
	goto Eu
Gp:
	tb = nF<<6&1984 | xH
	xI = 2
	goto c6
Gq:
	bxY = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+2)))
	tb = bxY&63 | (nF<<12&61440 | xH<<6)
	xI = 3
	goto c6
Gr:
	bxZ = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+3)))
	avY = 63
	bx0 = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+2)))
	tb = bxZ&avY | (nF<<18&1835008 | xH<<12 | bx0&avY<<6)
	xI = 4
	goto c6
Gs:
	tb = nF<<24&50331648 | xH<<18 | av1<<12 | av0<<6 | avZ
	xI = 5
	goto c6
i:
	axe = 2
	if ev == axe {
		ae = axe
		goto d
	}
	bzq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	EK = h
	EL = ev
	EM = i
	EN = j
	EO = k
	EP = f
	EQ = l
	VZ = bzq
	wd = b
	V0 = ah
	ER = g
	ES = W
	ET = X
	EU = Y
	EV = Z
	EW = aa
	EX = n
	EY = ad
	EZ = o
	E0 = p
	E1 = ag
	E2 = q
	E3 = ar
	E4 = af
	E5 = e
	V1 = ay
	E6 = r
	E7 = s
	E8 = au
	E9 = t
	Fa = u
	Fb = v
	Fc = w
	Fd = ai
	Fe = x
	Ff = y
	Fg = z
	Fh = A
	Fi = B
	Fj = C
	Fk = D
	Fl = E
	Fm = F
	Fn = aj
	Fo = G
	Fp = H
	Fq = as
	Fr = at
	Fs = I
	Ft = J
	Fu = K
	Fv = L
	Fw = N
	Fx = ak
	Fy = al
	Fz = aq
	FA = am
	FB = O
	FC = P
	FD = Q
	FE = R
	FF = S
	FG = T
	FH = U
	FI = V
	FJ = an
	FK = ao
	FL = ap
	goto dC
Gt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI + awr
	goto i
v7:
	xT = eI
	OB = eK
Gu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OB) {
		goto i
	}
	bzk = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bzk) <= uint32(xT) {
		goto Gv
	}
	bzn = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bzo = int32(*(*uint8)(unsafe.Add(a, uint32(xT))))
	bzp = int32(*(*uint8)(unsafe.Add(a, uint32(bzn+bzo))))
	if bzp&16 == 0 {
		goto i
	}
	axc = 1
	axd = xT + axc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = axd
	xT = axd
	OB = OB + axc
	goto Gu
v6:
	xS = eI
	OA = eK
Gw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(OA) {
		goto i
	}
	bze = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bze) <= uint32(xS) {
		goto Gx
	}
	bzh = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bzi = int32(*(*uint8)(unsafe.Add(a, uint32(xS))))
	bzj = int32(*(*uint8)(unsafe.Add(a, uint32(bzh+bzi))))
	if bzj&16 != 0 {
		goto i
	}
	aw8 = 1
	aw9 = xS + aw8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw9
	xS = aw9
	OA = OA + aw8
	goto Gw
v5:
	xR = eI
	Oz = eK
Gy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Oz) {
		goto i
	}
	by8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(by8) <= uint32(xR) {
		goto Gz
	}
	bzb = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bzc = int32(*(*uint8)(unsafe.Add(a, uint32(xR))))
	bzd = int32(*(*uint8)(unsafe.Add(a, uint32(bzb+bzc))))
	if bzd&1 == 0 {
		goto i
	}
	aw4 = 1
	aw5 = xR + aw4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw5
	xR = aw5
	Oz = Oz + aw4
	goto Gy
v4:
	xQ = eI
	Oy = eK
GA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Oy) {
		goto i
	}
	by2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(by2) <= uint32(xQ) {
		goto GB
	}
	by5 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	by6 = int32(*(*uint8)(unsafe.Add(a, uint32(xQ))))
	by7 = int32(*(*uint8)(unsafe.Add(a, uint32(by5+by6))))
	if by7&1 != 0 {
		goto i
	}
	aw0 = 1
	aw1 = xQ + aw0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw1
	xQ = aw1
	Oy = Oy + aw0
	goto GA
v3:
	xP = eI
	Ox = eK
GC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Ox) {
		goto i
	}
	byW = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(byW) <= uint32(xP) {
		goto GD
	}
	byZ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	by0 = int32(*(*uint8)(unsafe.Add(a, uint32(xP))))
	by1 = int32(*(*uint8)(unsafe.Add(a, uint32(byZ+by0))))
	if by1&8 == 0 {
		goto i
	}
	awW = 1
	awX = xP + awW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = awX
	xP = awX
	Ox = Ox + awW
	goto GC
v2:
	xO = eI
	Ow = eK
GE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Ow) {
		goto i
	}
	byQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(byQ) <= uint32(xO) {
		goto GF
	}
	byT = *(*int32)(unsafe.Add(a, uint32(g)+48))
	byU = int32(*(*uint8)(unsafe.Add(a, uint32(xO))))
	byV = int32(*(*uint8)(unsafe.Add(a, uint32(byT+byU))))
	if byV&8 != 0 {
		goto i
	}
	awS = 1
	awT = xO + awS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = awT
	xO = awT
	Ow = Ow + awS
	goto GE
we:
	xN = eI
	Ov = eK
GG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Ov) {
		goto i
	}
	byN = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(byN) <= uint32(xN) {
		goto GH
	}
	awN = int32(*(*uint8)(unsafe.Add(a, uint32(xN))))
	if base.B2i32(4 <= uint32(awN-10))&base.B2i32(awN != 133) != 0 {
		goto i
	}
	awO = 1
	awP = xN + awO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = awP
	xN = awP
	Ov = Ov + awO
	goto GG
wd:
	xM = eI
	Ou = eK
GI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Ou) {
		goto i
	}
	byK = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(byK) <= uint32(xM) {
		goto GJ
	}
	awI = int32(*(*uint8)(unsafe.Add(a, uint32(xM))))
	if base.B2i32(uint32(awI-10) < 4)|base.B2i32(awI == 133) != 0 {
		goto i
	}
	awJ = 1
	awK = xM + awJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = awK
	xM = awK
	Ou = Ou + awJ
	goto GI
wc:
	xL = eI
	Os = eK
GK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Os) {
		goto i
	}
	byH = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(byH) <= uint32(xL) {
		goto GL
	}
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(xL))))
	if base.B2i32(base.B2i32(Ot == 9)|base.B2i32(Ot == 160) == 0)&base.B2i32(Ot != 32) != 0 {
		goto i
	}
	awE = 1
	awF = xL + awE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = awF
	xL = awF
	Os = Os + awE
	goto GK
wb:
	xK = eI
	Oq = eK
GM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(Oq) {
		goto i
	}
	byE = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(byE) <= uint32(xK) {
		goto GN
	}
	Or = int32(*(*uint8)(unsafe.Add(a, uint32(xK))))
	if base.B2i32(Or == 9)|base.B2i32(Or == 32)|base.B2i32(Or == 160) != 0 {
		goto i
	}
	awA = 1
	awB = xK + awA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = awB
	xK = awB
	Oq = Oq + awA
	goto GM
wa:
	td = eI
	On = eK
GO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eH) <= uint32(On) {
		goto i
	}
	byy = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(byy) <= uint32(td) {
		goto GP
	}
	Oo = 1
	Op = int32(*(*uint8)(unsafe.Add(a, uint32(td))))
	switch Op - 10 {
	case 0:
		CQ = Oo
		goto d7
	default:
	case 3:
		goto GQ
	}
	byD = int32(*(*uint16)(unsafe.Add(a, uint32(g)+62)))
	if byD == 2 {
		goto i
	}
	if uint32(Op-11) < 2 {
		CQ = Oo
		goto d7
	}
	if Op != 133 {
		goto i
	}
	CQ = Oo
d7:
	aww = CQ + td
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aww
	awx = aww
GR:
	td = awx
	On = On + 1
	goto GO
v9:
	awr = eH - eK
	Om = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(awr) <= uint32(Om-eI) {
		goto Gt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Om
	aws = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aws == 0 {
		goto i
	}
	byw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Om) <= uint32(byw) {
		goto GS
	}
GT:
	awt = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = awt
	if aws != awt {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
v8:
	iA = eI
	Ok = eK
	av7 = eH
GU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(av7) <= uint32(Ok) {
		goto i
	}
	CO = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(CO) <= uint32(iA) {
		goto GV
	}
	awa = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if awa != 0 {
		goto GW
	}
	awm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(CO-awm) < uint32(iA) {
		o0 = iA
		goto d8
	}
	byl = int32(*(*uint8)(unsafe.Add(a, uint32(iA))))
	bym = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if byl != bym {
		o0 = iA
		goto d8
	}
	if awm == 1 {
		goto i
	}
	byn = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+1)))
	byo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+149)))
	if byn == byo {
		goto i
	}
	o0 = iA
d8:
	awn = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if awn == 0 {
		tc = o0
		goto bR
	}
	byp = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(o0+1) < uint32(byp) {
		tc = o0
		goto bR
	}
	byq = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if byq != 0 {
		tc = o0
		goto bR
	}
	byr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if byr != 2 {
		tc = o0
		goto bR
	}
	bys = int32(*(*uint8)(unsafe.Add(a, uint32(o0))))
	byt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+148)))
	if bys != byt {
		tc = o0
		goto bR
	}
	awo = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = awo
	if awn != awo {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	byu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tc = byu
bR:
	awp = 1
	awq = tc + awp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = awq
	byv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	iA = awq
	Ok = Ok + awp
	av7 = byv
	goto GU
GV:
	av8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if av8 == 0 {
		goto i
	}
	bx8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(iA) <= uint32(bx8) {
		goto GX
	}
GY:
	av9 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = av9
	if av8 != av9 {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
GX:
	bx9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bx9 == 0 {
		goto i
	}
	goto GY
GW:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(iA))))
	if base.B2i32(af == 0)|base.B2i32(uint32(nG) < 192) != 0 {
		pF = nG
		goto bS
	}
	bya = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+1)))
	xJ = bya & 63
	if nG&32 == 0 {
		goto GZ
	}
	if nG&16 == 0 {
		goto G0
	}
	if nG&8 == 0 {
		goto G1
	}
	bye = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+4)))
	Ol = 63
	awc = bye & Ol
	byf = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+3)))
	awd = byf & Ol
	byg = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+2)))
	awe = byg & Ol
	if nG&4 == 0 {
		goto G2
	}
	byh = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+5)))
	pF = byh&63 | (nG<<30&1073741824 | xJ<<24 | awe<<18 | awd<<12 | awc<<6)
bS:
	if awa == 2 {
		goto G3
	}
	awh = 1
	switch pF - 10 {
	case 0, 1, 2:
		ql = awh
		goto Z
	case 3:
		goto G4
	default:
	}
	if uint32(pF-8232) < 2 {
		goto G5
	}
	if pF == 133 {
		goto G6
	}
	awl = 0
G7:
	if awl != 0 {
		goto i
	}
	byk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o0 = byk
	goto d8
GZ:
	pF = nG<<6&1984 | xJ
	goto bS
G0:
	byb = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+2)))
	pF = byb&63 | (nG<<12&61440 | xJ<<6)
	goto bS
G1:
	byc = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+3)))
	awb = 63
	byd = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+2)))
	pF = byc&awb | (nG<<18&1835008 | xJ<<12 | byd&awb<<6)
	goto bS
G2:
	pF = nG<<24&50331648 | xJ<<18 | awe<<12 | awd<<6 | awc
	goto bS
gh:
	awl = awk
	goto G7
Z:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ql
	awk = 1
	goto gh
G3:
	awf = 1
	switch pF - 10 {
	case 0:
		ql = awf
		goto Z
	default:
		awk = 0
		goto gh
	case 3:
	}
	if uint32(CO-1) <= uint32(iA) {
		ql = awf
		goto Z
	}
	byi = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+1)))
	if byi == 10 {
		goto G8
	}
	awg = 1
G9:
	ql = awg
	goto Z
G8:
	awg = 2
	goto G9
G5:
	ql = 3
	goto Z
G6:
	if af != 0 {
		goto Ha
	}
	awj = 1
Hb:
	ql = awj
	goto Z
G4:
	if uint32(CO-1) <= uint32(iA) {
		ql = awh
		goto Z
	}
	byj = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+1)))
	if byj == 10 {
		goto Hc
	}
	awi = 1
Hd:
	ql = awi
	goto Z
Hc:
	awi = 2
	goto Hd
Ha:
	awj = 2
	goto Hb
GS:
	byx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if byx == 0 {
		goto i
	}
	goto GT
GP:
	awu = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if awu == 0 {
		goto i
	}
	byz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(td) <= uint32(byz) {
		goto He
	}
Hf:
	awv = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = awv
	if awu != awv {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
He:
	byA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if byA == 0 {
		goto i
	}
	goto Hf
GQ:
	CP = td + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = CP
	byB = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(byB) <= uint32(CP) {
		goto i
	}
	byC = int32(*(*uint8)(unsafe.Add(a, uint32(CP))))
	if byC == 10 {
		CQ = 2
		goto d7
	}
	awx = CP
	goto GR
GN:
	awy = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if awy == 0 {
		goto i
	}
	byF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xK) <= uint32(byF) {
		goto Hg
	}
Hh:
	awz = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = awz
	if awy != awz {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
Hg:
	byG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if byG == 0 {
		goto i
	}
	goto Hh
GL:
	awC = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if awC == 0 {
		goto i
	}
	byI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xL) <= uint32(byI) {
		goto Hi
	}
Hj:
	awD = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = awD
	if awC != awD {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
Hi:
	byJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if byJ == 0 {
		goto i
	}
	goto Hj
GJ:
	awG = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if awG == 0 {
		goto i
	}
	byL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xM) <= uint32(byL) {
		goto Hk
	}
Hl:
	awH = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = awH
	if awG != awH {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
Hk:
	byM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if byM == 0 {
		goto i
	}
	goto Hl
GH:
	awL = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if awL == 0 {
		goto i
	}
	byO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xN) <= uint32(byO) {
		goto Hm
	}
Hn:
	awM = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = awM
	if awL != awM {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
Hm:
	byP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if byP == 0 {
		goto i
	}
	goto Hn
GF:
	awQ = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if awQ == 0 {
		goto i
	}
	byR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xO) <= uint32(byR) {
		goto Ho
	}
Hp:
	awR = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = awR
	if awQ != awR {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
Ho:
	byS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if byS == 0 {
		goto i
	}
	goto Hp
GD:
	awU = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if awU == 0 {
		goto i
	}
	byX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xP) <= uint32(byX) {
		goto Hq
	}
Hr:
	awV = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = awV
	if awU != awV {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
Hq:
	byY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if byY == 0 {
		goto i
	}
	goto Hr
GB:
	awY = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if awY == 0 {
		goto i
	}
	by3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xQ) <= uint32(by3) {
		goto Hs
	}
Ht:
	awZ = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = awZ
	if awY != awZ {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
Hs:
	by4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if by4 == 0 {
		goto i
	}
	goto Ht
Gz:
	aw2 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aw2 == 0 {
		goto i
	}
	by9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xR) <= uint32(by9) {
		goto Hu
	}
Hv:
	aw3 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aw3
	if aw2 != aw3 {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
Hu:
	bza = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bza == 0 {
		goto i
	}
	goto Hv
Gx:
	aw6 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aw6 == 0 {
		goto i
	}
	bzf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xS) <= uint32(bzf) {
		goto Hw
	}
Hx:
	aw7 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aw7
	if aw6 != aw7 {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
Hw:
	bzg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bzg == 0 {
		goto i
	}
	goto Hx
Gv:
	axa = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if axa == 0 {
		goto i
	}
	bzl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(xT) <= uint32(bzl) {
		goto Hy
	}
Hz:
	axb = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = axb
	if axa != axb {
		gA = h
		gB = i
		gC = j
		gD = k
		gE = f
		gF = l
		gG = n
		gH = o
		gI = p
		gJ = q
		gK = e
		gL = r
		gM = s
		gN = t
		gO = u
		gP = v
		gQ = w
		gR = x
		gS = y
		gT = z
		gU = A
		gV = B
		gW = C
		gX = D
		gY = E
		gZ = F
		g0 = G
		g1 = H
		g2 = I
		g3 = J
		g4 = K
		g5 = L
		g6 = N
		g7 = O
		g8 = P
		g9 = Q
		ha = R
		hb = S
		hc = T
		hd = U
		he = V
		goto o
	}
	goto i
Hy:
	bzm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bzm == 0 {
		goto i
	}
	goto Hz
Di:
	axf = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if axf == 0 {
		goto f
	}
	bzs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kO) <= uint32(bzs) {
		goto HA
	}
HB:
	axg = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = axg
	if axf != axg {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HA:
	bzt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bzt == 0 {
		goto f
	}
	goto HB
Dj:
	qm = lk<<6&1984 | xU
	rA = 2
	goto aA
Dk:
	bzv = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+2)))
	qm = bzv&63 | (lk<<12&61440 | xU<<6)
	rA = 3
	goto aA
Dl:
	bzw = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+3)))
	axh = 63
	bzx = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+2)))
	qm = bzw&axh | (lk<<18&1835008 | xU<<12 | bzx&axh<<6)
	rA = 4
	goto aA
Dm:
	qm = lk<<24&50331648 | xU<<18 | axk<<12 | axj<<6 | axi
	rA = 5
	goto aA
Db:
	axp = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if axp == 0 {
		goto f
	}
	bzH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kP) <= uint32(bzH) {
		goto HC
	}
HD:
	axq = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = axq
	if axp != axq {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HC:
	bzI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bzI == 0 {
		goto f
	}
	goto HD
Dc:
	qn = ll<<6&1984 | xV
	rB = 2
	goto az
Dd:
	bzK = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+2)))
	qn = bzK&63 | (ll<<12&61440 | xV<<6)
	rB = 3
	goto az
De:
	bzL = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+3)))
	axr = 63
	bzM = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+2)))
	qn = bzL&axr | (ll<<18&1835008 | xV<<12 | bzM&axr<<6)
	rB = 4
	goto az
Df:
	qn = ll<<24&50331648 | xV<<18 | axu<<12 | axt<<6 | axs
	rB = 5
	goto az
C2:
	axx = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if axx == 0 {
		goto f
	}
	bzW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kQ) <= uint32(bzW) {
		goto HE
	}
HF:
	axy = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = axy
	if axx != axy {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HE:
	bzX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bzX == 0 {
		goto f
	}
	goto HF
C3:
	o1 = nH<<6&1984 | xW
	te = 2
	goto bI
C4:
	bzZ = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+2)))
	o1 = bzZ&63 | (nH<<12&61440 | xW<<6)
	te = 3
	goto bI
C5:
	bz0 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+3)))
	axz = 63
	bz1 = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+2)))
	o1 = bz0&axz | (nH<<18&1835008 | xW<<12 | bz1&axz<<6)
	te = 4
	goto bI
C6:
	o1 = nH<<24&50331648 | xW<<18 | axC<<12 | axB<<6 | axA
	te = 5
	goto bI
C7:
	if base.B2i32(gv == 15)^base.B2i32(uint32(o1) < 57344) == 0 {
		goto C8
	}
	goto f
CS:
	axF = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if axF == 0 {
		goto f
	}
	bz7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kR) <= uint32(bz7) {
		goto HG
	}
HH:
	axG = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = axG
	if axF != axG {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HG:
	bz8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bz8 == 0 {
		goto f
	}
	goto HH
CT:
	rC = nI<<6&1984 | xX
	tf = 2
	goto bH
CU:
	bAa = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+2)))
	rC = bAa&63 | (nI<<12&61440 | xX<<6)
	tf = 3
	goto bH
CV:
	bAb = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+3)))
	axH = 63
	bAc = int32(*(*uint8)(unsafe.Add(a, uint32(kR)+2)))
	rC = bAb&axH | (nI<<18&1835008 | xX<<12 | bAc&axH<<6)
	tf = 4
	goto bH
CW:
	rC = nI<<24&50331648 | xX<<18 | axK<<12 | axJ<<6 | axI
	tf = 5
	goto bH
CY:
	if gv == 15 {
		goto CZ
	}
	goto f
CL:
	axO = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if axO == 0 {
		goto f
	}
	bAj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kS) <= uint32(bAj) {
		goto HI
	}
HJ:
	axP = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = axP
	if axO != axP {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HI:
	bAk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bAk == 0 {
		goto f
	}
	goto HJ
CM:
	qo = lm<<6&1984 | xY
	rD = 2
	goto ay
CN:
	bAm = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+2)))
	qo = bAm&63 | (lm<<12&61440 | xY<<6)
	rD = 3
	goto ay
CO:
	bAn = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+3)))
	axQ = 63
	bAo = int32(*(*uint8)(unsafe.Add(a, uint32(kS)+2)))
	qo = bAn&axQ | (lm<<18&1835008 | xY<<12 | bAo&axQ<<6)
	rD = 4
	goto ay
CP:
	qo = lm<<24&50331648 | xY<<18 | axT<<12 | axS<<6 | axR
	rD = 5
	goto ay
ge:
	axW = kS + rD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = axW
	kS = axW
	OL = OL + 1
	goto CK
gd:
	if gv == 15 {
		goto f
	}
	goto ge
Cz:
	axX = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if axX == 0 {
		goto f
	}
	bAx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kT) <= uint32(bAx) {
		goto HK
	}
HL:
	axY = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = axY
	if axX != axY {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HK:
	bAy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bAy == 0 {
		goto f
	}
	goto HL
CA:
	kf = nJ<<6&1984 | xZ
	tg = 2
	goto bG
CB:
	bAA = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+2)))
	kf = bAA&63 | (nJ<<12&61440 | xZ<<6)
	tg = 3
	goto bG
CC:
	bAB = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+3)))
	axZ = 63
	bAC = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+2)))
	kf = bAB&axZ | (nJ<<18&1835008 | xZ<<12 | bAC&axZ<<6)
	tg = 4
	goto bG
CD:
	kf = nJ<<24&50331648 | xZ<<18 | ax2<<12 | ax1<<6 | ax0
	tg = 5
	goto bG
gc:
	ax9 = tg + kT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax9
	kT = ax9
	OO = OO + 1
	goto Cy
CI:
	ax8 = 6
	bAH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(kf)>>(uint(ax8)%32))&33554430)+uint32(_consts[1]))))
	bAI = int32(*(*uint16)(unsafe.Add(a, uint32(bAH<<8+11004208+kf&127<<1))))
	bAJ = int32(*(*uint8)(unsafe.Add(a, uint32(bAI*12)+uint32(_consts[19]))))
	bAK = *(*int32)(unsafe.Add(a, uint32(bAJ<<2)+uint32(_consts[20])))
	if base.B2i32(gv == 15)^base.B2i32(bAK != ax8) != 0 {
		goto f
	}
	goto gc
CE:
	ax5 = base.B2i32(uint32(ax4) <= 23)
	goto CF
CG:
	ax7 = base.B2i32(uint32(ax6) <= 7)
	goto CH
Cs:
	aya = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aya == 0 {
		goto f
	}
	bAM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kU) <= uint32(bAM) {
		goto HM
	}
HN:
	ayb = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ayb
	if aya != ayb {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HM:
	bAN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bAN == 0 {
		goto f
	}
	goto HN
Ct:
	qp = ln<<6&1984 | x0
	rE = 2
	goto ax
Cu:
	bAP = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+2)))
	qp = bAP&63 | (ln<<12&61440 | x0<<6)
	rE = 3
	goto ax
Cv:
	bAQ = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+3)))
	ayc = 63
	bAR = int32(*(*uint8)(unsafe.Add(a, uint32(kU)+2)))
	qp = bAQ&ayc | (ln<<18&1835008 | x0<<12 | bAR&ayc<<6)
	rE = 4
	goto ax
Cw:
	qp = ln<<24&50331648 | x0<<18 | ayf<<12 | aye<<6 | ayd
	rE = 5
	goto ax
Cj:
	ayj = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ayj == 0 {
		goto f
	}
	bA1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kV) <= uint32(bA1) {
		goto HO
	}
HP:
	ayk = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ayk
	if ayj != ayk {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HO:
	bA2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bA2 == 0 {
		goto f
	}
	goto HP
Ck:
	qq = lo<<6&1984 | x1
	rF = 2
	goto aw
Cl:
	bA4 = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+2)))
	qq = bA4&63 | (lo<<12&61440 | x1<<6)
	rF = 3
	goto aw
Cm:
	bA5 = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+3)))
	ayl = 63
	bA6 = int32(*(*uint8)(unsafe.Add(a, uint32(kV)+2)))
	qq = bA5&ayl | (lo<<18&1835008 | x1<<12 | bA6&ayl<<6)
	rF = 4
	goto aw
Cn:
	qq = lo<<24&50331648 | x1<<18 | ayo<<12 | ayn<<6 | aym
	rF = 5
	goto aw
Co:
	bBe = int32(*(*uint16)(unsafe.Add(a, uint32(ayq)+uint32(_consts[22]))))
	bBf = *(*int32)(unsafe.Add(a, uint32(bBe&1023<<2+10967520+int32(uint32(OU)>>3)&536870908)))
	if (int32(uint32(bBf)>>(uint(OU)%32))^base.B2i32(gv == 15))&1 != 0 {
		goto Cp
	}
	goto f
Cc:
	ays = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ays == 0 {
		goto f
	}
	bBh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kW) <= uint32(bBh) {
		goto HQ
	}
HR:
	ayt = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ayt
	if ays != ayt {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HQ:
	bBi = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bBi == 0 {
		goto f
	}
	goto HR
Cd:
	qr = lp<<6&1984 | x2
	rG = 2
	goto av
Ce:
	bBk = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+2)))
	qr = bBk&63 | (lp<<12&61440 | x2<<6)
	rG = 3
	goto av
Cf:
	bBl = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+3)))
	ayu = 63
	bBm = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+2)))
	qr = bBl&ayu | (lp<<18&1835008 | x2<<12 | bBm&ayu<<6)
	rG = 4
	goto av
Cg:
	qr = lp<<24&50331648 | x2<<18 | ayx<<12 | ayw<<6 | ayv
	rG = 5
	goto av
B5:
	ayA = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ayA == 0 {
		goto f
	}
	bBw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kX) <= uint32(bBw) {
		goto HS
	}
HT:
	ayB = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ayB
	if ayA != ayB {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HS:
	bBx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bBx == 0 {
		goto f
	}
	goto HT
B6:
	qs = lq<<6&1984 | x3
	rH = 2
	goto au
B7:
	bBz = int32(*(*uint8)(unsafe.Add(a, uint32(kX)+2)))
	qs = bBz&63 | (lq<<12&61440 | x3<<6)
	rH = 3
	goto au
B8:
	bBA = int32(*(*uint8)(unsafe.Add(a, uint32(kX)+3)))
	ayC = 63
	bBB = int32(*(*uint8)(unsafe.Add(a, uint32(kX)+2)))
	qs = bBA&ayC | (lq<<18&1835008 | x3<<12 | bBB&ayC<<6)
	rH = 4
	goto au
B9:
	qs = lq<<24&50331648 | x3<<18 | ayF<<12 | ayE<<6 | ayD
	rH = 5
	goto au
BY:
	ayI = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ayI == 0 {
		goto f
	}
	bBL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(kY) <= uint32(bBL) {
		goto HU
	}
HV:
	ayJ = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ayJ
	if ayI != ayJ {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto f
HU:
	bBM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bBM == 0 {
		goto f
	}
	goto HV
BZ:
	qt = lr<<6&1984 | x4
	rI = 2
	goto at
B0:
	bBO = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+2)))
	qt = bBO&63 | (lr<<12&61440 | x4<<6)
	rI = 3
	goto at
B1:
	bBP = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+3)))
	ayK = 63
	bBQ = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+2)))
	qt = bBP&ayK | (lr<<18&1835008 | x4<<12 | bBQ&ayK<<6)
	rI = 4
	goto at
B2:
	qt = lr<<24&50331648 | x4<<18 | ayN<<12 | ayM<<6 | ayL
	rI = 5
	goto at
p0:
	ayR = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ayR == 0 {
		dn = ae
		do = ah
		goto e
	}
	bB2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jq) <= uint32(bB2) {
		goto HW
	}
HX:
	ayS = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ayS
	if ayR == ayS {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
HW:
	bB3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bB3 == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto HX
p1:
	ayT = jq + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ayT
	bB4 = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+1)))
	th = ayT
	rJ = nK<<6&1984 | bB4&63
	goto a4
p2:
	bB6 = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+2)))
	ayU = jq + 3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ayU
	th = ayU
	rJ = bB6&63 | (nK<<12&61440 | CR<<6)
	goto a4
p3:
	bB7 = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+3)))
	bB8 = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+2)))
	ayV = jq + 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ayV
	ayW = 63
	th = ayV
	rJ = bB7&ayW | (nK<<18&1835008 | CR<<12 | bB8&ayW<<6)
	goto a4
p4:
	ay0 = jq + 5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay0
	th = ay0
	rJ = nK<<24&50331648 | CR<<18 | ayZ<<12 | ayY<<6 | ayX
	goto a4
HY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jr
	bCH = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if uint32(jr) < uint32(bCH) {
		goto d9
	}
	azo = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if azo == 0 {
		goto d9
	}
	bCI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jr) <= uint32(bCI) {
		goto HZ
	}
H0:
	azp = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = azp
	if azo != azp {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
d9:
	bCK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bCK + 1
	goto d
dI:
	goto HY
p6:
	rK = nL<<6&1984 | x5
	tj = 2
	goto a5
p7:
	bCj = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+2)))
	rK = bCj&63 | (nL<<12&61440 | x5<<6)
	tj = 3
	goto a5
p8:
	bCk = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+3)))
	ay6 = 63
	bCl = int32(*(*uint8)(unsafe.Add(a, uint32(jr)+2)))
	rK = bCk&ay6 | (nL<<18&1835008 | x5<<12 | bCl&ay6<<6)
	tj = 4
	goto a5
p9:
	rK = nL<<24&50331648 | x5<<18 | ay9<<12 | ay8<<6 | ay7
	tj = 5
	goto a5
qa:
	if af == 0 {
		goto H1
	}
	azd = jr
H2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O5 = azd - 1
	bCt = int32(*(*int8)(unsafe.Add(a, uint32(O5))))
	if bCt < -64 {
		azd = O5
		goto H2
	}
	aze = O5
H3:
	CS = aze
	O6 = 0
H4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(CS) <= uint32(bCd) {
		goto gi
	}
	if af != 0 {
		goto H5
	}
	azl = CS - 1
	bCC = int32(*(*uint8)(unsafe.Add(a, uint32(azl))))
	rM = azl
	qu = bCC
aD:
	bCD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qu)>>6)&33554430)+uint32(_consts[1]))))
	bCE = int32(*(*uint16)(unsafe.Add(a, uint32(bCD<<8+11004208+qu&127<<1))))
	bCF = int32(*(*uint8)(unsafe.Add(a, uint32(bCE*12)+uint32(_consts[3]))))
	if bCF != 11 {
		goto gi
	}
	CS = rM
	O6 = O6 + 1
	goto H4
H1:
	aze = jr - 1
	goto H3
H6:
	if O6&1 != 0 {
		goto dI
	}
	goto qb
gi:
	goto H6
H5:
	azf = CS
H7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kg = azf - 1
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(kg))))
	if ls&192 == 128 {
		azf = kg
		goto H7
	}
	if uint32(ls) < 192 {
		rM = kg
		qu = ls
		goto aD
	}
	bCu = int32(*(*uint8)(unsafe.Add(a, uint32(kg+1))))
	x6 = bCu & 63
	if ls&32 == 0 {
		goto H8
	}
	if ls&16 == 0 {
		goto H9
	}
	if ls&8 == 0 {
		goto Ia
	}
	azh = 4
	bCy = int32(*(*uint8)(unsafe.Add(a, uint32(kg+azh))))
	O7 = 63
	azi = bCy & O7
	bCz = int32(*(*uint8)(unsafe.Add(a, uint32(kg+3))))
	azj = bCz & O7
	bCA = int32(*(*uint8)(unsafe.Add(a, uint32(kg+2))))
	azk = bCA & O7
	if ls&azh == 0 {
		goto Ib
	}
	bCB = int32(*(*uint8)(unsafe.Add(a, uint32(kg+5))))
	rM = kg
	qu = bCB&63 | (ls<<30&1073741824 | x6<<24 | azk<<18 | azj<<12 | azi<<6)
	goto aD
H8:
	rM = kg
	qu = ls<<6&1984 | x6
	goto aD
H9:
	bCv = int32(*(*uint8)(unsafe.Add(a, uint32(kg+2))))
	rM = kg
	qu = bCv&63 | (ls<<12&61440 | x6<<6)
	goto aD
Ia:
	bCw = int32(*(*uint8)(unsafe.Add(a, uint32(kg+3))))
	azg = 63
	bCx = int32(*(*uint8)(unsafe.Add(a, uint32(kg+2))))
	rM = kg
	qu = bCw&azg | (ls<<18&1835008 | x6<<12 | bCx&azg<<6)
	goto aD
Ib:
	rM = kg
	qu = ls<<24&50331648 | x6<<18 | azk<<12 | azj<<6 | azi
	goto aD
qc:
	azm = O8
	goto qd
qe:
	azn = rL
	goto qf
HZ:
	bCJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bCJ == 0 {
		goto d9
	}
	goto H0
pI:
	azq = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if azq == 0 {
		dn = ae
		do = ah
		goto e
	}
	bCM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(js) <= uint32(bCM) {
		goto Ic
	}
Id:
	azr = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = azr
	if azq == azr {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Ic:
	bCN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bCN == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto Id
pJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = js + 2
	bCO = int32(*(*uint8)(unsafe.Add(a, uint32(js)+1)))
	hs = nM<<6&1984 | bCO&63
	goto a3
pK:
	bCQ = int32(*(*uint8)(unsafe.Add(a, uint32(js)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = js + 3
	hs = bCQ&63 | (nM<<12&61440 | CT<<6)
	goto a3
pL:
	bCR = int32(*(*uint8)(unsafe.Add(a, uint32(js)+3)))
	bCS = int32(*(*uint8)(unsafe.Add(a, uint32(js)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = js + 4
	azt = 63
	hs = bCR&azt | (nM<<18&1835008 | CT<<12 | bCS&azt<<6)
	goto a3
pM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = js + 5
	hs = nM<<24&50331648 | CT<<18 | azw<<12 | azv<<6 | azu
	goto a3
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 3
	goto d
Ie:
	bDg = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[19]))))
	bDh = *(*int32)(unsafe.Add(a, uint32(bDg<<2)+uint32(_consts[20])))
	if base.B2i32(eJ == 15)^base.B2i32(bDh != 6) != 0 {
		dn = ae
		do = ah
		goto e
	}
	goto r
c7:
	if eJ == 15 {
		dn = ae
		do = ah
		goto e
	}
	goto r
gj:
	azE = hs - 8232
	if int32(1)<<(uint(azE)%32)&131 != 0 {
		goto If
	}
	azF = 0
Ig:
	if base.B2i32(hs == 133)|base.B2i32(hs == 160)|azF|(base.B2i32(hs == 5760)|base.B2i32(hs == 6158)|base.B2i32(hs == 12288)) != 0 {
		goto c7
	}
	if hs != 8287 {
		goto Ie
	}
	goto c7
Ih:
	if int32(1)<<(uint(azA)%32)&8388639 != 0 {
		goto c7
	}
	goto gj
pZ:
	bDe = int32(*(*uint16)(unsafe.Add(a, uint32(nN)+uint32(_consts[31]))))
	azD = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bDf = *(*int32)(unsafe.Add(a, uint32(bDe&4095<<2+10968288+int32(uint32(azD)>>3)&28)))
	if int32(uint32(bDf)>>(uint(azD)%32))&1 == base.B2i32(eJ == 15) {
		dn = ae
		do = ah
		goto e
	}
	goto r
pY:
	bDc = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bDd = int32(*(*uint16)(unsafe.Add(a, uint32(nN)+uint32(_consts[22]))))
	if base.B2i32(eJ == 15)^base.B2i32(bDc != int32(uint32(bDd)>>11)) != 0 {
		dn = ae
		do = ah
		goto e
	}
	goto r
pX:
	if base.B2i32(hs == 36)|base.B2i32(hs == 64)|(base.B2i32(hs == 96)|base.B2i32(uint32(hs-160) < 55136)) == 0 {
		goto Ii
	}
	if eJ == 15 {
		dn = ae
		do = ah
		goto e
	}
	goto r
pW:
	bDb = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	Pc = bDb<<2 + 10966784
Ij:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	azC = *(*int32)(unsafe.Add(a, uint32(Pc)))
	if uint32(hs) < uint32(azC) {
		goto Ik
	}
	if hs != azC {
		Pc = Pc + 4
		goto Ij
	}
	if eJ == 15 {
		dn = ae
		do = ah
		goto e
	}
	goto r
pV:
	Pb = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[19]))))
	azB = *(*int32)(unsafe.Add(a, uint32(Pb<<2)+uint32(_consts[20])))
	if base.B2i32(azB == 1)|base.B2i32(Pb == 12)|base.B2i32(azB == 3) == 0 {
		goto Il
	}
	if eJ == 15 {
		dn = ae
		do = ah
		goto e
	}
	goto r
pU:
	if uint32(hs+-8192) < 11 {
		goto c7
	}
	azA = hs - 9
	if uint32(azA) <= 23 {
		goto Ih
	}
	goto gj
pT:
	bDa = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[19]))))
	azz = *(*int32)(unsafe.Add(a, uint32(bDa<<2)+uint32(_consts[20])))
	if azz != 1 {
		goto Im
	}
	if eJ == 15 {
		dn = ae
		do = ah
		goto e
	}
	goto r
pS:
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bC7 = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[21]))))
	if Pa != bC7 {
		goto In
	}
	if eJ == 15 {
		dn = ae
		do = ah
		goto e
	}
	goto r
pR:
	bC5 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bC6 = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[21]))))
	if base.B2i32(eJ == 15)^base.B2i32(bC5 != bC6) != 0 {
		dn = ae
		do = ah
		goto e
	}
	goto r
pQ:
	bC3 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	bC4 = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[19]))))
	if base.B2i32(eJ == 15)^base.B2i32(bC3 != bC4) != 0 {
		dn = ae
		do = ah
		goto e
	}
	goto r
pP:
	bC0 = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[19]))))
	bC1 = *(*int32)(unsafe.Add(a, uint32(bC0<<2)+uint32(_consts[20])))
	bC2 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	if base.B2i32(eJ == 15)^base.B2i32(bC1 != bC2) != 0 {
		dn = ae
		do = ah
		goto e
	}
	goto r
pO:
	azy = int32(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[19]))))
	switch azy - 5 {
	case 0, 4:
		goto Io
	default:
	}
	if base.B2i32(eJ == 15)^base.B2i32(azy != 8) != 0 {
		dn = ae
		do = ah
		goto e
	}
	goto r
pN:
	if eJ == 15 {
		dn = ae
		do = ah
		goto e
	}
	goto r
Io:
	if eJ == 15 {
		dn = ae
		do = ah
		goto e
	}
	goto r
In:
	bC8 = int32(*(*uint16)(unsafe.Add(a, uint32(nN)+uint32(_consts[22]))))
	bC9 = *(*int32)(unsafe.Add(a, uint32(bC8&1023<<2+10967520+int32(uint32(Pa)>>3)&28)))
	if (int32(uint32(bC9)>>(uint(Pa)%32))^base.B2i32(eJ == 15))&1 == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto r
Im:
	if base.B2i32(eJ == 15)^base.B2i32(azz != 3) != 0 {
		dn = ae
		do = ah
		goto e
	}
	goto r
Il:
	if base.B2i32(eJ == 15)^base.B2i32(Pb != 16) != 0 {
		dn = ae
		do = ah
		goto e
	}
	goto r
Ik:
	if eJ != 15 {
		dn = ae
		do = ah
		goto e
	}
	goto r
Ii:
	if base.B2i32(eJ == 15)^base.B2i32(uint32(hs) < 57344) != 0 {
		dn = ae
		do = ah
		goto e
	}
	goto r
If:
	azF = base.B2i32(uint32(azE) <= 7)
	goto Ig
pD:
	azG = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if azG == 0 {
		dn = ae
		do = ah
		goto e
	}
	bDj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jt) <= uint32(bDj) {
		goto Ip
	}
Iq:
	azH = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = azH
	if azG == azH {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Ip:
	bDk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bDk == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto Iq
pE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jt + 2
	bDl = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+1)))
	qv = nO<<6&1984 | bDl&63
	goto a2
pF:
	bDn = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jt + 3
	qv = bDn&63 | (nO<<12&61440 | CU<<6)
	goto a2
pG:
	bDo = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+3)))
	bDp = int32(*(*uint8)(unsafe.Add(a, uint32(jt)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jt + 4
	azJ = 63
	qv = bDo&azJ | (nO<<18&1835008 | CU<<12 | bDp&azJ<<6)
	goto a2
pH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jt + 5
	qv = nO<<24&50331648 | CU<<18 | azM<<12 | azL<<6 | azK
	goto a2
py:
	azO = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if azO == 0 {
		dn = ae
		do = ah
		goto e
	}
	bDv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(ju) <= uint32(bDv) {
		goto Ir
	}
Is:
	azP = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = azP
	if azO == azP {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Ir:
	bDw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bDw == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto Is
pz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ju + 2
	bDx = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+1)))
	qw = nP<<6&1984 | bDx&63
	goto a1
pA:
	bDz = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ju + 3
	qw = bDz&63 | (nP<<12&61440 | CV<<6)
	goto a1
pB:
	bDA = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+3)))
	bDB = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ju + 4
	azR = 63
	qw = bDA&azR | (nP<<18&1835008 | CV<<12 | bDB&azR<<6)
	goto a1
pC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ju + 5
	qw = nP<<24&50331648 | CV<<18 | azU<<12 | azT<<6 | azS
	goto a1
pt:
	azW = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if azW == 0 {
		dn = ae
		do = ah
		goto e
	}
	bDH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jv) <= uint32(bDH) {
		goto It
	}
Iu:
	azX = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = azX
	if azW == azX {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
It:
	bDI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bDI == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto Iu
pu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jv + 2
	bDJ = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+1)))
	ks = nQ<<6&1984 | bDJ&63
	goto a0
pv:
	bDL = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jv + 3
	ks = bDL&63 | (nQ<<12&61440 | CW<<6)
	goto a0
pw:
	bDM = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+3)))
	bDN = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jv + 4
	azZ = 63
	ks = bDM&azZ | (nQ<<18&1835008 | CW<<12 | bDN&azZ<<6)
	goto a0
px:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jv + 5
	ks = nQ<<24&50331648 | CW<<18 | az2<<12 | az1<<6 | az0
	goto a0
po:
	az4 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if az4 == 0 {
		dn = ae
		do = ah
		goto e
	}
	bDT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jw) <= uint32(bDT) {
		goto Iv
	}
Iw:
	az5 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = az5
	if az4 == az5 {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Iv:
	bDU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bDU == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto Iw
pp:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw + 2
	bDV = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+1)))
	kt = nR<<6&1984 | bDV&63
	goto aZ
pq:
	bDX = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw + 3
	kt = bDX&63 | (nR<<12&61440 | CX<<6)
	goto aZ
pr:
	bDY = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+3)))
	bDZ = int32(*(*uint8)(unsafe.Add(a, uint32(jw)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw + 4
	az7 = 63
	kt = bDY&az7 | (nR<<18&1835008 | CX<<12 | bDZ&az7<<6)
	goto aZ
ps:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw + 5
	kt = nR<<24&50331648 | CX<<18 | aAa<<12 | az9<<6 | az8
	goto aZ
pi:
	aAc = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aAc == 0 {
		dn = ae
		do = ah
		goto e
	}
	bD5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jx) <= uint32(bD5) {
		goto Ix
	}
Iy:
	aAd = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aAd
	if aAc == aAd {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Ix:
	bD6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bD6 == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto Iy
pj:
	aAe = jx + 2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aAe
	bD7 = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+1)))
	pG = aAe
	qx = nS<<6&1984 | bD7&63
	goto aY
pk:
	bD9 = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+2)))
	aAf = jx + 3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aAf
	pG = aAf
	qx = bD9&63 | (nS<<12&61440 | CY<<6)
	goto aY
pl:
	bEa = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+3)))
	bEb = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+2)))
	aAg = jx + 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aAg
	aAh = 63
	pG = aAg
	qx = bEa&aAh | (nS<<18&1835008 | CY<<12 | bEb&aAh<<6)
	goto aY
pm:
	aAl = jx + 5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aAl
	pG = aAl
	qx = nS<<24&50331648 | CY<<18 | aAk<<12 | aAj<<6 | aAi
	goto aY
pn:
	bEh = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bEh) <= uint32(pG) {
		goto Iz
	}
	bEl = int32(*(*uint8)(unsafe.Add(a, uint32(pG))))
	if bEl != 10 {
		rN = av
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pG + 1
	rN = av
	goto an
Iz:
	aAo = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aAo == 0 {
		rN = av
		goto an
	}
	bEi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(pG) <= uint32(bEi) {
		goto IA
	}
IB:
	aAp = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aAp
	if aAo != aAp {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	bEk = *(*int32)(unsafe.Add(a, uint32(b)))
	rN = bEk
	goto an
IA:
	bEj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bEj == 0 {
		rN = av
		goto an
	}
	goto IB
pf:
	aAq = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aAq == 0 {
		dn = ae
		do = ah
		goto e
	}
	bEn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jy) <= uint32(bEn) {
		goto IC
	}
ID:
	aAr = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aAr
	if aAq == aAr {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
IC:
	bEo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bEo == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto ID
pg:
	if nT&32 == 0 {
		goto IE
	}
	bEq = int32(*(*uint8)(unsafe.Add(a, uint32(aAs))))
	CZ = bEq & 63
	if nT&16 == 0 {
		goto IF
	}
	if nT&8 == 0 {
		goto IG
	}
	bEu = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+4)))
	Pj = 63
	aAv = bEu & Pj
	bEv = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+3)))
	aAw = bEv & Pj
	bEw = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+2)))
	aAx = bEw & Pj
	if nT&4 == 0 {
		goto IH
	}
	bEx = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+5)))
	aAy = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jy + aAy
	tk = bEx&63 | (nT<<30&1073741824 | CZ<<24 | aAx<<18 | aAw<<12 | aAv<<(uint(aAy)%32))
c8:
	if 255 < uint32(tk) {
		dn = ae
		do = ah
		goto e
	}
	aAz = tk
	goto ph
IE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jy + 2
	bEp = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+1)))
	tk = nT<<6&1984 | bEp&63
	goto c8
IF:
	bEr = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jy + 3
	tk = bEr&63 | (nT<<12&61440 | CZ<<6)
	goto c8
IG:
	bEs = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+3)))
	bEt = int32(*(*uint8)(unsafe.Add(a, uint32(jy)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jy + 4
	aAu = 63
	tk = bEs&aAu | (nT<<18&1835008 | CZ<<12 | bEt&aAu<<6)
	goto c8
IH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jy + 5
	tk = nT<<24&50331648 | CZ<<18 | aAx<<12 | aAw<<6 | aAv
	goto c8
pb:
	aAA = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aAA == 0 {
		dn = ae
		do = ah
		goto e
	}
	bEB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jz) <= uint32(bEB) {
		goto II
	}
IJ:
	aAB = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aAB
	if aAA == aAB {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
II:
	bEC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bEC == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto IJ
pc:
	if nU&32 == 0 {
		goto IK
	}
	bEE = int32(*(*uint8)(unsafe.Add(a, uint32(aAC))))
	C0 = bEE & 63
	if nU&16 == 0 {
		goto IL
	}
	if nU&8 == 0 {
		goto IM
	}
	bEI = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+4)))
	Pk = 63
	aAF = bEI & Pk
	bEJ = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+3)))
	aAG = bEJ & Pk
	bEK = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+2)))
	aAH = bEK & Pk
	if nU&4 == 0 {
		goto IN
	}
	bEL = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+5)))
	aAI = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jz + aAI
	tl = bEL&63 | (nU<<30&1073741824 | C0<<24 | aAH<<18 | aAG<<12 | aAF<<(uint(aAI)%32))
c9:
	if 255 < uint32(tl) {
		goto pe
	}
	aAJ = tl
	goto pd
IK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jz + 2
	bED = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+1)))
	tl = nU<<6&1984 | bED&63
	goto c9
IL:
	bEF = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jz + 3
	tl = bEF&63 | (nU<<12&61440 | C0<<6)
	goto c9
IM:
	bEG = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+3)))
	bEH = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jz + 4
	aAE = 63
	tl = bEG&aAE | (nU<<18&1835008 | C0<<12 | bEH&aAE<<6)
	goto c9
IN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jz + 5
	tl = nU<<24&50331648 | C0<<18 | aAH<<12 | aAG<<6 | aAF
	goto c9
o8:
	aAK = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aAK == 0 {
		dn = ae
		do = ah
		goto e
	}
	bEP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jA) <= uint32(bEP) {
		goto IO
	}
IP:
	aAL = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aAL
	if aAK == aAL {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
IO:
	bEQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bEQ == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto IP
o9:
	if nV&32 == 0 {
		goto IQ
	}
	bES = int32(*(*uint8)(unsafe.Add(a, uint32(aAM))))
	C1 = bES & 63
	if nV&16 == 0 {
		goto IR
	}
	if nV&8 == 0 {
		goto IS
	}
	bEW = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+4)))
	Pl = 63
	aAP = bEW & Pl
	bEX = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+3)))
	aAQ = bEX & Pl
	bEY = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+2)))
	aAR = bEY & Pl
	if nV&4 == 0 {
		goto IT
	}
	bEZ = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+5)))
	aAS = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jA + aAS
	tm = bEZ&63 | (nV<<30&1073741824 | C1<<24 | aAR<<18 | aAQ<<12 | aAP<<(uint(aAS)%32))
da:
	if 255 < uint32(tm) {
		dn = ae
		do = ah
		goto e
	}
	aAT = tm
	goto pa
IQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jA + 2
	bER = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+1)))
	tm = nV<<6&1984 | bER&63
	goto da
IR:
	bET = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jA + 3
	tm = bET&63 | (nV<<12&61440 | C1<<6)
	goto da
IS:
	bEU = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+3)))
	bEV = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jA + 4
	aAO = 63
	tm = bEU&aAO | (nV<<18&1835008 | C1<<12 | bEV&aAO<<6)
	goto da
IT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jA + 5
	tm = nV<<24&50331648 | C1<<18 | aAR<<12 | aAQ<<6 | aAP
	goto da
o4:
	aAU = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aAU == 0 {
		dn = ae
		do = ah
		goto e
	}
	bE3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jB) <= uint32(bE3) {
		goto IU
	}
IV:
	aAV = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aAV
	if aAU == aAV {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
IU:
	bE4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bE4 == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto IV
o5:
	if nW&32 == 0 {
		goto IW
	}
	bE6 = int32(*(*uint8)(unsafe.Add(a, uint32(aAW))))
	C2 = bE6 & 63
	if nW&16 == 0 {
		goto IX
	}
	if nW&8 == 0 {
		goto IY
	}
	bFa = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+4)))
	Pm = 63
	aAZ = bFa & Pm
	bFb = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+3)))
	aA0 = bFb & Pm
	bFc = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+2)))
	aA1 = bFc & Pm
	if nW&4 == 0 {
		goto IZ
	}
	bFd = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+5)))
	aA2 = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jB + aA2
	tn = bFd&63 | (nW<<30&1073741824 | C2<<24 | aA1<<18 | aA0<<12 | aAZ<<(uint(aA2)%32))
db:
	if 255 < uint32(tn) {
		goto o7
	}
	aA3 = tn
	goto o6
IW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jB + 2
	bE5 = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+1)))
	tn = nW<<6&1984 | bE5&63
	goto db
IX:
	bE7 = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jB + 3
	tn = bE7&63 | (nW<<12&61440 | C2<<6)
	goto db
IY:
	bE8 = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+3)))
	bE9 = int32(*(*uint8)(unsafe.Add(a, uint32(jB)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jB + 4
	aAY = 63
	tn = bE8&aAY | (nW<<18&1835008 | C2<<12 | bE9&aAY<<6)
	goto db
IZ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jB + 5
	tn = nW<<24&50331648 | C2<<18 | aA1<<12 | aA0<<6 | aAZ
	goto db
o1:
	aA4 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aA4 == 0 {
		dn = ae
		do = ah
		goto e
	}
	bFh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jC) <= uint32(bFh) {
		goto I0
	}
I1:
	aA5 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aA5
	if aA4 == aA5 {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
I0:
	bFi = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bFi == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto I1
o2:
	if nX&32 == 0 {
		goto I2
	}
	bFk = int32(*(*uint8)(unsafe.Add(a, uint32(aA6))))
	C3 = bFk & 63
	if nX&16 == 0 {
		goto I3
	}
	if nX&8 == 0 {
		goto I4
	}
	bFo = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+4)))
	Pn = 63
	aA9 = bFo & Pn
	bFp = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+3)))
	aBa = bFp & Pn
	bFq = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+2)))
	aBb = bFq & Pn
	if nX&4 == 0 {
		goto I5
	}
	bFr = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+5)))
	aBc = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jC + aBc
	to = bFr&63 | (nX<<30&1073741824 | C3<<24 | aBb<<18 | aBa<<12 | aA9<<(uint(aBc)%32))
dc:
	if 255 < uint32(to) {
		dn = ae
		do = ah
		goto e
	}
	aBd = to
	goto o3
I2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jC + 2
	bFj = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+1)))
	to = nX<<6&1984 | bFj&63
	goto dc
I3:
	bFl = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jC + 3
	to = bFl&63 | (nX<<12&61440 | C3<<6)
	goto dc
I4:
	bFm = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+3)))
	bFn = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jC + 4
	aA8 = 63
	to = bFm&aA8 | (nX<<18&1835008 | C3<<12 | bFn&aA8<<6)
	goto dc
I5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jC + 5
	to = nX<<24&50331648 | C3<<18 | aBb<<12 | aBa<<6 | aA9
	goto dc
oX:
	aBe = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aBe == 0 {
		dn = ae
		do = ah
		goto e
	}
	bFv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jD) <= uint32(bFv) {
		goto I6
	}
I7:
	aBf = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aBf
	if aBe == aBf {
		cf = h
		cg = ae
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
I6:
	bFw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bFw == 0 {
		dn = ae
		do = ah
		goto e
	}
	goto I7
oY:
	if nY&32 == 0 {
		goto I8
	}
	bFy = int32(*(*uint8)(unsafe.Add(a, uint32(aBg))))
	C4 = bFy & 63
	if nY&16 == 0 {
		goto I9
	}
	if nY&8 == 0 {
		goto Ja
	}
	bFC = int32(*(*uint8)(unsafe.Add(a, uint32(jD)+4)))
	Po = 63
	aBj = bFC & Po
	bFD = int32(*(*uint8)(unsafe.Add(a, uint32(jD)+3)))
	aBk = bFD & Po
	bFE = int32(*(*uint8)(unsafe.Add(a, uint32(jD)+2)))
	aBl = bFE & Po
	if nY&4 == 0 {
		goto Jb
	}
	bFF = int32(*(*uint8)(unsafe.Add(a, uint32(jD)+5)))
	aBm = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jD + aBm
	tp = bFF&63 | (nY<<30&1073741824 | C4<<24 | aBl<<18 | aBk<<12 | aBj<<(uint(aBm)%32))
dd:
	if 255 < uint32(tp) {
		goto o0
	}
	aBn = tp
	goto oZ
I8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jD + 2
	bFx = int32(*(*uint8)(unsafe.Add(a, uint32(jD)+1)))
	tp = nY<<6&1984 | bFx&63
	goto dd
I9:
	bFz = int32(*(*uint8)(unsafe.Add(a, uint32(jD)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jD + 3
	tp = bFz&63 | (nY<<12&61440 | C4<<6)
	goto dd
Ja:
	bFA = int32(*(*uint8)(unsafe.Add(a, uint32(jD)+3)))
	bFB = int32(*(*uint8)(unsafe.Add(a, uint32(jD)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jD + 4
	aBi = 63
	tp = bFA&aBi | (nY<<18&1835008 | C4<<12 | bFB&aBi<<6)
	goto dd
Jb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jD + 5
	tp = nY<<24&50331648 | C4<<18 | aBl<<12 | aBk<<6 | aBj
	goto dd
oM:
	if int32(1)<<(uint(aBo)%32)&1855 != 0 {
		goto Jc
	}
	bFP = int32(*(*uint8)(unsafe.Add(a, uint32(o2)+2)))
	bFQ = int32(*(*uint8)(unsafe.Add(a, uint32(o2)+1)))
	aBp = 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bFP | bFQ<<(uint(aBp)%32)
	bFR = int32(*(*uint8)(unsafe.Add(a, uint32(o2)+4)))
	bFS = int32(*(*uint8)(unsafe.Add(a, uint32(o2)+3)))
	aBq = bFR | bFS<<(uint(aBp)%32)
	if aBq != 0 {
		goto Jd
	}
	aBr = -1
Je:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aBr
	bFT = int32(*(*uint8)(unsafe.Add(a, uint32(o2))))
	*(*int32)(unsafe.Add(a, uint32(b))) = o2 + 5
	bFU = *(*int32)(unsafe.Add(a, uint32(bFT<<2)+uint32(_consts[30])))
	k0 = bFU
	goto fC
Jc:
	*(*int32)(unsafe.Add(a, uint32(b))) = o2 + 1
	bFL = int32(*(*uint8)(unsafe.Add(a, uint32(o2))))
	Pp = bFL << 2
	bFM = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bFM
	bFN = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bFN
	bFO = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[30])))
	k0 = bFO
	goto fC
Jd:
	aBr = aBq
	goto Je
oO:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bFV = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bFV) <= uint32(jE) {
		goto Jf
	}
	aBw = jE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aBw
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	if base.B2i32(ad == 0)|base.B2i32(uint32(nZ) < 192) != 0 {
		eL = nZ
		goto bT
	}
	if nZ&32 == 0 {
		goto Jg
	}
	bFZ = int32(*(*uint8)(unsafe.Add(a, uint32(aBw))))
	C6 = bFZ & 63
	if nZ&16 == 0 {
		goto Jh
	}
	if nZ&8 == 0 {
		goto Ji
	}
	bF3 = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+4)))
	Pr = 63
	aBy = bF3 & Pr
	bF4 = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+3)))
	aBz = bF4 & Pr
	bF5 = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+2)))
	aBA = bF5 & Pr
	if nZ&4 == 0 {
		goto Jj
	}
	bF6 = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+5)))
	aBB = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jE + aBB
	eL = bF6&63 | (nZ<<30&1073741824 | C6<<24 | aBA<<18 | aBz<<12 | aBy<<(uint(aBB)%32))
bT:
	C7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(C7))))
	C9 = C8 & 1
	if 255 < uint32(eL) {
		goto ea
	}
	aBC = C8 & 2
	if C8&4 == 0 {
		goto Jk
	}
	if aBC == 0 {
		goto ea
	}
	bF8 = int32(*(*uint8)(unsafe.Add(a, uint32(C7+int32(uint32(eL)>>3))+1)))
	if int32(uint32(bF8)>>(uint(eL&7)%32))&1 == 0 {
		goto ea
	}
	PA = base.B2i32(C9 == 0)
gk:
	if PA != 0 {
		aBs = aBt
		goto oN
	}
	PP = k0
	goto fA
Jf:
	C5 = 0
	aBu = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aBu == C5 {
		Do = C5
		ya = k0
		goto cP
	}
	bFW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jE) <= uint32(bFW) {
		goto Jl
	}
Jm:
	aBv = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aBv
	if aBu == aBv {
		cf = h
		cg = k0
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = C5
		co = k0
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Jl:
	bFX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bFX == 0 {
		Do = C5
		ya = k0
		goto cP
	}
	goto Jm
Jg:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jE + 2
	bFY = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+1)))
	eL = nZ<<6&1984 | bFY&63
	goto bT
Jh:
	bF0 = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jE + 3
	eL = bF0&63 | (nZ<<12&61440 | C6<<6)
	goto bT
Ji:
	bF1 = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+3)))
	bF2 = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jE + 4
	aBx = 63
	eL = bF1&aBx | (nZ<<18&1835008 | C6<<12 | bF2&aBx<<6)
	goto bT
Jj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jE + 5
	eL = nZ<<24&50331648 | C6<<18 | aBA<<12 | aBz<<6 | aBy
	goto bT
de:
	PA = De
	goto gk
ea:
	aBD = base.B2i32(uint32(eL-8298) < 4294967292)
	aBE = 10
	aBF = 6
	aBG = base.I32_div_s(eL, int32(128))
	aBH = 1
	if C8&2 != 0 {
		goto Jn
	}
	aBI = aBH
Jo:
	aBJ = eL - 9
	aBK = eL - 8232
	aBL = base.B2i32(eL == 6158)
	eE = C7 + aBI
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aBM = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	switch aBM {
	case 0:
		De = C9
		goto de
	case 1:
		goto Jp
	case 2:
		goto Jq
	default:
	}
	jF = base.B2i32(aBM == 3)
	bGz = int32(*(*uint16)(unsafe.Add(a, uint32(aBG<<(uint(aBH)%32))+uint32(_consts[1]))))
	bGA = int32(*(*uint16)(unsafe.Add(a, uint32((eL-aBG<<7)<<1+11004208+bGz<<8))))
	ku = bGA * 12
	Pv = 0
	bGB = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+1)))
	switch bGB {
	case 0:
		goto E
	case 1:
		goto Jr
	case 2:
		goto Js
	case 3:
		goto Jt
	case 4:
		goto Ju
	case 5:
		goto Jv
	case 6:
		goto Jw
	case 7, 8:
		goto Jx
	case 9:
		goto Jy
	default:
		De = Pv
		goto de
	case 11:
		goto Jz
	case 12:
		goto JA
	case 13:
		goto JB
	case 14:
		goto JC
	case 15:
		goto JD
	case 16:
		goto JE
	case 17:
		goto JF
	}
Jk:
	if aBC == 0 {
		De = C9
		goto de
	}
	bF7 = int32(*(*uint8)(unsafe.Add(a, uint32(C7+int32(uint32(eL)>>3))+1)))
	PA = int32(uint32(bF7)>>(uint(eL&7)%32)) & 1
	goto gk
Jn:
	aBI = 33
	goto Jo
z:
	eE = eE + 3
	goto eb
t:
	De = base.B2i32(C9 == 0)
	goto de
E:
	if jF == 0 {
		goto z
	}
	goto t
gl:
	if int32(1)<<(uint(aBK)%32)&131 != 0 {
		goto JG
	}
	aCc = 0
JH:
	if base.B2i32(eL == 133)|base.B2i32(eL == 160)|aCc|(aBL|base.B2i32(eL == 5760)|(base.B2i32(eL == 12288)|base.B2i32(base.B2i32(eL != 8287) == 0))) != 0 {
		goto E
	}
	bGU = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[19]))))
	bGV = *(*int32)(unsafe.Add(a, uint32(bGU<<2)+uint32(_consts[20])))
	if jF^base.B2i32(bGV != 6) == 0 {
		goto z
	}
	goto t
JI:
	if int32(1)<<(uint(aBJ)%32)&8388639 != 0 {
		goto E
	}
	goto gl
aE:
	if base.B2i32(uint32(eL) < uint32(ts))|base.B2i32(uint32(tu) < uint32(eL)) != 0 {
		eE = tt
		goto eb
	}
	goto t
JJ:
	bGT = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+5)))
	aCb = 6
	tt = iO + aCb
	tu = bGT&63 | (n2<<30&1073741824 | Dc<<24 | aB3<<18 | aB2<<12 | aB1<<(uint(aCb)%32))
	goto aE
Jq:
	aBT = eE + 2
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+1)))
	if uint32(n1) < 192 {
		ts = n1
		iO = aBT
		goto bU
	}
	if n1&32 == 0 {
		goto JK
	}
	bGj = int32(*(*uint8)(unsafe.Add(a, uint32(aBT))))
	Db = bGj & 63
	if n1&16 == 0 {
		goto JL
	}
	if n1&8 == 0 {
		goto JM
	}
	bGn = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+5)))
	Pt = 63
	aBV = bGn & Pt
	bGo = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+4)))
	aBW = bGo & Pt
	bGp = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+3)))
	aBX = bGp & Pt
	if n1&4 == 0 {
		goto JN
	}
	bGq = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+6)))
	ts = bGq&63 | (n1<<30&1073741824 | Db<<24 | aBX<<18 | aBW<<12 | aBV<<6)
	iO = eE + 7
bU:
	aBZ = iO + 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	if uint32(n2) < 192 {
		tt = aBZ
		tu = n2
		goto aE
	}
	if n2&32 == 0 {
		goto JO
	}
	bGs = int32(*(*uint8)(unsafe.Add(a, uint32(aBZ))))
	Dc = bGs & 63
	if n2&16 == 0 {
		goto JP
	}
	if n2&8 == 0 {
		goto JQ
	}
	bGw = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+4)))
	Pu = 63
	aB1 = bGw & Pu
	bGx = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+3)))
	aB2 = bGx & Pu
	bGy = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+2)))
	aB3 = bGy & Pu
	if n2&4 != 0 {
		goto JJ
	}
	tt = iO + 5
	tu = n2<<24&50331648 | Dc<<18 | aB3<<12 | aB2<<6 | aB1
	goto aE
Jp:
	aBN = eE + 2
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+1)))
	if uint32(n0) < 192 {
		tq = n0
		tr = aBN
		goto bV
	}
	if n0&32 == 0 {
		goto JR
	}
	bGa = int32(*(*uint8)(unsafe.Add(a, uint32(aBN))))
	Da = bGa & 63
	if n0&16 == 0 {
		goto JS
	}
	if n0&8 == 0 {
		goto JT
	}
	bGe = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+5)))
	Ps = 63
	aBP = bGe & Ps
	bGf = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+4)))
	aBQ = bGf & Ps
	bGg = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+3)))
	aBR = bGg & Ps
	if n0&4 == 0 {
		goto JU
	}
	bGh = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+6)))
	tq = bGh&63 | (n0<<30&1073741824 | Da<<24 | aBR<<18 | aBQ<<12 | aBP<<6)
	tr = eE + 7
bV:
	if eL != tq {
		eE = tr
		goto eb
	}
	goto t
JR:
	bF9 = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+2)))
	tq = n0<<6&1984 | bF9&63
	tr = eE + 3
	goto bV
JS:
	bGb = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+3)))
	tq = bGb&63 | (n0<<12&61440 | Da<<6)
	tr = eE + 4
	goto bV
JT:
	bGc = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+4)))
	aBO = 63
	bGd = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+3)))
	tq = bGc&aBO | (n0<<18&1835008 | Da<<12 | bGd&aBO<<6)
	tr = eE + 5
	goto bV
JU:
	aBS = 6
	tq = n0<<24&50331648 | Da<<18 | aBR<<12 | aBQ<<(uint(aBS)%32) | aBP
	tr = eE + aBS
	goto bV
JK:
	bGi = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+2)))
	ts = n1<<6&1984 | bGi&63
	iO = eE + 3
	goto bU
JL:
	bGk = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+3)))
	ts = bGk&63 | (n1<<12&61440 | Db<<6)
	iO = eE + 4
	goto bU
JM:
	bGl = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+4)))
	aBU = 63
	bGm = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+3)))
	ts = bGl&aBU | (n1<<18&1835008 | Db<<12 | bGm&aBU<<6)
	iO = eE + 5
	goto bU
JN:
	aBY = 6
	ts = n1<<24&50331648 | Db<<18 | aBX<<12 | aBW<<(uint(aBY)%32) | aBV
	iO = eE + aBY
	goto bU
JO:
	bGr = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+1)))
	tt = iO + 2
	tu = n2<<6&1984 | bGr&63
	goto aE
JP:
	bGt = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+2)))
	tt = iO + 3
	tu = bGt&63 | (n2<<12&61440 | Dc<<6)
	goto aE
JQ:
	bGu = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+3)))
	aB0 = 63
	bGv = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+2)))
	tt = iO + 4
	tu = bGu&aB0 | (n2<<18&1835008 | Dc<<12 | bGv&aB0<<6)
	goto aE
JV:
	if jF^base.B2i32(aB4 != 8) != 0 {
		goto t
	}
	goto z
JF:
	if base.B2i32(uint32(eL-48) < uint32(aBE))|base.B2i32(uint32(eL&-33-65) < uint32(aBF))|base.B2i32(uint32(eL-65296) < uint32(aBE))|base.B2i32(uint32(eL-65313) < uint32(aBF)) != 0 {
		goto E
	}
	if jF^base.B2i32(uint32(eL-65351) < 4294967290) == 0 {
		goto z
	}
	goto t
JE:
	bGS = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[19]))))
	aCa = *(*int32)(unsafe.Add(a, uint32(bGS<<2)+uint32(_consts[20])))
	if base.B2i32(aCa != 4)&(base.B2i32(127 < uint32(eL))|base.B2i32(aCa != 5))^jF == 0 {
		goto z
	}
	goto t
JD:
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[19]))))
	if 253 < uint32((Py-29)&255) {
		Pz = 0
		goto gm
	}
	bGR = *(*int32)(unsafe.Add(a, uint32(Py<<2)+uint32(_consts[20])))
	if bGR != 0 {
		Pz = 1
		goto gm
	}
	Pz = base.B2i32(Py == 1) & (aBD & base.B2i32(eL != 1564))
gm:
	if Pz != jF {
		goto z
	}
	goto t
JC:
	aB8 = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[19]))))
	aB9 = *(*int32)(unsafe.Add(a, uint32(aB8<<2)+uint32(_consts[20])))
	if aB9 == 6 {
		Dd = Pv
		goto ec
	}
	if aB9 == 0 {
		goto JW
	}
	Dd = 1
ec:
	if Dd != jF {
		goto z
	}
	goto t
JB:
	bGP = int32(*(*uint16)(unsafe.Add(a, uint32(ku)+uint32(_consts[31]))))
	aB7 = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+2)))
	bGQ = *(*int32)(unsafe.Add(a, uint32(bGP&4095<<2+10968288+int32(uint32(aB7)>>3)&28)))
	if (jF^int32(uint32(bGQ)>>(uint(aB7)%32)))&1 != 0 {
		goto z
	}
	goto t
JA:
	bGN = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+2)))
	bGO = int32(*(*uint16)(unsafe.Add(a, uint32(ku)+uint32(_consts[22]))))
	if jF^base.B2i32(bGN != int32(uint32(bGO)>>11)) == 0 {
		goto z
	}
	goto t
Jz:
	if base.B2i32(159 < uint32(eL)) == 0 {
		goto JX
	}
	if jF^base.B2i32(eL&-2048 == 55296) == 0 {
		goto z
	}
	goto t
Jy:
	Px = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[19]))))
	aB6 = *(*int32)(unsafe.Add(a, uint32(Px<<2)+uint32(_consts[20])))
	if base.B2i32(aB6 == 1)|base.B2i32(Px == 12)|base.B2i32(aB6 == 3) != 0 {
		goto E
	}
	if jF^base.B2i32(Px != 16) == 0 {
		goto z
	}
	goto t
Jx:
	if uint32(eL+-8192) < 11 {
		goto E
	}
	if base.B2i32(23 < uint32(aBJ)) == 0 {
		goto JI
	}
	goto gl
Jw:
	bGM = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[19]))))
	aB5 = *(*int32)(unsafe.Add(a, uint32(bGM<<2)+uint32(_consts[20])))
	if aB5 == 1 {
		goto E
	}
	if jF^base.B2i32(aB5 != 3) == 0 {
		goto z
	}
	goto t
Jv:
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+2)))
	bGJ = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[21]))))
	if Pw == bGJ {
		goto E
	}
	bGK = int32(*(*uint16)(unsafe.Add(a, uint32(ku)+uint32(_consts[22]))))
	bGL = *(*int32)(unsafe.Add(a, uint32(bGK&1023<<2+10967520+int32(uint32(Pw)>>3)&28)))
	if (jF^int32(uint32(bGL)>>(uint(Pw)%32)))&1 != 0 {
		goto z
	}
	goto t
Ju:
	bGH = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+2)))
	bGI = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[21]))))
	if jF^base.B2i32(bGH != bGI) == 0 {
		goto z
	}
	goto t
Jt:
	bGF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+2)))
	bGG = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[19]))))
	if jF^base.B2i32(bGF != bGG) == 0 {
		goto z
	}
	goto t
Js:
	bGC = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[19]))))
	bGD = *(*int32)(unsafe.Add(a, uint32(bGC<<2)+uint32(_consts[20])))
	bGE = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+2)))
	if jF^base.B2i32(bGD != bGE) == 0 {
		goto z
	}
	goto t
Jr:
	aB4 = int32(*(*uint8)(unsafe.Add(a, uint32(ku)+uint32(_consts[19]))))
	switch aB4 - 5 {
	case 0, 4:
		goto E
	default:
		goto JV
	}
JX:
	if base.B2i32(eL == 36)|base.B2i32(eL == 64) != 0 {
		goto E
	}
	if jF^base.B2i32(eL != 96) == 0 {
		goto z
	}
	goto t
JW:
	if aBL|(base.B2i32(eL == 1564)|base.B2i32(aB8 != 1)) != 0 {
		Dd = Pv
		goto ec
	}
	Dd = aBD
	goto ec
JG:
	aCc = base.B2i32(uint32(aBK) <= 7)
	goto JH
oP:
	a7N = h
	a7O = i
	a7P = j
	a7Q = k
	a7R = f
	a7S = l
	Xu = b
	a7T = 0
	a7U = g
	a7V = W
	a7W = X
	a7X = Y
	a7Y = Z
	a7Z = aa
	a70 = n
	a71 = ad
	a72 = o
	a73 = p
	a74 = ag
	a75 = q
	a76 = ar
	a77 = af
	a78 = e
	a79 = r
	a8a = s
	a8b = au
	a8c = t
	a8d = u
	a8e = v
	a8f = w
	a8g = ai
	a8h = x
	a8i = y
	a8j = z
	a8k = A
	a8l = B
	a8m = C
	a8n = D
	a8o = E
	a8p = F
	a8q = aj
	a8r = G
	a8s = H
	a8t = as
	a8u = at
	a8v = I
	a8w = J
	a8x = K
	a8y = L
	a8z = N
	a8A = ak
	a8B = al
	a8C = aq
	a8D = am
	a8E = O
	a8F = P
	a8G = Q
	a8H = R
	a8I = S
	a8J = T
	a8K = U
	a8L = V
	a8M = an
	a8N = ao
	a8O = ap
	goto e2
JY:
	aCZ = 2
	if k0 == aCZ {
		ae = aCZ
		ah = k0
		goto d
	}
	a6L = h
	a6M = i
	a6N = j
	a6O = k
	a6P = f
	a6Q = l
	Xt = b
	a6R = k0
	a6S = g
	a6T = W
	a6U = X
	a6V = Y
	a6W = Z
	a6X = aa
	a6Y = n
	a6Z = ad
	a60 = o
	a61 = p
	a62 = ag
	a63 = q
	a64 = ar
	a65 = af
	a66 = e
	a67 = r
	a68 = s
	a69 = au
	a7a = t
	a7b = u
	a7c = v
	a7d = w
	a7e = ai
	a7f = x
	a7g = y
	a7h = z
	a7i = A
	a7j = B
	a7k = C
	a7l = D
	a7m = E
	a7n = F
	a7o = aj
	a7p = G
	a7q = H
	a7r = as
	a7s = at
	a7t = I
	a7u = J
	a7v = K
	a7w = L
	a7x = N
	a7y = ak
	a7z = al
	a7A = aq
	a7B = am
	a7C = O
	a7D = P
	a7E = Q
	a7F = R
	a7G = S
	a7H = T
	a7I = U
	a7J = V
	a7K = an
	a7L = ao
	a7M = ap
	goto e3
aW:
	goto JY
oR:
	aCg = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aCg == 0 {
		goto aW
	}
	bGX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(lt) <= uint32(bGX) {
		goto JZ
	}
J0:
	aCh = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aCh
	if aCg != aCh {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto aW
JZ:
	bGY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bGY == 0 {
		goto aW
	}
	goto J0
oS:
	eM = n3<<6&1984 | x7
	tv = 2
	goto aX
oT:
	bG0 = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+2)))
	eM = bG0&63 | (n3<<12&61440 | x7<<6)
	tv = 3
	goto aX
oU:
	bG1 = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+3)))
	aCi = 63
	bG2 = int32(*(*uint8)(unsafe.Add(a, uint32(lt)+2)))
	eM = bG1&aCi | (n3<<18&1835008 | x7<<12 | bG2&aCi<<6)
	tv = 4
	goto aX
oV:
	eM = n3<<24&50331648 | x7<<18 | aCl<<12 | aCk<<6 | aCj
	tv = 5
	goto aX
df:
	PL = Dm
	goto fD
dH:
	aCo = base.B2i32(uint32(eM-8298) < 4294967292)
	aCp = 10
	aCq = 6
	aCr = base.I32_div_s(eM, int32(128))
	aCs = 1
	if Dg&2 != 0 {
		goto J1
	}
	aCt = aCs
J2:
	aCu = eM - 9
	aCv = eM - 8232
	aCw = base.B2i32(eM == 6158)
	eF = Df + aCt
ed:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aCx = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	switch aCx {
	case 0:
		Dm = Dh
		goto df
	case 1:
		goto J3
	case 2:
		goto J4
	default:
	}
	jG = base.B2i32(aCx == 3)
	bHz = int32(*(*uint16)(unsafe.Add(a, uint32(aCr<<(uint(aCs)%32))+uint32(_consts[1]))))
	bHA = int32(*(*uint16)(unsafe.Add(a, uint32((eM-aCr<<7)<<1+11004208+bHz<<8))))
	kv = bHA * 12
	PG = 0
	bHB = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+1)))
	switch bHB {
	case 0:
		goto F
	case 1:
		goto J5
	case 2:
		goto J6
	case 3:
		goto J7
	case 4:
		goto J8
	case 5:
		goto J9
	case 6:
		goto Ka
	case 7, 8:
		goto Kb
	case 9:
		goto Kc
	default:
		Dm = PG
		goto df
	case 11:
		goto Kd
	case 12:
		goto Ke
	case 13:
		goto Kf
	case 14:
		goto Kg
	case 15:
		goto Kh
	case 16:
		goto Ki
	case 17:
		goto Kj
	}
oW:
	if aCn == 0 {
		Dm = Dh
		goto df
	}
	bG7 = int32(*(*uint8)(unsafe.Add(a, uint32(Df+int32(uint32(eM)>>3))+1)))
	PL = int32(uint32(bG7)>>(uint(eM&7)%32)) & 1
	goto fD
J1:
	aCt = 33
	goto J2
A:
	eF = eF + 3
	goto ed
u:
	Dm = base.B2i32(Dh == 0)
	goto df
F:
	if jG == 0 {
		goto A
	}
	goto u
gn:
	if int32(1)<<(uint(aCv)%32)&131 != 0 {
		goto Kk
	}
	aCX = 0
Kl:
	if base.B2i32(eM == 133)|base.B2i32(eM == 160)|aCX|(aCw|base.B2i32(eM == 5760)|(base.B2i32(eM == 12288)|base.B2i32(base.B2i32(eM != 8287) == 0))) != 0 {
		goto F
	}
	bHU = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[19]))))
	bHV = *(*int32)(unsafe.Add(a, uint32(bHU<<2)+uint32(_consts[20])))
	if jG^base.B2i32(bHV != 6) == 0 {
		goto A
	}
	goto u
Km:
	if int32(1)<<(uint(aCu)%32)&8388639 != 0 {
		goto F
	}
	goto gn
aF:
	if base.B2i32(uint32(eM) < uint32(ty))|base.B2i32(uint32(tA) < uint32(eM)) != 0 {
		eF = tz
		goto ed
	}
	goto u
Kn:
	bHT = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+5)))
	aCW = 6
	tz = iP + aCW
	tA = bHT&63 | (n6<<30&1073741824 | Dk<<24 | aCO<<18 | aCN<<12 | aCM<<(uint(aCW)%32))
	goto aF
J4:
	aCE = eF + 2
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+1)))
	if uint32(n5) < 192 {
		ty = n5
		iP = aCE
		goto bW
	}
	if n5&32 == 0 {
		goto Ko
	}
	bHj = int32(*(*uint8)(unsafe.Add(a, uint32(aCE))))
	Dj = bHj & 63
	if n5&16 == 0 {
		goto Kp
	}
	if n5&8 == 0 {
		goto Kq
	}
	bHn = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+5)))
	PE = 63
	aCG = bHn & PE
	bHo = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+4)))
	aCH = bHo & PE
	bHp = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+3)))
	aCI = bHp & PE
	if n5&4 == 0 {
		goto Kr
	}
	bHq = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+6)))
	ty = bHq&63 | (n5<<30&1073741824 | Dj<<24 | aCI<<18 | aCH<<12 | aCG<<6)
	iP = eF + 7
bW:
	aCK = iP + 1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	if uint32(n6) < 192 {
		tz = aCK
		tA = n6
		goto aF
	}
	if n6&32 == 0 {
		goto Ks
	}
	bHs = int32(*(*uint8)(unsafe.Add(a, uint32(aCK))))
	Dk = bHs & 63
	if n6&16 == 0 {
		goto Kt
	}
	if n6&8 == 0 {
		goto Ku
	}
	bHw = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+4)))
	PF = 63
	aCM = bHw & PF
	bHx = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+3)))
	aCN = bHx & PF
	bHy = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+2)))
	aCO = bHy & PF
	if n6&4 != 0 {
		goto Kn
	}
	tz = iP + 5
	tA = n6<<24&50331648 | Dk<<18 | aCO<<12 | aCN<<6 | aCM
	goto aF
J3:
	aCy = eF + 2
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+1)))
	if uint32(n4) < 192 {
		tw = n4
		tx = aCy
		goto bX
	}
	if n4&32 == 0 {
		goto Kv
	}
	bHa = int32(*(*uint8)(unsafe.Add(a, uint32(aCy))))
	Di = bHa & 63
	if n4&16 == 0 {
		goto Kw
	}
	if n4&8 == 0 {
		goto Kx
	}
	bHe = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+5)))
	PD = 63
	aCA = bHe & PD
	bHf = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+4)))
	aCB = bHf & PD
	bHg = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+3)))
	aCC = bHg & PD
	if n4&4 == 0 {
		goto Ky
	}
	bHh = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+6)))
	tw = bHh&63 | (n4<<30&1073741824 | Di<<24 | aCC<<18 | aCB<<12 | aCA<<6)
	tx = eF + 7
bX:
	if eM != tw {
		eF = tx
		goto ed
	}
	goto u
Kv:
	bG9 = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+2)))
	tw = n4<<6&1984 | bG9&63
	tx = eF + 3
	goto bX
Kw:
	bHb = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+3)))
	tw = bHb&63 | (n4<<12&61440 | Di<<6)
	tx = eF + 4
	goto bX
Kx:
	bHc = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+4)))
	aCz = 63
	bHd = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+3)))
	tw = bHc&aCz | (n4<<18&1835008 | Di<<12 | bHd&aCz<<6)
	tx = eF + 5
	goto bX
Ky:
	aCD = 6
	tw = n4<<24&50331648 | Di<<18 | aCC<<12 | aCB<<(uint(aCD)%32) | aCA
	tx = eF + aCD
	goto bX
Ko:
	bHi = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+2)))
	ty = n5<<6&1984 | bHi&63
	iP = eF + 3
	goto bW
Kp:
	bHk = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+3)))
	ty = bHk&63 | (n5<<12&61440 | Dj<<6)
	iP = eF + 4
	goto bW
Kq:
	bHl = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+4)))
	aCF = 63
	bHm = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+3)))
	ty = bHl&aCF | (n5<<18&1835008 | Dj<<12 | bHm&aCF<<6)
	iP = eF + 5
	goto bW
Kr:
	aCJ = 6
	ty = n5<<24&50331648 | Dj<<18 | aCI<<12 | aCH<<(uint(aCJ)%32) | aCG
	iP = eF + aCJ
	goto bW
Ks:
	bHr = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+1)))
	tz = iP + 2
	tA = n6<<6&1984 | bHr&63
	goto aF
Kt:
	bHt = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+2)))
	tz = iP + 3
	tA = bHt&63 | (n6<<12&61440 | Dk<<6)
	goto aF
Ku:
	bHu = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+3)))
	aCL = 63
	bHv = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+2)))
	tz = iP + 4
	tA = bHu&aCL | (n6<<18&1835008 | Dk<<12 | bHv&aCL<<6)
	goto aF
Kz:
	if jG^base.B2i32(aCP != 8) != 0 {
		goto u
	}
	goto A
Kj:
	if base.B2i32(uint32(eM-48) < uint32(aCp))|base.B2i32(uint32(eM&-33-65) < uint32(aCq))|base.B2i32(uint32(eM-65296) < uint32(aCp))|base.B2i32(uint32(eM-65313) < uint32(aCq)) != 0 {
		goto F
	}
	if jG^base.B2i32(uint32(eM-65351) < 4294967290) == 0 {
		goto A
	}
	goto u
Ki:
	bHS = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[19]))))
	aCV = *(*int32)(unsafe.Add(a, uint32(bHS<<2)+uint32(_consts[20])))
	if base.B2i32(aCV != 4)&(base.B2i32(127 < uint32(eM))|base.B2i32(aCV != 5))^jG == 0 {
		goto A
	}
	goto u
Kh:
	PJ = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[19]))))
	if 253 < uint32((PJ-29)&255) {
		PK = 0
		goto gp
	}
	bHR = *(*int32)(unsafe.Add(a, uint32(PJ<<2)+uint32(_consts[20])))
	if bHR != 0 {
		PK = 1
		goto gp
	}
	PK = base.B2i32(PJ == 1) & (aCo & base.B2i32(eM != 1564))
gp:
	if PK != jG {
		goto A
	}
	goto u
Kg:
	aCT = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[19]))))
	aCU = *(*int32)(unsafe.Add(a, uint32(aCT<<2)+uint32(_consts[20])))
	if aCU == 6 {
		Dl = PG
		goto ee
	}
	if aCU == 0 {
		goto KA
	}
	Dl = 1
ee:
	if Dl != jG {
		goto A
	}
	goto u
Kf:
	bHP = int32(*(*uint16)(unsafe.Add(a, uint32(kv)+uint32(_consts[31]))))
	aCS = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+2)))
	bHQ = *(*int32)(unsafe.Add(a, uint32(bHP&4095<<2+10968288+int32(uint32(aCS)>>3)&28)))
	if (jG^int32(uint32(bHQ)>>(uint(aCS)%32)))&1 != 0 {
		goto A
	}
	goto u
Ke:
	bHN = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+2)))
	bHO = int32(*(*uint16)(unsafe.Add(a, uint32(kv)+uint32(_consts[22]))))
	if jG^base.B2i32(bHN != int32(uint32(bHO)>>11)) == 0 {
		goto A
	}
	goto u
Kd:
	if base.B2i32(159 < uint32(eM)) == 0 {
		goto KB
	}
	if jG^base.B2i32(eM&-2048 == 55296) == 0 {
		goto A
	}
	goto u
Kc:
	PI = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[19]))))
	aCR = *(*int32)(unsafe.Add(a, uint32(PI<<2)+uint32(_consts[20])))
	if base.B2i32(aCR == 1)|base.B2i32(PI == 12)|base.B2i32(aCR == 3) != 0 {
		goto F
	}
	if jG^base.B2i32(PI != 16) == 0 {
		goto A
	}
	goto u
Kb:
	if uint32(eM+-8192) < 11 {
		goto F
	}
	if base.B2i32(23 < uint32(aCu)) == 0 {
		goto Km
	}
	goto gn
Ka:
	bHM = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[19]))))
	aCQ = *(*int32)(unsafe.Add(a, uint32(bHM<<2)+uint32(_consts[20])))
	if aCQ == 1 {
		goto F
	}
	if jG^base.B2i32(aCQ != 3) == 0 {
		goto A
	}
	goto u
J9:
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+2)))
	bHJ = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[21]))))
	if PH == bHJ {
		goto F
	}
	bHK = int32(*(*uint16)(unsafe.Add(a, uint32(kv)+uint32(_consts[22]))))
	bHL = *(*int32)(unsafe.Add(a, uint32(bHK&1023<<2+10967520+int32(uint32(PH)>>3)&28)))
	if (jG^int32(uint32(bHL)>>(uint(PH)%32)))&1 != 0 {
		goto A
	}
	goto u
J8:
	bHH = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+2)))
	bHI = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[21]))))
	if jG^base.B2i32(bHH != bHI) == 0 {
		goto A
	}
	goto u
J7:
	bHF = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+2)))
	bHG = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[19]))))
	if jG^base.B2i32(bHF != bHG) == 0 {
		goto A
	}
	goto u
J6:
	bHC = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[19]))))
	bHD = *(*int32)(unsafe.Add(a, uint32(bHC<<2)+uint32(_consts[20])))
	bHE = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+2)))
	if jG^base.B2i32(bHD != bHE) == 0 {
		goto A
	}
	goto u
J5:
	aCP = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[19]))))
	switch aCP - 5 {
	case 0, 4:
		goto F
	default:
		goto Kz
	}
KB:
	if base.B2i32(eM == 36)|base.B2i32(eM == 64) != 0 {
		goto F
	}
	if jG^base.B2i32(eM != 96) == 0 {
		goto A
	}
	goto u
KA:
	if aCw|(base.B2i32(eM == 1564)|base.B2i32(aCT != 1)) != 0 {
		Dl = PG
		goto ee
	}
	Dl = aCo
	goto ee
Kk:
	aCX = base.B2i32(uint32(aCv) <= 7)
	goto Kl
oJ:
	if int32(1)<<(uint(aC2)%32)&1855 != 0 {
		goto KC
	}
	bH1 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+35)))
	bH2 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+34)))
	aC6 = 8
	aC7 = bH1 | bH2<<(uint(aC6)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC7
	bH3 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+37)))
	bH4 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+36)))
	aC8 = bH3 | bH4<<(uint(aC6)%32)
	if aC8 != 0 {
		goto KD
	}
	PN = -1
KE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = PN
	bH5 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+33)))
	aC9 = av + 38
	*(*int32)(unsafe.Add(a, uint32(b))) = aC9
	bH6 = *(*int32)(unsafe.Add(a, uint32(bH5<<2)+uint32(_consts[30])))
	PO = aC9
	rO = aC7
	x9 = PN
	iQ = bH6
	goto fB
KC:
	aC3 = av + 34
	*(*int32)(unsafe.Add(a, uint32(b))) = aC3
	bHZ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+33)))
	PM = bHZ << 2
	aC4 = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC4
	aC5 = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC5
	bH0 = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[30])))
	PO = aC3
	rO = aC5
	x9 = aC4
	iQ = bH0
	goto fB
KD:
	PN = aC8
	goto KE
oL:
	aDc = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aDc == 0 {
		Do = et
		ya = iQ
		goto cP
	}
	bH8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Dn) <= uint32(bH8) {
		goto KF
	}
KG:
	aDd = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aDd
	if aDc == aDd {
		cf = h
		cg = iQ
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = iQ
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
KF:
	bH9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bH9 == 0 {
		Do = et
		ya = iQ
		goto cP
	}
	goto KG
KH:
	dn = iQ
	do = iQ
	goto e
cO:
	goto KH
oD:
	aDg = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aDg == 0 {
		goto cO
	}
	bIc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jH) <= uint32(bIc) {
		goto KI
	}
KJ:
	aDh = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aDh
	if aDg == aDh {
		cf = h
		cg = iQ
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = et
		co = iQ
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
KI:
	bId = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bId == 0 {
		goto cO
	}
	goto KJ
fz:
	bIn = int32(*(*uint8)(unsafe.Add(a, uint32(x8+int32(uint32(PS)>>3)))))
	if int32(uint32(bIn)>>(uint(PS&7)%32))&1 == 0 {
		goto cO
	}
	goto oI
oE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH + 2
	bIe = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+1)))
	tB = n7<<6&1984 | bIe&63
	goto cN
oF:
	bIg = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH + 3
	tB = bIg&63 | (n7<<12&61440 | Dp<<6)
	goto cN
oG:
	bIh = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+3)))
	bIi = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH + 4
	aDj = 63
	tB = bIh&aDj | (n7<<18&1835008 | Dp<<12 | bIi&aDj<<6)
	goto cN
oH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH + 5
	tB = n7<<24&50331648 | Dp<<18 | aDm<<12 | aDl<<6 | aDk
	goto cN
ox:
	aDo = 0
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = aDo
	du = b
	d8 = PO
	d9 = aDo
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = ap
	goto g
aG:
	aDE = 2
	if iQ == aDE {
		ae = aDE
		ah = iQ
		goto d
	}
	a8P = h
	a8Q = i
	a8R = j
	a8S = k
	a8T = f
	a8U = l
	Xv = b
	a8V = iQ
	a8W = g
	a8X = W
	a8Y = X
	a8Z = Y
	a80 = Z
	a81 = aa
	a82 = n
	a83 = ad
	a84 = o
	a85 = p
	a86 = ag
	a87 = q
	a88 = ar
	a89 = af
	a9a = e
	a9b = r
	a9c = s
	a9d = au
	a9e = t
	a9f = u
	a9g = v
	a9h = w
	a9i = ai
	a9j = x
	a9k = y
	a9l = z
	a9m = A
	a9n = B
	a9o = C
	a9p = D
	a9q = E
	a9r = F
	a9s = aj
	a9t = G
	a9u = H
	a9v = as
	a9w = at
	a9x = I
	a9y = J
	a9z = K
	a9A = L
	a9B = N
	a9C = ak
	a9D = al
	a9E = aq
	a9F = am
	a9G = O
	a9H = P
	a9I = Q
	a9J = R
	a9K = S
	a9L = T
	a9M = U
	a9N = V
	a9O = an
	a9P = ao
	a9Q = ap
	goto e1
oy:
	k1 = PT
	PU = rO
KK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(x9) <= uint32(PU) {
		goto aG
	}
	bIo = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bIo) <= uint32(k1) {
		goto KL
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	if uint32(n8) < 192 {
		goto KM
	}
	bIr = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+1)))
	yb = bIr & 63
	if n8&32 == 0 {
		goto KN
	}
	if n8&16 == 0 {
		goto KO
	}
	if n8&8 == 0 {
		goto KP
	}
	bIv = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+4)))
	PV = 63
	aDs = bIv & PV
	bIw = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+3)))
	aDt = bIw & PV
	bIx = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+2)))
	aDu = bIx & PV
	if n8&4 == 0 {
		goto KQ
	}
	aDv = 6
	bIy = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+5)))
	tC = aDv
	tD = bIy&63 | (n8<<30&1073741824 | yb<<24 | aDu<<18 | aDt<<12 | aDs<<(uint(aDv)%32))
dg:
	if uint32(tD) < 256 {
		aDw = tC
		PW = tD
		goto gq
	}
	if eJ == 110 {
		goto aG
	}
	aDx = tC
KR:
	aDy = aDx + k1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aDy
	k1 = aDy
	PU = PU + 1
	goto KK
KL:
	aDp = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aDp == 0 {
		goto aG
	}
	bIp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(k1) <= uint32(bIp) {
		goto KS
	}
KT:
	aDq = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aDq
	if aDp != aDq {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto aG
KS:
	bIq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bIq == 0 {
		goto aG
	}
	goto KT
gq:
	bIz = int32(*(*uint8)(unsafe.Add(a, uint32(x8+int32(uint32(PW)>>3)))))
	if int32(uint32(bIz)>>(uint(PW&7)%32))&1 == 0 {
		goto aG
	}
	aDx = aDw
	goto KR
KM:
	aDw = 1
	PW = n8
	goto gq
KN:
	tC = 2
	tD = n8<<6&1984 | yb
	goto dg
KO:
	bIs = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+2)))
	tC = 3
	tD = bIs&63 | (n8<<12&61440 | yb<<6)
	goto dg
KP:
	bIt = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+3)))
	aDr = 63
	bIu = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+2)))
	tC = 4
	tD = bIt&aDr | (n8<<18&1835008 | yb<<12 | bIu&aDr<<6)
	goto dg
KQ:
	tC = 5
	tD = n8<<24&50331648 | yb<<18 | aDu<<12 | aDt<<6 | aDs
	goto dg
KU:
	PY = 2
	if iQ == PY {
		ae = PY
		ah = iQ
		goto d
	}
	bIE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = h
	DD = PY
	aA = i
	aB = j
	aC = k
	aD = f
	aE = l
	DE = b
	DF = et
	DG = iQ
	aw = g
	bd = W
	be = X
	bf = Y
	bg = Z
	bh = aa
	aF = n
	bY = ad
	aG = o
	aH = p
	b1 = ag
	aI = q
	b3 = ar
	bZ = af
	ax = e
	fl = ay
	aJ = r
	aK = s
	b0 = au
	aL = t
	aM = u
	aN = v
	aO = w
	b4 = ai
	aP = x
	aQ = y
	aR = z
	aS = A
	aT = B
	aU = C
	aV = D
	aW = E
	aX = F
	b5 = aj
	aY = G
	aZ = H
	DH = as
	DI = bIE
	a0 = I
	a1 = J
	a2 = K
	a3 = L
	a4 = N
	b6 = ak
	b7 = al
	b8 = aq
	b9 = am
	a5 = O
	a6 = P
	a7 = Q
	a8 = R
	a9 = S
	ba = T
	bb = U
	bc = V
	ca = an
	cb = ao
	cc = ap
	DJ = 1
	goto cL
aV:
	goto KU
oA:
	aDz = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aDz == 0 {
		goto aV
	}
	bIB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(yc) <= uint32(bIB) {
		goto KV
	}
KW:
	aDA = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aDA
	if aDz != aDA {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto aV
KV:
	bIC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bIC == 0 {
		goto aV
	}
	goto KW
ov:
	aDG = -72
	goto ow
ok:
	if lu&32 == 0 {
		goto KX
	}
	bIQ = int32(*(*uint8)(unsafe.Add(a, uint32(P0))))
	Dr = bIQ & 63
	if lu&16 == 0 {
		goto KY
	}
	if lu&8 == 0 {
		goto KZ
	}
	bIU = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+4)))
	P1 = 63
	aD1 = bIU & P1
	bIV = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+3)))
	aD2 = bIV & P1
	bIW = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+2)))
	aD3 = bIW & P1
	if lu&4 == 0 {
		goto K0
	}
	bIX = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+5)))
	aD5 = 6
	aD6 = iB + aD5
	*(*int32)(unsafe.Add(a, uint32(b))) = aD6
	yd = aD6
	tE = bIX&63 | (lu<<30&1073741824 | Dr<<24 | aD3<<18 | aD2<<12 | aD1<<(uint(aD5)%32))
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tE
	kw = tE
	P2 = yd
	goto ol
KX:
	aDX = iB + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = aDX
	bIP = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+1)))
	yd = aDX
	tE = lu<<6&1984 | bIP&63
	goto dh
KY:
	bIR = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+2)))
	aDY = iB + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = aDY
	yd = aDY
	tE = bIR&63 | (lu<<12&61440 | Dr<<6)
	goto dh
KZ:
	bIS = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+3)))
	bIT = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+2)))
	aDZ = iB + 4
	*(*int32)(unsafe.Add(a, uint32(b))) = aDZ
	aD0 = 63
	yd = aDZ
	tE = bIS&aD0 | (lu<<18&1835008 | Dr<<12 | bIT&aD0<<6)
	goto dh
K0:
	aD4 = iB + 5
	*(*int32)(unsafe.Add(a, uint32(b))) = aD4
	yd = aD4
	tE = lu<<24&50331648 | Dr<<18 | aD3<<12 | aD2<<6 | aD1
	goto dh
gr:
	if jI == k2 {
		ae = gw
		goto d
	}
	if gw == 0 {
		goto K1
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Qa
	if ad != 0 {
		goto K2
	}
	yh = Qa
	Qd = jI
K3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k2) <= uint32(Qd) {
		goto bY
	}
	bJ0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bJ0) <= uint32(yh) {
		goto K4
	}
	aE0 = int32(*(*uint8)(unsafe.Add(a, uint32(yh))))
	if base.B2i32(kw == aE0)|base.B2i32(aE0 == tF) != 0 {
		goto bY
	}
	aE1 = 1
	aE2 = yh + aE1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE2
	yh = aE2
	Qd = Qd + aE1
	goto K3
aH:
	cf = h
	cg = gw
	ch = i
	ci = j
	cj = k
	ck = f
	cl = l
	cm = b
	cn = tJ
	co = ah
	cp = g
	cq = W
	cr = X
	cs = Y
	ct = Z
	cu = aa
	cv = n
	cw = ad
	cx = o
	cy = p
	cz = ag
	cA = q
	cB = ar
	cC = af
	cD = e
	cE = ay
	cF = r
	cG = s
	cH = au
	cI = t
	cJ = u
	cK = v
	cL = w
	cM = ai
	cN = x
	cO = y
	cP = z
	cQ = A
	cR = B
	cS = C
	cT = D
	cU = E
	cV = F
	cW = aj
	cX = G
	cY = H
	cZ = as
	c0 = at
	c1 = I
	c2 = J
	c3 = K
	c4 = L
	c5 = N
	c6 = ak
	c7 = al
	c8 = aq
	c9 = am
	da = O
	db = P
	dc = Q
	dd = R
	de = S
	df = T
	dg = U
	dh = V
	di = an
	dj = ao
	dk = ap
	goto c
bZ:
	dn = gw
	do = ah
	goto e
K5:
	aEF = 0
K6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aEG = aEF + 1
	if uint32(jI) < uint32(aEG) {
		goto gr
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bJD = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bJD) <= uint32(jK) {
		goto K7
	}
	aEJ = jK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEJ
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(jK))))
	if uint32(ob) < 192 {
		rP = ob
		goto b0
	}
	if ob&32 == 0 {
		goto K8
	}
	bJH = int32(*(*uint8)(unsafe.Add(a, uint32(aEJ))))
	Dy = bJH & 63
	if ob&16 == 0 {
		goto K9
	}
	if ob&8 == 0 {
		goto La
	}
	bJL = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+4)))
	P9 = 63
	aEL = bJL & P9
	bJM = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+3)))
	aEM = bJM & P9
	bJN = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+2)))
	aEN = bJN & P9
	if ob&4 == 0 {
		goto Lb
	}
	bJO = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+5)))
	aEO = 6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jK + aEO
	rP = bJO&63 | (ob<<30&1073741824 | Dy<<24 | aEN<<18 | aEM<<12 | aEL<<(uint(aEO)%32))
b0:
	if kw == rP {
		goto bZ
	}
	if rP != tF {
		aEF = aEG
		goto K6
	}
	goto bZ
om:
	aD7 = 0
	if base.B2i32(al == aD7)|base.B2i32(uint32(kw) < 128) == aD7 {
		goto Lc
	}
	bI1 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bI2 = int32(*(*uint8)(unsafe.Add(a, uint32(bI1+kw))))
	tF = bI2
Ld:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = tF
	if ad != 0 {
		goto K5
	}
	P3 = 1
Le:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(jI) < uint32(P3) {
		goto gr
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bI3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bI3) <= uint32(Ds) {
		goto Lf
	}
	aEa = int32(*(*uint8)(unsafe.Add(a, uint32(Ds))))
	if base.B2i32(kw == aEa)|base.B2i32(aEa == tF) != 0 {
		goto bZ
	}
	aEb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ds + aEb
	P3 = P3 + aEb
	goto Le
Lc:
	bIY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(kw)>>6)&33554430)+uint32(_consts[1]))))
	bIZ = int32(*(*uint16)(unsafe.Add(a, uint32(bIY<<8+11004208+kw&127<<1))))
	bI0 = *(*int32)(unsafe.Add(a, uint32(bIZ*12)+uint32(_consts[2])))
	tF = bI0 + kw
	goto Ld
Lf:
	aD8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aD8 == 0 {
		goto bZ
	}
	bI4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Ds) <= uint32(bI4) {
		goto Lg
	}
Lh:
	aD9 = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aD9
	if aD8 == aD9 {
		cf = h
		cg = gw
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Lg:
	bI5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bI5 == 0 {
		goto bZ
	}
	goto Lh
fx:
	if jI == k2 {
		ae = gw
		goto d
	}
	if gw == 0 {
		goto Li
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P5
	if ad != 0 {
		goto Lj
	}
	yf = P5
	P8 = jI
Lk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k2) <= uint32(P8) {
		goto b1
	}
	bJx = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bJx) <= uint32(yf) {
		goto Ll
	}
	bJA = int32(*(*uint8)(unsafe.Add(a, uint32(yf))))
	if kw == bJA {
		goto b1
	}
	aEB = 1
	aEC = yf + aEB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEC
	yf = aEC
	P8 = P8 + aEB
	goto Lk
on:
	aEc = 0
Lm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aEd = aEc + 1
	if uint32(jI) < uint32(aEd) {
		goto fx
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bI6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bI6) <= uint32(Dt) {
		goto Ln
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Dt + 1
	bI9 = int32(*(*uint8)(unsafe.Add(a, uint32(Dt))))
	if kw != bI9 {
		aEc = aEd
		goto Lm
	}
	goto ou
Ln:
	Du = 0
	aEe = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aEe == Du {
		tJ = Du
		goto aH
	}
	bI7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Dt) <= uint32(bI7) {
		goto Lo
	}
Lp:
	aEf = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aEf
	if aEe == aEf {
		cf = h
		cg = gw
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = Du
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Lo:
	bI8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bI8 == 0 {
		tJ = Du
		goto aH
	}
	goto Lp
op:
	Dv = 0
	aEi = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aEi == Dv {
		tJ = Dv
		goto aH
	}
	bJb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jJ) <= uint32(bJb) {
		goto Lq
	}
Lr:
	aEj = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aEj
	if aEi == aEj {
		cf = h
		cg = gw
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = Dv
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
Lq:
	bJc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bJc == 0 {
		tJ = Dv
		goto aH
	}
	goto Lr
oq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jJ + 2
	bJd = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+1)))
	tG = n9<<6&1984 | bJd&63
	goto aU
or:
	bJf = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jJ + 3
	tG = bJf&63 | (n9<<12&61440 | Dw<<6)
	goto aU
os:
	bJg = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+3)))
	bJh = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jJ + 4
	aEl = 63
	tG = bJg&aEl | (n9<<18&1835008 | Dw<<12 | bJh&aEl<<6)
	goto aU
ot:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jJ + 5
	tG = n9<<24&50331648 | Dw<<18 | aEo<<12 | aEn<<6 | aEm
	goto aU
Li:
	aEq = 0
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = aEq
	du = b
	d8 = P2
	d9 = aEq
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = ao
	goto g
b2:
	aEE = 2
	if gw == aEE {
		ae = aEE
		goto d
	}
	bJC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yy = h
	Yz = gw
	YA = i
	YB = j
	YC = k
	YD = f
	YE = l
	yW = b
	a9U = ah
	YF = g
	YG = W
	YH = X
	YI = Y
	YJ = Z
	YK = aa
	YL = n
	YM = ad
	YN = o
	YO = p
	YP = ag
	YQ = q
	YR = ar
	YS = af
	YT = e
	a9V = ay
	YU = r
	YV = s
	YW = au
	YX = t
	YY = u
	YZ = v
	Y0 = w
	Y1 = ai
	Y2 = x
	Y3 = y
	Y4 = z
	Y5 = A
	Y6 = B
	Y7 = C
	Y8 = D
	Y9 = E
	Za = F
	Zb = aj
	Zc = G
	Zd = H
	Ze = as
	Zf = at
	Zg = I
	Zh = J
	Zi = K
	Zj = L
	Zk = N
	Zl = ak
	Zm = al
	Zn = aq
	Zo = am
	Zp = O
	Zq = P
	Zr = Q
	Zs = R
	Zt = S
	Zu = T
	Zv = U
	Zw = V
	Zx = an
	Zy = ao
	Zz = ap
	a9W = bJC
	goto eZ
Lj:
	k3 = P5
	P6 = jI
Ls:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k2) <= uint32(P6) {
		goto b2
	}
	bJm = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bJm) <= uint32(k3) {
		goto Lt
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	if uint32(oa) < 192 {
		tH = oa
		tI = 1
		goto b3
	}
	bJp = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+1)))
	ye = bJp & 63
	if oa&32 == 0 {
		goto Lu
	}
	if oa&16 == 0 {
		goto Lv
	}
	if oa&8 == 0 {
		goto Lw
	}
	bJt = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+4)))
	P7 = 63
	aEu = bJt & P7
	bJu = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+3)))
	aEv = bJu & P7
	bJv = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+2)))
	aEw = bJv & P7
	if oa&4 == 0 {
		goto Lx
	}
	bJw = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+5)))
	aEx = 6
	tH = bJw&63 | (oa<<30&1073741824 | ye<<24 | aEw<<18 | aEv<<12 | aEu<<(uint(aEx)%32))
	tI = aEx
b3:
	if tH == kw {
		goto b2
	}
	aEy = k3 + tI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEy
	k3 = aEy
	P6 = P6 + 1
	goto Ls
Lt:
	aEr = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aEr == 0 {
		goto b2
	}
	bJn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(k3) <= uint32(bJn) {
		goto Ly
	}
Lz:
	aEs = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aEs
	if aEr != aEs {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto b2
Ly:
	bJo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bJo == 0 {
		goto b2
	}
	goto Lz
Lu:
	tH = oa<<6&1984 | ye
	tI = 2
	goto b3
Lv:
	bJq = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+2)))
	tH = bJq&63 | (oa<<12&61440 | ye<<6)
	tI = 3
	goto b3
Lw:
	bJr = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+3)))
	aEt = 63
	bJs = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+2)))
	tH = bJr&aEt | (oa<<18&1835008 | ye<<12 | bJs&aEt<<6)
	tI = 4
	goto b3
Lx:
	tH = oa<<24&50331648 | ye<<18 | aEw<<12 | aEv<<6 | aEu
	tI = 5
	goto b3
LA:
	aED = 2
	if gw == aED {
		ae = aED
		goto d
	}
	bJB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xw = h
	Xx = gw
	Xy = i
	Xz = j
	XA = k
	XB = f
	XC = l
	a9R = bJB
	yV = b
	a9S = ah
	XD = g
	XE = W
	XF = X
	XG = Y
	XH = Z
	XI = aa
	XJ = n
	XK = ad
	XL = o
	XM = p
	XN = ag
	XO = q
	XP = ar
	XQ = af
	XR = e
	a9T = ay
	XS = r
	XT = s
	XU = au
	XV = t
	XW = u
	XX = v
	XY = w
	XZ = ai
	X0 = x
	X1 = y
	X2 = z
	X3 = A
	X4 = B
	X5 = C
	X6 = D
	X7 = E
	X8 = F
	X9 = aj
	Ya = G
	Yb = H
	Yc = as
	Yd = at
	Ye = I
	Yf = J
	Yg = K
	Yh = L
	Yi = N
	Yj = ak
	Yk = al
	Yl = aq
	Ym = am
	Yn = O
	Yo = P
	Yp = Q
	Yq = R
	Yr = S
	Ys = T
	Yt = U
	Yu = V
	Yv = an
	Yw = ao
	Yx = ap
	goto e0
b1:
	goto LA
Ll:
	aEz = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aEz == 0 {
		goto b1
	}
	bJy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(yf) <= uint32(bJy) {
		goto LB
	}
LC:
	aEA = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aEA
	if aEz != aEA {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto b1
LB:
	bJz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bJz == 0 {
		goto b1
	}
	goto LC
K7:
	Dx = 0
	aEH = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aEH == Dx {
		tJ = Dx
		goto aH
	}
	bJE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(jK) <= uint32(bJE) {
		goto LD
	}
LE:
	aEI = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aEI
	if aEH == aEI {
		cf = h
		cg = gw
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = Dx
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
LD:
	bJF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bJF == 0 {
		tJ = Dx
		goto aH
	}
	goto LE
K8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jK + 2
	bJG = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+1)))
	rP = ob<<6&1984 | bJG&63
	goto b0
K9:
	bJI = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jK + 3
	rP = bJI&63 | (ob<<12&61440 | Dy<<6)
	goto b0
La:
	bJJ = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+3)))
	bJK = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jK + 4
	aEK = 63
	rP = bJJ&aEK | (ob<<18&1835008 | Dy<<12 | bJK&aEK<<6)
	goto b0
Lb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jK + 5
	rP = ob<<24&50331648 | Dy<<18 | aEN<<12 | aEM<<6 | aEL
	goto b0
K1:
	aEP = 0
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = aEP
	du = b
	d8 = P2
	d9 = aEP
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = an
	goto g
b4:
	aE4 = 2
	if gw == aE4 {
		ae = aE4
		goto d
	}
	bJ4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaC = h
	aaD = gw
	aaE = i
	aaF = j
	aaG = k
	aaH = f
	aaI = l
	yY = b
	a90 = ah
	aaJ = g
	aaK = W
	aaL = X
	aaM = Y
	aaN = Z
	aaO = aa
	aaP = n
	aaQ = ad
	aaR = o
	aaS = p
	aaT = ag
	aaU = q
	aaV = ar
	aaW = af
	aaX = e
	a91 = ay
	aaY = r
	aaZ = s
	aa0 = au
	aa1 = t
	aa2 = u
	aa3 = v
	aa4 = w
	aa5 = ai
	aa6 = x
	aa7 = y
	aa8 = z
	aa9 = A
	aba = B
	abb = C
	abc = D
	abd = E
	abe = F
	abf = aj
	abg = G
	abh = H
	abi = as
	abj = at
	abk = I
	abl = J
	abm = K
	abn = L
	abo = N
	abp = ak
	abq = al
	abr = aq
	abs = am
	abt = O
	abu = P
	abv = Q
	abw = R
	abx = S
	aby = T
	abz = U
	abA = V
	abB = an
	abC = ao
	abD = ap
	a92 = bJ4
	goto eX
K2:
	k4 = Qa
	Qb = jI
LF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k2) <= uint32(Qb) {
		goto b4
	}
	bJP = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bJP) <= uint32(k4) {
		goto LG
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	if uint32(oc) < 192 {
		rQ = oc
		tK = 1
		goto b5
	}
	bJS = int32(*(*uint8)(unsafe.Add(a, uint32(k4)+1)))
	yg = bJS & 63
	if oc&32 == 0 {
		goto LH
	}
	if oc&16 == 0 {
		goto LI
	}
	if oc&8 == 0 {
		goto LJ
	}
	bJW = int32(*(*uint8)(unsafe.Add(a, uint32(k4)+4)))
	Qc = 63
	aET = bJW & Qc
	bJX = int32(*(*uint8)(unsafe.Add(a, uint32(k4)+3)))
	aEU = bJX & Qc
	bJY = int32(*(*uint8)(unsafe.Add(a, uint32(k4)+2)))
	aEV = bJY & Qc
	if oc&4 == 0 {
		goto LK
	}
	bJZ = int32(*(*uint8)(unsafe.Add(a, uint32(k4)+5)))
	aEW = 6
	rQ = bJZ&63 | (oc<<30&1073741824 | yg<<24 | aEV<<18 | aEU<<12 | aET<<(uint(aEW)%32))
	tK = aEW
b5:
	if base.B2i32(rQ == kw)|base.B2i32(rQ == tF) != 0 {
		goto b4
	}
	aEX = k4 + tK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aEX
	k4 = aEX
	Qb = Qb + 1
	goto LF
LG:
	aEQ = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aEQ == 0 {
		goto b4
	}
	bJQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(k4) <= uint32(bJQ) {
		goto LL
	}
LM:
	aER = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aER
	if aEQ != aER {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto b4
LL:
	bJR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bJR == 0 {
		goto b4
	}
	goto LM
LH:
	rQ = oc<<6&1984 | yg
	tK = 2
	goto b5
LI:
	bJT = int32(*(*uint8)(unsafe.Add(a, uint32(k4)+2)))
	rQ = bJT&63 | (oc<<12&61440 | yg<<6)
	tK = 3
	goto b5
LJ:
	bJU = int32(*(*uint8)(unsafe.Add(a, uint32(k4)+3)))
	aES = 63
	bJV = int32(*(*uint8)(unsafe.Add(a, uint32(k4)+2)))
	rQ = bJU&aES | (oc<<18&1835008 | yg<<12 | bJV&aES<<6)
	tK = 4
	goto b5
LK:
	rQ = oc<<24&50331648 | yg<<18 | aEV<<12 | aEU<<6 | aET
	tK = 5
	goto b5
LN:
	aE3 = 2
	if gw == aE3 {
		ae = aE3
		goto d
	}
	bJ3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZA = h
	ZB = gw
	ZC = i
	ZD = j
	ZE = k
	ZF = f
	ZG = l
	a9X = bJ3
	yX = b
	a9Y = ah
	ZH = g
	ZI = W
	ZJ = X
	ZK = Y
	ZL = Z
	ZM = aa
	ZN = n
	ZO = ad
	ZP = o
	ZQ = p
	ZR = ag
	ZS = q
	ZT = ar
	ZU = af
	ZV = e
	a9Z = ay
	ZW = r
	ZX = s
	ZY = au
	ZZ = t
	Z0 = u
	Z1 = v
	Z2 = w
	Z3 = ai
	Z4 = x
	Z5 = y
	Z6 = z
	Z7 = A
	Z8 = B
	Z9 = C
	aaa = D
	aab = E
	aac = F
	aad = aj
	aae = G
	aaf = H
	aag = as
	aah = at
	aai = I
	aaj = J
	aak = K
	aal = L
	aam = N
	aan = ak
	aao = al
	aap = aq
	aaq = am
	aar = O
	aas = P
	aat = Q
	aau = R
	aav = S
	aaw = T
	aax = U
	aay = V
	aaz = an
	aaA = ao
	aaB = ap
	goto eY
bY:
	goto LN
K4:
	aEY = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aEY == 0 {
		goto bY
	}
	bJ1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(yh) <= uint32(bJ1) {
		goto LO
	}
LP:
	aEZ = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aEZ
	if aEY != aEZ {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto bY
LO:
	bJ2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bJ2 == 0 {
		goto bY
	}
	goto LP
di:
	dn = hn
	do = ah
	goto e
oa:
	aE7 = 0
LQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE8 = aE7 + 1
	if uint32(aE8) <= uint32(kl) {
		goto LR
	}
	if kl == mW {
		ae = hn
		goto d
	}
	if hn == 0 {
		goto LS
	}
	aFc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aFc
	Qf = kl
	yi = aFc
LT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(mW) <= uint32(Qf) {
		goto b6
	}
	bKa = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bKa) <= uint32(yi) {
		goto LU
	}
	bKd = int32(*(*uint8)(unsafe.Add(a, uint32(yi))))
	if od != bKd {
		goto b6
	}
	aFf = 1
	aFg = yi + aFf
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aFg
	Qf = Qf + aFf
	yi = aFg
	goto LT
LR:
	Dz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bJ6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bJ6) <= uint32(Dz) {
		goto LV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Dz + 1
	bJ9 = int32(*(*uint8)(unsafe.Add(a, uint32(Dz))))
	if od == bJ9 {
		aE7 = aE8
		goto LQ
	}
	goto di
LV:
	DA = 0
	aE9 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aE9 == DA {
		yk = DA
		goto aS
	}
	bJ7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(Dz) <= uint32(bJ7) {
		goto LW
	}
LX:
	aFa = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aFa
	if aE9 == aFa {
		cf = h
		cg = hn
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = DA
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
LW:
	bJ8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bJ8 == 0 {
		yk = DA
		goto aS
	}
	goto LX
LS:
	aFb = 0
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = aFb
	du = b
	d8 = Qe
	d9 = aFb
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 27
	goto g
LY:
	aFh = 2
	if hn == aFh {
		ae = aFh
		goto d
	}
	bKe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abE = h
	abF = hn
	abG = i
	abH = j
	abI = k
	abJ = f
	abK = l
	a93 = bKe
	yZ = b
	a94 = ah
	abL = g
	abM = W
	abN = X
	abO = Y
	abP = Z
	abQ = aa
	abR = n
	abS = ad
	abT = o
	abU = p
	abV = ag
	abW = q
	abX = ar
	abY = af
	abZ = e
	a95 = ay
	ab0 = r
	ab1 = s
	ab2 = au
	ab3 = t
	ab4 = u
	ab5 = v
	ab6 = w
	ab7 = ai
	ab8 = x
	ab9 = y
	aca = z
	acb = A
	acc = B
	acd = C
	ace = D
	acf = E
	acg = F
	ach = aj
	aci = G
	acj = H
	ack = as
	acl = at
	acm = I
	acn = J
	aco = K
	acp = L
	acq = N
	acr = ak
	acs = al
	act = aq
	acu = am
	acv = O
	acw = P
	acx = Q
	acy = R
	acz = S
	acA = T
	acB = U
	acC = V
	acD = an
	acE = ao
	acF = ap
	goto eW
b6:
	goto LY
LU:
	aFd = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aFd == 0 {
		goto b6
	}
	bKb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(yi) <= uint32(bKb) {
		goto LZ
	}
L0:
	aFe = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aFe
	if aFd != aFe {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto b6
LZ:
	bKc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bKc == 0 {
		goto b6
	}
	goto L0
ob:
	bKf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(od)>>6)&2)+uint32(_consts[1]))))
	bKg = int32(*(*uint16)(unsafe.Add(a, uint32(bKf<<8+11004208+od&127<<1))))
	bKh = *(*int32)(unsafe.Add(a, uint32(bKg*12)+uint32(_consts[2])))
	DB = bKh + od
	goto oc
oe:
	DC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bKk = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bKk) <= uint32(DC) {
		goto L1
	}
	aFk = int32(*(*uint8)(unsafe.Add(a, uint32(DC))))
	if base.B2i32(aFk != od)&base.B2i32(DB != aFk) != 0 {
		goto di
	}
	aFl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = DC + aFl
	Qg = Qg + aFl
	goto od
L1:
	aFi = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aFi == 0 {
		goto di
	}
	bKl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(DC) <= uint32(bKl) {
		goto L2
	}
L3:
	aFj = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aFj
	if aFi == aFj {
		cf = h
		cg = hn
		ch = i
		ci = j
		cj = k
		ck = f
		cl = l
		cm = b
		cn = 0
		co = ah
		cp = g
		cq = W
		cr = X
		cs = Y
		ct = Z
		cu = aa
		cv = n
		cw = ad
		cx = o
		cy = p
		cz = ag
		cA = q
		cB = ar
		cC = af
		cD = e
		cE = ay
		cF = r
		cG = s
		cH = au
		cI = t
		cJ = u
		cK = v
		cL = w
		cM = ai
		cN = x
		cO = y
		cP = z
		cQ = A
		cR = B
		cS = C
		cT = D
		cU = E
		cV = F
		cW = aj
		cX = G
		cY = H
		cZ = as
		c0 = at
		c1 = I
		c2 = J
		c3 = K
		c4 = L
		c5 = N
		c6 = ak
		c7 = al
		c8 = aq
		c9 = am
		da = O
		db = P
		dc = Q
		dd = R
		de = S
		df = T
		dg = U
		dh = V
		di = an
		dj = ao
		dk = ap
		goto c
	}
	bi = h
	bj = i
	bk = j
	bl = k
	bm = f
	bn = l
	bo = n
	bp = o
	bq = p
	br = q
	bs = e
	bt = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = w
	bz = x
	bA = y
	bB = z
	bC = A
	bD = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	bT = S
	bU = T
	bV = U
	bW = V
	goto b
L2:
	bKm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bKm == 0 {
		goto di
	}
	goto L3
of:
	aFm = 0
	dp = h
	dq = i
	dr = j
	ds = k
	dl = f
	dt = l
	d7 = aFm
	du = b
	d8 = Qe
	d9 = aFm
	d4 = g
	ea = W
	eb = X
	ec = Y
	ed = Z
	ee = aa
	dv = n
	ef = ad
	dw = o
	dx = p
	eg = ag
	dy = q
	eh = ar
	ei = af
	dz = e
	dA = r
	dB = s
	ej = au
	dC = t
	dm = u
	dD = v
	dE = w
	d5 = ai
	dF = x
	dG = y
	dH = z
	dI = A
	dJ = B
	dK = C
	dL = D
	dM = E
	dN = F
	dO = aj
	dP = G
	dQ = H
	ek = as
	el = at
	dR = I
	dS = J
	dT = K
	dU = L
	dV = N
	em = ak
	en = al
	d6 = aq
	eo = am
	dW = O
	dX = P
	dY = Q
	dZ = R
	d0 = S
	d1 = T
	d2 = U
	d3 = V
	ep = an
	eq = ao
	er = ap
	es = 25
	goto g
L4:
	aFt = 2
	if hn == aFt {
		ae = aFt
		goto d
	}
	bKq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acG = h
	acH = hn
	acI = i
	acJ = j
	acK = k
	acL = f
	acM = l
	a96 = bKq
	y0 = b
	a97 = ah
	acN = g
	acO = W
	acP = X
	acQ = Y
	acR = Z
	acS = aa
	acT = n
	acU = ad
	acV = o
	acW = p
	acX = ag
	acY = q
	acZ = ar
	ac0 = af
	ac1 = e
	a98 = ay
	ac2 = r
	ac3 = s
	ac4 = au
	ac5 = t
	ac6 = u
	ac7 = v
	ac8 = w
	ac9 = ai
	ada = x
	adb = y
	adc = z
	add = A
	ade = B
	adf = C
	adg = D
	adh = E
	adi = F
	adj = aj
	adk = G
	adl = H
	adm = as
	adn = at
	ado = I
	adp = J
	adq = K
	adr = L
	ads = N
	adt = ak
	adu = al
	adv = aq
	adw = am
	adx = O
	ady = P
	adz = Q
	adA = R
	adB = S
	adC = T
	adD = U
	adE = V
	adF = an
	adG = ao
	adH = ap
	goto eV
aT:
	goto L4
oh:
	aFo = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aFo == 0 {
		goto aT
	}
	bKo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(yj) <= uint32(bKo) {
		goto L5
	}
L6:
	aFp = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aFp
	if aFo != aFp {
		bi = h
		bj = i
		bk = j
		bl = k
		bm = f
		bn = l
		bo = n
		bp = o
		bq = p
		br = q
		bs = e
		bt = r
		bu = s
		bv = t
		bw = u
		bx = v
		by = w
		bz = x
		bA = y
		bB = z
		bC = A
		bD = B
		bE = C
		bF = D
		bG = E
		bH = F
		bI = G
		bJ = H
		bK = I
		bL = J
		bM = K
		bN = L
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		bT = S
		bU = T
		bV = U
		bW = V
		goto b
	}
	goto aT
L5:
	bKp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bKp == 0 {
		goto aT
	}
	goto L6
L7:
	pH = 2
	pI = d
	Ql = aLe
	yl = pH
	jL = pI
	cd = Ql
	goto cM
L8:
	pH = 1
	pI = d
	Qk = b2
	Qm = aLf
	yl = pH
	jL = pI
	fm = Qk
	ce = Qm
	goto cM
dj:
	Qi = Ev
	pH = 0
	pI = Ew
	b2 = Qi
	yl = pH
	jL = pI
	goto cM
L9:
	bUf = int32(*(*uint8)(unsafe.Add(a, uint32(Rd))))
	r9 = Rd
	qB = bUf
	goto ae
a:
	pH = 3
	pI = ab
	Qj = ac
	yl = pH
	jL = pI
	bX = Qj
	goto cM
m5:
	bKs = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	if uint32(cd) < uint32(bKs) {
		Ev = b2
		Ew = jL
		goto dj
	}
	bKt = *(*int32)(unsafe.Add(a, uint32(jL)))
	dp = az
	dq = aA
	dr = aB
	ds = aC
	dl = aD
	dt = aE
	d7 = 0
	du = jL
	d8 = bKt
	d9 = b2
	d4 = aw
	ea = bd
	eb = be
	ec = bf
	ed = bg
	ee = bh
	dv = aF
	ef = bY
	dw = aG
	dx = aH
	eg = b1
	dy = aI
	eh = b3
	ei = bZ
	dz = ax
	dA = aJ
	dB = aK
	ej = b0
	dC = aL
	dm = aM
	dD = aN
	dE = aO
	d5 = b4
	dF = aP
	dG = aQ
	dH = aR
	dI = aS
	dJ = aT
	dK = aU
	dL = aV
	dM = aW
	dN = aX
	dO = b5
	dP = aY
	dQ = aZ
	ek = cd
	el = ce
	dR = a0
	dS = a1
	dT = a2
	dU = a3
	dV = a4
	em = b6
	en = b7
	d6 = b8
	eo = b9
	dW = a5
	dX = a6
	dY = a7
	dZ = a8
	d0 = a9
	d1 = ba
	d2 = bb
	d3 = bc
	ep = ca
	eq = cb
	er = cc
	es = 21
	goto g
m4:
	bKr = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	if uint32(bKr) <= uint32(ce) {
		goto my
	}
	Ev = fm
	Ew = jL
	goto dj
m3:
	ab = jL
	ac = 0
	goto a
m6:
	*(*int32)(unsafe.Add(a, uint32(aw)+100)) = aFu
	goto m7
m8:
	eR = az
	eX = aA
	eY = aB
	eZ = aC
	e0 = aD
	fq = aE
	gu = bX
	eD = aF
	ez = aG
	eP = aH
	e1 = aI
	hf = ax
	e2 = aJ
	hg = aK
	e3 = aL
	e4 = aM
	gx = aN
	eS = aO
	eT = aP
	e5 = aQ
	e6 = aR
	eQ = aS
	eU = aT
	hh = aU
	hi = aV
	e7 = aW
	e8 = aX
	eV = aY
	e9 = aZ
	fa = a0
	eW = a1
	fb = a2
	fc = a3
	fd = a4
	fe = a5
	ff = a6
	fg = a7
	fh = a8
	fi = a9
	fj = ba
	fk = bb
	hj = bc
	goto p
Ma:
	aLm = 6
	bUa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(kh)>>(uint(aLm)%32))&33554430)+uint32(_consts[1]))))
	bUb = int32(*(*uint16)(unsafe.Add(a, uint32(bUa<<8+11004208+kh&127<<1))))
	bUc = int32(*(*uint8)(unsafe.Add(a, uint32(bUb*12)+uint32(_consts[19]))))
	bUd = *(*int32)(unsafe.Add(a, uint32(bUc<<2)+uint32(_consts[20])))
	bUe = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(bUd == aLm)^base.B2i32(bUe != 15) == 0 {
		goto fd
	}
	ab = d
	ac = tQ
	goto a
dk:
	bT9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bT9 == 15 {
		ab = d
		ac = tQ
		goto a
	}
	goto fd
gs:
	aLk = kh - 8232
	if int32(1)<<(uint(aLk)%32)&131 != 0 {
		goto Mb
	}
	aLl = 0
Mc:
	if base.B2i32(kh == 133)|base.B2i32(kh == 160)|aLl|(base.B2i32(kh == 5760)|base.B2i32(kh == 6158)|base.B2i32(kh == 12288)) != 0 {
		goto dk
	}
	if kh != 8287 {
		goto Ma
	}
	goto dk
Md:
	if int32(1)<<(uint(aIn)%32)&8388639 != 0 {
		goto dk
	}
	goto gs
nG:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bT8 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(aw)+120)) = bT8
	ab = d
	ac = -997
	goto a
nD:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bT7 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aLj = bT7 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aLj
	Xw = az
	Xx = b2
	Xy = aA
	Xz = aB
	XA = aC
	XB = aD
	XC = aE
	a9R = aLj
	yV = d
	a9S = fm
	XD = aw
	XE = bd
	XF = be
	XG = bf
	XH = bg
	XI = bh
	XJ = aF
	XK = bY
	XL = aG
	XM = aH
	XN = b1
	XO = aI
	XP = b3
	XQ = bZ
	XR = ax
	a9T = fl
	XS = aJ
	XT = aK
	XU = b0
	XV = aL
	XW = aM
	XX = aN
	XY = aO
	XZ = b4
	X0 = aP
	X1 = aQ
	X2 = aR
	X3 = aS
	X4 = aT
	X5 = aU
	X6 = aV
	X7 = aW
	X8 = aX
	X9 = b5
	Ya = aY
	Yb = aZ
	Yc = cd
	Yd = ce
	Ye = a0
	Yf = a1
	Yg = a2
	Yh = a3
	Yi = a4
	Yj = b6
	Yk = b7
	Yl = b8
	Ym = b9
	Yn = a5
	Yo = a6
	Yp = a7
	Yq = a8
	Yr = a9
	Ys = ba
	Yt = bb
	Yu = bc
	Yv = ca
	Yw = cb
	Yx = cc
	goto e0
nB:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bT6 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aLi = bT6 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aLi
	ZA = az
	ZB = b2
	ZC = aA
	ZD = aB
	ZE = aC
	ZF = aD
	ZG = aE
	a9X = aLi
	yX = d
	a9Y = fm
	ZH = aw
	ZI = bd
	ZJ = be
	ZK = bf
	ZL = bg
	ZM = bh
	ZN = aF
	ZO = bY
	ZP = aG
	ZQ = aH
	ZR = b1
	ZS = aI
	ZT = b3
	ZU = bZ
	ZV = ax
	a9Z = fl
	ZW = aJ
	ZX = aK
	ZY = b0
	ZZ = aL
	Z0 = aM
	Z1 = aN
	Z2 = aO
	Z3 = b4
	Z4 = aP
	Z5 = aQ
	Z6 = aR
	Z7 = aS
	Z8 = aT
	Z9 = aU
	aaa = aV
	aab = aW
	aac = aX
	aad = b5
	aae = aY
	aaf = aZ
	aag = cd
	aah = ce
	aai = a0
	aaj = a1
	aak = a2
	aal = a3
	aam = a4
	aan = b6
	aao = b7
	aap = b8
	aaq = b9
	aar = a5
	aas = a6
	aat = a7
	aau = a8
	aav = a9
	aaw = ba
	aax = bb
	aay = bc
	aaz = ca
	aaA = cb
	aaB = cc
	goto eY
nz:
	bT5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aLh = bT5 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aLh
	if bX == 0 {
		abE = az
		abF = b2
		abG = aA
		abH = aB
		abI = aC
		abJ = aD
		abK = aE
		a93 = aLh
		yZ = d
		a94 = fm
		abL = aw
		abM = bd
		abN = be
		abO = bf
		abP = bg
		abQ = bh
		abR = aF
		abS = bY
		abT = aG
		abU = aH
		abV = b1
		abW = aI
		abX = b3
		abY = bZ
		abZ = ax
		a95 = fl
		ab0 = aJ
		ab1 = aK
		ab2 = b0
		ab3 = aL
		ab4 = aM
		ab5 = aN
		ab6 = aO
		ab7 = b4
		ab8 = aP
		ab9 = aQ
		aca = aR
		acb = aS
		acc = aT
		acd = aU
		ace = aV
		acf = aW
		acg = aX
		ach = b5
		aci = aY
		acj = aZ
		ack = cd
		acl = ce
		acm = a0
		acn = a1
		aco = a2
		acp = a3
		acq = a4
		acr = b6
		acs = b7
		act = b8
		acu = b9
		acv = a5
		acw = a6
		acx = a7
		acy = a8
		acz = a9
		acA = ba
		acB = bb
		acC = bc
		acD = ca
		acE = cb
		acF = cc
		goto eW
	}
	ab = d
	ac = bX
	goto a
nx:
	bT4 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aLg = bT4 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aLg
	if bX == 0 {
		acG = az
		acH = b2
		acI = aA
		acJ = aB
		acK = aC
		acL = aD
		acM = aE
		a96 = aLg
		y0 = d
		a97 = fm
		acN = aw
		acO = bd
		acP = be
		acQ = bf
		acR = bg
		acS = bh
		acT = aF
		acU = bY
		acV = aG
		acW = aH
		acX = b1
		acY = aI
		acZ = b3
		ac0 = bZ
		ac1 = ax
		a98 = fl
		ac2 = aJ
		ac3 = aK
		ac4 = b0
		ac5 = aL
		ac6 = aM
		ac7 = aN
		ac8 = aO
		ac9 = b4
		ada = aP
		adb = aQ
		adc = aR
		add = aS
		ade = aT
		adf = aU
		adg = aV
		adh = aW
		adi = aX
		adj = b5
		adk = aY
		adl = aZ
		adm = cd
		adn = ce
		ado = a0
		adp = a1
		adq = a2
		adr = a3
		ads = a4
		adt = b6
		adu = b7
		adv = b8
		adw = b9
		adx = a5
		ady = a6
		adz = a7
		adA = a8
		adB = a9
		adC = ba
		adD = bb
		adE = bc
		adF = ca
		adG = cb
		adH = cc
		goto eV
	}
	ab = d
	ac = bX
	goto a
nv:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bT3 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aLf = bT3 - 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aLf
	goto L8
ns:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bT1 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bT2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aLe = bT1 - bT2
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aLe
	goto L7
nq:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bTZ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aw)+112)) = bTZ
	bT0 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(aw)+120)) = bT0
	ab = d
	ac = -993
	goto a
np:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bTX = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aw)+116)) = bTX + 2
	bTY = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(aw)+120)) = bTY
	ab = d
	ac = -994
	goto a
no:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bTV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(aw)+116)) = bTV
	bTW = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(aw)+120)) = bTW
	ab = d
	ac = -995
	goto a
nn:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bTU = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(aw)+120)) = bTU
	ab = d
	ac = -996
	goto a
nm:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bTT = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(aw)+120)) = bTT
	ab = d
	ac = -996
	goto a
nl:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bTS = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(aw)+120)) = bTS
	ab = d
	ac = -997
	goto a
ni:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bTR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bTR + 1
	h = az
	ae = b2
	i = aA
	j = aB
	k = aC
	f = aD
	l = aE
	b = d
	ah = fm
	g = aw
	W = bd
	X = be
	Y = bf
	Z = bg
	aa = bh
	n = aF
	ad = bY
	o = aG
	p = aH
	ag = b1
	q = aI
	ar = b3
	af = bZ
	e = ax
	ay = fl
	r = aJ
	s = aK
	au = b0
	t = aL
	u = aM
	v = aN
	w = aO
	ai = b4
	x = aP
	y = aQ
	z = aR
	A = aS
	B = aT
	C = aU
	D = aV
	E = aW
	F = aX
	aj = b5
	G = aY
	H = aZ
	as = cd
	at = ce
	I = a0
	J = a1
	K = a2
	L = a3
	N = a4
	ak = b6
	al = b7
	aq = b8
	am = b9
	O = a5
	P = a6
	Q = a7
	R = a8
	S = a9
	T = ba
	U = bb
	V = bc
	an = ca
	ao = cb
	ap = cc
	goto d
nh:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bTQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	goto mK
ng:
	if bX == -993 {
		goto Me
	}
	if bX != 0 {
		goto Mf
	}
	RC = *(*int32)(unsafe.Add(a, uint32(d)))
	bTL = int32(*(*uint8)(unsafe.Add(a, uint32(RC)+1)))
	bTM = int32(*(*uint8)(unsafe.Add(a, uint32(RC)+2)))
	RD = RC
	RE = bTL << 8
	RF = bTM
gt:
	yQ = RD + RE + RF
	*(*int32)(unsafe.Add(a, uint32(d))) = yQ
	bTN = int32(*(*uint8)(unsafe.Add(a, uint32(yQ))))
	if bTN == 120 {
		UV = az
		UW = b2
		UX = aA
		UY = aB
		UZ = aC
		U0 = aD
		U1 = aE
		EH = yQ
		wc = d
		U2 = aw
		U3 = bd
		U4 = be
		U5 = bf
		U6 = bg
		U7 = bh
		U8 = aF
		U9 = bY
		Va = aG
		Vb = aH
		Vc = b1
		Vd = aI
		Ve = b3
		Vf = bZ
		Vg = ax
		Vh = aJ
		Vi = aK
		Vj = b0
		Vk = aL
		Vl = aM
		Vm = aN
		Vn = aO
		Vo = b4
		Vp = aP
		Vq = aQ
		Vr = aR
		Vs = aS
		Vt = aT
		Vu = aU
		Vv = aV
		Vw = aW
		Vx = aX
		Vy = b5
		Vz = aY
		VA = aZ
		VB = cd
		VC = ce
		VD = a0
		VE = a1
		VF = a2
		VG = a3
		VH = a4
		VI = b6
		VJ = b7
		VK = b8
		VL = b9
		VM = a5
		VN = a6
		VO = a7
		VP = a8
		VQ = a9
		VR = ba
		VS = bb
		VT = bc
		VU = ca
		VV = cb
		VW = cc
		goto dD
	}
	bTO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bTO != 0 {
		UU = yQ
		goto dE
	}
	aLd = 0
	bTP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bTP == aLd {
		ab = d
		ac = aLd
		goto a
	}
	UU = yQ
	goto dE
ne:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(d)))
	bTF = int32(*(*uint8)(unsafe.Add(a, uint32(Rz)+2)))
	bTG = int32(*(*uint8)(unsafe.Add(a, uint32(Rz)+1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Rz - (bTF | bTG<<8)
	h = az
	ae = b2
	i = aA
	j = aB
	k = aC
	f = aD
	l = aE
	b = d
	ah = fm
	g = aw
	W = bd
	X = be
	Y = bf
	Z = bg
	aa = bh
	n = aF
	ad = bY
	o = aG
	p = aH
	ag = b1
	q = aI
	ar = b3
	af = bZ
	e = ax
	ay = fl
	r = aJ
	s = aK
	au = b0
	t = aL
	u = aM
	v = aN
	w = aO
	ai = b4
	x = aP
	y = aQ
	z = aR
	A = aS
	B = aT
	C = aU
	D = aV
	E = aW
	F = aX
	aj = b5
	G = aY
	H = aZ
	as = cd
	at = ce
	I = a0
	J = a1
	K = a2
	L = a3
	N = a4
	ak = b6
	al = b7
	aq = b8
	am = b9
	O = a5
	P = a6
	Q = a7
	R = a8
	S = a9
	T = ba
	U = bb
	V = bc
	an = ca
	ao = cb
	ap = cc
	goto d
nd:
	switch bX + 999 {
	case 0:
		goto mZ
	case 1, 5:
		ab = d
		ac = bX
		goto a
	case 2, 3, 4:
		goto m2
	case 6:
		goto fv
	default:
	}
	switch bX {
	case 0:
		goto fv
	case 1:
		goto fu
	default:
		ab = d
		ac = bX
		goto a
	}
nc:
	switch bX + 999 {
	case 0:
		Ev = b2
		Ew = d
		goto dj
	case 1, 5:
		ab = d
		ac = bX
		goto a
	case 2, 3, 4:
		goto mV
	case 6:
		goto fr
	default:
	}
	switch bX {
	case 0:
		goto fr
	case 1:
		Ev = b2
		Ew = d
		goto dj
	default:
		ab = d
		ac = bX
		goto a
	}
nb:
	if bX != 0 {
		goto Mg
	}
	aK9 = 0
Mh:
	if aK9 == 0 {
		goto Mi
	}
	if bX == -999 {
		goto mR
	}
	ab = d
	ac = bX
	goto a
na:
	if bX == -993 {
		goto Mj
	}
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	Rs = *(*int32)(unsafe.Add(a, uint32(d)))
	bTy = int32(*(*uint8)(unsafe.Add(a, uint32(Rs)+1)))
	bTz = int32(*(*uint8)(unsafe.Add(a, uint32(Rs)+2)))
	Rt = Rs
	Ru = bTy << 8
	Rv = bTz
gu:
	Rw = Rt + Ru + Rv
	*(*int32)(unsafe.Add(a, uint32(d))) = Rw
	bTA = int32(*(*uint8)(unsafe.Add(a, uint32(Rw))))
	if bTA == 120 {
		goto mP
	}
	ab = d
	ac = 0
	goto a
m9:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aK6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aK6
	TR = az
	TS = b2
	TT = aA
	TU = aB
	TV = aC
	TW = aD
	TX = aE
	yS = d
	wb = aK6
	aQ2 = fm
	TY = aw
	TZ = bd
	T1 = be
	T2 = bf
	T3 = bg
	T4 = bh
	T5 = aF
	T6 = bY
	T7 = aG
	T8 = aH
	T9 = b1
	Ua = aI
	Ub = b3
	Uc = bZ
	Ud = ax
	aQ3 = fl
	Ue = aJ
	Uf = aK
	Ug = b0
	Uh = aL
	Ui = aM
	Uj = aN
	Uk = aO
	Ul = b4
	Um = aP
	Un = aQ
	Uo = aR
	Up = aS
	Uq = aT
	Ur = aU
	Us = aV
	Ut = aW
	Uu = aX
	Uv = b5
	Uw = aY
	Ux = aZ
	Uy = cd
	Uz = ce
	UA = a0
	UB = a1
	UC = a2
	UD = a3
	UE = a4
	UF = b6
	UG = b7
	UH = b8
	UI = b9
	UJ = a5
	UK = a6
	UL = a7
	UM = a8
	UN = a9
	UO = ba
	UP = bb
	UQ = bc
	UR = ca
	US = cb
	UT = cc
	goto fl
nk:
	if bX != -994 {
		ab = d
		ac = bX
		goto a
	}
	bMi = *(*int32)(unsafe.Add(a, uint32(d)))
	bMj = *(*int32)(unsafe.Add(a, uint32(aw)+116))
	Qs = bMi + 2
	Qt = bMj
Mk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Qu = int32(*(*uint8)(unsafe.Add(a, uint32(Qs))))
	Qv = int32(*(*uint8)(unsafe.Add(a, uint32(Qt))))
	if Qu|Qv == 0 {
		goto Ml
	}
	aGt = 1
	if Qu == Qv {
		Qs = Qs + aGt
		Qt = Qt + aGt
		goto Mk
	}
	if uint32(Qv) < uint32(Qu) {
		goto Mm
	}
	aGu = -1
Mn:
	aGv = aGu
Mo:
	if aGv != 0 {
		ab = d
		ac = -994
		goto a
	}
	bMk = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(aw)+116)) = bMk
	ab = d
	ac = -995
	goto a
nf:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bMh = *(*int32)(unsafe.Add(a, uint32(d)))
	RG = az
	RH = b2
	RI = aA
	RJ = aB
	RK = aC
	RL = aD
	RM = aE
	RN = bMh
	Ex = d
	RO = fm
	RP = aw
	RQ = bd
	RR = be
	RS = bf
	RT = bg
	RU = bh
	RV = aF
	RW = bY
	RX = aG
	RY = aH
	RZ = b1
	R0 = aI
	R1 = b3
	R2 = bZ
	R3 = ax
	R4 = fl
	R5 = aJ
	R6 = aK
	R7 = b0
	R8 = aL
	R9 = aM
	Sa = aN
	Sb = aO
	Sc = b4
	Sd = aP
	Se = aQ
	Sf = aR
	Sg = aS
	Sh = aT
	Si = aU
	Sj = aV
	Sk = aW
	Sl = aX
	Sm = b5
	Sn = aY
	So = aZ
	Sp = cd
	Sq = ce
	Sr = a0
	Ss = a1
	St = a2
	Su = a3
	Sv = a4
	Sw = b6
	Sx = b7
	Sy = b8
	Sz = b9
	SA = a5
	SB = a6
	SC = a7
	SD = a8
	SE = a9
	SF = ba
	SG = bb
	SH = bc
	SI = ca
	SJ = cb
	SK = cc
	goto dG
nH:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aGq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aGq - 1
	bMd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if uint32(aGq) <= uint32(bMd) {
		ab = d
		ac = 0
		goto a
	}
	bMe = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aGr = bMe + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aGr
	if bY == 0 {
		t2 = az
		t3 = b2
		t4 = aA
		t5 = aB
		t6 = aC
		t7 = aD
		t8 = aE
		r8 = d
		t9 = aw
		ua = bd
		ub = be
		uc = bf
		ud = bg
		ue = bh
		uf = aF
		ug = bY
		uh = aG
		ui = aH
		uj = b1
		uk = aI
		ul = b3
		um = bZ
		un = ax
		uo = aJ
		up = aK
		uq = b0
		ur = aL
		us = aM
		ut = aN
		uu = aO
		uv = b4
		uw = aP
		ux = aQ
		uy = aR
		uz = aS
		uA = aT
		uB = aU
		uC = aV
		uD = aW
		uE = aX
		uF = b5
		uG = aY
		uH = aZ
		uI = cd
		uJ = ce
		uK = a0
		uL = a1
		uM = a2
		uN = a3
		uO = a4
		uP = b6
		uQ = b7
		uR = b8
		uS = b9
		uT = a5
		uU = a6
		uV = a7
		uW = a8
		uX = a9
		uY = ba
		uZ = bb
		u0 = bc
		u1 = ca
		u2 = cb
		u3 = cc
		goto am
	}
	DS = aGr
Mp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bMf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bMf) <= uint32(DS) {
		t2 = az
		t3 = b2
		t4 = aA
		t5 = aB
		t6 = aC
		t7 = aD
		t8 = aE
		r8 = d
		t9 = aw
		ua = bd
		ub = be
		uc = bf
		ud = bg
		ue = bh
		uf = aF
		ug = bY
		uh = aG
		ui = aH
		uj = b1
		uk = aI
		ul = b3
		um = bZ
		un = ax
		uo = aJ
		up = aK
		uq = b0
		ur = aL
		us = aM
		ut = aN
		uu = aO
		uv = b4
		uw = aP
		ux = aQ
		uy = aR
		uz = aS
		uA = aT
		uB = aU
		uC = aV
		uD = aW
		uE = aX
		uF = b5
		uG = aY
		uH = aZ
		uI = cd
		uJ = ce
		uK = a0
		uL = a1
		uM = a2
		uN = a3
		uO = a4
		uP = b6
		uQ = b7
		uR = b8
		uS = b9
		uT = a5
		uU = a6
		uV = a7
		uW = a8
		uX = a9
		uY = ba
		uZ = bb
		u0 = bc
		u1 = ca
		u2 = cb
		u3 = cc
		goto am
	}
	bMg = int32(*(*int8)(unsafe.Add(a, uint32(DS))))
	if -65 < bMg {
		t2 = az
		t3 = b2
		t4 = aA
		t5 = aB
		t6 = aC
		t7 = aD
		t8 = aE
		r8 = d
		t9 = aw
		ua = bd
		ub = be
		uc = bf
		ud = bg
		ue = bh
		uf = aF
		ug = bY
		uh = aG
		ui = aH
		uj = b1
		uk = aI
		ul = b3
		um = bZ
		un = ax
		uo = aJ
		up = aK
		uq = b0
		ur = aL
		us = aM
		ut = aN
		uu = aO
		uv = b4
		uw = aP
		ux = aQ
		uy = aR
		uz = aS
		uA = aT
		uB = aU
		uC = aV
		uD = aW
		uE = aX
		uF = b5
		uG = aY
		uH = aZ
		uI = cd
		uJ = ce
		uK = a0
		uL = a1
		uM = a2
		uN = a3
		uO = a4
		uP = b6
		uQ = b7
		uR = b8
		uS = b9
		uT = a5
		uU = a6
		uV = a7
		uW = a8
		uX = a9
		uY = ba
		uZ = bb
		u0 = bc
		u1 = ca
		u2 = cb
		u3 = cc
		goto am
	}
	aGs = DS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aGs
	DS = aGs
	goto Mp
nj:
	DR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL5 = int32(*(*uint8)(unsafe.Add(a, uint32(DR)+1)))
	bL6 = int32(*(*uint8)(unsafe.Add(a, uint32(DR)+2)))
	yt = DR + bL5<<8 + bL6
	if uint32(bX+997) < 5 {
		goto Mq
	}
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
gv:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = yt
	aGp = 120
	bMc = int32(*(*uint8)(unsafe.Add(a, uint32(yt))))
	if bMc == aGp {
		goto mQ
	}
	ab = d
	ac = 0
	goto a
nt:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aGm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bLW = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aGm == bLW {
		ab = d
		ac = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aGm
	bLX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aGn = bLX - 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aGn
	bLY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Qq = bLY
	aGo = aGn
Mr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aGo) <= uint32(Qq) {
		aQ7 = az
		aQ8 = b2
		aQ9 = aA
		aRa = aB
		aRb = aC
		aRc = aD
		aRd = aE
		VX = d
		aRe = aw
		aRf = bd
		aRg = be
		aRh = bf
		aRi = bg
		aRj = bh
		aRk = aF
		aRl = bY
		aRm = aG
		aRn = aH
		aRo = b1
		aRp = aI
		aRq = b3
		aRr = bZ
		aRs = ax
		aRt = aJ
		aRu = aK
		aRv = b0
		aRw = aL
		aRx = aM
		aRy = aN
		aRz = aO
		aRA = b4
		aRB = aP
		aRC = aQ
		aRD = aR
		aRE = aS
		aRF = aT
		aRG = aU
		aRH = aV
		aRI = aW
		aRJ = aX
		aRK = b5
		aRL = aY
		aRM = aZ
		aRN = cd
		aRO = ce
		aRP = a0
		aRQ = a1
		aRR = a2
		aRS = a3
		aRT = a4
		aRU = b6
		aRV = b7
		aRW = b8
		aRX = b9
		aRY = a5
		aRZ = a6
		aR0 = a7
		aR1 = a8
		aR2 = a9
		aR3 = ba
		aR4 = bb
		aR5 = bc
		aR6 = ca
		aR7 = cb
		aR8 = cc
		goto fk
	}
	bLZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bL0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = c - 1
	bL1 = Fn12166(m, bLZ, bL0, d, aw, ax+8)
	a = m.M
	c = m.StepsLeft
	bL2 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bL3 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bL2 + bL3
	bL4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Qq = Qq + 1
	aGo = bL4
	goto Mr
nr:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aGf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aGf + 1
	ys = 0
	bLO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bLO) <= uint32(aGf) {
		ab = d
		ac = ys
		goto a
	}
	bLP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bLQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = c - 1
	aGg = Fn12166(m, bLP, bLQ, d, aw, ax+4)
	a = m.M
	c = m.StepsLeft
	if aGg != 0 {
		goto Ms
	}
	bLU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bLV = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bLU + bLV
	aR9 = az
	aSa = aA
	aSb = aB
	aSc = aC
	aSd = aD
	aSe = aE
	VY = d
	aSf = b2
	aSg = aw
	aSh = bd
	aSi = be
	aSj = bf
	aSk = bg
	aSl = bh
	aSm = aF
	aSn = bY
	aSo = aG
	aSp = aH
	aSq = b1
	aSr = aI
	aSs = b3
	aSt = bZ
	aSu = ax
	aSv = aJ
	aSw = aK
	aSx = b0
	aSy = aL
	aSz = aM
	aSA = aN
	aSB = aO
	aSC = b4
	aSD = aP
	aSE = aQ
	aSF = aR
	aSG = aS
	aSH = aT
	aSI = aU
	aSJ = aV
	aSK = aW
	aSL = aX
	aSM = b5
	aSN = aY
	aSO = aZ
	aSP = cd
	aSQ = ce
	aSR = a0
	aSS = a1
	aST = a2
	aSU = a3
	aSV = a4
	aSW = b6
	aSX = b7
	aSY = b8
	aSZ = b9
	aS0 = a5
	aS1 = a6
	aS2 = a7
	aS3 = a8
	aS4 = a9
	aS5 = ba
	aS6 = bb
	aS7 = bc
	aS8 = ca
	aS9 = cb
	aTa = cc
	goto fj
nF:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aGe = *(*int32)(unsafe.Add(a, uint32(d)+56))
	DQ = aGe - 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = DQ
	bLK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bLK != 17 {
		goto cK
	}
	bLL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(DQ) <= uint32(bLL) {
		goto cK
	}
	bLM = int32(*(*uint8)(unsafe.Add(a, uint32(DQ))))
	if bLM != 10 {
		goto cK
	}
	Qp = aGe - 2
	bLN = int32(*(*uint8)(unsafe.Add(a, uint32(Qp))))
	if bLN != 13 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Qp
	EK = az
	EL = b2
	EM = aA
	EN = aB
	EO = aC
	EP = aD
	EQ = aE
	VZ = Qp
	wd = d
	V0 = fm
	ER = aw
	ES = bd
	ET = be
	EU = bf
	EV = bg
	EW = bh
	EX = aF
	EY = bY
	EZ = aG
	E0 = aH
	E1 = b1
	E2 = aI
	E3 = b3
	E4 = bZ
	E5 = ax
	V1 = fl
	E6 = aJ
	E7 = aK
	E8 = b0
	E9 = aL
	Fa = aM
	Fb = aN
	Fc = aO
	Fd = b4
	Fe = aP
	Ff = aQ
	Fg = aR
	Fh = aS
	Fi = aT
	Fj = aU
	Fk = aV
	Fl = aW
	Fm = aX
	Fn = b5
	Fo = aY
	Fp = aZ
	Fq = cd
	Fr = ce
	Fs = a0
	Ft = a1
	Fu = a2
	Fv = a3
	Fw = a4
	Fx = b6
	Fy = b7
	Fz = b8
	FA = b9
	FB = a5
	FC = a6
	FD = a7
	FE = a8
	FF = a9
	FG = ba
	FH = bb
	FI = bc
	FJ = ca
	FK = cb
	FL = cc
	goto dC
nE:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aFP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aFP + 1
	iK = 0
	bK7 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bK7) <= uint32(aFP) {
		ab = d
		ac = iK
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(d)+56))
	DP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(DP) <= uint32(iL) {
		goto Mt
	}
	aFS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aFS == 12 {
		goto Mu
	}
	yr = iL
	aF5 = aFS
Mv:
	aF6 = yr + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aF6
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(yr))))
	switch aF5 - 6 {
	case 0:
		goto Mw
	case 1:
		goto Mx
	case 2:
		goto My
	case 3:
		goto Mz
	case 4:
		goto MA
	case 5:
		goto MB
	case 6:
		aF9 = iU
		aGa = aF6
		goto gw
	case 7, 8:
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	default:
		eR = az
		eX = aA
		eY = aB
		eZ = aC
		e0 = aD
		fq = aE
		gu = -44
		eD = aF
		ez = aG
		eP = aH
		e1 = aI
		hf = ax
		e2 = aJ
		hg = aK
		e3 = aL
		e4 = aM
		gx = aN
		eS = aO
		eT = aP
		e5 = aQ
		e6 = aR
		eQ = aS
		eU = aT
		hh = aU
		hi = aV
		e7 = aW
		e8 = aX
		eV = aY
		e9 = aZ
		fa = a0
		eW = a1
		fb = a2
		fc = a3
		fd = a4
		fe = a5
		ff = a6
		fg = a7
		fh = a8
		fi = a9
		fj = ba
		fk = bb
		hj = bc
		goto p
	case 11:
		goto MC
	case 12:
		goto MD
	case 13:
		goto ME
	case 14:
		goto MF
	case 15:
		goto MG
	}
nu:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aFK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aFK + 1
	yp = 0
	bK0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bK0) <= uint32(aFK) {
		ab = d
		ac = yp
		goto a
	}
	DO = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bK1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bK1) <= uint32(DO) {
		goto MH
	}
	aFN = 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = DO + aFN
	bK4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aFO = int32(*(*uint8)(unsafe.Add(a, uint32(DO))))
	bK5 = int32(*(*uint8)(unsafe.Add(a, uint32(bK4+int32(uint32(aFO)>>3)))))
	if int32(uint32(bK5)>>(uint(aFO&7)%32))&aFN == 0 {
		ab = d
		ac = yp
		goto a
	}
	bK6 = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = az
	dq = aA
	dr = aB
	ds = aC
	dl = aD
	dt = aE
	d7 = 0
	du = d
	d8 = bK6
	d9 = b2
	d4 = aw
	ea = bd
	eb = be
	ec = bf
	ed = bg
	ee = bh
	dv = aF
	ef = bY
	dw = aG
	dx = aH
	eg = b1
	dy = aI
	eh = b3
	ei = bZ
	dz = ax
	dA = aJ
	dB = aK
	ej = b0
	dC = aL
	dm = aM
	dD = aN
	dE = aO
	d5 = b4
	dF = aP
	dG = aQ
	dH = aR
	dI = aS
	dJ = aT
	dK = aU
	dL = aV
	dM = aW
	dN = aX
	dO = b5
	dP = aY
	dQ = aZ
	ek = cd
	el = ce
	dR = a0
	dS = a1
	dT = a2
	dU = a3
	dV = a4
	em = b6
	en = b7
	d6 = b8
	eo = b9
	dW = a5
	dX = a6
	dY = a7
	dZ = a8
	d0 = a9
	d1 = ba
	d2 = bb
	d3 = bc
	ep = ca
	eq = cb
	er = cc
	es = 23
	goto g
nC:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aFH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aFH + 1
	yo = 0
	bKT = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bKT) <= uint32(aFH) {
		ab = d
		ac = yo
		goto a
	}
	DN = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bKU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bKU) <= uint32(DN) {
		goto MI
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = DN + 1
	bKX = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bKY = int32(*(*uint8)(unsafe.Add(a, uint32(DN))))
	if bKX == bKY {
		ab = d
		ac = yo
		goto a
	}
	bKZ = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = az
	dq = aA
	dr = aB
	ds = aC
	dl = aD
	dt = aE
	d7 = 0
	du = d
	d8 = bKZ
	d9 = b2
	d4 = aw
	ea = bd
	eb = be
	ec = bf
	ed = bg
	ee = bh
	dv = aF
	ef = bY
	dw = aG
	dx = aH
	eg = b1
	dy = aI
	eh = b3
	ei = bZ
	dz = ax
	dA = aJ
	dB = aK
	ej = b0
	dC = aL
	dm = aM
	dD = aN
	dE = aO
	d5 = b4
	dF = aP
	dG = aQ
	dH = aR
	dI = aS
	dJ = aT
	dK = aU
	dL = aV
	dM = aW
	dN = aX
	dO = b5
	dP = aY
	dQ = aZ
	ek = cd
	el = ce
	dR = a0
	dS = a1
	dT = a2
	dU = a3
	dV = a4
	em = b6
	en = b7
	d6 = b8
	eo = b9
	dW = a5
	dX = a6
	dY = a7
	dZ = a8
	d0 = a9
	d1 = ba
	d2 = bb
	d3 = bc
	ep = ca
	eq = cb
	er = cc
	es = 31
	goto g
nA:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aFD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aFD + 1
	tL = 0
	bKM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bKM) <= uint32(aFD) {
		ab = d
		ac = tL
		goto a
	}
	DM = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bKN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bKN) <= uint32(DM) {
		goto MJ
	}
	aFG = int32(*(*uint8)(unsafe.Add(a, uint32(DM))))
	bKQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aFG == bKQ {
		ab = d
		ac = tL
		goto a
	}
	bKR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bKR == aFG {
		ab = d
		ac = tL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = DM + 1
	bKS = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = az
	dq = aA
	dr = aB
	ds = aC
	dl = aD
	dt = aE
	d7 = 0
	du = d
	d8 = bKS
	d9 = b2
	d4 = aw
	ea = bd
	eb = be
	ec = bf
	ed = bg
	ee = bh
	dv = aF
	ef = bY
	dw = aG
	dx = aH
	eg = b1
	dy = aI
	eh = b3
	ei = bZ
	dz = ax
	dA = aJ
	dB = aK
	ej = b0
	dC = aL
	dm = aM
	dD = aN
	dE = aO
	d5 = b4
	dF = aP
	dG = aQ
	dH = aR
	dI = aS
	dJ = aT
	dK = aU
	dL = aV
	dM = aW
	dN = aX
	dO = b5
	dP = aY
	dQ = aZ
	ek = cd
	el = ce
	dR = a0
	dS = a1
	dT = a2
	dU = a3
	dV = a4
	em = b6
	en = b7
	d6 = b8
	eo = b9
	dW = a5
	dX = a6
	dY = a7
	dZ = a8
	d0 = a9
	d1 = ba
	d2 = bb
	d3 = bc
	ep = ca
	eq = cb
	er = cc
	es = 29
	goto g
ny:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aFA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aFA + 1
	yn = 0
	bKF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bKF) <= uint32(aFA) {
		ab = d
		ac = yn
		goto a
	}
	DL = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bKG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bKG) <= uint32(DL) {
		goto MK
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = DL + 1
	bKJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bKK = int32(*(*uint8)(unsafe.Add(a, uint32(DL))))
	if bKJ != bKK {
		ab = d
		ac = yn
		goto a
	}
	bKL = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = az
	dq = aA
	dr = aB
	ds = aC
	dl = aD
	dt = aE
	d7 = 0
	du = d
	d8 = bKL
	d9 = b2
	d4 = aw
	ea = bd
	eb = be
	ec = bf
	ed = bg
	ee = bh
	dv = aF
	ef = bY
	dw = aG
	dx = aH
	eg = b1
	dy = aI
	eh = b3
	ei = bZ
	dz = ax
	dA = aJ
	dB = aK
	ej = b0
	dC = aL
	dm = aM
	dD = aN
	dE = aO
	d5 = b4
	dF = aP
	dG = aQ
	dH = aR
	dI = aS
	dJ = aT
	dK = aU
	dL = aV
	dM = aW
	dN = aX
	dO = b5
	dP = aY
	dQ = aZ
	ek = cd
	el = ce
	dR = a0
	dS = a1
	dT = a2
	dU = a3
	dV = a4
	em = b6
	en = b7
	d6 = b8
	eo = b9
	dW = a5
	dX = a6
	dY = a7
	dZ = a8
	d0 = a9
	d1 = ba
	d2 = bb
	d3 = bc
	ep = ca
	eq = cb
	er = cc
	es = 27
	goto g
nw:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aFw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aFw + 1
	ym = 0
	bKy = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bKy) <= uint32(aFw) {
		ab = d
		ac = ym
		goto a
	}
	DK = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bKz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bKz) <= uint32(DK) {
		goto ML
	}
	aFz = int32(*(*uint8)(unsafe.Add(a, uint32(DK))))
	bKC = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aFz != bKC {
		goto MM
	}
MN:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = DK + 1
	bKE = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = az
	dq = aA
	dr = aB
	ds = aC
	dl = aD
	dt = aE
	d7 = 0
	du = d
	d8 = bKE
	d9 = b2
	d4 = aw
	ea = bd
	eb = be
	ec = bf
	ed = bg
	ee = bh
	dv = aF
	ef = bY
	dw = aG
	dx = aH
	eg = b1
	dy = aI
	eh = b3
	ei = bZ
	dz = ax
	dA = aJ
	dB = aK
	ej = b0
	dC = aL
	dm = aM
	dD = aN
	dE = aO
	d5 = b4
	dF = aP
	dG = aQ
	dH = aR
	dI = aS
	dJ = aT
	dK = aU
	dL = aV
	dM = aW
	dN = aX
	dO = b5
	dP = aY
	dQ = aZ
	ek = cd
	el = ce
	dR = a0
	dS = a1
	dT = a2
	dU = a3
	dV = a4
	em = b6
	en = b7
	d6 = b8
	eo = b9
	dW = a5
	dX = a6
	dY = a7
	dZ = a8
	d0 = a9
	d1 = ba
	d2 = bb
	d3 = bc
	ep = ca
	eq = cb
	er = cc
	es = 25
	goto g
ML:
	aFx = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aFx == 0 {
		ab = d
		ac = ym
		goto a
	}
	bKA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(DK) <= uint32(bKA) {
		goto MO
	}
MP:
	aFy = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aFy
	if aFx != aFy {
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = aH
		br = aI
		bs = ax
		bt = aJ
		bu = aK
		bv = aL
		bw = aM
		bx = aN
		by = aO
		bz = aP
		bA = aQ
		bB = aR
		bC = aS
		bD = aT
		bE = aU
		bF = aV
		bG = aW
		bH = aX
		bI = aY
		bJ = aZ
		bK = a0
		bL = a1
		bM = a2
		bN = a3
		bO = a4
		bP = a5
		bQ = a6
		bR = a7
		bS = a8
		bT = a9
		bU = ba
		bV = bb
		bW = bc
		goto b
	}
	ab = d
	ac = ym
	goto a
MO:
	bKB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bKB == 0 {
		ab = d
		ac = ym
		goto a
	}
	goto MP
MM:
	bKD = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bKD != aFz {
		ab = d
		ac = ym
		goto a
	}
	goto MN
MK:
	aFB = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aFB == 0 {
		ab = d
		ac = yn
		goto a
	}
	bKH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(DL) <= uint32(bKH) {
		goto MQ
	}
MR:
	aFC = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aFC
	if aFB != aFC {
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = aH
		br = aI
		bs = ax
		bt = aJ
		bu = aK
		bv = aL
		bw = aM
		bx = aN
		by = aO
		bz = aP
		bA = aQ
		bB = aR
		bC = aS
		bD = aT
		bE = aU
		bF = aV
		bG = aW
		bH = aX
		bI = aY
		bJ = aZ
		bK = a0
		bL = a1
		bM = a2
		bN = a3
		bO = a4
		bP = a5
		bQ = a6
		bR = a7
		bS = a8
		bT = a9
		bU = ba
		bV = bb
		bW = bc
		goto b
	}
	ab = d
	ac = yn
	goto a
MQ:
	bKI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bKI == 0 {
		ab = d
		ac = yn
		goto a
	}
	goto MR
MJ:
	aFE = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aFE == 0 {
		ab = d
		ac = tL
		goto a
	}
	bKO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(DM) <= uint32(bKO) {
		goto MS
	}
MT:
	aFF = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aFF
	if aFE != aFF {
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = aH
		br = aI
		bs = ax
		bt = aJ
		bu = aK
		bv = aL
		bw = aM
		bx = aN
		by = aO
		bz = aP
		bA = aQ
		bB = aR
		bC = aS
		bD = aT
		bE = aU
		bF = aV
		bG = aW
		bH = aX
		bI = aY
		bJ = aZ
		bK = a0
		bL = a1
		bM = a2
		bN = a3
		bO = a4
		bP = a5
		bQ = a6
		bR = a7
		bS = a8
		bT = a9
		bU = ba
		bV = bb
		bW = bc
		goto b
	}
	ab = d
	ac = tL
	goto a
MS:
	bKP = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bKP == 0 {
		ab = d
		ac = tL
		goto a
	}
	goto MT
MI:
	aFI = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aFI == 0 {
		ab = d
		ac = yo
		goto a
	}
	bKV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(DN) <= uint32(bKV) {
		goto MU
	}
MV:
	aFJ = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aFJ
	if aFI != aFJ {
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = aH
		br = aI
		bs = ax
		bt = aJ
		bu = aK
		bv = aL
		bw = aM
		bx = aN
		by = aO
		bz = aP
		bA = aQ
		bB = aR
		bC = aS
		bD = aT
		bE = aU
		bF = aV
		bG = aW
		bH = aX
		bI = aY
		bJ = aZ
		bK = a0
		bL = a1
		bM = a2
		bN = a3
		bO = a4
		bP = a5
		bQ = a6
		bR = a7
		bS = a8
		bT = a9
		bU = ba
		bV = bb
		bW = bc
		goto b
	}
	ab = d
	ac = yo
	goto a
MU:
	bKW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bKW == 0 {
		ab = d
		ac = yo
		goto a
	}
	goto MV
MH:
	aFL = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aFL == 0 {
		ab = d
		ac = yp
		goto a
	}
	bK2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(DO) <= uint32(bK2) {
		goto MW
	}
MX:
	aFM = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aFM
	if aFL != aFM {
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = aH
		br = aI
		bs = ax
		bt = aJ
		bu = aK
		bv = aL
		bw = aM
		bx = aN
		by = aO
		bz = aP
		bA = aQ
		bB = aR
		bC = aS
		bD = aT
		bE = aU
		bF = aV
		bG = aW
		bH = aX
		bI = aY
		bJ = aZ
		bK = a0
		bL = a1
		bM = a2
		bN = a3
		bO = a4
		bP = a5
		bQ = a6
		bR = a7
		bS = a8
		bT = a9
		bU = ba
		bV = bb
		bW = bc
		goto b
	}
	ab = d
	ac = yp
	goto a
MW:
	bK3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bK3 == 0 {
		ab = d
		ac = yp
		goto a
	}
	goto MX
Mt:
	aFQ = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aFQ == 0 {
		ab = d
		ac = iK
		goto a
	}
	bK8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(iL) <= uint32(bK8) {
		goto MY
	}
MZ:
	aFR = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aFR
	if aFQ != aFR {
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = aH
		br = aI
		bs = ax
		bt = aJ
		bu = aK
		bv = aL
		bw = aM
		bx = aN
		by = aO
		bz = aP
		bA = aQ
		bB = aR
		bC = aS
		bD = aT
		bE = aU
		bF = aV
		bG = aW
		bH = aX
		bI = aY
		bJ = aZ
		bK = a0
		bL = a1
		bM = a2
		bN = a3
		bO = a4
		bP = a5
		bQ = a6
		bR = a7
		bS = a8
		bT = a9
		bU = ba
		bV = bb
		bW = bc
		goto b
	}
	ab = d
	ac = iK
	goto a
MY:
	bK9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bK9 == 0 {
		ab = d
		ac = iK
		goto a
	}
	goto MZ
MB:
	bLI = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bLJ = int32(*(*uint8)(unsafe.Add(a, uint32(bLI+iU))))
	if bLJ&16 != 0 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
MA:
	bLG = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bLH = int32(*(*uint8)(unsafe.Add(a, uint32(bLG+iU))))
	if bLH&16 == 0 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
Mz:
	bLE = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bLF = int32(*(*uint8)(unsafe.Add(a, uint32(bLE+iU))))
	if bLF&1 != 0 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
My:
	bLC = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bLD = int32(*(*uint8)(unsafe.Add(a, uint32(bLC+iU))))
	if bLD&1 == 0 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
Mx:
	bLA = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bLB = int32(*(*uint8)(unsafe.Add(a, uint32(bLA+iU))))
	if bLB&8 != 0 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
Mw:
	bLy = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bLz = int32(*(*uint8)(unsafe.Add(a, uint32(bLy+iU))))
	if bLz&8 == 0 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
MG:
	if base.B2i32(iU == 133)|base.B2i32(uint32(iU-10) < 4) != 0 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
MF:
	if uint32(iU-10) < 4 {
		ab = d
		ac = iK
		goto a
	}
	if iU != 133 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
ME:
	if base.B2i32(iU == 9)|base.B2i32(iU == 32)|base.B2i32(iU == 160) != 0 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
MD:
	if base.B2i32(iU == 9)|base.B2i32(iU == 32) != 0 {
		ab = d
		ac = iK
		goto a
	}
	if iU != 160 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
MC:
	switch iU - 10 {
	case 0:
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	case 1, 2:
		goto M0
	case 3:
		goto M1
	default:
	}
	if iU != 133 {
		ab = d
		ac = iK
		goto a
	}
M0:
	bLx = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+62)))
	if bLx != 2 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	ab = d
	ac = iK
	goto a
gw:
	aGb = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aGb == 0 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	bLr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(aGa) < uint32(bLr) {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	bLs = *(*int32)(unsafe.Add(a, uint32(aw)+140))
	if bLs != 0 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	bLt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if bLt != 2 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	bLu = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+148)))
	if bLu != aF9&255 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	aGc = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aGc
	if aGb != aGc {
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = aH
		br = aI
		bs = ax
		bt = aJ
		bu = aK
		bv = aL
		bw = aM
		bx = aN
		by = aO
		bz = aP
		bA = aQ
		bB = aR
		bC = aS
		bD = aT
		bE = aU
		bF = aV
		bG = aW
		bH = aX
		bI = aY
		bJ = aZ
		bK = a0
		bL = a1
		bM = a2
		bN = a3
		bO = a4
		bP = a5
		bQ = a6
		bR = a7
		bS = a8
		bT = a9
		bU = ba
		bV = bb
		bW = bc
		goto b
	}
	ht = az
	hu = b2
	hv = aA
	hw = aB
	hx = aC
	hy = aD
	hz = aE
	hp = d
	hA = aw
	hB = bd
	hC = be
	hD = bf
	hE = bg
	hF = bh
	hG = aF
	hH = bY
	hI = aG
	hJ = aH
	hK = b1
	hL = aI
	hM = b3
	hN = bZ
	hO = ax
	hP = aJ
	hQ = aK
	hR = b0
	hS = aL
	hT = aM
	hU = aN
	hV = aO
	hW = b4
	hX = aP
	hY = aQ
	hZ = aR
	h0 = aS
	h1 = aT
	h2 = aU
	h3 = aV
	h4 = aW
	h5 = aX
	h6 = b5
	h7 = aY
	h8 = aZ
	h9 = cd
	ia = ce
	ib = a0
	ic = a1
	id = a2
	ie = a3
	ig = a4
	ih = b6
	ii = b7
	ij = b8
	ik = b9
	il = a5
	im = a6
	in = a7
	io = a8
	ip = a9
	iq = ba
	ir = bb
	is = bc
	it = ca
	iu = cb
	iv = cc
	goto q
M2:
	aF7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if uint32(DP-aF7) < uint32(iL) {
		goto gx
	}
	bLm = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	bLn = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+148)))
	if bLm != bLn {
		goto gx
	}
	if aF7 == 1 {
		ab = d
		ac = iK
		goto a
	}
	bLo = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	bLp = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+149)))
	if bLo == bLp {
		ab = d
		ac = iK
		goto a
	}
gx:
	aF8 = iL + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aF8
	bLq = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	aF9 = bLq
	aGa = aF8
	goto gw
Mu:
	aFT = *(*int32)(unsafe.Add(a, uint32(aw)+140))
	if aFT == 0 {
		goto M2
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	if base.B2i32(bZ == 0)|base.B2i32(uint32(oe) < 192) != 0 {
		pJ = oe
		goto b7
	}
	bLa = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	yq = bLa & 63
	if oe&32 == 0 {
		goto M3
	}
	if oe&16 == 0 {
		goto M4
	}
	if oe&8 == 0 {
		goto M5
	}
	bLe = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+4)))
	Qo = 63
	aFV = bLe & Qo
	bLf = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+3)))
	aFW = bLf & Qo
	bLg = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+2)))
	aFX = bLg & Qo
	if oe&4 == 0 {
		goto M6
	}
	bLh = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+5)))
	pJ = bLh&63 | (oe<<30&1073741824 | yq<<24 | aFX<<18 | aFW<<12 | aFV<<6)
b7:
	if aFT == 2 {
		goto M7
	}
	aF0 = 1
	switch pJ - 10 {
	case 0, 1, 2:
		qy = aF0
		goto aa
	case 3:
		goto M8
	default:
	}
	if uint32(pJ-8232) < 2 {
		goto M9
	}
	if pJ == 133 {
		goto Na
	}
	aF4 = 0
Nb:
	if aF4 != 0 {
		ab = d
		ac = iK
		goto a
	}
	bLk = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bLl = *(*int32)(unsafe.Add(a, uint32(d)+56))
	yr = bLl
	aF5 = bLk
	goto Mv
M3:
	pJ = oe<<6&1984 | yq
	goto b7
M4:
	bLb = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+2)))
	pJ = bLb&63 | (oe<<12&61440 | yq<<6)
	goto b7
M5:
	bLc = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+3)))
	aFU = 63
	bLd = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+2)))
	pJ = bLc&aFU | (oe<<18&1835008 | yq<<12 | bLd&aFU<<6)
	goto b7
M6:
	pJ = oe<<24&50331648 | yq<<18 | aFX<<12 | aFW<<6 | aFV
	goto b7
gy:
	aF4 = aF3
	goto Nb
aa:
	*(*int32)(unsafe.Add(a, uint32(b1))) = qy
	aF3 = 1
	goto gy
M7:
	aFY = 1
	switch pJ - 10 {
	case 0:
		qy = aFY
		goto aa
	default:
		aF3 = 0
		goto gy
	case 3:
	}
	if uint32(DP-1) <= uint32(iL) {
		qy = aFY
		goto aa
	}
	bLi = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	if bLi == 10 {
		goto Nc
	}
	aFZ = 1
Nd:
	qy = aFZ
	goto aa
Nc:
	aFZ = 2
	goto Nd
M9:
	qy = 3
	goto aa
Na:
	if bZ != 0 {
		goto Ne
	}
	aF2 = 1
Nf:
	qy = aF2
	goto aa
M8:
	if uint32(DP-1) <= uint32(iL) {
		qy = aF0
		goto aa
	}
	bLj = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+1)))
	if bLj == 10 {
		goto Ng
	}
	aF1 = 1
Nh:
	qy = aF1
	goto aa
Ng:
	aF1 = 2
	goto Nh
Ne:
	aF2 = 2
	goto Nf
M1:
	aGd = yr + 1
	bLv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bLv) <= uint32(aGd) {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	bLw = int32(*(*uint8)(unsafe.Add(a, uint32(aGd))))
	if bLw != 10 {
		ht = az
		hu = b2
		hv = aA
		hw = aB
		hx = aC
		hy = aD
		hz = aE
		hp = d
		hA = aw
		hB = bd
		hC = be
		hD = bf
		hE = bg
		hF = bh
		hG = aF
		hH = bY
		hI = aG
		hJ = aH
		hK = b1
		hL = aI
		hM = b3
		hN = bZ
		hO = ax
		hP = aJ
		hQ = aK
		hR = b0
		hS = aL
		hT = aM
		hU = aN
		hV = aO
		hW = b4
		hX = aP
		hY = aQ
		hZ = aR
		h0 = aS
		h1 = aT
		h2 = aU
		h3 = aV
		h4 = aW
		h5 = aX
		h6 = b5
		h7 = aY
		h8 = aZ
		h9 = cd
		ia = ce
		ib = a0
		ic = a1
		id = a2
		ie = a3
		ig = a4
		ih = b6
		ii = b7
		ij = b8
		ik = b9
		il = a5
		im = a6
		in = a7
		io = a8
		ip = a9
		iq = ba
		ir = bb
		is = bc
		it = ca
		iu = cb
		iv = cc
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = yr + 2
	ht = az
	hu = b2
	hv = aA
	hw = aB
	hx = aC
	hy = aD
	hz = aE
	hp = d
	hA = aw
	hB = bd
	hC = be
	hD = bf
	hE = bg
	hF = bh
	hG = aF
	hH = bY
	hI = aG
	hJ = aH
	hK = b1
	hL = aI
	hM = b3
	hN = bZ
	hO = ax
	hP = aJ
	hQ = aK
	hR = b0
	hS = aL
	hT = aM
	hU = aN
	hV = aO
	hW = b4
	hX = aP
	hY = aQ
	hZ = aR
	h0 = aS
	h1 = aT
	h2 = aU
	h3 = aV
	h4 = aW
	h5 = aX
	h6 = b5
	h7 = aY
	h8 = aZ
	h9 = cd
	ia = ce
	ib = a0
	ic = a1
	id = a2
	ie = a3
	ig = a4
	ih = b6
	ii = b7
	ij = b8
	ik = b9
	il = a5
	im = a6
	in = a7
	io = a8
	ip = a9
	iq = ba
	ir = bb
	is = bc
	it = ca
	iu = cb
	iv = cc
	goto q
Ms:
	if 0 < aGg {
		goto Ni
	}
	aGi = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bLR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(aGi) < uint32(bLR) {
		ab = d
		ac = ys
		goto a
	}
	aGj = aGi
Nj:
	aGk = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aGk == 0 {
		ab = d
		ac = ys
		goto a
	}
	bLS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(aGj) <= uint32(bLS) {
		goto Nk
	}
Nl:
	aGl = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aGl
	if aGk == aGl {
		ab = d
		ac = ys
		goto a
	}
	gA = az
	gB = aA
	gC = aB
	gD = aC
	gE = aD
	gF = aE
	gG = aF
	gH = aG
	gI = aH
	gJ = aI
	gK = ax
	gL = aJ
	gM = aK
	gN = aL
	gO = aM
	gP = aN
	gQ = aO
	gR = aP
	gS = aQ
	gT = aR
	gU = aS
	gV = aT
	gW = aU
	gX = aV
	gY = aW
	gZ = aX
	g0 = aY
	g1 = aZ
	g2 = a0
	g3 = a1
	g4 = a2
	g5 = a3
	g6 = a4
	g7 = a5
	g8 = a6
	g9 = a7
	ha = a8
	hb = a9
	hc = ba
	hd = bb
	he = bc
	goto o
Ni:
	aGh = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aGh
	aGj = aGh
	goto Nj
Nk:
	bLT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bLT == 0 {
		ab = d
		ac = ys
		goto a
	}
	goto Nl
Mq:
	bL7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bL8 = *(*int32)(unsafe.Add(a, uint32(aw)+120))
	if bL7^bL8 != 262144 {
		ab = d
		ac = bX
		goto a
	}
	Qr = 0
	if bX != -993 {
		ab = d
		ac = Qr
		goto a
	}
	bL9 = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if uint32(yt) <= uint32(bL9) {
		ab = d
		ac = Qr
		goto a
	}
	bMa = int32(*(*uint8)(unsafe.Add(a, uint32(DR))))
	if bMa == 120 {
		goto gv
	}
	bMb = int32(*(*uint8)(unsafe.Add(a, uint32(yt))))
	if bMb == 120 {
		goto gv
	}
	ab = d
	ac = Qr
	goto a
Ml:
	aGv = 0
	goto Mo
Mm:
	aGu = 1
	goto Mn
n3:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bSm = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Ek = bSm - 1
Nm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Ek
	yO = Ek - 1
	aKk = int32(*(*int8)(unsafe.Add(a, uint32(Ek))))
	if aKk < -64 {
		Ek = yO
		goto Nm
	}
	aKl = yO + 1
	bSn = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(bSn != 17)|base.B2i32(aKk != 10) != 0 {
		goto dB
	}
	bSo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aKl) <= uint32(bSo) {
		goto dB
	}
	bSp = int32(*(*uint8)(unsafe.Add(a, uint32(yO))))
	if bSp != 13 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = yO
	FM = az
	FN = b2
	FO = aA
	FP = aB
	FQ = aC
	FR = aD
	FS = aE
	we = d
	V2 = yO
	V3 = fm
	FT = aw
	FU = bd
	FV = be
	FW = bf
	FX = bg
	FY = bh
	FZ = aF
	F0 = bY
	F1 = aG
	F2 = aH
	F3 = b1
	F4 = aI
	F5 = b3
	F6 = bZ
	F7 = ax
	V4 = fl
	F8 = aJ
	F9 = aK
	Ga = b0
	Gb = aL
	Gc = aM
	Gd = aN
	Ge = aO
	Gf = b4
	Gg = aP
	Gh = aQ
	Gi = aR
	Gj = aS
	Gk = aT
	Gl = aU
	Gm = aV
	Gn = aW
	Go = aX
	Gp = b5
	Gq = aY
	Gr = aZ
	Gs = cd
	Gt = ce
	Gu = a0
	Gv = a1
	Gw = a2
	Gx = a3
	Gy = a4
	Gz = b6
	GA = b7
	GB = b8
	GC = b9
	GD = a5
	GE = a6
	GF = a7
	GG = a8
	GH = a9
	GI = ba
	GJ = bb
	GK = bc
	GL = ca
	GM = cb
	GN = cc
	goto dA
n2:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aKf = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Rd = aKf - 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Rd
	if bY == 0 {
		goto L9
	}
	lw = aKf + 4
Nn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r7 = lw - 5
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(r7))))
	if lx&192 == 128 {
		goto No
	}
	if uint32(lx) < 192 {
		r9 = r7
		qB = lx
		goto ae
	}
	bSe = int32(*(*uint8)(unsafe.Add(a, uint32(lw-4))))
	yN = bSe & 63
	if lx&32 == 0 {
		goto Np
	}
	if lx&16 == 0 {
		goto Nq
	}
	if lx&8 == 0 {
		goto Nr
	}
	bSi = int32(*(*uint8)(unsafe.Add(a, uint32(lw-1))))
	Re = 63
	aKh = bSi & Re
	bSj = int32(*(*uint8)(unsafe.Add(a, uint32(lw-2))))
	aKi = bSj & Re
	bSk = int32(*(*uint8)(unsafe.Add(a, uint32(lw-3))))
	aKj = bSk & Re
	if lx&4 == 0 {
		goto Ns
	}
	bSl = int32(*(*uint8)(unsafe.Add(a, uint32(lw))))
	r9 = r7
	qB = bSl&63 | (lx<<30&1073741824 | yN<<24 | aKj<<18 | aKi<<12 | aKh<<6)
	goto ae
n4:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bSc = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Rc = bSc - 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Rc
	if bY == 0 {
		HR = az
		HS = b2
		HT = aA
		HU = aB
		HV = aC
		HW = aD
		HX = aE
		Wb = Rc
		wg = d
		Wc = fm
		HY = aw
		HZ = bd
		H0 = be
		H1 = bf
		H2 = bg
		H3 = bh
		H4 = aF
		H5 = bY
		H6 = aG
		H7 = aH
		H8 = b1
		H9 = aI
		Ia = b3
		Ib = bZ
		Ic = ax
		Wd = fl
		Id = aJ
		Ie = aK
		If = b0
		Ig = aL
		Ih = aM
		Ii = aN
		Ij = aO
		Ik = b4
		Il = aP
		Im = aQ
		In = aR
		Io = aS
		Ip = aT
		Iq = aU
		Ir = aV
		Is = aW
		It = aX
		Iu = b5
		Iv = aY
		Iw = aZ
		Ix = cd
		Iy = ce
		Iz = a0
		IA = a1
		IB = a2
		IC = a3
		ID = a4
		IE = b6
		IF = b7
		IG = b8
		IH = b9
		II = a5
		IJ = a6
		IK = a7
		IL = a8
		IM = a9
		IN = ba
		IO = bb
		IP = bc
		IQ = ca
		IR = cb
		IS = cc
		goto dy
	}
	Ej = Rc
Nt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bSd = int32(*(*int8)(unsafe.Add(a, uint32(Ej))))
	if -65 < bSd {
		HR = az
		HS = b2
		HT = aA
		HU = aB
		HV = aC
		HW = aD
		HX = aE
		Wb = Ej
		wg = d
		Wc = fm
		HY = aw
		HZ = bd
		H0 = be
		H1 = bf
		H2 = bg
		H3 = bh
		H4 = aF
		H5 = bY
		H6 = aG
		H7 = aH
		H8 = b1
		H9 = aI
		Ia = b3
		Ib = bZ
		Ic = ax
		Wd = fl
		Id = aJ
		Ie = aK
		If = b0
		Ig = aL
		Ih = aM
		Ii = aN
		Ij = aO
		Ik = b4
		Il = aP
		Im = aQ
		In = aR
		Io = aS
		Ip = aT
		Iq = aU
		Ir = aV
		Is = aW
		It = aX
		Iu = b5
		Iv = aY
		Iw = aZ
		Ix = cd
		Iy = ce
		Iz = a0
		IA = a1
		IB = a2
		IC = a3
		ID = a4
		IE = b6
		IF = b7
		IG = b8
		IH = b9
		II = a5
		IJ = a6
		IK = a7
		IL = a8
		IM = a9
		IN = ba
		IO = bb
		IP = bc
		IQ = ca
		IR = cb
		IS = cc
		goto dy
	}
	aKe = Ej - 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aKe
	Ej = aKe
	goto Nt
n1:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aJM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aJM + 1
	iC = 0
	bRq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bRq) <= uint32(aJM) {
		ab = d
		ac = iC
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Eh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(Eh) <= uint32(iD) {
		goto Nu
	}
	bRt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bRt != 12 {
		iV = iD
		goto dl
	}
	aJP = *(*int32)(unsafe.Add(a, uint32(aw)+140))
	if aJP != 0 {
		goto Nv
	}
	aJ1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if uint32(Eh-aJ1) < uint32(iD) {
		iV = iD
		goto dl
	}
	bRF = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	bRG = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+148)))
	if bRF != bRG {
		iV = iD
		goto dl
	}
	if aJ1 == 1 {
		ab = d
		ac = iC
		goto a
	}
	bRH = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+1)))
	bRI = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+149)))
	if bRH == bRI {
		ab = d
		ac = iC
		goto a
	}
	iV = iD
dl:
	Ra = iV + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Ra
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(iV))))
	if uint32(ox) < 192 {
		eC = ox
		pL = Ra
		goto b8
	}
	if ox&32 == 0 {
		goto Nw
	}
	bRK = int32(*(*uint8)(unsafe.Add(a, uint32(Ra))))
	Ei = bRK & 63
	if ox&16 == 0 {
		goto Nx
	}
	if ox&8 == 0 {
		goto Ny
	}
	bRO = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+4)))
	Rb = 63
	aJ6 = bRO & Rb
	bRP = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+3)))
	aJ7 = bRP & Rb
	bRQ = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+2)))
	aJ8 = bRQ & Rb
	if ox&4 == 0 {
		goto Nz
	}
	bRR = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+5)))
	aKa = 6
	aKb = iV + aKa
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aKb
	eC = bRR&63 | (ox<<30&1073741824 | Ei<<24 | aJ8<<18 | aJ7<<12 | aJ6<<(uint(aKa)%32))
	pL = aKb
b8:
	bRS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	switch bRS - 6 {
	case 0:
		goto NA
	case 1:
		goto NB
	case 2:
		goto NC
	case 3:
		goto ND
	case 4:
		goto NE
	case 5:
		goto NF
	case 6:
		goto NG
	case 7, 8:
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	default:
		eR = az
		eX = aA
		eY = aB
		eZ = aC
		e0 = aD
		fq = aE
		gu = -44
		eD = aF
		ez = aG
		eP = aH
		e1 = aI
		hf = ax
		e2 = aJ
		hg = aK
		e3 = aL
		e4 = aM
		gx = aN
		eS = aO
		eT = aP
		e5 = aQ
		e6 = aR
		eQ = aS
		eU = aT
		hh = aU
		hi = aV
		e7 = aW
		e8 = aX
		eV = aY
		e9 = aZ
		fa = a0
		eW = a1
		fb = a2
		fc = a3
		fd = a4
		fe = a5
		ff = a6
		fg = a7
		fh = a8
		fi = a9
		fj = ba
		fk = bb
		hj = bc
		goto p
	case 11:
		goto NH
	case 12:
		goto NI
	case 13:
		goto NJ
	case 14:
		goto NK
	case 15:
		goto NL
	}
n0:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aJc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aJc + 1
	Ee = 0
	bQG = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bQG) <= uint32(aJc) {
		ab = d
		ac = Ee
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bQH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bQH) <= uint32(j1) {
		goto NM
	}
	Q1 = j1 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Q1
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(ou) < 192) != 0 {
		tS = Q1
		r3 = ou
		goto b9
	}
	if ou&32 == 0 {
		goto NN
	}
	bQL = int32(*(*uint8)(unsafe.Add(a, uint32(Q1))))
	Ef = bQL & 63
	if ou&16 == 0 {
		goto NO
	}
	if ou&8 == 0 {
		goto NP
	}
	bQP = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+4)))
	Q2 = 63
	aJj = bQP & Q2
	bQQ = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+3)))
	aJk = bQQ & Q2
	bQR = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+2)))
	aJl = bQR & Q2
	if ou&4 == 0 {
		goto NQ
	}
	bQS = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+5)))
	aJn = 6
	aJo = j1 + aJn
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aJo
	tS = aJo
	r3 = bQS&63 | (ou<<30&1073741824 | Ef<<24 | aJl<<18 | aJk<<12 | aJj<<(uint(aJn)%32))
b9:
	bQT = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	bQU = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	aJp = base.I32_div_s(r3, int32(128))
	aJq = 1
	bQV = int32(*(*uint16)(unsafe.Add(a, uint32(aJp<<(uint(aJq)%32))+uint32(_consts[1]))))
	bQW = int32(*(*uint16)(unsafe.Add(a, uint32(bQV<<8+11004208+(r3-aJp<<7)<<(uint(aJq)%32)))))
	bQX = int32(*(*uint8)(unsafe.Add(a, uint32(bQW*12)+uint32(_consts[3]))))
	j2 = tS
	aJr = 0
	tT = bQX
NR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bQU) <= uint32(j2) {
		goto ef
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	if base.B2i32(bZ == 0)|base.B2i32(uint32(ov) < 192) != 0 {
		r4 = ov
		tU = 1
		goto ca
	}
	bQY = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+1)))
	yK = bQY & 63
	if ov&32 == 0 {
		goto NS
	}
	if ov&16 == 0 {
		goto NT
	}
	if ov&8 == 0 {
		goto NU
	}
	bQ2 = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+4)))
	Q3 = 63
	aJt = bQ2 & Q3
	bQ3 = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+3)))
	aJu = bQ3 & Q3
	bQ4 = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+2)))
	aJv = bQ4 & Q3
	if ov&4 == 0 {
		goto NV
	}
	bQ5 = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+5)))
	aJw = 6
	r4 = bQ5&63 | (ov<<30&1073741824 | yK<<24 | aJv<<18 | aJu<<12 | aJt<<(uint(aJw)%32))
	tU = aJw
ca:
	bQ6 = *(*int32)(unsafe.Add(a, uint32(tT<<2)+uint32(_consts[4])))
	bQ7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r4)>>6)&33554430)+uint32(_consts[1]))))
	Q4 = 1
	bQ8 = int32(*(*uint16)(unsafe.Add(a, uint32(bQ7<<8+11004208+r4&127<<(uint(Q4)%32)))))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ8*12)+uint32(_consts[3]))))
	aJx = 0
	if base.B2i32(int32(uint32(bQ6)>>(uint(r5)%32))&Q4 == aJx)|base.B2i32((base.B2i32(tT != 13)|base.B2i32(r5 != 14)|aJr)&Q4 == aJx) != 0 {
		goto ef
	}
	aJy = 11
	if base.B2i32(tT != aJy)|base.B2i32(r5 != aJy) == 0 {
		goto NW
	}
NX:
	Q8 = 14
	bRm = base.B2i32(tT == Q8)
	if tT == Q8 {
		goto NY
	}
	aJI = r5
NZ:
	if r5 != 3 {
		goto N0
	}
	aJJ = aJI
N1:
	j2 = j2 + tU
	aJr = bRm & base.B2i32(r5 == 13)
	tT = aJJ
	goto NR
n5:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aI1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aI1 + 1
	yJ = 0
	bQo = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bQo) <= uint32(aI1) {
		ab = d
		ac = yJ
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bQp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bQp) <= uint32(j0) {
		goto N2
	}
	aI4 = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aI4
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(j0))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(ot) < 192) != 0 {
		r2 = ot
		goto cb
	}
	if ot&32 == 0 {
		goto N3
	}
	bQt = int32(*(*uint8)(unsafe.Add(a, uint32(aI4))))
	Ed = bQt & 63
	if ot&16 == 0 {
		goto N4
	}
	if ot&8 == 0 {
		goto N5
	}
	bQx = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+4)))
	Q0 = 63
	aI6 = bQx & Q0
	bQy = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+3)))
	aI7 = bQy & Q0
	bQz = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+2)))
	aI8 = bQz & Q0
	if ot&4 == 0 {
		goto N6
	}
	bQA = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+5)))
	aI9 = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j0 + aI9
	r2 = bQA&63 | (ot<<30&1073741824 | Ed<<24 | aI8<<18 | aI7<<12 | aI6<<(uint(aI9)%32))
cb:
	bQB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r2)>>6)&33554430)+uint32(_consts[1]))))
	aJa = 1
	bQC = int32(*(*uint16)(unsafe.Add(a, uint32(bQB<<8+11004208+r2&127<<(uint(aJa)%32)))))
	bQD = int32(*(*uint16)(unsafe.Add(a, uint32(bQC*12)+uint32(_consts[31]))))
	aJb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bQE = *(*int32)(unsafe.Add(a, uint32(bQD&4095<<2+10968288+int32(uint32(aJb)>>3)&536870908)))
	bQF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if (int32(uint32(bQE)>>(uint(aJb)%32))^base.B2i32(bQF != 15))&aJa != 0 {
		ab = d
		ac = yJ
		goto a
	}
	aTl = az
	aTm = aA
	aTn = aB
	aTo = aC
	aTp = aD
	aTq = aE
	Xg = d
	aTr = b2
	aTs = aw
	aTt = bd
	aTu = be
	aTv = bf
	aTw = bg
	aTx = bh
	aTy = aF
	aTz = bY
	aTA = aG
	aTB = aH
	aTC = b1
	aTD = aI
	aTE = b3
	aTF = bZ
	aTG = ax
	aTH = aJ
	aTI = aK
	aTJ = b0
	aTK = aL
	aTL = aM
	aTM = aN
	aTN = aO
	aTO = b4
	aTP = aP
	aTQ = aQ
	aTR = aR
	aTS = aS
	aTT = aT
	aTU = aU
	aTV = aV
	aTW = aW
	aTX = aX
	aTY = b5
	aTZ = aY
	aT0 = aZ
	aT1 = cd
	aT2 = ce
	aT3 = a0
	aT4 = a1
	aT5 = a2
	aT6 = a3
	aT7 = a4
	aT8 = b6
	aT9 = b7
	aUa = b8
	aUb = b9
	aUc = a5
	aUd = a6
	aUe = a7
	aUf = a8
	aUg = a9
	aUh = ba
	aUi = bb
	aUj = bc
	aUk = ca
	aUl = cb
	aUm = cc
	goto fi
n6:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aIS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aIS + 1
	yI = 0
	bP6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bP6) <= uint32(aIS) {
		ab = d
		ac = yI
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bP7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bP7) <= uint32(jZ) {
		goto N7
	}
	aIV = jZ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aIV
	os = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(os) < 192) != 0 {
		r1 = os
		goto cc
	}
	if os&32 == 0 {
		goto N8
	}
	bQb = int32(*(*uint8)(unsafe.Add(a, uint32(aIV))))
	Ec = bQb & 63
	if os&16 == 0 {
		goto N9
	}
	if os&8 == 0 {
		goto Oa
	}
	bQf = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+4)))
	QZ = 63
	aIX = bQf & QZ
	bQg = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+3)))
	aIY = bQg & QZ
	bQh = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+2)))
	aIZ = bQh & QZ
	if os&4 == 0 {
		goto Ob
	}
	bQi = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+5)))
	aI0 = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jZ + aI0
	r1 = bQi&63 | (os<<30&1073741824 | Ec<<24 | aIZ<<18 | aIY<<12 | aIX<<(uint(aI0)%32))
cc:
	bQj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bQk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r1)>>6)&33554430)+uint32(_consts[1]))))
	bQl = int32(*(*uint16)(unsafe.Add(a, uint32(bQk<<8+11004208+r1&127<<1))))
	bQm = int32(*(*uint16)(unsafe.Add(a, uint32(bQl*12)+uint32(_consts[22]))))
	bQn = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(bQj == int32(uint32(bQm)>>11))^base.B2i32(bQn != 15) != 0 {
		ab = d
		ac = yI
		goto a
	}
	aUn = az
	aUo = aA
	aUp = aB
	aUq = aC
	aUr = aD
	aUs = aE
	Xh = d
	aUt = b2
	aUu = aw
	aUv = bd
	aUw = be
	aUx = bf
	aUy = bg
	aUz = bh
	aUA = aF
	aUB = bY
	aUC = aG
	aUD = aH
	aUE = b1
	aUF = aI
	aUG = b3
	aUH = bZ
	aUI = ax
	aUJ = aJ
	aUK = aK
	aUL = b0
	aUM = aL
	aUN = aM
	aUO = aN
	aUP = aO
	aUQ = b4
	aUR = aP
	aUS = aQ
	aUT = aR
	aUU = aS
	aUV = aT
	aUW = aU
	aUX = aV
	aUY = aW
	aUZ = aX
	aU0 = b5
	aU1 = aY
	aU2 = aZ
	aU3 = cd
	aU4 = ce
	aU5 = a0
	aU6 = a1
	aU7 = a2
	aU8 = a3
	aU9 = a4
	aVa = b6
	aVb = b7
	aVc = b8
	aVd = b9
	aVe = a5
	aVf = a6
	aVg = a7
	aVh = a8
	aVi = a9
	aVj = ba
	aVk = bb
	aVl = bc
	aVm = ca
	aVn = cb
	aVo = cc
	goto fh
nZ:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aIJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aIJ + 1
	yH = 0
	bPS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bPS) <= uint32(aIJ) {
		ab = d
		ac = yH
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bPT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bPT) <= uint32(jY) {
		goto Oc
	}
	aIM = jY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aIM
	or = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(or) < 192) != 0 {
		o3 = or
		goto cd
	}
	if or&32 == 0 {
		goto Od
	}
	bPX = int32(*(*uint8)(unsafe.Add(a, uint32(aIM))))
	Eb = bPX & 63
	if or&16 == 0 {
		goto Oe
	}
	if or&8 == 0 {
		goto Of
	}
	bP1 = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+4)))
	QY = 63
	aIO = bP1 & QY
	bP2 = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+3)))
	aIP = bP2 & QY
	bP3 = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+2)))
	aIQ = bP3 & QY
	if or&4 == 0 {
		goto Og
	}
	bP4 = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+5)))
	aIR = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jY + aIR
	o3 = bP4&63 | (or<<30&1073741824 | Eb<<24 | aIQ<<18 | aIP<<12 | aIO<<(uint(aIR)%32))
cd:
	bP5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(o3 == 36)|base.B2i32(o3 == 64)|(base.B2i32(o3 == 96)|base.B2i32(uint32(o3-160) < 55136))|base.B2i32(57343 < uint32(o3)) == base.B2i32(bP5 == 15) {
		ab = d
		ac = yH
		goto a
	}
	aVp = az
	aVq = aA
	aVr = aB
	aVs = aC
	aVt = aD
	aVu = aE
	Xi = d
	aVv = b2
	aVw = aw
	aVx = bd
	aVy = be
	aVz = bf
	aVA = bg
	aVB = bh
	aVC = aF
	aVD = bY
	aVE = aG
	aVF = aH
	aVG = b1
	aVH = aI
	aVI = b3
	aVJ = bZ
	aVK = ax
	aVL = aJ
	aVM = aK
	aVN = b0
	aVO = aL
	aVP = aM
	aVQ = aN
	aVR = aO
	aVS = b4
	aVT = aP
	aVU = aQ
	aVV = aR
	aVW = aS
	aVX = aT
	aVY = aU
	aVZ = aV
	aV0 = aW
	aV1 = aX
	aV2 = b5
	aV3 = aY
	aV4 = aZ
	aV5 = cd
	aV6 = ce
	aV7 = a0
	aV8 = a1
	aV9 = a2
	aWa = a3
	aWb = a4
	aWc = b6
	aWd = b7
	aWe = b8
	aWf = b9
	aWg = a5
	aWh = a6
	aWi = a7
	aWj = a8
	aWk = a9
	aWl = ba
	aWm = bb
	aWn = bc
	aWo = ca
	aWp = cb
	aWq = cc
	goto fg
nY:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aIz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aIz + 1
	tR = 0
	bPC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bPC) <= uint32(aIz) {
		ab = d
		ac = tR
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bPD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bPD) <= uint32(jX) {
		goto Oh
	}
	aIC = jX + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aIC
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(jX))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(oq) < 192) != 0 {
		r0 = oq
		goto ce
	}
	if oq&32 == 0 {
		goto Oi
	}
	bPH = int32(*(*uint8)(unsafe.Add(a, uint32(aIC))))
	Ea = bPH & 63
	if oq&16 == 0 {
		goto Oj
	}
	if oq&8 == 0 {
		goto Ok
	}
	bPL = int32(*(*uint8)(unsafe.Add(a, uint32(jX)+4)))
	QW = 63
	aIE = bPL & QW
	bPM = int32(*(*uint8)(unsafe.Add(a, uint32(jX)+3)))
	aIF = bPM & QW
	bPN = int32(*(*uint8)(unsafe.Add(a, uint32(jX)+2)))
	aIG = bPN & QW
	if oq&4 == 0 {
		goto Ol
	}
	bPO = int32(*(*uint8)(unsafe.Add(a, uint32(jX)+5)))
	aIH = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jX + aIH
	r0 = bPO&63 | (oq<<30&1073741824 | Ea<<24 | aIG<<18 | aIF<<12 | aIE<<(uint(aIH)%32))
ce:
	bPP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	QX = bPP<<2 + 10966784
Om:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aII = *(*int32)(unsafe.Add(a, uint32(QX)))
	if uint32(r0) < uint32(aII) {
		goto On
	}
	if r0 != aII {
		QX = QX + 4
		goto Om
	}
	bPR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bPR == 15 {
		ab = d
		ac = tR
		goto a
	}
Oo:
	aWr = az
	aWs = aA
	aWt = aB
	aWu = aC
	aWv = aD
	aWw = aE
	Xj = d
	aWx = b2
	aWy = aw
	aWz = bd
	aWA = be
	aWB = bf
	aWC = bg
	aWD = bh
	aWE = aF
	aWF = bY
	aWG = aG
	aWH = aH
	aWI = b1
	aWJ = aI
	aWK = b3
	aWL = bZ
	aWM = ax
	aWN = aJ
	aWO = aK
	aWP = b0
	aWQ = aL
	aWR = aM
	aWS = aN
	aWT = aO
	aWU = b4
	aWV = aP
	aWW = aQ
	aWX = aR
	aWY = aS
	aWZ = aT
	aW0 = aU
	aW1 = aV
	aW2 = aW
	aW3 = aX
	aW4 = b5
	aW5 = aY
	aW6 = aZ
	aW7 = cd
	aW8 = ce
	aW9 = a0
	aXa = a1
	aXb = a2
	aXc = a3
	aXd = a4
	aXe = b6
	aXf = b7
	aXg = b8
	aXh = b9
	aXi = a5
	aXj = a6
	aXk = a7
	aXl = a8
	aXm = a9
	aXn = ba
	aXo = bb
	aXp = bc
	aXq = ca
	aXr = cb
	aXs = cc
	goto ff
nX:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aIo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aIo + 1
	yG = 0
	bPl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bPl) <= uint32(aIo) {
		ab = d
		ac = yG
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bPm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bPm) <= uint32(jW) {
		goto Op
	}
	aIr = jW + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aIr
	op = int32(*(*uint8)(unsafe.Add(a, uint32(jW))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(op) < 192) != 0 {
		rZ = op
		goto cf
	}
	if op&32 == 0 {
		goto Oq
	}
	bPq = int32(*(*uint8)(unsafe.Add(a, uint32(aIr))))
	D9 = bPq & 63
	if op&16 == 0 {
		goto Or
	}
	if op&8 == 0 {
		goto Os
	}
	bPu = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+4)))
	QU = 63
	aIt = bPu & QU
	bPv = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+3)))
	aIu = bPv & QU
	bPw = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+2)))
	aIv = bPw & QU
	if op&4 == 0 {
		goto Ot
	}
	bPx = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+5)))
	aIw = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jW + aIw
	rZ = bPx&63 | (op<<30&1073741824 | D9<<24 | aIv<<18 | aIu<<12 | aIt<<(uint(aIw)%32))
cf:
	bPy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rZ)>>6)&33554430)+uint32(_consts[1]))))
	aIx = 1
	bPz = int32(*(*uint16)(unsafe.Add(a, uint32(bPy<<8+11004208+rZ&127<<(uint(aIx)%32)))))
	aIy = 12
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(bPz*aIy)+uint32(_consts[19]))))
	bPA = *(*int32)(unsafe.Add(a, uint32(QV<<2)+uint32(_consts[20])))
	bPB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(QV == 16)|(base.B2i32(QV == aIy)|base.B2i32(bPA&-3 == aIx))^base.B2i32(bPB != 15) != 0 {
		ab = d
		ac = yG
		goto a
	}
	aXt = az
	aXu = aA
	aXv = aB
	aXw = aC
	aXx = aD
	aXy = aE
	Xk = d
	aXz = b2
	aXA = aw
	aXB = bd
	aXC = be
	aXD = bf
	aXE = bg
	aXF = bh
	aXG = aF
	aXH = bY
	aXI = aG
	aXJ = aH
	aXK = b1
	aXL = aI
	aXM = b3
	aXN = bZ
	aXO = ax
	aXP = aJ
	aXQ = aK
	aXR = b0
	aXS = aL
	aXT = aM
	aXU = aN
	aXV = aO
	aXW = b4
	aXX = aP
	aXY = aQ
	aXZ = aR
	aX0 = aS
	aX1 = aT
	aX2 = aU
	aX3 = aV
	aX4 = aW
	aX5 = aX
	aX6 = b5
	aX7 = aY
	aX8 = aZ
	aX9 = cd
	aYa = ce
	aYb = a0
	aYc = a1
	aYd = a2
	aYe = a3
	aYf = a4
	aYg = b6
	aYh = b7
	aYi = b8
	aYj = b9
	aYk = a5
	aYl = a6
	aYm = a7
	aYn = a8
	aYo = a9
	aYp = ba
	aYq = bb
	aYr = bc
	aYs = ca
	aYt = cb
	aYu = cc
	goto fe
nW:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aIe = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aIe + 1
	tQ = 0
	bO8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bO8) <= uint32(aIe) {
		ab = d
		ac = tQ
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bO9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bO9) <= uint32(jV) {
		goto Ou
	}
	aIh = jV + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aIh
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(jV))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(oo) < 192) != 0 {
		kh = oo
		goto cg
	}
	if oo&32 == 0 {
		goto Ov
	}
	bPd = int32(*(*uint8)(unsafe.Add(a, uint32(aIh))))
	D8 = bPd & 63
	if oo&16 == 0 {
		goto Ow
	}
	if oo&8 == 0 {
		goto Ox
	}
	bPh = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+4)))
	QT = 63
	aIj = bPh & QT
	bPi = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+3)))
	aIk = bPi & QT
	bPj = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+2)))
	aIl = bPj & QT
	if oo&4 == 0 {
		goto Oy
	}
	bPk = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+5)))
	aIm = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jV + aIm
	kh = bPk&63 | (oo<<30&1073741824 | D8<<24 | aIl<<18 | aIk<<12 | aIj<<(uint(aIm)%32))
cg:
	if uint32(kh+-8192) < 11 {
		goto dk
	}
	aIn = kh - 9
	if uint32(aIn) <= 23 {
		goto Md
	}
	goto gs
nV:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aH4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aH4 + 1
	yF = 0
	bOQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bOQ) <= uint32(aH4) {
		ab = d
		ac = yF
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bOR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bOR) <= uint32(jU) {
		goto Oz
	}
	aH7 = jU + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aH7
	on = int32(*(*uint8)(unsafe.Add(a, uint32(jU))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(on) < 192) != 0 {
		rY = on
		goto ch
	}
	if on&32 == 0 {
		goto OA
	}
	bOV = int32(*(*uint8)(unsafe.Add(a, uint32(aH7))))
	D7 = bOV & 63
	if on&16 == 0 {
		goto OB
	}
	if on&8 == 0 {
		goto OC
	}
	bOZ = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+4)))
	QS = 63
	aH9 = bOZ & QS
	bO0 = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+3)))
	aIa = bO0 & QS
	bO1 = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+2)))
	aIb = bO1 & QS
	if on&4 == 0 {
		goto OD
	}
	bO2 = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+5)))
	aIc = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jU + aIc
	rY = bO2&63 | (on<<30&1073741824 | D7<<24 | aIb<<18 | aIa<<12 | aH9<<(uint(aIc)%32))
ch:
	bO3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rY)>>6)&33554430)+uint32(_consts[1]))))
	aId = 1
	bO4 = int32(*(*uint16)(unsafe.Add(a, uint32(bO3<<8+11004208+rY&127<<(uint(aId)%32)))))
	bO5 = int32(*(*uint8)(unsafe.Add(a, uint32(bO4*12)+uint32(_consts[19]))))
	bO6 = *(*int32)(unsafe.Add(a, uint32(bO5<<2)+uint32(_consts[20])))
	bO7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(bO6&-3 == aId)^base.B2i32(bO7 != 15) != 0 {
		ab = d
		ac = yF
		goto a
	}
	aZx = az
	aZy = aA
	aZz = aB
	aZA = aC
	aZB = aD
	aZC = aE
	Xm = d
	aZD = b2
	aZE = aw
	aZF = bd
	aZG = be
	aZH = bf
	aZI = bg
	aZJ = bh
	aZK = aF
	aZL = bY
	aZM = aG
	aZN = aH
	aZO = b1
	aZP = aI
	aZQ = b3
	aZR = bZ
	aZS = ax
	aZT = aJ
	aZU = aK
	aZV = b0
	aZW = aL
	aZX = aM
	aZY = aN
	aZZ = aO
	aZ0 = b4
	aZ1 = aP
	aZ2 = aQ
	aZ3 = aR
	aZ4 = aS
	aZ5 = aT
	aZ6 = aU
	aZ7 = aV
	aZ8 = aW
	aZ9 = aX
	a0a = b5
	a0b = aY
	a0c = aZ
	a0d = cd
	a0e = ce
	a0f = a0
	a0g = a1
	a0h = a2
	a0i = a3
	a0j = a4
	a0k = b6
	a0l = b7
	a0m = b8
	a0n = b9
	a0o = a5
	a0p = a6
	a0q = a7
	a0r = a8
	a0s = a9
	a0t = ba
	a0u = bb
	a0v = bc
	a0w = ca
	a0x = cb
	a0y = cc
	goto fb
n7:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aHT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aHT + 1
	yE = 0
	bOx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bOx) <= uint32(aHT) {
		ab = d
		ac = yE
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bOy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bOy) <= uint32(jT) {
		goto OE
	}
	aHW = jT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aHW
	om = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(om) < 192) != 0 {
		rX = om
		goto ci
	}
	if om&32 == 0 {
		goto OF
	}
	bOC = int32(*(*uint8)(unsafe.Add(a, uint32(aHW))))
	D6 = bOC & 63
	if om&16 == 0 {
		goto OG
	}
	if om&8 == 0 {
		goto OH
	}
	bOG = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+4)))
	QQ = 63
	aHY = bOG & QQ
	bOH = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+3)))
	aHZ = bOH & QQ
	bOI = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+2)))
	aH0 = bOI & QQ
	if om&4 == 0 {
		goto OI
	}
	bOJ = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+5)))
	aH1 = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jT + aH1
	rX = bOJ&63 | (om<<30&1073741824 | D6<<24 | aH0<<18 | aHZ<<12 | aHY<<(uint(aH1)%32))
ci:
	QR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bOK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rX)>>6)&33554430)+uint32(_consts[1]))))
	bOL = int32(*(*uint16)(unsafe.Add(a, uint32(bOK<<8+11004208+rX&127<<1))))
	aH2 = bOL * 12
	bOM = int32(*(*uint8)(unsafe.Add(a, uint32(aH2)+uint32(_consts[21]))))
	if QR != bOM {
		goto OJ
	}
	aH3 = 1
OK:
	bOP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aH3 == base.B2i32(bOP == 15) {
		ab = d
		ac = yE
		goto a
	}
	a0z = az
	a0A = aA
	a0B = aB
	a0C = aC
	a0D = aD
	a0E = aE
	Xn = d
	a0F = b2
	a0G = aw
	a0H = bd
	a0I = be
	a0J = bf
	a0K = bg
	a0L = bh
	a0M = aF
	a0N = bY
	a0O = aG
	a0P = aH
	a0Q = b1
	a0R = aI
	a0S = b3
	a0T = bZ
	a0U = ax
	a0V = aJ
	a0W = aK
	a0X = b0
	a0Y = aL
	a0Z = aM
	a00 = aN
	a01 = aO
	a02 = b4
	a03 = aP
	a04 = aQ
	a05 = aR
	a06 = aS
	a07 = aT
	a08 = aU
	a09 = aV
	a1a = aW
	a1b = aX
	a1c = b5
	a1d = aY
	a1e = aZ
	a1f = cd
	a1g = ce
	a1h = a0
	a1i = a1
	a1j = a2
	a1k = a3
	a1l = a4
	a1m = b6
	a1n = b7
	a1o = b8
	a1p = b9
	a1q = a5
	a1r = a6
	a1s = a7
	a1t = a8
	a1u = a9
	a1v = ba
	a1w = bb
	a1x = bc
	a1y = ca
	a1z = cb
	a1A = cc
	goto fa
nU:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aHK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aHK + 1
	yD = 0
	bOf = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bOf) <= uint32(aHK) {
		ab = d
		ac = yD
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bOg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bOg) <= uint32(jS) {
		goto OL
	}
	aHN = jS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aHN
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(ol) < 192) != 0 {
		rW = ol
		goto cj
	}
	if ol&32 == 0 {
		goto OM
	}
	bOk = int32(*(*uint8)(unsafe.Add(a, uint32(aHN))))
	D5 = bOk & 63
	if ol&16 == 0 {
		goto ON
	}
	if ol&8 == 0 {
		goto OO
	}
	bOo = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+4)))
	QP = 63
	aHP = bOo & QP
	bOp = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+3)))
	aHQ = bOp & QP
	bOq = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+2)))
	aHR = bOq & QP
	if ol&4 == 0 {
		goto OP
	}
	bOr = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+5)))
	aHS = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jS + aHS
	rW = bOr&63 | (ol<<30&1073741824 | D5<<24 | aHR<<18 | aHQ<<12 | aHP<<(uint(aHS)%32))
cj:
	bOs = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bOt = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rW)>>6)&33554430)+uint32(_consts[1]))))
	bOu = int32(*(*uint16)(unsafe.Add(a, uint32(bOt<<8+11004208+rW&127<<1))))
	bOv = int32(*(*uint8)(unsafe.Add(a, uint32(bOu*12)+uint32(_consts[21]))))
	bOw = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(bOs == bOv)^base.B2i32(bOw != 15) != 0 {
		ab = d
		ac = yD
		goto a
	}
	a1B = az
	a1C = aA
	a1D = aB
	a1E = aC
	a1F = aD
	a1G = aE
	Xo = d
	a1H = b2
	a1I = aw
	a1J = bd
	a1K = be
	a1L = bf
	a1M = bg
	a1N = bh
	a1O = aF
	a1P = bY
	a1Q = aG
	a1R = aH
	a1S = b1
	a1T = aI
	a1U = b3
	a1V = bZ
	a1W = ax
	a1X = aJ
	a1Y = aK
	a1Z = b0
	a10 = aL
	a11 = aM
	a12 = aN
	a13 = aO
	a14 = b4
	a15 = aP
	a16 = aQ
	a17 = aR
	a18 = aS
	a19 = aT
	a2a = aU
	a2b = aV
	a2c = aW
	a2d = aX
	a2e = b5
	a2f = aY
	a2g = aZ
	a2h = cd
	a2i = ce
	a2j = a0
	a2k = a1
	a2l = a2
	a2m = a3
	a2n = a4
	a2o = b6
	a2p = b7
	a2q = b8
	a2r = b9
	a2s = a5
	a2t = a6
	a2u = a7
	a2v = a8
	a2w = a9
	a2x = ba
	a2y = bb
	a2z = bc
	a2A = ca
	a2B = cb
	a2C = cc
	goto e9
nT:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aHB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aHB + 1
	yC = 0
	bNX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bNX) <= uint32(aHB) {
		ab = d
		ac = yC
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bNY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bNY) <= uint32(jR) {
		goto OQ
	}
	aHE = jR + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aHE
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(jR))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(ok) < 192) != 0 {
		rV = ok
		goto ck
	}
	if ok&32 == 0 {
		goto OR
	}
	bN2 = int32(*(*uint8)(unsafe.Add(a, uint32(aHE))))
	D4 = bN2 & 63
	if ok&16 == 0 {
		goto OS
	}
	if ok&8 == 0 {
		goto OT
	}
	bN6 = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+4)))
	QO = 63
	aHG = bN6 & QO
	bN7 = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+3)))
	aHH = bN7 & QO
	bN8 = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+2)))
	aHI = bN8 & QO
	if ok&4 == 0 {
		goto OU
	}
	bN9 = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+5)))
	aHJ = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jR + aHJ
	rV = bN9&63 | (ok<<30&1073741824 | D4<<24 | aHI<<18 | aHH<<12 | aHG<<(uint(aHJ)%32))
ck:
	bOa = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bOb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rV)>>6)&33554430)+uint32(_consts[1]))))
	bOc = int32(*(*uint16)(unsafe.Add(a, uint32(bOb<<8+11004208+rV&127<<1))))
	bOd = int32(*(*uint8)(unsafe.Add(a, uint32(bOc*12)+uint32(_consts[19]))))
	bOe = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(bOa == bOd)^base.B2i32(bOe != 15) != 0 {
		ab = d
		ac = yC
		goto a
	}
	a2D = az
	a2E = aA
	a2F = aB
	a2G = aC
	a2H = aD
	a2I = aE
	Xp = d
	a2J = b2
	a2K = aw
	a2L = bd
	a2M = be
	a2N = bf
	a2O = bg
	a2P = bh
	a2Q = aF
	a2R = bY
	a2S = aG
	a2T = aH
	a2U = b1
	a2V = aI
	a2W = b3
	a2X = bZ
	a2Y = ax
	a2Z = aJ
	a20 = aK
	a21 = b0
	a22 = aL
	a23 = aM
	a24 = aN
	a25 = aO
	a26 = b4
	a27 = aP
	a28 = aQ
	a29 = aR
	a3a = aS
	a3b = aT
	a3c = aU
	a3d = aV
	a3e = aW
	a3f = aX
	a3g = b5
	a3h = aY
	a3i = aZ
	a3j = cd
	a3k = ce
	a3l = a0
	a3m = a1
	a3n = a2
	a3o = a3
	a3p = a4
	a3q = b6
	a3r = b7
	a3s = b8
	a3t = b9
	a3u = a5
	a3v = a6
	a3w = a7
	a3x = a8
	a3y = a9
	a3z = ba
	a3A = bb
	a3B = bc
	a3C = ca
	a3D = cb
	a3E = cc
	goto e8
nS:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aHs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aHs + 1
	yB = 0
	bNE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bNE) <= uint32(aHs) {
		ab = d
		ac = yB
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bNF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bNF) <= uint32(jQ) {
		goto OV
	}
	aHv = jQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aHv
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(oj) < 192) != 0 {
		rU = oj
		goto cl
	}
	if oj&32 == 0 {
		goto OW
	}
	bNJ = int32(*(*uint8)(unsafe.Add(a, uint32(aHv))))
	D3 = bNJ & 63
	if oj&16 == 0 {
		goto OX
	}
	if oj&8 == 0 {
		goto OY
	}
	bNN = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+4)))
	QN = 63
	aHx = bNN & QN
	bNO = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+3)))
	aHy = bNO & QN
	bNP = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+2)))
	aHz = bNP & QN
	if oj&4 == 0 {
		goto OZ
	}
	bNQ = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+5)))
	aHA = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jQ + aHA
	rU = bNQ&63 | (oj<<30&1073741824 | D3<<24 | aHz<<18 | aHy<<12 | aHx<<(uint(aHA)%32))
cl:
	bNR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rU)>>6)&33554430)+uint32(_consts[1]))))
	bNS = int32(*(*uint16)(unsafe.Add(a, uint32(bNR<<8+11004208+rU&127<<1))))
	bNT = int32(*(*uint8)(unsafe.Add(a, uint32(bNS*12)+uint32(_consts[19]))))
	bNU = *(*int32)(unsafe.Add(a, uint32(bNT<<2)+uint32(_consts[20])))
	bNV = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bNW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if base.B2i32(bNU == bNV)^base.B2i32(bNW != 15) != 0 {
		ab = d
		ac = yB
		goto a
	}
	a3F = az
	a3G = aA
	a3H = aB
	a3I = aC
	a3J = aD
	a3K = aE
	Xq = d
	a3L = b2
	a3M = aw
	a3N = bd
	a3O = be
	a3P = bf
	a3Q = bg
	a3R = bh
	a3S = aF
	a3T = bY
	a3U = aG
	a3V = aH
	a3W = b1
	a3X = aI
	a3Y = b3
	a3Z = bZ
	a30 = ax
	a31 = aJ
	a32 = aK
	a33 = b0
	a34 = aL
	a35 = aM
	a36 = aN
	a37 = aO
	a38 = b4
	a39 = aP
	a4a = aQ
	a4b = aR
	a4c = aS
	a4d = aT
	a4e = aU
	a4f = aV
	a4g = aW
	a4h = aX
	a4i = b5
	a4j = aY
	a4k = aZ
	a4l = cd
	a4m = ce
	a4n = a0
	a4o = a1
	a4p = a2
	a4q = a3
	a4r = a4
	a4s = b6
	a4t = b7
	a4u = b8
	a4v = b9
	a4w = a5
	a4x = a6
	a4y = a7
	a4z = a8
	a4A = a9
	a4B = ba
	a4C = bb
	a4D = bc
	a4E = ca
	a4F = cb
	a4G = cc
	goto e7
nR:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aHg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aHg + 1
	yA = 0
	bNo = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bNo) <= uint32(aHg) {
		ab = d
		ac = yA
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bNp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bNp) <= uint32(jP) {
		goto O0
	}
	aHj = 1
	aHk = jP + aHj
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aHk
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(oi) < 192) != 0 {
		rT = oi
		goto cm
	}
	if oi&32 == 0 {
		goto O1
	}
	bNt = int32(*(*uint8)(unsafe.Add(a, uint32(aHk))))
	D2 = bNt & 63
	if oi&16 == 0 {
		goto O2
	}
	if oi&8 == 0 {
		goto O3
	}
	bNx = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+4)))
	QM = 63
	aHm = bNx & QM
	bNy = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+3)))
	aHn = bNy & QM
	bNz = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+2)))
	aHo = bNz & QM
	if oi&4 == 0 {
		goto O4
	}
	bNA = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+5)))
	aHp = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jP + aHp
	rT = bNA&63 | (oi<<30&1073741824 | D2<<24 | aHo<<18 | aHn<<12 | aHm<<(uint(aHp)%32))
cm:
	bNB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(rT)>>6)&33554430)+uint32(_consts[1]))))
	bNC = int32(*(*uint16)(unsafe.Add(a, uint32(bNB<<8+11004208+rT&127<<1))))
	aHq = int32(*(*uint8)(unsafe.Add(a, uint32(bNC*12)+uint32(_consts[19]))))
	switch aHq - 5 {
	case 0, 4:
		aHr = aHj
		goto O5
	default:
	}
	aHr = base.B2i32(aHq == 8)
O5:
	bND = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aHr == base.B2i32(bND == 15) {
		ab = d
		ac = yA
		goto a
	}
	a4H = az
	a4I = aA
	a4J = aB
	a4K = aC
	a4L = aD
	a4M = aE
	Xr = d
	a4N = b2
	a4O = aw
	a4P = bd
	a4Q = be
	a4R = bf
	a4S = bg
	a4T = bh
	a4U = aF
	a4V = bY
	a4W = aG
	a4X = aH
	a4Y = b1
	a4Z = aI
	a40 = b3
	a41 = bZ
	a42 = ax
	a43 = aJ
	a44 = aK
	a45 = b0
	a46 = aL
	a47 = aM
	a48 = aN
	a49 = aO
	a5a = b4
	a5b = aP
	a5c = aQ
	a5d = aR
	a5e = aS
	a5f = aT
	a5g = aU
	a5h = aV
	a5i = aW
	a5j = aX
	a5k = b5
	a5l = aY
	a5m = aZ
	a5n = cd
	a5o = ce
	a5p = a0
	a5q = a1
	a5r = a2
	a5s = a3
	a5t = a4
	a5u = b6
	a5v = b7
	a5w = b8
	a5x = b9
	a5y = a5
	a5z = a6
	a5A = a7
	a5B = a8
	a5C = a9
	a5D = ba
	a5E = bb
	a5F = bc
	a5G = ca
	a5H = cb
	a5I = cc
	goto e6
nQ:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aHc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aHc + 1
	yx = 0
	bNj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bNj) <= uint32(aHc) {
		ab = d
		ac = yx
		goto a
	}
	yy = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bNk = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bNk) <= uint32(yy) {
		goto O6
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = yy + 1
	if bY == 0 {
		goto gz
	}
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(yy))))
	if uint32(yz) < 192 {
		goto gz
	}
	if yz&32 == 0 {
		D1 = 2
		goto eg
	}
	if yz&16 == 0 {
		D1 = 3
		goto eg
	}
	if yz&8 == 0 {
		D1 = 4
		goto eg
	}
	if yz&4 != 0 {
		goto O7
	}
	aHf = 5
O8:
	D1 = aHf
eg:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = D1 + yy
gz:
	bNn = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bNn == 15 {
		ab = d
		ac = yx
		goto a
	}
	a5J = az
	a5K = aA
	a5L = aB
	a5M = aC
	a5N = aD
	a5O = aE
	Xs = d
	a5P = b2
	a5Q = aw
	a5R = bd
	a5S = be
	a5T = bf
	a5U = bg
	a5V = bh
	a5W = aF
	a5X = bY
	a5Y = aG
	a5Z = aH
	a50 = b1
	a51 = aI
	a52 = b3
	a53 = bZ
	a54 = ax
	a55 = aJ
	a56 = aK
	a57 = b0
	a58 = aL
	a59 = aM
	a6a = aN
	a6b = aO
	a6c = b4
	a6d = aP
	a6e = aQ
	a6f = aR
	a6g = aS
	a6h = aT
	a6i = aU
	a6j = aV
	a6k = aW
	a6l = aX
	a6m = b5
	a6n = aY
	a6o = aZ
	a6p = cd
	a6q = ce
	a6r = a0
	a6s = a1
	a6t = a2
	a6u = a3
	a6v = a4
	a6w = b6
	a6x = b7
	a6y = b8
	a6z = b9
	a6A = a5
	a6B = a6
	a6C = a7
	a6D = a8
	a6E = a9
	a6F = ba
	a6G = bb
	a6H = bc
	a6I = ca
	a6J = cb
	a6K = cc
	goto e5
nJ:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	QL = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = QL - 1
	bNh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(QL) <= uint32(bNh) {
		ab = d
		ac = 0
		goto a
	}
	D0 = QL - 2
O9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bNi = int32(*(*int8)(unsafe.Add(a, uint32(D0+1))))
	if -65 < bNi {
		goto Pa
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = D0
	D0 = D0 - 1
	goto O9
nI:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aG3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aG3 + 1
	tO = 0
	bM0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bM0) <= uint32(aG3) {
		ab = d
		ac = tO
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bM1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bM1) <= uint32(jO) {
		goto Pb
	}
	aG6 = jO + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aG6
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(jO))))
	if uint32(oh) < 192 {
		QK = oh
		goto gA
	}
	if oh&32 == 0 {
		goto Pc
	}
	bM5 = int32(*(*uint8)(unsafe.Add(a, uint32(aG6))))
	DZ = bM5 & 63
	if oh&16 == 0 {
		goto Pd
	}
	if oh&8 == 0 {
		goto Pe
	}
	bM9 = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+4)))
	QJ = 63
	aG8 = bM9 & QJ
	bNa = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+3)))
	aG9 = bNa & QJ
	bNb = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+2)))
	aHa = bNb & QJ
	if oh&4 == 0 {
		goto Pf
	}
	bNc = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+5)))
	aHb = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jO + aHb
	tP = bNc&63 | (oh<<30&1073741824 | DZ<<24 | aHa<<18 | aG9<<12 | aG8<<(uint(aHb)%32))
dm:
	if uint32(tP) < 256 {
		QK = tP
		goto gA
	}
	bNd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	if bNd != 110 {
		goto gB
	}
	ab = d
	ac = tO
	goto a
nP:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bMY = *(*int32)(unsafe.Add(a, uint32(d)+56))
	DY = bMY - 1
Pg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = DY
	bMZ = int32(*(*int8)(unsafe.Add(a, uint32(DY))))
	aG2 = DY - 1
	if bMZ < -64 {
		DY = aG2
		goto Pg
	}
	goto mC
nO:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aGT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aGT + 1
	yw = 0
	bMJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bMJ) <= uint32(aGT) {
		ab = d
		ac = yw
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bMK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bMK) <= uint32(jN) {
		goto Ph
	}
	aGW = jN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aGW
	og = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	if uint32(og) < 192 {
		tN = og
		goto cn
	}
	if og&32 == 0 {
		goto Pi
	}
	bMO = int32(*(*uint8)(unsafe.Add(a, uint32(aGW))))
	DX = bMO & 63
	if og&16 == 0 {
		goto Pj
	}
	if og&8 == 0 {
		goto Pk
	}
	bMS = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+4)))
	QI = 63
	aGY = bMS & QI
	bMT = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+3)))
	aGZ = bMT & QI
	bMU = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+2)))
	aG0 = bMU & QI
	if og&4 == 0 {
		goto Pl
	}
	bMV = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+5)))
	aG1 = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jN + aG1
	tN = bMV&63 | (og<<30&1073741824 | DX<<24 | aG0<<18 | aGZ<<12 | aGY<<(uint(aG1)%32))
cn:
	bMW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bMW == tN {
		ab = d
		ac = yw
		goto a
	}
	bMX = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = az
	dq = aA
	dr = aB
	ds = aC
	dl = aD
	dt = aE
	d7 = 0
	du = d
	d8 = bMX
	d9 = b2
	d4 = aw
	ea = bd
	eb = be
	ec = bf
	ed = bg
	ee = bh
	dv = aF
	ef = bY
	dw = aG
	dx = aH
	eg = b1
	dy = aI
	eh = b3
	ei = bZ
	dz = ax
	dA = aJ
	dB = aK
	ej = b0
	dC = aL
	dm = aM
	dD = aN
	dE = aO
	d5 = b4
	dF = aP
	dG = aQ
	dH = aR
	dI = aS
	dJ = aT
	dK = aU
	dL = aV
	dM = aW
	dN = aX
	dO = b5
	dP = aY
	dQ = aZ
	ek = cd
	el = ce
	dR = a0
	dS = a1
	dT = a2
	dU = a3
	dV = a4
	em = b6
	en = b7
	d6 = b8
	eo = b9
	dW = a5
	dX = a6
	dY = a7
	dZ = a8
	d0 = a9
	d1 = ba
	d2 = bb
	d3 = bc
	ep = ca
	eq = cb
	er = cc
	es = 206
	goto g
nN:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bMH = *(*int32)(unsafe.Add(a, uint32(d)+56))
	DW = bMH - 1
Pm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = DW
	bMI = int32(*(*int8)(unsafe.Add(a, uint32(DW))))
	aGS = DW - 1
	if bMI < -64 {
		DW = aGS
		goto Pm
	}
	goto mB
nM:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aGJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aGJ + 1
	tM = 0
	bMr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bMr) <= uint32(aGJ) {
		ab = d
		ac = tM
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bMs = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bMs) <= uint32(jM) {
		goto Pn
	}
	aGM = jM + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aGM
	of = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	if uint32(of) < 192 {
		rS = of
		goto co
	}
	if of&32 == 0 {
		goto Po
	}
	bMw = int32(*(*uint8)(unsafe.Add(a, uint32(aGM))))
	DV = bMw & 63
	if of&16 == 0 {
		goto Pp
	}
	if of&8 == 0 {
		goto Pq
	}
	bMA = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+4)))
	QH = 63
	aGO = bMA & QH
	bMB = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+3)))
	aGP = bMB & QH
	bMC = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+2)))
	aGQ = bMC & QH
	if of&4 == 0 {
		goto Pr
	}
	bMD = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+5)))
	aGR = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jM + aGR
	rS = bMD&63 | (of<<30&1073741824 | DV<<24 | aGQ<<18 | aGP<<12 | aGO<<(uint(aGR)%32))
co:
	bME = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bME == rS {
		ab = d
		ac = tM
		goto a
	}
	bMF = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bMF == rS {
		ab = d
		ac = tM
		goto a
	}
	bMG = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = az
	dq = aA
	dr = aB
	ds = aC
	dl = aD
	dt = aE
	d7 = 0
	du = d
	d8 = bMG
	d9 = b2
	d4 = aw
	ea = bd
	eb = be
	ec = bf
	ed = bg
	ee = bh
	dv = aF
	ef = bY
	dw = aG
	dx = aH
	eg = b1
	dy = aI
	eh = b3
	ei = bZ
	dz = ax
	dA = aJ
	dB = aK
	ej = b0
	dC = aL
	dm = aM
	dD = aN
	dE = aO
	d5 = b4
	dF = aP
	dG = aQ
	dH = aR
	dI = aS
	dJ = aT
	dK = aU
	dL = aV
	dM = aW
	dN = aX
	dO = b5
	dP = aY
	dQ = aZ
	ek = cd
	el = ce
	dR = a0
	dS = a1
	dT = a2
	dU = a3
	dV = a4
	em = b6
	en = b7
	d6 = b8
	eo = b9
	dW = a5
	dX = a6
	dY = a7
	dZ = a8
	d0 = a9
	d1 = ba
	d2 = bb
	d3 = bc
	ep = ca
	eq = cb
	er = cc
	es = 204
	goto g
nL:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	bMp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	DU = bMp - 1
Ps:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = DU
	bMq = int32(*(*int8)(unsafe.Add(a, uint32(DU))))
	aGI = DU - 1
	if bMq < -64 {
		DU = aGI
		goto Ps
	}
	goto mA
nK:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aGw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aGw + 1
	yu = 0
	bMl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bMl) <= uint32(aGw) {
		ab = d
		ac = yu
		goto a
	}
	rR = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Qw = *(*int32)(unsafe.Add(a, uint32(bd)))
	DT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(rR) <= uint32(Qw-DT) {
		goto Pt
	}
Pu:
	yv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aGB = 0
	if base.B2i32(yv == aGB)|base.B2i32(uint32(Qw-yv) < uint32(rR)) == aGB {
		goto Pv
	}
Pw:
	if uint32(rR) < uint32(Qw) {
		ab = d
		ac = yu
		goto a
	}
	aGG = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aGG == 0 {
		ab = d
		ac = yu
		goto a
	}
	bMn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(rR) <= uint32(bMn) {
		goto Px
	}
Py:
	aGH = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aGH
	if aGG == aGH {
		ab = d
		ac = yu
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
Pt:
	bMm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Qx = 0
	if DT == Qx {
		QB = Qx
		goto gC
	}
	Qy = rR
	Qz = bMm
	aGx = DT
Pz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aGy = int32(*(*uint8)(unsafe.Add(a, uint32(Qy))))
	aGz = int32(*(*uint8)(unsafe.Add(a, uint32(Qz))))
	if aGy == aGz {
		goto PA
	}
	QB = aGy - aGz
gC:
	if QB == 0 {
		bac = DT
		goto eT
	}
	goto Pu
PA:
	QA = 1
	aGA = aGx - QA
	if aGA != 0 {
		Qy = Qy + QA
		Qz = Qz + QA
		aGx = aGA
		goto Pz
	}
	QB = Qx
	goto gC
Pv:
	QC = 0
	if yv == QC {
		QG = QC
		goto gD
	}
	QD = rR
	QE = d + 50
	aGC = yv
PB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aGD = int32(*(*uint8)(unsafe.Add(a, uint32(QD))))
	aGE = int32(*(*uint8)(unsafe.Add(a, uint32(QE))))
	if aGD == aGE {
		goto PC
	}
	QG = aGD - aGE
gD:
	if QG == 0 {
		bac = yv
		goto eT
	}
	goto Pw
PC:
	QF = 1
	aGF = aGC - QF
	if aGF != 0 {
		QD = QD + QF
		QE = QE + QF
		aGC = aGF
		goto PB
	}
	QG = QC
	goto gD
Px:
	bMo = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bMo == 0 {
		ab = d
		ac = yu
		goto a
	}
	goto Py
Pn:
	aGK = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aGK == 0 {
		ab = d
		ac = tM
		goto a
	}
	bMt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jM) <= uint32(bMt) {
		goto PD
	}
PE:
	aGL = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aGL
	if aGK == aGL {
		ab = d
		ac = tM
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PD:
	bMu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bMu == 0 {
		ab = d
		ac = tM
		goto a
	}
	goto PE
Po:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jM + 2
	bMv = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+1)))
	rS = of<<6&1984 | bMv&63
	goto co
Pp:
	bMx = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jM + 3
	rS = bMx&63 | (of<<12&61440 | DV<<6)
	goto co
Pq:
	bMy = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+3)))
	bMz = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jM + 4
	aGN = 63
	rS = bMy&aGN | (of<<18&1835008 | DV<<12 | bMz&aGN<<6)
	goto co
Pr:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jM + 5
	rS = of<<24&50331648 | DV<<18 | aGQ<<12 | aGP<<6 | aGO
	goto co
Ph:
	aGU = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aGU == 0 {
		ab = d
		ac = yw
		goto a
	}
	bML = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jN) <= uint32(bML) {
		goto PF
	}
PG:
	aGV = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aGV
	if aGU == aGV {
		ab = d
		ac = yw
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PF:
	bMM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bMM == 0 {
		ab = d
		ac = yw
		goto a
	}
	goto PG
Pi:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jN + 2
	bMN = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+1)))
	tN = og<<6&1984 | bMN&63
	goto cn
Pj:
	bMP = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jN + 3
	tN = bMP&63 | (og<<12&61440 | DX<<6)
	goto cn
Pk:
	bMQ = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+3)))
	bMR = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jN + 4
	aGX = 63
	tN = bMQ&aGX | (og<<18&1835008 | DX<<12 | bMR&aGX<<6)
	goto cn
Pl:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jN + 5
	tN = og<<24&50331648 | DX<<18 | aG0<<12 | aGZ<<6 | aGY
	goto cn
Pb:
	aG4 = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aG4 == 0 {
		ab = d
		ac = tO
		goto a
	}
	bM2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jO) <= uint32(bM2) {
		goto PH
	}
PI:
	aG5 = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aG5
	if aG4 == aG5 {
		ab = d
		ac = tO
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PH:
	bM3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bM3 == 0 {
		ab = d
		ac = tO
		goto a
	}
	goto PI
gB:
	bNg = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = az
	dq = aA
	dr = aB
	ds = aC
	dl = aD
	dt = aE
	d7 = 0
	du = d
	d8 = bNg
	d9 = b2
	d4 = aw
	ea = bd
	eb = be
	ec = bf
	ed = bg
	ee = bh
	dv = aF
	ef = bY
	dw = aG
	dx = aH
	eg = b1
	dy = aI
	eh = b3
	ei = bZ
	dz = ax
	dA = aJ
	dB = aK
	ej = b0
	dC = aL
	dm = aM
	dD = aN
	dE = aO
	d5 = b4
	dF = aP
	dG = aQ
	dH = aR
	dI = aS
	dJ = aT
	dK = aU
	dL = aV
	dM = aW
	dN = aX
	dO = b5
	dP = aY
	dQ = aZ
	ek = cd
	el = ce
	dR = a0
	dS = a1
	dT = a2
	dU = a3
	dV = a4
	em = b6
	en = b7
	d6 = b8
	eo = b9
	dW = a5
	dX = a6
	dY = a7
	dZ = a8
	d0 = a9
	d1 = ba
	d2 = bb
	d3 = bc
	ep = ca
	eq = cb
	er = cc
	es = 200
	goto g
gA:
	bNe = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bNf = int32(*(*uint8)(unsafe.Add(a, uint32(bNe+int32(uint32(QK)>>3)))))
	if int32(uint32(bNf)>>(uint(QK&7)%32))&1 == 0 {
		ab = d
		ac = tO
		goto a
	}
	goto gB
Pc:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jO + 2
	bM4 = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+1)))
	tP = oh<<6&1984 | bM4&63
	goto dm
Pd:
	bM6 = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jO + 3
	tP = bM6&63 | (oh<<12&61440 | DZ<<6)
	goto dm
Pe:
	bM7 = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+3)))
	bM8 = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jO + 4
	aG7 = 63
	tP = bM7&aG7 | (oh<<18&1835008 | DZ<<12 | bM8&aG7<<6)
	goto dm
Pf:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jO + 5
	tP = oh<<24&50331648 | DZ<<18 | aHa<<12 | aG9<<6 | aG8
	goto dm
Pa:
	a8P = az
	a8Q = aA
	a8R = aB
	a8S = aC
	a8T = aD
	a8U = aE
	Xv = d
	a8V = b2
	a8W = aw
	a8X = bd
	a8Y = be
	a8Z = bf
	a80 = bg
	a81 = bh
	a82 = aF
	a83 = bY
	a84 = aG
	a85 = aH
	a86 = b1
	a87 = aI
	a88 = b3
	a89 = bZ
	a9a = ax
	a9b = aJ
	a9c = aK
	a9d = b0
	a9e = aL
	a9f = aM
	a9g = aN
	a9h = aO
	a9i = b4
	a9j = aP
	a9k = aQ
	a9l = aR
	a9m = aS
	a9n = aT
	a9o = aU
	a9p = aV
	a9q = aW
	a9r = aX
	a9s = b5
	a9t = aY
	a9u = aZ
	a9v = cd
	a9w = ce
	a9x = a0
	a9y = a1
	a9z = a2
	a9A = a3
	a9B = a4
	a9C = b6
	a9D = b7
	a9E = b8
	a9F = b9
	a9G = a5
	a9H = a6
	a9I = a7
	a9J = a8
	a9K = a9
	a9L = ba
	a9M = bb
	a9N = bc
	a9O = ca
	a9P = cb
	a9Q = cc
	goto e1
O6:
	aHd = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aHd == 0 {
		ab = d
		ac = yx
		goto a
	}
	bNl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(yy) <= uint32(bNl) {
		goto PJ
	}
PK:
	aHe = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aHe
	if aHd == aHe {
		ab = d
		ac = yx
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PJ:
	bNm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bNm == 0 {
		ab = d
		ac = yx
		goto a
	}
	goto PK
O7:
	aHf = 6
	goto O8
O0:
	aHh = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aHh == 0 {
		ab = d
		ac = yA
		goto a
	}
	bNq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jP) <= uint32(bNq) {
		goto PL
	}
PM:
	aHi = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aHi
	if aHh == aHi {
		ab = d
		ac = yA
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PL:
	bNr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bNr == 0 {
		ab = d
		ac = yA
		goto a
	}
	goto PM
O1:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jP + 2
	bNs = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+1)))
	rT = oi<<6&1984 | bNs&63
	goto cm
O2:
	bNu = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jP + 3
	rT = bNu&63 | (oi<<12&61440 | D2<<6)
	goto cm
O3:
	bNv = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+3)))
	bNw = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jP + 4
	aHl = 63
	rT = bNv&aHl | (oi<<18&1835008 | D2<<12 | bNw&aHl<<6)
	goto cm
O4:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jP + 5
	rT = oi<<24&50331648 | D2<<18 | aHo<<12 | aHn<<6 | aHm
	goto cm
OV:
	aHt = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aHt == 0 {
		ab = d
		ac = yB
		goto a
	}
	bNG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jQ) <= uint32(bNG) {
		goto PN
	}
PO:
	aHu = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aHu
	if aHt == aHu {
		ab = d
		ac = yB
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PN:
	bNH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bNH == 0 {
		ab = d
		ac = yB
		goto a
	}
	goto PO
OW:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jQ + 2
	bNI = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+1)))
	rU = oj<<6&1984 | bNI&63
	goto cl
OX:
	bNK = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jQ + 3
	rU = bNK&63 | (oj<<12&61440 | D3<<6)
	goto cl
OY:
	bNL = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+3)))
	bNM = int32(*(*uint8)(unsafe.Add(a, uint32(jQ)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jQ + 4
	aHw = 63
	rU = bNL&aHw | (oj<<18&1835008 | D3<<12 | bNM&aHw<<6)
	goto cl
OZ:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jQ + 5
	rU = oj<<24&50331648 | D3<<18 | aHz<<12 | aHy<<6 | aHx
	goto cl
OQ:
	aHC = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aHC == 0 {
		ab = d
		ac = yC
		goto a
	}
	bNZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jR) <= uint32(bNZ) {
		goto PP
	}
PQ:
	aHD = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aHD
	if aHC == aHD {
		ab = d
		ac = yC
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PP:
	bN0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bN0 == 0 {
		ab = d
		ac = yC
		goto a
	}
	goto PQ
OR:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jR + 2
	bN1 = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+1)))
	rV = ok<<6&1984 | bN1&63
	goto ck
OS:
	bN3 = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jR + 3
	rV = bN3&63 | (ok<<12&61440 | D4<<6)
	goto ck
OT:
	bN4 = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+3)))
	bN5 = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jR + 4
	aHF = 63
	rV = bN4&aHF | (ok<<18&1835008 | D4<<12 | bN5&aHF<<6)
	goto ck
OU:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jR + 5
	rV = ok<<24&50331648 | D4<<18 | aHI<<12 | aHH<<6 | aHG
	goto ck
OL:
	aHL = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aHL == 0 {
		ab = d
		ac = yD
		goto a
	}
	bOh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jS) <= uint32(bOh) {
		goto PR
	}
PS:
	aHM = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aHM
	if aHL == aHM {
		ab = d
		ac = yD
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PR:
	bOi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bOi == 0 {
		ab = d
		ac = yD
		goto a
	}
	goto PS
OM:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jS + 2
	bOj = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+1)))
	rW = ol<<6&1984 | bOj&63
	goto cj
ON:
	bOl = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jS + 3
	rW = bOl&63 | (ol<<12&61440 | D5<<6)
	goto cj
OO:
	bOm = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+3)))
	bOn = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jS + 4
	aHO = 63
	rW = bOm&aHO | (ol<<18&1835008 | D5<<12 | bOn&aHO<<6)
	goto cj
OP:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jS + 5
	rW = ol<<24&50331648 | D5<<18 | aHR<<12 | aHQ<<6 | aHP
	goto cj
OE:
	aHU = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aHU == 0 {
		ab = d
		ac = yE
		goto a
	}
	bOz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jT) <= uint32(bOz) {
		goto PT
	}
PU:
	aHV = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aHV
	if aHU == aHV {
		ab = d
		ac = yE
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PT:
	bOA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bOA == 0 {
		ab = d
		ac = yE
		goto a
	}
	goto PU
OF:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jT + 2
	bOB = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+1)))
	rX = om<<6&1984 | bOB&63
	goto ci
OG:
	bOD = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jT + 3
	rX = bOD&63 | (om<<12&61440 | D6<<6)
	goto ci
OH:
	bOE = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+3)))
	bOF = int32(*(*uint8)(unsafe.Add(a, uint32(jT)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jT + 4
	aHX = 63
	rX = bOE&aHX | (om<<18&1835008 | D6<<12 | bOF&aHX<<6)
	goto ci
OI:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jT + 5
	rX = om<<24&50331648 | D6<<18 | aH0<<12 | aHZ<<6 | aHY
	goto ci
OJ:
	bON = int32(*(*uint16)(unsafe.Add(a, uint32(aH2)+uint32(_consts[22]))))
	bOO = *(*int32)(unsafe.Add(a, uint32(bON&1023<<2+10967520+int32(uint32(QR)>>3)&536870908)))
	aH3 = int32(uint32(bOO)>>(uint(QR)%32)) & 1
	goto OK
Oz:
	aH5 = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aH5 == 0 {
		ab = d
		ac = yF
		goto a
	}
	bOS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jU) <= uint32(bOS) {
		goto PV
	}
PW:
	aH6 = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aH6
	if aH5 == aH6 {
		ab = d
		ac = yF
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PV:
	bOT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bOT == 0 {
		ab = d
		ac = yF
		goto a
	}
	goto PW
OA:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jU + 2
	bOU = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+1)))
	rY = on<<6&1984 | bOU&63
	goto ch
OB:
	bOW = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jU + 3
	rY = bOW&63 | (on<<12&61440 | D7<<6)
	goto ch
OC:
	bOX = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+3)))
	bOY = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jU + 4
	aH8 = 63
	rY = bOX&aH8 | (on<<18&1835008 | D7<<12 | bOY&aH8<<6)
	goto ch
OD:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jU + 5
	rY = on<<24&50331648 | D7<<18 | aIb<<12 | aIa<<6 | aH9
	goto ch
Ou:
	aIf = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aIf == 0 {
		ab = d
		ac = tQ
		goto a
	}
	bPa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jV) <= uint32(bPa) {
		goto PX
	}
PY:
	aIg = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aIg
	if aIf == aIg {
		ab = d
		ac = tQ
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PX:
	bPb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bPb == 0 {
		ab = d
		ac = tQ
		goto a
	}
	goto PY
Ov:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jV + 2
	bPc = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+1)))
	kh = oo<<6&1984 | bPc&63
	goto cg
Ow:
	bPe = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jV + 3
	kh = bPe&63 | (oo<<12&61440 | D8<<6)
	goto cg
Ox:
	bPf = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+3)))
	bPg = int32(*(*uint8)(unsafe.Add(a, uint32(jV)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jV + 4
	aIi = 63
	kh = bPf&aIi | (oo<<18&1835008 | D8<<12 | bPg&aIi<<6)
	goto cg
Oy:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jV + 5
	kh = oo<<24&50331648 | D8<<18 | aIl<<12 | aIk<<6 | aIj
	goto cg
Op:
	aIp = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aIp == 0 {
		ab = d
		ac = yG
		goto a
	}
	bPn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jW) <= uint32(bPn) {
		goto PZ
	}
P0:
	aIq = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aIq
	if aIp == aIq {
		ab = d
		ac = yG
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
PZ:
	bPo = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bPo == 0 {
		ab = d
		ac = yG
		goto a
	}
	goto P0
Oq:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jW + 2
	bPp = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+1)))
	rZ = op<<6&1984 | bPp&63
	goto cf
Or:
	bPr = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jW + 3
	rZ = bPr&63 | (op<<12&61440 | D9<<6)
	goto cf
Os:
	bPs = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+3)))
	bPt = int32(*(*uint8)(unsafe.Add(a, uint32(jW)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jW + 4
	aIs = 63
	rZ = bPs&aIs | (op<<18&1835008 | D9<<12 | bPt&aIs<<6)
	goto cf
Ot:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jW + 5
	rZ = op<<24&50331648 | D9<<18 | aIv<<12 | aIu<<6 | aIt
	goto cf
Oh:
	aIA = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aIA == 0 {
		ab = d
		ac = tR
		goto a
	}
	bPE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jX) <= uint32(bPE) {
		goto P1
	}
P2:
	aIB = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aIB
	if aIA == aIB {
		ab = d
		ac = tR
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
P1:
	bPF = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bPF == 0 {
		ab = d
		ac = tR
		goto a
	}
	goto P2
Oi:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jX + 2
	bPG = int32(*(*uint8)(unsafe.Add(a, uint32(jX)+1)))
	r0 = oq<<6&1984 | bPG&63
	goto ce
Oj:
	bPI = int32(*(*uint8)(unsafe.Add(a, uint32(jX)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jX + 3
	r0 = bPI&63 | (oq<<12&61440 | Ea<<6)
	goto ce
Ok:
	bPJ = int32(*(*uint8)(unsafe.Add(a, uint32(jX)+3)))
	bPK = int32(*(*uint8)(unsafe.Add(a, uint32(jX)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jX + 4
	aID = 63
	r0 = bPJ&aID | (oq<<18&1835008 | Ea<<12 | bPK&aID<<6)
	goto ce
Ol:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jX + 5
	r0 = oq<<24&50331648 | Ea<<18 | aIG<<12 | aIF<<6 | aIE
	goto ce
On:
	bPQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bPQ != 15 {
		ab = d
		ac = tR
		goto a
	}
	goto Oo
Oc:
	aIK = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aIK == 0 {
		ab = d
		ac = yH
		goto a
	}
	bPU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jY) <= uint32(bPU) {
		goto P3
	}
P4:
	aIL = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aIL
	if aIK == aIL {
		ab = d
		ac = yH
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
P3:
	bPV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bPV == 0 {
		ab = d
		ac = yH
		goto a
	}
	goto P4
Od:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jY + 2
	bPW = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+1)))
	o3 = or<<6&1984 | bPW&63
	goto cd
Oe:
	bPY = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jY + 3
	o3 = bPY&63 | (or<<12&61440 | Eb<<6)
	goto cd
Of:
	bPZ = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+3)))
	bP0 = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jY + 4
	aIN = 63
	o3 = bPZ&aIN | (or<<18&1835008 | Eb<<12 | bP0&aIN<<6)
	goto cd
Og:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jY + 5
	o3 = or<<24&50331648 | Eb<<18 | aIQ<<12 | aIP<<6 | aIO
	goto cd
N7:
	aIT = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aIT == 0 {
		ab = d
		ac = yI
		goto a
	}
	bP8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jZ) <= uint32(bP8) {
		goto P5
	}
P6:
	aIU = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aIU
	if aIT == aIU {
		ab = d
		ac = yI
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
P5:
	bP9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bP9 == 0 {
		ab = d
		ac = yI
		goto a
	}
	goto P6
N8:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jZ + 2
	bQa = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+1)))
	r1 = os<<6&1984 | bQa&63
	goto cc
N9:
	bQc = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jZ + 3
	r1 = bQc&63 | (os<<12&61440 | Ec<<6)
	goto cc
Oa:
	bQd = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+3)))
	bQe = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jZ + 4
	aIW = 63
	r1 = bQd&aIW | (os<<18&1835008 | Ec<<12 | bQe&aIW<<6)
	goto cc
Ob:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = jZ + 5
	r1 = os<<24&50331648 | Ec<<18 | aIZ<<12 | aIY<<6 | aIX
	goto cc
N2:
	aI2 = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aI2 == 0 {
		ab = d
		ac = yJ
		goto a
	}
	bQq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(j0) <= uint32(bQq) {
		goto P7
	}
P8:
	aI3 = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aI3
	if aI2 == aI3 {
		ab = d
		ac = yJ
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
P7:
	bQr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bQr == 0 {
		ab = d
		ac = yJ
		goto a
	}
	goto P8
N3:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j0 + 2
	bQs = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+1)))
	r2 = ot<<6&1984 | bQs&63
	goto cb
N4:
	bQu = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j0 + 3
	r2 = bQu&63 | (ot<<12&61440 | Ed<<6)
	goto cb
N5:
	bQv = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+3)))
	bQw = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j0 + 4
	aI5 = 63
	r2 = bQv&aI5 | (ot<<18&1835008 | Ed<<12 | bQw&aI5<<6)
	goto cb
N6:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j0 + 5
	r2 = ot<<24&50331648 | Ed<<18 | aI8<<12 | aI7<<6 | aI6
	goto cb
NM:
	aJd = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aJd == 0 {
		ab = d
		ac = Ee
		goto a
	}
	bQI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(j1) <= uint32(bQI) {
		goto P9
	}
Qa:
	aJe = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aJe
	if aJd == aJe {
		ab = d
		ac = Ee
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
P9:
	bQJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bQJ == 0 {
		ab = d
		ac = Ee
		goto a
	}
	goto Qa
NN:
	aJf = j1 + 2
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aJf
	bQK = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+1)))
	tS = aJf
	r3 = ou<<6&1984 | bQK&63
	goto b9
NO:
	bQM = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+2)))
	aJg = j1 + 3
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aJg
	tS = aJg
	r3 = bQM&63 | (ou<<12&61440 | Ef<<6)
	goto b9
NP:
	bQN = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+3)))
	bQO = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+2)))
	aJh = j1 + 4
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aJh
	aJi = 63
	tS = aJh
	r3 = bQN&aJi | (ou<<18&1835008 | Ef<<12 | bQO&aJi<<6)
	goto b9
NQ:
	aJm = j1 + 5
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aJm
	tS = aJm
	r3 = ou<<24&50331648 | Ef<<18 | aJl<<12 | aJk<<6 | aJj
	goto b9
Qb:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j2
	bRn = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if uint32(j2) < uint32(bRn) {
		goto dx
	}
	aJK = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aJK == 0 {
		goto dx
	}
	bRo = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(j2) <= uint32(bRo) {
		goto Qc
	}
Qd:
	aJL = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aJL
	if aJK != aJL {
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = aH
		br = aI
		bs = ax
		bt = aJ
		bu = aK
		bv = aL
		bw = aM
		bx = aN
		by = aO
		bz = aP
		bA = aQ
		bB = aR
		bC = aS
		bD = aT
		bE = aU
		bF = aV
		bG = aW
		bH = aX
		bI = aY
		bJ = aZ
		bK = a0
		bL = a1
		bM = a2
		bN = a3
		bO = a4
		bP = a5
		bQ = a6
		bR = a7
		bS = a8
		bT = a9
		bU = ba
		bV = bb
		bW = bc
		goto b
	}
	We = az
	Wf = aA
	Wg = aB
	Wh = aC
	Wi = aD
	Wj = aE
	IT = d
	Wk = b2
	Wl = aw
	Wm = bd
	Wn = be
	Wo = bf
	Wp = bg
	Wq = bh
	Wr = aF
	Ws = bY
	Wt = aG
	Wu = aH
	Wv = b1
	Ww = aI
	Wx = b3
	Wy = bZ
	Wz = ax
	WA = aJ
	WB = aK
	WC = b0
	WD = aL
	WE = aM
	WF = aN
	WG = aO
	WH = b4
	WI = aP
	WJ = aQ
	WK = aR
	WL = aS
	WM = aT
	WN = aU
	WO = aV
	WP = aW
	WQ = aX
	WR = b5
	WS = aY
	WT = aZ
	WU = cd
	WV = ce
	WW = a0
	WX = a1
	WY = a2
	WZ = a3
	W0 = a4
	W1 = b6
	W2 = b7
	W3 = b8
	W4 = b9
	W5 = a5
	W6 = a6
	W7 = a7
	W8 = a8
	W9 = a9
	Xa = ba
	Xb = bb
	Xc = bc
	Xd = ca
	Xe = cb
	Xf = cc
	goto dw
ef:
	goto Qb
NS:
	r4 = ov<<6&1984 | yK
	tU = 2
	goto ca
NT:
	bQZ = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+2)))
	r4 = bQZ&63 | (ov<<12&61440 | yK<<6)
	tU = 3
	goto ca
NU:
	bQ0 = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+3)))
	aJs = 63
	bQ1 = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+2)))
	r4 = bQ0&aJs | (ov<<18&1835008 | yK<<12 | bQ1&aJs<<6)
	tU = 4
	goto ca
NV:
	r4 = ov<<24&50331648 | yK<<18 | aJv<<12 | aJu<<6 | aJt
	tU = 5
	goto ca
NW:
	if bZ == 0 {
		goto Qe
	}
	aJz = j2
Qf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q5 = aJz - 1
	bQ9 = int32(*(*int8)(unsafe.Add(a, uint32(Q5))))
	if bQ9 < -64 {
		aJz = Q5
		goto Qf
	}
	aJA = Q5
Qg:
	Eg = aJA
	Q6 = 0
Qh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(Eg) <= uint32(bQT) {
		goto gE
	}
	if bZ != 0 {
		goto Qi
	}
	aJH = Eg - 1
	bRi = int32(*(*uint8)(unsafe.Add(a, uint32(aJH))))
	r6 = aJH
	qz = bRi
aI:
	bRj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(qz)>>6)&33554430)+uint32(_consts[1]))))
	bRk = int32(*(*uint16)(unsafe.Add(a, uint32(bRj<<8+11004208+qz&127<<1))))
	bRl = int32(*(*uint8)(unsafe.Add(a, uint32(bRk*12)+uint32(_consts[3]))))
	if bRl != 11 {
		goto gE
	}
	Eg = r6
	Q6 = Q6 + 1
	goto Qh
Qe:
	aJA = j2 - 1
	goto Qg
Qj:
	if Q6&1 != 0 {
		goto ef
	}
	goto NX
gE:
	goto Qj
Qi:
	aJB = Eg
Qk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ki = aJB - 1
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(ki))))
	if lv&192 == 128 {
		aJB = ki
		goto Qk
	}
	if uint32(lv) < 192 {
		r6 = ki
		qz = lv
		goto aI
	}
	bRa = int32(*(*uint8)(unsafe.Add(a, uint32(ki+1))))
	yL = bRa & 63
	if lv&32 == 0 {
		goto Ql
	}
	if lv&16 == 0 {
		goto Qm
	}
	if lv&8 == 0 {
		goto Qn
	}
	aJD = 4
	bRe = int32(*(*uint8)(unsafe.Add(a, uint32(ki+aJD))))
	Q7 = 63
	aJE = bRe & Q7
	bRf = int32(*(*uint8)(unsafe.Add(a, uint32(ki+3))))
	aJF = bRf & Q7
	bRg = int32(*(*uint8)(unsafe.Add(a, uint32(ki+2))))
	aJG = bRg & Q7
	if lv&aJD == 0 {
		goto Qo
	}
	bRh = int32(*(*uint8)(unsafe.Add(a, uint32(ki+5))))
	r6 = ki
	qz = bRh&63 | (lv<<30&1073741824 | yL<<24 | aJG<<18 | aJF<<12 | aJE<<6)
	goto aI
Ql:
	r6 = ki
	qz = lv<<6&1984 | yL
	goto aI
Qm:
	bRb = int32(*(*uint8)(unsafe.Add(a, uint32(ki+2))))
	r6 = ki
	qz = bRb&63 | (lv<<12&61440 | yL<<6)
	goto aI
Qn:
	bRc = int32(*(*uint8)(unsafe.Add(a, uint32(ki+3))))
	aJC = 63
	bRd = int32(*(*uint8)(unsafe.Add(a, uint32(ki+2))))
	r6 = ki
	qz = bRc&aJC | (lv<<18&1835008 | yL<<12 | bRd&aJC<<6)
	goto aI
Qo:
	r6 = ki
	qz = lv<<24&50331648 | yL<<18 | aJG<<12 | aJF<<6 | aJE
	goto aI
NY:
	aJI = Q8
	goto NZ
N0:
	aJJ = r5
	goto N1
Qc:
	bRp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bRp == 0 {
		goto dx
	}
	goto Qd
Nu:
	aJN = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aJN == 0 {
		ab = d
		ac = iC
		goto a
	}
	bRr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(iD) <= uint32(bRr) {
		goto Qp
	}
Qq:
	aJO = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aJO
	if aJN == aJO {
		ab = d
		ac = iC
		goto a
	}
	bi = az
	bj = aA
	bk = aB
	bl = aC
	bm = aD
	bn = aE
	bo = aF
	bp = aG
	bq = aH
	br = aI
	bs = ax
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
	bx = aN
	by = aO
	bz = aP
	bA = aQ
	bB = aR
	bC = aS
	bD = aT
	bE = aU
	bF = aV
	bG = aW
	bH = aX
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
	bP = a5
	bQ = a6
	bR = a7
	bS = a8
	bT = a9
	bU = ba
	bV = bb
	bW = bc
	goto b
Qp:
	bRs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bRs == 0 {
		ab = d
		ac = iC
		goto a
	}
	goto Qq
Nv:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	if base.B2i32(bZ == 0)|base.B2i32(uint32(ow) < 192) != 0 {
		pK = ow
		goto cp
	}
	bRu = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+1)))
	yM = bRu & 63
	if ow&32 == 0 {
		goto Qr
	}
	if ow&16 == 0 {
		goto Qs
	}
	if ow&8 == 0 {
		goto Qt
	}
	bRy = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+4)))
	Q9 = 63
	aJR = bRy & Q9
	bRz = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+3)))
	aJS = bRz & Q9
	bRA = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+2)))
	aJT = bRA & Q9
	if ow&4 == 0 {
		goto Qu
	}
	bRB = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+5)))
	pK = bRB&63 | (ow<<30&1073741824 | yM<<24 | aJT<<18 | aJS<<12 | aJR<<6)
cp:
	if aJP == 2 {
		goto Qv
	}
	aJW = 1
	switch pK - 10 {
	case 0, 1, 2:
		qA = aJW
		goto ab
	case 3:
		goto Qw
	default:
	}
	if uint32(pK-8232) < 2 {
		goto Qx
	}
	if pK == 133 {
		goto Qy
	}
	aJ0 = 0
Qz:
	if aJ0 != 0 {
		ab = d
		ac = iC
		goto a
	}
	bRE = *(*int32)(unsafe.Add(a, uint32(d)+56))
	iV = bRE
	goto dl
Qr:
	pK = ow<<6&1984 | yM
	goto cp
Qs:
	bRv = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+2)))
	pK = bRv&63 | (ow<<12&61440 | yM<<6)
	goto cp
Qt:
	bRw = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+3)))
	aJQ = 63
	bRx = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+2)))
	pK = bRw&aJQ | (ow<<18&1835008 | yM<<12 | bRx&aJQ<<6)
	goto cp
Qu:
	pK = ow<<24&50331648 | yM<<18 | aJT<<12 | aJS<<6 | aJR
	goto cp
gF:
	aJ0 = aJZ
	goto Qz
ab:
	*(*int32)(unsafe.Add(a, uint32(b1))) = qA
	aJZ = 1
	goto gF
Qv:
	aJU = 1
	switch pK - 10 {
	case 0:
		qA = aJU
		goto ab
	default:
		aJZ = 0
		goto gF
	case 3:
	}
	if uint32(Eh-1) <= uint32(iD) {
		qA = aJU
		goto ab
	}
	bRC = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+1)))
	if bRC == 10 {
		goto QA
	}
	aJV = 1
QB:
	qA = aJV
	goto ab
QA:
	aJV = 2
	goto QB
Qx:
	qA = 3
	goto ab
Qy:
	if bZ != 0 {
		goto QC
	}
	aJY = 1
QD:
	qA = aJY
	goto ab
Qw:
	if uint32(Eh-1) <= uint32(iD) {
		qA = aJW
		goto ab
	}
	bRD = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+1)))
	if bRD == 10 {
		goto QE
	}
	aJX = 1
QF:
	qA = aJX
	goto ab
QE:
	aJX = 2
	goto QF
QC:
	aJY = 2
	goto QD
Nw:
	aJ2 = iV + 2
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aJ2
	bRJ = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+1)))
	eC = ox<<6&1984 | bRJ&63
	pL = aJ2
	goto b8
Nx:
	bRL = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+2)))
	aJ3 = iV + 3
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aJ3
	eC = bRL&63 | (ox<<12&61440 | Ei<<6)
	pL = aJ3
	goto b8
Ny:
	bRM = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+3)))
	bRN = int32(*(*uint8)(unsafe.Add(a, uint32(iV)+2)))
	aJ4 = iV + 4
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aJ4
	aJ5 = 63
	eC = bRM&aJ5 | (ox<<18&1835008 | Ei<<12 | bRN&aJ5<<6)
	pL = aJ4
	goto b8
Nz:
	aJ9 = iV + 5
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aJ9
	eC = ox<<24&50331648 | Ei<<18 | aJ8<<12 | aJ7<<6 | aJ6
	pL = aJ9
	goto b8
NF:
	if 255 < uint32(eC) {
		ab = d
		ac = iC
		goto a
	}
	bSa = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bSb = int32(*(*uint8)(unsafe.Add(a, uint32(bSa+eC))))
	if bSb&16 == 0 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
NE:
	if 255 < uint32(eC) {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	bR8 = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bR9 = int32(*(*uint8)(unsafe.Add(a, uint32(bR8+eC))))
	if bR9&16 != 0 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
ND:
	if 255 < uint32(eC) {
		ab = d
		ac = iC
		goto a
	}
	bR6 = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bR7 = int32(*(*uint8)(unsafe.Add(a, uint32(bR6+eC))))
	if bR7&1 == 0 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
NC:
	if 255 < uint32(eC) {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	bR4 = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bR5 = int32(*(*uint8)(unsafe.Add(a, uint32(bR4+eC))))
	if bR5&1 != 0 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
NB:
	if 255 < uint32(eC) {
		ab = d
		ac = iC
		goto a
	}
	bR2 = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bR3 = int32(*(*uint8)(unsafe.Add(a, uint32(bR2+eC))))
	if bR3&8 == 0 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
NA:
	if 255 < uint32(eC) {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	bR0 = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	bR1 = int32(*(*uint8)(unsafe.Add(a, uint32(bR0+eC))))
	if bR1&8 != 0 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
NL:
	if base.B2i32(uint32(eC-10) < 4)|base.B2i32(uint32(eC-8232) < 2) != 0 {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	if eC != 133 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
NK:
	if base.B2i32(uint32(eC-10) < 4)|base.B2i32(uint32(eC-8232) < 2)|base.B2i32(eC == 133) != 0 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
NJ:
	if base.B2i32(eC == 9)|base.B2i32(uint32(eC+-8192) < 11)|(base.B2i32(eC == 32)|base.B2i32(eC == 160))|(base.B2i32(eC == 5760)|base.B2i32(eC == 6158)|(base.B2i32(eC == 8239)|base.B2i32(eC == 8287))) != 0 {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	if eC != 12288 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
NI:
	if base.B2i32(eC == 9)|base.B2i32(uint32(eC+-8192) < 11)|(base.B2i32(eC == 32)|base.B2i32(eC == 160))|(base.B2i32(eC == 5760)|base.B2i32(eC == 6158)|(base.B2i32(eC == 8239)|base.B2i32(eC == 8287)))|base.B2i32(eC == 12288) != 0 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
NH:
	switch eC - 10 {
	case 0:
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	case 1, 2:
		goto gG
	case 3:
		goto QG
	default:
	}
	if uint32(eC-8232) < 2 {
		goto gG
	}
	if eC != 133 {
		ab = d
		ac = iC
		goto a
	}
gG:
	bRX = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+62)))
	if bRX == 2 {
		ab = d
		ac = iC
		goto a
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
NG:
	aKc = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aKc == 0 {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	bRT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(pL) < uint32(bRT) {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	bRU = *(*int32)(unsafe.Add(a, uint32(aw)+140))
	if bRU != 0 {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	bRV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if bRV != 2 {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	bRW = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+148)))
	if eC != bRW {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	aKd = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aKd
	if aKc != aKd {
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = aH
		br = aI
		bs = ax
		bt = aJ
		bu = aK
		bv = aL
		bw = aM
		bx = aN
		by = aO
		bz = aP
		bA = aQ
		bB = aR
		bC = aS
		bD = aT
		bE = aU
		bF = aV
		bG = aW
		bH = aX
		bI = aY
		bJ = aZ
		bK = a0
		bL = a1
		bM = a2
		bN = a3
		bO = a4
		bP = a5
		bQ = a6
		bR = a7
		bS = a8
		bT = a9
		bU = ba
		bV = bb
		bW = bc
		goto b
	}
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
QG:
	bRY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bRY) <= uint32(pL) {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	bRZ = int32(*(*uint8)(unsafe.Add(a, uint32(pL))))
	if bRZ != 10 {
		fr = az
		fs = b2
		ft = aA
		fu = aB
		fv = aC
		fw = aD
		fx = aE
		fp = d
		fy = aw
		fz = bd
		fA = be
		fB = bf
		fC = bg
		fD = bh
		fE = aF
		fF = bY
		fG = aG
		fH = aH
		fI = b1
		fJ = aI
		fK = b3
		fL = bZ
		fM = ax
		fN = aJ
		fO = aK
		fP = b0
		fQ = aL
		fR = aM
		fS = aN
		fT = aO
		fU = b4
		fV = aP
		fW = aQ
		fX = aR
		fY = aS
		fZ = aT
		f0 = aU
		f1 = aV
		f2 = aW
		f3 = aX
		f4 = b5
		f5 = aY
		f6 = aZ
		f7 = cd
		f8 = ce
		f9 = a0
		ga = a1
		gb = a2
		gc = a3
		gd = a4
		ge = b6
		gf = b7
		gg = b8
		gh = b9
		gi = a5
		gj = a6
		gk = a7
		gl = a8
		gm = a9
		gn = ba
		gp = bb
		gq = bc
		gr = ca
		gs = cb
		gt = cc
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = pL + 1
	fr = az
	fs = b2
	ft = aA
	fu = aB
	fv = aC
	fw = aD
	fx = aE
	fp = d
	fy = aw
	fz = bd
	fA = be
	fB = bf
	fC = bg
	fD = bh
	fE = aF
	fF = bY
	fG = aG
	fH = aH
	fI = b1
	fJ = aI
	fK = b3
	fL = bZ
	fM = ax
	fN = aJ
	fO = aK
	fP = b0
	fQ = aL
	fR = aM
	fS = aN
	fT = aO
	fU = b4
	fV = aP
	fW = aQ
	fX = aR
	fY = aS
	fZ = aT
	f0 = aU
	f1 = aV
	f2 = aW
	f3 = aX
	f4 = b5
	f5 = aY
	f6 = aZ
	f7 = cd
	f8 = ce
	f9 = a0
	ga = a1
	gb = a2
	gc = a3
	gd = a4
	ge = b6
	gf = b7
	gg = b8
	gh = b9
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = a9
	gn = ba
	gp = bb
	gq = bc
	gr = ca
	gs = cb
	gt = cc
	goto n
No:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = lw - 6
	lw = lw - 1
	goto Nn
Np:
	r9 = r7
	qB = lx<<6&1984 | yN
	goto ae
Nq:
	bSf = int32(*(*uint8)(unsafe.Add(a, uint32(lw-3))))
	r9 = r7
	qB = bSf&63 | (lx<<12&61440 | yN<<6)
	goto ae
Nr:
	bSg = int32(*(*uint8)(unsafe.Add(a, uint32(lw-2))))
	aKg = 63
	bSh = int32(*(*uint8)(unsafe.Add(a, uint32(lw-3))))
	r9 = r7
	qB = bSg&aKg | (lx<<18&1835008 | yN<<12 | bSh&aKg<<6)
	goto ae
Ns:
	r9 = r7
	qB = lx<<24&50331648 | yN<<18 | aKj<<12 | aKi<<6 | aKh
	goto ae
n9:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Rp - 1
	bTs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Rp) <= uint32(bTs) {
		ab = d
		ac = 0
		goto a
	}
	if bY == 0 {
		goto e4
	}
	Eu = Rp - 2
QH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bTt = int32(*(*int8)(unsafe.Add(a, uint32(Eu+1))))
	if -65 < bTt {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Eu
	Eu = Eu - 1
	goto QH
n8:
	if bX != 0 {
		ab = d
		ac = bX
		goto a
	}
	aKm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aKm + 1
	yP = 0
	bSq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(bSq) <= uint32(aKm) {
		ab = d
		ac = yP
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	bSr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(bSr) <= uint32(j3) {
		goto QI
	}
	aKp = j3 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aKp
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(j3))))
	if base.B2i32(bY == 0)|base.B2i32(uint32(oy) < 192) != 0 {
		eN = oy
		goto cq
	}
	if oy&32 == 0 {
		goto QJ
	}
	bSv = int32(*(*uint8)(unsafe.Add(a, uint32(aKp))))
	El = bSv & 63
	if oy&16 == 0 {
		goto QK
	}
	if oy&8 == 0 {
		goto QL
	}
	bSz = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+4)))
	Rf = 63
	aKr = bSz & Rf
	bSA = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+3)))
	aKs = bSA & Rf
	bSB = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+2)))
	aKt = bSB & Rf
	if oy&4 == 0 {
		goto QM
	}
	bSC = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+5)))
	aKu = 6
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j3 + aKu
	eN = bSC&63 | (oy<<30&1073741824 | El<<24 | aKt<<18 | aKs<<12 | aKr<<(uint(aKu)%32))
cq:
	Em = *(*int32)(unsafe.Add(a, uint32(d)+8))
	En = int32(*(*uint8)(unsafe.Add(a, uint32(Em))))
	Eo = En & 1
	if 255 < uint32(eN) {
		goto eh
	}
	aKv = En & 2
	if En&4 == 0 {
		goto QN
	}
	if aKv == 0 {
		goto eh
	}
	bSE = int32(*(*uint8)(unsafe.Add(a, uint32(Em+int32(uint32(eN)>>3))+1)))
	if int32(uint32(bSE)>>(uint(eN&7)%32))&1 == 0 {
		goto eh
	}
	Ro = base.B2i32(Eo == 0)
gH:
	if Ro == 0 {
		ab = d
		ac = yP
		goto a
	}
	a7N = az
	a7O = aA
	a7P = aB
	a7Q = aC
	a7R = aD
	a7S = aE
	Xu = d
	a7T = b2
	a7U = aw
	a7V = bd
	a7W = be
	a7X = bf
	a7Y = bg
	a7Z = bh
	a70 = aF
	a71 = bY
	a72 = aG
	a73 = aH
	a74 = b1
	a75 = aI
	a76 = b3
	a77 = bZ
	a78 = ax
	a79 = aJ
	a8a = aK
	a8b = b0
	a8c = aL
	a8d = aM
	a8e = aN
	a8f = aO
	a8g = b4
	a8h = aP
	a8i = aQ
	a8j = aR
	a8k = aS
	a8l = aT
	a8m = aU
	a8n = aV
	a8o = aW
	a8p = aX
	a8q = b5
	a8r = aY
	a8s = aZ
	a8t = cd
	a8u = ce
	a8v = a0
	a8w = a1
	a8x = a2
	a8y = a3
	a8z = a4
	a8A = b6
	a8B = b7
	a8C = b8
	a8D = b9
	a8E = a5
	a8F = a6
	a8G = a7
	a8H = a8
	a8I = a9
	a8J = ba
	a8K = bb
	a8L = bc
	a8M = ca
	a8N = cb
	a8O = cc
	goto e2
QI:
	aKn = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if aKn == 0 {
		ab = d
		ac = yP
		goto a
	}
	bSs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(j3) <= uint32(bSs) {
		goto QO
	}
QP:
	aKo = 1
	*(*int32)(unsafe.Add(a, uint32(be))) = aKo
	if aKn != aKo {
		bi = az
		bj = aA
		bk = aB
		bl = aC
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = aH
		br = aI
		bs = ax
		bt = aJ
		bu = aK
		bv = aL
		bw = aM
		bx = aN
		by = aO
		bz = aP
		bA = aQ
		bB = aR
		bC = aS
		bD = aT
		bE = aU
		bF = aV
		bG = aW
		bH = aX
		bI = aY
		bJ = aZ
		bK = a0
		bL = a1
		bM = a2
		bN = a3
		bO = a4
		bP = a5
		bQ = a6
		bR = a7
		bS = a8
		bT = a9
		bU = ba
		bV = bb
		bW = bc
		goto b
	}
	ab = d
	ac = yP
	goto a
QO:
	bSt = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bSt == 0 {
		ab = d
		ac = yP
		goto a
	}
	goto QP
QJ:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j3 + 2
	bSu = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+1)))
	eN = oy<<6&1984 | bSu&63
	goto cq
QK:
	bSw = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j3 + 3
	eN = bSw&63 | (oy<<12&61440 | El<<6)
	goto cq
QL:
	bSx = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+3)))
	bSy = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+2)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j3 + 4
	aKq = 63
	eN = bSx&aKq | (oy<<18&1835008 | El<<12 | bSy&aKq<<6)
	goto cq
QM:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j3 + 5
	eN = oy<<24&50331648 | El<<18 | aKt<<12 | aKs<<6 | aKr
	goto cq
dn:
	Ro = Et
	goto gH
eh:
	aKw = base.B2i32(uint32(eN-8298) < 4294967292)
	aKx = 10
	aKy = 6
	aKz = base.I32_div_s(eN, int32(128))
	aKA = 1
	if En&2 != 0 {
		goto QQ
	}
	aKB = aKA
QR:
	aKC = eN - 9
	aKD = eN - 8232
	aKE = base.B2i32(eN == 6158)
	eG = Em + aKB
ei:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aKF = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	switch aKF {
	case 0:
		Et = Eo
		goto dn
	case 1:
		goto QS
	case 2:
		goto QT
	default:
	}
	j4 = base.B2i32(aKF == 3)
	bS5 = int32(*(*uint16)(unsafe.Add(a, uint32(aKz<<(uint(aKA)%32))+uint32(_consts[1]))))
	bS6 = int32(*(*uint16)(unsafe.Add(a, uint32((eN-aKz<<7)<<1+11004208+bS5<<8))))
	kx = bS6 * 12
	Rj = 0
	bS7 = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	switch bS7 {
	case 0:
		goto G
	case 1:
		goto QU
	case 2:
		goto QV
	case 3:
		goto QW
	case 4:
		goto QX
	case 5:
		goto QY
	case 6:
		goto QZ
	case 7, 8:
		goto Q0
	case 9:
		goto Q1
	default:
		Et = Rj
		goto dn
	case 11:
		goto Q2
	case 12:
		goto Q3
	case 13:
		goto Q4
	case 14:
		goto Q5
	case 15:
		goto Q6
	case 16:
		goto Q7
	case 17:
		goto Q8
	}
QN:
	if aKv == 0 {
		Et = Eo
		goto dn
	}
	bSD = int32(*(*uint8)(unsafe.Add(a, uint32(Em+int32(uint32(eN)>>3))+1)))
	Ro = int32(uint32(bSD)>>(uint(eN&7)%32)) & 1
	goto gH
QQ:
	aKB = 33
	goto QR
B:
	eG = eG + 3
	goto ei
v:
	Et = base.B2i32(Eo == 0)
	goto dn
G:
	if j4 == 0 {
		goto B
	}
	goto v
gI:
	if int32(1)<<(uint(aKD)%32)&131 != 0 {
		goto Q9
	}
	aK5 = 0
Ra:
	if base.B2i32(eN == 133)|base.B2i32(eN == 160)|aK5|(aKE|base.B2i32(eN == 5760)|(base.B2i32(eN == 12288)|base.B2i32(base.B2i32(eN != 8287) == 0))) != 0 {
		goto G
	}
	bTq = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[19]))))
	bTr = *(*int32)(unsafe.Add(a, uint32(bTq<<2)+uint32(_consts[20])))
	if j4^base.B2i32(bTr != 6) == 0 {
		goto B
	}
	goto v
Rb:
	if int32(1)<<(uint(aKC)%32)&8388639 != 0 {
		goto G
	}
	goto gI
aJ:
	if base.B2i32(uint32(eN) < uint32(tX))|base.B2i32(uint32(tZ) < uint32(eN)) != 0 {
		eG = tY
		goto ei
	}
	goto v
Rc:
	bTp = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+5)))
	aK4 = 6
	tY = iR + aK4
	tZ = bTp&63 | (oB<<30&1073741824 | Er<<24 | aKW<<18 | aKV<<12 | aKU<<(uint(aK4)%32))
	goto aJ
QT:
	aKM = eG + 2
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	if uint32(oA) < 192 {
		tX = oA
		iR = aKM
		goto cr
	}
	if oA&32 == 0 {
		goto Rd
	}
	bSP = int32(*(*uint8)(unsafe.Add(a, uint32(aKM))))
	Eq = bSP & 63
	if oA&16 == 0 {
		goto Re
	}
	if oA&8 == 0 {
		goto Rf
	}
	bST = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+5)))
	Rh = 63
	aKO = bST & Rh
	bSU = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+4)))
	aKP = bSU & Rh
	bSV = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+3)))
	aKQ = bSV & Rh
	if oA&4 == 0 {
		goto Rg
	}
	bSW = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+6)))
	tX = bSW&63 | (oA<<30&1073741824 | Eq<<24 | aKQ<<18 | aKP<<12 | aKO<<6)
	iR = eG + 7
cr:
	aKS = iR + 1
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	if uint32(oB) < 192 {
		tY = aKS
		tZ = oB
		goto aJ
	}
	if oB&32 == 0 {
		goto Rh
	}
	bSY = int32(*(*uint8)(unsafe.Add(a, uint32(aKS))))
	Er = bSY & 63
	if oB&16 == 0 {
		goto Ri
	}
	if oB&8 == 0 {
		goto Rj
	}
	bS2 = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+4)))
	Ri = 63
	aKU = bS2 & Ri
	bS3 = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+3)))
	aKV = bS3 & Ri
	bS4 = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+2)))
	aKW = bS4 & Ri
	if oB&4 != 0 {
		goto Rc
	}
	tY = iR + 5
	tZ = oB<<24&50331648 | Er<<18 | aKW<<12 | aKV<<6 | aKU
	goto aJ
QS:
	aKG = eG + 2
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	if uint32(oz) < 192 {
		tV = oz
		tW = aKG
		goto cs
	}
	if oz&32 == 0 {
		goto Rk
	}
	bSG = int32(*(*uint8)(unsafe.Add(a, uint32(aKG))))
	Ep = bSG & 63
	if oz&16 == 0 {
		goto Rl
	}
	if oz&8 == 0 {
		goto Rm
	}
	bSK = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+5)))
	Rg = 63
	aKI = bSK & Rg
	bSL = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+4)))
	aKJ = bSL & Rg
	bSM = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+3)))
	aKK = bSM & Rg
	if oz&4 == 0 {
		goto Rn
	}
	bSN = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+6)))
	tV = bSN&63 | (oz<<30&1073741824 | Ep<<24 | aKK<<18 | aKJ<<12 | aKI<<6)
	tW = eG + 7
cs:
	if eN != tV {
		eG = tW
		goto ei
	}
	goto v
Rk:
	bSF = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+2)))
	tV = oz<<6&1984 | bSF&63
	tW = eG + 3
	goto cs
Rl:
	bSH = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+3)))
	tV = bSH&63 | (oz<<12&61440 | Ep<<6)
	tW = eG + 4
	goto cs
Rm:
	bSI = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+4)))
	aKH = 63
	bSJ = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+3)))
	tV = bSI&aKH | (oz<<18&1835008 | Ep<<12 | bSJ&aKH<<6)
	tW = eG + 5
	goto cs
Rn:
	aKL = 6
	tV = oz<<24&50331648 | Ep<<18 | aKK<<12 | aKJ<<(uint(aKL)%32) | aKI
	tW = eG + aKL
	goto cs
Rd:
	bSO = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+2)))
	tX = oA<<6&1984 | bSO&63
	iR = eG + 3
	goto cr
Re:
	bSQ = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+3)))
	tX = bSQ&63 | (oA<<12&61440 | Eq<<6)
	iR = eG + 4
	goto cr
Rf:
	bSR = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+4)))
	aKN = 63
	bSS = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+3)))
	tX = bSR&aKN | (oA<<18&1835008 | Eq<<12 | bSS&aKN<<6)
	iR = eG + 5
	goto cr
Rg:
	aKR = 6
	tX = oA<<24&50331648 | Eq<<18 | aKQ<<12 | aKP<<(uint(aKR)%32) | aKO
	iR = eG + aKR
	goto cr
Rh:
	bSX = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+1)))
	tY = iR + 2
	tZ = oB<<6&1984 | bSX&63
	goto aJ
Ri:
	bSZ = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+2)))
	tY = iR + 3
	tZ = bSZ&63 | (oB<<12&61440 | Er<<6)
	goto aJ
Rj:
	bS0 = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+3)))
	aKT = 63
	bS1 = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+2)))
	tY = iR + 4
	tZ = bS0&aKT | (oB<<18&1835008 | Er<<12 | bS1&aKT<<6)
	goto aJ
Ro:
	if j4^base.B2i32(aKX != 8) != 0 {
		goto v
	}
	goto B
Q8:
	if base.B2i32(uint32(eN-48) < uint32(aKx))|base.B2i32(uint32(eN&-33-65) < uint32(aKy))|base.B2i32(uint32(eN-65296) < uint32(aKx))|base.B2i32(uint32(eN-65313) < uint32(aKy)) != 0 {
		goto G
	}
	if j4^base.B2i32(uint32(eN-65351) < 4294967290) == 0 {
		goto B
	}
	goto v
Q7:
	bTo = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[19]))))
	aK3 = *(*int32)(unsafe.Add(a, uint32(bTo<<2)+uint32(_consts[20])))
	if base.B2i32(aK3 != 4)&(base.B2i32(127 < uint32(eN))|base.B2i32(aK3 != 5))^j4 == 0 {
		goto B
	}
	goto v
Q6:
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[19]))))
	if 253 < uint32((Rm-29)&255) {
		Rn = 0
		goto gJ
	}
	bTn = *(*int32)(unsafe.Add(a, uint32(Rm<<2)+uint32(_consts[20])))
	if bTn != 0 {
		Rn = 1
		goto gJ
	}
	Rn = base.B2i32(Rm == 1) & (aKw & base.B2i32(eN != 1564))
gJ:
	if Rn != j4 {
		goto B
	}
	goto v
Q5:
	aK1 = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[19]))))
	aK2 = *(*int32)(unsafe.Add(a, uint32(aK1<<2)+uint32(_consts[20])))
	if aK2 == 6 {
		Es = Rj
		goto ej
	}
	if aK2 == 0 {
		goto Rp
	}
	Es = 1
ej:
	if Es != j4 {
		goto B
	}
	goto v
Q4:
	bTl = int32(*(*uint16)(unsafe.Add(a, uint32(kx)+uint32(_consts[31]))))
	aK0 = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+2)))
	bTm = *(*int32)(unsafe.Add(a, uint32(bTl&4095<<2+10968288+int32(uint32(aK0)>>3)&28)))
	if (j4^int32(uint32(bTm)>>(uint(aK0)%32)))&1 != 0 {
		goto B
	}
	goto v
Q3:
	bTj = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+2)))
	bTk = int32(*(*uint16)(unsafe.Add(a, uint32(kx)+uint32(_consts[22]))))
	if j4^base.B2i32(bTj != int32(uint32(bTk)>>11)) == 0 {
		goto B
	}
	goto v
Q2:
	if base.B2i32(159 < uint32(eN)) == 0 {
		goto Rq
	}
	if j4^base.B2i32(eN&-2048 == 55296) == 0 {
		goto B
	}
	goto v
Q1:
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[19]))))
	aKZ = *(*int32)(unsafe.Add(a, uint32(Rl<<2)+uint32(_consts[20])))
	if base.B2i32(aKZ == 1)|base.B2i32(Rl == 12)|base.B2i32(aKZ == 3) != 0 {
		goto G
	}
	if j4^base.B2i32(Rl != 16) == 0 {
		goto B
	}
	goto v
Q0:
	if uint32(eN+-8192) < 11 {
		goto G
	}
	if base.B2i32(23 < uint32(aKC)) == 0 {
		goto Rb
	}
	goto gI
QZ:
	bTi = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[19]))))
	aKY = *(*int32)(unsafe.Add(a, uint32(bTi<<2)+uint32(_consts[20])))
	if aKY == 1 {
		goto G
	}
	if j4^base.B2i32(aKY != 3) == 0 {
		goto B
	}
	goto v
QY:
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+2)))
	bTf = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[21]))))
	if Rk == bTf {
		goto G
	}
	bTg = int32(*(*uint16)(unsafe.Add(a, uint32(kx)+uint32(_consts[22]))))
	bTh = *(*int32)(unsafe.Add(a, uint32(bTg&1023<<2+10967520+int32(uint32(Rk)>>3)&28)))
	if (j4^int32(uint32(bTh)>>(uint(Rk)%32)))&1 != 0 {
		goto B
	}
	goto v
QX:
	bTd = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+2)))
	bTe = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[21]))))
	if j4^base.B2i32(bTd != bTe) == 0 {
		goto B
	}
	goto v
QW:
	bTb = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+2)))
	bTc = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[19]))))
	if j4^base.B2i32(bTb != bTc) == 0 {
		goto B
	}
	goto v
QV:
	bS8 = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[19]))))
	bS9 = *(*int32)(unsafe.Add(a, uint32(bS8<<2)+uint32(_consts[20])))
	bTa = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+2)))
	if j4^base.B2i32(bS9 != bTa) == 0 {
		goto B
	}
	goto v
QU:
	aKX = int32(*(*uint8)(unsafe.Add(a, uint32(kx)+uint32(_consts[19]))))
	switch aKX - 5 {
	case 0, 4:
		goto G
	default:
		goto Ro
	}
Rq:
	if base.B2i32(eN == 36)|base.B2i32(eN == 64) != 0 {
		goto G
	}
	if j4^base.B2i32(eN != 96) == 0 {
		goto B
	}
	goto v
Rp:
	if aKE|(base.B2i32(eN == 1564)|base.B2i32(aK1 != 1)) != 0 {
		Es = Rj
		goto ej
	}
	Es = aKw
	goto ej
Q9:
	aK5 = base.B2i32(uint32(aKD) <= 7)
	goto Ra
Mj:
	aK7 = -993
	t0 = *(*int32)(unsafe.Add(a, uint32(d)))
	bTu = int32(*(*uint8)(unsafe.Add(a, uint32(t0)+1)))
	Rq = bTu << 8
	Rr = int32(*(*uint8)(unsafe.Add(a, uint32(t0)+2)))
	aK8 = t0 + Rq + Rr
	bTv = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if uint32(aK8) <= uint32(bTv) {
		ab = d
		ac = aK7
		goto a
	}
	bTw = int32(*(*uint8)(unsafe.Add(a, uint32(t0))))
	if bTw == 120 {
		Rt = t0
		Ru = Rq
		Rv = Rr
		goto gu
	}
	bTx = int32(*(*uint8)(unsafe.Add(a, uint32(aK8))))
	if bTx != 120 {
		ab = d
		ac = aK7
		goto a
	}
	Rt = t0
	Ru = Rq
	Rv = Rr
	goto gu
Mg:
	aK9 = base.B2i32(bX != -993)
	goto Mh
Mi:
	Rx = *(*int32)(unsafe.Add(a, uint32(d)))
	bTB = int32(*(*uint8)(unsafe.Add(a, uint32(Rx)+1)))
	bTC = int32(*(*uint8)(unsafe.Add(a, uint32(Rx)+2)))
	Ry = Rx + bTB<<8 + bTC
	*(*int32)(unsafe.Add(a, uint32(d))) = Ry
	aLa = 120
	bTD = int32(*(*uint8)(unsafe.Add(a, uint32(Ry))))
	if bTD != aLa {
		ab = d
		ac = 0
		goto a
	}
	bTE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aNM = az
	aNN = b2
	aNO = aA
	aNP = aB
	aNQ = aC
	aNR = aD
	aNS = aE
	aNT = bTE
	aNU = aLa
	aNV = d
	aNW = Ry
	aNX = aw
	aNY = bd
	aNZ = be
	aN0 = bf
	aN1 = bg
	aN2 = bh
	aN3 = aF
	aN4 = bY
	aN5 = aG
	aN6 = aH
	aN7 = b1
	aN8 = aI
	aN9 = b3
	aOa = bZ
	aOb = ax
	aOc = aJ
	aOd = aK
	aOe = b0
	aOf = aL
	aOg = aM
	aOh = aN
	aOi = aO
	aOj = b4
	aOk = aP
	aOl = aQ
	aOm = aR
	aOn = aS
	aOo = aT
	aOp = aU
	aOq = aV
	aOr = aW
	aOs = aX
	aOt = b5
	aOu = aY
	aOv = aZ
	aOw = cd
	aOx = ce
	aOy = a0
	aOz = a1
	aOA = a2
	aOB = a3
	aOC = a4
	aOD = b6
	aOE = b7
	aOF = b8
	aOG = b9
	aOH = a5
	aOI = a6
	aOJ = a7
	aOK = a8
	aOL = a9
	aOM = ba
	aON = bb
	aOO = bc
	aOP = ca
	aOQ = cb
	aOR = cc
	goto fo
Me:
	aLb = -993
	t1 = *(*int32)(unsafe.Add(a, uint32(d)))
	bTH = int32(*(*uint8)(unsafe.Add(a, uint32(t1)+1)))
	RA = bTH << 8
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(t1)+2)))
	aLc = t1 + RA + RB
	bTI = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if uint32(aLc) <= uint32(bTI) {
		ab = d
		ac = aLb
		goto a
	}
	bTJ = int32(*(*uint8)(unsafe.Add(a, uint32(t1))))
	if bTJ == 120 {
		RD = t1
		RE = RA
		RF = RB
		goto gt
	}
	bTK = int32(*(*uint8)(unsafe.Add(a, uint32(aLc))))
	if bTK != 120 {
		ab = d
		ac = aLb
		goto a
	}
	RD = t1
	RE = RA
	RF = RB
	goto gt
Mf:
	if bX == -998 {
		goto mM
	}
	ab = d
	ac = bX
	goto a
Mb:
	aLl = base.B2i32(uint32(aLk) <= 7)
	goto Mc
m0:
	aLp = 88
	base.MemoryCopy(m, d+aLp, b0+aLp, aLo)
	goto m1
mS:
	aNL = 88
	base.MemoryCopy(m, d+aNL, b0+aNL, aNK)
	goto mT
mO:
	dp = TR
	dq = TT
	dr = TU
	ds = TV
	dl = TW
	dt = TX
	d7 = 0
	du = yS
	d8 = aQ5
	d9 = TS
	d4 = TY
	ea = TZ
	eb = T1
	ec = T2
	ed = T3
	ee = T4
	dv = T5
	ef = T6
	dw = T7
	dx = T8
	eg = T9
	dy = Ua
	eh = Ub
	ei = Uc
	dz = Ud
	dA = Ue
	dB = Uf
	ej = Ug
	dC = Uh
	dm = Ui
	dD = Uj
	dE = Uk
	d5 = Ul
	dF = Um
	dG = Un
	dH = Uo
	dI = Up
	dJ = Uq
	dK = Ur
	dL = Us
	dM = Ut
	dN = Uu
	dO = Uv
	dP = Uw
	dQ = Ux
	ek = Uy
	el = Uz
	dR = UA
	dS = UB
	dT = UC
	dU = UD
	dV = UE
	em = UF
	en = UG
	d6 = UH
	eo = UI
	dW = UJ
	dX = UK
	dY = UL
	dZ = UM
	d0 = UN
	d1 = UO
	d2 = UP
	d3 = UQ
	ep = UR
	eq = US
	er = UT
	es = 1
	goto g
mN:
	bU2 = *(*int32)(unsafe.Add(a, uint32(d)))
	EF = bU2
Rr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bU3 = int32(*(*uint8)(unsafe.Add(a, uint32(EF)+2)))
	bU4 = int32(*(*uint8)(unsafe.Add(a, uint32(EF)+1)))
	EG = bU3 + (EF + bU4<<8)
	*(*int32)(unsafe.Add(a, uint32(d))) = EG
	bU5 = int32(*(*uint8)(unsafe.Add(a, uint32(EG))))
	if bU5 == 120 {
		EF = EG
		goto Rr
	}
	UU = EG
	goto dE
mE:
	aTc = wf - 1
	bVm = int32(*(*uint8)(unsafe.Add(a, uint32(aTc))))
	qC = aTc
	qD = bVm
	goto ak
mG:
	qC = kj
	qD = mJ<<6&1984 | yT
	goto ak
mH:
	bVo = int32(*(*uint8)(unsafe.Add(a, uint32(kj+2))))
	qC = kj
	qD = bVo&63 | (mJ<<12&61440 | yT<<6)
	goto ak
mI:
	bVp = int32(*(*uint8)(unsafe.Add(a, uint32(kj+3))))
	aTe = 63
	bVq = int32(*(*uint8)(unsafe.Add(a, uint32(kj+2))))
	qC = kj
	qD = bVp&aTe | (mJ<<18&1835008 | yT<<12 | bVq&aTe<<6)
	goto ak
mJ:
	qC = kj
	qD = mJ<<24&50331648 | yT<<18 | aTi<<12 | aTh<<6 | aTg
	goto ak
gK:
	goto mt
mu:
	bWa = *(*int32)(unsafe.Add(a, uint32(dl)+24))
	sa = *(*int32)(unsafe.Add(a, uint32(dl)+28))
	if 2147483647 <= uint32(sa) {
		goto Rs
	}
	aeM = sa << 1
Rt:
	aeN = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if uint32(aeN) <= uint32(int32(uint32(aeM)>>10)) {
		goto Ru
	}
	y2 = aeM
Rv:
	IU = aeL - bWa
	if uint32(y2-IU) < uint32(dm) {
		goto gK
	}
	bWb = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	bWc = *(*int32)(unsafe.Add(a, uint32(dl)))
	m.StepsLeft = c - 1
	y3 = m.T0[bWc].(func(*base.Module, int32, int32) int32)(m, y2, bWb)
	a = m.M
	c = m.StepsLeft
	bWd = m.ExcPending
	if bWd != 0 {
		goto ad
	}
	if y3 == 0 {
		goto eR
	}
	if IU != 0 {
		goto Rw
	}
Rx:
	bWf = *(*int32)(unsafe.Add(a, uint32(dl)+24))
	bWg = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	bWh = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	m.StepsLeft = c - 1
	m.T0[bWh].(func(*base.Module, int32, int32))(m, bWf, bWg)
	a = m.M
	c = m.StepsLeft
	bWi = m.ExcPending
	if bWi != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(dl)+28)) = y2
	*(*int32)(unsafe.Add(a, uint32(dl)+24)) = y3
	bbi = y3 + IU
	aeO = bbi + d5
	y4 = bbi
	bbj = y3 + y2
	goto mv
Rs:
	bbf = -2
	if sa != bbf {
		aeM = bbf
		goto Rt
	}
	goto eR
Ru:
	bbg = int32(uint32(sa) >> 10)
	if uint32(aeN) <= uint32(bbg) {
		goto gK
	}
	if sa&1023 != 0 {
		goto Ry
	}
	bbh = 0
Rz:
	y2 = bbh + sa + (aeN-bbg)<<10
	goto Rv
Ry:
	bbh = sa | -1024
	goto Rz
Rw:
	bWe = *(*int32)(unsafe.Add(a, uint32(dl)+24))
	base.MemoryCopy(m, y3, bWe, IU)
	goto Rx
mw:
	bbk = 56
	base.MemoryCopy(m, y4+bbk, aeO+bbk, dO)
	goto mx
jU:
	qE = ez
	goto jV
jW:
	qF = bWl
	goto jX
ct:
	if eW != 0 {
		goto cu
	}
	IV = *(*int32)(unsafe.Add(a, uint32(eD)+92))
	bbq = *(*int32)(unsafe.Add(a, uint32(eD)+148))
	if bbq != 0 {
		goto RA
	}
	bbC = *(*int32)(unsafe.Add(a, uint32(eD)+152))
	if uint32(IV-bbC) < uint32(ez) {
		goto cu
	}
	bWy = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	bWz = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+156)))
	if bWy != bWz {
		goto cu
	}
	if bbC == 1 {
		oD = eR
		k5 = eX
		o4 = eY
		oE = eZ
		eO = e0
		oF = fq
		hk = eD
		o5 = ez
		mL = eP
		iW = e1
		o6 = e2
		o7 = qE
		kz = e3
		o8 = e4
		pN = qF
		oG = eS
		o9 = eT
		fn = e5
		pa = e6
		pb = eQ
		pc = eU
		pd = e7
		pe = e8
		pf = eV
		pg = e9
		ph = fa
		pi = eW
		pj = fb
		pk = fc
		pl = fd
		oH = fe
		pm = ff
		pn = fg
		oI = fh
		po = fi
		pp = fj
		pq = fk
		goto H
	}
	bWA = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+1)))
	bWB = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+157)))
	if bWA == bWB {
		oD = eR
		k5 = eX
		o4 = eY
		oE = eZ
		eO = e0
		oF = fq
		hk = eD
		o5 = ez
		mL = eP
		iW = e1
		o6 = e2
		o7 = qE
		kz = e3
		o8 = e4
		pN = qF
		oG = eS
		o9 = eT
		fn = e5
		pa = e6
		pb = eQ
		pc = eU
		pd = e7
		pe = e8
		pf = eV
		pg = e9
		ph = fa
		pi = eW
		pj = fb
		pk = fc
		pl = fd
		oH = fe
		pm = ff
		pn = fg
		oI = fh
		po = fi
		pp = fj
		pq = fk
		goto H
	}
cu:
	bbD = 0
	if base.B2i32(eV < bbD)|base.B2i32(uint32(eP) < uint32(mK)) == bbD {
		goto RB
	}
	goto io
jZ:
	bWn = *(*int32)(unsafe.Add(a, uint32(eD)+140))
	*(*int32)(unsafe.Add(a, uint32(eD)+144)) = bWn
	mK = ez
	goto ct
dv:
	bbo = 0
	*(*int32)(unsafe.Add(a, uint32(eD)+144)) = bbo
	bbp = ez + 1
	if eS == bbo {
		mK = bbp
		goto ct
	}
	wh = bbp
RC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eP) <= uint32(wh) {
		mK = wh
		goto ct
	}
	bWm = int32(*(*int8)(unsafe.Add(a, uint32(wh))))
	if -65 < bWm {
		mK = wh
		goto ct
	}
	wh = wh + 1
	goto RC
jY:
	bbn = *(*int32)(unsafe.Add(a, uint32(eD)+124))
	if uint32(ez) < uint32(bbn) {
		mK = bbn
		goto ct
	}
	goto dv
RA:
	if uint32(IV) <= uint32(ez) {
		goto cu
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if base.B2i32(eQ == 0)|base.B2i32(uint32(oC) < 192) != 0 {
		pM = oC
		goto cv
	}
	bWo = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+1)))
	y5 = bWo & 63
	if oC&32 == 0 {
		goto RD
	}
	if oC&16 == 0 {
		goto RE
	}
	if oC&8 == 0 {
		goto RF
	}
	bWs = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+4)))
	aeP = 63
	bbs = bWs & aeP
	bWt = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+3)))
	bbt = bWt & aeP
	bWu = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+2)))
	bbu = bWu & aeP
	if oC&4 == 0 {
		goto RG
	}
	bWv = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+5)))
	pM = bWv&63 | (oC<<30&1073741824 | y5<<24 | bbu<<18 | bbt<<12 | bbs<<6)
cv:
	if bbq == 2 {
		goto RH
	}
	bbx = 1
	switch pM - 10 {
	case 0, 1, 2:
		qG = bbx
		goto ac
	case 3:
		goto RI
	default:
	}
	if uint32(pM-8232) < 2 {
		goto RJ
	}
	if pM == 133 {
		goto RK
	}
	bbB = 0
RL:
	if bbB != 0 {
		oD = eR
		k5 = eX
		o4 = eY
		oE = eZ
		eO = e0
		oF = fq
		hk = eD
		o5 = ez
		mL = eP
		iW = e1
		o6 = e2
		o7 = qE
		kz = e3
		o8 = e4
		pN = qF
		oG = eS
		o9 = eT
		fn = e5
		pa = e6
		pb = eQ
		pc = eU
		pd = e7
		pe = e8
		pf = eV
		pg = e9
		ph = fa
		pi = eW
		pj = fb
		pk = fc
		pl = fd
		oH = fe
		pm = ff
		pn = fg
		oI = fh
		po = fi
		pp = fj
		pq = fk
		goto H
	}
	goto cu
RD:
	pM = oC<<6&1984 | y5
	goto cv
RE:
	bWp = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+2)))
	pM = bWp&63 | (oC<<12&61440 | y5<<6)
	goto cv
RF:
	bWq = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+3)))
	bbr = 63
	bWr = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+2)))
	pM = bWq&bbr | (oC<<18&1835008 | y5<<12 | bWr&bbr<<6)
	goto cv
RG:
	pM = oC<<24&50331648 | y5<<18 | bbu<<12 | bbt<<6 | bbs
	goto cv
gL:
	bbB = bbA
	goto RL
ac:
	*(*int32)(unsafe.Add(a, uint32(eU))) = qG
	bbA = 1
	goto gL
RH:
	bbv = 1
	switch pM - 10 {
	case 0:
		qG = bbv
		goto ac
	default:
		bbA = 0
		goto gL
	case 3:
	}
	if uint32(IV-1) <= uint32(ez) {
		qG = bbv
		goto ac
	}
	bWw = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+1)))
	if bWw == 10 {
		goto RM
	}
	bbw = 1
RN:
	qG = bbw
	goto ac
RM:
	bbw = 2
	goto RN
RJ:
	qG = 3
	goto ac
RK:
	if eQ != 0 {
		goto RO
	}
	bbz = 1
RP:
	qG = bbz
	goto ac
RI:
	if uint32(IV-1) <= uint32(ez) {
		qG = bbx
		goto ac
	}
	bWx = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+1)))
	if bWx == 10 {
		goto RQ
	}
	bby = 1
RR:
	qG = bby
	goto ac
RQ:
	bby = 2
	goto RR
RO:
	bbz = 2
	goto RP
RB:
	if uint32(mK) <= uint32(eT) {
		goto do
	}
	bWC = int32(*(*uint8)(unsafe.Add(a, uint32(mK-1))))
	if base.B2i32(bWC != 13)|base.B2i32(uint32(eP) <= uint32(mK)) != 0 {
		goto do
	}
	bWD = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	if bWD != 10 {
		goto do
	}
	bWE = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+73)))
	if bWE&8 != 0 {
		goto do
	}
	bWF = *(*int32)(unsafe.Add(a, uint32(eD)+152))
	bbE = 2
	bWG = *(*int32)(unsafe.Add(a, uint32(eD)+148))
	bbF = mK + (base.B2i32(bWF == bbE) | base.B2i32(uint32(bWG-1) < uint32(bbE)))
RS:
	*(*int32)(unsafe.Add(a, uint32(eD)+112)) = 0
	pQ = eR
	ws = eX
	sf = eY
	wt = eZ
	qO = e0
	ex = eD
	eB = bbF
	sg = eP
	sh = e1
	wu = e2
	wv = qE
	ww = e3
	qP = e4
	wx = qF
	qQ = eS
	wy = eT
	wz = e5
	ps = e6
	kA = eQ
	pt = eU
	oK = hh
	oL = hi
	qR = e7
	iS = e8
	wA = eV
	kB = e9
	si = fa
	sj = eW
	k6 = fb
	k7 = fc
	qS = fd
	wB = fe
	sk = ff
	sl = fg
	wC = fh
	wD = fi
	sm = fj
	sn = fk
	JV = hj
	goto h6
do:
	bbF = mK
	goto RS
in:
	wi = mL
RT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
RU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aeQ = 0
RV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bbG = aeQ + wi
	bbH = bbG + 1
	if uint32(kz) <= uint32(bbH) {
		goto im
	}
	y6 = aeQ + 1
	bWH = int32(*(*int8)(unsafe.Add(a, uint32(bbH))))
	if bWH < -64 {
		aeQ = y6
		goto RV
	}
	iw = y6 + wi
	*(*int32)(unsafe.Add(a, uint32(hk)+88)) = iw
	aeR = oI - wi - y6
	hl = iw
RW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aeR == 0 {
		goto RX
	}
	IW = aeR - 1
	oJ = int32(*(*int8)(unsafe.Add(a, uint32(hl))))
	if 0 <= oJ {
		I0 = IW
		I1 = hl
		goto dp
	}
	if uint32(oJ) <= 4294967231 {
		goto RY
	}
	if 4294967294 <= uint32(oJ) {
		goto RZ
	}
	bbI = oJ & 255
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(bbI&63)+uint32(_consts[0]))))
	if uint32(IW) < uint32(wj) {
		goto R0
	}
R1:
	IX = hl + 1
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+1)))
	if sb&192 != 128 {
		goto R2
	}
	aeS = IW - wj
	switch wj - 1 {
	case 0:
		goto R3
	case 1:
		goto R4
	case 2:
		goto R5
	case 3:
		goto R6
	case 4:
		goto R7
	default:
	}
	if uint32(wj) < 4 {
		goto gM
	}
	aeV = IX
	aeW = -14
gN:
	*(*int32)(unsafe.Add(a, uint32(fn))) = aeV - (iw + wj)
	iM = aeW
w:
	if iM == 0 {
		goto R8
	}
	if 0 <= iM {
		goto RU
	}
	bbL = *(*int32)(unsafe.Add(a, uint32(fn)))
	bbM = wi + bbL
	bbN = bbM + y6
	*(*int32)(unsafe.Add(a, uint32(hk)+92)) = bbN
	if bbL == 0 {
		wi = bbN
		goto RT
	}
	Jo = oD
	Jp = k5
	Jq = o4
	Jr = oE
	Js = eO
	Jt = 3
	zr = hk
	Ju = iw
	Jv = y6 + bbM
	Jw = iW
	Jx = o6
	Jy = kz
	Jz = o8
	JA = oG
	JB = o9
	JC = fn
	JD = pa
	JE = pb
	JF = pc
	JG = pd
	JH = pe
	JI = pf
	JJ = pg
	JK = ph
	JL = pi
	JM = pj
	JN = pk
	JO = pl
	JP = oH
	JQ = pm
	JR = pn
	JS = oI
	zs = po
	JT = pp
	JU = pq
	goto ew
gO:
	*(*int32)(unsafe.Add(a, uint32(fn))) = hl - iw
	iM = -10
	goto w
R9:
	*(*int32)(unsafe.Add(a, uint32(fn))) = hl - iw
	iM = -9
	goto w
ek:
	goto R9
RX:
	iM = 0
	goto w
dp:
	aeR = I0
	hl = I1 + 1
	goto RW
RY:
	*(*int32)(unsafe.Add(a, uint32(fn))) = hl - iw
	iM = -22
	goto w
RZ:
	*(*int32)(unsafe.Add(a, uint32(fn))) = hl - iw
	iM = -23
	goto w
gM:
	I0 = aeS
	I1 = IX
	goto dp
Sa:
	I0 = aeS
	I1 = IY
	goto dp
Sb:
	I0 = aeS
	I1 = IZ
	goto dp
Sc:
	iM = -3 - bbJ&255
	goto w
R0:
	*(*int32)(unsafe.Add(a, uint32(fn))) = hl - iw
	bbJ = wj + (IW ^ -1)
	if uint32(bbJ&255) < 5 {
		goto Sc
	}
	goto R1
R2:
	*(*int32)(unsafe.Add(a, uint32(fn))) = IX + (iw ^ -1)
	iM = -8
	goto w
R7:
	bWO = int32(*(*int8)(unsafe.Add(a, uint32(hl)+2)))
	if -64 <= bWO {
		goto ek
	}
	bWP = int32(*(*int8)(unsafe.Add(a, uint32(hl)+3)))
	if -64 <= bWP {
		goto gO
	}
	bWQ = int32(*(*int8)(unsafe.Add(a, uint32(hl)+4)))
	if -64 <= bWQ {
		goto Sd
	}
	aeU = hl + 5
	bWR = int32(*(*int8)(unsafe.Add(a, uint32(hl)+5)))
	if -64 <= bWR {
		goto Se
	}
	if sb&60|base.B2i32(oJ != -4) != 0 {
		aeV = aeU
		aeW = -14
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = aeU - iw - 5
	iM = -21
	goto w
R6:
	bWL = int32(*(*int8)(unsafe.Add(a, uint32(hl)+2)))
	if -64 <= bWL {
		goto ek
	}
	bWM = int32(*(*int8)(unsafe.Add(a, uint32(hl)+3)))
	if -64 <= bWM {
		goto gO
	}
	aeT = hl + 4
	bWN = int32(*(*int8)(unsafe.Add(a, uint32(hl)+4)))
	if -64 <= bWN {
		goto Sf
	}
	if sb&56|base.B2i32(oJ != -8) != 0 {
		aeV = aeT
		aeW = -13
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = aeT - iw - 4
	iM = -20
	goto w
R5:
	bWJ = int32(*(*int8)(unsafe.Add(a, uint32(hl)+2)))
	if -64 <= bWJ {
		goto ek
	}
	IZ = hl + 3
	bWK = int32(*(*int8)(unsafe.Add(a, uint32(hl)+3)))
	if -64 <= bWK {
		goto Sg
	}
	if sb&48|base.B2i32(oJ != -16) == 0 {
		goto Sh
	}
	bbK = -12
	if (base.B2i32(oJ != bbK)|base.B2i32(uint32(sb) < 144))&base.B2i32(uint32(oJ) <= uint32(bbK)) != 0 {
		goto Sb
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = IZ - iw - 3
	iM = -15
	goto w
R4:
	IY = hl + 2
	bWI = int32(*(*int8)(unsafe.Add(a, uint32(hl)+2)))
	if -64 <= bWI {
		goto Si
	}
	if sb&32|base.B2i32(oJ != -32) == 0 {
		goto Sj
	}
	if base.B2i32(oJ != -19)|base.B2i32(uint32(sb) < 160) != 0 {
		goto Sa
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = IY - iw - 2
	iM = -16
	goto w
R3:
	if bbI&62 != 0 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = IX + (iw ^ -1)
	iM = -17
	goto w
Si:
	*(*int32)(unsafe.Add(a, uint32(fn))) = IY - iw - 2
	iM = -9
	goto w
Sj:
	*(*int32)(unsafe.Add(a, uint32(fn))) = IY - iw - 2
	iM = -18
	goto w
Sg:
	*(*int32)(unsafe.Add(a, uint32(fn))) = IZ - iw - 3
	iM = -10
	goto w
Sh:
	*(*int32)(unsafe.Add(a, uint32(fn))) = IZ - iw - 3
	iM = -19
	goto w
Sf:
	*(*int32)(unsafe.Add(a, uint32(fn))) = aeT - iw - 4
	iM = -11
	goto w
Sd:
	*(*int32)(unsafe.Add(a, uint32(fn))) = hl - iw
	iM = -11
	goto w
Se:
	*(*int32)(unsafe.Add(a, uint32(fn))) = aeU - iw - 5
	iM = -12
	goto w
R8:
	*(*int32)(unsafe.Add(a, uint32(hk)+92)) = kz
	Jo = oD
	Jp = k5
	Jq = o4
	Jr = oE
	Js = eO
	Jt = 1
	zr = hk
	Ju = iw
	Jv = kz
	Jw = iW
	Jx = o6
	Jy = kz
	Jz = o8
	JA = oG
	JB = o9
	JC = fn
	JD = pa
	JE = pb
	JF = pc
	JG = pd
	JH = pe
	JI = pf
	JJ = pg
	JK = ph
	JL = pi
	JM = pj
	JN = pk
	JO = pl
	JP = oH
	JQ = pm
	JR = pn
	JS = oI
	zs = po
	JT = pp
	JU = pq
	goto ew
ii:
	bWU = base.I32_div_s(bbQ, int32(2))
	aeZ = bWU + 1
	goto ij
ik:
	bbT = bbR
	goto il
ie:
	base.MemoryCopy(m, ae1, iW, ae0)
	goto ig
ib:
	if I2 == 0 {
		bbY = -1
		*(*int32)(unsafe.Add(a, uint32(eO)+52)) = bbY
		i0 = bbY
		i1 = hk
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(eO)+32)) = k5
	*(*int32)(unsafe.Add(a, uint32(eO)+16)) = iW
	bbV = -2
	*(*int32)(unsafe.Add(a, uint32(eO)+52)) = bbV
	bbW = aeY - iW
	*(*int32)(unsafe.Add(a, uint32(eO)+60)) = bbW
	bbX = I2 - iW
	*(*int32)(unsafe.Add(a, uint32(eO)+56)) = bbX
	*(*int32)(unsafe.Add(a, uint32(eO)+44)) = bbX
	*(*int32)(unsafe.Add(a, uint32(eO)+40)) = bbW
	*(*int32)(unsafe.Add(a, uint32(eO)+36)) = pN - iW
	i0 = bbV
	i1 = hk
	goto y
}
