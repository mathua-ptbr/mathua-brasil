package quantummechanics

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func spinConcepts() []qmGen {
	return []qmGen{
		{id: "qm.spin.spin_pauli", label: "Spin do elétron meio e matrizes de Pauli", gen: genSpinPauli},
		{id: "qm.spin.stern_gerlach", label: "Quantização de Stern-Gerlach e medição sequencial", gen: genSternGerlach},
		{id: "qm.spin.addition_angmom", label: "Adição de momento angular e série de Clebsch-Gordan", gen: genAdditionAngMom},
		{id: "qm.spin.identical_particles", label: "Partículas idênticas, bósons, férmions e exclusão de Pauli", gen: genIdenticalParticles},
		{id: "qm.spin.perturbation_nondeg", label: "Teoria de perturbação não degenerada independente do tempo", gen: genPerturbationNondeg},
		{id: "qm.spin.perturbation_deg", label: "Teoria de perturbação degenerada e estrutura fina", gen: genPerturbationDeg},
		{id: "qm.spin.variational_principle", label: "Princípio variacional de Rayleigh-Ritz", gen: genVariationalPrinciple},
		{id: "qm.spin.wkb_approximation", label: "Aproximação semiclássica WKB e quantização", gen: genWKBApproximation},
		{id: "qm.spin.fermi_golden_rule", label: "Perturbações dependentes do tempo e regra de ouro de Fermi", gen: genFermiGoldenRule},
		{id: "qm.spin.entanglement_bell", label: "Emaranhamento quântico e desigualdades de Bell", gen: genEntanglementBell},
	}
}

func genSpinPauli(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(1, 8)
		bx := randRange(-5, 5)
		by := randRange(-5, 5)
		bz := randRange(-5, 5)
		det := a*a - (bx*bx + by*by + bz*bz)
		ans := strconv.Itoa(det)
		return makeProblem("sp_det", kp,
			fmt.Sprintf(`Um operador de dois níveis é $M = %d\,I + (%d)\sigma_x + (%d)\sigma_y + (%d)\sigma_z$. Usando a álgebra de Pauli $\sigma_i^2 = I$ e $\sigma_i\sigma_j = i\epsilon_{ijk}\sigma_k$ para $i \neq j$, calcule $\det M$. Insira um número inteiro.`, a, bx, by, bz),
			ans,
			fmt.Sprintf(`A matriz $M$ tem autovalores $a \pm |\mathbf{b}|$, então $\det M = a^2 - (b_x^2 + b_y^2 + b_z^2) = %d^2 - (%d^2 + %d^2 + %d^2) = %s$.`, a, bx, by, bz, ans),
			physicsMeta{
				unit: "1 (determinante)", dimension: "1",
				signConvention: "determinante com sinal; negativo quando a parte vetorial domina a parte escalar",
				coordinates:    "base de matrizes complexas 2x2 gerada por I e pelas matrizes de Pauli",
				modelValidity:  "álgebra de operadores de spin meio com matrizes de Pauli hermitianas",
				limitingCase:   "det = a^2 quando os coeficientes vetoriais se anulam; det = -|b|^2 para a = 0",
			},
			map[string]string{"a": strconv.Itoa(a), "bx": strconv.Itoa(bx), "by": strconv.Itoa(by), "bz": strconv.Itoa(bz)},
		)
	case 2:
		theta := randRange(5, 175)
		probPct := 100.0 * math.Pow(math.Cos(deg2rad(float64(theta))/2.0), 2)
		ans := fmt2(probPct)
		return makeProblem("sp_prob_theta", kp,
			fmt.Sprintf(`Um elétron está no estado spin para cima ao longo de $+z$. Um analisador de Stern-Gerlach está orientado a um ângulo $\theta = %d^\circ$ em relação a $+z$. Calcule a probabilidade de medir spin $+\hbar/2$ ao longo do eixo do analisador como porcentagem. Arredonde para 2 casas decimais.`, theta),
			ans,
			fmt.Sprintf(`O overlap do autoestado spin para cima tem módulo ao quadrado $\cos^2(\theta/2)$. Para $\theta = %d^\circ$ isso é $%s$ por cento. Observe a dependência do meio ângulo, diferente da lei de Malus para polarização clássica.`, theta, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "probabilidade de projeção não negativa no autoestado +hbar/2 de n.S",
				coordinates:    "esfera de Bloch com ângulo polar teta a partir do eixo z",
				modelValidity:  "medição projetiva de spin meio ao longo de um eixo unitário do analisador n",
				limitingCase:   "a probabilidade é 100 por cento em teta = 0 e 0 por cento em teta = 180 graus",
			},
			map[string]string{"theta_deg": strconv.Itoa(theta)},
		)
	default:
		alpha := randRange(5, 355)
		ratio := math.Cos(deg2rad(float64(alpha)))
		ans := fmt2(ratio)
		return makeProblem("sp_rotation", kp,
			fmt.Sprintf(`O estado spin para cima ao longo de $+z$ é rotacionado em torno do eixo x por um ângulo $\alpha = %d^\circ$ usando o operador SU(2) $U_x(\alpha) = \cos(\alpha/2)I - i\sin(\alpha/2)\sigma_x$. Calcule a razão de expectativa resultante $\langle S_z\rangle/(\hbar/2)$. Arredonde para 2 casas decimais.`, alpha),
			ans,
			fmt.Sprintf(`O vetor de Bloch rotacionado tem componente z $\cos\alpha$. Para $\alpha = %d^\circ$ isso dá $\langle S_z\rangle/(\hbar/2) = %s$. Uma rotação completa de $360^\circ$ retorna o espinor apenas a menos de um sinal negativo.`, alpha, ans),
			physicsMeta{
				unit: "1 (razão em relação a hbar/2)", dimension: "1",
				signConvention: "projeção com sinal em +z; positiva para spin alinhado parcialmente para cima",
				coordinates:    "esfera de Bloch rotacionada em torno do eixo x por um ângulo alfa",
				modelValidity:  "rotação de spin meio SU(2) com periodicidade de recobrimento duplo 4pi",
				limitingCase:   "a razão é +1 em alfa = 0 e 360 graus; -1 em alfa = 180 graus",
			},
			map[string]string{"alpha_deg": strconv.Itoa(alpha)},
		)
	}
}

