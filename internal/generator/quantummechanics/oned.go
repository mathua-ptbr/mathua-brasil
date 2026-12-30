package quantummechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func oneDConcepts() []qmGen {
	return []qmGen{
		{id: "qm.oned.infinite_well", label: "Poço quadrado infinito e energias quantizadas", gen: genInfiniteWell},
		{id: "qm.oned.finite_well", label: "Poço quadrado finito e paridade de estados ligados", gen: genFiniteWell},
		{id: "qm.oned.step_potential", label: "Potenciais de degrau, reflexão e transmissão", gen: genStepPotential},
		{id: "qm.oned.tunneling", label: "Barreiras de potencial e tunelamento quântico", gen: genTunneling},
		{id: "qm.oned.delta_potential", label: "Poços e barreiras de potencial delta de Dirac", gen: genDeltaPotential},
		{id: "qm.oned.qho_analytic", label: "Autofunções analíticas do oscilador harmônico quântico", gen: genQHOAnalytic},
		{id: "qm.oned.qho_ladder", label: "Operadores escada de criação e aniquilação", gen: genQHOLadder},
		{id: "qm.oned.coherent_states", label: "Estados coerentes do oscilador harmônico", gen: genCoherentStates},
		{id: "qm.oned.scattering_matrix", label: "Espalhamento unidimensional e matrizes de transferência", gen: genScatteringMatrix},
		{id: "qm.oned.double_well", label: "Tunelamento em poço duplo e desdobramento de níveis", gen: genDoubleWell},
	}
}

func wellEnergyEV(n float64, mRatio float64, lengthM float64) float64 {
	return math.Pow(math.Pi*constHBAR*n, 2) / (2.0 * mRatio * constMe * lengthM * lengthM) / constEV
}

