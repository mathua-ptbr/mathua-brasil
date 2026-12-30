package informationtheory

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func continuousConcepts() []infoGen {
	return []infoGen{
		{id: "info.cont.differential_entropy", label: "Entropia diferencial de variáveis aleatórias contínuas", kps: [3]kpFunc{genDEUniform, genDEGaussian, genDEExponential}},
		{id: "info.cont.gaussian_max_ent", label: "A gaussiana maximiza a entropia diferencial", kps: [3]kpFunc{genGMEVariance, genGMEUniformSupport, genGMEKLGap}},
		{id: "info.cont.quantization_ent", label: "Quantização uniforme e limite da entropia diferencial", kps: [3]kpFunc{genQEApprox, genQEMSE, genQEResolution}},
		{id: "info.cont.awgn_channel", label: "Canal com ruído gaussiano branco aditivo", kps: [3]kpFunc{genAWGNRatio, genAWGNDb, genAWGNRequiredSNR}},
		{id: "info.cont.shannon_hartley", label: "Canais limitados em banda e o teorema de Shannon-Hartley", kps: [3]kpFunc{genSHCapacity, genSHSpectral, genSHBandwidth}},
		{id: "info.cont.power_bandwidth", label: "Compromisso potência-largura de banda e limite de Shannon", kps: [3]kpFunc{genPWExpansion, genPWGap, genPWDb}},
		{id: "info.cont.parallel_gaussian", label: "Canais gaussianos paralelos e preenchimento por água", kps: [3]kpFunc{genPGWaterlevel, genPGPower, genPGCapacity}},
		{id: "info.cont.colored_gaussian", label: "Ruído gaussiano colorido e preenchimento espectral por água", kps: [3]kpFunc{genCGWaterlevel, genCGPowerThird, genCGCapacity}},
		{id: "info.cont.mimo_capacity", label: "Canais gaussianos MIMO com múltiplas antenas", kps: [3]kpFunc{genMIMOEqualModes, genMIMORank1, genMIMORankBound}},
		{id: "info.cont.epi", label: "Desigualdade da potência da entropia", kps: [3]kpFunc{genEPISumPower, genEPISumEntropy, genEPIPowerFromEntropy}},
	}
}

func genDEUniform(concept string, kp int) generator.Problem {
	l := limit(2, 1000)
	val := log2(float64(l))
	ans := f3(val)
	q := fmt.Sprintf("Uma variável aleatória contínua é uniforme em um intervalo de comprimento %d. Calcule sua entropia diferencial em bits. Arredonde para 3 casas decimais.", l)
	ex := fmt.Sprintf("Para Uniforme[a,b] a entropia diferencial é log2(b-a) = log2(%d) = %s bits.", l, ans)
	return mk(concept, "de_uniform", kp, q, ans, ex, "bits", map[string]string{"l": i2s(l)})
}

func genDEGaussian(concept string, kp int) generator.Problem {
	v := limit(1, 1000)
	val := 0.5 * log2(2*math.Pi*math.E*float64(v))
	ans := f3(val)
	q := fmt.Sprintf("Uma variável aleatória gaussiana tem variância %d. Calcule sua entropia diferencial em bits. Arredonde para 3 casas decimais.", v)
	ex := fmt.Sprintf("Para uma gaussiana com variância %d, h(X) = 0,5 log2(2 pi e vezes variância) = %s bits.", v, ans)
	return mk(concept, "de_gaussian", kp, q, ans, ex, "bits", map[string]string{"v": i2s(v)})
}

func genDEExponential(concept string, kp int) generator.Problem {
	mu := limit(1, 1000)
	val := log2(math.E * float64(mu))
	ans := f3(val)
	q := fmt.Sprintf("Uma variável aleatória exponencial tem média %d. Calcule sua entropia diferencial em bits. Arredonde para 3 casas decimais.", mu)
	ex := fmt.Sprintf("Para uma exponencial com média mu = %d a densidade tem taxa 1/mu, então h(X) = log2(e mu) = %s bits.", mu, ans)
	return mk(concept, "de_exponential", kp, q, ans, ex, "bits", map[string]string{"mu": i2s(mu)})
}

