package informationtheory

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/chuma-beep/mathua/internal/generator"
)

func sourceConcepts() []infoGen {
	return []infoGen{
		{id: "info.src.aep", label: "Propriedade de equipartição assintótica", kps: [3]kpFunc{genAEPSelfInfo, genAEPCount, genAEPEmpirical}},
		{id: "info.src.typical_sets", label: "Conjuntos típicos e limites de volume", kps: [3]kpFunc{genTSSelfInfo, genTSSizeBound, genTSSpaceFraction}},
		{id: "info.src.prefix_codes", label: "Códigos unicamente decodificáveis e de prefixo", kps: [3]kpFunc{genPCKraftScaled, genPCExtension, genPCForbidden}},
		{id: "info.src.kraft_mcmillan", label: "Desigualdades de Kraft e McMillan para comprimentos de palavras-código", kps: [3]kpFunc{genKMKraftScaled, genKMExpectedLength, genKMEntropyLower}},
		{id: "info.src.shannon_source", label: "Teorema da codificação de fonte sem ruído de Shannon", kps: [3]kpFunc{genSSUpperBound, genSSBlockBound, genSSIdealLength}},
		{id: "info.src.huffman_optimality", label: "Otimidade e redundância da codificação de Huffman", kps: [3]kpFunc{genHuffThree, genHuffFour, genHuffRedundancy}},
		{id: "info.src.shannon_fano_elias", label: "Codificação de Shannon-Fano-Elias e aritmética", kps: [3]kpFunc{genSFELength, genSFEMidpoint, genSFEExpected}},
		{id: "info.src.lempel_ziv", label: "Análise por dicionário e compressão de Lempel-Ziv", kps: [3]kpFunc{genLZPhrases, genLZCapacity, genLZPointerBits}},
		{id: "info.src.universal_redundancy", label: "Codificação universal de fonte e redundância minimax", kps: [3]kpFunc{genUREnumerative, genURKTBound, genURKTProb}},
		{id: "info.src.shannon_source_markov", label: "Codificação de fonte em blocos para fontes de Markov", kps: [3]kpFunc{genSMRate, genSMBlockEntropy, genSMConditional}},
	}
}

func genAEPSelfInfo(concept string, kp int) generator.Problem {
	n := limit(2, 100)
	h := limit(1, 20)
	val := float64(n * h)
	ans := f2(val)
	q := fmt.Sprintf("Uma fonte iid tem entropia %d bits por símbolo. Uma sequência de comprimento %d é típica, então sua autoinformação é aproximadamente nH bits. Calcule essa autoinformação em bits. Arredonde para 2 casas decimais.", h, n)
	ex := fmt.Sprintf("A AEP dá menos log2 da probabilidade de uma sequência típica, aproximadamente %d vezes %d = %s bits.", n, h, ans)
	return mk(concept, "aep_self_info", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "h": i2s(h)})
}

func genAEPCount(concept string, kp int) generator.Problem {
	n := limit(2, 12)
	h := limit(1, 8)
	if n*h > maxPowerExponent {
		n = maxPowerExponent / h
		if n < 2 {
			n = 2
		}
	}
	exp := n * h
	val := math.Pow(2, float64(exp))
	ans := f2(val)
	q := fmt.Sprintf("Uma fonte iid tem entropia %d bits por símbolo. Estime o número de sequências típicas de comprimento n = %d como 2 elevado a nH. Arredonde para 2 casas decimais.", h, n)
	ex := fmt.Sprintf("Com nH = %d vezes %d = %d bits, o conjunto típico contém cerca de 2 elevado a %d = %s sequências.", n, h, exp, exp, ans)
	return mk(concept, "aep_typical_count", kp, q, ans, ex, "sequences", map[string]string{"n": i2s(n), "h": i2s(h)})
}

func genAEPEmpirical(concept string, kp int) generator.Problem {
	n := limit(4, 60)
	k := limit(1, n-2)
	h := h2(float64(k) / float64(n))
	val := float64(n) * h
	ans := f3(val)
	q := fmt.Sprintf("Uma sequência binária de comprimento n = %d tem k = %d uns. Calcule seu expoente empírico do conjunto típico n h2(k/n) em bits. Arredonde para 3 casas decimais.", n, k)
	ex := fmt.Sprintf("A fração empírica é %d/%d, então h2(k/n) é %.4f bits e multiplicando por %d obtém-se %s bits.", k, n, h, n, ans)
	return mk(concept, "aep_empirical_entropy", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "k": i2s(k)})
}

