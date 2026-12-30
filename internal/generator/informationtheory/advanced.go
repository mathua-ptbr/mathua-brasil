package informationtheory

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func advancedConcepts() []infoGen {
	return []infoGen{
		{id: "info.adv.rate_distortion", label: "Compressão com perdas e a função taxa-distorção", kps: [3]kpFunc{genRDBinary, genRDGaussian, genRDDistortion}},
		{id: "info.adv.rd_binary_gaussian", label: "Curvas taxa-distorção binária e gaussiana", kps: [3]kpFunc{genRDBGHalf, genRDBGGaussian, genRDBGDistortion}},
		{id: "info.adv.blahut_arimoto", label: "Otimização alternada de Blahut-Arimoto", kps: [3]kpFunc{genBAOutput, genBAPosterior, genBAMI}},
		{id: "info.adv.fisher_debruijn", label: "Informação de Fisher e identidade de de Bruijn", kps: [3]kpFunc{genFDGaussian, genFDLaplace, genFDDerivative}},
		{id: "info.adv.max_entropy_dist", label: "Distribuições de máxima entropia sob restrições de momentos", kps: [3]kpFunc{genMEUniform, genMEGeometric, genMEExponential}},
		{id: "info.adv.method_of_types", label: "Método dos tipos e distribuições empíricas", kps: [3]kpFunc{genMTClassSize, genMTNumberTypes, genMTProbUniform}},
		{id: "info.adv.sanov_theorem", label: "Teorema de Sanov e expoentes de grandes desvios", kps: [3]kpFunc{genSanovKL, genSanovExponent, genSanovNats}},
		{id: "info.adv.mac_capacity", label: "Região de capacidade do canal de acesso múltiplo", kps: [3]kpFunc{genMACSum, genMACCornerR1, genMACCornerR2}},
		{id: "info.adv.slepian_wolf", label: "Codificação de fonte distribuída e teorema de Slepian-Wolf", kps: [3]kpFunc{genSWJoint, genSWConditional, genSWSaving}},
		{id: "info.adv.broadcast_degraded", label: "Canais de radiodifusão degradados e codificação por superposição", kps: [3]kpFunc{genBCStrong, genBCWeak, genBCSum}},
	}
}

func genRDBinary(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	pn := limit(2, den-2)
	maxD := pn
	if den-pn < maxD {
		maxD = den - pn
	}
	dn := limit(1, maxD)
	p, d := float64(pn)/float64(den), float64(dn)/float64(den)
	val := h2(p) - h2(d)
	ans := f3(val)
	q := fmt.Sprintf("Uma fonte de Bernoulli tem p = %d/%d e é codificada com distorção de Hamming D = %d/%d. Calcule a função taxa-distorção R(D) = H(p) - H(D) em bits. Arredonde para 3 casas decimais.", pn, den, dn, den)
	ex := fmt.Sprintf("Calcule h2(%d/%d) - h2(%d/%d) = %s bits.", pn, den, dn, den, ans)
	return mk(concept, "rd_binary_hamming", kp, q, ans, ex, "bits/símbolo", map[string]string{"pn": i2s(pn), "dn": i2s(dn), "den": i2s(den)})
}

func genRDGaussian(concept string, kp int) generator.Problem {
	v := limit(2, 2000)
	d := limit(1, v-1)
	val := 0.5 * log2(float64(v)/float64(d))
	ans := f3(val)
	q := fmt.Sprintf("Uma fonte gaussiana tem variância %d e distorção de erro quadrático D = %d. Calcule sua função taxa-distorção 0,5 log2(variância/D) em bits por símbolo. Arredonde para 3 casas decimais.", v, d)
	ex := fmt.Sprintf("Substitua variância %d e distorção %d: 0,5 log2(%d/%d) = %s bits por símbolo.", v, d, v, d, ans)
	return mk(concept, "rd_gaussian", kp, q, ans, ex, "bits/símbolo", map[string]string{"v": i2s(v), "d": i2s(d)})
}