func genInfiniteWell(kp int) generator.Problem {
	switch kp {
	case 1:
		n := randRange(1, 8)
		mRatio := randRange(1, 4)
		lPm := randRange(100, 800)
		energy := wellEnergyEV(float64(n), float64(mRatio), float64(lPm)*1e-12)
		ans := fmt2(energy)
		return makeProblem("iw_energy", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ está confinada em um poço quadrado infinito de largura $L = %d\,\text{pm}$. Calcule o autovalor de energia $E_n = n^2\pi^2\hbar^2/(2mL^2)$ para $n = %d$ em eV. Arredonde para 2 casas decimais.`, mRatio, lPm, n),
			ans,
			fmt.Sprintf(`A fórmula da energia do poço infinito dá $E_%d = %d^2\pi^2\hbar^2/[2(%d \times %s)(%s)^2]$. Convertendo de joules para elétrons-volt, obtém-se $%s$ eV.`, n, n, mRatio, fmt2(constMe), fmt2(float64(lPm)*1e-12), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "energia de estado ligado positiva medida a partir do fundo do poço",
				coordinates:    "poço 1D de largura L com paredes rígidas em x = 0 e x = L",
				modelValidity:  "poço quadrado de profundidade infinita com partícula não relativística",
				limitingCase:   "E_n escala como n^2 e como 1/(mL^2); o estado fundamental não tem nó",
			},
			map[string]string{"n": strconv.Itoa(n), "m_ratio": strconv.Itoa(mRatio), "L_pm": strconv.Itoa(lPm)},
		)
	case 2:
		lNm := randRange(1, 10)
		n := randRange(2, 8)
		x := float64(lNm) / float64(n)
		ans := fmt2(x)
		return makeProblem("iw_first_node", kp,
			fmt.Sprintf(`Uma partícula ocupa o autoestado $n = %d$ de um poço quadrado infinito de largura $L = %d\,\text{nm}$. Calcule a posição do primeiro nó interior a partir da parede esquerda em nm. Arredonde para 2 casas decimais.`, n, lNm),
			ans,
			fmt.Sprintf(`A autofunção é proporcional a $\sin(n\pi x/L)$, cujos zeros interiores ocorrem em $x_j = jL/n$ para $j = 1, \ldots, n-1$. O primeiro é $x_1 = L/n = %d/%d = %s$ nm.`, lNm, n, ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "posição medida a partir da parede esquerda em x = 0",
				coordinates:    "intervalo do poço 1D 0 <= x <= L",
				modelValidity:  "autofunção estacionária do poço quadrado infinito 1D",
				limitingCase:   "o primeiro nó se aproxima da parede conforme n cresce e se aproxima de L/2 para n = 2",
			},
			map[string]string{"L_nm": strconv.Itoa(lNm), "n": strconv.Itoa(n)},
		)
	default:
		n := randRange(1, 8)
		k := randRange(3, 10)
		prob := 1.0/float64(k) - math.Sin(2.0*math.Pi*float64(n)/float64(k))/(2.0*math.Pi*float64(n))
		ans := fmt2(prob)
		return makeProblem("iw_interval_prob", kp,
			fmt.Sprintf(`Uma partícula está no autoestado $n = %d$ de um poço quadrado infinito de largura $L$. Calcule a probabilidade de encontrá-la no intervalo esquerdo $0 \le x \le L/%d$. Arredonde para 2 casas decimais.`, n, k),
			ans,
			fmt.Sprintf(`Integre $(2/L)\sin^2(n\pi x/L)$ de $0$ a $L/%d$: $P = 1/%d - \sin(2\pi n/%d)/(2\pi n)$. Substituindo $n = %d$, obtém-se $%s$.`, k, k, k, n, ans),
			physicsMeta{
				unit: "1 (probabilidade)", dimension: "1",
				signConvention: "probabilidade não negativa para o intervalo a partir da parede esquerda",
				coordinates:    "coordenada x do poço 1D em [0, L]",
				modelValidity:  "autoestado normalizado do poço infinito com normalização uniforme 2/L",
				limitingCase:   "a probabilidade tende a 1/k para n alto à medida que a densidade se torna clássica",
			},
			map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)},
		)
	}
}

func genFiniteWell(kp int) generator.Problem {
	switch kp {
	case 1:
		v0 := randRange(2, 20)
		e := randRange(1, v0-1)
		mRatio := randRange(1, 4)
		kappa := math.Sqrt(2.0*float64(mRatio)*constMe*float64(v0-e)*constEV) / constHBAR
		depthPm := 1.0 / kappa * 1e12
		ans := fmt2(depthPm)
		return makeProblem("fw_penetration", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ tem energia de ligação $E = %d\,\text{eV}$ em um poço quadrado finito de profundidade $V_0 = %d\,\text{eV}$. Calcule a profundidade de penetração evanescente $1/\kappa$ fora do poço em pm, onde $\kappa = \sqrt{2m(V_0-E)}/\hbar$. Arredonde para 2 casas decimais.`, mRatio, e, v0),
			ans,
			fmt.Sprintf(`A constante de decaimento é $\kappa = \sqrt{2(%d \times %s)(%d - %d)\,\text{eV}}/\hbar$. Seu recíproco é $1/\kappa = %s$ pm.`, mRatio, fmt2(constMe), v0, e, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "comprimento de decaimento evanescente positivo em uma região classicamente proibida",
				coordinates:    "coordenada da barreira 1D medida para fora a partir da borda do poço",
				modelValidity:  "poço quadrado finito não relativístico com E abaixo da altura da barreira",
				limitingCase:   "profundidade de penetração -> infinito quando E se aproxima de V0; diminui quando a massa ou a altura da barreira cresce",
			},
			map[string]string{"V0_eV": strconv.Itoa(v0), "E_eV": strconv.Itoa(e), "m_ratio": strconv.Itoa(mRatio)},
		)
	case 2:
		aPm := randRange(50, 500)
		mRatio := randRange(1, 4)
		v0 := randRange(1, 20)
		z0 := float64(aPm) * 1e-12 * math.Sqrt(2.0*float64(mRatio)*constMe*float64(v0)*constEV) / constHBAR
		ans := fmt2(z0)
		return makeProblem("fw_z0", kp,
			fmt.Sprintf(`Um poço quadrado finito de meia-largura $a = %d\,\text{pm}$ e profundidade $V_0 = %d\,\text{eV}$ contém uma partícula de massa $m = %d\,m_e$. Calcule a intensidade adimensional do poço $z_0 = a\sqrt{2mV_0}/\hbar$. Arredonde para 2 casas decimais.`, aPm, v0, mRatio),
			ans,
			fmt.Sprintf(`Substitua $a = %s$ m e $V_0 = %s$ J em $z_0 = a\sqrt{2mV_0}/\hbar$. Com $m = %d \times %s$ kg, isso dá $z_0 = %s$.`, fmt2(float64(aPm)*1e-12), fmt2(float64(v0)*constEV), mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "1 (adimensional)", dimension: "1",
				signConvention: "intensidade positiva do poço para profundidade atrativa de poço quadrado finito V0 > 0",
				coordinates:    "poço simétrico 1D com meia-largura a e suporte compacto [-a, a]",
				modelValidity:  "poço quadrado finito simétrico não relativístico com profundidade constante",
				limitingCase:   "z0 -> 0 quando o poço encolhe ou se aprofunda até zero; z0 grande se aproxima do poço infinito",
			},
			map[string]string{"a_pm": strconv.Itoa(aPm), "m_ratio": strconv.Itoa(mRatio), "V0_eV": strconv.Itoa(v0)},
		)
	default:
		aPm := randRange(50, 500)
		mRatio := randRange(1, 4)
		v0 := randRange(1, 20)
		var z0 float64
		var ratio float64
		for {
			z0 = float64(aPm) * 1e-12 * math.Sqrt(2.0*float64(mRatio)*constMe*float64(v0)*constEV) / constHBAR
			ratio = 2.0 * z0 / math.Pi
			if math.Abs(ratio-math.Round(ratio)) > 1e-4 {
				break
			}
			aPm = randRange(50, 500)
			v0 = randRange(1, 20)
		}
		count := int(math.Ceil(ratio))
		ans := strconv.Itoa(count)
		return makeProblem("fw_count", kp,
			fmt.Sprintf(`Um poço quadrado finito de meia-largura $a = %d\,\text{pm}$ e profundidade $V_0 = %d\,\text{eV}$ contém uma partícula de massa $m = %d\,m_e$. Com $z_0 = a\sqrt{2mV_0}/\hbar$, calcule o número total de estados ligados $N = \lceil 2z_0/\pi \rceil$. Insira um número inteiro.`, aPm, v0, mRatio),
			ans,
			fmt.Sprintf(`Calcule $z_0 = %s$ a partir da meia-largura, profundidade e massa dadas. Então $2z_0/\pi = %s$, cujo teto é $%s$ estados ligados.`, fmt2(z0), fmt2(ratio), ans),
			physicsMeta{
				unit: "1 (contagem)", dimension: "1",
				signConvention: "contagem inteira de estados ligados abaixo de V0 incluindo ambas as paridades",
				coordinates:    "poço quadrado finito simétrico 1D [-a, a]",
				modelValidity:  "poço quadrado finito 1D não relativístico com profundidade V0 > 0",
				limitingCase:   "N = 1 para poços fracos com z0 < pi/2; N cresce linearmente com sqrt(m V0) a",
			},
			map[string]string{"a_pm": strconv.Itoa(aPm), "m_ratio": strconv.Itoa(mRatio), "V0_eV": strconv.Itoa(v0)},
		)
	}
}

