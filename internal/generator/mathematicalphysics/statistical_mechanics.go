package mathematicalphysics

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func statisticalMechanicsConcepts() []mpGen {
	return []mpGen{
		{id: "mathphys.sm.lattice_gibbs", label: "Modelos de spin em rede e medidas de Gibbs em volume finito", gen: genLatticeGibbs},
		{id: "mathphys.sm.dlr_equations", label: "Estados de Gibbs em volume infinito e equações DLR", gen: genDLR},
		{id: "mathphys.sm.thermodynamic_limit", label: "Existência do limite termodinâmico para a energia livre", gen: genThermodynamicLimit},
		{id: "mathphys.sm.transfer_matrix", label: "Solução por matriz de transferência do modelo de Ising unidimensional", gen: genTransferMatrix},
		{id: "mathphys.sm.peierls_argument", label: "Argumento de contorno de Peierls para a transição de fase do Ising 2D", gen: genPeierlsArgument},
		{id: "mathphys.sm.high_temp_cluster", label: "Expansões em alta temperatura e de aglomerados", gen: genHighTempCluster},
		{id: "mathphys.sm.griffiths_fkg", label: "Desigualdades de correlação: Griffiths e FKG", gen: genGriffithsFKG},
		{id: "mathphys.sm.lee_yang", label: "Teorema do círculo de Lee-Yang e analiticidade da energia livre", gen: genLeeYang},
		{id: "mathphys.sm.block_spin_rg", label: "Grupo de renormalização no espaço real e coarse graining", gen: genBlockSpinRG},
		{id: "mathphys.sm.rg_universality", label: "Pontos fixos do GR, dimensões de escala e universalidade", gen: genRGUniversality},
	}
}

func genLatticeGibbs(kp int) generator.Problem {
	switch kp {
	case 1:
		Lx := limit(2, 20)
		Ly := limit(2, 20)
		ans := Lx*(Ly-1) + Ly*(Lx-1)
		return mkProblem("lattice_gibbs_bonds", kp,
			fmt.Sprintf(`Uma rede retangular aberta tem $L_x = %d$ sítios na horizontal e $L_y = %d$ sítios na vertical com apenas ligações entre vizinhos mais próximos. Calcule o número de ligações internas entre vizinhos mais próximos sem contar duas vezes.`, Lx, Ly),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`As ligações horizontais somam $L_x(L_y-1) = %d \cdot %d = %d$ e as verticais somam $L_y(L_x-1) = %d \cdot %d = %d$. A soma é $%d$.`, Lx, Ly-1, Lx*(Ly-1), Ly, Lx-1, Ly*(Lx-1), ans),
			physMeta{
				unit: "dimensionless", dimension: "contagem de ligações",
				signConvention: "cada par de vizinhos mais próximos contado uma vez",
				coordinates:    "rede quadrada aberta Lx por Ly",
				modelValidity:  "rede hipercúbica planar finita com condições de contorno abertas",
				limitingCase:   "uma placa 2 por 2 tem quatro ligações e uma cadeia 1 por Ly tem Ly-1 ligações",
			},
			pfacts("Lx", Lx, "Ly", Ly))
	case 2:
		beta := limit(1, 4)
		Delta := limit(1, 5)
		g := limit(1, 5)
		p0 := 1.0 / (1.0 + float64(g)*math.Exp(-float64(beta*Delta)))
		return mkProblem("lattice_gibbs_boltzmann_prob", kp,
			fmt.Sprintf(`Um sistema de spin finito de dois níveis tem energia do estado fundamental $0$ com degenerescência $1$ e energia do estado excitado $\Delta = %d$ com degenerescência $g = %d$. Na temperatura inversa $\beta = %d$, calcule a probabilidade de Boltzmann do estado fundamental. Arredonde para 4 casas decimais.`, Delta, g, beta),
			fmtFloat4(p0),
			fmt.Sprintf(`A função de partição é $Z = 1 + %d e^{-%d \cdot %d}$, então $p_0 = 1/(1 + %d e^{-%d}) = %s$. As somas de partição em volume finito são finitas e analíticas em $\beta$.`, g, beta, Delta, g, beta*Delta, fmtFloat4(p0)),
			physMeta{
				unit: "dimensionless", dimension: "probability",
				signConvention: "pesos de Boltzmann exp(-beta E) com beta > 0",
				coordinates:    "espaço de configurações de spin de dimensão finita",
				modelValidity:  "distribuição de Gibbs em volume finito com dois níveis de energia",
				limitingCase:   "p0 tende a 1 quando beta -> infinito e a 1/(1+g) quando beta -> 0",
			},
			pfacts("beta", beta, "Delta", Delta, "g", g))
	default:
		a := limit(1, 8)
		b := limit(1, 8)
		c := limit(1, 8)
		d := limit(1, 8)
		for a*d == b*c {
			d = limit(1, 8)
			if d == c {
				d++
			}
		}
		p := float64(a) / float64(a+b)
		q := float64(c) / float64(c+d)
		ans := p*math.Log(p/q) + (1-p)*math.Log((1-p)/(1-q))
		if ans < 0 {
			ans = 0
		}
		return mkProblem("lattice_gibbs_kl_excess", kp,
			fmt.Sprintf(`Uma distribuição de teste em dois estados atribui pesos $%d$ e $%d$, enquanto uma distribuição de Gibbs de volume finito atribui pesos $%d$ e $%d$. Calcule o excesso de Kullback-Leibler $D(\nu\|\mu) = p\ln(p/q) + (1-p)\ln((1-p)/(1-q))$ em nats. Arredonde para 4 casas decimais.`, a, b, c, d),
			fmtFloat4(ans),
			fmt.Sprintf(`A normalização fornece $p = %d/%d$ e $q = %d/%d$. A avaliação da entropia relativa fornece $%s$ nats, que é o excesso de energia livre variacional de Gibbs em relação ao estado de Gibbs minimizante.`, a, a+b, c, c+d, fmtFloat4(ans)),
			physMeta{
				unit: "nats", dimension: "entropia relativa",
				signConvention: "divergência de Kullback-Leibler não negativa D(nu||mu)",
				coordinates:    "simplexo de probabilidade em dois estados de spin",
				modelValidity:  "medida de Gibbs discreta finita e pesos de teste positivos",
				limitingCase:   "o excesso se anula se, e somente se, a distribuição de teste for igual à distribuição de Gibbs",
			},
			pfacts("a", a, "b", b, "c", c, "d", d))
	}
}