func genRDDistortion(concept string, kp int) generator.Problem {
	v := limit(2, 1000)
	r := limit(1, 10)
	d := float64(v) / math.Pow(2, float64(2*r))
	ans := f4(d)
	q := fmt.Sprintf("Uma fonte gaussiana tem variância %d e deve ser transmitida a uma taxa R = %d bits por símbolo. Calcule a distorção mínima de erro quadrático D = variância vezes 2 elevado a menos 2R. Arredonde para 4 casas decimais.", v, r)
	ex := fmt.Sprintf("D = %d vezes 2 elevado a menos %d = %s, o inverso de R(D) = 0,5 log2(variância/D).", v, 2*r, ans)
	return mk(concept, "rd_gaussian_distortion", kp, q, ans, ex, "unidades ao quadrado", map[string]string{"v": i2s(v), "r": i2s(r)})
}

func genRDBGHalf(concept string, kp int) generator.Problem {
	dens := []int{32, 64, 128, 256, 512, 1024}
	den := dens[rand.Intn(len(dens))]
	dn := limit(1, den/2-1)
	d := float64(dn) / float64(den)
	val := 1 - h2(d)
	ans := f3(val)
	q := fmt.Sprintf("Uma fonte binária justa tem função taxa-distorção R(D) = 1 - h2(D) para distorção de Hamming. Calcule R(D) em bits em D = %d/%d. Arredonde para 3 casas decimais.", dn, den)
	ex := fmt.Sprintf("Com p = 1/2, H(p) = 1, então R(%d/%d) = 1 - h2(%d/%d) = %s bits.", dn, den, dn, den, ans)
	return mk(concept, "rdbg_binary_half", kp, q, ans, ex, "bits/símbolo", map[string]string{"dn": i2s(dn), "den": i2s(den)})
}

func genRDBGGaussian(concept string, kp int) generator.Problem {
	v := limit(2, 2000)
	d := limit(1, v-1)
	val := 0.5 * log2(float64(v)/float64(d))
	ans := f3(val)
	q := fmt.Sprintf("Para uma fonte gaussiana de variância %d sob distorção de erro quadrático %d, calcule a taxa R(D) = 0,5 log2(variância/D) em bits por símbolo. Arredonde para 3 casas decimais.", v, d)
	ex := fmt.Sprintf("A curva taxa-distorção gaussiana resulta em 0,5 log2(%d/%d) = %s bits.", v, d, ans)
	return mk(concept, "rdbg_gaussian_rate", kp, q, ans, ex, "bits/símbolo", map[string]string{"v": i2s(v), "d": i2s(d)})
}

func genRDBGDistortion(concept string, kp int) generator.Problem {
	v := limit(2, 1000)
	r := limit(1, 10)
	d := float64(v) / math.Pow(2, float64(2*r))
	ans := f4(d)
	q := fmt.Sprintf("Uma fonte gaussiana de variância %d é comprimida a uma taxa R = %d bits por símbolo. Calcule a distorção resultante D = variância vezes 2 elevado a menos 2R. Arredonde para 4 casas decimais.", v, r)
	ex := fmt.Sprintf("Invertendo a curva gaussiana, obtém-se D = %d / 2 elevado a %d = %s.", v, 2*r, ans)
	return mk(concept, "rdbg_gaussian_distortion", kp, q, ans, ex, "unidades ao quadrado", map[string]string{"v": i2s(v), "r": i2s(r)})
}

func baParams() (int, int, int) {
	return limit(1, 7), limit(1, 7), limit(1, 7)
}

func genBAOutput(concept string, kp int) generator.Problem {
	pn, an, bn := baParams()
	p0, p1 := float64(pn)/8, float64(8-pn)/8
	r1 := p0*float64(an)/8 + p1*float64(bn)/8
	ans := f4(r1)
	q := fmt.Sprintf("Um passo do canal de Blahut-Arimoto usa entrada q(X=0) = %d/8 e canal P(Y=1|X=0) = %d/8, P(Y=1|X=1) = %d/8. Calcule a probabilidade de saída r(Y=1) como a soma sobre x de q(x) W(y=1|x). Arredonde para 4 casas decimais.", pn, an, bn)
	ex := fmt.Sprintf("Multiplique e some: (%d/8)(%d/8) + (%d/8)(%d/8) = %s.", pn, an, 8-pn, bn, ans)
	return mk(concept, "ba_output_update", kp, q, ans, ex, "probability", map[string]string{"pn": i2s(pn), "an": i2s(an), "bn": i2s(bn), "den": "8"})
}