func genTSSelfInfo(concept string, kp int) generator.Problem {
	n := limit(2, 100)
	h := limit(2, 20)
	eps := 1
	val := float64(n * (h - eps))
	ans := f2(val)
	q := fmt.Sprintf("Para sequências típicas de comprimento n = %d de uma fonte com entropia H = %d bits e tolerância epsilon = %d, cada sequência tem probabilidade no máximo 2 elevado a -n(H-epsilon). Calcule n(H-epsilon) em bits. Arredonde para 2 casas decimais.", n, h, eps)
	ex := fmt.Sprintf("Subtraia epsilon de H e multiplique por n: %d vezes (%d-%d) = %s bits.", n, h, eps, ans)
	return mk(concept, "ts_selfinfo_min", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "h": i2s(h), "eps": i2s(eps)})
}

func genTSSizeBound(concept string, kp int) generator.Problem {
	n := limit(2, 15)
	h := limit(1, 8)
	eps := limit(1, 3)
	if n*(h+eps) > maxPowerExponent {
		n = maxPowerExponent / (h + eps)
		if n < 2 {
			n = 2
		}
		if n*(h+eps) > maxPowerExponent {
			eps = maxPowerExponent/n - h
		}
	}
	exp := n * (h + eps)
	val := math.Pow(2, float64(exp))
	ans := f2(val)
	q := fmt.Sprintf("Para sequências típicas de comprimento n = %d com entropia H = %d bits e tolerância epsilon = %d, o conjunto típico tem tamanho no máximo 2 elevado a n(H+epsilon). Calcule esse limite superior para o número de sequências típicas. Arredonde para 2 casas decimais.", n, h, eps)
	ex := fmt.Sprintf("O expoente é %d vezes (%d+%d) = %d bits, então o limite de tamanho é 2 elevado a %d = %s sequências.", n, h, eps, exp, exp, ans)
	return mk(concept, "ts_size_bound", kp, q, ans, ex, "sequences", map[string]string{"n": i2s(n), "h": i2s(h), "eps": i2s(eps)})
}

func genTSSpaceFraction(concept string, kp int) generator.Problem {
	m := limit(2, 3)
	h := limit(1, m-1)
	n := limit(2, 100)
	val := float64(n * (m - h))
	ans := f2(val)
	q := fmt.Sprintf("Uma fonte com entropia H = %d bits emite símbolos de um alfabeto de 2 elevado a %d símbolos. O conjunto típico ocupa uma fração de cerca de 2 elevado a -n(log2|X|-H) de todas as cadeias de comprimento n. Calcule n(log2|X|-H) em bits para n = %d. Arredonde para 2 casas decimais.", h, m, n)
	ex := fmt.Sprintf("O alfabeto tem tamanho log2 %d, então o expoente é %d vezes (%d-%d) = %s bits.", m, n, m, h, ans)
	return mk(concept, "ts_space_fraction", kp, q, ans, ex, "bits", map[string]string{"m": i2s(m), "h": i2s(h), "n": i2s(n)})
}

func genPCKraftScaled(concept string, kp int) generator.Problem {
	l1, l2, l3 := limit(2, 8), limit(2, 8), limit(2, 8)
	L := 8
	val := (1 << (L - l1)) + (1 << (L - l2)) + (1 << (L - l3))
	ans := f2(float64(val))
	q := fmt.Sprintf("Um código de prefixo binário tem três palavras-código de comprimentos %d, %d e %d. Calcule a soma de Kraft escalonada inteira obtida multiplicando a soma de Kraft dos três termos por 2 elevado à potência %d. Arredonde para 2 casas decimais.", l1, l2, l3, L)
	ex := fmt.Sprintf("Cada termo escalonado é 2 elevado à potência %d menos seu comprimento, então a soma é %d + %d + %d = %d, que é no máximo 2 elevado à potência %d = 256 pela desigualdade de Kraft.", L, 1<<(L-l1), 1<<(L-l2), 1<<(L-l3), val, L)
	return mk(concept, "pc_kraft_scaled", kp, q, ans, ex, "unidades escalonadas", map[string]string{"l1": i2s(l1), "l2": i2s(l2), "l3": i2s(l3), "L": i2s(L)})
}