func genSternGerlach(kp int) generator.Problem {
	switch kp {
	case 1:
		grad := randRange(50, 300)
		lCm := randRange(10, 40)
		mAmu := randRange(20, 200)
		v := randRange(300, 1000)
		zUm := constMuB * float64(grad) * math.Pow(float64(lCm)*1e-2, 2) / (2.0 * (float64(mAmu) * constAmp) * float64(v*v)) * 1e6
		ans := fmt2(zUm)
		return makeProblem("sg_deflection", kp,
			fmt.Sprintf(`Um átomo de prata de massa $M = %d\,\text{u}$ viaja a $v = %d\,\text{m/s}$ através de um ímã de Stern-Gerlach de comprimento $L = %d\,\text{cm}$ com gradiente de campo $dB/dz = %d\,\text{T/m}$. Tomando o momento magnético $\mu_B$, calcule a deflexão $z = \mu_B (dB/dz)L^2/(2Mv^2)$ em micrômetros. Arredonde para 2 casas decimais.`, mAmu, v, lCm, grad),
			ans,
			fmt.Sprintf(`A força é $F_z = \mu_B dB/dz$ e o tempo de trânsito é $L/v$, então a deflexão é $\frac{1}{2}(F_z/M)(L/v)^2 = %s\,\mu\text{m}$. Substitua $\mu_B = %s$ J/T e $M = %d \times %s$ kg.`, ans, fmt2(constMuB), mAmu, fmt2(constAmp)),
			physicsMeta{
				unit: "um", dimension: "L",
				signConvention: "deflexão positiva na direção do campo crescente para projeção de spin +hbar/2",
				coordinates:    "eixo z transversal ao longo do gradiente de campo magnético não homogêneo",
				modelValidity:  "feixe semiclássico com pequeno desvio, separação com gradiente de campo constante e velocidade uniforme",
				limitingCase:   "o desvio se anula à medida que a velocidade cresce e o comprimento do feixe diminui",
			},
			map[string]string{"grad_Tm": strconv.Itoa(grad), "L_cm": strconv.Itoa(lCm), "M_amu": strconv.Itoa(mAmu), "v_ms": strconv.Itoa(v)},
		)
	case 2:
		alpha := randRange(5, 175)
		beta := randRange(5, 175)
		prob := 100.0 * math.Pow(math.Cos(deg2rad(float64(alpha-beta))/2.0), 2)
		ans := fmt2(prob)
		return makeProblem("sg_tilt", kp,
			fmt.Sprintf(`Um feixe de spin meio polarizado ao longo de um eixo com ângulo polar $\alpha = %d^\circ$ entra em um analisador orientado com ângulo polar $\beta = %d^\circ$. Calcule a probabilidade de transmissão $(1 + \cos(\alpha-\beta))/2$ como porcentagem. Arredonde para 2 casas decimais.`, alpha, beta),
			ans,
			fmt.Sprintf(`A sobreposição entre direções coerentes de spin é $\cos^2((\alpha-\beta)/2)$. Com $\alpha-\beta = %d^\circ$ isso dá $%s$ por cento.`, alpha-beta, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "probabilidade de transmissão não negativa para o canal de saída escolhido do analisador",
				coordinates:    "dois eixos de analisador no mesmo plano polar com ângulos de Bloch alfa e beta",
				modelValidity:  "transmissão por filtro projetivo de spin meio com polarizador e analisador ideais",
				limitingCase:   "a probabilidade é 100 por cento para eixos paralelos e 0 por cento para eixos antiparalelos",
			},
			map[string]string{"alpha_deg": strconv.Itoa(alpha), "beta_deg": strconv.Itoa(beta)},
		)
	default:
		theta := randRange(5, 170)
		phi := randRange(5, 170)
		prob := 50.0 * math.Pow(math.Cos(deg2rad(float64(theta))/2.0), 2) * math.Pow(math.Cos(deg2rad(float64(phi-theta))/2.0), 2)
		ans := fmt2(prob)
		return makeProblem("sg_cascade", kp,
			fmt.Sprintf(`Um feixe não polarizado de spin meio passa por três filtros de Stern-Gerlach sequenciais cujos eixos estão em ângulos $0^\circ$, $\theta = %d^\circ$ e $\phi = %d^\circ$. Calcule a fração do feixe inicial que sobrevive aos três filtros como porcentagem, usando $\frac{1}{2}\cos^2(\theta/2)\cos^2((\phi-\theta)/2)$. Arredonde para 2 casas decimais.`, theta, phi),
			ans,
			fmt.Sprintf(`O primeiro filtro deixa passar metade de um feixe não polarizado. Os dois seguintes projetam com fatores $\cos^2(%d^\circ/2)$ e $\cos^2((%d-%d)^\circ/2)$. Multiplicando por 100 obtém-se $%s$ por cento.`, theta, phi, theta, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "fração de sobrevivência acumulada não negativa em relação ao feixe de entrada não polarizado",
				coordinates:    "sequência de três eixos de analisador coplanares em ângulos de Bloch relativos",
				modelValidity:  "filtros projetivos ideais de spin meio sem decoerência entre estágios",
				limitingCase:   "a sobrevivência se anula para eixos consecutivos ortogonais e se aproxima de 50 por cento quando todos os eixos se alinham",
			},
			map[string]string{"theta_deg": strconv.Itoa(theta), "phi_deg": strconv.Itoa(phi)},
		)
	}
}