func genBAPosterior(concept string, kp int) generator.Problem {
	pn, an, bn := baParams()
	p0, p1 := float64(pn)/8, float64(8-pn)/8
	a, b := float64(an)/8, float64(bn)/8
	r1 := p0*a + p1*b
	q01 := p0 * a / r1
	ans := f4(q01)
	q := fmt.Sprintf("Durante uma atualização de Blahut-Arimoto, q(X=0) = %d/8 e o canal tem P(Y=1|X=0) = %d/8 e P(Y=1|X=1) = %d/8. Calcule a posterior auxiliar Q(X=0|Y=1) = q(0)W(1|0)/r(1). Arredonde para 4 casas decimais.", pn, an, bn)
	ex := fmt.Sprintf("A probabilidade de saída é r(1) = %.4f, então Q(0|1) = (%d/8)(%d/8)/%.4f = %s.", r1, pn, an, r1, ans)
	return mk(concept, "ba_aux_posterior", kp, q, ans, ex, "probability", map[string]string{"pn": i2s(pn), "an": i2s(an), "bn": i2s(bn), "den": "8"})
}

func genBAMI(concept string, kp int) generator.Problem {
	pn, an, bn := baParams()
	p0, p1 := float64(pn)/8, float64(8-pn)/8
	a, b := float64(an)/8, float64(bn)/8
	r := p0*a + p1*b
	val := h2(r) - p0*h2(a) - p1*h2(b)
	ans := f3(val)
	q := fmt.Sprintf("Blahut-Arimoto maximiza I(q;W) sobre distribuições de entrada q. Para q(X=0) = %d/8, P(Y=1|X=0) = %d/8 e P(Y=1|X=1) = %d/8, calcule I(q;W) em bits. Arredonde para 3 casas decimais.", pn, an, bn)
	ex := fmt.Sprintf("Com probabilidade de saída r(1) = %.4f, o objetivo é H(Y) - soma q(x)H(Y|X=x) = %s bits.", r, ans)
	return mk(concept, "ba_mutual_info", kp, q, ans, ex, "bits", map[string]string{"pn": i2s(pn), "an": i2s(an), "bn": i2s(bn), "den": "8"})
}

func genFDGaussian(concept string, kp int) generator.Problem {
	v := limit(1, 1000)
	val := 1 / float64(v)
	ans := f3(val)
	q := fmt.Sprintf("Uma variável aleatória gaussiana tem variância %d. Calcule sua informação de Fisher para locação, J = 1/variância. Arredonde para 3 casas decimais.", v)
	ex := fmt.Sprintf("Para N(mu, %d), a variância do escore sob deslocamentos de mu é 1/%d = %s.", v, v, ans)
	return mk(concept, "fd_gaussian_fisher", kp, q, ans, ex, "variância inversa", map[string]string{"v": i2s(v)})
}

func genFDLaplace(concept string, kp int) generator.Problem {
	b := limit(1, 1000)
	val := 1 / float64(b*b)
	ans := f3(val)
	q := fmt.Sprintf("Uma família de locação de Laplace tem densidade proporcional a exp(-|x-mu|/%d), com escala b = %d. Calcule sua informação de Fisher para locação, 1 dividido por b ao quadrado. Arredonde para 3 casas decimais.", b, b)
	ex := fmt.Sprintf("Para uma escala de Laplace de %d, a informação de Fisher de locação é 1 dividido por %d ao quadrado = %s.", b, b, ans)
	return mk(concept, "fd_laplace_fisher", kp, q, ans, ex, "variância inversa", map[string]string{"b": i2s(b)})
}

func genFDDerivative(concept string, kp int) generator.Problem {
	v := limit(1, 100)
	t := limit(1, 100)
	val := 1 / (2 * float64(v+t))
	ans := f3(val)
	q := fmt.Sprintf("Uma variável gaussiana tem variância %d e ruído gaussiano independente de variância t = %d é adicionado. Use a identidade de de Bruijn para calcular d h(X + sqrt(t) Z)/dt = 1/(2(variância + t)) em nats por unidade de variância. Arredonde para 3 casas decimais.", v, t)
	ex := fmt.Sprintf("A soma tem variância %d + %d = %d e informação de Fisher 1/%d; metade disso é %s nats por unidade de variância.", v, t, v+t, v+t, ans)
	return mk(concept, "fd_debruijn_derivative", kp, q, ans, ex, "nats por variância", map[string]string{"v": i2s(v), "t": i2s(t)})
}