func genPCExtension(concept string, kp int) generator.Problem {
	l := limit(1, 20)
	n := limit(l+1, 30)
	val := 1 << (n - l)
	ans := f2(float64(val))
	q := fmt.Sprintf("Um código binário livre de prefixo contém uma palavra-código de comprimento %d. Calcule quantas cadeias binárias de comprimento n = %d começam com essa palavra-código. Arredonde para 2 casas decimais.", l, n)
	ex := fmt.Sprintf("Após fixar os primeiros %d bits, os %d - %d = %d bits restantes são livres, dando 2 elevado à potência %d = %d cadeias.", l, n, l, n-l, n-l, val)
	return mk(concept, "pc_extension_count", kp, q, ans, ex, "strings", map[string]string{"l": i2s(l), "n": i2s(n)})
}

func genPCForbidden(concept string, kp int) generator.Problem {
	l1 := 1
	l2 := limit(2, 10)
	n := limit(l2+1, 20)
	val := (1 << n) - (1 << (n - l1)) - (1 << (n - l2))
	ans := f2(float64(val))
	q := fmt.Sprintf("Cadeias binárias de comprimento n = %d são filtradas proibindo dois prefixos disjuntos de comprimentos %d e %d. Calcule o número de cadeias de comprimento %d que evitam ambos os prefixos. Arredonde para 2 casas decimais.", n, l1, l2, n)
	ex := fmt.Sprintf("Os prefixos eliminam %d + %d cadeias, deixando %d - %d - %d = %d cadeias disponíveis.", 1<<(n-l1), 1<<(n-l2), 1<<n, 1<<(n-l1), 1<<(n-l2), val)
	return mk(concept, "pc_forbidden_available", kp, q, ans, ex, "strings", map[string]string{"n": i2s(n), "l1": i2s(l1), "l2": i2s(l2)})
}

func genKMKraftScaled(concept string, kp int) generator.Problem {
	D := limit(2, 3)
	l1, l2, l3 := limit(2, 8), limit(2, 8), limit(2, 8)
	L := 8
	p := func(base, exp int) int {
		out := 1
		for i := 0; i < exp; i++ {
			out *= base
		}
		return out
	}
	val := p(D, L-l1) + p(D, L-l2) + p(D, L-l3)
	ans := f2(float64(val))
	q := fmt.Sprintf("Um código de prefixo sobre um alfabeto de %d símbolos tem comprimentos de palavra-código %d, %d e %d. Calcule a soma de Kraft escalonada inteira obtida multiplicando a soma de Kraft dos três termos por %d elevado à potência %d. Arredonde para 2 casas decimais.", D, l1, l2, l3, D, L)
	ex := fmt.Sprintf("Os três termos escalonados são %d, %d e %d, dando %d na escala comum %d elevado à potência %d.", p(D, L-l1), p(D, L-l2), p(D, L-l3), val, D, L)
	return mk(concept, "km_scaled_kraft", kp, q, ans, ex, "unidades escalonadas", map[string]string{"D": i2s(D), "l1": i2s(l1), "l2": i2s(l2), "l3": i2s(l3), "L": i2s(L)})
}

func genKMExpectedLength(concept string, kp int) generator.Problem {
	c1, c2, c3 := limit(1, 30), limit(1, 30), limit(1, 30)
	l1, l2, l3 := limit(1, 10), limit(1, 10), limit(1, 10)
	t := c1 + c2 + c3
	val := float64(c1*l1+c2*l2+c3*l3) / float64(t)
	ans := f3(val)
	q := fmt.Sprintf("Um código atribui comprimentos %d, %d e %d a símbolos com frequências %d, %d e %d. Calcule o comprimento esperado da palavra-código em bits. Arredonde para 3 casas decimais.", l1, l2, l3, c1, c2, c3)
	ex := fmt.Sprintf("Faça a média dos comprimentos por frequência: (%d vezes %d + %d vezes %d + %d vezes %d)/(%d+%d+%d) = %s bits.", c1, l1, c2, l2, c3, l3, c1, c2, c3, ans)
	return mk(concept, "km_expected_length", kp, q, ans, ex, "bits", map[string]string{"c1": i2s(c1), "c2": i2s(c2), "c3": i2s(c3), "l1": i2s(l1), "l2": i2s(l2), "l3": i2s(l3)})
}