func genStepPotential(kp int) generator.Problem {
	switch kp {
	case 1:
		e := randRange(2, 80)
		v0 := randRange(1, e-1)
		ratio := math.Sqrt(float64(e-v0) / float64(e))
		r := math.Pow((1.0-ratio)/(1.0+ratio), 2)
		ans := fmt2(r * 100.0)
		return makeProblem("degrau_R", kp,
			fmt.Sprintf(`Uma partícula de energia $E = %d\,\text{eV}$ encontra um degrau de potencial ascendente de altura $V_0 = %d\,\text{eV}$ com $E > V_0$. Calcule a probabilidade de reflexão $R = [(k_1-k_2)/(k_1+k_2)]^2$ como porcentagem. Arredonde para 2 casas decimais.`, e, v0),
			ans,
			fmt.Sprintf(`Para $E > V_0$, $k_2/k_1 = \sqrt{(E-V_0)/E} = %s$. Substituindo em $R = ((1-k_2/k_1)/(1+k_2/k_1))^2$ obtém-se $R = %s$, que é %s por cento.`, fmt2(ratio), fmt2(r), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "probabilidade de reflexão não negativa para incidência pela esquerda",
				coordinates:    "degrau de potencial 1D em x = 0 com onda incidente vinda de x < 0",
				modelValidity:  "espalhamento estacionário por um degrau de potencial 1D abrupto com E > V0",
				limitingCase:   "R -> 0 quando E >> V0 ou V0 -> 0; R -> 1 quando E se aproxima de V0 por cima",
			},
			map[string]string{"E_eV": strconv.Itoa(e), "V0_eV": strconv.Itoa(v0)},
		)
	case 2:
		e := randRange(2, 80)
		v0 := randRange(1, e-1)
		ratio := math.Sqrt(float64(e-v0) / float64(e))
		tAmp := 2.0 / (1.0 + ratio)
		ans := fmt2(tAmp)
		return makeProblem("step_t_amp", kp,
			fmt.Sprintf(`Uma partícula de energia $E = %d\,\text{eV}$ atravessa um degrau de potencial ascendente de altura $V_0 = %d\,\text{eV}$. Calcule a razão de amplitude da onda transmitida $t = 2k_1/(k_1+k_2)$ no degrau. Arredonde para 2 casas decimais.`, e, v0),
			ans,
			fmt.Sprintf(`Divida numerador e denominador por $k_1$ para obter $t = 2/(1 + k_2/k_1)$, com $k_2/k_1 = \sqrt{(E-V_0)/E} = %s$. Portanto $t = %s$.`, fmt2(ratio), ans),
			physicsMeta{
				unit: "1 (razão de amplitudes)", dimension: "1",
				signConvention: "coeficiente de amplitude transmitida positivo em relação à amplitude incidente",
				coordinates:    "degrau de potencial 1D em x = 0 com onda transmitida para x > 0",
				modelValidity:  "casamento estacionário de psi e psi-linha através de um degrau de potencial com E > V0",
				limitingCase:   "t -> 2 em um degrau descendente com k2 >> k1; t -> 1 quando V0 -> 0",
			},
			map[string]string{"E_eV": strconv.Itoa(e), "V0_eV": strconv.Itoa(v0)},
		)
	default:
		v0 := randRange(2, 80)
		e := randRange(1, v0-1)
		delta := -2.0 * math.Atan(math.Sqrt(float64(v0-e)/float64(e))) * 180.0 / math.Pi
		ans := fmt2(delta)
		return makeProblem("step_phase", kp,
			fmt.Sprintf(`Uma partícula de energia $E = %d\,\text{eV}$ encontra um degrau de potencial de altura $V_0 = %d\,\text{eV}$ com $E < V_0$. Calcule a defasagem da onda refletida $\delta = -2\arctan(\kappa/k_1)$ em graus, onde $\kappa/k_1 = \sqrt{(V_0-E)/E}$. Arredonde para 2 casas decimais.`, e, v0),
			ans,
			fmt.Sprintf(`A razão é $\kappa/k_1 = \sqrt{(%d-%d)/%d} = %s$. Assim, $\delta = -2\arctan(%s) = %s^\circ$.`, v0, e, e, fmt2(math.Sqrt(float64(v0-e)/float64(e))), fmt2(math.Sqrt(float64(v0-e)/float64(e))), ans),
			physicsMeta{
				unit: "deg", dimension: "1 (ângulo)",
				signConvention: "defasagem negativa para reflexão total abaixo de um degrau ascendente",
				coordinates:    "degrau 1D em x = 0 com reflexão total no lado incidente",
				modelValidity:  "espalhamento estacionário abaixo do degrau com cauda evanescente e refletância unitária",
				limitingCase:   "delta -> 0 quando E se aproxima de V0; delta se aproxima de -180 graus quando E -> 0",
			},
			map[string]string{"E_eV": strconv.Itoa(e), "V0_eV": strconv.Itoa(v0)},
		)
	}
}