func genAdditionAngMom(kp int) generator.Problem {
	switch kp {
	case 1:
		j1Two := randRange(1, 12)
		j2Two := randRange(1, 12)
		count := j1Two
		if j2Two < count {
			count = j2Two
		}
		count++
		ans := strconv.Itoa(count)
		return makeProblem("add_multiplets", kp,
			fmt.Sprintf(`Dois momentos angulares têm valores $j_1 = %d/2$ e $j_2 = %d/2$. Usando a regra do triângulo, calcule o número de multipletos distintos de $j$ total acoplado $\min(2j_1,2j_2) + 1$ permitidos por sua adição. Insira um número inteiro.`, j1Two, j2Two),
			ans,
			fmt.Sprintf(`Os números quânticos totais permitidos variam em passos unitários de $|j_1-j_2|$ até $j_1+j_2$. Contando-os obtém-se $\min(%d,%d)+1 = %s$ multipletos.`, j1Two, j2Two, ans),
			physicsMeta{
				unit: "1 (contagem de multipletos)", dimension: "1",
				signConvention: "número inteiro não negativo de multipletos de j total permitidos",
				coordinates:    "base de spin desacoplada |j1,m1>|j2,m2> acoplada em J total",
				modelValidity:  "adição de momento angular quântico com j1 e j2 não negativos",
				limitingCase:   "um multipleto quando um momento angular se anula; a contagem cresce com o menor spin",
			},
			map[string]string{"j1_2": strconv.Itoa(j1Two), "j2_2": strconv.Itoa(j2Two)},
		)
	case 2:
		j1 := randRange(1, 6)
		j2 := randRange(1, 6)
		lo := j1 - j2
		if lo < 0 {
			lo = -lo
		}
		j := randRange(lo, j1+j2)
		eigen := 0.5 * float64(j*(j+1)-j1*(j1+1)-j2*(j2+1))
		ans := fmt2(eigen)
		return makeProblem("add_dot", kp,
			fmt.Sprintf(`Dois momentos angulares $j_1 = %d$ e $j_2 = %d$ são acoplados ao total $j = %d$. Calcule o autovalor de $J_1\cdot J_2$ em unidades de $\hbar^2$ usando $(1/2)[j(j+1) - j_1(j_1+1) - j_2(j_2+1)]$. Arredonde para 2 casas decimais.`, j1, j2, j),
			ans,
			fmt.Sprintf(`Substitua $j_1 = %d$, $j_2 = %d$ e $j = %d$: $\langle J_1\cdot J_2\rangle/\hbar^2 = \frac{1}{2}[%d - %d - %d] = %s$.`, j1, j2, j, j*(j+1), j1*(j1+1), j2*(j2+1), ans),
			physicsMeta{
				unit: "hbar^2", dimension: "M^2 L^4 T^-2",
				signConvention: "autovalor de acoplamento com sinal; negativo para acoplamento antiparalelo",
				coordinates:    "base de autovetores de J total acoplada, construída a partir de |j1,m1>|j2,m2> desacoplados",
				modelValidity:  "identidade de reacoplamento de momento angular J = J1 + J2 com J1.J2 = (J^2-J1^2-J2^2)/2",
				limitingCase:   "o acoplamento esticado j = j1 + j2 maximiza o autovalor do produto escalar; o acoplamento antiparalelo o minimiza",
			},
			map[string]string{"j1": strconv.Itoa(j1), "j2": strconv.Itoa(j2), "j": strconv.Itoa(j)},
		)
	default:
		alpha := randRange(5, 175)
		beta := randRange(5, 175)
		probPct := 50.0 * math.Pow(math.Sin(deg2rad(float64(beta-alpha))/2.0), 2)
		ans := fmt2(probPct)
		return makeProblem("add_singlet_prob", kp,
			fmt.Sprintf(`Duas partículas de spin meio são preparadas em estados de spin produto $|\psi_1\rangle = \cos(\theta_1/2)|\uparrow\rangle + \sin(\theta_1/2)|\downarrow\rangle$ com $\theta_1 = %d^\circ$ e $\theta_2 = %d^\circ$. Calcule a probabilidade de que uma medição de spin total encontre o singleto $s = 0$, ou seja, $\frac{1}{2}\sin^2((\theta_2-\theta_1)/2)$, como porcentagem. Arredonde para 2 casas decimais.`, alpha, beta),
			ans,
			fmt.Sprintf(`O singleto é $(|\uparrow\downarrow\rangle - |\downarrow\uparrow\rangle)/\sqrt{2}$, cuja sobreposição com o estado produto é $\sin((\theta_2-\theta_1)/2)/\sqrt{2}$. Elevando ao quadrado e convertendo para porcentagem obtém-se $%s$ por cento.`, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "probabilidade não negativa de projetar duas partículas de spin meio no singleto",
				coordinates:    "base de spin produto parametrizada pelos ângulos polares de Bloch theta1 e theta2",
				modelValidity:  "expansão de Clebsch-Gordan de dois estados produto de spin meio na base acoplada",
				limitingCase:   "a probabilidade se anula para orientações de spin idênticas e atinge 50 por cento para orientações opostas",
			},
			map[string]string{"alpha_deg": strconv.Itoa(alpha), "beta_deg": strconv.Itoa(beta)},
		)
	}
}

func genIdenticalParticles(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(1, 60)
		phase := 1
		if a%2 == 1 {
			phase = -1
		}
		ans := strconv.Itoa(phase)
		return makeProblem("id_exchange_phase", kp,
			fmt.Sprintf(`Um núcleo composto contém $A = %d$ núcleons, cada um tratado como um férmion de spin meio. Sob a troca de dois núcleos idênticos, a função de onda composta adquire a fase $(-1)^A$ proveniente da troca dos constituintes. Calcule esse autovalor de troca como $+1$ ou $-1$. Insira um número inteiro.`, a),
			ans,
			fmt.Sprintf(`A troca de dois compostos permuta todos os $A$ pares de constituintes, dando $(-1)^%d = %s$. $A$ par resulta em um composto bosônico e $A$ ímpar resulta em um composto fermiônico.`, a, ans),
			physicsMeta{
				unit: "1 (troca de sinal)", dimension: "1",
				signConvention: "+1 para compostos bosônicos simétricos e -1 para compostos fermiônicos antissimétricos",
				coordinates:    "operador de troca de rótulos P12 atuando em dois compostos idênticos",
				modelValidity:  "teorema spin-estatística para compostos de A férmions de spin meio",
				limitingCase:   "A par dá +1; A ímpar dá -1",
			},
			map[string]string{"A_N": strconv.Itoa(a)},
		)
	case 2:
		n := randRange(1, 8)
		mRatio := randRange(1, 4)
		lPm := randRange(100, 500)
		e1 := wellEnergyEV(1, float64(mRatio), float64(lPm)*1e-12)
		total := float64(n*(n+1)*(2*n+1)) / 6.0 * e1
		ans := fmt2(total)
		return makeProblem("id_fermion_well", kp,
			fmt.Sprintf(`$N = %d$ férmions idênticos com spin polarizado de massa $m = %d\,m_e$ ocupam os níveis mais baixos disponíveis de um poço quadrado infinito unidimensional de largura $L = %d\,\text{pm}$. Calcule a energia total do estado fundamental em eV usando $\sum_{n=1}^{N} n^2 E_1$. Arredonde para 2 casas decimais.`, n, mRatio, lPm),
			ans,
			fmt.Sprintf(`A exclusão de Pauli força os férmions com spin polarizado a ocupar níveis distintos $1, \ldots, %d$. A soma dos quadrados é $%d(%d)(%d)/6 = %d$ e $E_1 = %s$ eV, resultando em um total de $%s$ eV.`, n, n, n+1, 2*n+1, n*(n+1)*(2*n+1)/6, fmt2(e1), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "energia cinética total positiva acima do fundo do poço",
				coordinates:    "poço infinito unidimensional com níveis de partícula única n = 1,2,...,N",
				modelValidity:  "férmions com spin polarizado sem interação obedecendo à exclusão de Pauli em um poço unidimensional",
				limitingCase:   "a energia total escala como N^3 para N grande; N = 1 dá E_1",
			},
			map[string]string{"N": strconv.Itoa(n), "m_ratio": strconv.Itoa(mRatio), "L_pm": strconv.Itoa(lPm)},
		)
	default:
		n := randRange(1, 15)
		g := randRange(2, 10)
		count := chooseInt(n+g-1, n)
		ans := strconv.Itoa(count)
		return makeProblem("id_boson_count", kp,
			fmt.Sprintf(`$N = %d$ bósons idênticos são distribuídos entre $g = %d$ níveis de energia de partícula única sem restrição de ocupação. Calcule o número de microestados de muitos corpos $\binom{N+g-1}{N}$. Insira um número inteiro.`, n, g),
			ans,
			fmt.Sprintf(`A contagem por estrelas e barras distribui $%d$ bósons indistinguíveis em $%d$ caixas: $\binom{%d+%d-1}{%d} = \binom{%d}{%d} = %s$. Partículas distinguíveis dariam, em vez disso, $g^N$ estados.`, n, g, n, g, n, n+g-1, n, ans),
			physicsMeta{
				unit: "1 (contagem de microestados)", dimension: "1",
				signConvention: "contagem inteira não negativa de ocupações de muitos corpos simétricas",
				coordinates:    "base de números de ocupação ao longo de g níveis de partícula única",
				modelValidity:  "bósons indistinguíveis sem interação com ocupação ilimitada por nível",
				limitingCase:   "a contagem cresce polinomialmente em N para bósons, ao contrário do exponencial g^N para partículas distinguíveis",
			},
			map[string]string{"N": strconv.Itoa(n), "g": strconv.Itoa(g)},
		)
	}
}