func genKMEntropyLower(concept string, kp int) generator.Problem {
	c1, c2, c3 := limit(1, 30), limit(1, 30), limit(1, 30)
	t := c1 + c2 + c3
	h := h2Multi([]int{c1, c2, c3}, t)
	ans := f3(h)
	q := fmt.Sprintf("Uma fonte tem três símbolos com frequências %d, %d e %d. Calcule o limite inferior da entropia da fonte em bits para codificação de prefixo. Arredonde para 3 casas decimais.", c1, c2, c3)
	ex := fmt.Sprintf("Normalize as frequências por %d e some menos probabilidade vezes log2(probabilidade) para obter %s bits, o limite inferior de McMillan para qualquer código de prefixo.", t, ans)
	return mk(concept, "km_entropy_lower", kp, q, ans, ex, "bits", map[string]string{"c1": i2s(c1), "c2": i2s(c2), "c3": i2s(c3)})
}

func genSSUpperBound(concept string, kp int) generator.Problem {
	h := limit(1, 200)
	val := float64(h) + 1
	ans := f2(val)
	q := fmt.Sprintf("Um código de prefixo binário sem erro tem comprimento esperado L satisfazendo H <= L < H + 1 com H = %d bits. Calcule o extremo superior H + 1 em bits. Arredonde para 2 casas decimais.", h)
	ex := fmt.Sprintf("Adicionar um bit de sobrecarga dá %d + 1 = %s bits.", h, ans)
	return mk(concept, "ss_upper_bound", kp, q, ans, ex, "bits", map[string]string{"h": i2s(h)})
}

func genSSBlockBound(concept string, kp int) generator.Problem {
	h := limit(1, 100)
	n := limit(2, 200)
	val := float64(h) + 1/float64(n)
	ans := f3(val)
	q := fmt.Sprintf("Uma fonte tem entropia %d bits por símbolo. Codificar blocos de n = %d símbolos dá comprimento esperado por símbolo abaixo de H + 1/n. Calcule esse limite superior em bits por símbolo. Arredonde para 3 casas decimais.", h, n)
	ex := fmt.Sprintf("Calcule %d + 1/%d = %s bits por símbolo.", h, n, ans)
	return mk(concept, "ss_block_bound", kp, q, ans, ex, "bits/símbolo", map[string]string{"h": i2s(h), "n": i2s(n)})
}

func genSSIdealLength(concept string, kp int) generator.Problem {
	d := limit(2, 500)
	l := ceilLog2Int(d)
	ans := f2(float64(l))
	q := fmt.Sprintf("Um símbolo tem probabilidade 1/%d. Calcule o comprimento ideal de Shannon da palavra-código ceil(log2(%d)) em bits. Arredonde para 2 casas decimais.", d, d)
	ex := fmt.Sprintf("O menor inteiro l com 2 elevado à potência l pelo menos %d é %d, então o comprimento ideal é %s bits.", d, l, ans)
	return mk(concept, "ss_ideal_length", kp, q, ans, ex, "bits", map[string]string{"d": i2s(d)})
}

func genHuffThree(concept string, kp int) generator.Problem {
	a, b, c := limit(1, 30), limit(1, 30), limit(1, 30)
	cost := huffCost([]int{a, b, c})
	ans := f2(float64(cost))
	q := fmt.Sprintf("Uma fonte tem três símbolos com frequências %d, %d e %d. Construa uma árvore de Huffman e calcule seu comprimento de caminho ponderado. Arredonde para 2 casas decimais.", a, b, c)
	ex := fmt.Sprintf("Mesclar primeiro as duas menores frequências e depois a soma resultante dá custo total de mesclagem %s para o comprimento de caminho ponderado.", ans)
	return mk(concept, "huff_three_cost", kp, q, ans, ex, "unidades ponderadas", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c)})
}