func genMEUniform(concept string, kp int) generator.Problem {
	n := limit(2, 1000)
	val := log2(float64(n))
	ans := f3(val)
	q := fmt.Sprintf("Uma variável aleatória discreta assume %d valores igualmente prováveis, que é a distribuição de máxima entropia nesse suporte. Calcule essa entropia máxima em bits. Arredonde para 3 casas decimais.", n)
	ex := fmt.Sprintf("A distribuição uniforme maximiza a entropia em um suporte finito, dando log2(%d) = %s bits.", n, ans)
	return mk(concept, "me_uniform_support", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n)})
}

func genMEGeometric(concept string, kp int) generator.Problem {
	mu := limit(1, 500)
	val := (float64(1+mu))*log2(float64(1+mu)) - float64(mu)*log2(float64(mu))
	ans := f3(val)
	q := fmt.Sprintf("Uma variável aleatória inteira não negativa tem média %d. Calcule a distribuição de máxima entropia nos inteiros não negativos com essa média, que é geométrica, em bits. Arredonde para 3 casas decimais.", mu)
	ex := fmt.Sprintf("Para uma lei geométrica de máxima entropia com média %d, H = (%d) log2(%d) - %d log2(%d) = %s bits.", mu, 1+mu, 1+mu, mu, mu, ans)
	return mk(concept, "me_geometric_mean", kp, q, ans, ex, "bits", map[string]string{"mu": i2s(mu)})
}

func genMEExponential(concept string, kp int) generator.Problem {
	mu := limit(1, 1000)
	val := log2(math.E * float64(mu))
	ans := f3(val)
	q := fmt.Sprintf("Uma variável aleatória contínua não negativa tem média %d. Calcule a máxima entropia diferencial entre densidades em [0,infinito) com essa média, atingida pela distribuição exponencial, em bits. Arredonde para 3 casas decimais.", mu)
	ex := fmt.Sprintf("A entropia máxima exponencial é log2(e vezes %d) = %s bits.", mu, ans)
	return mk(concept, "me_exponential_mean", kp, q, ans, ex, "bits", map[string]string{"mu": i2s(mu)})
}

func genMTClassSize(concept string, kp int) generator.Problem {
	n := limit(8, 20)
	k := limit(1, n-1)
	c := chooseInt(n, k)
	ans := f2(float64(c))
	q := fmt.Sprintf("Uma sequência binária de comprimento n = %d contém exatamente k = %d uns. Calcule o tamanho de sua classe de tipo, que é o coeficiente binomial C(n,k). Arredonde para 2 casas decimais.", n, k)
	ex := fmt.Sprintf("C(%d,%d) conta as posições dos uns e é igual a %d.", n, k, c)
	return mk(concept, "mt_type_class_size", kp, q, ans, ex, "sequences", map[string]string{"n": i2s(n), "k": i2s(k)})
}

func genMTNumberTypes(concept string, kp int) generator.Problem {
	n := limit(2, 15)
	m := limit(2, 4)
	c := chooseInt(n+m-1, m-1)
	ans := f2(float64(c))
	q := fmt.Sprintf("Sequências de comprimento n = %d são retiradas de um alfabeto de %d símbolos. Calcule o número de tipos distintos (vetores de contagem empírica), que é C(n+m-1,m-1). Arredonde para 2 casas decimais.", n, m)
	ex := fmt.Sprintf("Estrelas e barras sobre um histograma de %d símbolos e %d tentativas dá C(%d,%d) = %d tipos.", m, n, n+m-1, m-1, c)
	return mk(concept, "mt_number_types", kp, q, ans, ex, "types", map[string]string{"n": i2s(n), "m": i2s(m)})
}

