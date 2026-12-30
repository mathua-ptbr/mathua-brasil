package mathematicalphysics

import (
	"fmt"
	"math"
	"math/rand"
	"sort"

	"github.com/chuma-beep/mathua/internal/generator"
)

func quantumSpectralConcepts() []mpGen {
	return []mpGen{
		{id: "mathphys.qs.hilbert_axioms", label: "axiomas de Dirac-von Neumann do espaço de Hilbert da mecânica quântica", gen: genHilbertAxioms},
		{id: "mathphys.qs.stone_unitary", label: "teorema de Stone e grupos unitários fortemente contínuos", gen: genStoneUnitary},
		{id: "mathphys.qs.deficiency_indices", label: "extensões simétricas e índices de deficiência de von Neumann", gen: genDeficiencyIndices},
		{id: "mathphys.qs.kato_rellich", label: "limitação relativa e o teorema de Kato-Rellich", gen: genKatoRellich},
		{id: "mathphys.qs.schrodinger_spectrum", label: "espectro discreto e essencial de operadores de Schrödinger", gen: genSchrodingerSpectrum},
		{id: "mathphys.qs.minmax_courant", label: "princípio min-max de Courant-Fischer para autovalores", gen: genMinmaxCourant},
		{id: "mathphys.qs.quadratic_forms", label: "extensão de Friedrichs e formas quadráticas semilimitadas", gen: genQuadraticForms},
		{id: "mathphys.qs.moller_scattering", label: "teoria de espalhamento, operadores de onda de Møller e matriz S", gen: genMollerScattering},
		{id: "mathphys.qs.wiener_feynman_kac", label: "medida de Wiener e a fórmula de Feynman-Kac", gen: genWienerFeynmanKac},
		{id: "mathphys.qs.path_integrals", label: "fórmula do produto de Trotter e integrais de caminho de Feynman", gen: genPathIntegrals},
	}
}

func genHilbertAxioms(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(3, 30)
		m := limit(1, d-1)
		p := float64(m) / float64(d)
		ans := p*p + (1-p)*(1-p)
		return mkProblem("hilbert_purity", kp,
			fmt.Sprintf(`Um operador densidade de dois níveis é diagonal em uma base ortonormal com autovalor $p = %d/%d$ no primeiro estado e $1-p$ no segundo. Calcule a pureza $\operatorname{Tr}(\rho^2)$. Arredonde para 4 casas decimais.`, m, d),
			fmtFloat4(ans),
			fmt.Sprintf(`Para um estado diagonal, a pureza é $p^2 + (1-p)^2 = (%d/%d)^2 + (%d/%d)^2 = %s$.`, m, d, d-m, d, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "traço do quadrado do operador densidade",
				signConvention: "matriz densidade positiva com traço um",
				coordinates:    "espaço de Hilbert complexo bidimensional",
				modelValidity:  "decomposição ortogonal em estados puros com probabilidades em [0,1]",
				limitingCase:   "a pureza é igual a 1 para um estado puro e 1/2 para o qubit maximamente misto",
			},
			pfacts("d", d, "m", m))
	case 2:
		a := limit(1, 20)
		b := limit(1, 20)
		c := limit(1, 20)
		ans := float64(a+b) / float64(a+b+c)
		return mkProblem("hilbert_born_prob", kp,
			fmt.Sprintf(`Um estado misto em um espaço de Hilbert tridimensional é diagonal com pesos não normalizados $%d$, $%d$ e $%d$. Para a projeção espectral sobre os dois primeiros estados da base, calcule a probabilidade de Born $\operatorname{Tr}(\rho P)$ arredondada para 4 casas decimais.`, a, b, c),
			fmtFloat4(ans),
			fmt.Sprintf(`Normalizando, obtém-se $Z = %d + %d + %d = %d$. A projeção mantém os dois primeiros pesos, então a probabilidade é $(%d + %d)/%d = %s$.`, a, b, c, a+b+c, a, b, a+b+c, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "probability",
				signConvention: "pesos positivos e projeção espectral ortogonal de posto dois",
				coordinates:    "operador densidade diagonal em C^3",
				modelValidity:  "operador densidade de dimensão finita e medida espectral a valores de projeção",
				limitingCase:   "a probabilidade tende a 1 quando o terceiro peso é desprezível e a 0 quando a projeção é trivial",
			},
			pfacts("a", a, "b", b, "c", c))
	default:
		d := limit(3, 40)
		m := limit(1, d-1)
		p := float64(m) / float64(d)
		ans := p * (1 - p)
		return mkProblem("hilbert_variance", kp,
			fmt.Sprintf(`Para o estado de dois níveis $\rho = \operatorname{diag}(%d/%d, %d/%d)$ e o observável $Z = \operatorname{diag}(1,-1)$, calcule a variância $(\Delta Z)^2$. Arredonde para 4 casas decimais.`, m, d, d-m, d),
			fmtFloat4(ans),
			fmt.Sprintf(`Aqui $p = %d/%d$, então $(\Delta Z)^2 = p(1-p) = %d \cdot %d / %d^2 = %s$.`, m, d, m, d-m, d, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "dispersão quadrática do observável",
				signConvention: "variância de um operador hermitiano em um estado normalizado",
				coordinates:    "representação no eixo z de Bloch de um estado qubit diagonal",
				modelValidity:  "matriz densidade de dimensão finita com autovalores em [0,1]",
				limitingCase:   "a variância se anula para autoestados puros e é máxima em p = 1/2",
			},
			pfacts("d", d, "m", m))
	}
}