func genHuffFour(concept string, kp int) generator.Problem {
	a, b, c, d := limit(1, 20), limit(1, 20), limit(1, 20), limit(1, 20)
	cost := huffCost([]int{a, b, c, d})
	ans := f2(float64(cost))
	q := fmt.Sprintf("Uma fonte tem quatro símbolos com frequências %d, %d, %d e %d. Construa uma árvore de Huffman e calcule seu comprimento de caminho ponderado. Arredonde para 2 casas decimais.", a, b, c, d)
	ex := fmt.Sprintf("Mescle repetidamente os dois menores pesos; a soma dos %d pesos de mesclagem é igual ao comprimento de caminho ponderado %s.", 3, ans)
	return mk(concept, "huff_four_cost", kp, q, ans, ex, "unidades ponderadas", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c), "d": i2s(d)})
}

func genHuffRedundancy(concept string, kp int) generator.Problem {
	a, b, c := limit(1, 20), limit(1, 20), limit(1, 20)
	t := a + b + c
	cost := huffCost([]int{a, b, c})
	h := h2Multi([]int{a, b, c}, t)
	red := float64(cost)/float64(t) - h
	ans := f3(red)
	q := fmt.Sprintf("Uma fonte tem três símbolos com frequências %d, %d e %d. Calcule a redundância L - H em bits entre seu código de Huffman e a entropia da fonte. Arredonde para 3 casas decimais.", a, b, c)
	ex := fmt.Sprintf("Comprimento ponderado de Huffman %d dividido por %d menos entropia %.4f dá redundância %s bits, que é não negativa.", cost, t, h, ans)
	return mk(concept, "huff_redundancy", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c)})
}

func ceilLog2Ratio(den, num int) int {
	k := 0
	p := 1
	for p*num < den {
		p *= 2
		k++
	}
	return k
}

func genSFELength(concept string, kp int) generator.Problem {
	d := limit(8, 256)
	a := limit(1, d-1)
	l := ceilLog2Ratio(d, a) + 1
	ans := f2(float64(l))
	q := fmt.Sprintf("Um símbolo tem probabilidade %d/%d em uma fonte finita. Calcule seu comprimento de palavra-código de Shannon-Fano-Elias ceil(log2(%d/%d)) + 1 em bits. Arredonde para 2 casas decimais.", a, d, d, a)
	ex := fmt.Sprintf("O menor k com 2 elevado à potência k pelo menos %d/%d é %d, então o comprimento SFE é %d + 1 = %s bits.", d, a, ceilLog2Ratio(d, a), ceilLog2Ratio(d, a), ans)
	return mk(concept, "sfe_length", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "d": i2s(d)})
}

func genSFEMidpoint(concept string, kp int) generator.Problem {
	d := pickInt([]int{8, 16, 32, 64, 128})
	a := limit(1, d-1)
	c := limit(0, d-a)
	mid := (float64(c) + float64(a)/2) / float64(d)
	ans := f4(mid)
	q := fmt.Sprintf("Em uma fonte ordenada com massa total %d, um símbolo tem probabilidade %d/%d e massa acumulada anterior %d/%d. Calcule o ponto médio de seu intervalo F + p/2 como decimal. Arredonde para 4 casas decimais.", d, a, d, c, d)
	ex := fmt.Sprintf("O ponto médio é (%d + %d/2)/%d = (%d)/%d = %s.", c, a, d, 2*c+a, 2*d, ans)
	return mk(concept, "sfe_midpoint", kp, q, ans, ex, "probability", map[string]string{"a": i2s(a), "d": i2s(d), "c": i2s(c)})
}

func genSFEExpected(concept string, kp int) generator.Problem {
	c1, c2, c3 := limit(1, 30), limit(1, 30), limit(1, 30)
	d := c1 + c2 + c3
	l1 := ceilLog2Ratio(d, c1) + 1
	l2 := ceilLog2Ratio(d, c2) + 1
	l3 := ceilLog2Ratio(d, c3) + 1
	val := (float64(c1*l1) + float64(c2*l2) + float64(c3*l3)) / float64(d)
	ans := f3(val)
	q := fmt.Sprintf("Uma fonte tem três símbolos com frequências %d, %d e %d. Usando comprimentos de Shannon-Fano-Elias ceil(log2(D/c))+1 com D = %d, calcule o comprimento esperado da palavra-código em bits. Arredonde para 3 casas decimais.", c1, c2, c3, d)
	ex := fmt.Sprintf("Os comprimentos SFE são %d, %d e %d; ponderar pelas contagens sobre %d dá %s bits.", l1, l2, l3, d, ans)
	return mk(concept, "sfe_expected_length", kp, q, ans, ex, "bits", map[string]string{"c1": i2s(c1), "c2": i2s(c2), "c3": i2s(c3), "d": i2s(d)})
}

