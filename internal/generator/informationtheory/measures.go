package informationtheory

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func measureConcepts() []infoGen {
	return []infoGen{
		{id: "info.meas.joint_conditional", label: "Entropia de Shannon conjunta e condicional", kps: [3]kpFunc{genJCJoint, genJCCond, genJCChain}},
		{id: "info.meas.chain_rules", label: "Regras da cadeia para entropia e informação", kps: [3]kpFunc{genCRBlock, genCRExtend, genCRMI}},
		{id: "info.meas.mutual_information", label: "Informação mútua e simetria", kps: [3]kpFunc{genMIEntropies, genMITable, genMIChain}},
		{id: "info.meas.conditional_mi", label: "Informação mútua condicional e regra da cadeia", kps: [3]kpFunc{genCMIDiff, genCMISym, genCMIExpand}},
		{id: "info.meas.kl_gibbs", label: "Divergência de Kullback-Leibler e desigualdade de Gibbs", kps: [3]kpFunc{genKLBinaryBits, genKLUniform, genKLBinaryNats}},
		{id: "info.meas.jensen_logsum", label: "Desigualdades de Jensen e log-soma na teoria da informação", kps: [3]kpFunc{genJLJensen, genJLLhs, genJLRhs}},
		{id: "info.meas.conditioning_reduces", label: "O condicionamento reduz a entropia e a subaditividade", kps: [3]kpFunc{genCReducesGap, genCSubadditivity, genCReducesMore}},
		{id: "info.meas.data_processing", label: "Cadeias de Markov e a desigualdade de processamento de dados", kps: [3]kpFunc{genDPCascadeI, genDPEffective, genDPKL}},
		{id: "info.meas.fano_inequality", label: "Desigualdade de Fano e limites de erro", kps: [3]kpFunc{genFanoUpper, genFanoLower, genFanoBinary}},
		{id: "info.meas.entropy_rate", label: "Taxa de entropia de processos estocásticos estacionários", kps: [3]kpFunc{genERIid, genERMarkov, genERBlock}},
	}
}

func genJCJoint(concept string, kp int) generator.Problem {
	a, b, c, d := limit(1, 9), limit(1, 9), limit(1, 9), limit(1, 9)
	t := a + b + c + d
	eps := []int{a, b, c, d}
	sum := 0.0
	for _, v := range eps {
		sum += float64(v) * log2(float64(v))
	}
	h := log2(float64(t)) - sum/float64(t)
	ans := f3(h)
	q := fmt.Sprintf("Uma distribuição conjunta sobre duas variáveis binárias tem contagens conjuntas %d, %d, %d e %d em uma amostra de %d tentativas. Calcule a entropia de Shannon conjunta H(X,Y) em bits. Arredonde para 3 casas decimais.", a, b, c, d, t)
	ex := fmt.Sprintf("Use H(X,Y) = log2(%d) - (1/%d) vezes a soma de contagem log2(contagem) sobre as quatro células, obtendo o total %s bits.", t, t, ans)
	return mk(concept, "jc_joint_table", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c), "d": i2s(d)})
}

func genJCCond(concept string, kp int) generator.Problem {
	a, b, c, d := limit(1, 9), limit(1, 9), limit(1, 9), limit(1, 9)
	t := a + b + c + d
	row0, row1 := a+b, c+d
	hxy := log2(float64(t)) - (float64(a)*log2(float64(a))+float64(b)*log2(float64(b))+float64(c)*log2(float64(c))+float64(d)*log2(float64(d)))/float64(t)
	hx := log2(float64(t)) - (float64(row0)*log2(float64(row0))+float64(row1)*log2(float64(row1)))/float64(t)
	ans := f3(hxy - hx)
	q := fmt.Sprintf("Uma distribuição conjunta tem contagens %d, %d na linha X=0 e contagens %d, %d na linha X=1, em %d tentativas. Calcule a entropia condicional H(Y|X) em bits. Arredonde para 3 casas decimais.", a, b, c, d, t)
	ex := fmt.Sprintf("Primeiro H(X,Y) é %.4f bits e H(X) a partir dos totais das linhas %d e %d é %.4f bits, então H(Y|X) = H(X,Y) - H(X) = %s bits.", hxy, row0, row1, hx, ans)
	return mk(concept, "jc_cond_table", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c), "d": i2s(d)})
}