func genGMEVariance(concept string, kp int) generator.Problem {
	v := limit(1, 1000)
	val := 0.5 * log2(2*math.Pi*math.E*float64(v))
	ans := f3(val)
	q := fmt.Sprintf("Uma distribuição contínua tem variância %d. Calcule a máxima entropia diferencial entre distribuições com essa variância, atingida pela gaussiana, em bits. Arredonde para 3 casas decimais.", v)
	ex := fmt.Sprintf("A gaussiana maximiza a entropia diferencial com variância fixa, dando 0,5 log2(2 pi e vezes %d) = %s bits.", v, ans)
	return mk(concept, "gme_gaussian_variance", kp, q, ans, ex, "bits", map[string]string{"v": i2s(v)})
}

func genGMEUniformSupport(concept string, kp int) generator.Problem {
	a := limit(2, 1000)
	val := log2(float64(a))
	ans := f3(val)
	q := fmt.Sprintf("Uma variável aleatória contínua tem suporte em um intervalo de comprimento %d. Calcule a máxima entropia diferencial sobre todas as densidades nesse intervalo em bits. Arredonde para 3 casas decimais.", a)
	ex := fmt.Sprintf("A densidade uniforme em um intervalo de comprimento %d maximiza a entropia sob uma restrição de suporte, com h = log2(%d) = %s bits.", a, a, ans)
	return mk(concept, "gme_uniform_support", kp, q, ans, ex, "bits", map[string]string{"a": i2s(a)})
}

func genGMEKLGap(concept string, kp int) generator.Problem {
	v := limit(1, 1000)
	hf := limit(1, 2)
	hg := 0.5 * log2(2*math.Pi*math.E*float64(v))
	val := hg - float64(hf)
	ans := f3(val)
	q := fmt.Sprintf("Uma densidade com média 0 e variância %d tem entropia diferencial %d bits. Calcule sua divergência KL em relação à gaussiana com média e variância correspondentes, que é igual a h(G) - h(f) em bits. Arredonde para 3 casas decimais.", v, hf)
	ex := fmt.Sprintf("A gaussiana correspondente tem entropia diferencial 0,5 log2(2 pi e vezes %d) = %.4f bits; subtraindo %d obtém-se a divergência KL %s bits, que é não negativa.", v, hg, hf, ans)
	return mk(concept, "gme_kl_gap", kp, q, ans, ex, "bits", map[string]string{"v": i2s(v), "hf": i2s(hf)})
}

func genQEApprox(concept string, kp int) generator.Problem {
	h := limit(4, 1000)
	k := limit(1, 3)
	// Delta = 2^{-k}, so -log2(Delta) = k and H(X_Delta) is about h(X) + k.
	val := float64(h + k)
	ans := f3(val)
	q := fmt.Sprintf("Uma fonte contínua tem entropia diferencial %d bits e é quantizada com passo Delta = 2 elevado à potência menos %d. Use a aproximação da entropia quantizada h(X) - log2(Delta) em bits. Arredonde para 3 casas decimais.", h, k)
	ex := fmt.Sprintf("Como log2(2 elevado à potência menos %d) = -%d, menos log2(Delta) é %d e a aproximação dá %d + %d = %s bits.", k, k, k, h, k, ans)
	return mk(concept, "qe_entropy_approx", kp, q, ans, ex, "bits", map[string]string{"h": i2s(h), "k": i2s(k)})
}

func genQEMSE(concept string, kp int) generator.Problem {
	d := limit(2, 1000)
	val := float64(d*d) / 12
	ans := f3(val)
	q := fmt.Sprintf("Um quantizador escalar uniforme tem passo %d. Calcule o erro quadrático médio de quantização para uma fonte cujo erro é uniforme em [-Delta/2, Delta/2], que é igual a Delta ao quadrado dividido por 12. Arredonde para 3 casas decimais.", d)
	ex := fmt.Sprintf("A variância de Uniforme[-%d/2, %d/2] é %d ao quadrado dividido por 12 = %s.", d, d, d, ans)
	return mk(concept, "qe_mse_uniform", kp, q, ans, ex, "unidades ao quadrado", map[string]string{"d": i2s(d)})
}

