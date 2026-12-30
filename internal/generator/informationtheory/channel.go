package informationtheory

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func channelConcepts() []infoGen {
	return []infoGen{
		{id: "info.chan.dmc", label: "Canais discretos sem memória e matrizes de transição", kps: [3]kpFunc{genDMCOutputProb, genDMCJointProb, genDMCMutualInfo}},
		{id: "info.chan.bsc_bec", label: "Canais binário simétrico e binário com apagamento", kps: [3]kpFunc{genBSCCapacity, genBECCapacity, genBECBSCGap}},
		{id: "info.chan.capacity_def", label: "Otimização da capacidade de canal de informação", kps: [3]kpFunc{genCapMI, genCapOutputBound, genCapInputBound}},
		{id: "info.chan.symmetric_channels", label: "Canais fracamente simétricos e capacidade uniforme", kps: [3]kpFunc{genSymTernaryCapacity, genSymRowEntropy, genSymBinaryCapacity}},
		{id: "info.chan.joint_typicality", label: "Sequências conjuntamente típicas e lema de empacotamento", kps: [3]kpFunc{genJTExponent, genJTSizeBound, genJTPacking}},
		{id: "info.chan.coding_achievability", label: "Atingibilidade da codificação de canal com ruído de Shannon", kps: [3]kpFunc{genCARate, genCABlocklength, genCAMessageCount}},
		{id: "info.chan.coding_converse", label: "Recíproca da codificação de canal via desigualdade de Fano", kps: [3]kpFunc{genCCRateUpper, genCCLogMUpper, genCCEquivocation}},
		{id: "info.chan.feedback_capacity", label: "Invariância da capacidade de canal sem memória com realimentação", kps: [3]kpFunc{genFBBSC, genFBBEC, genFBARQ}},
		{id: "info.chan.source_channel_sep", label: "Teorema de separação fonte-canal", kps: [3]kpFunc{genSCSUses, genSCSBitRate, genSCSBlockUses}},
		{id: "info.chan.error_exponents", label: "Expoentes de erro de codificação aleatória e função de confiabilidade", kps: [3]kpFunc{genEEBhattacharyya, genEECutoff, genEEUnion}},
	}
}

func genDMCOutputProb(concept string, kp int) generator.Problem {
	pn := limit(1, 7)
	an := limit(1, 7)
	bn := limit(1, 7)
	p0 := float64(pn) / 8
	p1 := 1 - p0
	val := p0*float64(an)/8 + p1*float64(bn)/8
	ans := f4(val)
	q := fmt.Sprintf("Um canal sem memória de entrada binária e saída binária tem P(Y=1|X=0) = %d/8 e P(Y=1|X=1) = %d/8. A distribuição de entrada é P(X=0) = %d/8. Calcule a probabilidade de saída P(Y=1). Arredonde para 4 casas decimais.", an, bn, pn)
	ex := fmt.Sprintf("Marginalize sobre a entrada: (%d/8)(%d/8) + (1-%d/8)(%d/8) = %s.", pn, an, pn, bn, ans)
	return mk(concept, "dmc_output_prob", kp, q, ans, ex, "probability", map[string]string{"pn": i2s(pn), "an": i2s(an), "bn": i2s(bn), "den": "8"})
}

func genDMCJointProb(concept string, kp int) generator.Problem {
	dens := []int{8, 16, 32, 64}
	den := dens[rand.Intn(len(dens))]
	pn := limit(1, den-1)
	bn := limit(1, den-1)
	p1 := float64(den-pn) / float64(den)
	val := p1 * float64(den-bn) / float64(den)
	ans := f4(val)
	q := fmt.Sprintf("Um canal sem memória tem P(X=1) = (%d-%d)/%d e P(Y=0|X=1) = (%d-%d)/%d. Calcule a probabilidade conjunta P(X=1,Y=0). Arredonde para 4 casas decimais.", den, pn, den, den, bn, den)
	ex := fmt.Sprintf("Pela regra da cadeia P(X=1,Y=0) = P(X=1) P(Y=0|X=1) = %d/%d vezes %d/%d = %s.", den-pn, den, den-bn, den, ans)
	return mk(concept, "dmc_joint_prob", kp, q, ans, ex, "probability", map[string]string{"pn": i2s(pn), "bn": i2s(bn), "den": i2s(den)})
}