func genTunneling(kp int) generator.Problem {
	switch kp {
	case 1:
		mRatio := randRange(1, 3)
		e := randRange(2, 12)
		v0 := e + randRange(1, 5)
		aPm := randRange(10, 120)
		kappa := math.Sqrt(2.0*float64(mRatio)*constMe*float64(v0-e)*constEV) / constHBAR
		sh := math.Sinh(kappa * float64(aPm) * 1e-12)
		trans := 1.0 / (1.0 + float64(v0*v0)/(4.0*float64(e*(v0-e)))*sh*sh)
		ans := fmt2(trans * 100.0)
		return makeProblem("tun_exact_T", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ com energia $E = %d\,\text{eV}$ tunela através de uma barreira retangular de altura $V_0 = %d\,\text{eV}$ e largura $a = %d\,\text{pm}$. Calcule a probabilidade exata de transmissão como porcentagem usando $T = [1 + V_0^2\sinh^2(\kappa a)/(4E(V_0-E))]^{-1}$. Arredonde para 2 casas decimais.`, mRatio, e, v0, aPm),
			ans,
			fmt.Sprintf(`A constante de decaimento é $\kappa = \sqrt{2m(V_0-E)}/\hbar = %s\,\text{m}^{-1}$, então $\kappa a = %s$. Substituindo na fórmula exata da barreira retangular obtém-se $T = %s$, que é %s por cento.`, fmt2(kappa), fmt2(kappa*float64(aPm)*1e-12), fmt2(trans), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "probabilidade de transmissão não negativa para incidência na barreira pela esquerda",
				coordinates:    "barreira retangular 1D de largura a centrada em um platô de potencial",
				modelValidity:  "espalhamento estacionário exato por uma barreira retangular com E < V0",
				limitingCase:   "T -> 0 quando a largura ou a altura da barreira cresce; T se aproxima da fórmula de limiar quando E -> V0",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "E_eV": strconv.Itoa(e), "V0_eV": strconv.Itoa(v0), "a_pm": strconv.Itoa(aPm)},
		)
	case 2:
		mRatio := randRange(1, 3)
		e := randRange(1, 10)
		v0 := e + randRange(1, 4)
		aPm := randRange(10, 80)
		kappa := math.Sqrt(2.0*float64(mRatio)*constMe*float64(v0-e)*constEV) / constHBAR
		ratio := math.Exp(-2.0 * kappa * float64(aPm) * 1e-12)
		ans := fmt2(ratio)
		return makeProblem("tun_thick_ratio", kp,
			fmt.Sprintf(`No limite de barreira espessa $T \propto e^{-2\kappa a}$, uma barreira de largura $a = %d\,\text{pm}$ tem altura $V_0 = %d\,\text{eV}$ e uma partícula de energia $E = %d\,\text{eV}$ e massa $m = %d\,m_e$ tunela através dela. Calcule a razão $T(2a)/T(a)$ das transmissões quando a largura é dobrada. Arredonde para 2 casas decimais.`, aPm, v0, e, mRatio),
			ans,
			fmt.Sprintf(`Na aproximação exponencial o prefator é inalterado quando apenas a largura dobra, então $T(2a)/T(a) = e^{-2\kappa a}$. Com $\kappa = \sqrt{2m(V_0-E)}/\hbar = %s\,\text{m}^{-1}$ essa razão é $%s$.`, fmt2(kappa), ans),
			physicsMeta{
				unit: "1 (razão de transmissão)", dimension: "1",
				signConvention: "razão positiva menor que um para largura de barreira dobrada",
				coordinates:    "barreira retangular 1D com larguras a e 2a",
				modelValidity:  "aproximação exponencial WKB de barreira espessa com kappa*a >> 1",
				limitingCase:   "razão -> 1 quando kappa*a -> 0; razão -> 0 exponencialmente à medida que a barreira se alarga",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "E_eV": strconv.Itoa(e), "V0_eV": strconv.Itoa(v0), "a_pm": strconv.Itoa(aPm)},
		)
	default:
		v0 := randRange(1, 20)
		n := randRange(1, 5)
		mRatio := randRange(1, 4)
		aPm := randRange(100, 800)
		kin := wellEnergyEV(float64(n), float64(mRatio), float64(aPm)*1e-12)
		resonance := float64(v0) + kin
		ans := fmt2(resonance)
		return makeProblem("tun_resonant", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ se move acima de uma barreira retangular de altura $V_0 = %d\,\text{eV}$ e largura $a = %d\,\text{pm}$. Calcule a energia de ressonância de transmissão acima da barreira $E_n = V_0 + n^2\pi^2\hbar^2/(2ma^2)$ para $n = %d$ em eV. Arredonde para 2 casas decimais.`, mRatio, v0, aPm, n),
			ans,
			fmt.Sprintf(`A transmissão atinge a unidade quando a onda acima da barreira acumula um número inteiro de meios comprimentos de onda. Assim, $E_n = %d + %s = %s$ eV.`, v0, fmt2(kin), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "energia de ressonância positiva acima do platô da barreira V0",
				coordinates:    "barreira retangular 1D de largura a com onda acima da barreira k2",
				modelValidity:  "espalhamento acima da barreira com E > V0 e ressonâncias de transmissão",
				limitingCase:   "ressonâncias se aproximam de V0 para barreiras largas; o espaçamento cresce como 1/(m a^2)",
			},
			map[string]string{"V0_eV": strconv.Itoa(v0), "n": strconv.Itoa(n), "m_ratio": strconv.Itoa(mRatio), "a_pm": strconv.Itoa(aPm)},
		)
	}
}

func genDeltaPotential(kp int) generator.Problem {
	switch kp {
	case 1:
		alpha := randRange(1, 10)
		mRatio := randRange(1, 4)
		coeff := 2.0 * (float64(mRatio) * constMe) * (float64(alpha) * constEV * 1e-9) / (constHBAR * constHBAR) * 1e-10
		ans := fmt2(coeff)
		return makeProblem("delta_jump", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ encontra um potencial delta atrativo de intensidade $\alpha = %d\,\text{eV}\cdot\text{nm}$. Calcule o coeficiente de salto da derivada $(2m\alpha/\hbar^2)$ em unidades de $10^{10}\,\text{m}^{-1}$ a partir de $\psi'(0^+)-\psi'(0^-) = (2m\alpha/\hbar^2)\psi(0)$. Arredonde para 2 casas decimais.`, mRatio, alpha),
			ans,
			fmt.Sprintf(`Converta $\alpha = %d\,\text{eV}\cdot\text{nm}$ para %s J$\cdot$m. Então $2m\alpha/\hbar^2$ com $m = %d \times %s$ kg é igual a $%s \times 10^{10}\,\text{m}^{-1}$.`, alpha, fmt2(float64(alpha)*constEV*1e-9), mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^10 m^-1", dimension: "L^-1",
				signConvention: "coeficiente de salto positivo para poço delta atrativo com alpha > 0",
				coordinates:    "coordenada 1D x com potencial singular em x = 0",
				modelValidity:  "potencial delta de alcance zero com psi contínua e salto finito da derivada",
				limitingCase:   "coeficiente se anula quando alpha -> 0; cresce linearmente com alpha e a massa",
			},
			map[string]string{"alpha_eVnm": strconv.Itoa(alpha), "m_ratio": strconv.Itoa(mRatio)},
		)
	case 2:
		alphaMeVnm := randRange(10, 100)
		mRatio := randRange(1, 4)
		alphaEVnm := float64(alphaMeVnm) * 1e-3
		alphaJm := alphaEVnm * constEV * 1e-9
		ebMeV := (float64(mRatio) * constMe) * alphaJm * alphaJm / (2.0 * constHBAR * constHBAR) / constEV * 1000.0
		ans := fmt2(ebMeV)
		return makeProblem("delta_binding", kp,
			fmt.Sprintf(`Um poço delta atrativo tem intensidade $\alpha = %d\,\text{meV}\cdot\text{nm}$ para uma partícula de massa $m = %d\,m_e$. Calcule o módulo da energia de ligação do estado ligado $E_b = m\alpha^2/(2\hbar^2)$ em meV. Arredonde para 2 casas decimais.`, alphaMeVnm, mRatio),
			ans,
			fmt.Sprintf(`Converta $\alpha = %d \times 10^{-3}\,\text{eV}\cdot\text{nm}$ para unidades do SI e use $E_b = m\alpha^2/(2\hbar^2)$ com $m = %d \times %s$ kg. Convertendo o resultado para meV, obtém-se $%s$ meV.`, alphaMeVnm, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "meV", dimension: "M L^2 T^-2",
				signConvention: "magnitude positiva da energia de ligação com energia ligada E = -E_b abaixo de zero",
				coordinates:    "poço delta simétrico unidimensional centrado em x = 0",
				modelValidity:  "estado ligado único de um potencial delta atrativo unidimensional",
				limitingCase:   "E_b escala como alpha^2 e como a massa; não existe estado ligado para alpha repulsivo",
			},
			map[string]string{"alpha_meVnm": strconv.Itoa(alphaMeVnm), "m_ratio": strconv.Itoa(mRatio)},
		)
	default:
		alphaMeVnm := randRange(10, 80)
		eMeV := randRange(1, 200)
		mRatio := randRange(1, 4)
		alphaJm := float64(alphaMeVnm) * 1e-3 * constEV * 1e-9
		ebMeV := (float64(mRatio) * constMe) * alphaJm * alphaJm / (2.0 * constHBAR * constHBAR) / constEV * 1000.0
		trans := float64(eMeV) / (float64(eMeV) + ebMeV)
		ans := fmt2(trans)
		return makeProblem("delta_T", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ espalha-se acima de um potencial delta de magnitude de intensidade $|\alpha| = %d\,\text{meV}\cdot\text{nm}$ com energia $E = %d\,\text{meV}$. Com $|E_b| = m\alpha^2/(2\hbar^2)$, calcule a probabilidade de transmissão $T = E/(E + |E_b|)$. Arredonde para 2 casas decimais.`, mRatio, alphaMeVnm, eMeV),
			ans,
			fmt.Sprintf(`A escala da energia de ligação é $|E_b| = %s$ meV. Portanto, $T = %d/(%d + %s) = %s$. Potenciais delta atrativos e repulsivos de mesma magnitude fornecem a mesma transmissão.`, fmt2(ebMeV), eMeV, eMeV, fmt2(ebMeV), ans),
			physicsMeta{
				unit: "1 (probabilidade)", dimension: "1",
				signConvention: "probabilidade de transmissão não negativa idêntica para os sinais atrativo e repulsivo",
				coordinates:    "espalhador delta unidimensional em x = 0 com onda incidente vinda da esquerda",
				modelValidity:  "espalhamento estacionário por um potencial delta de alcance zero",
				limitingCase:   "T -> 1 quando E >> |E_b|; T -> 0 quando E -> 0",
			},
			map[string]string{"alpha_meVnm": strconv.Itoa(alphaMeVnm), "E_meV": strconv.Itoa(eMeV), "m_ratio": strconv.Itoa(mRatio)},
		)
	}
}