func genJCChain(concept string, kp int) generator.Problem {
	hx := limit(2, 8)
	hy := limit(1, 6)
	hxy := hx + hy
	ans := f3(float64(hxy - hx))
	q := fmt.Sprintf("Para variáveis conjuntamente distribuídas são dados H(X) = %d bits e H(X,Y) = %d bits. Calcule H(Y|X) em bits. Arredonde para 3 casas decimais.", hx, hxy)
	ex := fmt.Sprintf("A identidade H(X,Y) = H(X) + H(Y|X) dá H(Y|X) = %d - %d = %s bits.", hxy, hx, ans)
	return mk(concept, "jc_chain_remainder", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hxy": i2s(hxy)})
}

func genCRBlock(concept string, kp int) generator.Problem {
	h := limit(1, 20)
	n := limit(2, 50)
	ans := f3(float64(n * h))
	q := fmt.Sprintf("Uma fonte tem entropia %d bits por símbolo e produz %d símbolos independentes. Use a regra da cadeia para variáveis iid para calcular a entropia conjunta do bloco em bits. Arredonde para 3 casas decimais.", h, n)
	ex := fmt.Sprintf("A independência faz cada termo condicional igual a %d bits, então a regra da cadeia soma %d cópias e dá %s bits.", h, n, ans)
	return mk(concept, "cr_iid_block", kp, q, ans, ex, "bits", map[string]string{"h": i2s(h), "n": i2s(n)})
}

func genCRExtend(concept string, kp int) generator.Problem {
	a := limit(1, 100)
	b := limit(1, 100)
	hxyz := a + b
	ans := f3(float64(hxyz - a))
	_ = b
	q := fmt.Sprintf("Para variáveis aleatórias são dados H(X|Z) = %d bits e H(X,Y|Z) = %d bits. Use a regra da cadeia para calcular H(Y|X,Z) em bits. Arredonde para 3 casas decimais.", a, hxyz)
	ex := fmt.Sprintf("A regra da cadeia condicional afirma que H(X,Y|Z) = H(X|Z) + H(Y|X,Z), então H(Y|X,Z) = %d - %d = %s bits.", hxyz, a, ans)
	return mk(concept, "cr_extend_conditional", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "hxyz": i2s(hxyz)})
}

func genCRMI(concept string, kp int) generator.Problem {
	a := limit(1, 100)
	b := limit(1, 100)
	tot := a + b
	ans := f3(float64(tot - a))
	_ = b
	q := fmt.Sprintf("Você recebe I(X1;Y) = %d bits. A regra da cadeia também fornece I(X1,X2;Y) = %d bits. Calcule I(X2;Y|X1) em bits. Arredonde para 3 casas decimais.", a, tot)
	ex := fmt.Sprintf("A regra da cadeia da informação mútua fornece I(X2;Y|X1) = I(X1,X2;Y) - I(X1;Y) = %d - %d = %s bits.", tot, a, ans)
	return mk(concept, "cr_mi_chain", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "tot": i2s(tot)})
}

func genMIEntropies(concept string, kp int) generator.Problem {
	hx := limit(2, 50)
	hy := limit(2, 50)
	lo := hx
	if hy > lo {
		lo = hy
	}
	hxy := limit(lo, hx+hy)
	ans := f3(float64(hx + hy - hxy))
	q := fmt.Sprintf("Você recebe H(X) = %d bits, H(Y) = %d bits e H(X,Y) = %d bits. Calcule a informação mútua I(X;Y) em bits. Arredonde para 3 casas decimais.", hx, hy, hxy)
	ex := fmt.Sprintf("Use I(X;Y) = H(X) + H(Y) - H(X,Y) = %d + %d - %d = %s bits.", hx, hy, hxy, ans)
	return mk(concept, "mi_from_entropies", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hy": i2s(hy), "hxy": i2s(hxy)})
}

func genMITable(concept string, kp int) generator.Problem {
	a, b, c, d := limit(1, 9), limit(1, 9), limit(1, 9), limit(1, 9)
	t := a + b + c + d
	px0, px1 := float64(a+c)/float64(t), float64(b+d)/float64(t)
	py0, py1 := float64(a+b)/float64(t), float64(c+d)/float64(t)
	ps := []float64{float64(a) / float64(t), float64(b) / float64(t), float64(c) / float64(t), float64(d) / float64(t)}
	mx := []float64{px0, px0, px1, px1}
	my := []float64{py0, py1, py0, py1}
	mi := 0.0
	for i := range ps {
		if ps[i] > 0 {
			mi += ps[i] * log2(ps[i]/(mx[i]*my[i]))
		}
	}
	ans := f3(mi)
	q := fmt.Sprintf("Uma distribuição conjunta sobre duas variáveis binárias tem contagens %d, %d, %d e %d em uma tabela de %d observações. Calcule a informação mútua I(X;Y) em bits. Arredonde para 3 casas decimais.", a, b, c, d, t)
	ex := fmt.Sprintf("Forme as marginais a partir dos totais de linha e coluna e some p(x,y) log2(p(x,y)/(p(x)p(y))) para obter %s bits.", ans)
	return mk(concept, "mi_joint_table", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c), "d": i2s(d)})
}