func genPerturbationNondeg(kp int) generator.Problem {
	switch kp {
	case 1:
		n := randRange(0, 6)
		eps := fmtDec(randRange(10, 100), 2)
		epsF, _ := strconv.ParseFloat(eps, 64)
		shift := epsF * 0.75 * float64(2*n*n+2*n+1)
		ans := fmt2(shift)
		return makeProblem("pn_quartic_shift", kp,
			fmt.Sprintf(`Um oscilador harmônico no estado de Fock $|n\rangle$ com $n = %d$ é perturbado por $H' = \epsilon\,\hbar\omega\,(x/x_0)^4$ com $\epsilon = %s$. Calcule o deslocamento de energia em primeira ordem $\langle n|H'|n\rangle/(\hbar\omega)$ usando $\langle x^4\rangle/x_0^4 = (3/4)(2n^2+2n+1)$. Arredonde para 2 casas decimais.`, n, eps),
			ans,
			fmt.Sprintf(`Substitua $n = %d$ e $\epsilon = %s$: $\Delta E^{(1)}/(\hbar\omega) = %s \times \frac{3}{4} \times %d = %s$.`, n, eps, eps, 2*n*n+2*n+1, ans),
			physicsMeta{
				unit: "1 (razão em relação a hbar omega)", dimension: "1",
				signConvention: "deslocamento positivo de primeira ordem para coeficiente de perturbação quártica epsilon positivo",
				coordinates:    "coordenada x do oscilador harmônico 1D escalonada por x0",
				modelValidity:  "teoria de perturbação de primeira ordem não degenerada para uma pequena perturbação quártica",
				limitingCase:   "o deslocamento do estado fundamental é (3/4) epsilon e cresce quadraticamente com n",
			},
			map[string]string{"n": strconv.Itoa(n), "eps": eps},
		)
	case 2:
		delta := randRange(50, 500)
		v := randRange(5, 60)
		shift := -float64(v*v) / float64(delta)
		ans := fmt2(shift)
		return makeProblem("pn_second_order", kp,
			fmt.Sprintf(`Um sistema de dois níveis tem separação de energia não perturbada $\Delta E = %d\,\text{meV}$ e um elemento de matriz de perturbação fora da diagonal $V = %d\,\text{meV}$ acoplando o estado fundamental ao estado excitado. Calcule o deslocamento de energia do estado fundamental em segunda ordem $E_0^{(2)} = -V^2/\Delta E$ em meV. Arredonde para 2 casas decimais.`, delta, v),
			ans,
			fmt.Sprintf(`Para o nível inferior, $E_0^{(2)} = |V|^2/(E_0 - E_1) = -V^2/\Delta E = -%d^2/%d = %s$ meV. O sinal negativo reflete a repulsão de níveis.`, v, delta, ans),
			physicsMeta{
				unit: "meV", dimension: "M L^2 T^-2",
				signConvention: "deslocamento negativo do estado fundamental devido à repulsão de níveis",
				coordinates:    "base de energia de dois níveis com acoplamento V entre os estados",
				modelValidity:  "teoria de perturbação de segunda ordem não degenerada com |V| << Delta E",
				limitingCase:   "o deslocamento se anula quando V -> 0 e se aprofunda quadraticamente no acoplamento",
			},
			map[string]string{"deltaE_meV": strconv.Itoa(delta), "V_meV": strconv.Itoa(v)},
		)
	default:
		v := randRange(10, 80)
		delta := randRange(100, 500)
		probPct := 100.0 * math.Pow(float64(v)/float64(delta), 2)
		ans := fmt2(probPct)
		return makeProblem("pn_mixing_prob", kp,
			fmt.Sprintf(`Um estado fundamental se mistura com um estado excitado sob uma perturbação com elemento de matriz $V = %d\,\text{meV}$ e denominador de energia $\Delta E = %d\,\text{meV}$. Calcule a probabilidade de mistura em primeira ordem $|c|^2 = (V/\Delta E)^2$ como porcentagem. Arredonde para 2 casas decimais.`, v, delta),
			ans,
			fmt.Sprintf(`O coeficiente de mistura em primeira ordem é $c = V/\Delta E = %d/%d = %s$. Elevando ao quadrado e convertendo para porcentagem obtém-se $%s$ por cento, o que é pequeno o suficiente para a teoria de perturbação quando bem abaixo de dez por cento.`, v, delta, fmt2(float64(v)/float64(delta)), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "probabilidade não negativa de mistura do estado excitado",
				coordinates:    "base de energia não perturbada de dois níveis",
				modelValidity:  "mistura perturbativa de função de onda em primeira ordem com |V| << |Delta E|",
				limitingCase:   "a probabilidade tende a zero quando o acoplamento -> 0 e a teoria de perturbação falha quando V se aproxima de Delta E",
			},
			map[string]string{"V_meV": strconv.Itoa(v), "deltaE_meV": strconv.Itoa(delta)},
		)
	}
}