func qhoLengthPm(mRatio int, omega1e14 int) float64 {
	return math.Sqrt(constHBAR/(float64(mRatio)*constMe*float64(omega1e14)*1e14)) * 1e12
}

func genQHOAnalytic(kp int) generator.Problem {
	switch kp {
	case 1:
		mRatio := randRange(1, 4)
		omega := randRange(1, 10)
		x0 := qhoLengthPm(mRatio, omega)
		ans := fmt2(x0)
		return makeProblem("qho_x0", kp,
			fmt.Sprintf(`Um oscilador harmônico de massa $m = %d\,m_e$ tem frequência angular $\omega = %d \times 10^{14}\,\text{rad/s}$. Calcule seu comprimento característico $x_0 = \sqrt{\hbar/(m\omega)}$ em pm. Arredonde para 2 casas decimais.`, mRatio, omega),
			ans,
			fmt.Sprintf(`Substitua $m = %d \times %s$ kg e $\omega = %d \times 10^{14}\,\text{rad/s}$ em $x_0 = \sqrt{\hbar/(m\omega)}$. Isso fornece $x_0 = %s$ pm.`, mRatio, fmt2(constMe), omega, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "escala de comprimento positiva do oscilador a partir do estado fundamental gaussiano",
				coordinates:    "coordenada harmônica unidimensional x centrada no mínimo do potencial",
				modelValidity:  "oscilador harmônico quântico não relativístico com potencial quadrático",
				limitingCase:   "x0 diminui à medida que a massa ou a frequência aumentam",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "omega_1e14": strconv.Itoa(omega)},
		)
	case 2:
		mRatio := randRange(1, 4)
		omega := randRange(1, 10)
		xNode := qhoLengthPm(mRatio, omega) * math.Sqrt(1.5)
		ans := fmt2(xNode)
		return makeProblem("qho_H3_node", kp,
			fmt.Sprintf(`Um oscilador harmônico de massa $m = %d\,m_e$ tem frequência angular $\omega = %d \times 10^{14}\,\text{rad/s}$. Calcule o maior zero positivo do polinômio de Hermite $n = 3$ em pm, usando $H_3(\xi) = 8\xi^3 - 12\xi$ e $x = x_0\xi$. Arredonde para 2 casas decimais.`, mRatio, omega),
			ans,
			fmt.Sprintf(`A raiz positiva de $8\xi^3 - 12\xi = 0$ é $\xi = \sqrt{3/2} = %s$. Com $x_0 = %s$ pm, o nó fica em $x = %s$ pm.`, fmt2(math.Sqrt(1.5)), fmt2(qhoLengthPm(mRatio, omega)), ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "posição positiva do nó externo em relação ao centro do poço",
				coordinates:    "coordenada harmônica unidimensional x com xi adimensional = x/x0",
				modelValidity:  "autofunção analítica do oscilador harmônico quântico na forma de Hermite-Gauss",
				limitingCase:   "as posições dos nós escalam com x0 e desaparecem quando x0 -> 0",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "omega_1e14": strconv.Itoa(omega)},
		)
	default:
		n := randRange(0, 8)
		mRatio := randRange(1, 4)
		omega := randRange(1, 10)
		xTp := qhoLengthPm(mRatio, omega) * math.Sqrt(float64(2*n+1))
		ans := fmt2(xTp)
		return makeProblem("qho_turning", kp,
			fmt.Sprintf(`Um oscilador harmônico de massa $m = %d\,m_e$ e frequência angular $\omega = %d \times 10^{14}\,\text{rad/s}$ está no autoestado $n = %d$. Calcule seu ponto de retorno clássico $x_{\text{tp}} = x_0\sqrt{2n+1}$ em pm. Arredonde para 2 casas decimais.`, mRatio, omega, n),
			ans,
			fmt.Sprintf(`Com $x_0 = \sqrt{\hbar/(m\omega)} = %s$ pm e $n = %d$, o ponto de retorno é $x_{\text{tp}} = x_0\sqrt{%d} = %s$ pm.`, fmt2(qhoLengthPm(mRatio, omega)), n, 2*n+1, ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "distância positiva do ponto de retorno clássico ao centro do oscilador",
				coordinates:    "coordenada harmônica unidimensional x com pontos de retorno simétricos +/- x_tp",
				modelValidity:  "autoestado do oscilador harmônico quântico associado à energia clássica E_n",
				limitingCase:   "o ponto de retorno do estado fundamental é igual a x0; cresce como sqrt(2n+1)",
			},
			map[string]string{"n": strconv.Itoa(n), "m_ratio": strconv.Itoa(mRatio), "omega_1e14": strconv.Itoa(omega)},
		)
	}
}