func genQEResolution(concept string, kp int) generator.Problem {
	n := limit(2, 10000)
	val := log2(float64(n))
	ans := f3(val)
	q := fmt.Sprintf("Um quantizador escalar uniforme usa %d níveis de reconstrução. Calcule sua taxa em bits por amostra, log2(%d). Arredonde para 3 casas decimais.", n, n)
	ex := fmt.Sprintf("Identificar um entre %d níveis requer log2(%d) = %s bits por amostra.", n, n, ans)
	return mk(concept, "qe_resolution_bits", kp, q, ans, ex, "bits/amostra", map[string]string{"n": i2s(n)})
}

func genAWGNRatio(concept string, kp int) generator.Problem {
	s := limit(1, 1000)
	n := limit(1, 100)
	val := 0.5 * log2(1+float64(s)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("Um canal real de ruído gaussiano branco aditivo tem potência de sinal %d e potência de ruído %d. Calcule sua capacidade em bits por uso do canal usando 0,5 log2(1 + S/N). Arredonde para 3 casas decimais.", s, n)
	ex := fmt.Sprintf("Com SNR = %d/%d, a capacidade é 0,5 log2(1 + %d/%d) = %s bits por uso.", s, n, s, n, ans)
	return mk(concept, "awgn_capacity_ratio", kp, q, ans, ex, "bits/uso", map[string]string{"s": i2s(s), "n": i2s(n)})
}

func genAWGNDb(concept string, kp int) generator.Problem {
	db10 := limit(0, 1000)
	db := float64(db10) / 10
	snr := math.Pow(10, db/10)
	val := 0.5 * log2(1+snr)
	ans := f3(val)
	q := fmt.Sprintf("Um canal AWGN real opera com relação sinal-ruído de %d/10 dB. Converta para uma razão linear e calcule a capacidade 0,5 log2(1 + SNR) em bits por uso. Arredonde para 3 casas decimais.", db10)
	ex := fmt.Sprintf("SNR = 10 elevado à potência %d/100 = %.4f, então a capacidade é 0,5 log2(1 + %.4f) = %s bits por uso.", db10, snr, snr, ans)
	return mk(concept, "awgn_capacity_db", kp, q, ans, ex, "bits/uso", map[string]string{"db10": i2s(db10)})
}

func genAWGNRequiredSNR(concept string, kp int) generator.Problem {
	rden := limit(2, 100)
	rnum := limit(1, 15*rden)
	exp := 2 * float64(rnum) / float64(rden)
	snr := math.Pow(2, exp) - 1
	ans := f2(snr)
	q := fmt.Sprintf("Um canal AWGN real deve atingir eficiência espectral R = %d/%d bits por uso do canal. Calcule a relação sinal-ruído linear mínima necessária 2 elevado à potência 2R menos 1. Arredonde para 2 casas decimais.", rnum, rden)
	ex := fmt.Sprintf("Como 2R = 2 vezes %d/%d, a SNR necessária é 2 elevado à potência %.4f menos 1 = %s.", rnum, rden, exp, ans)
	return mk(concept, "awgn_required_snr", kp, q, ans, ex, "SNR linear", map[string]string{"rnum": i2s(rnum), "rden": i2s(rden)})
}

func genSHCapacity(concept string, kp int) generator.Problem {
	bKhz := limit(1, 100)
	s := limit(1, 200)
	n := limit(1, 100)
	val := float64(bKhz) * log2(1+float64(s)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("Um canal de ruído gaussiano branco aditivo com banda limitada tem largura de banda %d kHz e SNR = %d/%d. Aplique o teorema de Shannon-Hartley C = B log2(1 + S/N) e calcule a capacidade em kilobits por segundo. Arredonde para 3 casas decimais.", bKhz, s, n)
	ex := fmt.Sprintf("A capacidade é %d kHz vezes log2(1 + %d/%d), que é igual a %s kbps.", bKhz, s, n, ans)
	return mk(concept, "sh_capacity_kbps", kp, q, ans, ex, "kbps", map[string]string{"b_khz": i2s(bKhz), "s": i2s(s), "n": i2s(n)})
}

func genSHSpectral(concept string, kp int) generator.Problem {
	s := limit(1, 200)
	n := limit(1, 100)
	val := log2(1 + float64(s)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("Um canal AWGN com banda limitada tem potência de sinal %d e potência de ruído %d. Calcule sua eficiência espectral C/B = log2(1 + S/N) em bits por segundo por hertz. Arredonde para 3 casas decimais.", s, n)
	ex := fmt.Sprintf("A eficiência espectral é log2(1 + %d/%d) = %s bits/s/Hz.", s, n, ans)
	return mk(concept, "sh_spectral_efficiency", kp, q, ans, ex, "bits/s/Hz", map[string]string{"s": i2s(s), "n": i2s(n)})
}

func genSHBandwidth(concept string, kp int) generator.Problem {
	r := limit(1, 500)
	s := limit(1, 200)
	n := limit(1, 100)
	val := float64(r) / log2(1+float64(s)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("Um canal deve entregar %d kbps com SNR = %d/%d. Inverta o teorema de Shannon-Hartley para calcular a largura de banda necessária B = R / log2(1 + S/N) em kHz. Arredonde para 3 casas decimais.", r, s, n)
	ex := fmt.Sprintf("Divida %d kbps por log2(1 + %d/%d) para obter %s kHz.", r, s, n, ans)
	return mk(concept, "sh_required_bandwidth", kp, q, ans, ex, "kHz", map[string]string{"r_kbps": i2s(r), "s": i2s(s), "n": i2s(n)})
}

func genPWExpansion(concept string, kp int) generator.Problem {
	b := limit(1, 1000)
	val := float64(b) * (math.Pow(2, 1/float64(b)) - 1)
	ans := f3(val)
	q := fmt.Sprintf("Um sistema de comunicação expande a largura de banda por um fator b = %d em relação à sua taxa de dados. Calcule o Eb/N0 linear necessário = b vezes (2 elevado à potência 1/b menos 1). Arredonde para 3 casas decimais.", b)
	ex := fmt.Sprintf("Substitua b = %d: %d vezes (2 elevado à potência 1/%d menos 1) = %s, aproximando-se de ln 2 conforme b cresce.", b, b, b, ans)
	return mk(concept, "pw_expansion_ebno", kp, q, ans, ex, "dimensionless", map[string]string{"b": i2s(b)})
}

func genPWGap(concept string, kp int) generator.Problem {
	b := limit(1, 1000)
	val := float64(b)*(math.Pow(2, 1/float64(b))-1) - math.Ln2
	ans := f4(val)
	q := fmt.Sprintf("Com fator de expansão de largura de banda b = %d, calcule a diferença b vezes (2 elevado à potência 1/b menos 1) menos ln 2 acima do limite de Shannon de largura de banda infinita em unidades lineares de Eb/N0. Arredonde para 4 casas decimais.", b)
	ex := fmt.Sprintf("O Eb/N0 necessário é %.4f e subtraia ln 2 = %.4f para deixar uma diferença de %s.", float64(b)*(math.Pow(2, 1/float64(b))-1), math.Ln2, ans)
	return mk(concept, "pw_limit_gap", kp, q, ans, ex, "dimensionless", map[string]string{"b": i2s(b)})
}

func genPWDb(concept string, kp int) generator.Problem {
	rnum := limit(1, 200)
	r := float64(rnum) / 2
	ebno := (math.Pow(2, r) - 1) / r
	db := 10 * math.Log10(ebno)
	ans := f3(db)
	q := fmt.Sprintf("Um sistema opera com eficiência espectral R = %d/2 bits por segundo por hertz. Calcule o Eb/N0 mínimo = (2 elevado à potência R menos 1)/R em decibéis usando 10 log10 da razão linear. Arredonde para 3 casas decimais.", rnum)
	ex := fmt.Sprintf("Em R = %.1f bits/s/Hz o mínimo linear é %.4f, que é %s dB.", r, ebno, ans)
	return mk(concept, "pw_ebno_db", kp, q, ans, ex, "dB", map[string]string{"rnum": i2s(rnum)})
}

func genPGWaterlevel(concept string, kp int) generator.Problem {
	n1 := limit(1, 50)
	n2 := limit(1, 50)
	diff := n1 - n2
	if diff < 0 {
		diff = -diff
	}
	p := diff + limit(1, 50)
	level := float64(p+n1+n2) / 2
	ans := f3(level)
	q := fmt.Sprintf("Dois canais gaussianos paralelos têm variâncias de ruído %d e %d com potência total de transmissão %d. Ambos os canais estão ativos, então o preenchimento por água dá nível (P+N1+N2)/2. Calcule o nível de água. Arredonde para 3 casas decimais.", n1, n2, p)
	ex := fmt.Sprintf("Aloque potência de modo que P1 + P2 = %d e P1 - P2 = N1 - N2; o nível de água comum é (%d + %d + %d)/2 = %s.", p, p, n1, n2, ans)
	return mk(concept, "pg_waterlevel", kp, q, ans, ex, "unidades de potência", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p)})
}

func genPGPower(concept string, kp int) generator.Problem {
	n1 := limit(1, 50)
	n2 := limit(1, 50)
	diff := n1 - n2
	if diff < 0 {
		diff = -diff
	}
	p := diff + limit(1, 50)
	p1 := float64(p+n2-n1) / 2
	ans := f3(p1)
	q := fmt.Sprintf("Dois canais gaussianos paralelos têm variâncias de ruído %d e %d com potência total %d. Calcule a potência de preenchimento por água alocada ao canal 1, P1 = (P + N2 - N1)/2, arredondada para 3 casas decimais.", n1, n2, p)
	ex := fmt.Sprintf("Igualando os níveis P1 + N1 = P2 + N2 com P1 + P2 = %d obtém-se P1 = (%d + %d - %d)/2 = %s.", p, p, n2, n1, ans)
	return mk(concept, "pg_power_channel1", kp, q, ans, ex, "unidades de potência", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p)})
}