func genMIChain(concept string, kp int) generator.Problem {
	a := limit(1, 100)
	b := limit(1, 100)
	tot := a + b
	ans := f3(float64(tot - a))
	_ = b
	q := fmt.Sprintf("Você recebe I(X;Y) = %d bits e I(X;Y,Z) = %d bits. Calcule a informação mútua condicional I(X;Z|Y) em bits. Arredonde para 3 casas decimais.", a, tot)
	ex := fmt.Sprintf("A regra da cadeia I(X;Y,Z) = I(X;Y) + I(X;Z|Y) rearranjada dá %d - %d = %s bits.", tot, a, ans)
	return mk(concept, "mi_chain_conditional", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "tot": i2s(tot)})
}

func genCMIDiff(concept string, kp int) generator.Problem {
	a := limit(3, 100)
	d := limit(1, a-1)
	ans := f3(float64(a - d))
	q := fmt.Sprintf("Você recebe H(X|Z) = %d bits e H(X|Y,Z) = %d bits. Calcule a informação mútua condicional I(X;Y|Z) em bits. Arredonde para 3 casas decimais.", a, d)
	ex := fmt.Sprintf("Por definição, I(X;Y|Z) = H(X|Z) - H(X|Y,Z) = %d - %d = %s bits.", a, d, ans)
	return mk(concept, "cmi_cond_difference", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "d": i2s(d)})
}

func genCMISym(concept string, kp int) generator.Problem {
	hxz := limit(2, 50)
	hyz := limit(2, 50)
	lo := hxz
	if hyz > lo {
		lo = hyz
	}
	hxyz := limit(lo, hxz+hyz)
	ans := f3(float64(hxz + hyz - hxyz))
	q := fmt.Sprintf("Você recebe H(X|Z) = %d bits, H(Y|Z) = %d bits e H(X,Y|Z) = %d bits. Calcule I(X;Y|Z) em bits. Arredonde para 3 casas decimais.", hxz, hyz, hxyz)
	ex := fmt.Sprintf("A forma simétrica I(X;Y|Z) = H(X|Z) + H(Y|Z) - H(X,Y|Z) dá %d + %d - %d = %s bits.", hxz, hyz, hxyz, ans)
	return mk(concept, "cmi_symmetric_form", kp, q, ans, ex, "bits", map[string]string{"hxz": i2s(hxz), "hyz": i2s(hyz), "hxyz": i2s(hxyz)})
}

func genCMIExpand(concept string, kp int) generator.Problem {
	hz := limit(1, 20)
	a := limit(2, 30)
	b := limit(2, 30)
	lo := a
	if b > lo {
		lo = b
	}
	c := limit(lo, a+b)
	hxz := a + hz
	hyz := b + hz
	hxyz := c + hz
	ans := f3(float64(hxz + hyz - hxyz - hz))
	q := fmt.Sprintf("Você recebe H(X,Z) = %d bits, H(Y,Z) = %d bits, H(X,Y,Z) = %d bits e H(Z) = %d bits. Calcule I(X;Y|Z) em bits. Arredonde para 3 casas decimais.", hxz, hyz, hxyz, hz)
	ex := fmt.Sprintf("Expanda I(X;Y|Z) = H(X,Z) + H(Y,Z) - H(X,Y,Z) - H(Z) = %d + %d - %d - %d = %s bits.", hxz, hyz, hxyz, hz, ans)
	return mk(concept, "cmi_expand", kp, q, ans, ex, "bits", map[string]string{"hxz": i2s(hxz), "hyz": i2s(hyz), "hxyz": i2s(hxyz), "hz": i2s(hz)})
}