func genQHOLadder(kp int) generator.Problem {
	switch kp {
	case 1:
		n := randRange(1, 20)
		c1 := randRange(1, 5)
		c2 := randRange(1, 5)
		normSq := c1*c1*n + c2*c2*(n+1)
		ans := strconv.Itoa(normSq)
		return makeProblem("qho_norm_ladder", kp,
			fmt.Sprintf(`Para um estado de Fock do oscilador harmônico $|n\rangle$ com $n = %d$, considere o estado $(%d\,a + %d\,a^\dagger)|n\rangle$. Calcule sua norma ao quadrado usando $a|n\rangle = \sqrt{n}|n-1\rangle$ e $a^\dagger|n\rangle = \sqrt{n+1}|n+1\rangle$. Insira um número inteiro.`, n, c1, c2),
			ans,
			fmt.Sprintf(`Os dois kets resultantes $|n-1\rangle$ e $|n+1\rangle$ são ortogonais, então a norma ao quadrado é $%d^2 n + %d^2(n+1) = %d \times %d + %d \times %d = %s$.`, c1, c2, c1*c1, n, c2*c2, n+1, ans),
			physicsMeta{
				unit: "1 (norma ao quadrado)", dimension: "1",
				signConvention: "norma ao quadrado positiva a partir de resultados ortogonais dos operadores escada",
				coordinates:    "base de Fock discreta com operador número N = a^dagger a",
				modelValidity:  "álgebra bosônica de escada [a, a^dagger] = 1 sobre estados de número",
				limitingCase:   "o termo puro de aniquilação contribui com n enquanto o de criação contribui com n+1",
			},
			map[string]string{"n": strconv.Itoa(n), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)},
		)
	case 2:
		k := randRange(1, 3)
		n := randRange(k, 20)
		normSq := fallingInt(n, k)
		ans := strconv.Itoa(normSq)
		return makeProblem("qho_apply_ak", kp,
			fmt.Sprintf(`Um oscilador harmônico está no estado de Fock $|n\rangle$ com $n = %d$. Aplique o operador de aniquilação $k = %d$ vezes para formar $a^{%d}|n\rangle$. Calcule sua norma ao quadrado $\langle n|(a^\dagger)^{%d}a^{%d}|n\rangle$. Insira um número inteiro.`, n, k, k, k, k),
			ans,
			fmt.Sprintf(`Cada aplicação diminui o número quântico e multiplica pela sua raiz quadrada: $a^%d|%d\rangle = \sqrt{%d!/(%d-%d)!}|%d-%d\rangle$. Elevar o coeficiente ao quadrado dá $%s$.`, k, n, n, n, k, n, k, ans),
			physicsMeta{
				unit: "1 (norma ao quadrado)", dimension: "1",
				signConvention: "norma ao quadrado positiva do estado de número rebaixado",
				coordinates:    "escada de Fock discreta com operador de rebaixamento a",
				modelValidity:  "operador de aniquilação bosônico agindo sobre um autoestado de número de ocupação",
				limitingCase:   "a norma ao quadrado se anula se k > n; é igual a n para uma única aplicação",
			},
			map[string]string{"n": strconv.Itoa(n), "k": strconv.Itoa(k)},
		)
	default:
		n := randRange(0, 30)
		ratio := 0.75 * float64(2*n*n+2*n+1)
		ans := fmt2(ratio)
		return makeProblem("qho_x4_expect", kp,
			fmt.Sprintf(`Para um estado de Fock de oscilador harmônico $|n\rangle$ com $n = %d$, calcule a razão adimensional $\langle x^4\rangle/x_0^4$, onde $x_0 = \sqrt{\hbar/(m\omega)}$. Arredonde para 2 casas decimais.`, n),
			ans,
			fmt.Sprintf(`A ordenação normal dá $\langle n|(a+a^\dagger)^4|n\rangle = 6n^2+6n+3$ e $x = (x_0/\sqrt{2})(a+a^\dagger)$. Logo $\langle x^4\rangle/x_0^4 = (3/4)(2n^2+2n+1) = %s$ para $n = %d$.`, ans, n),
			physicsMeta{
				unit: "1 (adimensional)", dimension: "1",
				signConvention: "quarto momento positivo do operador posição",
				coordinates:    "coordenada x do oscilador harmônico 1D escalonada por x0",
				modelValidity:  "avaliação de escada com ordenação normal em um autoestado de número",
				limitingCase:   "o estado fundamental dá 3/4; cresce quadraticamente com n no limite clássico",
			},
			map[string]string{"n": strconv.Itoa(n)},
		)
	}
}