func genDMCMutualInfo(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	an := limit(1, den-1)
	bn := limit(1, den-1)
	a, b := float64(an)/float64(den), float64(bn)/float64(den)
	r := (a + b) / 2
	val := h2(r) - 0.5*h2(a) - 0.5*h2(b)
	ans := f3(val)
	q := fmt.Sprintf("Um canal binário sem memória tem probabilidades de transição P(Y=1|X=0) = %d/%d e P(Y=1|X=1) = %d/%d. Com entrada binária uniforme, calcule a informação mútua I(X;Y) em bits. Arredonde para 3 casas decimais.", an, den, bn, den)
	ex := fmt.Sprintf("A probabilidade de saída igual a um é (a+b)/2 = %.4f, então I(X;Y) = h2(saída) - 0,5 h2(a) - 0,5 h2(b) = %s bits.", r, ans)
	return mk(concept, "dmc_mutual_info", kp, q, ans, ex, "bits", map[string]string{"an": i2s(an), "bn": i2s(bn), "den": i2s(den)})
}

func genBSCCapacity(concept string, kp int) generator.Problem {
	den := pickDen()
	en := limit(1, den/2-1)
	e := float64(en) / float64(den)
	val := 1 - h2(e)
	ans := f3(val)
	q := fmt.Sprintf("Um canal binário simétrico inverte cada bit com probabilidade de cruzamento %d/%d. Calcule sua capacidade em bits por uso do canal. Arredonde para 3 casas decimais.", en, den)
	ex := fmt.Sprintf("A capacidade de um BSC(e) é 1 - h2(e); com e = %d/%d isso é 1 - %.4f = %s bits por uso.", en, den, h2(e), ans)
	return mk(concept, "bsc_capacity", kp, q, ans, ex, "bits/uso", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genBECCapacity(concept string, kp int) generator.Problem {
	den := pickDen()
	en := limit(1, den-1)
	e := float64(en) / float64(den)
	val := 1 - e
	ans := f3(val)
	q := fmt.Sprintf("Um canal binário com apagamento apaga cada bit com probabilidade %d/%d. Calcule sua capacidade em bits por uso do canal. Arredonde para 3 casas decimais.", en, den)
	ex := fmt.Sprintf("A capacidade do canal com apagamento é 1 - epsilon; com epsilon = %d/%d isso é igual a %s bits por uso.", en, den, ans)
	return mk(concept, "bec_capacity", kp, q, ans, ex, "bits/uso", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genBECBSCGap(concept string, kp int) generator.Problem {
	den := pickDen()
	en := limit(1, den/4)
	e := float64(en) / float64(den)
	val := h2(e) - e
	ans := f3(val)
	q := fmt.Sprintf("Compare um canal binário com apagamento e um canal binário simétrico que ambos têm parâmetro epsilon = %d/%d. Calcule a diferença de capacidade, capacidade do BEC menos capacidade do BSC, que é igual a h2(epsilon) - epsilon em bits por uso. Arredonde para 3 casas decimais.", en, den)
	ex := fmt.Sprintf("A capacidade do BEC é 1 - epsilon e a capacidade do BSC é 1 - h2(epsilon), então a diferença é h2(%d/%d) - %d/%d = %s bits por uso.", en, den, en, den, ans)
	return mk(concept, "bec_bsc_gap", kp, q, ans, ex, "bits/uso", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genCapMI(concept string, kp int) generator.Problem {
	dens := []int{8, 16, 32, 64}
	den := dens[rand.Intn(len(dens))]
	pn := limit(1, den-1)
	an := limit(1, den-1)
	bn := limit(1, den-1)
	p0 := float64(pn) / float64(den)
	p1 := 1 - p0
	a, b := float64(an)/float64(den), float64(bn)/float64(den)
	r := p0*a + p1*b
	val := h2(r) - p0*h2(a) - p1*h2(b)
	ans := f3(val)
	q := fmt.Sprintf("Para um canal binário sem memória com P(Y=1|X=0) = %d/%d e P(Y=1|X=1) = %d/%d, avalie I(X;Y) para a distribuição de entrada P(X=0) = %d/%d em bits. Arredonde para 3 casas decimais.", an, den, bn, den, pn, den)
	ex := fmt.Sprintf("A distribuição de saída tem P(Y=1) = %.4f, então I(X;Y) = H(Y) - soma p(x) H(Y|X=x) = %s bits.", r, ans)
	return mk(concept, "cap_mi_eval", kp, q, ans, ex, "bits", map[string]string{"pn": i2s(pn), "an": i2s(an), "bn": i2s(bn), "den": i2s(den)})
}

func genCapOutputBound(concept string, kp int) generator.Problem {
	k := limit(2, 2000)
	val := log2(float64(k))
	ans := f3(val)
	q := fmt.Sprintf("Um canal discreto sem memória tem %d saídas possíveis. Calcule o limite superior da entropia de saída log2(%d) sobre sua capacidade em bits por uso. Arredonde para 3 casas decimais.", k, k)
	ex := fmt.Sprintf("Como I(X;Y) <= H(Y) <= log2|Y|, a capacidade não pode exceder log2(%d) = %s bits por uso.", k, ans)
	return mk(concept, "cap_output_bound", kp, q, ans, ex, "bits/uso", map[string]string{"k": i2s(k)})
}

func genCapInputBound(concept string, kp int) generator.Problem {
	k := limit(2, 2000)
	val := log2(float64(k))
	ans := f3(val)
	q := fmt.Sprintf("Um canal discreto sem memória tem %d entradas possíveis. Calcule o limite superior da entropia de entrada log2(%d) sobre sua capacidade em bits por uso. Arredonde para 3 casas decimais.", k, k)
	ex := fmt.Sprintf("Como I(X;Y) <= H(X) <= log2|X|, a capacidade não pode exceder log2(%d) = %s bits por uso.", k, ans)
	return mk(concept, "cap_input_bound", kp, q, ans, ex, "bits/uso", map[string]string{"k": i2s(k)})
}

func genSymTernaryCapacity(concept string, kp int) generator.Problem {
	a, b, c := limit(1, 20), limit(1, 20), limit(1, 20)
	d := a + b + c
	h := h2Multi([]int{a, b, c}, d)
	val := log2(3) - h
	ans := f3(val)
	q := fmt.Sprintf("Um canal ternário fracamente simétrico tem linhas que são permutações de (%d/%d, %d/%d, %d/%d). Calcule sua capacidade em bits por uso. Arredonde para 3 casas decimais.", a, d, b, d, c, d)
	ex := fmt.Sprintf("A entrada uniforme é ótima para um canal fracamente simétrico, então C = log2(3) - H(linha); a entropia da linha é %.4f bits e a capacidade é %s bits por uso.", h, ans)
	return mk(concept, "sym_ternary_capacity", kp, q, ans, ex, "bits/uso", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c)})
}

func genSymRowEntropy(concept string, kp int) generator.Problem {
	a, b, c := limit(1, 20), limit(1, 20), limit(1, 20)
	d := a + b + c
	h := h2Multi([]int{a, b, c}, d)
	ans := f3(h)
	q := fmt.Sprintf("Uma distribuição de linha de canal tem probabilidades (%d/%d, %d/%d, %d/%d). Calcule sua entropia de linha H(Y|X=x) em bits. Arredonde para 3 casas decimais.", a, d, b, d, c, d)
	ex := fmt.Sprintf("Some -p log2 p sobre as três contagens normalizadas para obter %s bits; essa entropia de linha é constante entre as linhas em um canal fracamente simétrico.", ans)
	return mk(concept, "sym_row_entropy", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c)})
}

func genSymBinaryCapacity(concept string, kp int) generator.Problem {
	den := pickDen()
	an := limit(1, den/2-1)
	a := float64(an) / float64(den)
	val := 1 - h2(a)
	ans := f3(val)
	q := fmt.Sprintf("Um canal binário simétrico com probabilidade de cruzamento %d/%d é fracamente simétrico com um único símbolo em cada classe de coluna de saída. Calcule sua capacidade em bits por uso. Arredonde para 3 casas decimais.", an, den)
	ex := fmt.Sprintf("A capacidade é log2(2) - h2(%d/%d) = 1 - %.4f = %s bits por uso, atingida por entrada uniforme.", an, den, h2(a), ans)
	return mk(concept, "sym_binary_capacity", kp, q, ans, ex, "bits/uso", map[string]string{"an": i2s(an), "den": i2s(den)})
}

func genJTExponent(concept string, kp int) generator.Problem {
	n := limit(2, 100)
	h := limit(1, 20)
	val := float64(n * h)
	ans := f2(val)
	q := fmt.Sprintf("Para sequências conjuntamente típicas de comprimento n = %d com entropia conjunta H(X,Y) = %d bits, o tamanho do conjunto típico é cerca de 2 elevado à potência n H(X,Y). Calcule o expoente n H(X,Y) em bits. Arredonde para 2 casas decimais.", n, h)
	ex := fmt.Sprintf("Multiplique o comprimento pela entropia conjunta: %d vezes %d = %s bits, então há cerca de 2 elevado à potência %d pares conjuntamente típicos.", n, h, ans, int(val))
	return mk(concept, "jt_joint_exponent", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "h": i2s(h)})
}

func genJTSizeBound(concept string, kp int) generator.Problem {
	n := limit(2, 12)
	h := limit(1, 6)
	eps := limit(1, 3)
	if n*(h+eps) > maxPowerExponent {
		n = maxPowerExponent / (h + eps)
		if n < 2 {
			n = 2
		}
	}
	exp := n * (h + eps)
	val := math.Pow(2, float64(exp))
	ans := f2(val)
	q := fmt.Sprintf("Para pares conjuntamente típicos de comprimento n = %d, entropia conjunta H = %d bits e tolerância epsilon = %d, o número de pares conjuntamente típicos é no máximo 2 elevado à potência n(H+epsilon). Calcule esse limite para a contagem. Arredonde para 2 casas decimais.", n, h, eps)
	ex := fmt.Sprintf("O expoente é %d vezes (%d+%d) = %d bits, dando no máximo 2 elevado à potência %d = %s pares.", n, h, eps, exp, exp, ans)
	return mk(concept, "jt_size_bound_count", kp, q, ans, ex, "pairs", map[string]string{"n": i2s(n), "h": i2s(h), "eps": i2s(eps)})
}

func genJTPacking(concept string, kp int) generator.Problem {
	n := limit(2, 12)
	i := limit(2, 10)
	eps := limit(1, 3)
	if eps >= i {
		eps = i - 1
	}
	if n*(i-eps) > maxPowerExponent {
		n = maxPowerExponent / (i - eps)
		if n < 2 {
			n = 2
		}
	}
	exp := n * (i - eps)
	val := math.Pow(2, float64(exp))
	ans := f2(val)
	q := fmt.Sprintf("O lema de empacotamento garante cerca de 2 elevado à potência n(I(X;Y)-epsilon) mensagens com conjuntos de decodificação disjuntos para n = %d, informação mútua I = %d bits e epsilon = %d. Calcule essa contagem de mensagens. Arredonde para 2 casas decimais.", n, i, eps)
	ex := fmt.Sprintf("Subtraia a tolerância e multiplique pelo comprimento do bloco para obter o expoente %d vezes (%d-%d) = %d, então o código pode carregar 2 elevado à potência %d = %s mensagens.", n, i, eps, exp, exp, ans)
	return mk(concept, "jt_packing_messages", kp, q, ans, ex, "messages", map[string]string{"n": i2s(n), "i": i2s(i), "eps": i2s(eps)})
}

func genCARate(concept string, kp int) generator.Problem {
	k := limit(2, 100)
	n := limit(2, 100)
	val := float64(k) / float64(n)
	ans := f3(val)
	q := fmt.Sprintf("Um código carrega 2 elevado à potência %d mensagens em blocos de comprimento n = %d usos do canal. Calcule sua taxa R = k/n em bits por uso do canal com k = %d. Arredonde para 3 casas decimais.", k, n, k)
	ex := fmt.Sprintf("Escreva M = 2 elevado à potência %d como 2 elevado à potência nR, então R = %d/%d = %s bits por uso.", k, k, n, ans)
	return mk(concept, "ca_rate", kp, q, ans, ex, "bits/uso", map[string]string{"k": i2s(k), "n": i2s(n)})
}

func genCABlocklength(concept string, kp int) generator.Problem {
	k := limit(1, 500)
	r := limit(1, 20)
	n := (k + r - 1) / r
	ans := f2(float64(n))
	q := fmt.Sprintf("Um transmissor envia uma de 2 elevado à potência %d mensagens a uma taxa R = %d bits por uso do canal. Calcule o comprimento mínimo de bloco n = ceil(%d/%d) em usos do canal. Arredonde para 2 casas decimais.", k, r, k, r)
	ex := fmt.Sprintf("Precisamos de nR >= %d, então n = ceil(%d/%d) = %d usos do canal.", k, k, r, n)
	return mk(concept, "ca_blocklength", kp, q, ans, ex, "usos do canal", map[string]string{"k": i2s(k), "r": i2s(r)})
}

func genCAMessageCount(concept string, kp int) generator.Problem {
	n := limit(2, 12)
	r := limit(1, 8)
	if n*r > maxPowerExponent {
		n = maxPowerExponent / r
		if n < 2 {
			n = 2
		}
	}
	val := math.Pow(2, float64(n*r))
	ans := f2(val)
	q := fmt.Sprintf("Um código opera a uma taxa R = %d bits por uso do canal com comprimento de bloco n = %d. Calcule o número de mensagens 2 elevado à potência nR que o código pode carregar. Arredonde para 2 casas decimais.", r, n)
	ex := fmt.Sprintf("O expoente de mensagens é nR = %d vezes %d = %d, então o código tem 2 elevado à potência %d = %s palavras-código.", n, r, n*r, n*r, ans)
	return mk(concept, "ca_message_count", kp, q, ans, ex, "messages", map[string]string{"n": i2s(n), "r": i2s(r)})
}

func genCCRateUpper(concept string, kp int) generator.Problem {
	dens := []int{8, 16, 32, 64}
	den := dens[rand.Intn(len(dens))]
	n := limit(2, 100)
	c := limit(1, 20)
	pen := limit(1, den/2-1)
	pe := float64(pen) / float64(den)
	val := (float64(n*c) + 1) / (float64(n) * (1 - pe))
	ans := f3(val)
	q := fmt.Sprintf("Um canal tem capacidade C = %d bits por uso e comprimento de bloco n = %d. Se a probabilidade média de erro é Pe = %d/%d, use a recíproca de Fano R <= (nC+1)/(n(1-Pe)) para calcular um limite superior da taxa alcançável em bits por uso. Arredonde para 3 casas decimais.", c, n, pen, den)
	ex := fmt.Sprintf("Substitua: (%d vezes %d + 1)/(%d vezes (1-%d/%d)) = %s bits por uso.", n, c, n, pen, den, ans)
	return mk(concept, "cc_rate_upper", kp, q, ans, ex, "bits/uso", map[string]string{"n": i2s(n), "c": i2s(c), "pen": i2s(pen), "den": i2s(den)})
}

func genCCLogMUpper(concept string, kp int) generator.Problem {
	dens := []int{8, 16, 32, 64}
	den := dens[rand.Intn(len(dens))]
	n := limit(2, 100)
	c := limit(1, 20)
	pen := limit(1, den/2-1)
	pe := float64(pen) / float64(den)
	val := (float64(n*c) + 1) / (1 - pe)
	ans := f3(val)
	q := fmt.Sprintf("Um canal tem capacidade C = %d bits por uso e comprimento de bloco n = %d. Com probabilidade de erro Pe = %d/%d, use a recíproca de Fano log2 M <= (nC+1)/(1-Pe) para limitar o expoente de mensagens em bits. Arredonde para 3 casas decimais.", c, n, pen, den)
	ex := fmt.Sprintf("Calcule (%d vezes %d + 1)/(1 - %d/%d) = %s bits para o máximo log2 M.", n, c, pen, den, ans)
	return mk(concept, "cc_logm_upper", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "c": i2s(c), "pen": i2s(pen), "den": i2s(den)})
}