func genKLBinaryBits(concept string, kp int) generator.Problem {
	den := pickDen()
	pn := limit(1, den-1)
	qn := limit(1, den-1)
	for qn == pn {
		qn = limit(1, den-1)
	}
	d := klBinary(float64(pn)/float64(den), float64(qn)/float64(den))
	ans := f3(d)
	q := fmt.Sprintf("Duas distribuições de Bernoulli têm parâmetros p = %d/%d e q = %d/%d. Calcule a divergência de Kullback-Leibler D(p||q) em bits. Arredonde para 3 casas decimais.", pn, den, qn, den)
	ex := fmt.Sprintf("Some p log2(p/q) + (1-p) log2((1-p)/(1-q)) com p = %d/%d e q = %d/%d para obter %s bits, que é não negativo pela desigualdade de Gibbs.", pn, den, qn, den, ans)
	return mk(concept, "kl_binary_bits", kp, q, ans, ex, "bits", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "den": i2s(den)})
}

func genKLUniform(concept string, kp int) generator.Problem {
	c1, c2, c3, c4 := limit(1, 30), limit(1, 30), limit(1, 30), limit(1, 30)
	t := c1 + c2 + c3 + c4
	h := h2Multi([]int{c1, c2, c3, c4}, t)
	ans := f3(log2(4) - h)
	q := fmt.Sprintf("Uma distribuição sobre 4 símbolos tem contagens %d, %d, %d e %d em %d tentativas. Calcule sua divergência de Kullback-Leibler em relação à distribuição uniforme em bits. Arredonde para 3 casas decimais.", c1, c2, c3, c4, t)
	ex := fmt.Sprintf("D(p||uniforme) = log2(4) - H(p); com H(p) = %.4f bits a divergência é %s bits, confirmando a desigualdade de Gibbs.", h, ans)
	return mk(concept, "kl_uniform", kp, q, ans, ex, "bits", map[string]string{"c1": i2s(c1), "c2": i2s(c2), "c3": i2s(c3), "c4": i2s(c4)})
}

func genKLBinaryNats(concept string, kp int) generator.Problem {
	den := pickDen()
	pn := limit(1, den-1)
	qn := limit(1, den-1)
	for qn == pn {
		qn = limit(1, den-1)
	}
	p, q := float64(pn)/float64(den), float64(qn)/float64(den)
	d := 0.0
	if p > 0 {
		d += p * math.Log(p/q)
	}
	if p < 1 {
		d += (1 - p) * math.Log((1-p)/(1-q))
	}
	ans := f3(d)
	qq := fmt.Sprintf("Duas distribuições de Bernoulli têm parâmetros p = %d/%d e q = %d/%d. Calcule a divergência de Kullback-Leibler D(p||q) em nats. Arredonde para 3 casas decimais.", pn, den, qn, den)
	ex := fmt.Sprintf("Use logaritmos naturais em D(p||q) = p ln(p/q) + (1-p) ln((1-p)/(1-q)) com p = %d/%d e q = %d/%d para obter %s nats.", pn, den, qn, den, ans)
	return mk(concept, "kl_binary_nats", kp, qq, ans, ex, "nats", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "den": i2s(den)})
}

func genJLJensen(concept string, kp int) generator.Problem {
	den := pickDen()
	pn := limit(1, den/2-1)
	qn := limit(den/2+1, den-1)
	ln := limit(1, 3) // lambda = ln/4
	lam := float64(ln) / 4
	p, q := float64(pn)/float64(den), float64(qn)/float64(den)
	r := lam*p + (1-lam)*q
	gap := h2(r) - lam*h2(p) - (1-lam)*h2(q)
	ans := f3(gap)
	qq := fmt.Sprintf("Duas distribuições binárias têm p = %d/%d e q = %d/%d, e são misturadas com peso lambda = %d/4 em p. Calcule a lacuna de concavidade H(lambda p + (1-lambda)q) - lambda H(p) - (1-lambda)H(q) em bits. Arredonde para 3 casas decimais.", pn, den, qn, den, ln)
	ex := fmt.Sprintf("Calcule H da mistura e subtraia a média ponderada das duas entropias; a concavidade da entropia faz a lacuna ser %s bits, que é não negativa.", ans)
	return mk(concept, "jl_jensen_gap", kp, qq, ans, ex, "bits", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "den": i2s(den), "ln": i2s(ln)})
}