func genStoneUnitary(kp int) generator.Problem {
	switch kp {
	case 1:
		E := limit(1, 20)
		t := limit(1, 20)
		ans := 2 * math.Abs(math.Sin(float64(E*t)/2.0))
		return mkProblem("stone_norm_distance", kp,
			fmt.Sprintf(`Um grupo unitário tem a única fase própria $U(t) = e^{-i(%d)t}$ com $\hbar = 1$ em um subespaço invariante unidimensional. Calcule a distância de norma de operador $\|U(t)-I\|$ em $t = %d$. Arredonde para 4 casas decimais.`, E, t),
			fmtFloat4(ans),
			fmt.Sprintf(`A diferença é $e^{-iEt} - 1$, cujo módulo é $2|\sin(Et/2)| = 2|\sin(%d/2)| = %s$. Esta é a escala de continuidade forte de um grupo gerador ilimitado.`, E*t, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "norma de operador",
				signConvention: "fase de evolução unitária e^{-iEt} com hbar = 1",
				coordinates:    "representação espectral de um grupo unitário a um parâmetro",
				modelValidity:  "subespaço espectral unidimensional de um hamiltoniano autoadjunto",
				limitingCase:   "a distância se anula em t = 0 e é limitada superiormente por 2 para todos os tempos",
			},
			pfacts("E", E, "t", t))
	case 2:
		E1 := limit(1, 40)
		E2 := E1 + limit(1, 30)
		ans := E2 - E1
		return mkProblem("stone_bohr_frequency", kp,
			fmt.Sprintf(`Duas energias espectrais de um hamiltoniano são $E_1 = %d$ e $E_2 = %d$ em unidades com $\hbar = 1$. Calcule a frequência angular de Bohr $\omega = E_2 - E_1$ da fase de evolução unitária.`, E1, E2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A diferença de fase evolui como $e^{-i(E_2-E_1)t}$, então $\omega = E_2 - E_1 = %d - %d = %d$.`, E2, E1, ans),
			physMeta{
				unit: "dimensionless", dimension: "frequência angular",
				signConvention: "hbar = 1 e frequência positiva para E2 > E1",
				coordinates:    "base espectral discreta de dois níveis",
				modelValidity:  "grupo unitário gerado por um operador autoadjunto em seu domínio",
				limitingCase:   "a frequência se anula em uma degenerescência E2 = E1 e é linear no gap",
			},
			pfacts("E1", E1, "E2", E2))
	default:
		E1 := limit(1, 30)
		E2 := limit(1, 30)
		a := limit(-10, 10)
		if a == 0 {
			a = 3
		}
		ans := (E1 - E2) * a
		return mkProblem("stone_commutator_matrix", kp,
			fmt.Sprintf(`Sejam $H = \operatorname{diag}(%d, %d)$ e $A = \begin{pmatrix} 0 & %d \\ %d & 0 \end{pmatrix}$ em unidades $\hbar = 1$. Calcule o elemento de matriz $(1,2)$ de $[H,A]$.`, E1, E2, a, a),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Multiplicando as matrizes obtém-se $(HA-AH)_{12} = E_1 A_{12} - A_{12} E_2 = (E_1-E_2)a = (%d-%d)(%d) = %d$.`, E1, E2, a, ans),
			physMeta{
				unit: "dimensionless", dimension: "energy",
				signConvention: "[H,A] = HA - AH com hbar = 1",
				coordinates:    "base de autoenergia bidimensional",
				modelValidity:  "matrizes hermitianas de dimensão finita com dinâmica unitária suave",
				limitingCase:   "o comutador se anula na degenerescência ou quando o acoplamento fora da diagonal se anula",
			},
			pfacts("E1", E1, "E2", E2, "a", a))
	}
}