func genMTProbUniform(concept string, kp int) generator.Problem {
	n := limit(4, 10)
	k := limit(0, n)
	c := chooseInt(n, k)
	val := float64(c) / math.Pow(2, float64(n))
	ans := f4(val)
	q := fmt.Sprintf("Uma moeda justa é lançada n = %d vezes. Calcule a probabilidade de que a sequência tenha exatamente k = %d caras, que é C(n,k) dividido por 2 elevado à potência n. Arredonde para 4 casas decimais.", n, k)
	ex := fmt.Sprintf("A classe de tipo tem C(%d,%d) = %d sequências entre 2 elevado à potência %d strings igualmente prováveis, dando probabilidade %s.", n, k, c, n, ans)
	return mk(concept, "mt_type_prob_uniform", kp, q, ans, ex, "probability", map[string]string{"n": i2s(n), "k": i2s(k)})
}

func sanovParams() (int, int) {
	pn := limit(1, 7)
	qn := limit(1, 7)
	for qn == pn {
		qn = limit(1, 7)
	}
	return pn, qn
}

func genSanovKL(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	pn := limit(1, den-1)
	qn := limit(1, den-1)
	for qn == pn {
		qn = limit(1, den-1)
	}
	d := klBinary(float64(qn)/float64(den), float64(pn)/float64(den))
	ans := f3(d)
	q := fmt.Sprintf("Uma fonte binária tem parâmetro verdadeiro p = %d/%d, e uma distribuição empírica rara tem parâmetro q = %d/%d. Pelo teorema de Sanov calcule a taxa de grandes desvios D(q||p) em bits. Arredonde para 3 casas decimais.", pn, den, qn, den)
	ex := fmt.Sprintf("Use a divergência KL binária D(%d/%d || %d/%d) em logaritmos de base 2 para obter %s bits.", qn, den, pn, den, ans)
	return mk(concept, "sanov_kl_bits", kp, q, ans, ex, "bits", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "den": i2s(den)})
}

func genSanovExponent(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	pn := limit(1, den-1)
	qn := limit(1, den-1)
	for qn == pn {
		qn = limit(1, den-1)
	}
	n := limit(5, 100)
	d := klBinary(float64(qn)/float64(den), float64(pn)/float64(den))
	val := float64(n) * d
	ans := f2(val)
	q := fmt.Sprintf("Uma fonte tem parâmetro verdadeiro p = %d/%d e uma amostra de comprimento n = %d tem parâmetro empírico q = %d/%d. Usando o teorema de Sanov calcule o expoente de probabilidade n D(q||p) em bits. Arredonde para 2 casas decimais.", pn, den, n, qn, den)
	ex := fmt.Sprintf("D(%d/%d || %d/%d) = %.4f bits, então o expoente nD é %d vezes %.4f = %s bits.", qn, den, pn, den, d, n, d, ans)
	return mk(concept, "sanov_exponent_n", kp, q, ans, ex, "bits", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "n": i2s(n), "den": i2s(den)})
}

func genSanovNats(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	pn := limit(1, den-1)
	qn := limit(1, den-1)
	for qn == pn {
		qn = limit(1, den-1)
	}
	q, p := float64(qn)/float64(den), float64(pn)/float64(den)
	d := 0.0
	if q > 0 {
		d += q * math.Log(q/p)
	}
	if q < 1 {
		d += (1 - q) * math.Log((1-q)/(1-p))
	}
	ans := f3(d)
	qst := fmt.Sprintf("Uma fonte binária tem parâmetro verdadeiro p = %d/%d e parâmetro empírico q = %d/%d. Calcule a taxa de Sanov D(q||p) em nats. Arredonde para 3 casas decimais.", pn, den, qn, den)
	ex := fmt.Sprintf("Use logaritmos naturais em D(q||p) = q ln(q/p) + (1-q) ln((1-q)/(1-p)), que é igual a %s nats.", ans)
	return mk(concept, "sanov_kl_nats", kp, qst, ans, ex, "nats", map[string]string{"pn": i2s(pn), "qn": i2s(qn), "den": i2s(den)})
}