func genDLR(kp int) generator.Problem {
	switch kp {
	case 1:
		q := limit(1, 30)
		S := limit(-6, 6)
		if S == 0 {
			S = 1
		}
		K := float64(q) / 10.0
		ans := math.Tanh(K * float64(S))
		return mkProblem("dlr_single_site_expectation", kp,
			fmt.Sprintf(`Em uma especificação DLR de Ising de alcance finito com acoplamento $\beta J = %d/10$, um sítio tem soma de spins vizinhos $\sum_{y\sim 0}\eta_y = %d$. Calcule a esperança condicional de um único sítio $\gamma_0(+1)-\gamma_0(-1) = \tanh(\beta J \sum\eta_y)$. Arredonde para 4 casas decimais.`, q, S),
			fmtFloat4(ans),
			fmt.Sprintf(`A média condicional é $\tanh((%d/10) \cdot %d) = \tanh(%s) = %s$. Esta especificação local define as equações DLR para um estado de Gibbs de volume infinito.`, q, S, fmtFloat2(K*float64(S)), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "esperança condicional do spin",
				signConvention: "spin de um único sítio sigma_0 em {-1,+1} com acoplamento positivo",
				coordinates:    "um sítio da rede condicionado ao seu conjunto finito de vizinhos",
				modelValidity:  "especificação de Gibbs de Ising ferromagnética de alcance finito com soma de vizinhos finita",
				limitingCase:   "a esperança se anula quando a soma dos vizinhos é zero e se aproxima de sign(S) a baixa temperatura",
			},
			pfacts("q", q, "S", S))
	case 2:
		q := limit(1, 30)
		S := limit(-6, 6)
		if S == 0 {
			S = 1
		}
		K := float64(q) / 10.0
		pPlus := 1.0 / (1.0 + math.Exp(-2.0*K*float64(S)))
		return mkProblem("dlr_conditional_probability", kp,
			fmt.Sprintf(`Em um sítio com acoplamento $\beta J = %d/10$ e soma de spins vizinhos $%d$, calcule a probabilidade condicional $\gamma_0(\sigma_0=+1\mid\eta) = (1+\tanh(\beta J\sum\eta_y))/2$. Arredonde para 4 casas decimais.`, q, S),
			fmtFloat4(pPlus),
			fmt.Sprintf(`A média condicional é $\tanh(%s)$, então $\gamma_0(+1\mid\eta) = 1/(1+e^{-2 \cdot %s}) = %s$. A consistência dos núcleos aninhados é a identidade DLR $\gamma_\Lambda\gamma_\Delta = \gamma_\Lambda$.`, fmtFloat2(K*float64(S)), fmtFloat2(K*float64(S)), fmtFloat4(pPlus)),
			physMeta{
				unit: "dimensionless", dimension: "probabilidade condicional",
				signConvention: "probabilidade de spin positivo em uma especificação ferromagnética",
				coordinates:    "spin do sítio condicionado à configuração dos vizinhos",
				modelValidity:  "probabilidade condicional regular de uma especificação de Gibbs de alcance finito",
				limitingCase:   "a probabilidade é igual a 1/2 para soma de vizinhos nula e se aproxima de 0 ou 1 a baixa temperatura",
			},
			pfacts("q", q, "S", S))
	default:
		m0 := limit(1, 20)
		a := limit(0, 10)
		ans := float64(m0) * float64(2*a-10) / 10.0
		return mkProblem("dlr_phase_coexistence_magnetization", kp,
			fmt.Sprintf(`Um estado DLR não extremal é a mistura convexa $\mu = \alpha\mu^+ + (1-\alpha)\mu^-$ com $\alpha = %d/10$. As fases puras têm magnetizações espontâneas $+m_0$ e $-m_0$ com $m_0 = %d$. Calcule a magnetização $m = (2\alpha-1)m_0$. Arredonde para 2 casas decimais.`, a, m0),
			fmtFloat2(ans),
			fmt.Sprintf(`Com $\alpha = %d/10$, $2\alpha-1 = %d/10$. Multiplicando por $m_0 = %d$ obtém-se $m = %s$. A não unicidade de tais misturas DLR sinaliza coexistência de fases.`, a, 2*a-10, m0, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "magnetização por sítio",
				signConvention: "fases com quebra de simetria de igual magnitude e magnetização oposta",
				coordinates:    "espaço de configurações de spin de volume infinito",
				modelValidity:  "combinação convexa de dois estados DLR extremais na coexistência",
				limitingCase:   "a magnetização se anula em alpha = 1/2 e atinge mais ou menos m0 nos extremos",
			},
			pfacts("m0", m0, "a", a))
	}
}