func genDeficiencyIndices(kp int) generator.Problem {
	switch kp {
	case 1:
		uL := limit(-10, 10)
		vL := limit(-10, 10)
		u0 := limit(-10, 10)
		v0 := limit(-10, 10)
		ans := uL*vL - u0*v0
		return mkProblem("deficiency_boundary_form", kp,
			fmt.Sprintf(`Para o operador momento $p = -i\,d/dx$ em $[0,L]$, os valores de contorno reais são $u(L)=%d$, $v(L)=%d$, $u(0)=%d$ e $v(0)=%d$. Calcule o coeficiente real de $i$ na forma de contorno $\langle pu,v\rangle - \langle u,pv\rangle$.`, uL, vL, u0, v0),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A integração por partes dá $\langle pu,v\rangle-\langle u,pv\rangle = i(u(L)v(L)-u(0)v(0))$. Substituindo, obtém-se $i(%d \cdot %d - (%d) \cdot %d) = i(%d)$.`, uL, vL, u0, v0, ans),
			physMeta{
				unit: "dimensionless", dimension: "coeficiente da forma de contorno",
				signConvention: "p = -i d/dx e forma de contorno i(u(L)v(L)-u(0)v(0))",
				coordinates:    "intervalo compacto [0,L] com valores nos extremos",
				modelValidity:  "dados de contorno reais no domínio maximal do operador momento",
				limitingCase:   "a forma de contorno se anula para condições de contorno periódicas ou compatíveis com Dirichlet",
			},
			pfacts("uL", uL, "vL", vL, "u0", u0, "v0", v0))
	case 2:
		d := limit(1, 30)
		a := limit(0, 5)
		b := limit(0, 5)
		ans := d + a + b
		return mkProblem("deficiency_neumann_dimension", kp,
			fmt.Sprintf(`Um operador simétrico fechado densamente definido tem $\dim D(T) = %d$, dimensões de deficiência $\dim K_+ = %d$ e $\dim K_- = %d$. Use a primeira decomposição de von Neumann para calcular $\dim D(T^*)$.`, d, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A decomposição ortogonal $D(T^*) = D(T) \oplus K_+ \oplus K_-$ soma as dimensões, então $\dim D(T^*) = %d + %d + %d = %d$.`, d, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão do espaço de Hilbert",
				signConvention: "soma direta ortogonal dos subespaços de deficiência",
				coordinates:    "fecho do domínio do operador e subespaços de deficiência",
				modelValidity:  "operador simétrico fechado com índices de deficiência finitos",
				limitingCase:   "o fecho autoadjunto corresponde a a = b = 0",
			},
			pfacts("d", d, "a", a, "b", b))
	default:
		n1 := limit(1, 30)
		n2 := limit(1, 30)
		ans := n1*n1 + n2*n2
		return mkProblem("deficiency_unitary_dimension", kp,
			fmt.Sprintf(`Uma soma direta em blocos de operadores simétricos tem índices de deficiência $(%d,%d)$ no primeiro bloco e $(%d,%d)$ no segundo. Calcule a dimensão real do grupo unitário $U(%d)\times U(%d)$ que parametriza suas extensões autoadjuntas.`, n1, n1, n2, n2, n1, n2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O grupo de parâmetros das extensões autoadjuntas é $U(n_1)\times U(n_2)$. Como $\dim_{\mathbb{R}} U(n) = n^2$, a dimensão real total é $%d^2 + %d^2 = %d$.`, n1, n2, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão da variedade real",
				signConvention: "matrizes unitárias com convenção U(n) sem restrição de determinante positivo",
				coordinates:    "espaço das condições de contorno das extensões autoadjuntas",
				modelValidity:  "índices de deficiência iguais em cada bloco da soma direta",
				limitingCase:   "o círculo de fase U(1) tem dimensão real 1 quando n = 1",
			},
			pfacts("n1", n1, "n2", n2))
	}
}

func genKatoRellich(kp int) generator.Problem {
	switch kp {
	case 1:
		a10 := limit(1, 9)
		b := limit(1, 50)
		mu := limit(1, 30)
		ans := float64(a10)/10.0 + float64(b)/float64(mu)
		return mkProblem("kato_rellich_resolvent_bound", kp,
			fmt.Sprintf(`Para um operador autoadjunto $A \ge 0$ e uma perturbação satisfazendo $\|B\psi\| \le a\|A\psi\| + b\|\psi\|$ com $a = %d/10$ e $b = %d$, use $\|A(A+i\mu)^{-1}\|\le 1$ e $\|(A+i\mu)^{-1}\|\le 1/\mu$ para calcular o limite superior resultante $a + b/\mu$ em $\mu = %d$. Arredonde para 4 casas decimais.`, a10, b, mu),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo $a = %d/10$, $b = %d$ e $\mu = %d$ obtém-se $a + b/\mu = %d/10 + %d/%d = %s$.`, a10, b, mu, a10, b, mu, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "limite da norma da resolvente",
				signConvention: "operador de referência autoadjunto não negativo A >= 0",
				coordinates:    "representação espectral de A com parâmetro espectral i mu",
				modelValidity:  "perturbação A-limitada com limite relativo a < 1 e limite inferior b",
				limitingCase:   "o limite decresce para a quando mu -> infinito e cresce quando mu -> 0",
			},
			pfacts("a10", a10, "b", b, "mu", mu))
	case 2:
		a10 := limit(1, 9)
		b := limit(1, 50)
		ans := -10.0 * float64(b) / float64(10-a10)
		return mkProblem("kato_rellich_lower_bound", kp,
			fmt.Sprintf(`Sejam $A \ge 0$ e $B$ satisfazendo $\|B\psi\| \le a\|A\psi\| + b\|\psi\|$ com $a = %d/10$ e $b = %d$. Calcule o limite espectral inferior de Kato-Rellich $-b/(1-a)$ de $A+B$. Arredonde para 2 casas decimais.`, a10, b),
			fmtFloat2(ans),
			fmt.Sprintf(`Como $1-a = 1-%d/10 = %d/10$, o limite inferior é $-b/(1-a) = -%d/(%d/10) = %s$.`, a10, 10-a10, b, 10-a10, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "limite espectral de energia",
				signConvention: "limite inferior do espectro, negativo quando a perturbação reduz as energias",
				coordinates:    "linha espectral com perturbação de limite relativo finito",
				modelValidity:  "limite relativo a < 1 com b finito e A autoadjunto >= 0",
				limitingCase:   "o limite tende a menos infinito quando a se aproxima de 1 por baixo",
			},
			pfacts("a10", a10, "b", b))
	default:
		Z := limit(1, 30)
		n := limit(1, 12)
		ans := float64(Z*Z) / float64(2*n*n)
		return mkProblem("kato_rellich_hydrogen_energy", kp,
			fmt.Sprintf(`Em unidades atômicas de Hartree ($\hbar = m_e = e = 1$), considere o hamiltoniano de Coulomb $H = -\frac{1}{2}\nabla^2 - %d/r$ em $\mathbb{R}^3$. Calcule o módulo da energia de ligação $|E_n| = Z^2/(2n^2)$ do nível com número quântico principal $n = %d$. Arredonde para 4 casas decimais.`, Z, n),
			fmtFloat4(ans),
			fmt.Sprintf(`Com $Z = %d$ e $n = %d$, $|E_n| = Z^2/(2n^2) = %d/(2 \cdot %d) = %s$ Hartree. O potencial de Coulomb é infinitesimalmente $H^2$-limitado, de modo que o domínio permanece $H^2(\mathbb{R}^3)$.`, Z, n, Z*Z, n*n, fmtFloat4(ans)),
			physMeta{
				unit: "Hartree", dimension: "energy",
				signConvention: "módulo da energia de ligação positivo enquanto E_n = -Z^2/(2n^2)",
				coordinates:    "raio esférico r > 0 em três dimensões espaciais",
				modelValidity:  "o potencial de Coulomb pontual é infinitesimalmente limitado pelo laplaciano",
				limitingCase:   "a energia de ligação tende a zero quando n -> infinito e escala como Z^2",
			},
			pfacts("Z", Z, "n", n))
	}
}