func genLZPhrases(concept string, kp int) generator.Problem {
	n := limit(6, 12)
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('0' + rand.Intn(2))
	}
	s := string(b)
	ph := lz78Phrases(s)
	ans := f2(float64(ph))
	q := fmt.Sprintf("Analise a cadeia binária %s de forma gulosa com o algoritmo LZ78, construindo novas frases do dicionário da esquerda para a direita. Calcule o número de frases produzidas. Arredonde para 2 casas decimais.", s)
	ex := fmt.Sprintf("Lendo da esquerda para a direita e iniciando uma nova frase na primeira falha do dicionário, obtêm-se %d frases LZ78 para esta cadeia.", ph)
	return mk(concept, "lz78_phrase_count", kp, q, ans, ex, "phrases", map[string]string{"s": s})
}

func genLZCapacity(concept string, kp int) generator.Problem {
	l := limit(2, 18)
	val := (1 << (l + 1)) - 2
	ans := f2(float64(val))
	q := fmt.Sprintf("Um dicionário LZ binário armazena toda string binária não vazia de comprimento no máximo %d. Calcule quantas entradas esse dicionário pode conter. Arredonde para 2 casas decimais.", l)
	ex := fmt.Sprintf("Somar 2 elevado à potência k para k de 1 até %d dá 2 elevado à potência %d+1 menos 2 = %s entradas.", l, l, ans)
	return mk(concept, "lz_dictionary_capacity", kp, q, ans, ex, "entries", map[string]string{"l": i2s(l)})
}

func genLZPointerBits(concept string, kp int) generator.Problem {
	d := limit(1, 1000)
	bits := ceilLog2Int(d + 1)
	ans := f2(float64(bits))
	q := fmt.Sprintf("Um dicionário LZ78 contém atualmente %d frases. Um novo ponteiro de frase deve escolher entre o ponteiro vazio e todas as frases existentes. Calcule o número de bits de ponteiro ceil(log2(%d+1)) necessários. Arredonde para 2 casas decimais.", d, d)
	ex := fmt.Sprintf("Há %d escolhas de ponteiro, e a menor largura de bits fixa que as cobre é %d bits.", d+1, bits)
	return mk(concept, "lz_pointer_bits", kp, q, ans, ex, "bits", map[string]string{"d": i2s(d)})
}

func genUREnumerative(concept string, kp int) generator.Problem {
	n := limit(4, 60)
	k := limit(1, n-1)
	val := log2Choose(n, k)
	ans := f3(val)
	q := fmt.Sprintf("Um bloco binário de comprimento n = %d tem exatamente k = %d uns. Calcule o comprimento do código enumerativo log2 do coeficiente binomial C(n,k) em bits. Arredonde para 3 casas decimais.", n, k)
	ex := fmt.Sprintf("Há C(%d,%d) = %d sequências desse tipo, então o índice enumerativo precisa de log2(%d) = %s bits.", n, k, chooseInt(n, k), chooseInt(n, k), ans)
	return mk(concept, "ur_enumerative_length", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "k": i2s(k)})
}

func genURKTBound(concept string, kp int) generator.Problem {
	n := limit(4, 500)
	val := 0.5*log2(float64(n)) + 1
	ans := f3(val)
	q := fmt.Sprintf("Para um código universal binário de Krichevsky-Trofimov em blocos de comprimento n = %d, a redundância é no máximo (1/2) log2(n) + 1 bits. Calcule esse limite em bits. Arredonde para 3 casas decimais.", n)
	ex := fmt.Sprintf("Calcule 0.5 log2(%d) + 1 = %s bits.", n, ans)
	return mk(concept, "ur_kt_redundancy_bound", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n)})
}