func genMACSum(concept string, kp int) generator.Problem {
	p1, p2 := limit(1, 20), limit(1, 20)
	n := limit(1, 10)
	val := 0.5 * log2(1+float64(p1+p2)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("Dois usuários transmitem em um canal gaussiano de acesso múltiplo com potências %d e %d e variância de ruído %d. Calcule a capacidade soma 0.5 log2(1 + (P1+P2)/N) em bits por uso. Arredonde para 3 casas decimais.", p1, p2, n)
	ex := fmt.Sprintf("Tratando os dois sinais como potência combinada dá 0.5 log2(1 + (%d+%d)/%d) = %s bits por uso.", p1, p2, n, ans)
	return mk(concept, "mac_sum_rate", kp, q, ans, ex, "bits/uso", map[string]string{"p1": i2s(p1), "p2": i2s(p2), "n": i2s(n)})
}

func genMACCornerR1(concept string, kp int) generator.Problem {
	p1, p2 := limit(1, 20), limit(1, 20)
	n := limit(1, 10)
	val := 0.5 * log2(1+float64(p1)/float64(n+p2))
	ans := f3(val)
	q := fmt.Sprintf("Para um canal gaussiano de acesso múltiplo com potências %d e %d e variância de ruído %d, calcule a taxa R1 = 0.5 log2(1 + P1/(N+P2)) em um canto da região de capacidade em bits por uso. Arredonde para 3 casas decimais.", p1, p2, n)
	ex := fmt.Sprintf("O usuário 1 é decodificado com o usuário 2 tratado como ruído, dando 0.5 log2(1 + %d/(%d+%d)) = %s bits por uso.", p1, n, p2, ans)
	return mk(concept, "mac_corner_r1", kp, q, ans, ex, "bits/uso", map[string]string{"p1": i2s(p1), "p2": i2s(p2), "n": i2s(n)})
}

func genMACCornerR2(concept string, kp int) generator.Problem {
	p1, p2 := limit(1, 20), limit(1, 20)
	n := limit(1, 10)
	val := 0.5 * log2(1+float64(p2)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("No mesmo canto de um canal gaussiano de acesso múltiplo com potências %d e %d e variância de ruído %d, calcule a taxa R2 = 0.5 log2(1 + P2/N) em bits por uso. Arredonde para 3 casas decimais.", p1, p2, n)
	ex := fmt.Sprintf("Com o usuário 1 decodificado primeiro, o usuário 2 vê apenas o ruído N, então R2 = 0.5 log2(1 + %d/%d) = %s bits por uso.", p2, n, ans)
	return mk(concept, "mac_corner_r2", kp, q, ans, ex, "bits/uso", map[string]string{"p1": i2s(p1), "p2": i2s(p2), "n": i2s(n)})
}

func genSWJoint(concept string, kp int) generator.Problem {
	hx, hy := limit(2, 100), limit(2, 100)
	i := limit(1, 20)
	hxy := hx + hy - i
	ans := f2(float64(hxy))
	q := fmt.Sprintf("Duas fontes correlacionadas têm H(X) = %d bits, H(Y) = %d bits e I(X;Y) = %d bits. Calcule a entropia conjunta de Slepian-Wolf H(X,Y) = H(X)+H(Y)-I(X;Y) em bits. Arredonde para 2 casas decimais.", hx, hy, i)
	ex := fmt.Sprintf("Subtraia a informação mútua da soma marginal: %d + %d - %d = %s bits, a taxa distribuída total mínima.", hx, hy, i, ans)
	return mk(concept, "sw_joint_rate", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hy": i2s(hy), "i": i2s(i)})
}

func genSWConditional(concept string, kp int) generator.Problem {
	hx := limit(2, 200)
	i := limit(1, hx-1)
	hxgy := hx - i
	ans := f2(float64(hxgy))
	q := fmt.Sprintf("Duas fontes correlacionadas têm H(X) = %d bits e I(X;Y) = %d bits. Calcule a taxa de canto de Slepian-Wolf H(X|Y) = H(X)-I(X;Y) em bits. Arredonde para 2 casas decimais.", hx, i)
	ex := fmt.Sprintf("A entropia condicional é %d - %d = %s bits, a taxa que o codificador X precisa quando o decodificador conhece Y.", hx, i, ans)
	return mk(concept, "sw_conditional_rate", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "i": i2s(i)})
}

func genSWSaving(concept string, kp int) generator.Problem {
	hx, hy := limit(2, 100), limit(2, 100)
	m := hx
	if hy < m {
		m = hy
	}
	i := limit(1, m)
	hxy := hx + hy - i
	val := float64(hx + hy - hxy)
	ans := f2(val)
	q := fmt.Sprintf("A compressão separada de duas fontes correlacionadas precisaria de H(X)+H(Y) = %d+%d bits, enquanto a codificação distribuída conjunta precisa de H(X,Y) = %d bits. Calcule a economia de taxa H(X)+H(Y)-H(X,Y) em bits. Arredonde para 2 casas decimais.", hx, hy, hxy)
	ex := fmt.Sprintf("A economia é %d + %d - %d = %s bits, igual à informação mútua explorada pela codificação de Slepian-Wolf.", hx, hy, hxy, ans)
	return mk(concept, "sw_distributed_saving", kp, q, ans, ex, "bits", map[string]string{"hx": i2s(hx), "hy": i2s(hy), "hxy": i2s(hxy)})
}

func bcParams() (int, int, int, int) {
	n1 := limit(1, 4)
	n2 := n1 + limit(1, 5)
	p := limit(2, 20)
	an := limit(1, 3)
	return n1, n2, p, an
}

func genBCStrong(concept string, kp int) generator.Problem {
	n1, n2, p, an := bcParams()
	alpha := float64(an) / 4
	val := 0.5 * log2(1+alpha*float64(p)/float64(n1))
	ans := f3(val)
	q := fmt.Sprintf("Um canal de broadcast gaussiano degradado tem ruído do usuário forte %d, ruído do usuário fraco %d e potência total %d. A codificação por superposição atribui fração de potência privada alpha = %d/4 ao usuário forte. Calcule a taxa do usuário forte 0.5 log2(1 + alpha P/N1) em bits por uso. Arredonde para 3 casas decimais.", n1, n2, p, an)
	ex := fmt.Sprintf("Substitua alpha = %d/4, P = %d e N1 = %d: 0,5 log2(1 + %d vezes %d dividido por (4 vezes %d)) = %s bits por uso.", an, p, n1, an, p, n1, ans)
	return mk(concept, "bc_strong_rate", kp, q, ans, ex, "bits/uso", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p), "an": i2s(an), "den": "4"})
}