func genPerturbationDeg(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(1, 20)
		b := randRange(1, 20)
		d := randRange(1, 20)
		split := math.Sqrt(float64((a-d)*(a-d) + 4*b*b))
		ans := fmt2(split)
		return makeProblem("pd_secular_split", kp,
			fmt.Sprintf(`Dentro de um subespaço degenerado, a matriz de perturbação é $W = \begin{pmatrix}%d & %d\\ %d & %d\end{pmatrix}$ em meV. Calcule a separação de níveis em primeira ordem $\sqrt{(a-d)^2 + 4b^2}$ em meV. Arredonde para 2 casas decimais.`, a, b, b, d),
			ans,
			fmt.Sprintf(`Os autovalores da matriz secular 2x2 são $(a+d)/2 \pm \sqrt{((a-d)/2)^2 + b^2}$. A separação entre eles é $\sqrt{(%d-%d)^2 + 4(%d)^2} = %s$ meV.`, a, d, b, ans),
			physicsMeta{
				unit: "meV", dimension: "M L^2 T^-2",
				signConvention: "magnitude positiva da diferença entre os dois deslocamentos de primeira ordem",
				coordinates:    "subespaço degenerado bidimensional diagonalizado pela matriz secular W",
				modelValidity:  "teoria de perturbação degenerada de primeira ordem com matriz secular 2x2 hermitiana",
				limitingCase:   "a separação é igual a 2|b| com desvio diagonal nulo e |a-d| quando b = 0",
			},
			map[string]string{"a_meV": strconv.Itoa(a), "b_meV": strconv.Itoa(b), "d_meV": strconv.Itoa(d)},
		)
	case 2:
		z := randRange(1, 4)
		n := randRange(2, 8)
		jTwo := 2*randRange(0, n-1) + 1
		j := float64(jTwo) / 2.0
		eN := -constRydbergEV * float64(z*z) / float64(n*n)
		efs := eN * eN / (2.0 * constElectronRestEV) * (3.0 - 4.0*float64(n)/(j+0.5)) * 1e6
		ans := fmt2(efs)
		return makeProblem("pd_fine_structure", kp,
			fmt.Sprintf(`Um íon hidrogenoide com $Z = %d$ tem um elétron no nível principal $n = %d$ e momento angular total $j = %d/2$. Usando $E_n = -13.606 Z^2/n^2$ eV e $E_{\text{fs}} = (E_n^2/(2m_ec^2))[3 - 4n/(j+1/2)]$ com $m_ec^2 = 511\,\text{keV}$, calcule o deslocamento de estrutura fina hidrogenoide em micro-elétron-volts. Arredonde para 2 casas decimais.`, z, n, jTwo),
			ans,
			fmt.Sprintf(`Calcule $E_n = %s$ eV. Então $E_{\text{fs}} = (E_n^2/2m_ec^2)[3 - 4(%d)/(%s + 1/2)] = %s\,\mu\text{eV}$.`, fmt2(eN), n, fmt2(j), ans),
			physicsMeta{
				unit: "ueV", dimension: "M L^2 T^-2",
				signConvention: "deslocamento de estrutura fina com sinal em relação ao nível de Coulomb não relativístico",
				coordinates:    "base acoplada hidrogenoide |n,l,j,mj> com j = l +/- 1/2",
				modelValidity:  "estrutura fina relativística cinética e spin-órbita até ordem alpha^4 m c^2",
				limitingCase:   "o deslocamento escala como Z^4/n^3 e se anula para Z baixo em relação à energia de Bohr",
			},
			map[string]string{"Z": strconv.Itoa(z), "n": strconv.Itoa(n), "j2": strconv.Itoa(jTwo)},
		)
	default:
		b := randRange(10, 100)
		l := randRange(1, 4)
		options := []int{2*l - 1, 2*l + 1}
		jTwo := options[rand.Intn(len(options))]
		m2 := -jTwo + 2*randRange(0, jTwo)
		j := float64(jTwo) / 2.0
		lf := float64(l)
		s2 := 0.75
		gJ := 1.0 + (j*(j+1)+s2-lf*(lf+1))/(2.0*j*(j+1))
		shiftUeV := math.Abs(gJ*constMuB*(float64(b)*1e-3)*(float64(m2)/2.0)) / constEV * 1e6
		ans := fmt2(shiftUeV)
		return makeProblem("pd_zeeman", kp,
			fmt.Sprintf(`Um termo hidrogenoide tem número quântico orbital $l = %d$, spin $s = 1/2$ e momento angular total $j = %d/2$ em um campo magnético fraco $B = %d\,\text{mT}$. Com número quântico magnético $m_j = %d/2$, calcule a magnitude do deslocamento Zeeman $|g_J\mu_B B m_j|$ em micro-elétron-volts usando a fórmula de Landé. Arredonde para 2 casas decimais.`, l, jTwo, b, m2),
			ans,
			fmt.Sprintf(`O fator de Landé é $g_J = 1 + [j(j+1)+s(s+1)-l(l+1)]/[2j(j+1)] = %s$. Então $|\Delta E_Z| = |g_J \mu_B (%s\,\text{T})(%s)| = %s\,\mu\text{eV}$.`, fmt2(gJ), fmt2(float64(b)*1e-3), fmt2(float64(m2)/2.0), ans),
			physicsMeta{
				unit: "ueV", dimension: "M L^2 T^-2",
				signConvention: "magnitude do deslocamento Zeeman de campo fraco; o deslocamento com sinal carrega o sinal de g_J m_j",
				coordinates:    "base de momento angular acoplado |l,s,j,mj> com campo ao longo de z",
				modelValidity:  "efeito Zeeman de campo fraco com acoplamento spin-órbita dominando o campo",
				limitingCase:   "a separação é linear em B e tem 2j+1 subníveis magnéticos",
			},
			map[string]string{"B_mT": strconv.Itoa(b), "l": strconv.Itoa(l), "j2": strconv.Itoa(jTwo), "m2": strconv.Itoa(m2)},
		)
	}
}