func genURKTProb(concept string, kp int) generator.Problem {
	n := limit(4, 30)
	k := limit(0, n)
	num := 1.0
	for i := 0; i < k; i++ {
		num *= float64(i) + 0.5
	}
	for j := 0; j < n-k; j++ {
		num *= float64(j) + 0.5
	}
	den := 1.0
	for i := 0; i < n; i++ {
		den *= float64(i + 1)
	}
	prob := num / den
	val := -math.Log2(prob)
	ans := f3(val)
	q := fmt.Sprintf("Sob a mistura binária de Krichevsky-Trofimov com parâmetro 1/2, uma sequência de comprimento n = %d contém k = %d uns. Calcule seu comprimento de código ideal menos o log2 da probabilidade KT da sequência em bits. Arredonde para 3 casas decimais.", n, k)
	ex := fmt.Sprintf("A probabilidade KT é o produto dos fatores (i+1/2) dividido por n!, então o comprimento do código é %s bits.", ans)
	return mk(concept, "ur_kt_code_length", kp, q, ans, ex, "bits", map[string]string{"n": i2s(n), "k": i2s(k)})
}

func genSMRate(concept string, kp int) generator.Problem {
	dens := []int{16, 32, 64, 128}
	den := dens[rand.Intn(len(dens))]
	an := limit(1, den-1)
	n := limit(2, 50)
	a := float64(an) / float64(den)
	val := float64(n) * h2(a)
	ans := f3(val)
	q := fmt.Sprintf("Uma fonte de Markov binária estacionária inverte seu bit atual com probabilidade %d/%d a cada passo. Para um bloco de n = %d símbolos, calcule n vezes a taxa de entropia h2(%d/%d) em bits. Arredonde para 3 casas decimais.", an, den, n, an, den)
	ex := fmt.Sprintf("A distribuição estacionária é uniforme, então a taxa de entropia é h2(%d/%d) = %.4f bits por símbolo; multiplicando por %d obtém-se %s bits.", an, den, h2(a), n, ans)
	return mk(concept, "sm_block_rate", kp, q, ans, ex, "bits", map[string]string{"an": i2s(an), "n": i2s(n), "den": i2s(den)})
}

func genSMBlockEntropy(concept string, kp int) generator.Problem {
	h1 := limit(1, 50)
	h := limit(1, 50)
	n := limit(2, 100)
	val := float64(h1 + (n-1)*h)
	ans := f2(val)
	q := fmt.Sprintf("Uma fonte de Markov de primeira ordem tem H(X1) = %d bits e cada símbolo posterior tem entropia condicional h = %d bits. Calcule a entropia do bloco H(X1,...,Xn) para n = %d usando a regra da cadeia. Arredonde para 2 casas decimais.", h1, h, n)
	ex := fmt.Sprintf("A entropia do bloco é %d + (%d-1) vezes %d = %s bits.", h1, n, h, ans)
	return mk(concept, "sm_block_entropy", kp, q, ans, ex, "bits", map[string]string{"h1": i2s(h1), "h": i2s(h), "n": i2s(n)})
}

func genSMConditional(concept string, kp int) generator.Problem {
	a, b, c, d := limit(1, 9), limit(1, 9), limit(1, 9), limit(1, 9)
	t := a + b + c + d
	row0, row1 := a+b, c+d
	hxy := log2(float64(t)) - (float64(a)*log2(float64(a))+float64(b)*log2(float64(b))+float64(c)*log2(float64(c))+float64(d)*log2(float64(d)))/float64(t)
	hx := log2(float64(t)) - (float64(row0)*log2(float64(row0))+float64(row1)*log2(float64(row1)))/float64(t)
	ans := f3(hxy - hx)
	q := fmt.Sprintf("Uma distribuição de pares de Markov estacionária tem contagens %d, %d, %d e %d para transições de um total de %d observações. Calcule a entropia condicional H(X2|X1) em bits. Arredonde para 3 casas decimais.", a, b, c, d, t)
	ex := fmt.Sprintf("Subtraia H(X1) = %.4f bits de H(X1,X2) = %.4f bits para obter H(X2|X1) = %s bits.", hx, hxy, ans)
	return mk(concept, "sm_transition_conditional", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a), "b": i2s(b), "c": i2s(c), "d": i2s(d)})
}