func genPGCapacity(concept string, kp int) generator.Problem {
	n1 := limit(1, 50)
	n2 := limit(1, 50)
	diff := n1 - n2
	if diff < 0 {
		diff = -diff
	}
	p := diff + limit(1, 50)
	p1 := float64(p+n2-n1) / 2
	p2 := float64(p+n1-n2) / 2
	val := 0.5*log2(1+p1/float64(n1)) + 0.5*log2(1+p2/float64(n2))
	ans := f3(val)
	q := fmt.Sprintf("Dois canais gaussianos paralelos têm variâncias de ruído %d e %d com potência total %d. Calcule a capacidade de preenchimento por água em bits por uso. Arredonde para 3 casas decimais.", n1, n2, p)
	ex := fmt.Sprintf("As potências de preenchimento por água são %.3f e %.3f; somando 0,5 log2(1 + Pi/Ni) obtém-se %s bits por uso.", p1, p2, ans)
	return mk(concept, "pg_capacity", kp, q, ans, ex, "bits/uso", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "p": i2s(p)})
}

func genCGWaterlevel(concept string, kp int) generator.Problem {
	n1, n2, n3 := limit(1, 50), limit(1, 50), limit(1, 50)
	m := n1
	if n2 > m {
		m = n2
	}
	if n3 > m {
		m = n3
	}
	extra := limit(1, 100)
	p := 2*m - n1 - n2 + extra
	if n3 < m {
		// Recompute lower bound using the largest noise among the three.
		p = 2*m - n1 - n3 + extra
		if n2 == m {
			p = 2*m - n1 - n3 + extra
		}
	}
	// Ensure all three channels are active: level > max(ni).
	level := waterFillLevel([]int{n1, n2, n3}, p)
	for level <= float64(m) {
		p++
		level = waterFillLevel([]int{n1, n2, n3}, p)
	}
	ans := f3(level)
	q := fmt.Sprintf("Um canal de ruído gaussiano colorido é dividido em três subcanais paralelos com variâncias de ruído %d, %d e %d e potência total %d. Todos os três subcanais estão ativos. Calcule o nível de preenchimento por água. Arredonde para 3 casas decimais.", n1, n2, n3, p)
	ex := fmt.Sprintf("Com todos os três ativos, o nível é (P + N1 + N2 + N3)/3 = (%d + %d + %d + %d)/3 = %s.", p, n1, n2, n3, ans)
	return mk(concept, "cg_waterlevel_three", kp, q, ans, ex, "unidades de potência", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "n3": i2s(n3), "p": i2s(p)})
}