func genVariationalPrinciple(kp int) generator.Problem {
	switch kp {
	case 1:
		u := fmtDec(randRange(10, 300), 2)
		uf, _ := strconv.ParseFloat(u, 64)
		ratio := 0.25 * (uf + 1.0/uf)
		ans := fmt2(ratio)
		return makeProblem("var_gaussian", kp,
			fmt.Sprintf(`Para um estado de teste gaussiano de um oscilador harmônico 1D, o quociente de Rayleigh é $E/(\hbar\omega) = \frac{1}{4}(u + 1/u)$ onde $u = \alpha x_0^2$ é o parâmetro de largura adimensional. Avalie este quociente para $u = %s$. Arredonde para 2 casas decimais.`, u),
			ans,
			fmt.Sprintf(`Substitua $u = %s$ em $(u + 1/u)/4$: o termo cinético dá $u/4$ e o termo potencial dá $1/(4u)$, somando $%s$. O mínimo é um meio em $u = 1$.`, u, ans),
			physicsMeta{
				unit: "1 (razão em relação a hbar omega)", dimension: "1",
				signConvention: "razão de energia variacional não negativa limitada inferiormente pela energia exata do estado fundamental 1/2",
				coordinates:    "família de um parâmetro de funções de teste gaussianas normalizadas",
				modelValidity:  "limite superior de Rayleigh-Ritz para o estado fundamental do oscilador harmônico",
				limitingCase:   "o quociente diverge quando u -> 0 ou u -> infinito e atinge 1/2 em u = 1",
			},
			map[string]string{"u": u},
		)
	case 2:
		a := randRange(5, 80)
		b := randRange(10, 300)
		alpha := math.Pow(3.0*float64(b)/float64(a), 0.25)
		ans := fmt2(alpha)
		return makeProblem("var_optimize", kp,
			fmt.Sprintf(`Uma energia de teste variacional tem a forma paramétrica $E(\alpha) = A\alpha + B\alpha^{-3}$ com $A = %d\,\text{meV}$ e $B = %d\,\text{meV}$ para $\alpha > 0$. Calcule o parâmetro de escala ótimo $\alpha^* = (3B/A)^{1/4}$ que minimiza a energia. Arredonde para 2 casas decimais.`, a, b),
			ans,
			fmt.Sprintf(`Derive $E(\alpha)$: $dE/d\alpha = A - 3B\alpha^{-4} = 0$, então $\alpha^* = (3B/A)^{1/4} = [3(%d)/(%d)]^{1/4} = %s$.`, b, a, ans),
			physicsMeta{
				unit: "1 (parâmetro de escala)", dimension: "1",
				signConvention: "escala minimizante positiva para A > 0 e B > 0",
				coordinates:    "família de escala variacional de um parâmetro de estados de teste localizados",
				modelValidity:  "otimização de escala de Rayleigh-Ritz de uma energia de teste quártica ou anarmônica",
				limitingCase:   "a escala ótima cresce como B^(1/4) e diminui conforme A^(1/4) cresce",
			},
			map[string]string{"A_meV": strconv.Itoa(a), "B_meV": strconv.Itoa(b)},
		)
	default:
		h11 := randRange(1, 20)
		h22 := randRange(1, 20)
		h12 := randRange(1, 20)
		lower := 0.5*float64(h11+h22) - math.Sqrt(math.Pow(0.5*float64(h11-h22), 2)+float64(h12*h12))
		ans := fmt2(lower)
		return makeProblem("var_rayleigh", kp,
			fmt.Sprintf(`Uma base ortonormal de Rayleigh-Ritz com duas funções dá a matriz hamiltoniana $H = \begin{pmatrix}%d & %d\\ %d & %d\end{pmatrix}$ em eV. Calcule o menor autovalor de energia variacional em eV. Arredonde para 2 casas decimais.`, h11, h12, h12, h22),
			ans,
			fmt.Sprintf(`O menor autovalor da matriz de Rayleigh-Ritz 2x2 é $(H_{11}+H_{22})/2 - \sqrt{((H_{11}-H_{22})/2)^2 + H_{12}^2}$. Substituindo as entradas obtém-se $%s$ eV, que é um limite superior para a energia exata do estado fundamental.`, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "menor autovalor variacional, um limite superior para a verdadeira energia do estado fundamental",
				coordinates:    "subespaço de teste ortonormal bidimensional com matriz de sobreposição S = I",
				modelValidity:  "método variacional de Rayleigh-Ritz com base finita ortonormal",
				limitingCase:   "o autovalor se aproxima da energia exata do estado fundamental à medida que a base de teste é ampliada",
			},
			map[string]string{"H11_eV": strconv.Itoa(h11), "H22_eV": strconv.Itoa(h22), "H12_eV": strconv.Itoa(h12)},
		)
	}
}