func genCCEquivocation(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	pen := limit(1, den/2-1)
	m := 1 << limit(2, 10)
	pe := float64(pen) / float64(den)
	val := h2(pe) + pe*log2(float64(m-1))
	ans := f3(val)
	q := fmt.Sprintf("Para M = %d mensagens e probabilidade de erro Pe = %d/%d, use a desigualdade de Fano para calcular o limite superior H(W|Y) <= h2(Pe) + Pe log2(M-1) em bits. Arredonde para 3 casas decimais.", m, pen, den)
	ex := fmt.Sprintf("Calcule h2(%d/%d) + (%d/%d) log2(%d) = %s bits.", pen, den, pen, den, m-1, ans)
	return mk(concept, "cc_equivocation", kp, q, ans, ex, "bits", map[string]string{"pen": i2s(pen), "m": i2s(m), "den": i2s(den)})
}

func genFBBSC(concept string, kp int) generator.Problem {
	den := pickLargeDen()
	en := limit(1, den/2-1)
	e := float64(en) / float64(den)
	val := 1 - h2(e)
	ans := f3(val)
	q := fmt.Sprintf("Um canal binário simétrico tem probabilidade de cruzamento %d/%d e há realimentação sem ruído disponível no transmissor. Calcule sua capacidade com realimentação em bits por uso. Arredonde para 3 casas decimais.", en, den)
	ex := fmt.Sprintf("A realimentação não altera a capacidade de um canal sem memória, então a capacidade com realimentação é 1 - h2(%d/%d) = %s bits por uso.", en, den, ans)
	return mk(concept, "fb_bsc_capacity", kp, q, ans, ex, "bits/uso", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genFBBEC(concept string, kp int) generator.Problem {
	den := pickLargeDen()
	en := limit(1, den-1)
	e := float64(en) / float64(den)
	val := 1 - e
	ans := f3(val)
	q := fmt.Sprintf("Um canal binário com apagamento apaga símbolos com probabilidade %d/%d e tem realimentação sem ruído. Calcule sua capacidade com realimentação em bits por uso. Arredonde para 3 casas decimais.", en, den)
	ex := fmt.Sprintf("A realimentação deixa a capacidade de apagamento sem memória inalterada em 1 - %d/%d = %s bits por uso.", en, den, ans)
	return mk(concept, "fb_bec_capacity", kp, q, ans, ex, "bits/uso", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genFBARQ(concept string, kp int) generator.Problem {
	den := pickLargeDen()
	en := limit(1, den-1)
	e := float64(en) / float64(den)
	val := 1 / (1 - e)
	ans := f3(val)
	q := fmt.Sprintf("Um transmissor usa realimentação em um canal binário com apagamento com probabilidade de apagamento %d/%d, retransmitindo cada símbolo apagado até que ele chegue. Calcule o número esperado de usos do canal por símbolo entregue. Arredonde para 3 casas decimais.", en, den)
	ex := fmt.Sprintf("O número de usos é geométrico com probabilidade de sucesso 1 - %d/%d, então sua média é 1/(1 - %d/%d) = %s.", en, den, en, den, ans)
	return mk(concept, "fb_arq_expected", kp, q, ans, ex, "usos do canal", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genSCSUses(concept string, kp int) generator.Problem {
	h := limit(1, 200)
	c := limit(1, 200)
	val := float64(h) / float64(c)
	ans := f3(val)
	q := fmt.Sprintf("Uma fonte tem entropia H = %d bits por símbolo da fonte e um canal tem capacidade C = %d bits por uso do canal. Pela separação fonte-canal, calcule o número mínimo de usos do canal por símbolo da fonte H/C. Arredonde para 3 casas decimais.", h, c)
	ex := fmt.Sprintf("A separação exige taxas compatíveis, então a razão é %d/%d = %s usos do canal por símbolo da fonte.", h, c, ans)
	return mk(concept, "scs_uses_per_symbol", kp, q, ans, ex, "usos do canal/símbolo", map[string]string{"h": i2s(h), "c": i2s(c)})
}

func genSCSBitRate(concept string, kp int) generator.Problem {
	s := limit(2, 500)
	h := limit(1, 100)
	val := float64(s * h)
	ans := f2(val)
	q := fmt.Sprintf("Uma fonte produz %d símbolos por segundo com entropia H = %d bits por símbolo. Calcule a taxa de bits de canal necessária em bits por segundo sob codificação separada de fonte e canal. Arredonde para 2 casas decimais.", s, h)
	ex := fmt.Sprintf("Multiplique a taxa de símbolos pela entropia: %d vezes %d = %s bits por segundo.", s, h, ans)
	return mk(concept, "scs_bit_rate", kp, q, ans, ex, "bits/s", map[string]string{"s": i2s(s), "h": i2s(h)})
}

func genSCSBlockUses(concept string, kp int) generator.Problem {
	m := limit(2, 500)
	h := limit(1, 20)
	c := limit(1, 20)
	val := (m*h + c - 1) / c
	ans := f2(float64(val))
	q := fmt.Sprintf("Um bloco de fonte de M = %d símbolos tem entropia H = %d bits por símbolo e deve percorrer um canal de capacidade C = %d bits por uso. Calcule o número mínimo de usos do canal ceil(MH/C). Arredonde para 2 casas decimais.", m, h, c)
	ex := fmt.Sprintf("O bloco carrega %d vezes %d = %d bits, então precisa de ceil(%d/%d) = %d usos do canal.", m, h, m*h, m*h, c, val)
	return mk(concept, "scs_block_uses", kp, q, ans, ex, "usos do canal", map[string]string{"m": i2s(m), "h": i2s(h), "c": i2s(c)})
}

func genEEBhattacharyya(concept string, kp int) generator.Problem {
	dens := []int{32, 64, 128, 256}
	den := dens[rand.Intn(len(dens))]
	en := limit(1, den/2-1)
	e := float64(en) / float64(den)
	z := 2 * math.Sqrt(e*(1-e))
	ans := f3(z)
	q := fmt.Sprintf("Um canal binário simétrico tem probabilidade de cruzamento %d/%d. Calcule seu parâmetro de Bhattacharyya Z = 2 sqrt(e(1-e)). Arredonde para 3 casas decimais.", en, den)
	ex := fmt.Sprintf("Substitua e = %d/%d: Z = 2 sqrt((%d/%d)(1-%d/%d)) = %s.", en, den, en, den, en, den, ans)
	return mk(concept, "ee_bhattacharyya", kp, q, ans, ex, "dimensionless", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genEECutoff(concept string, kp int) generator.Problem {
	dens := []int{32, 64, 128, 256}
	den := dens[rand.Intn(len(dens))]
	en := limit(1, den/2-1)
	e := float64(en) / float64(den)
	z := 2 * math.Sqrt(e*(1-e))
	val := 1 - log2(1+z)
	ans := f3(val)
	q := fmt.Sprintf("Para um canal binário simétrico com probabilidade de cruzamento %d/%d, calcule a taxa de corte da codificação aleatória R0 = 1 - log2(1 + 2 sqrt(e(1-e))) em bits por uso. Arredonde para 3 casas decimais.", en, den)
	ex := fmt.Sprintf("O parâmetro de Bhattacharyya é %.4f, então R0 = 1 - log2(1 + %.4f) = %s bits por uso.", z, z, ans)
	return mk(concept, "ee_cutoff_rate", kp, q, ans, ex, "bits/uso", map[string]string{"en": i2s(en), "den": i2s(den)})
}

func genEEUnion(concept string, kp int) generator.Problem {
	n := limit(10, 50)
	en := limit(1, 2)
	m := limit(2, 4)
	e := float64(en) / 8
	z := 2 * math.Sqrt(e*(1-e))
	val := -log2(float64(m)) - float64(n)*log2(z)
	ans := f3(val)
	q := fmt.Sprintf("Um código aleatório tem M = %d palavras-código e comprimento de bloco n = %d em um canal binário simétrico com cruzamento %d/8. Calcule o expoente de erro do limitante de união menos log2(M vezes Z elevado à potência n) em bits, onde Z = 2 sqrt(e(1-e)). Arredonde para 3 casas decimais.", m, n, en)
	ex := fmt.Sprintf("Z é %.4f, então -log2(%d) - %d log2(%.4f) = %s bits; um expoente positivo limita a probabilidade de erro por 2 elevado à potência menos %s.", z, m, n, z, ans, ans)
	return mk(concept, "ee_union_bound_exponent", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "en": i2s(en), "m": i2s(m), "den": "8"})
}