func genCGPowerThird(concept string, kp int) generator.Problem {
	n1, n2, n3 := limit(1, 50), limit(1, 50), limit(1, 50)
	m := n1
	if n2 > m {
		m = n2
	}
	if n3 > m {
		m = n3
	}
	extra := limit(1, 100)
	p := 2*m - n1 - n2 + extra
	level := waterFillLevel([]int{n1, n2, n3}, p)
	for level <= float64(m) {
		p++
		level = waterFillLevel([]int{n1, n2, n3}, p)
	}
	p3 := level - float64(n3)
	ans := f3(p3)
	q := fmt.Sprintf("Um canal gaussiano colorido tem três subcanais paralelos com variâncias de ruído %d, %d e %d e potência total %d. Calcule a potência de preenchimento por água alocada ao subcanal 3. Arredonde para 3 casas decimais.", n1, n2, n3, p)
	ex := fmt.Sprintf("O nível comum é %.4f, então o subcanal 3 recebe nível - N3 = %.4f - %d = %s.", level, level, n3, ans)
	return mk(concept, "cg_power_third", kp, q, ans, ex, "unidades de potência", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "n3": i2s(n3), "p": i2s(p)})
}

func genCGCapacity(concept string, kp int) generator.Problem {
	n1, n2, n3 := limit(1, 50), limit(1, 50), limit(1, 50)
	m := n1
	if n2 > m {
		m = n2
	}
	if n3 > m {
		m = n3
	}
	extra := limit(1, 100)
	p := 2*m - n1 - n2 + extra
	level := waterFillLevel([]int{n1, n2, n3}, p)
	for level <= float64(m) {
		p++
		level = waterFillLevel([]int{n1, n2, n3}, p)
	}
	val := 0.5*log2(1+(level-float64(n1))/float64(n1)) + 0.5*log2(1+(level-float64(n2))/float64(n2)) + 0.5*log2(1+(level-float64(n3))/float64(n3))
	ans := f3(val)
	q := fmt.Sprintf("Um canal gaussiano colorido tem três subcanais paralelos com variâncias de ruído %d, %d e %d e potência total %d. Calcule sua capacidade por preenchimento de água em bits por uso. Arredonde para 3 casas decimais.", n1, n2, n3, p)
	ex := fmt.Sprintf("No nível de água %.4f as potências alocadas são o nível menos cada Ni, e somando 0,5 log2(1 + Pi/Ni) obtém-se %s bits por uso.", level, ans)
	return mk(concept, "cg_capacity_three", kp, q, ans, ex, "bits/uso", map[string]string{"n1": i2s(n1), "n2": i2s(n2), "n3": i2s(n3), "p": i2s(p)})
}