func genWKBApproximation(kp int) generator.Problem {
	switch kp {
	case 1:
		e := randRange(5, 30)
		v1 := randRange(0, e-1)
		v2 := randRange(0, e-1)
		for v1 == v2 {
			v2 = randRange(0, e-1)
		}
		ratio := math.Sqrt(float64(e-v2) / float64(e-v1))
		ans := fmt2(ratio)
		return makeProblem("wkb_amplitude_ratio", kp,
			fmt.Sprintf(`Uma partícula de energia $E = %d\,\text{eV}$ se move em um potencial suave com $V(x_1) = %d\,\text{eV}$ e $V(x_2) = %d\,\text{eV}$. Usando a relação de amplitude WKB $|\psi(x_1)/\psi(x_2)|^2 = p(x_2)/p(x_1)$, calcule esta razão de densidade de probabilidade. Arredonde para 2 casas decimais.`, e, v1, v2),
			ans,
			fmt.Sprintf(`O momento local é $p(x) = \sqrt{2m(E-V(x))}$. Portanto $|\psi(x_1)|^2/|\psi(x_2)|^2 = \sqrt{(E-V_2)/(E-V_1)} = \sqrt{(%d-%d)/(%d-%d)} = %s$.`, e, v2, e, v1, ans),
			physicsMeta{
				unit: "1 (razão de densidade)", dimension: "1",
				signConvention: "razão positiva das densidades de probabilidade WKB em dois pontos da região permitida",
				coordinates:    "potencial 1D de variação lenta com posições x1 e x2 na região classicamente permitida",
				modelValidity:  "aproximação WKB longe dos pontos de retorno, onde p(x) varia lentamente",
				limitingCase:   "a razão é igual à razão inversa dos momentos; é igual a um em um potencial constante",
			},
			map[string]string{"E_eV": strconv.Itoa(e), "V1_eV": strconv.Itoa(v1), "V2_eV": strconv.Itoa(v2)},
		)
	case 2:
		n := randRange(0, 20)
		omega := randRange(1, 20)
		energy := (float64(n) + 0.5) * constHBAR * float64(omega) * 1e14 / constEV
		ans := fmt2(energy)
		return makeProblem("wkb_qho_energy", kp,
			fmt.Sprintf(`Um oscilador harmônico 1D tem frequência angular $\omega = %d \times 10^{14}\,\text{rad/s}$. Usando a condição de quantização WKB de Bohr-Sommerfeld com pontos de retorno suaves, que fornece $E_n = (n + 1/2)\hbar\omega$, calcule a energia para $n = %d$ em eV. Arredonde para 2 casas decimais.`, omega, n),
			ans,
			fmt.Sprintf(`A quantização da ação WKB para dois pontos de retorno suaves fornece $E_n = (n+1/2)\hbar\omega$. Substituindo $n = %d$ e $\omega = %d \times 10^{14}\,\text{rad/s}$ obtém-se $%s$ eV.`, n, omega, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "energia positiva do oscilador com deslocamento de ponto zero de um meio",
				coordinates:    "potencial harmônico 1D com dois pontos de retorno clássicos suaves",
				modelValidity:  "quantização WKB de Bohr-Sommerfeld com fase de Maslov 1/2 para pontos de retorno suaves",
				limitingCase:   "espectro harmônico exato para todo n; o espaçamento entre níveis é hbar omega",
			},
			map[string]string{"n": strconv.Itoa(n), "omega_1e14": strconv.Itoa(omega)},
		)
	default:
		mRatio := randRange(1, 4)
		deltaE := randRange(1, 5)
		slope := randRange(1, 10)
		dEJ := float64(deltaE) * constEV
		fN := float64(slope) * constEV * 1e9
		gamma := (2.0 / 3.0) * math.Sqrt(2.0*float64(mRatio)*constMe*dEJ) * dEJ / (constHBAR * fN)
		exponent := 2.0 * gamma
		ans := fmt2(exponent)
		return makeProblem("wkb_gamow_exponent", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ tunela através de uma barreira triangular cuja energia potencial decresce linearmente com inclinação $F = %d\,\text{eV/nm}$ desde a altura $\Delta E = %d\,\text{eV}$ até a energia da partícula. Calcule o expoente de Gamow $2\gamma$ em $T \approx e^{-2\gamma}$, onde $\gamma = \int \sqrt{2m(V-E)}\,dx/\hbar$. Arredonde para 2 casas decimais.`, mRatio, slope, deltaE),
			ans,
			fmt.Sprintf(`Para uma barreira triangular, a largura do ponto de retorno é $\Delta E/F$ e a integral fornece $\gamma = \frac{2}{3}\sqrt{2m}\,\Delta E^{3/2}/(\hbar F)$. Convertendo $\Delta E = %s$ J e $F = %s$ N obtém-se $\gamma = %s$, logo $2\gamma = %s$.`, fmt2(dEJ), fmt2(fN), fmt2(gamma), ans),
			physicsMeta{
				unit: "1 (expoente adimensional)", dimension: "1",
				signConvention: "expoente de Gamow positivo, de modo que a transmissão exp(-2 gamma) é menor que um",
				coordinates:    "barreira triangular 1D entre o ponto de retorno clássico e a borda da barreira",
				modelValidity:  "tunelamento WKB através de uma barreira de potencial linear suave",
				limitingCase:   "o expoente se anula quando a altura ou a largura da barreira tende a zero e cresce com sqrt(m)",
			},
			map[string]string{"m_ratio": strconv.Itoa(mRatio), "deltaE_eV": strconv.Itoa(deltaE), "F_eVnm": strconv.Itoa(slope)},
		)
	}
}

func genFermiGoldenRule(kp int) generator.Problem {
	switch kp {
	case 1:
		v := randRange(3, 20)
		t := randRange(5, 30)
		amp := (float64(v) * 1e-6) * (float64(t) * 1e-15) / (constHBAR / constEV)
		probPct := 100.0 * amp * amp
		ans := fmt2(probPct)
		return makeProblem("fg_resonant_P", kp,
			fmt.Sprintf(`Um átomo de dois níveis é excitado ressonantemente por uma perturbação constante de elemento de matriz $|V_{fi}| = %d\,\mu\text{eV}$ durante uma duração de pulso $t = %d\,\text{fs}$. Calcule a probabilidade de transição ressonante de primeira ordem $P = |V_{fi}|^2 t^2/\hbar^2$ como porcentagem. Arredonde para 2 casas decimais.`, v, t),
			ans,
			fmt.Sprintf(`A área de pulso adimensional é $V_{fi}t/\hbar = %s$. Elevando ao quadrado e convertendo para porcentagem obtém-se $P = %s$ por cento, o que está no regime perturbativo de pulso curto.`, fmt2(amp), ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "probabilidade de transição não negativa no regime de acoplamento fraco de primeira ordem",
				coordinates:    "sistema de dois níveis com pulso de excitação ressonante de duração t",
				modelValidity:  "teoria de perturbação dependente do tempo de primeira ordem com V t << hbar",
				limitingCase:   "P escala como t^2 em tempos curtos e como |V|^2 em duração fixa",
			},
			map[string]string{"V_ueV": strconv.Itoa(v), "t_fs": strconv.Itoa(t)},
		)
	case 2:
		v := randRange(1, 50)
		rho := randRange(1, 100)
		hbarEV := constHBAR / constEV
		rate1e6 := (2.0 * math.Pi / hbarEV) * math.Pow(float64(v)*1e-6, 2) * float64(rho) * 1e-6
		ans := fmt2(rate1e6)
		return makeProblem("fg_rate", kp,
			fmt.Sprintf(`A regra de ouro de Fermi fornece $W = (2\pi/\hbar)|V_{fi}|^2\rho(E_f)$. Uma transição tem elemento de matriz $|V_{fi}| = %d\,\mu\text{eV}$ e densidade de estados final $\rho(E_f) = %d\,\text{eV}^{-1}$. Calcule a taxa de transição $W$ em unidades de $10^6\,\text{s}^{-1}$. Arredonde para 2 casas decimais.`, v, rho),
			ans,
			fmt.Sprintf(`Converta $V_{fi} = %d \times 10^{-6}$ eV e use $\hbar = %s$ eV$\cdot$s. Então $W = (2\pi/\hbar)(%s^2)(%d) = %s \times 10^6\,\text{s}^{-1}$.`, v, fmt2(hbarEV), fmt2(float64(v)*1e-6), rho, ans),
			physicsMeta{
				unit: "10^6 s^-1", dimension: "T^-1",
				signConvention: "taxa de transição não negativa por unidade de tempo para o contínuo",
				coordinates:    "estado discreto inicial acoplado a uma densidade contínua de estados finais",
				modelValidity:  "Regra de ouro de Fermi para acoplamento fraco constante a um contínuo denso",
				limitingCase:   "a taxa se anula quando V ou a densidade de estados tende a 0 e escala como |V|^2 rho",
			},
			map[string]string{"V_ueV": strconv.Itoa(v), "rho_per_eV": strconv.Itoa(rho)},
		)
	default:
		w1 := randRange(1, 100)
		w2 := randRange(1, 100)
		branch := 100.0 * float64(w1) / float64(w1+w2)
		ans := fmt2(branch)
		return makeProblem("fg_branching", kp,
			fmt.Sprintf(`Um estado excitado decai por dois canais com taxas parciais $W_1 = %d \times 10^6\,\text{s}^{-1}$ e $W_2 = %d \times 10^6\,\text{s}^{-1}$. Calcule a razão de ramificação $W_1/(W_1+W_2)$ em porcentagem. Arredonde para 2 casas decimais.`, w1, w2),
			ans,
			fmt.Sprintf(`A taxa de decaimento total é $W_{\text{tot}} = (%d + %d) \times 10^6\,\text{s}^{-1}$. A razão de ramificação para o canal 1 é $100 \times %d/(%d+%d) = %s$ por cento.`, w1, w2, w1, w1, w2, ans),
			physicsMeta{
				unit: "percent", dimension: "1",
				signConvention: "fração de ramificação não negativa para o canal 1 limitada a 100 por cento",
				coordinates:    "soma dos canais de decaimento concorrentes a partir de um estado excitado",
				modelValidity:  "canais de decaimento estatísticos independentes com taxa total igual à soma",
				limitingCase:   "a ramificação tende a 0 ou 100 por cento quando um canal domina",
			},
			map[string]string{"W1_1e6": strconv.Itoa(w1), "W2_1e6": strconv.Itoa(w2)},
		)
	}
}

func corrSinglet(x, y float64) float64 {
	return -math.Cos(deg2rad(x - y))
}

func genEntanglementBell(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(0, 5)
		b := randRange(0, 5)
		c := randRange(0, 5)
		d := randRange(0, 5)
		for a*a+b*b+c*c+d*d == 0 {
			a = randRange(0, 5)
		}
		conc := 2.0 * math.Abs(float64(a*d-b*c)) / float64(a*a+b*b+c*c+d*d)
		ans := fmt2(conc)
		return makeProblem("ent_concurrence", kp,
			fmt.Sprintf(`Um estado puro de dois qubits tem amplitudes não normalizadas $|\psi\rangle = %d|00\rangle + %d|01\rangle + %d|10\rangle + %d|11\rangle$. Calcule sua concorrência $C = 2|c_{00}c_{11} - c_{01}c_{10}|/(|c_{00}|^2+|c_{01}|^2+|c_{10}|^2+|c_{11}|^2)$. Arredonde para 2 casas decimais.`, a, b, c, d),
			ans,
			fmt.Sprintf(`O determinante da matriz de coeficientes é $c_{00}c_{11}-c_{01}c_{10} = (%d)(%d)-(%d)(%d) = %d$. A norma ao quadrado é $%d$, então $C = %s$. Concorrência zero significa separabilidade e um significa emaranhamento máximo.`, a, d, b, c, a*d-b*c, a*a+b*b+c*c+d*d, ans),
			physicsMeta{
				unit: "1 (concorrência)", dimension: "1",
				signConvention: "concorrência não negativa entre 0 para estados produto e 1 para estados de Bell",
				coordinates:    "base computacional de dois qubits {|00>, |01>, |10>, |11>}",
				modelValidity:  "emaranhamento puro de dois qubits caracterizado pela concorrência",
				limitingCase:   "a concorrência se anula quando o determinante dos coeficientes é zero",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)},
		)
	case 2:
		theta := randRange(1, 179)
		corr := corrSinglet(float64(theta), 0)
		ans := fmt2(corr)
		return makeProblem("ent_singlet_corr", kp,
			fmt.Sprintf(`Dois observadores compartilham um estado singleto de spin meio e medem ao longo de eixos separados por um ângulo $\theta = %d^\circ$. Calcule a correlação de spin do singleto $E(\theta) = -\cos\theta$. Arredonde para 2 casas decimais.`, theta),
			ans,
			fmt.Sprintf(`Para o singleto, resultados opostos são perfeitos quando os eixos se alinham e a correlação é $E(\theta) = -\cos(%d^\circ) = %s$. A probabilidade de resultados opostos é $\cos^2(\theta/2)$.`, theta, ans),
			physicsMeta{
				unit: "1 (correlação)", dimension: "1",
				signConvention: "correlação negativa em ângulo zero refletindo resultados do singleto anti-alinhados",
				coordinates:    "dois eixos de analisador coplanares separados por um ângulo teta na esfera de Bloch",
				modelValidity:  "correlação do estado singleto de spin meio no estado de Bell singleto",
				limitingCase:   "a correlação é -1 em teta = 0 e +1 em teta = 180 graus",
			},
			map[string]string{"theta_deg": strconv.Itoa(theta)},
		)
	default:
		a := randRange(10, 170)
		ap := randRange(10, 170)
		b := randRange(10, 170)
		bp := randRange(10, 170)
		s := corrSinglet(float64(a), float64(b)) - corrSinglet(float64(a), float64(bp)) + corrSinglet(float64(ap), float64(b)) + corrSinglet(float64(ap), float64(bp))
		ans := fmt2(s)
		return makeProblem("ent_chsh", kp,
			fmt.Sprintf(`Um par de Bell singleto é medido com ângulos de analisador coplanares $a = %d^\circ$, $a' = %d^\circ$, $b = %d^\circ$ e $b' = %d^\circ$. Usando $E(x,y) = -\cos(x-y)$, calcule a combinação CHSH $S = E(a,b) - E(a,b') + E(a',b) + E(a',b')$. Arredonde para 2 casas decimais.`, a, ap, b, bp),
			ans,
			fmt.Sprintf(`Avalie as quatro correlações do singleto com $E(x,y) = -\cos(x-y)$: $S = E(%d,%d) - E(%d,%d) + E(%d,%d) + E(%d,%d) = %s$. Variáveis ocultas locais obedecem $|S| \le 2$, enquanto a mecânica quântica atinge $2\sqrt{2}$.`, a, b, a, bp, ap, b, ap, bp, ans),
			physicsMeta{
				unit: "1 (parâmetro CHSH)", dimension: "1",
				signConvention: "combinação CHSH com sinal; a violação exige |S| > 2",
				coordinates:    "quatro ângulos de analisador coplanares no equador da esfera de Bloch",
				modelValidity:  "desigualdade de Bell CHSH para correlações do singleto de spin meio medidas ao longo de eixos coplanares",
				limitingCase:   "máximo quântico |S| = 2 sqrt(2) nos ângulos de Tsirelson; o limite local é 2",
			},
			map[string]string{"a_deg": strconv.Itoa(a), "ap_deg": strconv.Itoa(ap), "b_deg": strconv.Itoa(b), "bp_deg": strconv.Itoa(bp)},
		)
	}
}