func genSchrodingerSpectrum(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(1, 15)
		L := limit(1, 15)
		ans := math.Pi * math.Pi * float64(n*n) / float64(L*L)
		return mkProblem("schrod_box_energy", kp,
			fmt.Sprintf(`Para o laplaciano de Dirichlet $H = -d^2/dx^2$ em $[0,%d]$ em unidades $\hbar^2/(2m)=1$, calcule o $n$-ésimo autovalor com $n = %d$: $E_n = n^2\pi^2/L^2$. Arredonde para 4 casas decimais.`, L, n),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo $L = %d$ e $n = %d$ obtém-se $E_n = %d \pi^2 / %d = %s$. Esses autovalores discretos se acumulam apenas no infinito, de modo que o espectro essencial é vazio.`, L, n, n*n, L*L, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energia em unidades hbar^2/(2m L^2)",
				signConvention: "autovalores de Dirichlet positivos com referência de energia zero",
				coordinates:    "intervalo [0,L] com funções de onda nulas nos extremos",
				modelValidity:  "poço quadrado infinito unidimensional e resolvente compacto",
				limitingCase:   "E_n escala como n^2 e diminui conforme L cresce; os níveis são simples e discretos",
			},
			pfacts("n", n, "L", L))
	case 2:
		n := limit(0, 10)
		B := limit(1, 20)
		ans := (float64(n) + 0.5) * float64(B)
		return mkProblem("schrod_landau_level", kp,
			fmt.Sprintf(`Em um campo magnético uniforme 2D com intensidade de campo adimensional $B = %d$ (unidades $\hbar = q = m = 1$), os níveis de Landau são $E_n = (n+\frac{1}{2})B$. Calcule $E_n$ para $n = %d$. Arredonde para 2 casas decimais.`, B, n),
			fmtFloat2(ans),
			fmt.Sprintf(`Substituindo, obtém-se $E_n = (%d + 1/2)(%d) = %s$. Cada nível de Landau tem multiplicidade infinita, então todo autovalor desse tipo pertence ao espectro essencial.`, n, B, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energia em unidades hbar omega_c",
				signConvention: "escada de Landau positiva com energia de ponto zero B/2",
				coordinates:    "orbitais magnéticos no gauge de Landau planar ou gauge simétrico",
				modelValidity:  "partícula carregada não relativística em um campo magnético uniforme sem campo elétrico",
				limitingCase:   "a energia de ponto zero tende a zero quando B -> 0 e o espaçamento entre níveis cresce linearmente com B",
			},
			pfacts("n", n, "B", B))
	default:
		N := limit(0, 20)
		d := limit(1, 8)
		ans := chooseInt(N+d-1, d-1)
		return mkProblem("schrod_osc_degeneracy", kp,
			fmt.Sprintf(`Um oscilador harmônico isotrópico $d$-dimensional com $d = %d$ tem nível de excitação $N = %d$. Calcule a degenerescência $(N+d-1)!/(N!(d-1)!)$ em unidades nas quais os autovalores dependem apenas de $N$.`, d, N),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Distribuir $N$ quanta entre $d$ modos do oscilador dá $\binom{N+d-1}{d-1} = \binom{%d}{%d} = %d$. O confinamento torna o espectro puramente discreto com resolvente compacto.`, N+d-1, d-1, ans),
			physMeta{
				unit: "dimensionless", dimension: "degenerescência de estados",
				signConvention: "números de excitação não negativos somando N",
				coordinates:    "modos normais cartesianos de uma armadilha harmônica d-dimensional",
				modelValidity:  "potencial quadrático confinante isotrópico com resolvente compacto",
				limitingCase:   "a degenerescência é um para N = 0 e cresce polinomialmente em N",
			},
			pfacts("N", N, "d", d))
	}
}