func genThermodynamicLimit(kp int) generator.Problem {
	switch kp {
	case 1:
		d := limit(2, 10)
		L := limit(5, 50)
		ans := float64(2*d) / float64(L)
		return mkProblem("thermo_limit_surface_ratio", kp,
			fmt.Sprintf(`Para um cubo $d$-dimensional de lado $L$ com $d = %d$ e $L = %d$, calcule a razão aresta superfície-volume $2d/L$. Arredonde para 4 casas decimais.`, d, L),
			fmtFloat4(ans),
			fmt.Sprintf(`A fronteira de aresta de um cubo $d$-dimensional tem tamanho $2d L^{d-1}$, enquanto seu volume é $L^d$. A razão é $2d/L = 2 \cdot %d / %d = %s$, que se anula quando $L \to \infty$.`, d, L, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "comprimento inverso",
				signConvention: "razão positiva entre fronteira de aresta e volume",
				coordinates:    "caixa cúbica d-dimensional de lado L",
				modelValidity:  "caixa de rede hipercúbica com fronteira de aresta que se anula em relação ao volume",
				limitingCase:   "a razão tende a zero conforme L cresce e diminui com a dimensão espacial para L fixo",
			},
			pfacts("d", d, "L", L))
	case 2:
		d := limit(2, 4)
		L := limit(2, 10)
		k := limit(2, 10)
		ans := ipowInt(k, d)
		return mkProblem("thermo_limit_subcube_count", kp,
			fmt.Sprintf(`Um cubo $d$-dimensional de lado $kL$ é ladrilhado por subcubos de lado $L$, com $d = %d$, $L = %d$ e $k = %d$. Calcule o número de subcubos produzidos pelo ladrilhamento.`, d, L, k),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Ao longo de cada uma das $d = %d$ direções o cubo se divide em $k = %d$ intervalos. Assim, o ladrilhamento contém $k^d = %d^%d = %d$ subcubos, fornecendo a contagem de erros de ligação usada na subaditividade de Fekete.`, d, k, k, d, ans),
			physMeta{
				unit: "dimensionless", dimension: "contagem de subcubos",
				signConvention: "contagem inteira positiva de subblocos iguais",
				coordinates:    "ladrilhamento cúbico d-dimensional",
				modelValidity:  "ladrilhamento exato de B_(kL) por cópias transladadas de B_L",
				limitingCase:   "o ladrilhamento linear em d = 1 tem k subcubos e o ladrilhamento cúbico cresce como k^3",
			},
			pfacts("d", d, "L", L, "k", k))
	default:
		d := limit(1, 6)
		J := limit(1, 10)
		h := limit(-15, 15)
		ans := -d*J - absInt(h)
		return mkProblem("thermo_limit_ising_ground_energy", kp,
			fmt.Sprintf(`Para o hamiltoniano de Ising ferromagnético $H = -J\sum_{\langle i,j\rangle}\sigma_i\sigma_j - h\sum_i\sigma_i$ em uma rede hipercúbica $d$-dimensional com coordenação $2d$, tome $d = %d$, $J = %d$ e $h = %d$. Calcule a energia do estado fundamental por sítio.`, d, J, h),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Cada uma das $d$ ligações por sítio contribui com $-J$ e o campo alinha todos os spins para dar $-|h|$. Assim, $e_{gs} = -dJ - |h| = -%d \cdot %d - %d = %d$. Isso fornece limites termodinâmicos exatos de energia por sítio.`, d, J, absInt(h), ans),
			physMeta{
				unit: "dimensionless", dimension: "energia por sítio",
				signConvention: "ferromagnético J > 0 com H = -J soma sigma_i sigma_j - h soma sigma_i",
				coordinates:    "densidade de energia por sítio em rede hipercúbica d-dimensional",
				modelValidity:  "interações de Ising de alcance finito e invariantes por translação",
				limitingCase:   "campo nulo deixa -dJ e campo forte diminui a energia linearmente em |h|",
			},
			pfacts("d", d, "J", J, "h", h))
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func genTransferMatrix(kp int) generator.Problem {
	switch kp {
	case 1:
		q := limit(1, 30)
		p := limit(-30, 30)
		K := float64(q) / 10.0
		H := float64(p) / 10.0
		ans := 2.0 * math.Exp(K) * math.Cosh(H)
		return mkProblem("transfer_matrix_trace", kp,
			fmt.Sprintf(`Para a matriz de transferência de Ising 2 por 2 com entradas diagonais $e^{\beta J \pm \beta h}$ e entradas fora da diagonal $e^{-\beta J}$, tome $\beta J = %d/10$ e $\beta h = %d/10$. Calcule $\operatorname{Tr} T$, que é a função de partição de um anel periódico de um spin. Arredonde para 4 casas decimais.`, q, p),
			fmtFloat4(ans),
			fmt.Sprintf(`O traço é $e^{K+H}+e^{K-H} = 2e^{K}\cosh H = 2e^{%s}\cosh(%s) = %s$.`, fmtFloat2(K), fmtFloat2(H), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "função de partição",
				signConvention: "matriz de transferência T_ab = exp(K ab + H(a+b)/2) na convenção simétrica padrão",
				coordinates:    "cadeia de spins unidimensional com fronteira periódica",
				modelValidity:  "modelo de Ising 1D de vizinhos mais próximos com acoplamento e campo finitos",
				limitingCase:   "o traço tende a 2 em K = H = 0 e cresce exponencialmente com K",
			},
			pfacts("q", q, "p", p))
	case 2:
		a := limit(1, 30)
		b := limit(5, 25)
		K := float64(a) / float64(b)
		ans := math.Log(2.0 * math.Cosh(K))
		return mkProblem("transfer_matrix_free_energy", kp,
			fmt.Sprintf(`Para o modelo de Ising unidimensional a campo nulo com acoplamento $\beta J = K = %d/%d$, o maior autovalor da matriz de transferência é $\lambda_+ = 2\cosh K$. Calcule a energia livre por spin $\psi = \ln \lambda_+$. Arredonde para 4 casas decimais.`, a, b),
			fmtFloat4(ans),
			fmt.Sprintf(`A avaliação dá $\psi = \ln(2\cosh(%d/%d)) = \ln(2\cosh(%s)) = %s$. A positividade de Perron-Frobenius torna $\psi$ analítica para beta finito.`, a, b, fmtFloat4(K), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energia livre por spin em unidades kT",
				signConvention: "campo magnético nulo e acoplamento positivo beta J > 0",
				coordinates:    "limite termodinâmico de uma cadeia de Ising unidimensional",
				modelValidity:  "matriz de transferência de Ising 1D de alcance finito com autovalor de Perron positivo",
				limitingCase:   "psi tende a log 2 em alta temperatura e a K + log(1+e^{-2K}) em baixa temperatura",
			},
			pfacts("a", a, "b", b))
	default:
		a := limit(5, 30)
		b := limit(5, 20)
		r := limit(1, 4)
		K := float64(a) / float64(b)
		ans := math.Pow(math.Tanh(K), float64(r))
		return mkProblem("transfer_matrix_correlation", kp,
			fmt.Sprintf(`Para o modelo de Ising unidimensional infinito a campo nulo com $\beta J = %d/%d$, a correlação de dois pontos é $\langle\sigma_0\sigma_r\rangle = \tanh^r(\beta J)$. Calcule essa correlação na separação $r = %d$. Arredonde para 4 casas decimais.`, a, b, r),
			fmtFloat4(ans),
			fmt.Sprintf(`Com $\tanh(\beta J) = \tanh(%s)$, elevar à potência $r = %d$ dá $%s$. O comprimento de correlação cresce como $1/|\ln\tanh(\beta J)|$ em baixa temperatura.`, fmtFloat4(K), r, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "correlação spin-spin",
				signConvention: "correlação positiva ferromagnética sigma_0 sigma_r",
				coordinates:    "cadeia de Ising unidimensional infinita a campo nulo",
				modelValidity:  "grelha de spins de Ising 1D de vizinhos mais próximos com beta J > 0 finito",
				limitingCase:   "a correlação é igual a 1 em r = 0 e decai exponencialmente em grandes separações, sem transição de fase a temperatura finita em 1D",
			},
			pfacts("a", a, "b", b, "r", r))
	}
}

func genPeierlsArgument(kp int) generator.Problem {
	switch kp {
	case 1:
		J := limit(1, 20)
		L := 2 * limit(2, 20)
		ans := 2 * J * L
		return mkProblem("peierls_energy_penalty", kp,
			fmt.Sprintf(`Um contorno de Peierls na rede quadrada dual tem comprimento par $|\gamma| = %d$ e separa um aglomerado de spins invertidos de sua vizinhança. Com acoplamento $J = %d$, calcule a penalidade de energia $\Delta E = 2J|\gamma|$.`, L, J),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Cada ligação de fronteira contribui com $2J$ para a diferença de energia, então $\Delta E = 2 \cdot %d \cdot %d = %d$. Em d >= 2, o comprimento mínimo de contorno é 4 em torno de um único spin invertido.`, J, L, ans),
			physMeta{
				unit: "dimensionless", dimension: "energy",
				signConvention: "ferromagnético J > 0 e custo de energia positivo de um aglomerado invertido",
				coordinates:    "contorno da rede quadrada dual envolvendo a origem",
				modelValidity:  "expansão de contornos de Peierls em Z^2 com acoplamento finito J",
				limitingCase:   "a penalidade cresce linearmente com o perímetro e é mínima para uma plaqueta de quatro ligações",
			},
			pfacts("J", J, "L", L))
	case 2:
		q := limit(1, 20)
		J := limit(1, 20)
		L := 2 * limit(2, 15)
		beta := float64(q) / 10.0
		ans := 2.0 * beta * float64(J*L)
		return mkProblem("peierls_probability_exponent", kp,
			fmt.Sprintf(`Um contorno de Peierls de comprimento par $|\gamma| = %d$ tem probabilidade limitada por $e^{-2\beta J|\gamma|}$. Com $\beta = %d/10$ e $J = %d$, calcule o expoente positivo $2\beta J|\gamma|$ que aparece nesse limite. Arredonde para 4 casas decimais.`, L, q, J),
			fmtFloat4(ans),
			fmt.Sprintf(`O expoente é $2 \cdot (%d/10) \cdot %d \cdot %d = %s$. Assim, a probabilidade do contorno é no máximo $e^{-%s}$.`, q, J, L, fmtFloat4(ans), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "expoente do limite de probabilidade",
				signConvention: "expoente positivo para o limite superior decrescente exp(-2 beta J |gamma|)",
				coordinates:    "Ising em volume finito com condições de contorno positivas",
				modelValidity:  "estimativa rigorosa de contornos de Peierls para contornos finitos em Z^2",
				limitingCase:   "o expoente cresce linearmente com beta, J e o perímetro, tornando contornos grandes improváveis",
			},
			pfacts("q", q, "J", J, "L", L))
	default:
		b := limit(1, 10)
		j := limit(1, 5)
		K := float64(b*j) / 10.0
		ans := 3.0 * math.Exp(-2.0*K)
		return mkProblem("peierls_convergence_parameter", kp,
			fmt.Sprintf(`Para uma expansão de contornos de Peierls em 2D, o parâmetro de convergência é $x = 3e^{-2\beta J}$. Com $\beta = %d/10$ e $J = %d$, calcule $x$. Arredonde para 4 casas decimais.`, b, j),
			fmtFloat4(ans),
			fmt.Sprintf(`O produto é $\beta J = %s$, então $x = 3e^{-2 \cdot %s} = %s$. A soma convergente de contornos exige $x < 1$, o que fornece um limiar rigoroso de baixa temperatura.`, fmtFloat4(K), fmtFloat4(K), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "parâmetro de convergência",
				signConvention: "parâmetro positivo da série que exige x < 1 para convergência",
				coordinates:    "expansão de contornos de Peierls a baixa temperatura em Z^2",
				modelValidity:  "modelo de Ising ferromagnético de vizinhos mais próximos com beta J positivo",
				limitingCase:   "x decresce exponencialmente conforme beta J cresce e x >= 1 não estabelece ordenamento",
			},
			pfacts("b", b, "j", j))
	}
}

func genHighTempCluster(kp int) generator.Problem {
	switch kp {
	case 1:
		b := limit(1, 10)
		j := limit(1, 5)
		L := 2 * limit(2, 8)
		K := float64(b*j) / 10.0
		ans := math.Pow(math.Tanh(K), float64(L))
		return mkProblem("high_temp_contour_weight", kp,
			fmt.Sprintf(`Na expansão gráfica de alta temperatura do modelo de Ising em $\beta J = %d \cdot %d / 10 = %s$, um contorno fechado par de comprimento $L = %d$ carrega peso $t^L$ com $t = \tanh(\beta J)$. Calcule esse peso. Arredonde para 4 casas decimais.`, b, j, fmtFloat4(K), L),
			fmtFloat4(ans),
			fmt.Sprintf(`Primeiro $t = \tanh(%s) = %s$. Elevar ao comprimento $L = %d$ dá $%s$, o que suprime subgrafos pares longos em alta temperatura.`, fmtFloat4(K), fmtFloat4(math.Tanh(K)), L, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "peso da expansão gráfica",
				signConvention: "parâmetro positivo de alta temperatura t = tanh(beta J) para beta J > 0",
				coordinates:    "subgrafos pares da rede de Ising quadrada",
				modelValidity:  "expansão gráfica de alta temperatura longe do ponto crítico",
				limitingCase:   "o peso tende a zero conforme a temperatura cresce e se aproxima de 1 em baixa temperatura",
			},
			pfacts("b", b, "j", j, "L", L))
	case 2:
		n := limit(2, 6)
		a := limit(1, 10)
		w := float64(a) / 10.0
		bound := float64(ipowInt(n, n-2)) * math.Pow(w, float64(n))
		return mkProblem("high_temp_penrose_tree_bound", kp,
			fmt.Sprintf(`Para $n = %d$ polímeros de peso igual $w = %d/10$ cujo grafo de incompatibilidade é completo, o limite de Penrose por árvores é $|\phi^T| \le n^{n-2}w^n$. Calcule esse limite. Arredonde para 4 casas decimais.`, n, a),
			fmtFloat4(bound),
			fmt.Sprintf(`Um grafo completo em $n = %d$ vértices tem $n^{n-2} = %d$ árvores geradoras pela fórmula de Cayley. Multiplicando por $w^n = (%d/10)^%d$ obtém-se $%s$.`, n, ipowInt(n, n-2), a, n, fmtFloat4(bound)),
			physMeta{
				unit: "dimensionless", dimension: "limite do coeficiente de Ursell",
				signConvention: "majorante não negativo por árvores para pesos de polímeros",
				coordinates:    "grafo de incompatibilidade sobre espécies de polímeros",
				modelValidity:  "sistema finito de polímeros com pesos não negativos e limite de Penrose por árvores",
				limitingCase:   "o limite cresce com a conectividade e se anula conforme os pesos se anulam",
			},
			pfacts("n", n, "a", a))
	default:
		d := limit(1, 50)
		radius := 1.0 / (float64(2*d+1) * math.E)
		return mkProblem("high_temp_kotecky_preiss_radius", kp,
			fmt.Sprintf(`Para um gás de polímeros em rede na dimensão $d = %d$, o critério de convergência de Kotecky-Preiss garante convergência quando as atividades dos polímeros satisfazem $|w| \le 1/((2d+1)e)$. Calcule esse raio. Arredonde para 4 casas decimais.`, d),
			fmtFloat4(radius),
			fmt.Sprintf(`Substituindo $d = %d$ obtém-se $|w| \le 1/((%d + 1)e) = %s$. O fator $e$ vem do peso do aglomerado exponencial na ressoma do grafo de árvore.`, d, 2*d, fmtFloat4(radius)),
			physMeta{
				unit: "dimensionless", dimension: "raio de atividade do polímero",
				signConvention: "raio de convergência positivo para a atividade absoluta do polímero",
				coordinates:    "modelo de polímero em rede em d dimensões espaciais",
				modelValidity:  "critério de pequena atividade de Kotecky-Preiss para expansões de aglomerados convergentes",
				limitingCase:   "o raio diminui à medida que a dimensão da rede e a coordenação aumentam",
			},
			pfacts("d", d))
	}
}

func genGriffithsFKG(kp int) generator.Problem {
	switch kp {
	case 1:
		q := limit(1, 15)
		p := limit(1, 15)
		K := float64(q) / 10.0
		H := float64(p) / 10.0
		den := math.Cosh(2*H) + math.Exp(-2*K)
		ans := math.Sinh(2*H) / den
		return mkProblem("griffiths_ferro_single_spin", kp,
			fmt.Sprintf(`Dois spins de Ising ferromagnéticos têm hamiltoniano $H = -J\sigma_1\sigma_2 - h(\sigma_1+\sigma_2)$ com $\beta J = %d/10$ e $\beta h = %d/10$. Calcule a esperança de um único spin $\langle\sigma_1\rangle = \sinh(2\beta h)/(\cosh(2\beta h)+e^{-2\beta J})$. Arredonde para 4 casas decimais.`, q, p),
			fmtFloat4(ans),
			fmt.Sprintf(`Com $K = %d/10$ e $H = %d/10$, $\langle\sigma_1\rangle = \sinh(%s)/(\cosh(%s)+e^{-%s}) = %s$. A positividade reflete a primeira desigualdade de Griffiths para campos positivos.`, q, p, fmtFloat2(2*H), fmtFloat2(2*H), fmtFloat2(2*K), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "esperança do spin",
				signConvention: "J ferromagnético > 0 e campo positivo h > 0 dão magnetização positiva",
				coordinates:    "estado de Ising de dois spins com campos aplicados iguais",
				modelValidity:  "modelo de Ising ferromagnético finito com acoplamentos e campos não negativos",
				limitingCase:   "a esperança tende a zero quando H -> 0 e a 1 quando H -> infinito",
			},
			pfacts("q", q, "p", p))
	case 2:
		b := limit(1, 15)
		j := limit(1, 4)
		K := float64(b*j) / 10.0
		ans := 4.0 * K
		return mkProblem("griffiths_fkg_lattice_ratio", kp,
			fmt.Sprintf(`Para pesos de Ising ferromagnéticos de dois spins com acoplamento $\beta J = %d \cdot %d / 10 = %s$, calcule o logaritmo da razão de rede FKG $\ln[\mu(++ )\mu(--)/(\mu(+-)\mu(-+))]$, que é igual a $4\beta J$. Arredonde para 4 casas decimais.`, b, j, fmtFloat4(K)),
			fmtFloat4(ans),
			fmt.Sprintf(`Os quatro pesos carregam exponenciais $K(++ )$, $K(--)$, $-K(+-)$ e $-K(-+)$, então a razão logarítmica é $K+K+K+K = 4%s = %s$. Ela é não negativa precisamente para $K \ge 0$ ferromagnético.`, fmtFloat4(K), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "logaritmo da razão FKG",
				signConvention: "razão logarítmica da condição de rede não negativa para acoplamento ferromagnético J > 0",
				coordinates:    "espaço de configuração de dois spins de Ising vizinhos",
				modelValidity:  "medida de Ising ferromagnética de alcance finito com campos arbitrários",
				limitingCase:   "a razão logarítmica se anula na temperatura infinita e cresce linearmente com beta J",
			},
			pfacts("b", b, "j", j))
	default:
		q := limit(1, 15)
		p := limit(1, 15)
		K := float64(q) / 10.0
		H := float64(p) / 10.0
		den := math.Cosh(2*H) + math.Exp(-2*K)
		m1 := math.Sinh(2*H) / den
		m12 := (math.Cosh(2*H) - math.Exp(-2*K)) / den
		ans := m12 - m1*m1
		if ans < 0 && ans > -1e-12 {
			ans = 0
		}
		return mkProblem("griffiths_covariance_margin", kp,
			fmt.Sprintf(`Para o modelo de Ising ferromagnético de dois spins com $\beta J = %d/10$ e campos iguais $\beta h = %d/10$, calcule a covariância $\operatorname{Cov}(\sigma_1,\sigma_2) = \langle\sigma_1\sigma_2\rangle - \langle\sigma_1\rangle^2$. Arredonde para 4 casas decimais.`, q, p),
			fmtFloat4(ans),
			fmt.Sprintf(`Aqui $\langle\sigma_1\sigma_2\rangle = (\cosh 2H - e^{-2K})/(\cosh 2H + e^{-2K}) = %s$ e $\langle\sigma_1\rangle = %s$. Subtraindo o quadrado obtém-se a covariância de Griffiths não negativa $%s$.`, fmtFloat4(m12), fmtFloat4(m1), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "covariância dos spins",
				signConvention: "covariância GKS-II positiva para acoplamentos ferromagnéticos",
				coordinates:    "medida de Gibbs de Ising de dois spins com campos iguais",
				modelValidity:  "modelo de Ising ferromagnético finito com campo positivo",
				limitingCase:   "a covariância se anula quando o acoplamento K -> 0 e cresce com K",
			},
			pfacts("q", q, "p", p))
	}
}

func genLeeYang(kp int) generator.Problem {
	switch kp {
	case 1:
		b := limit(1, 60)
		j := limit(1, 4)
		K := float64(b*j) / 10.0
		theta := math.Acos(-math.Exp(-2.0 * K))
		return mkProblem("lee_yang_zero_angle", kp,
			fmt.Sprintf(`Para o anel de Ising periódico de dois spins com fugacidade $z$, o polinômio de Lee-Yang é $P(z) = z^2 + 2e^{-2K}z + 1$ com $K = %d \cdot %d / 10 = %s$. Suas raízes são $e^{\pm i\theta}$ com $\theta = \arccos(-e^{-2K})$. Calcule $\theta$ em radianos. Arredonde para 4 casas decimais.`, b, j, fmtFloat4(K)),
			fmtFloat4(theta),
			fmt.Sprintf(`Como $\cos\theta = -e^{-2K} = %s$, $\theta = \arccos(%s) = %s$ radianos. Todos os zeros estão sobre a circunferência unitária, como exige o teorema de Lee-Yang para acoplamento ferromagnético.`, fmtFloat4(math.Exp(-2*K)), fmtFloat4(-math.Exp(-2*K)), fmtFloat4(theta)),
			physMeta{
				unit: "radians", dimension: "ângulo do zero de Lee-Yang",
				signConvention: "raízes na circunferência unitária em exp(+/- i theta) com theta em [0,pi]",
				coordinates:    "plano de fugacidade complexa restrito à circunferência unitária",
				modelValidity:  "grafo de Ising periódico ferromagnético de dois spins com K > 0",
				limitingCase:   "theta tende a pi quando K -> 0 e a pi/2 quando K -> infinito",
			},
			pfacts("b", b, "j", j))
	case 2:
		b := limit(1, 60)
		j := limit(1, 4)
		K := float64(b*j) / 10.0
		im := math.Sqrt(1.0 - math.Exp(-4.0*K))
		return mkProblem("lee_yang_imag_part", kp,
			fmt.Sprintf(`Para o polinômio de Lee-Yang $P(z) = z^2 + 2e^{-2K}z + 1$ com $K = %d \cdot %d / 10 = %s$, cada raiz tem módulo 1. Calcule $|\operatorname{Im} z| = \sqrt{1 - e^{-4K}}$. Arredonde para 4 casas decimais.`, b, j, fmtFloat4(K)),
			fmtFloat4(im),
			fmt.Sprintf(`Em uma raiz sobre a circunferência unitária, $\operatorname{Re} z = -e^{-2K}$, então $|\operatorname{Im} z| = \sqrt{1-e^{-4K}} = \sqrt{1-%s} = %s$. A propriedade da circunferência unitária é o teorema do círculo de Lee-Yang.`, fmtFloat4(math.Exp(-4*K)), fmtFloat4(im)),
			physMeta{
				unit: "dimensionless", dimension: "parte imaginária da raiz da fugacidade",
				signConvention: "magnitude positiva da parte imaginária das raízes de módulo unitário",
				coordinates:    "raízes de Lee-Yang no plano complexo da fugacidade",
				modelValidity:  "anel de Ising ferromagnético satisfazendo o teorema do círculo de Lee-Yang",
				limitingCase:   "a parte imaginária se anula em K -> 0 e tende a 1 em baixa temperatura",
			},
			pfacts("b", b, "j", j))
	default:
		b := limit(1, 60)
		j := limit(1, 4)
		K := float64(b*j) / 10.0
		re := -math.Exp(-2.0 * K)
		return mkProblem("lee_yang_real_part", kp,
			fmt.Sprintf(`Para o polinômio de Lee-Yang $P(z) = z^2 + 2e^{-2K}z + 1$ com $K = %d \cdot %d / 10 = %s$, calcule a parte real $\operatorname{Re} z = -e^{-2K}$ de qualquer uma das raízes, localizando sua distância do ponto de pinçamento $z = 1$. Arredonde para 4 casas decimais.`, b, j, fmtFloat4(K)),
			fmtFloat4(re),
			fmt.Sprintf(`Somando as duas raízes obtém-se $-2e^{-2K}$, então cada raiz tem parte real $\operatorname{Re} z = -e^{-2K} = %s$. As raízes permanecem sobre a circunferência unitária e evitam o eixo real positivo para campo finito não nulo.`, fmtFloat4(re)),
			physMeta{
				unit: "dimensionless", dimension: "parte real da raiz da fugacidade",
				signConvention: "parte real negativa para raízes que se aproximam do eixo real negativo em baixa temperatura",
				coordinates:    "plano complexo da fugacidade e ponto de pinçamento z = 1",
				modelValidity:  "setor livre de zeros de Lee-Yang longe do pinçamento de campo nulo",
				limitingCase:   "a parte real tende a -1 quando K -> 0 e a 0 quando K -> infinito",
			},
			pfacts("b", b, "j", j))
	}
}

func genBlockSpinRG(kp int) generator.Problem {
	switch kp {
	case 1:
		b := limit(2, 4)
		d := limit(1, 3)
		Kblock := limit(2, 15)
		blockSize := ipowInt(b, d)
		N := Kblock * blockSize
		return mkProblem("block_spin_remaining_blocks", kp,
			fmt.Sprintf(`Uma rede $d = %d$-dimensional de $N = %d$ spins é submetida a um coarse-graining em blocos de tamanho linear $b = %d$ spins por lado. Calcule o número de spins de bloco restantes $N/b^d$.`, d, N, b),
			fmt.Sprintf("%d", Kblock),
			fmt.Sprintf(`Cada bloco contém $b^d = %d^%d = %d$ spins. Dividindo os $%d$ spins originais por $%d$ obtém-se $%d$ spins de bloco.`, b, d, blockSize, N, blockSize, Kblock),
			physMeta{
				unit: "dimensionless", dimension: "número de spins de bloco",
				signConvention: "contagem positiva de variáveis de bloco após coarse-graining",
				coordinates:    "rede cúbica d-dimensional particionada em b^d blocos",
				modelValidity:  "partição exata em blocos de uma rede hipercúbica finita",
				limitingCase:   "b = 1 deixa N spins e b grande reduz drasticamente o número de graus de liberdade",
			},
			pfacts("b", b, "d", d, "N", N))
	case 2:
		q := limit(1, 30)
		b := limit(2, 6)
		K := float64(q) / 10.0
		ans := math.Pow(math.Tanh(K), float64(b))
		return mkProblem("block_spin_decimation_recursion", kp,
			fmt.Sprintf(`Na decimação exata unidimensional com fator de decimação $b = %d$, o acoplamento renormalizado satisfaz $\tanh K' = (\tanh K)^b$. Para $K = %d/10$, calcule $\tanh K'$. Arredonde para 4 casas decimais.`, b, q),
			fmtFloat4(ans),
			fmt.Sprintf(`Primeiro $\tanh(%s) = %s$. Elevando à potência $b = %d$ obtém-se $\tanh K' = %s$, que é menor que $\tanh K$ e flui em direção ao ponto fixo de alta temperatura.`, fmtFloat2(K), fmtFloat4(math.Tanh(K)), b, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "parâmetro de acoplamento renormalizado",
				signConvention: "ferromagnético tanh K > 0 e recursão de decimação monótona",
				coordinates:    "espaço de acoplamento de Ising unidimensional",
				modelValidity:  "decimação exata da cadeia de Ising 1D com vizinhos mais próximos",
				limitingCase:   "a recursão leva tanh K a zero em alta temperatura e a 1 apenas em temperatura zero",
			},
			pfacts("q", q, "b", b))
	default:
		xi0 := limit(1, 100)
		b := limit(2, 5)
		n := limit(1, 4)
		ans := float64(xi0) / math.Pow(float64(b), float64(n))
		return mkProblem("block_spin_rescaled_correlation_length", kp,
			fmt.Sprintf(`Um sistema de spins tem comprimento de correlação inicial $\xi_0 = %d$. Após $n = %d$ passos de decimação com fator de bloco $b = %d$, o comprimento de correlação reescalado é $\xi_n = \xi_0/b^n$. Calcule $\xi_n$. Arredonde para 4 casas decimais.`, xi0, n, b),
			fmtFloat4(ans),
			fmt.Sprintf(`O fator de reescalonamento total é $b^n = %d^%d = %d$. Dividindo obtém-se $\xi_n = %d/%d = %s$. Os comprimentos de correlação encolhem em direção a zero sob decimação iterada longe de um ponto fixo crítico.`, b, n, ipowInt(b, n), xi0, ipowInt(b, n), fmtFloat4(ans)),
			physMeta{
				unit: "espaçamentos de rede", dimension: "comprimento de correlação",
				signConvention: "comprimento de correlação positivo que encolhe sob coarse-graining",
				coordinates:    "sequência de escalas de rede renormalizadas",
				modelValidity:  "transformação de RG no espaço real com fator de bloco constante b > 1",
				limitingCase:   "o comprimento de correlação tende a zero conforme n cresce, a menos que o sistema esteja em um ponto fixo crítico",
			},
			pfacts("xi0", xi0, "b", b, "n", n))
	}
}

