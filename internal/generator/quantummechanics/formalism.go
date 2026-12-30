package quantummechanics

import (
	"fmt"
	"math"
	"strconv"

	"github.com/chuma-beep/mathua/internal/generator"
)

func formalismConcepts() []qmGen {
	return []qmGen{
		{id: "qm.form.dirac_braket", label: "Espaço de Hilbert e notação bra-ket de Dirac", gen: genDiracBraKet},
		{id: "qm.form.hermitian_observables", label: "Operadores hermitianos e medição espectral", gen: genHermitianObservables},
		{id: "qm.form.commutators_uncertainty", label: "Comutadores e incerteza generalizada", gen: genCommutatorsUncertainty},
		{id: "qm.form.time_evolution", label: "Evolução temporal unitária e representação de Heisenberg", gen: genTimeEvolution},
		{id: "qm.form.orbital_angmom", label: "Álgebra do momento angular orbital", gen: genOrbitalAngMom},
		{id: "qm.form.spherical_harmonics", label: "Harmônicos esféricos e funções de onda angulares", gen: genSphericalHarmonics},
		{id: "qm.form.central_potentials", label: "Equação de Schrödinger radial em potenciais centrais", gen: genCentralPotentials},
		{id: "qm.form.hydrogen_spectrum", label: "Espectro de energia e degenerescência do átomo de hidrogênio", gen: genHydrogenSpectrum},
		{id: "qm.form.hydrogen_wavefunctions", label: "Funções de onda radiais do hidrogênio e nós orbitais", gen: genHydrogenWavefunctions},
		{id: "qm.form.landau_levels", label: "Partícula carregada em campo magnético e níveis de Landau", gen: genLandauLevels},
	}
}

func genDiracBraKet(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(1, 20)
		b := randRange(1, 20)
		normSq := a*a + b*b
		ans := strconv.Itoa(normSq)
		return makeProblem("bra_norm2", kp,
			fmt.Sprintf(`Um vetor de estado é $|\psi\rangle = %d|1\rangle + i\,%d|2\rangle$ em uma base ortonormal. Calcule sua norma ao quadrado $\langle\psi|\psi\rangle$. Insira um número inteiro.`, a, b),
			ans,
			fmt.Sprintf(`O bra dual é $\langle\psi| = %d\langle1| - i\,%d\langle2|$. A ortonormalidade deixa $\langle\psi|\psi\rangle = %d^2 + %d^2 = %s$.`, a, b, a, b, ans),
			physicsMeta{
				unit: "1 (norma ao quadrado)", dimension: "1",
				signConvention: "norma hermitiana positiva com coeficientes bra conjugados",
				coordinates:    "espaço de Hilbert complexo bidimensional com base ortonormal {|1>, |2>}",
				modelValidity:  "espaço com produto interno complexo de dimensão finita com notação de Dirac",
				limitingCase:   "a norma se anula apenas para o vetor nulo; a fase global não a altera",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)},
		)
	case 2:
		a := randRange(1, 10)
		b := randRange(1, 10)
		c := randRange(1, 10)
		d := randRange(1, 10)
		inner := a*c + b*d
		ans := strconv.Itoa(inner)
		return makeProblem("bra_inner", kp,
			fmt.Sprintf(`Em uma base ortonormal, dois kets reais são $|\psi\rangle = %d|1\rangle + %d|2\rangle$ e $|\phi\rangle = %d|1\rangle + %d|2\rangle$. Calcule o produto interno $\langle\phi|\psi\rangle$. Insira um número inteiro.`, a, b, c, d),
			ans,
			fmt.Sprintf(`Usando a ortonormalidade, $\langle\phi|\psi\rangle = (%d)(%d) + (%d)(%d) = %s$. Como todos os coeficientes são reais, o produto interno é real e simétrico.`, c, a, d, b, ans),
			physicsMeta{
				unit: "1 (produto interno)", dimension: "1",
				signConvention: "conjugado-linear no primeiro argumento e linear no segundo argumento",
				coordinates:    "subespaço real bidimensional de uma base de Hilbert ortonormal",
				modelValidity:  "produto interno hermitiano de dimensão finita com componentes reais",
				limitingCase:   "o produto interno é zero para kets ortogonais e igual à norma ao quadrado para kets iguais",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b), "c": strconv.Itoa(c), "d": strconv.Itoa(d)},
		)
	default:
		a := randRange(1, 12)
		b := randRange(1, 12)
		prob := float64(a*a) / float64(a*a+b*b)
		ans := fmt2(prob)
		return makeProblem("bra_proj", kp,
			fmt.Sprintf(`Um estado não normalizado é $|\psi\rangle = %d|1\rangle + %d|2\rangle$ em uma base ortonormal. Calcule a probabilidade de Born de projetar sobre $|1\rangle$, ou seja, $|c_1|^2/(|c_1|^2 + |c_2|^2)$. Arredonde para 2 casas decimais.`, a, b),
			ans,
			fmt.Sprintf(`Normalize por $N = %d^2 + %d^2 = %d$. A probabilidade de projeção é $|c_1|^2/N = %d/%d = %s$.`, a, b, a*a+b*b, a*a, a*a+b*b, ans),
			physicsMeta{
				unit: "1 (probabilidade)", dimension: "1",
				signConvention: "probabilidade de projeção não negativa limitada por um",
				coordinates:    "base ortonormal bidimensional com projetor de posto um |1><1|",
				modelValidity:  "regra de Born e completude para um estado normalizado de dimensão finita",
				limitingCase:   "a probabilidade tende a um quando o segundo coeficiente se anula",
			},
			map[string]string{"a": strconv.Itoa(a), "b": strconv.Itoa(b)},
		)
	}
}