func genJLLhs(concept string, kp int) generator.Problem {
	a1, a2 := limit(1, 30), limit(1, 30)
	b1, b2 := limit(1, 30), limit(1, 30)
	val := float64(a1)*log2(float64(a1)/float64(b1)) + float64(a2)*log2(float64(a2)/float64(b2))
	ans := f3(val)
	q := fmt.Sprintf("Dados pesos positivos a1 = %d, a2 = %d, b1 = %d e b2 = %d, calcule o lado esquerdo da soma logarítmica a1 log2(a1/b1) + a2 log2(a2/b2) em bits. Arredonde para 3 casas decimais.", a1, a2, b1, b2)
	ex := fmt.Sprintf("Avalie %d log2(%d/%d) + %d log2(%d/%d) = %s bits.", a1, a1, b1, a2, a2, b2, ans)
	return mk(concept, "jl_logsum_lhs", kp, q, ans, ex, "bits", map[string]string{"a1": i2s(a1), "a2": i2s(a2), "b1": i2s(b1), "b2": i2s(b2)})
}

func genJLRhs(concept string, kp int) generator.Problem {
	a := limit(2, 200)
	b := limit(1, 150)
	val := float64(a) * log2(float64(a)/float64(b))
	ans := f3(val)
	q := fmt.Sprintf("Na desigualdade da soma logarítmica o lado direito é A log2(A/B) com A = %d e B = %d. Calcule essa quantidade em bits. Arredonde para 3 casas decimais.", a, b)
	ex := fmt.Sprintf("Substitua os totais para obter %d log2(%d/%d) = %s bits.", a, a, b, ans)
	return mk(concept, "jl_logsum_rhs", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b)})
}

func genCReducesGap(concept string, kp int) generator.Problem {
	hx := limit(4, 200)
	hc := limit(1, hx-1)
	ans := f3(float64(hx - hc))
	q := fmt.Sprintf("Você recebe H(X) = %d bits e H(X|Y) = %d bits. Calcule a redução H(X) - H(X|Y) em bits. Arredonde para 3 casas decimais.", hx, hc)
	ex := fmt.Sprintf("O condicionamento não pode aumentar a entropia, então a redução é %d - %d = %s bits, igual a I(X;Y).", hx, hc, ans)
	return mk(concept, "conditioning_gap", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hc": i2s(hc)})
}

func genCSubadditivity(concept string, kp int) generator.Problem {
	hx := limit(3, 50)
	hy := limit(3, 50)
	mi := limit(0, 2)
	hxy := hx + hy - mi
	ans := f3(float64(hx + hy - hxy))
	q := fmt.Sprintf("Você recebe H(X) = %d bits, H(Y) = %d bits e H(X,Y) = %d bits. Calcule a folga de subaditividade H(X) + H(Y) - H(X,Y) em bits. Arredonde para 3 casas decimais.", hx, hy, hxy)
	ex := fmt.Sprintf("Subtraia a entropia conjunta: %d + %d - %d = %s bits, que é não negativa pela subaditividade.", hx, hy, hxy, ans)
	return mk(concept, "conditioning_subadditivity", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hy": i2s(hy), "hxy": i2s(hxy)})
}

func genCReducesMore(concept string, kp int) generator.Problem {
	a := limit(4, 200)
	b := limit(1, a-1)
	ans := f3(float64(a - b))
	q := fmt.Sprintf("Você recebe H(X|Y) = %d bits e H(X|Y,Z) = %d bits. Calcule quanto o condicionamento adicional em Z reduz a entropia em bits. Arredonde para 3 casas decimais.", a, b)
	ex := fmt.Sprintf("Subtraia H(X|Y,Z) de H(X|Y): %d - %d = %s bits, igual a I(X;Z|Y) e não negativo.", a, b, ans)
	return mk(concept, "conditioning_more", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b)})
}