func genCoherentStates(kp int) generator.Problem {
	switch kp {
	case 1:
		aRe := randRange(1, 15)
		aIm := randRange(1, 15)
		mean := aRe*aRe + aIm*aIm
		ans := strconv.Itoa(mean)
		return makeProblem("coh_mean_n", kp,
			fmt.Sprintf(`Um estado coerente de oscilador harmônico tem amplitude complexa $\alpha = %d + %di$. Calcule o número médio de excitação $\bar{n} = |\alpha|^2$. Insira um número inteiro.`, aRe, aIm),
			ans,
			fmt.Sprintf(`Para um estado coerente, o número de fótons segue uma distribuição de Poisson com média $\bar{n} = |\alpha|^2 = a^2 + b^2 = %d^2 + %d^2 = %s$.`, aRe, aIm, ans),
			physicsMeta{
				unit: "1 (número médio de excitação)", dimension: "1",
				signConvention: "número médio de ocupação não negativo a partir da amplitude coerente ao quadrado",
				coordinates:    "plano alfa complexo das amplitudes de estados coerentes",
				modelValidity:  "estado coerente de oscilador harmônico com estatística de Fock poissoniana",
				limitingCase:   "o limite de vácuo alpha = 0 dá excitação média nula; a energia cresce com alpha ao quadrado",
			},
			map[string]string{"alpha_re": strconv.Itoa(aRe), "alpha_im": strconv.Itoa(aIm)},
		)
	case 2:
		aRe := randRange(1, 8)
		aIm := randRange(1, 8)
		theta := randRange(15, 345)
		ratio := math.Sqrt2 * (float64(aRe)*math.Cos(deg2rad(float64(theta))) + float64(aIm)*math.Sin(deg2rad(float64(theta))))
		ans := fmt2(ratio)
		return makeProblem("coh_x_ratio", kp,
			fmt.Sprintf(`Um estado coerente tem $\alpha = %d + %di$ e evolui como $\alpha(t) = \alpha e^{-i\omega t}$. Na fase $\omega t = %d^\circ$, calcule $\langle x(t)\rangle/x_0 = \sqrt{2}\,\mathrm{Re}[\alpha e^{-i\omega t}]$. Arredonde para 2 casas decimais.`, aRe, aIm, theta),
			ans,
			fmt.Sprintf(`A parte real de $\alpha e^{-i\omega t}$ é $a\cos\theta + b\sin\theta$ com $a = %d$, $b = %d$ e $\theta = %d^\circ$. Multiplicar por $\sqrt{2}$ dá $%s$.`, aRe, aIm, theta, ans),
			physicsMeta{
				unit: "1 (razão em relação a x0)", dimension: "1",
				signConvention: "deslocamento positivo em direção a +x; oscila senoidalmente com a fase omega t",
				coordinates:    "coordenada harmônica 1D x escalonada pelo comprimento do oscilador x0",
				modelValidity:  "estado coerente com incerteza mínima em todo instante t",
				limitingCase:   "a amplitude cresce com |alpha|; a trajetória é a órbita harmônica clássica",
			},
			map[string]string{"alpha_re": strconv.Itoa(aRe), "alpha_im": strconv.Itoa(aIm), "theta_deg": strconv.Itoa(theta)},
		)
	default:
		dRe := randRange(1, 15)
		dIm := randRange(0, 15)
		prob := math.Exp(-(float64(dRe*dRe+dIm*dIm) / 100.0))
		ans := fmt2(prob)
		return makeProblem("coh_overlap", kp,
			fmt.Sprintf(`Dois estados coerentes têm amplitudes que diferem por $\Delta\alpha = (%d + %di)/10$. Calcule a sobreposição ao quadrado $|\langle\beta|\alpha\rangle|^2 = e^{-|\alpha-\beta|^2}$. Arredonde para 2 casas decimais.`, dRe, dIm),
			ans,
			fmt.Sprintf(`A distância ao quadrado das amplitudes é $|\Delta\alpha|^2 = (%d^2 + %d^2)/100 = %s$. Logo a sobreposição ao quadrado é $e^{-%s} = %s$.`, dRe, dIm, fmt2(float64(dRe*dRe+dIm*dIm)/100.0), fmt2(float64(dRe*dRe+dIm*dIm)/100.0), ans),
			physicsMeta{
				unit: "1 (probabilidade)", dimension: "1",
				signConvention: "probabilidade de sobreposição não negativa em [0,1]",
				coordinates:    "plano alfa complexo com distância entre amplitudes coerentes",
				modelValidity:  "estados coerentes não ortogonais gerados pelo operador de deslocamento",
				limitingCase:   "a sobreposição é igual a 1 para amplitudes idênticas; anula-se para alphas muito separados",
			},
			map[string]string{"d10_re": strconv.Itoa(dRe), "d10_im": strconv.Itoa(dIm)},
		)
	}
}

func genScatteringMatrix(kp int) generator.Problem {
	switch kp {
	case 1:
		rPct := fmtDec(randRange(50, 950), 1)
		r, _ := strconv.ParseFloat(rPct, 64)
		tPct := 100.0 - r
		ans := fmt2(tPct)
		return makeProblem("sm_unitarity", kp,
			fmt.Sprintf(`Um espalhador unidimensional sem perdas tem probabilidade de reflexão $R = %s$ por cento. Usando a unitariedade da matriz S $|r|^2 + |t|^2 = 1$, calcule a probabilidade de transmissão $T$ em por cento. Arredonde para 2 casas decimais.`, rPct),
			ans,
			fmt.Sprintf(`A unitariedade preserva o fluxo total, então $T = 1 - R = 100 - %s = %s$ por cento.`, rPct, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "probabilidade de transmissão não negativa complementar à reflexão",
				coordinates:    "canal de espalhamento de duas portas em 1D com terminais esquerdo e direito",
				modelValidity:  "espalhamento elástico unitário de canal único sem absorção",
				limitingCase:   "T = 1 para um espalhador transparente e T = 0 para um refletor perfeito",
			},
			map[string]string{"R_pct": rPct},
		)
	case 2:
		a := randRange(1, 8)
		b := randRange(1, 8)
		c := randRange(1, 8)
		d := randRange(1, 8)
		for a*d-b*c == 0 {
			d = randRange(1, 8)
		}
		det := a*d - b*c
		ans := strconv.Itoa(det)
		return makeProblem("sm_det", kp,
			fmt.Sprintf(`Uma matriz de transferência unidimensional é $M = \begin{pmatrix}%d & %d\\ %d & %d\end{pmatrix}$. Calcule seu determinante $\det M = ad - bc$. Insira um número inteiro.`, a, b, c, d),
			ans,
			fmt.Sprintf(`Calcule $\det M = (%d)(%d) - (%d)(%d) = %s$. Para uma matriz de transferência sem perdas o determinante é igual a um na base normalizada pelo fluxo.`, a, d, b, c, ans),
			physicsMeta{
				unit: "1 (determinante)", dimension: "1",
				signConvention: "determinante com sinal; +1 corresponde à transferência que conserva o fluxo",
				coordinates:    "base de matriz de transferência 2x2 que liga as amplitudes de onda à esquerda e à direita",
				modelValidity:  "espalhamento 1D de coeficientes constantes composto por segmentos de deriva e de barreira",
				limitingCase:   "det M = 1 para propagação sem perdas; det = 0 é singular e não invertível",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)},
		)
	default:
		m21 := randRange(1, 50)
		m22 := m21 + randRange(1, 50)
		rPct := 100.0 * float64(m21*m21) / float64(m22*m22)
		ans := fmt2(rPct)
		return makeProblem("sm_reflect_R", kp,
			fmt.Sprintf(`Uma matriz de transferência 1D tem entradas de módulo $|M_{21}| = %d$ e $|M_{22}| = %d$. Calcule a probabilidade de reflexão $R = |M_{21}|^2/|M_{22}|^2$ como porcentagem. Arredonde para 2 casas decimais.`, m21, m22),
			ans,
			fmt.Sprintf(`A relação da matriz de transferência dá $R = |M_{21}|^2/|M_{22}|^2 = %d^2/%d^2 = %s$ que é %s por cento. A probabilidade de transmissão é $1/|M_{22}|^2$.`, m21, m22, fmt2(float64(m21*m21)/float64(m22*m22)), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "probabilidade de reflexão não negativa para entradas de matriz normalizadas pelo fluxo",
				coordinates:    "espalhamento 1D com matriz de transferência que relaciona amplitudes que viajam à esquerda e à direita",
				modelValidity:  "espalhamento de canal único sem perdas com |M22|^2 - |M21|^2 >= 1",
				limitingCase:   "R -> 0 quando M21 -> 0 para uma ressonância transparente; R tende a 100 por cento quando M21 tende a M22",
			},
			map[string]string{"M21": strconv.Itoa(m21), "M22": strconv.Itoa(m22)},
		)
	}
}