func genHermitianObservables(kp int) generator.Problem {
	switch kp {
	case 1:
		a := randRange(1, 20)
		b := randRange(1, 20)
		d := randRange(1, 20)
		lower := 0.5*float64(a+d) - math.Sqrt(math.Pow(0.5*float64(a-d), 2)+float64(b*b))
		ans := fmt2(lower)
		return makeProblem("herm_eigen", kp,
			fmt.Sprintf(`Um observável de dois níveis é representado em eV pela matriz hermitiana $A = \begin{pmatrix}%d & %d\\ %d & %d\end{pmatrix}$. Calcule seu autovalor inferior em eV. Arredonde para 2 casas decimais.`, a, b, b, d),
			ans,
			fmt.Sprintf(`Para uma matriz simétrica real 2x2, os autovalores são $(a+d)/2 \pm \sqrt{((a-d)/2)^2 + b^2}$. Aqui o autovalor inferior é $\frac{%d+%d}{2} - \sqrt{\frac{(%d-%d)^2}{4} + %d^2} = %s$ eV.`, a, d, a, d, b, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "autovalor real inferior de um observável hermitiano; a ordem dos autovalores é algébrica",
				coordinates:    "espaço de Hilbert bidimensional com base de matrizes hermitianas",
				modelValidity:  "observável hermitiano de dimensão finita com espectro real",
				limitingCase:   "os autovalores coincidem quando (a-d)^2/4 + b^2 = 0; o elemento fora da diagonal b quebra a degenerescência",
			},
			map[string]string{"a_eV": strconv.Itoa(a), "b_eV": strconv.Itoa(b), "d_eV": strconv.Itoa(d)},
		)
	case 2:
		a := randRange(1, 20)
		d := randRange(1, 20)
		c1 := randRange(1, 8)
		c2 := randRange(1, 8)
		avg := float64(a*c1*c1+d*c2*c2) / float64(c1*c1+c2*c2)
		ans := fmt2(avg)
		return makeProblem("herm_expect", kp,
			fmt.Sprintf(`Um observável tem elementos de matriz diagonais $A_{11} = %d\,\text{eV}$ e $A_{22} = %d\,\text{eV}$ em uma base ortonormal. Um estado é proporcional a $%d|1\rangle + %d|2\rangle$. Calcule o valor esperado $\langle A\rangle$ em eV. Arredonde para 2 casas decimais.`, a, d, c1, c2),
			ans,
			fmt.Sprintf(`Com normalização $N = %d^2 + %d^2 = %d$, o valor esperado é $\langle A\rangle = (%d \cdot %d + %d \cdot %d)/%d = %s$ eV.`, c1, c2, c1*c1+c2*c2, a, c1*c1, d, c2*c2, c1*c1+c2*c2, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "valor esperado real ponderado pelas probabilidades de Born",
				coordinates:    "base ortonormal de dois níveis com observável diagonal",
				modelValidity:  "decomposição espectral de um observável hermitiano em um estado normalizado",
				limitingCase:   "o valor esperado é igual a um autovalor quando o estado é um autovetor",
			},
			map[string]string{"a_eV": strconv.Itoa(a), "d_eV": strconv.Itoa(d), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)},
		)
	default:
		a1 := randRange(1, 10)
		a2 := randRange(11, 25)
		c1 := randRange(1, 8)
		c2 := randRange(1, 8)
		variance := math.Pow(float64(a1-a2), 2) * float64(c1*c1*c2*c2) / math.Pow(float64(c1*c1+c2*c2), 2)
		ans := fmt2(variance)
		return makeProblem("herm_variance", kp,
			fmt.Sprintf(`Um observável tem autovalores %d eV e %d eV. Em uma base ortonormal de autovetores, um estado é proporcional a $%d|1\rangle + %d|2\rangle$. Calcule a variância da medida $\sigma_A^2$ em $\text{eV}^2$. Arredonde para 2 casas decimais.`, a1, a2, c1, c2),
			ans,
			fmt.Sprintf(`As probabilidades dos resultados são $p_1 = %d/%d$ e $p_2 = %d/%d$. Para dois resultados, a variância é $p_1p_2(a_1-a_2)^2 = %s\,\text{eV}^2$.`, c1*c1, c1*c1+c2*c2, c2*c2, c1*c1+c2*c2, ans),
			physicsMeta{
				unit: "eV^2", dimension: "M^2 L^4 T^-4",
				signConvention: "variância não negativa de um observável hermitiano em um estado puro",
				coordinates:    "autoespaço bidimensional com projetores sobre os resultados 1 e 2",
				modelValidity:  "estatística de Born para uma medida projetiva de dois resultados",
				limitingCase:   "a variância se anula quando o estado é um autoestado do observável",
			},
			map[string]string{"a1_eV": strconv.Itoa(a1), "a2_eV": strconv.Itoa(a2), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)},
		)
	}
}