func genMinmaxCourant(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		b := limit(1, 20)
		c := limit(-10, 10)
		u := limit(-6, 6)
		v := limit(-6, 6)
		if u == 0 && v == 0 {
			u = 1
		}
		num := a*u*u + 2*c*u*v + b*v*v
		den := u*u + v*v
		ans := float64(num) / float64(den)
		return mkProblem("minmax_rayleigh_2d", kp,
			fmt.Sprintf(`Para a forma quadrática de $H = \begin{pmatrix} %d & %d \\ %d & %d \end{pmatrix}$ e vetor de teste $\psi = (%d, %d)^T$, calcule o quociente de Rayleigh $\langle\psi,H\psi\rangle/\langle\psi,\psi\rangle$. Arredonde para 4 casas decimais.`, a, c, c, b, u, v),
			fmtFloat4(ans),
			fmt.Sprintf(`Expandindo, obtém-se $\langle\psi,H\psi\rangle = %d \cdot %d^2 + 2(%d)(%d)(%d) + %d \cdot %d^2 = %d$, enquanto $\langle\psi,\psi\rangle = %d$. A razão é $%s$.`, a, u, c, u, v, b, v, num, den, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "quociente de energia",
				signConvention: "matriz 2x2 hermitiana com entrada fora da diagonal real",
				coordinates:    "espaço bidimensional de vetores de teste",
				modelValidity:  "vetor de teste não trivial com denominador de norma positivo",
				limitingCase:   "os autovetores saturam os quocientes de Rayleigh extremos; qualquer valor de teste limita a energia do estado fundamental por cima",
			},
			pfacts("a", a, "b", b, "c", c, "u", u, "v", v))
	case 2:
		e1 := limit(-5, 5)
		e2 := e1 + limit(1, 6)
		e3 := e2 + limit(1, 6)
		e4 := e3 + limit(1, 6)
		vals := []int{e1, e2, e3, e4}
		rand.Shuffle(len(vals), func(i, j int) { vals[i], vals[j] = vals[j], vals[i] })
		k := limit(1, 4)
		sorted := append([]int(nil), vals...)
		sort.Ints(sorted)
		ans := sorted[k-1]
		return mkProblem("minmax_ordered_eigenvalue", kp,
			fmt.Sprintf(`Um hamiltoniano de dimensão finita tem quatro autovalores distintos $%d$, $%d$, $%d$ e $%d$. Use a caracterização min-max para identificar $\mu_k(H)$ para $k = %d$.`, vals[0], vals[1], vals[2], vals[3], k),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O princípio min-max afirma que $\mu_k(H)$ é o $k$-ésimo autovalor em ordem crescente. Ordenando $%d, %d, %d, %d$ e selecionando a posição $k = %d$, obtém-se $%d$.`, vals[0], vals[1], vals[2], vals[3], k, ans),
			physMeta{
				unit: "dimensionless", dimension: "energy",
				signConvention: "autovalores ordenados de forma crescente com multiplicidade contada",
				coordinates:    "base espectral de dimensão finita",
				modelValidity:  "operador autoadjunto com autovalores discretos e valores distintos",
				limitingCase:   "mu_1 é a energia do estado fundamental e mu_k se aproxima do limiar do espectro essencial conforme k cresce",
			},
			pfacts("e1", e1, "e2", e2, "e3", e3, "e4", e4, "k", k))
	default:
		n1 := limit(1, 8)
		n2 := limit(1, 8)
		n3 := limit(1, 8)
		L := limit(1, 12)
		ans := math.Pi * math.Pi * float64(n1*n1+n2*n2+n3*n3) / float64(L*L)
		return mkProblem("minmax_box_3d_energy", kp,
			fmt.Sprintf(`Para o laplaciano de Dirichlet em um cubo de lado $L = %d$ em unidades $\hbar^2/(2m)=1$, calcule o autovalor rotulado por $(n_1,n_2,n_3) = (%d, %d, %d)$ a partir de $E = \pi^2(n_1^2+n_2^2+n_3^2)/L^2$. Arredonde para 4 casas decimais.`, L, n1, n2, n3),
			fmtFloat4(ans),
			fmt.Sprintf(`A soma dos quadrados é $%d + %d + %d = %d$. Assim, $E = \pi^2 \cdot %d / %d = %s$. Aumentar a caixa diminui todo autovalor de Dirichlet pela monotonicidade do domínio.`, n1*n1, n2*n2, n3*n3, n1*n1+n2*n2+n3*n3, n1*n1+n2*n2+n3*n3, L*L, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energia em unidades hbar^2/(2m)",
				signConvention: "autovalores de Dirichlet positivos com n_i >= 1",
				coordinates:    "caixa cúbica [0,L]^3 com faces de Dirichlet",
				modelValidity:  "partícula livre confinada a um cubo de Dirichlet tridimensional",
				limitingCase:   "os autovalores diminuem à medida que o domínio se expande e aumentam com os números quânticos de excitação",
			},
			pfacts("n1", n1, "n2", n2, "n3", n3, "L", L))
	}
}

func genQuadraticForms(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 20)
		b := limit(-10, 10)
		c := limit(1, 20)
		u := limit(-8, 8)
		v := limit(-8, 8)
		ans := a*u*u + 2*b*u*v + c*v*v
		return mkProblem("quadform_semibounded", kp,
			fmt.Sprintf(`Avalie a forma quadrática simétrica $q(u,v) = %d u^2 + 2(%d)uv + %d v^2$ em $(u,v) = (%d, %d)$.`, a, b, c, u, v),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Substituindo, obtém-se $q = %d \cdot %d^2 + 2(%d)(%d)(%d) + %d \cdot %d^2 = %d$. A semilimitação decorre quando a matriz de coeficientes simétrica é semidefinida positiva.`, a, u, b, u, v, c, v, ans),
			physMeta{
				unit: "dimensionless", dimension: "valor da forma quadrática",
				signConvention: "forma simétrica q(u,v) = u^T A u com coeficiente fora da diagonal 2b",
				coordinates:    "modelo de dimensão finita do domínio de uma forma de Sobolev",
				modelValidity:  "matriz de coeficientes simétrica real com a,c > 0",
				limitingCase:   "a forma se anula na origem e é limitada inferiormente quando os autovalores de A são limitados inferiormente",
			},
			pfacts("a", a, "b", b, "c", c, "u", u, "v", v))
	case 2:
		a10 := limit(1, 9)
		m := limit(-30, 30)
		b := limit(1, 40)
		ans := float64(10-a10)*float64(m)/10.0 - float64(b)
		return mkProblem("quadform_kmln_bound", kp,
			fmt.Sprintf(`Uma forma de referência não negativa satisfaz $q_0(\psi,\psi) \ge m\|\psi\|^2$ com $m = %d$. Uma perturbação KLMN obedece $|\beta(\psi,\psi)| \le a q_0(\psi,\psi) + b\|\psi\|^2$ com $a = %d/10$ e $b = %d$. Calcule o coeficiente do limitante inferior resultante $(1-a)m - b$ para $q_0 + \beta$. Arredonde para 2 casas decimais.`, m, a10, b),
			fmtFloat2(ans),
			fmt.Sprintf(`Usando $q_0 + \beta \ge (1-a)q_0 - b\|\psi\|^2$ e $q_0 \ge m\|\psi\|^2$, obtém-se o limitante inferior $(1-%d/10)(%d) - %d = %s$.`, a10, m, b, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "coeficiente do limitante inferior de energia",
				signConvention: "limitante relativo de forma KLMN com a < 1 preserva a semilimitação",
				coordinates:    "domínio de forma quadrática com norma do tipo Sobolev",
				modelValidity:  "forma de referência fechada e semilimitada e perturbação relativamente limitada em forma",
				limitingCase:   "o limitante permanece finito quando a se aproxima de 1 apenas se b for controlado; para a = 0, reduz-se a m - b",
			},
			pfacts("a10", a10, "m", m, "b", b))
	default:
		c := limit(1, 10)
		alpha := limit(1, 30)
		ans := -float64(alpha*alpha) / (4.0 * float64(c))
		return mkProblem("quadform_delta_bound_state", kp,
			fmt.Sprintf(`Para a forma de Friedrichs unidimensional de $H = -%d\,d^2/dx^2 - %d\,\delta(x)$, calcule sua energia de estado ligado $E_0 = -\alpha^2/(4c)$ com $c = %d$ e $\alpha = %d$. Arredonde para 2 casas decimais.`, c, alpha, c, alpha),
			fmtFloat2(ans),
			fmt.Sprintf(`A condição de compatibilização fornece $E_0 = -\alpha^2/(4c) = -%d^2/(4 \cdot %d) = %s$. A forma é fechável e semilimitada inferiormente, de modo que sua extensão de Friedrichs é o hamiltoniano delta autoadjunto.`, alpha, c, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energy",
				signConvention: "acoplamento delta atrativo alpha > 0 fornece energia de estado ligado negativa",
				coordinates:    "reta real com interação pontual na origem",
				modelValidity:  "forma quadrática cinética mais delta fechável em H^1(R)",
				limitingCase:   "E_0 tende a menos infinito quando alpha -> infinito e a zero quando alpha -> 0",
			},
			pfacts("c", c, "alpha", alpha))
	}
}