func genRGUniversality(kp int) generator.Problem {
	switch kp {
	case 1:
		p := limit(1, 30)
		q := limit(1, 10)
		for p == q {
			q = limit(1, 10)
		}
		b := limit(2, 5)
		lambda := float64(p) / float64(q)
		ans := math.Log(math.Abs(lambda)) / math.Log(float64(b))
		return mkProblem("rg_scaling_exponent", kp,
			fmt.Sprintf(`Um fluxo de grupo de renormalização linearizado com fator de reescalonamento $b = %d$ tem autovalor do jacobiano $\lambda = %d/%d$. Calcule o expoente de escala $y = \ln|\lambda|/\ln b$. Arredonde para 4 casas decimais.`, b, p, q),
			fmtFloat4(ans),
			fmt.Sprintf(`O módulo do autovalor é $|\lambda| = %d/%d$. Portanto $y = \ln(%d/%d)/\ln(%d) = %s$. y positivo é relevante, zero é marginal e negativo é irrelevante.`, p, q, p, q, b, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "expoente de escala do GR",
				signConvention: "y = ln|lambda|/ln b com b > 1; y > 0 relevante",
				coordinates:    "espaço de acoplamentos linearizado próximo a um ponto fixo do GR",
				modelValidity:  "mapa de GR no espaço real diferenciável linearizado em torno de um ponto fixo",
				limitingCase:   "y = 0 é marginal e |lambda| = 1 define a superfície de estabilidade marginal",
			},
			pfacts("p", p, "q", q, "b", b))
	case 2:
		d := limit(1, 6)
		a := limit(1, 30)
		b := limit(1, 10)
		yh := float64(a) / float64(b)
		ans := float64(d) + 2.0 - 2.0*yh
		return mkProblem("rg_eta_from_yh", kp,
			fmt.Sprintf(`Na dimensão espacial $d = %d$, o campo de escala magnético tem expoente $y_h = %d/%d$. Usando a relação de escala $y_h = (d+2-\eta)/2$, calcule a dimensão anômala $\eta = d+2-2y_h$. Arredonde para 4 casas decimais.`, d, a, b),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo, obtém-se $\eta = %d + 2 - 2 \cdot (%d/%d) = %s$. Para a classe de universalidade exata de Ising 2D, $d = 2$ e $y_h = 15/8$ dão $\eta = 1/4$.`, d, a, b, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "expoente crítico eta",
				signConvention: "y_h = (d+2-eta)/2 com expoente de campo de escala positivo",
				coordinates:    "ponto fixo crítico no espaço de expoentes (d, y_h)",
				modelValidity:  "ponto crítico invariante de escala que obedece à relação de escala magnética",
				limitingCase:   "y_h de campo médio = (d+2)/2 dá eta = 0",
			},
			pfacts("d", d, "a", a, "b", b))
	default:
		d := limit(1, 5)
		a := limit(1, 20)
		b := limit(1, 10)
		yt := float64(a) / float64(b)
		nu := 1.0 / yt
		ans := 2.0 - float64(d)*nu
		return mkProblem("rg_alpha_from_hyperscaling", kp,
			fmt.Sprintf(`Na dimensão espacial $d = %d$, o autovalor térmico do GR é $y_t = %d/%d$, logo $\nu = 1/y_t$. Use a hiperescala de Josephson $\alpha = 2 - d\nu$ para calcular o expoente do calor específico $\alpha$. Arredonde para 4 casas decimais.`, d, a, b),
			fmtFloat4(ans),
			fmt.Sprintf(`Primeiro $\nu = %d/%d$ e então $\alpha = 2 - %d \cdot (%d/%d) = %s$. A hiperescala pode falhar acima da dimensão crítica superior, onde entra uma variável perigosamente irrelevante.`, b, a, d, b, a, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "expoente crítico alpha",
				signConvention: "relação de hiperescala alpha = 2 - d nu abaixo da dimensão crítica superior",
				coordinates:    "tupla de expoentes críticos restrita por leis de escala",
				modelValidity:  "ponto crítico com hiperescala válida na dimensão d <= d_u",
				limitingCase:   "Ising 2D y_t = 1 dá alpha = 0 e a hiperescala de campo médio falha acima de d_u = 4",
			},
			pfacts("d", d, "a", a, "b", b))
	}
}