func genMIMOEqualModes(concept string, kp int) generator.Problem {
	r := limit(1, 8)
	per := limit(1, 100)
	p := per * r
	n := limit(1, 100)
	val := float64(r) * 0.5 * log2(1+float64(per)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("Um canal gaussiano MIMO tem r = %d autovalores iguais, potência total de transmissão %d e variância de ruído %d por modo. Com alocação igual de potência entre os modos, calcule a capacidade em bits por uso. Arredonde para 3 casas decimais.", r, p, n)
	ex := fmt.Sprintf("Cada modo recebe %d/%d = %d unidades de potência, contribuindo com 0,5 log2(1 + %d/%d); somando %d modos obtém-se %s bits por uso.", p, r, per, per, n, r, ans)
	return mk(concept, "mimo_equal_modes", kp, q, ans, ex, "bits/uso", map[string]string{"r": i2s(r), "p": i2s(p), "n": i2s(n)})
}

func genMIMORank1(concept string, kp int) generator.Problem {
	g := limit(1, 100)
	p := limit(1, 200)
	n := limit(1, 100)
	val := 0.5 * log2(1+float64(g*p)/float64(n))
	ans := f3(val)
	q := fmt.Sprintf("Um canal gaussiano MIMO de posto um tem ganho de canal %d, potência de transmissão %d e variância de ruído %d. Calcule sua capacidade 0,5 log2(1 + gP/N) em bits por uso. Arredonde para 3 casas decimais.", g, p, n)
	ex := fmt.Sprintf("Combine o ganho e a potência: 0,5 log2(1 + %d vezes %d dividido por %d) = %s bits por uso.", g, p, n, ans)
	return mk(concept, "mimo_rank1_beamforming", kp, q, ans, ex, "bits/uso", map[string]string{"g": i2s(g), "p": i2s(p), "n": i2s(n)})
}

func genMIMORankBound(concept string, kp int) generator.Problem {
	nt := limit(1, 100)
	nr := limit(1, 100)
	rank := nt
	if nr < rank {
		rank = nr
	}
	ans := f2(float64(rank))
	q := fmt.Sprintf("Um canal MIMO tem %d antenas de transmissão e %d antenas de recepção. Calcule o número máximo de fluxos espaciais paralelos min(Nt,Nr). Arredonde para 2 casas decimais.", nt, nr)
	ex := fmt.Sprintf("O posto não pode exceder nenhuma das contagens de antenas, então min(%d,%d) = %d fluxos paralelos.", nt, nr, rank)
	return mk(concept, "mimo_rank_bound", kp, q, ans, ex, "streams", map[string]string{"nt": i2s(nt), "nr": i2s(nr)})
}

func genEPISumPower(concept string, kp int) generator.Problem {
	v1 := limit(1, 500)
	v2 := limit(1, 500)
	val := float64(v1 + v2)
	ans := f2(val)
	q := fmt.Sprintf("Duas variáveis gaussianas independentes têm variâncias %d e %d. Pela desigualdade da potência de entropia com igualdade para variáveis gaussianas, calcule a potência de entropia de sua soma. Arredonde para 2 casas decimais.", v1, v2)
	ex := fmt.Sprintf("Cada gaussiana tem potência de entropia igual à sua variância, então N(X+Y) = %d + %d = %s.", v1, v2, ans)
	return mk(concept, "epi_gaussian_sum_power", kp, q, ans, ex, "unidades de variância", map[string]string{"v1": i2s(v1), "v2": i2s(v2)})
}

func genEPISumEntropy(concept string, kp int) generator.Problem {
	v1 := limit(1, 500)
	v2 := limit(1, 500)
	val := 0.5 * log2(2*math.Pi*math.E*float64(v1+v2))
	ans := f3(val)
	q := fmt.Sprintf("Duas variáveis gaussianas independentes têm variâncias %d e %d. Calcule a entropia diferencial de sua soma em bits. Arredonde para 3 casas decimais.", v1, v2)
	ex := fmt.Sprintf("A soma é gaussiana com variância %d + %d = %d, então sua entropia diferencial é 0,5 log2(2 pi e vezes %d) = %s bits.", v1, v2, v1+v2, v1+v2, ans)
	return mk(concept, "epi_gaussian_sum_entropy", kp, q, ans, ex, "bits", map[string]string{"v1": i2s(v1), "v2": i2s(v2)})
}

func genEPIPowerFromEntropy(concept string, kp int) generator.Problem {
	hnum := limit(1, 40)
	val := math.Pow(2, float64(hnum)/2) / (2 * math.Pi * math.E)
	ans := f3(val)
	q := fmt.Sprintf("Uma variável aleatória contínua tem entropia diferencial h = %d/4 bits. Calcule sua potência de entropia N(X) = (1/(2 pi e)) vezes 2 elevado à potência 2h(X). Arredonde para 3 casas decimais.", hnum)
	ex := fmt.Sprintf("Com h = %d/4 bits, 2h = %d/2 e N(X) = 2 elevado à potência %d/2 dividido por 2 pi e = %s.", hnum, hnum, hnum, ans)
	return mk(concept, "epi_power_from_entropy", kp, q, ans, ex, "unidades de variância", map[string]string{"hnum": i2s(hnum)})
}