func genDoubleWell(kp int) generator.Problem {
	switch kp {
	case 1:
		e0 := randRange(10, 200)
		delta := randRange(1, 40)
		eMinus := float64(e0) + float64(delta)/2.0
		ans := fmt2(eMinus)
		return makeProblem("dw_antisym", kp,
			fmt.Sprintf(`Um sistema simétrico de poço duplo tem energia média de nível $E_0 = %d\,\text{meV}$ e desdobramento por tunelamento $\Delta = %d\,\text{meV}$, com energias $E_\pm = E_0 \mp \Delta/2$. Calcule a energia do nível antissimétrico $E_-$ em meV. Arredonde para 2 casas decimais.`, e0, delta),
			ans,
			fmt.Sprintf(`A combinação antissimétrica tem um nó a mais e fica mais alta: $E_- = E_0 + \Delta/2 = %d + %d/2 = %s$ meV.`, e0, delta, ans),
			physicsMeta{
				unit: "meV", dimension: "M L^2 T^-2",
				signConvention: "o estado antissimétrico fica acima do estado simétrico por Delta",
				coordinates:    "base de tunelamento de dois estados com poços localizados à esquerda e à direita",
				modelValidity:  "modelo de tunelamento de dois estados para um poço duplo simétrico com pequeno desdobramento",
				limitingCase:   "Delta -> 0 restaura a degenerescência exata de poços isolados",
			},
			map[string]string{"E0_meV": strconv.Itoa(e0), "Delta_meV": strconv.Itoa(delta)},
		)
	case 2:
		delta := randRange(10, 200)
		t := randRange(10, 200)
		arg := float64(delta) * 1e-6 * float64(t) * 1e-12 / (2.0 * (constHBAR / constEV))
		prob := math.Pow(math.Cos(arg), 2)
		ans := fmt2(prob)
		return makeProblem("dw_osc_prob", kp,
			fmt.Sprintf(`Uma partícula começa no poço esquerdo de um poço duplo simétrico com desdobramento por tunelamento $\Delta = %d\,\mu\text{eV}$. No instante $t = %d\,\text{ps}$ calcule a probabilidade do poço esquerdo $P_L(t) = \cos^2(\Delta t/(2\hbar))$. Arredonde para 2 casas decimais.`, delta, t),
			ans,
			fmt.Sprintf(`O argumento da fase é $\Delta t/(2\hbar) = %s$ rad. Elevar seu cosseno ao quadrado dá $P_L = %s$. A partícula oscila coerentemente entre os dois poços.`, fmt2(arg), ans),
			physicsMeta{
				unit: "1 (probabilidade)", dimension: "1",
				signConvention: "probabilidade de ocupação do poço esquerdo não negativa começando em P_L(0) = 1",
				coordinates:    "base bidimensional localizada à esquerda-direita do poço duplo",
				modelValidity:  "oscilação de Rabi coerente de dois estados com decoerência desprezível",
				limitingCase:   "P_L oscila entre 1 e 0 com período 2pi hbar/Delta",
			},
			map[string]string{"Delta_ueV": strconv.Itoa(delta), "t_ps": strconv.Itoa(t)},
		)
	default:
		delta := randRange(1, 30)
		bias := randRange(1, 30)
		pmax := float64(delta*delta) / float64(bias*bias+delta*delta)
		ans := fmt2(pmax)
		return makeProblem("dw_transfer_max", kp,
			fmt.Sprintf(`Um poço duplo assimétrico tem acoplamento por tunelamento $\Delta = %d\,\text{meV}$ e viés de energia $\delta = %d\,\text{meV}$ entre os poços. Calcule a probabilidade máxima de transferência para o poço direito $P_{R,\max} = \Delta^2/(\delta^2 + \Delta^2)$ começando no poço esquerdo. Arredonde para 2 casas decimais.`, delta, bias),
			ans,
			fmt.Sprintf(`A desafinação suprime a transferência completa, dando $P_{R,\max} = %d^2/(%d^2 + %d^2) = %s$. O desdobramento é $\sqrt{\delta^2+\Delta^2}$.`, delta, bias, delta, ans),
			physicsMeta{
				unit: "1 (probabilidade)", dimension: "1",
				signConvention: "probabilidade máxima de transferência não negativa limitada por um",
				coordinates:    "base esquerda-direita de dois níveis com desvio delta e acoplamento Delta",
				modelValidity:  "modelo de dois estados com cruzamento evitado e acoplamento de tunelamento constante",
				limitingCase:   "P_max = 1 em polarização zero e se anula quando |delta| >> Delta",
			},
			map[string]string{"coupling_meV": strconv.Itoa(delta), "bias_meV": strconv.Itoa(bias)},
		)
	}
}