func genBCWeak(concept string, kp int) generator.Problem {
	n1, n2, p, an := bcParams()
	alpha := float64(an) / 4
	val := 0.5 * log2(1+(1-alpha)*float64(p)/(float64(n2)+alpha*float64(p)))
	ans := f3(val)
	q := fmt.Sprintf("Um canal de broadcast gaussiano degradado tem ruído do usuário forte %d, ruído do usuário fraco %d e potência total %d. A fração privada do usuário forte é alpha = %d/4. Calcule a taxa comum do usuário fraco 0,5 log2(1 + (1-alpha)P/(N2 + alpha P)) em bits por uso. Arredonde para 3 casas decimais.", n1, n2, p, an)
	ex := fmt.Sprintf("Trate o sinal privado do usuário forte como ruído: 0,5 log2(1 + (%d/4) vezes %d dividido por (%d + (%d/4) vezes %d)) = %s bits por uso.", 4-an, p, n2, an, p, ans)
	return mk(concept, "bc_weak_rate", kp, q, ans, ex, "bits/uso", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p), "an": i2s(an), "den": "4"})
}

func genBCSum(concept string, kp int) generator.Problem {
	n1, n2, p, an := bcParams()
	alpha := float64(an) / 4
	r1 := 0.5 * log2(1+alpha*float64(p)/float64(n1))
	r2 := 0.5 * log2(1+(1-alpha)*float64(p)/(float64(n2)+alpha*float64(p)))
	ans := f3(r1 + r2)
	q := fmt.Sprintf("Um canal de broadcast gaussiano degradado tem ruído do usuário forte %d, ruído do usuário fraco %d, potência total %d e fração privada alpha = %d/4. Calcule a taxa de soma da superposição R1 + R2 em bits por uso. Arredonde para 3 casas decimais.", n1, n2, p, an)
	ex := fmt.Sprintf("A taxa privada do usuário forte é %.4f e a taxa comum do usuário fraco é %.4f, então a soma delas é %s bits por uso.", r1, r2, ans)
	return mk(concept, "bc_sum_rate", kp, q, ans, ex, "bits/uso", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p), "an": i2s(an), "den": "4"})
}