func genCommutatorsUncertainty(kp int) generator.Problem {
	switch kp {
	case 1:
		x0 := randRange(1, 50)
		mag := 2.0 * constHBAR * float64(x0) * 1e-9 * 1e43
		ans := fmt2(mag)
		return makeProblem("comm_x2p", kp,
			fmt.Sprintf(`Usando o comutador canônico $[x,p] = i\hbar$, vale a identidade $[x^2,p] = 2i\hbar x$. Para um estado com $\langle x\rangle = %d\,\text{nm}$, calcule o módulo $|\langle[x^2,p]\rangle|$ em unidades de $10^{-43}\,\text{J}\cdot\text{s}\cdot\text{m}$. Arredonde para 2 casas decimais.`, x0),
			ans,
			fmt.Sprintf(`O módulo é $2\hbar|\langle x\rangle|$. Com $\langle x\rangle = %d \times 10^{-9}$ m e $\hbar = %s$ J$\cdot$s, isso é igual a $%s \times 10^{-43}$ J$\cdot$s$\cdot$m.`, x0, fmt2(constHBAR), ans),
			physicsMeta{
				unit: "10^-43 J s m", dimension: "M L^3 T^-1",
				signConvention: "módulo positivo do valor esperado do comutador",
				coordinates:    "coordenada canônica x e momento p em 1D",
				modelValidity:  "relação de comutação canônica com x e p autoadjuntos em estados de Schwartz",
				limitingCase:   "o comutador se anula para estados localizados em x = 0 ou com <x> nulo",
			},
			map[string]string{"x0_nm": strconv.Itoa(x0)},
		)
	case 2:
		p := randRange(1, 20)
		mRatio := randRange(1, 4)
		v := (float64(p) * 1e-24) / (float64(mRatio) * constMe) / 1e5
		ans := fmt2(v)
		return makeProblem("comm_velocity", kp,
			fmt.Sprintf(`Para um hamiltoniano 1D $H = p^2/(2m) + V(x)$, o comutador $[H,x] = -i\hbar p/m$ dá $d\langle x\rangle/dt = \langle p\rangle/m$. Uma partícula de massa $m = %d\,m_e$ tem $\langle p\rangle = %d \times 10^{-24}\,\text{kg}\cdot\text{m/s}$. Calcule $|d\langle x\rangle/dt|$ em unidades de $10^5\,\text{m/s}$. Arredonde para 2 casas decimais.`, mRatio, p),
			ans,
			fmt.Sprintf(`Calcule $\langle p\rangle/m = (%d \times 10^{-24})/(%d \times %s)$ kg m/s dividido por kg. Convertendo para $10^5$ m/s, obtém-se $%s$.`, p, mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "10^5 m/s", dimension: "L T^-1",
				signConvention: "módulo positivo da velocidade a partir da convenção de sinal de [H,x] = -i hbar p/m",
				coordinates:    "coordenada x em 1D com momento p como gerador de translações",
				modelValidity:  "relação de Ehrenfest para um potencial real e um pacote de onda normalizável",
				limitingCase:   "a velocidade se anula quando o momento médio é zero; o momento é conservado no movimento livre",
			},
			map[string]string{"p_1e24": strconv.Itoa(p), "m_ratio": strconv.Itoa(mRatio)},
		)
	default:
		l := randRange(1, 6)
		m := randNonZero(-l, l)
		bound := float64(absInt(m)) / 2.0
		ans := fmt2(bound)
		return makeProblem("comm_robertson", kp,
			fmt.Sprintf(`Um autoestado de momento angular é $|l=%d, m=%d\rangle$. Para a desigualdade de Robertson $\sigma_{L_x}\sigma_{L_y} \ge (\hbar/2)|\langle L_z\rangle|$, calcule o limite inferior adimensional em unidades de $\hbar^2$. Arredonde para 2 casas decimais.`, l, m),
			ans,
			fmt.Sprintf(`Aqui $\langle L_z\rangle = %d\hbar$, então o limite é $(\hbar/2)|%d\hbar| = %s\,\hbar^2$. Assim, $\sigma_{L_x}\sigma_{L_y} \ge %s\,\hbar^2$.`, m, m, ans, ans),
			physicsMeta{
				unit: "hbar^2", dimension: "M^2 L^4 T^-2",
				signConvention: "limite inferior não negativo a partir do valor absoluto de m",
				coordinates:    "base de autoestados de momento angular esférico |l,m>",
				modelValidity:  "relação de incerteza de Robertson a partir de [Lx,Ly] = i hbar Lz",
				limitingCase:   "o limite se anula para m = 0, onde <Lz> é zero",
			},
			map[string]string{"l": strconv.Itoa(l), "m": strconv.Itoa(m)},
		)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func genTimeEvolution(kp int) generator.Problem {
	switch kp {
	case 1:
		dE := randRange(1, 500)
		tPs := 2.0 * math.Pi * (constHBAR / constEV) / (float64(dE) * 1e-3) * 1e12
		ans := fmt2(tPs)
		return makeProblem("te_revival", kp,
			fmt.Sprintf(`Um sistema de dois níveis tem um desdobramento de energia $\Delta E = %d\,\text{meV}$. Calcule o tempo completo de revival da fase relativa, $T = 2\pi\hbar/\Delta E$, em ps. Arredonde para 2 casas decimais.`, dE),
			ans,
			fmt.Sprintf(`Use $\hbar = %s$ eV$\cdot$s e $\Delta E = %d \times 10^{-3}$ eV. Então $T = 2\pi\hbar/\Delta E = %s$ ps.`, fmt2(constHBAR/constEV), dE, ans),
			physicsMeta{
				unit: "ps", dimension: "T",
				signConvention: "período positivo para um revival completo de fase de 2pi",
				coordinates:    "fase relativa entre dois autoestados de energia",
				modelValidity:  "evolução unitária de dois níveis sob um hamiltoniano independente do tempo",
				limitingCase:   "o tempo de revival diverge quando o desdobramento -> 0 e encurta conforme o desdobramento cresce",
			},
			map[string]string{"deltaE_meV": strconv.Itoa(dE)},
		)
	case 2:
		p := randRange(1, 10)
		mRatio := randRange(1, 4)
		t := randRange(1, 50)
		dx := (float64(p) * 1e-24 / (float64(mRatio) * constMe)) * float64(t) * 1e-15 * 1e9
		ans := fmt2(dx)
		return makeProblem("te_heisenberg_disp", kp,
			fmt.Sprintf(`Na representação de Heisenberg, uma partícula livre satisfaz $x_H(t) = x_0 + (p_0/m)t$. Uma partícula de massa $m = %d\,m_e$ tem $p_0 = %d \times 10^{-24}\,\text{kg}\cdot\text{m/s}$. Calcule seu deslocamento $(p_0/m)t$ após $t = %d\,\text{fs}$ em nm. Arredonde para 2 casas decimais.`, mRatio, p, t),
			ans,
			fmt.Sprintf(`O deslocamento é $p_0 t/m$. Substituindo $p_0 = %d \times 10^{-24}$ kg$\cdot$m/s, $m = %d \times %s$ kg e $t = %s$ s, obtém-se $%s$ nm.`, p, mRatio, fmt2(constMe), fmt2(float64(t)*1e-15), ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "deslocamento positivo ao longo da direção do momento inicial positivo",
				coordinates:    "coordenada x de partícula livre 1D na representação de Heisenberg",
				modelValidity:  "evolução do operador de Heisenberg de partícula livre sem força externa",
				limitingCase:   "o deslocamento cresce linearmente com o tempo e se anula em t = 0",
			},
			map[string]string{"p_1e24": strconv.Itoa(p), "m_ratio": strconv.Itoa(mRatio), "t_fs": strconv.Itoa(t)},
		)
	default:
		b := randRange(10, 200)
		t := randRange(1, 100)
		phase := constQE * (float64(b) * 1e-3) / constMe * (float64(t) * 1e-9)
		sx := math.Cos(phase)
		ans := fmt2(sx)
		return makeProblem("te_larmor", kp,
			fmt.Sprintf(`Um spin de elétron parte do estado $+x$ e precessa em torno de um campo magnético uniforme $B = %d\,\text{mT}$ com frequência de Larmor $\omega_L = g\mu_B B/\hbar = eB/m_e$ para $g = 2$. Após $t = %d\,\text{ns}$, calcule $\langle S_x(t)\rangle/(\hbar/2) = \cos(\omega_L t)$. Arredonde para 2 casas decimais.`, b, t),
			ans,
			fmt.Sprintf(`Calcule $\omega_L t = (e/m_e)Bt = %s$ rad para $B = %s$ T e $t = %s$ s. Então $\langle S_x\rangle/(\hbar/2) = \cos(%s) = %s$.`, fmt2(phase), fmt2(float64(b)*1e-3), fmt2(float64(t)*1e-9), fmt2(phase), ans),
			physicsMeta{
				unit: "1 (razão em relação a hbar/2)", dimension: "1",
				signConvention: "positivo ao longo de +x; a precessão gira o spin no plano xy em torno de B ao longo de z",
				coordinates:    "vetor de spin no plano xy com campo magnético estático ao longo de z",
				modelValidity:  "precessão de Larmor de spin meio com g = 2 e campo B uniforme estático",
				limitingCase:   "a razão oscila entre +1 e -1 com período 2pi/omega_L",
			},
			map[string]string{"B_mT": strconv.Itoa(b), "t_ns": strconv.Itoa(t)},
		)
	}
}

func genOrbitalAngMom(kp int) generator.Problem {
	switch kp {
	case 1:
		l := randRange(1, 6)
		m1 := randRange(-l, l)
		m2 := randRange(-l, l)
		for m1 == m2 {
			m2 = randRange(-l, l)
		}
		lz := float64(m1+m2) / 2.0
		ans := fmt2(lz)
		return makeProblem("oa_lz_expect", kp,
			fmt.Sprintf(`Um estado orbital é a superposição igual $(|l=%d, m_1=%d\rangle + |l=%d, m_2=%d\rangle)/\sqrt{2}$. Calcule o valor esperado $\langle L_z\rangle$ em unidades de $\hbar$. Arredonde para 2 casas decimais.`, l, m1, l, m2),
			ans,
			fmt.Sprintf(`Cada auto-ket tem autovalor de $L_z$ igual a $m\hbar$. Os pesos iguais dão $\langle L_z\rangle/\hbar = (m_1+m_2)/2 = (%d + %d)/2 = %s$.`, m1, m2, ans),
			physicsMeta{
				unit: "hbar", dimension: "M L^2 T^-1",
				signConvention: "momento angular positivo em relação a +z para m positivo",
				coordinates:    "base de autoestados de momento angular esférico |l,m> na esfera",
				modelValidity:  "superposição linear de autoestados de momento angular orbital com mesmo l",
				limitingCase:   "o valor esperado se reduz a um único m quando um coeficiente domina",
			},
			map[string]string{"l": strconv.Itoa(l), "m1": strconv.Itoa(m1), "m2": strconv.Itoa(m2)},
		)
	case 2:
		l := randRange(1, 8)
		m := randRange(-l, l-1)
		coeff := math.Sqrt(float64(l*(l+1) - m*(m+1)))
		ans := fmt2(coeff)
		return makeProblem("oa_ladder_coeff", kp,
			fmt.Sprintf(`Para o autoestado de momento angular $|l=%d, m=%d\rangle$, calcule o coeficiente de escada $c_+ = \sqrt{l(l+1)-m(m+1)}$ em $L_+|l,m\rangle = c_+\hbar|l,m+1\rangle$. Arredonde para 2 casas decimais.`, l, m),
			ans,
			fmt.Sprintf(`Substitua $l = %d$ e $m = %d$: $c_+ = \sqrt{%d(%d) - %d(%d)}$. Avaliando o radical, obtém-se $c_+ = %s$.`, l, m, l, l+1, m, m+1, ans),
			physicsMeta{
				unit: "hbar", dimension: "M L^2 T^-1",
				signConvention: "coeficiente real positivo da escada de subida para m abaixo de l",
				coordinates:    "base de autoestados de momento angular esférico |l,m>",
				modelValidity:  "álgebra de escada do momento angular com L_+ = L_x + iL_y",
				limitingCase:   "o coeficiente se anula no estado superior m = l; cresce próximo do meio do multipleto",
			},
			map[string]string{"l": strconv.Itoa(l), "m": strconv.Itoa(m)},
		)
	default:
		l := randRange(1, 8)
		m := randRange(0, l)
		angle := rad2deg(math.Acos(float64(m) / math.Sqrt(float64(l*(l+1)))))
		ans := fmt2(angle)
		return makeProblem("oa_cone_angle", kp,
			fmt.Sprintf(`Para um autoestado de momento angular $|l=%d, m=%d\rangle$, calcule o ângulo mínimo do cone polar $\theta = \arccos[m/\sqrt{l(l+1)}]$ entre o vetor de momento angular e o eixo z em graus. Arredonde para 2 casas decimais.`, l, m),
			ans,
			fmt.Sprintf(`O cosseno é $m/\sqrt{l(l+1)} = %d/\sqrt{%d} = %s$. Tomando o arco cosseno, obtém-se $\theta = %s^\circ$.`, m, l*(l+1), fmt2(float64(m)/math.Sqrt(float64(l*(l+1)))), ans),
			physicsMeta{
				unit: "deg", dimension: "1 (ângulo)",
				signConvention: "ângulo polar a partir de +z para número quântico magnético m não negativo",
				coordinates:    "ângulo polar esférico no cone de momento angular",
				modelValidity:  "imagem vetorial semiclássica do cone para um autoestado |l,m>",
				limitingCase:   "o ângulo é 90 graus em m = 0 e se aproxima de um ângulo pequeno para estados esticados de l grande",
			},
			map[string]string{"l": strconv.Itoa(l), "m": strconv.Itoa(m)},
		)
	}
}

func genSphericalHarmonics(kp int) generator.Problem {
	switch kp {
	case 1:
		l1 := randRange(1, 4)
		l2 := l1 + randRange(1, 3)
		c1 := randRange(1, 5)
		c2 := randRange(1, 5)
		avg := float64(c1*c1*l1*(l1+1)+c2*c2*l2*(l2+1)) / float64(c1*c1+c2*c2)
		ans := fmt2(avg)
		return makeProblem("sh_l2_expect", kp,
			fmt.Sprintf(`Um estado angular é proporcional a $%d\,Y_{%d}^{0}(\theta,\phi) + %d\,Y_{%d}^{0}(\theta,\phi)$. Usando a ortonormalidade dos harmônicos esféricos, calcule o valor esperado $\langle L^2\rangle/\hbar^2$. Arredonde para 2 casas decimais.`, c1, l1, c2, l2),
			ans,
			fmt.Sprintf(`Normalize por $N = %d^2 + %d^2 = %d$. Os autovalores de $L^2$ são $\hbar^2 l(l+1)$, então $\langle L^2\rangle/\hbar^2 = (%d \cdot %d + %d \cdot %d)/%d = %s$.`, c1, c2, c1*c1+c2*c2, c1*c1, l1*(l1+1), c2*c2, l2*(l2+1), c1*c1+c2*c2, ans),
			physicsMeta{
				unit: "1 (razão em relação a hbar^2)", dimension: "1",
				signConvention: "valor esperado positivo a partir de pesos l(l+1) não negativos",
				coordinates:    "coordenadas esféricas theta e phi na esfera unitária",
				modelValidity:  "expansão ortonormal em harmônicos esféricos com m azimutal fixo = 0",
				limitingCase:   "o valor esperado é igual a l1(l1+1) quando o primeiro coeficiente domina",
			},
			map[string]string{"l1": strconv.Itoa(l1), "l2": strconv.Itoa(l2), "c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)},
		)
	case 2:
		l := randRange(1, 10)
		m := randRange(-l, l)
		nodes := l - absInt(m)
		ans := strconv.Itoa(nodes)
		return makeProblem("sh_polar_nodes", kp,
			fmt.Sprintf(`Um harmônico esférico $Y_l^m(\theta,\phi)$ tem $l = %d$ e $m = %d$. Calcule o número de nós angulares cônicos polares $l - |m|$. Insira um número inteiro.`, l, m),
			ans,
			fmt.Sprintf(`A função angular tem $|m|$ nós planares azimutais e $l - |m|$ nós polares. Aqui $%d - |%d| = %s$.`, l, m, ans),
			physicsMeta{
				unit: "1 (contagem de nós)", dimension: "1",
				signConvention: "contagem inteira não negativa de cones nodais polares a partir da dependência em theta",
				coordinates:    "coordenadas angulares esféricas theta e phi em S^2",
				modelValidity:  "estrutura de Legendre associada dos harmônicos esféricos com |m| <= l",
				limitingCase:   "perfil polar sem nós para estados esticados com |m| = l; l nós polares em m = 0",
			},
			map[string]string{"l": strconv.Itoa(l), "m": strconv.Itoa(m)},
		)
	default:
		c1 := randRange(1, 10)
		c2 := randRange(1, 10)
		prob := float64(c1*c1) / float64(c1*c1+c2*c2)
		ans := fmt2(prob)
		return makeProblem("sh_prob_l1", kp,
			fmt.Sprintf(`Um estado angular normalizado é construído a partir de uma combinação ortonormal proporcional a $%d\,Y_1^0 + %d\,Y_2^0$. Calcule a probabilidade de medir o número quântico de momento angular orbital $l = 1$. Arredonde para 2 casas decimais.`, c1, c2),
			ans,
			fmt.Sprintf(`A ortonormalidade torna as amplitudes ao quadrado aditivas: $P(l=1) = %d^2/(%d^2 + %d^2) = %s$.`, c1, c1, c2, ans),
			physicsMeta{
				unit: "1 (probabilidade)", dimension: "1",
				signConvention: "probabilidade de Born não negativa para o subespaço l = 1",
				coordinates:    "base ortonormal de harmônicos esféricos em S^2",
				modelValidity:  "regra de Born em uma superposição ortonormal finita de autofunções angulares",
				limitingCase:   "a probabilidade tende a um quando o segundo coeficiente se anula",
			},
			map[string]string{"c1": strconv.Itoa(c1), "c2": strconv.Itoa(c2)},
		)
	}
}

func genCentralPotentials(kp int) generator.Problem {
	switch kp {
	case 1:
		n := randRange(1, 8)
		mRatio := randRange(1, 4)
		aPm := randRange(100, 800)
		energy := wellEnergyEV(float64(n), float64(mRatio), float64(aPm)*1e-12)
		ans := fmt2(energy)
		return makeProblem("cp_sphere_well", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ está confinada em um poço esférico infinito 3D de raio $a = %d\,\text{pm}$ em um estado $l = 0$ com número quântico radial $n = %d$. Usando $u(r) = rR(r)$ com $u(0) = u(a) = 0$, calcule sua energia em eV. Arredonde para 2 casas decimais.`, mRatio, aPm, n),
			ans,
			fmt.Sprintf(`A função radial reduzida $u(r) = rR(r)$ obedece a uma equação de poço infinito 1D em $[0,a]$, então $E_n = n^2\pi^2\hbar^2/(2ma^2)$. Substituindo a massa e o raio dados, obtém-se $%s$ eV.`, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "energia positiva medida a partir do potencial zero dentro da esfera",
				coordinates:    "raio esférico r com coordenada radial reduzida u(r) da onda s com l = 0",
				modelValidity:  "poço esférico infinito com condição de contorno de Dirichlet em r = a",
				limitingCase:   "E_n escala como n^2 e 1/(m a^2); o estado fundamental l = 0 não tem nós",
			},
			map[string]string{"n": strconv.Itoa(n), "m_ratio": strconv.Itoa(mRatio), "a_pm": strconv.Itoa(aPm)},
		)
	case 2:
		l := randRange(1, 5)
		mRatio := randRange(1, 4)
		rPm := randRange(50, 500)
		vCent := constHBAR * constHBAR * float64(l*(l+1)) / (2.0 * float64(mRatio) * constMe * math.Pow(float64(rPm)*1e-12, 2)) / constEV
		ans := fmt2(vCent)
		return makeProblem("cp_centrifugal", kp,
			fmt.Sprintf(`Uma partícula de massa $m = %d\,m_e$ tem momento angular orbital $l = %d$ no raio $r = %d\,\text{pm}$. Calcule o potencial centrífugo $V_{\text{cent}} = \hbar^2 l(l+1)/(2mr^2)$ em eV. Arredonde para 2 casas decimais.`, mRatio, l, rPm),
			ans,
			fmt.Sprintf(`Substitua $l = %d$, $r = %s$ m e $m = %d \times %s$ kg em $V_{\text{cent}} = \hbar^2 l(l+1)/(2mr^2)$. Convertendo para eV, obtém-se $%s$ eV.`, l, fmt2(float64(rPm)*1e-12), mRatio, fmt2(constMe), ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "barreira centrífuga repulsiva positiva no potencial radial efetivo",
				coordinates:    "coordenada radial esférica r a partir do centro do potencial",
				modelValidity:  "potencial central 3D separado em harmônicos esféricos com número quântico angular l",
				limitingCase:   "a barreira centrífuga se anula para l = 0 e diverge quando r -> 0 para l > 0",
			},
			map[string]string{"l": strconv.Itoa(l), "m_ratio": strconv.Itoa(mRatio), "r_pm": strconv.Itoa(rPm)},
		)
	default:
		n := randRange(1, 10)
		l := randRange(0, n-1)
		z := randRange(1, 6)
		meanPm := constA0 * 1e12 / (2.0 * float64(z)) * float64(3*n*n-l*(l+1))
		ans := fmt2(meanPm)
		return makeProblem("cp_mean_radius", kp,
			fmt.Sprintf(`Um íon hidrogenoide tem carga nuclear $Z = %d$ e um elétron no estado $n = %d$, $l = %d$. Calcule o raio médio $\langle r\rangle_{nl} = (a_0/(2Z))[3n^2 - l(l+1)]$ em pm. Arredonde para 2 casas decimais.`, z, n, l),
			ans,
			fmt.Sprintf(`Com $a_0 = %s$ pm, $Z = %d$, $n = %d$ e $l = %d$, o colchete é $3(%d) - %d(%d) = %d$. Dividindo por $2Z$ e multiplicando por $a_0$, obtém-se $%s$ pm.`, fmt2(constA0*1e12), z, n, l, n*n, l, l+1, 3*n*n-l*(l+1), ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "valor esperado positivo da distância radial ao núcleo",
				coordinates:    "coordenada radial esférica r com função de onda hidrogenoide |n,l,m>",
				modelValidity:  "potencial central coulombiano com autofunções radiais hidrogenoides",
				limitingCase:   "o raio médio cresce como n^2/Z e diminui com l maior para n fixo",
			},
			map[string]string{"n": strconv.Itoa(n), "l": strconv.Itoa(l), "Z": strconv.Itoa(z)},
		)
	}
}

func genHydrogenSpectrum(kp int) generator.Problem {
	switch kp {
	case 1:
		z := randRange(1, 8)
		n := randRange(1, 10)
		energy := -constRydbergEV * float64(z*z) / float64(n*n)
		ans := fmt2(energy)
		return makeProblem("hspec_energy", kp,
			fmt.Sprintf(`Um íon hidrogenoide tem carga nuclear $Z = %d$ e o elétron ocupa o número quântico principal $n = %d$. Calcule a energia do estado ligado $E_n = -13.606\,Z^2/n^2\,\text{eV}$ em eV. Arredonde para 2 casas decimais.`, z, n),
			ans,
			fmt.Sprintf(`Substitua $Z = %d$ e $n = %d$ em $E_n = -13.606 Z^2/n^2$. Isso dá $E_n = %s$ eV. O sinal negativo indica um estado ligado em relação ao zero do elétron livre.`, z, n, ans),
			physicsMeta{
				unit: "eV", dimension: "M L^2 T^-2",
				signConvention: "energia negativa do estado ligado com zero no limiar de ionização",
				coordinates:    "potencial coulombiano esférico centrado no núcleo",
				modelValidity:  "átomo hidrogenoide não relativístico com massa nuclear infinita",
				limitingCase:   "E_n -> 0 quando n -> infinito e se aprofunda conforme Z cresce",
			},
			map[string]string{"Z": strconv.Itoa(z), "n": strconv.Itoa(n)},
		)
	case 2:
		z := randRange(1, 4)
		nf := randRange(1, 4)
		ni := randRange(5, 12)
		deltaE := constRydbergEV * float64(z*z) * (1.0/float64(nf*nf) - 1.0/float64(ni*ni))
		lambdaNm := constH * constC / (deltaE * constEV) * 1e9
		ans := fmt2(lambdaNm)
		return makeProblem("hspec_transition", kp,
			fmt.Sprintf(`Um elétron em um íon hidrogenoide com $Z = %d$ decai de $n_i = %d$ para $n_f = %d$. Calcule o comprimento de onda do fóton emitido em nm usando $\Delta E = 13.606 Z^2(1/n_f^2 - 1/n_i^2)$ eV e $\lambda = hc/\Delta E$. Arredonde para 2 casas decimais.`, z, ni, nf),
			ans,
			fmt.Sprintf(`A energia da transição é $\Delta E = 13.606(%d)^2(1/%d^2 - 1/%d^2) = %s$ eV. Convertendo por $\lambda = hc/\Delta E$ obtém-se $%s$ nm.`, z, nf, ni, fmt2(deltaE), ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "comprimento de onda emitido positivo para transição descendente n_i > n_f",
				coordinates:    "níveis hidrogenoides esféricos rotulados pelo número quântico principal n",
				modelValidity:  "transição de Rydberg de dipolo elétrico em um íon hidrogenoide com massa nuclear infinita",
				limitingCase:   "o comprimento de onda se aproxima do limite da série quando n_i -> infinito",
			},
			map[string]string{"Z": strconv.Itoa(z), "nf": strconv.Itoa(nf), "ni": strconv.Itoa(ni)},
		)
	default:
		n := randRange(1, 60)
		cap := 2 * n * n
		ans := strconv.Itoa(cap)
		return makeProblem("hspec_degeneracy", kp,
			fmt.Sprintf(`Para uma camada principal hidrogenoide com $n = %d$, calcule a capacidade eletrônica incluindo spin $2n^2$, contando os graus de liberdade orbital e de spin. Insira um número inteiro.`, n),
			ans,
			fmt.Sprintf(`Para o nível principal $n$, o número de estados orbitais é $n^2$ e cada um admite duas projeções de spin. Assim, a capacidade da camada é $2n^2 = 2(%d)^2 = %s$.`, n, ans),
			physicsMeta{
				unit: "1 (contagem de estados)", dimension: "1",
				signConvention: "degenerescência inteira não negativa incluindo o spin do elétron",
				coordinates:    "conjunto de níveis de energia hidrogenoides rotulado por (n,l,m,s)",
				modelValidity:  "degenerescência acidental em l de Coulomb com degenerescência de spin no átomo não relativístico",
				limitingCase:   "a capacidade para n = 1 é 2 elétrons; a degenerescência cresce quadraticamente com n",
			},
			map[string]string{"n": strconv.Itoa(n)},
		)
	}
}

func genHydrogenWavefunctions(kp int) generator.Problem {
	switch kp {
	case 1:
		z := randRange(1, 10)
		n := randRange(1, 10)
		a0Nm := constA0 * 1e9
		density := float64(z*z*z) / (math.Pi * math.Pow(float64(n)*a0Nm, 3) * 1000.0)
		ans := fmt2(density)
		return makeProblem("hwf_nuclear_density", kp,
			fmt.Sprintf(`Um íon hidrogenoide tem carga nuclear $Z = %d$ e o elétron ocupa um orbital ns com número quântico principal $n = %d$. Calcule a densidade de probabilidade no núcleo $|\psi_{n00}(0)|^2 = Z^3/(\pi n^3 a_0^3)$ em unidades de $10^3\,\text{nm}^{-3}$. Arredonde para 2 casas decimais.`, z, n),
			ans,
			fmt.Sprintf(`Com $a_0 = %s$ nm, $Z = %d$ e $n = %d$, calcule $Z^3/(\pi n^3 a_0^3)$ e expresse o resultado em $10^3\,\text{nm}^{-3}$. Isso dá $%s$.`, fmt2(a0Nm), z, n, ans),
			physicsMeta{
				unit: "10^3 nm^-3", dimension: "L^-3",
				signConvention: "densidade de probabilidade não negativa em r = 0 para orbitais s",
				coordinates:    "raio esférico r com origem no núcleo",
				modelValidity:  "função de onda hidrogenoide de estado s com núcleo pontual e massa nuclear infinita",
				limitingCase:   "a densidade escala como Z^3/n^3 e se anula para estados com l > 0",
			},
			map[string]string{"Z": strconv.Itoa(z), "n": strconv.Itoa(n)},
		)
	case 2:
		n := randRange(2, 20)
		l := randRange(0, n-1)
		nodes := n - l - 1
		ans := strconv.Itoa(nodes)
		return makeProblem("hwf_radial_nodes", kp,
			fmt.Sprintf(`Um orbital hidrogenoide é rotulado pelo número quântico principal $n = %d$ e pelo número quântico orbital $l = %d$. Calcule seu número de nós radiais finitos $n - l - 1$. Insira um número inteiro.`, n, l),
			ans,
			fmt.Sprintf(`Os nós radiais são zeros da função de onda radial em r positivo finito. A contagem é $n - l - 1 = %d - %d - 1 = %s$.`, n, l, ans),
			physicsMeta{
				unit: "1 (contagem de nós)", dimension: "1",
				signConvention: "contagem inteira não negativa de zeros radiais finitos",
				coordinates:    "coordenada radial esférica r > 0",
				modelValidity:  "função de onda radial hidrogenoide R_nl(r) com polinômio de Laguerre associado",
				limitingCase:   "orbitais circulares sem nós têm l = n - 1; estados s têm n - 1 nós radiais",
			},
			map[string]string{"n": strconv.Itoa(n), "l": strconv.Itoa(l)},
		)
	default:
		n := randRange(1, 10)
		l := randRange(0, n-1)
		z := randRange(1, 6)
		meanPm := constA0 * 1e12 / (2.0 * float64(z)) * float64(3*n*n-l*(l+1))
		ans := fmt2(meanPm)
		return makeProblem("hwf_mean_radius", kp,
			fmt.Sprintf(`Um elétron hidrogenoide ocupa o estado $n = %d$, $l = %d$ em torno de um núcleo de carga $Z = %d$. Calcule o raio médio $\langle r\rangle = (a_0/(2Z))[3n^2 - l(l+1)]$ em pm. Arredonde para 2 casas decimais.`, n, l, z),
			ans,
			fmt.Sprintf(`Com $a_0 = %s$ pm, insira $Z = %d$, $n = %d$ e $l = %d$ na fórmula da esperança hidrogenoide. O colchete é $%d$ e $\langle r\rangle = %s$ pm.`, fmt2(constA0*1e12), z, n, l, 3*n*n-l*(l+1), ans),
			physicsMeta{
				unit: "pm", dimension: "L",
				signConvention: "distância radial média positiva em relação ao núcleo",
				coordinates:    "coordenada radial esférica r para estados hidrogenoides |n,l,m>",
				modelValidity:  "distribuição radial hidrogenoide de Coulomb com l <= n-1",
				limitingCase:   "camadas externas têm raio médio maior; l mais excêntrico tem <r> menor com n fixo",
			},
			map[string]string{"n": strconv.Itoa(n), "l": strconv.Itoa(l), "Z": strconv.Itoa(z)},
		)
	}
}

func genLandauLevels(kp int) generator.Problem {
	switch kp {
	case 1:
		k := randRange(1, 20)
		b := randRange(10, 200)
		x0Nm := constHBAR * float64(k) * 1e8 / (constQE * float64(b) * 1e-3) * 1e9
		ans := fmt2(x0Nm)
		return makeProblem("landau_guiding", kp,
			fmt.Sprintf(`Uma partícula carregada se move em um campo magnético uniforme $B = %d\,\text{mT}$ com vetor de onda no gauge de Landau $k_y = %d \times 10^8\,\text{m}^{-1}$. Calcule a coordenada do centro-guia $x_0 = \hbar k_y/(qB)$ em nm para $|q| = e$. Arredonde para 2 casas decimais.`, b, k),
			ans,
			fmt.Sprintf(`Use $x_0 = \hbar k_y/(eB)$ com $k_y = %d \times 10^8\,\text{m}^{-1}$ e $B = %s$ T. Isso dá $x_0 = %s$ nm.`, k, fmt2(float64(b)*1e-3), ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "coordenada positiva do centro-guia para ky positivo e B positivo ao longo de +z",
				coordinates:    "gauge de Landau A = (0, Bx, 0) com ondas planas de momento em y",
				modelValidity:  "partícula carregada 2D em um campo magnético uniforme perpendicular no gauge de Landau",
				limitingCase:   "x0 -> 0 quando ky -> 0 e varia inversamente com o campo magnético",
			},
			map[string]string{"k_y_1e8": strconv.Itoa(k), "B_mT": strconv.Itoa(b)},
		)
	case 2:
		b := randRange(1, 20)
		n := randRange(0, 6)
		lB := math.Sqrt(constHBAR/(constQE*float64(b))) * 1e9
		rN := lB * math.Sqrt(float64(2*n+1))
		ans := fmt2(rN)
		return makeProblem("landau_orbit_radius", kp,
			fmt.Sprintf(`Um elétron ocupa o nível de Landau $n = %d$ em um campo magnético $B = %d\,\text{T}$. Calcule o raio da órbita ciclotrônica $r_n = l_B\sqrt{2n+1}$ em nm, onde $l_B = \sqrt{\hbar/(eB)}$. Arredonde para 2 casas decimais.`, n, b),
			ans,
			fmt.Sprintf(`O comprimento magnético é $l_B = \sqrt{\hbar/(e \cdot %d)} = %s$ nm. Multiplicando por $\sqrt{2(%d)+1}$ obtém-se $r_n = %s$ nm.`, b, fmt2(lB), n, ans),
			physicsMeta{
				unit: "nm", dimension: "L",
				signConvention: "raio positivo da órbita ciclotrônica a partir da escala de comprimento magnético",
				coordinates:    "plano 2D perpendicular ao campo magnético B ao longo de z",
				modelValidity:  "partícula carregada não relativística em um campo magnético uniforme com quantização de Landau",
				limitingCase:   "o raio cresce como sqrt(n) e diminui conforme sqrt(B) aumenta",
			},
			map[string]string{"B_T": strconv.Itoa(b), "n": strconv.Itoa(n)},
		)
	default:
		density := randRange(1, 20)
		b := randRange(1, 10)
		nu := 4.135667696 * float64(density) / float64(b)
		ans := fmt2(nu)
		return makeProblem("landau_filling", kp,
			fmt.Sprintf(`Um gás de elétrons bidimensional tem densidade superficial $n_e = %d \times 10^{11}\,\text{cm}^{-2}$ em um campo magnético perpendicular $B = %d\,\text{T}$. Calcule o fator de preenchimento de Landau $\nu = n_e h/(eB)$. Arredonde para 2 casas decimais.`, density, b),
			ans,
			fmt.Sprintf(`Converta $n_e$ para $%d \times 10^{15}\,\text{m}^{-2}$. Então $\nu = n_e h/(eB) = (h/e)(%d \times 10^{15})/%d = %s$.`, density, density, b, ans),
			physicsMeta{
				unit: "1 (fator de preenchimento)", dimension: "1",
				signConvention: "fator de preenchimento adimensional não negativo contando níveis de Landau preenchidos",
				coordinates:    "plano de elétrons 2D perpendicular ao campo magnético uniforme B",
				modelValidity:  "gás de elétrons degenerado 2D no quadro de partícula única do efeito Hall quântico inteiro",
				limitingCase:   "nu é inteiro em níveis de Landau preenchidos e cresce linearmente com a densidade ou com o inverso de B",
			},
			map[string]string{"n_e_1e11": strconv.Itoa(density), "B_T": strconv.Itoa(b)},
		)
	}
}