func genDPCascadeI(concept string, kp int) generator.Problem {
	den := pickDen()
	e1n := limit(1, den/4)
	e2n := limit(1, den/4)
	e1, e2 := float64(e1n)/float64(den), float64(e2n)/float64(den)
	e := e1 + e2 - 2*e1*e2
	val := 1 - h2(e)
	ans := f3(val)
	q := fmt.Sprintf("Um bit justo passa por dois canais binários simétricos independentes em série, com probabilidades de cruzamento %d/%d e %d/%d. Calcule a informação mútua I(X;Z) entre a entrada e a saída final em bits. Arredonde para 3 casas decimais.", e1n, den, e2n, den)
	ex := fmt.Sprintf("A cascata é um BSC com erro efetivo e = %d/%d + %d/%d - 2(%d/%d)(%d/%d) = %.4f; com entrada uniforme I(X;Z) = 1 - h2(e) = %s bits.", e1n, den, e2n, den, e1n, den, e2n, den, e, ans)
	return mk(concept, "dp_cascade_mi", kp, q, ans, ex, "bits", map[string]string{"e1n": i2s(e1n), "e2n": i2s(e2n), "den": i2s(den)})
}

func genDPEffective(concept string, kp int) generator.Problem {
	den := pickDen()
	e1n := limit(1, den/4)
	e2n := limit(1, den/4)
	e1, e2 := float64(e1n)/float64(den), float64(e2n)/float64(den)
	e := e1 + e2 - 2*e1*e2
	ans := f3(e)
	q := fmt.Sprintf("Dois canais binários simétricos com probabilidades de cruzamento %d/%d e %d/%d são compostos em série. Calcule a probabilidade de cruzamento efetiva do canal combinado. Arredonde para 3 casas decimais.", e1n, den, e2n, den)
	ex := fmt.Sprintf("A paridade de dois erros independentes está correta a menos que exatamente um deles inverta, então e = e1 + e2 - 2e1e2 = %s.", ans)
	return mk(concept, "dp_effective_error", kp, q, ans, ex, "probability", map[string]string{"e1n": i2s(e1n), "e2n": i2s(e2n), "den": i2s(den)})
}

func genDPKL(concept string, kp int) generator.Problem {
	den := pickDen()
	pn := limit(1, den/2-1)
	qn := limit(den/2+1, den-1)
	en := limit(1, den/8)
	p, q, e := float64(pn)/float64(den), float64(qn)/float64(den), float64(en)/float64(den)
	pout := e + p*(1-2*e)
	qout := e + q*(1-2*e)
	val := klBinary(pout, qout)
	ans := f3(val)
	qq := fmt.Sprintf("Um bit de entrada tem probabilidade a priori P(X=1) = %d/%d para uma distribuição e %d/%d para outra. Ambas passam por um canal binário simétrico com probabilidade de cruzamento %d/%d. Calcule a divergência KL entre as duas distribuições de saída em bits. Arredonde para 3 casas decimais.", pn, den, qn, den, en, den)
	ex := fmt.Sprintf("Cada probabilidade de saída é e + p(1-2e), resultando em %s, e a divergência KL se contrai para %s bits, nunca excedendo a divergência de entrada pela desigualdade de processamento de dados.", fmtN(pout, 3), ans)
	return mk(concept, "dp_kl_output", kp, qq, ans, ex, "bits", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "en": i2s(en), "den": i2s(den)})
}

func genFanoUpper(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128, 256, 512}
	den := dens[rand.Intn(len(dens))]
	en := limit(1, den/2-1)
	m := 1 << limit(2, 12)
	pe := float64(en) / float64(den)
	val := h2(pe) + pe*log2(float64(m-1))
	ans := f3(val)
	q := fmt.Sprintf("Um estimador comete um erro com probabilidade Pe = %d/%d ao adivinhar uma entre M = %d mensagens igualmente prováveis. Calcule o limite superior de Fano h2(Pe) + Pe log2(M-1) em bits. Arredonde para 3 casas decimais.", en, den, m)
	ex := fmt.Sprintf("Calcule h2(%d/%d) + (%d/%d) log2(%d) = %s bits.", en, den, en, den, m-1, ans)
	return mk(concept, "fano_upper_bound", kp, q, ans, ex, "bits", map[string]string{"en": i2s(en), "m": i2s(m), "den": i2s(den)})
}