func genMollerScattering(kp int) generator.Problem {
	switch kp {
	case 1:
		N := limit(5, 60)
		r := limit(0, N)
		ans := N - r
		return mkProblem("moller_isometry_codim", kp,
			fmt.Sprintf(`Um operador de onda de Moller $\Omega_-$ é uma isometria cuja imagem tem dimensão $r = %d$ dentro de um espaço de Hilbert alvo de dimensão $N = %d$. Calcule a dimensão do complemento ortogonal de $\operatorname{Ran}\Omega_-$.`, r, N),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A identidade de isometria $\Omega_-^*\Omega_- = I$ preserva os produtos internos, e decompor o alvo fornece $\dim(\operatorname{Ran}\Omega_-)^\perp = N - r = %d - %d = %d$.`, N, r, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão do espaço de Hilbert",
				signConvention: "operador de onda isométrico com Omega*Omega = I",
				coordinates:    "subespaço de espalhamento assintótico dentro do espaço de Hilbert completo",
				modelValidity:  "espalhamento de curto alcance completo com operadores de onda puramente absolutamente contínuos",
				limitingCase:   "a codimensão é igual à dimensão do subespaço de estados ligados e se anula quando o espalhamento é completo",
			},
			pfacts("N", N, "r", r))
	case 2:
		C := limit(1, 20)
		R := limit(2, 6)
		alpha := limit(2, 5)
		ans := float64(C) * math.Pow(float64(R), float64(1-alpha))
		return mkProblem("moller_cook_integrand", kp,
			fmt.Sprintf(`Para um potencial de curto alcance $V(r) = -%d r^{-%d}$ em três dimensões, o integrando radial de Cook é $r|V(r)| = %d r^{1-%d}$. Avalie este integrando em $R = %d$. Arredonde para 4 casas decimais.`, C, alpha, C, alpha, R),
			fmtFloat4(ans),
			fmt.Sprintf(`A integral de Cook $\int r|V(r)|\,dr$ converge quando $\alpha > 1$. Em $R = %d$ o integrando é igual a $%d \cdot %d^{%d} = %s$.`, R, C, R, 1-alpha, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "integrando de Cook",
				signConvention: "integrando radial positivo r|V(r)| para uma cauda atrativa de curto alcance",
				coordinates:    "raio esférico r > 0 em três dimensões espaciais",
				modelValidity:  "potencial de lei de potência com cauda de Cook integrável alpha > 1",
				limitingCase:   "a integral de Cook diverge em alpha = 1 e decai mais rapidamente à medida que alpha aumenta",
			},
			pfacts("C", C, "R", R, "alpha", alpha))
	default:
		k := limit(1, 10)
		l := limit(0, 5)
		deg := limit(10, 170)
		delta := float64(deg) * math.Pi / 180.0
		ans := (4.0 * math.Pi / float64(k*k)) * float64(2*l+1) * math.Sin(delta) * math.Sin(delta)
		return mkProblem("moller_partial_cross_section", kp,
			fmt.Sprintf(`Um deslocamento de fase de espalhamento de onda parcial para momento angular $l = %d$ é $\delta_l = %d^\circ$ no número de onda $k = %d$. Calcule a seção de choque de onda parcial $\sigma_l = (4\pi/k^2)(2l+1)\sin^2\delta_l$. Arredonde para 4 casas decimais.`, l, deg, k),
			fmtFloat4(ans),
			fmt.Sprintf(`Convertendo $\delta_l = %d^\circ$ para radianos e substituindo, obtém-se $\sigma_l = (4\pi/%d)(2 \cdot %d + 1)\sin^2(%d^\circ) = %s$. A unitariedade da matriz S exige $0 \le \sin^2\delta_l \le 1$.`, deg, k*k, l, deg, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "área em unidades hbar = 1",
				signConvention: "deslocamento de fase positivo atrativo com seção de choque proporcional a sin^2(delta)",
				coordinates:    "decomposição em ondas parciais em coordenadas esféricas",
				modelValidity:  "onda parcial elástica de canal único com S unitária real = exp(2i delta)",
				limitingCase:   "a seção de choque se anula em delta = 0 e é máxima em delta = 90 graus",
			},
			pfacts("k", k, "l", l, "deg", deg))
	}
}

func genWienerFeynmanKac(kp int) generator.Problem {
	switch kp {
	case 1:
		d := pickInt([]int{1, 2})
		beta := limit(1, 40)
		ans := math.Pow(4.0*math.Pi*float64(beta), -0.5*float64(d))
		return mkProblem("kac_heat_kernel_diag", kp,
			fmt.Sprintf(`Para a difusão browniana padrão em $d = %d$ dimensões gerada pelo laplaciano $\Delta$, o núcleo de calor livre é $p_\beta(x,y) = (4\pi\beta)^{-d/2}\exp(-|x-y|^2/(4\beta))$. Calcule o valor diagonal $p_\beta(0,0)$ em $\beta = %d$. Arredonde para 4 casas decimais.`, d, beta),
			fmtFloat4(ans),
			fmt.Sprintf(`Na coincidência $|x-y| = 0$ a exponencial é 1, então $p_\beta(0,0) = (4\pi \cdot %d)^{-%d/2} = %s$.`, beta, d, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "volume inverso",
				signConvention: "núcleo de calor positivo normalizado para massa total unitária",
				coordinates:    "espaço euclidiano R^d com tempo de difusão beta > 0",
				modelValidity:  "processo de Wiener livre com gerador Delta e beta > 0",
				limitingCase:   "o núcleo decai como beta^{-d/2} para beta grande e diverge quando beta -> 0+ na coincidência",
			},
			pfacts("d", d, "beta", beta))
	case 2:
		d := limit(1, 10)
		t := limit(1, 50)
		ans := d * t
		return mkProblem("kac_quadratic_variation", kp,
			fmt.Sprintf(`Um movimento browniano padrão $B_s$ em $\mathbb{R}^d$ parte da origem com $d = %d$. Calcule o deslocamento quadrático esperado $\mathbb{E}[|B_t|^2]$ no tempo $t = %d$, usando $\mathbb{E}[|B_t|^2] = d t$.`, d, t),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Cada uma das $d = %d$ coordenadas independentes contribui com variância $t = %d$, então $\mathbb{E}[|B_t|^2] = dt = %d$.`, d, t, ans),
			physMeta{
				unit: "dimensionless", dimension: "comprimento ao quadrado",
				signConvention: "o movimento browniano parte de zero com coeficiente de difusão unitário",
				coordinates:    "caminho B_s no espaço de Wiener d-dimensional",
				modelValidity:  "marginal de dimensão finita da medida de Wiener com E[B_t^i B_t^j] = t delta_ij",
				limitingCase:   "o deslocamento quadrático esperado é linear no tempo e se anula em t = 0",
			},
			pfacts("d", d, "t", t))
	default:
		c := limit(1, 30)
		beta := limit(1, 15)
		ans := c * beta
		return mkProblem("kac_constant_potential_rate", kp,
			fmt.Sprintf(`Na representação de Feynman-Kac com potencial constante $V = %d$, a esperança é $\mathbb{E}[e^{-\beta V}] = e^{-\beta V}$. Calcule a taxa de decaimento $-\ln\mathbb{E}[e^{-\beta V}] = \beta V$ em $\beta = %d$.`, c, beta),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Com $V = %d$ constante e $\beta = %d$, $\mathbb{E}[e^{-\beta V}] = e^{-%d}$. Tomando menos o logaritmo natural, obtém-se $%d \cdot %d = %d$.`, c, beta, ans, beta, c, ans),
			physMeta{
				unit: "dimensionless", dimension: "taxa de decaimento exponencial",
				signConvention: "potencial positivo V > 0 dá peso de Feynman-Kac decrescente",
				coordinates:    "caminho browniano no intervalo de tempo [0,beta]",
				modelValidity:  "potencial constante limitado com coeficiente de difusão unitário",
				limitingCase:   "a taxa se anula quando beta -> 0 ou V -> 0 e é linear em ambos",
			},
			pfacts("c", c, "beta", beta))
	}
}

func genPathIntegrals(kp int) generator.Problem {
	switch kp {
	case 1:
		t := limit(1, 10)
		C := limit(1, 20)
		n := limit(1, 20)
		ans := float64(t*t*C) / (2.0 * float64(n))
		return mkProblem("path_trotter_bound", kp,
			fmt.Sprintf(`Para o produto de Trotter de primeira ordem no tempo $t = %d$ em $n = %d$ fatias com norma do comutador $\|[A,B]\| = %d$ e $\hbar = 1$, calcule o limitante do erro de separação $\frac{t^2\|[A,B]\|}{2n}$. Arredonde para 4 casas decimais.`, t, n, C),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo, obtém-se $\frac{%d^2 \cdot %d}{2 \cdot %d} = \frac{%d}{%d} = %s$. O erro decresce como $1/n$ para $t$ fixo.`, t, C, n, t*t*C, 2*n, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "limitante de erro do operador",
				signConvention: "produto de Lie-Trotter de primeira ordem com hbar = 1",
				coordinates:    "intervalo de tempo finito [0,t] dividido em n fatias iguais",
				modelValidity:  "operadores separados autoadjuntos suaves com norma do comutador limitada",
				limitingCase:   "o limitante se anula quando t -> 0 ou n -> infinito; a separação de Strang melhora para O(t^3/n^2)",
			},
			pfacts("t", t, "C", C, "n", n))
	case 2:
		m := limit(1, 20)
		dx := limit(1, 10)
		t := limit(1, 12)
		ans := float64(m*dx*dx) / (2.0 * float64(t))
		return mkProblem("path_free_action", kp,
			fmt.Sprintf(`Para uma partícula livre de massa $m = %d$ viajando entre $x_i = 0$ e $x_f = %d$ ao longo do tempo euclidiano $t = %d$ (com $\hbar = 1$), calcule a ação clássica $S_{\text{cl}} = m(x_f-x_i)^2/(2t)$. Arredonde para 4 casas decimais.`, m, dx, t),
			fmtFloat4(ans),
			fmt.Sprintf(`O propagador euclidiano livre carrega a fase $e^{-S_{\text{cl}}}$ com $S_{\text{cl}} = %d \cdot (%d)^2/(2 \cdot %d) = %s$.`, m, dx, t, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "ação em unidades hbar = 1",
				signConvention: "ação euclidiana positiva para deslocamento real",
				coordinates:    "caminho de configuração unidimensional de 0 a x_f",
				modelValidity:  "partícula livre não relativística com massa constante",
				limitingCase:   "a ação se anula para deslocamento nulo e diverge quando t -> 0",
			},
			pfacts("m", m, "dx", dx, "t", t))
	default:
		m := limit(1, 20)
		dx := limit(1, 10)
		dt := limit(1, 12)
		ans := float64(m*dx*dx) / float64(dt)
		return mkProblem("path_midpoint_excess", kp,
			fmt.Sprintf(`Uma perturbação de caminho no ponto médio de uma partícula livre de massa $m = %d$ tem desvio $\delta x = %d$ no ponto médio de uma fatia de duração $\Delta t = %d$ (com $\hbar = 1$). Calcule o excesso de ação quadrático $\delta S = m(\delta x)^2/\Delta t$. Arredonde para 4 casas decimais.`, m, dx, dt),
			fmtFloat4(ans),
			fmt.Sprintf(`Expandindo a ação em torno do caminho retilíneo clássico obtém-se $\delta S = %d \cdot %d^2/%d = %s$. A fase estacionária quando $\hbar \to 0$ suprime caminhos não estacionários por esse fator quadrático.`, m, dx, dt, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "ação em unidades hbar = 1",
				signConvention: "excesso de ação positivo para um desvio no ponto médio em relação ao caminho clássico",
				coordinates:    "caminho linear por partes com uma excursão no ponto médio",
				modelValidity:  "ação livre quadrática e pequena perturbação no ponto médio",
				limitingCase:   "o excesso se anula para o caminho clássico dx = 0 e cresce quadraticamente com o desvio",
			},
			pfacts("m", m, "dx", dx, "dt", dt))
	}
}