func genFanoLower(concept string, kp int) generator.Problem {
	m := limit(4, 100)
	maxH := floorLog2Int(m)
	h := limit(2, maxH)
	val := (float64(h) - 1) / log2(float64(m-1))
	ans := f3(val)
	q := fmt.Sprintf("Para uma mensagem M-ária com M = %d e entropia condicional H(X|Y) = %d bits, use a recíproca de Fano Pe >= (H(X|Y)-1)/log2(M-1) para calcular um limite inferior para a probabilidade de erro. Arredonde para 3 casas decimais.", m, h)
	ex := fmt.Sprintf("Substitua M = %d e H(X|Y) = %d para obter (%d-1)/log2(%d) = %s.", m, h, h, m-1, ans)
	return mk(concept, "fano_error_lower", kp, q, ans, ex, "probability", map[string]string{"h": i2s(h), "m": i2s(m)})
}

func genFanoBinary(concept string, kp int) generator.Problem {
	dens := []int{32, 64, 128, 256, 512}
	den := dens[rand.Intn(len(dens))]
	en := limit(1, den/2-1)
	pe := float64(en) / float64(den)
	val := h2(pe)
	ans := f3(val)
	q := fmt.Sprintf("Para uma mensagem binária com probabilidade de erro Pe = %d/%d, a desigualdade de Fano se reduz a H(X|Y) <= h2(Pe). Calcule a entropia binária h2(Pe) em bits. Arredonde para 3 casas decimais.", en, den)
	ex := fmt.Sprintf("Para M = 2 o termo log2(M-1) se anula, restando h2(%d/%d) = %s bits.", en, den, ans)
	return mk(concept, "fano_binary_bound", kp, q, ans, ex, "bits", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genERIid(concept string, kp int) generator.Problem {
	k := limit(2, 200)
	val := log2(float64(k))
	ans := f3(val)
	q := fmt.Sprintf("Uma fonte iid emite símbolos uniformemente de um alfabeto de %d símbolos. Calcule sua taxa de entropia em bits por símbolo. Arredonde para 3 casas decimais.", k)
	ex := fmt.Sprintf("Para símbolos iid uniformes a taxa de entropia é log2(%d) = %s bits por símbolo.", k, ans)
	return mk(concept, "rate_iid_uniform", kp, q, ans, ex, "bits/símbolo", map[string]string{"k": i2s(k)})
}

func genERMarkov(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	an := limit(1, den-1)
	bn := limit(1, den-1)
	a := float64(an) / float64(den)
	b := float64(bn) / float64(den)
	pi0 := b / (a + b)
	pi1 := a / (a + b)
	val := pi0*h2(a) + pi1*h2(b)
	ans := f3(val)
	q := fmt.Sprintf("Uma cadeia de Markov estacionária de dois estados tem probabilidades de transição P(1|0) = %d/%d e P(0|1) = %d/%d. Calcule sua taxa de entropia em bits por símbolo. Arredonde para 3 casas decimais.", an, den, bn, den)
	ex := fmt.Sprintf("A estacionariedade dá pi0 = b/(a+b) = %.4f e pi1 = %.4f, então a soma ponderada das entropias das duas linhas é igual a %s bits por símbolo.", pi0, pi1, ans)
	return mk(concept, "rate_markov_binary", kp, q, ans, ex, "bits/símbolo", map[string]string{"an": i2s(an), "bn": i2s(bn), "den": i2s(den)})
}

func genERBlock(concept string, kp int) generator.Problem {
	h1 := limit(1, 50)
	r := limit(1, 50)
	n := limit(2, 100)
	val := float64(h1 + (n-1)*r)
	ans := f3(val)
	q := fmt.Sprintf("Uma fonte estacionária tem H(X1) = %d bits e cada símbolo adicional contribui com r = %d bits na regra da cadeia. Calcule H(X1,...,Xn) para n = %d em bits. Arredonde para 3 casas decimais.", h1, r, n)
	ex := fmt.Sprintf("A regra da cadeia soma H(X1) mais n-1 termos condicionais: %d + (%d-1) vezes %d = %s bits.", h1, n, r, ans)
	return mk(concept, "rate_block_entropy", kp, q, ans, ex, "bits", map[string]string{"h1": i2s(h1), "r": i2s(r), "n": i2s(n)})
}
