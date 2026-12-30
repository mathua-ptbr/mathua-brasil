package mathematicalphysics

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func symmetriesConcepts() []mpGen {
	return []mpGen{
		{id: "mathphys.sym.wigner_theorem", label: "teorema de Wigner sobre transformações de simetria", gen: genWignerTheorem},
		{id: "mathphys.sym.projective_reps", label: "representações projetivas e extensões centrais", gen: genProjectiveReps},
		{id: "mathphys.sym.su2_so3_spinors", label: "recobrimento duplo SU(2) de SO(3) e representações espinoriais", gen: genSU2SO3},
		{id: "mathphys.sym.wigner_eckart", label: "operadores tensoriais esféricos e o teorema de Wigner-Eckart", gen: genWignerEckart},
		{id: "mathphys.sym.lorentz_group", label: "estrutura do grupo de Lorentz e recobrimento SL(2,C)", gen: genLorentzGroup},
		{id: "mathphys.sym.poincare_algebra", label: "grupo de Poincaré, invariantes de Casimir e álgebra de Lie", gen: genPoincareAlgebra},
		{id: "mathphys.sym.wigner_classification", label: "representações induzidas e classificação de partículas de Wigner", gen: genWignerClassification},
		{id: "mathphys.sym.clifford_algebras", label: "álgebras de Clifford e representações de matrizes gama", gen: genCliffordAlgebras},
		{id: "mathphys.sym.dirac_equation", label: "equação de Dirac, espinores e antipartículas", gen: genDiracEquation},
		{id: "mathphys.sym.cpt_discrete", label: "simetrias de paridade, conjugação de carga e reversão temporal", gen: genCPTDiscrete},
	}
}

func genWignerTheorem(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(-9, 9)
		b := limit(-9, 9)
		c := limit(-9, 9)
		d := limit(-9, 9)
		if a == 0 && b == 0 {
			a = 1
		}
		if c == 0 && d == 0 {
			c = 1
		}
		ip := a*c + b*d
		n1 := a*a + b*b
		n2 := c*c + d*d
		ans := float64(ip*ip) / float64(n1*n2)
		return mkProblem("wigner_ray_probability", kp,
			fmt.Sprintf(`Em $\mathbb{C}^2$ (equivalentemente $\mathbb{R}^2$ real aqui), os raios são representados por $\phi = (%d,%d)$ e $\psi = (%d,%d)$. Calcule a probabilidade de transição entre raios $P([\phi],[\psi]) = |\langle\phi,\psi\rangle|^2/(\|\phi\|^2\|\psi\|^2)$. Arredonde para 4 casas decimais.`, a, b, c, d),
			fmtFloat4(ans),
			fmt.Sprintf(`O produto interno é $%d \cdot %d + %d \cdot %d = %d$. Com normas ao quadrado $%d$ e $%d$, a probabilidade é $%d^2/(%d \cdot %d) = %s$.`, a, c, b, d, ip, n1, n2, ip, n1, n2, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "probabilidade de transição",
				signConvention: "produto interno linear no segundo argumento e conjugado-linear no primeiro",
				coordinates:    "espaço de raios projetivos de um espaço de Hilbert bidimensional",
				modelValidity:  "vetores de estado não nulos que representam raios em dimensão finita",
				limitingCase:   "a probabilidade é igual a 1 para raios colineares e 0 para raios ortogonais",
			},
			pfacts("a", a, "b", b, "c", c, "d", d))
	case 2:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := -b
		return mkProblem("wigner_antiunitary_conjugation", kp,
			fmt.Sprintf(`Um levantamento unitário de raios envia dois estados a um produto interno $z = %d + (%d)i$. Um levantamento antiunitário $U = VK$ envia o mesmo par a $\langle U\phi,U\psi\rangle = \overline{\langle\phi,\psi\rangle}$. Calcule a parte imaginária do produto interno transformado.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A conjugação transforma $%d + (%d)i$ em $%d - (%d)i$, então sua parte imaginária é $%d$. As probabilidades de transição permanecem inalteradas enquanto a orientação da fase se inverte.`, a, b, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "parte imaginária do produto interno",
				signConvention: "aplicações antiunitárias conjugam produtos internos e e^{-i omega t} -> e^{+i omega t}",
				coordinates:    "plano do produto interno de um espaço de Hilbert complexo",
				modelValidity:  "simetria de Wigner realizada por um operador antiunitário V K",
				limitingCase:   "produtos internos reais são fixados pela conjugação antiunitária porque b = 0",
			},
			pfacts("a", a, "b", b))
	default:
		a := limit(10, 350)
		b := limit(10, 350)
		c := limit(10, 350)
		ans := modPos(a+b+c, 360)
		return mkProblem("wigner_bargmann_phase", kp,
			fmt.Sprintf(`Três fatores de sobreposição de raios em um invariante de Bargmann carregam fases $\alpha = %d^\circ$, $\beta = %d^\circ$ e $\gamma = %d^\circ$. Calcule a fase reduzida do produto em graus em $[0,360)$.`, a, b, c),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A fase do produto de Bargmann é a soma módulo $360^\circ$: $%d + %d + %d = %d$, e reduzindo módulo $360$ obtém-se $%d^\circ$. Mudanças de gauge de raios individuais se cancelam nesse produto.`, a, b, c, a+b+c, ans),
			physMeta{
				unit: "degrees", dimension: "ângulo de fase de Bargmann",
				signConvention: "as fases se somam na multiplicação de sobreposições complexas módulo 360 graus",
				coordinates:    "invariante de Bargmann de três raios no espaço de Hilbert projetivo",
				modelValidity:  "representantes de raios não nulos com fases de sobreposição dois a dois bem definidas",
				limitingCase:   "uma simetria antiunitária conjuga e, portanto, inverte a fase de Bargmann",
			},
			pfacts("a", a, "b", b, "c", c))
	}
}

func genProjectiveReps(kp int) generator.Problem {
	switch kp {
	case 1:
		N := limit(2, 25)
		a := limit(1, N)
		b := limit(1, N)
		ans := modPos(a*b, N)
		return mkProblem("projective_multiplier_exponent", kp,
			fmt.Sprintf(`Um multiplicador no grupo cíclico $\mathbb{Z}_{%d}$ é $\omega(a,b) = \exp(2\pi i\,ab/%d)$. Calcule o resíduo do numerador $ab \bmod %d$ para $a = %d$ e $b = %d$.`, N, N, N, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O produto é $%d \cdot %d = %d$, cujo resto módulo $%d$ é $%d$. Esse resíduo especifica a fase de $\omega(a,b)$.`, a, b, a*b, N, ans),
			physMeta{
				unit: "dimensionless", dimension: "numerador da fase projetiva",
				signConvention: "fases do multiplicador medidas em unidades de 2pi/N",
				coordinates:    "grupo cíclico finito Z_N com cociclo bilinear",
				modelValidity:  "condição de dois-cociclo satisfeita pelo multiplicador bilinear",
				limitingCase:   "o resíduo se anula para produtos triviais e o cociclo é periódico módulo N",
			},
			pfacts("N", N, "a", a, "b", b))
	case 2:
		n := limit(2, 40)
		k := limit(2, 20)
		ans := n * k
		return mkProblem("projective_extension_order", kp,
			fmt.Sprintf(`Um grupo finito $G$ de ordem $n = %d$ tem uma extensão central por um subgrupo central de ordem $k = %d$ com dois-cociclo especificado. Calcule a ordem da extensão central $G_\omega$.`, n, k),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Como conjunto, a extensão tem uma fibra de tamanho $k$ sobre cada um dos $n$ elementos de $G$, então $|G_\omega| = k n = %d \cdot %d = %d$.`, k, n, ans),
			physMeta{
				unit: "dimensionless", dimension: "ordem do grupo",
				signConvention: "a multiplicação da extensão central inclui o fator de cociclo omega(g,h)",
				coordinates:    "extensão central de grupo finito por um subgrupo central cíclico",
				modelValidity:  "grupo base finito e núcleo central finito",
				limitingCase:   "núcleo trivial k = 1 recupera a ordem do grupo original",
			},
			pfacts("n", n, "k", k))
	default:
		N := limit(3, 25)
		a := limit(0, N-1)
		b := limit(0, N-1)
		c := limit(0, N-1)
		d := limit(0, N-1)
		ans := modPos(a*d-b*c, N)
		return mkProblem("projective_weyl_commutator", kp,
			fmt.Sprintf(`No espaço de fase finito $\mathbb{Z}_{%d}^2$, dois geradores de translação são $g = (%d,%d)$ e $h = (%d,%d)$. Usando o cociclo simplético de Weyl com fase do comutador $\exp(2\pi i(ad-bc)/%d)$, calcule o resíduo do numerador $(ad-bc) \bmod %d$.`, N, a, b, c, d, N, N),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O emparelhamento simplético é $ad-bc = (%d)(%d) - (%d)(%d) = %d$, e reduzindo módulo $%d$ obtém-se $%d$. Um resíduo não nulo indica um comutador projetivo não trivial.`, a, d, b, c, a*d-b*c, N, ans),
			physMeta{
				unit: "dimensionless", dimension: "numerador da carga central",
				signConvention: "fase do comutador de Weyl exp(2pi i (ad-bc)/N)",
				coordinates:    "toro discreto do espaço de fases Z_N x Z_N",
				modelValidity:  "ação projetiva finita do tipo Heisenberg com uma extensão central U(1)",
				limitingCase:   "o resíduo se anula quando os vetores de translação são simpléticos ortogonais",
			},
			pfacts("N", N, "a", a, "b", b, "c", c, "d", d))
	}
}

func genSU2SO3(kp int) generator.Problem {
	switch kp {
	case 1:
		theta := limit(0, 360)
		ans := 1.0 + 2.0*math.Cos(float64(theta)*math.Pi/180.0)
		return mkProblem("su2_so3_trace", kp,
			fmt.Sprintf(`Uma rotação $SO(3)$ em torno de um eixo fixo tem ângulo $\theta = %d^\circ$. Calcule o traço de sua matriz de rotação usando $\operatorname{Tr} R(\theta) = 1 + 2\cos\theta$. Arredonde para 4 casas decimais.`, theta),
			fmtFloat4(ans),
			fmt.Sprintf(`Substituindo $\theta = %d^\circ$ obtém-se $\operatorname{Tr} R = 1 + 2\cos(%d^\circ) = %s$. Na cobertura $SU(2)$ a matriz de meio ângulo tem traço $2\cos(\theta/2)$.`, theta, theta, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "traço da representação",
				signConvention: "ângulo de rotação theta destro com levantamento de meio ângulo SU(2)",
				coordinates:    "representação adjunta de SU(2) mapeando em SO(3)",
				modelValidity:  "rotação no espaço euclidiano tridimensional com eixo unitário",
				limitingCase:   "o traço é igual a 3 em theta = 0 e igual a -1 em theta = 180 graus",
			},
			pfacts("theta", theta))
	case 2:
		n1 := limit(0, 30)
		n2 := limit(0, 30)
		ans := (float64(n1*(n1+2)) + float64(n2*(n2+2))) / 4.0
		return mkProblem("su2_casimir_sum", kp,
			fmt.Sprintf(`Duas representações irredutíveis $SU(2)$ têm rótulos $2j_1 = %d$ e $2j_2 = %d$. Calcule a soma de seus autovalores de Casimir $j_1(j_1+1) + j_2(j_2+1)$. Arredonde para 2 casas decimais.`, n1, n2),
			fmtFloat2(ans),
			fmt.Sprintf(`Como $j_1(j_1+1) = n_1(n_1+2)/4$, a soma é $(%d \cdot %d + %d \cdot %d)/4 = %s$.`, n1, n1+2, n2, n2+2, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "autovalor de Casimir em unidades de hbar^2",
				signConvention: "Casimir positivo j(j+1) para a representação irredutível SU(2) de spin j",
				coordinates:    "rótulos de spin duplicados n = 2j na rede de pesos SU(2)",
				modelValidity:  "representações irredutíveis de dimensão finita de su(2)",
				limitingCase:   "o Casimir se anula para a representação trivial de spin 0",
			},
			pfacts("n1", n1, "n2", n2))
	default:
		n := limit(1, 90)
		N := limit(1, 20)
		sign := 1
		if (n*N)%2 == 1 {
			sign = -1
		}
		return mkProblem("su2_rotation_phase", kp,
			fmt.Sprintf(`Um estado consiste em $N = %d$ cópias de um multipleto de spin $j$ com rótulo duplicado $2j = %d$. Sob uma rotação completa de $2\pi$, cada fator de spin adquire $(-1)^{2j}$. Calcule a fase total $(-1)^{2jN}$ como $+1$ ou $-1$.`, N, n),
			fmt.Sprintf("%d", sign),
			fmt.Sprintf(`O expoente é $2jN = %d \cdot %d = %d$. Como esse expoente é %s, a fase total é $%d$.`, n, N, n*N, map[bool]string{true: "ímpar", false: "par"}[n*N%2 == 1], sign),
			physMeta{
				unit: "dimensionless", dimension: "sinal da fase",
				signConvention: "autovalor da rotação de 2pi (-1)^{2j} para spin j",
				coordinates:    "produto tensorial de N representações SU(2) de spin j",
				modelValidity:  "estados de spin semi-inteiro que se transformam sob a cobertura dupla SU(2)",
				limitingCase:   "representações de spin inteiro retornam com +1 após rotação de 2pi",
			},
			pfacts("n", n, "N", N))
	}
}

func genWignerEckart(kp int) generator.Problem {
	switch kp {
	case 1:
		k := limit(0, 15)
		l := limit(0, 15)
		ans := 2*k + 1 + 2*l + 1
		return mkProblem("wigner_eckart_component_count", kp,
			fmt.Sprintf(`Um operador tensorial esférico de posto $k = %d$ tem $2k+1$ componentes, e outro tem posto $l = %d$. Calcule o número total de componentes esféricas na soma direta dos dois espaços tensoriais.`, k, l),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`As contagens de componentes são $2(%d)+1 = %d$ e $2(%d)+1 = %d$. A soma delas é $%d$.`, k, 2*k+1, l, 2*l+1, ans),
			physMeta{
				unit: "dimensionless", dimension: "contagem de componentes",
				signConvention: "tensor esférico de posto k tem componentes magnéticas q = -k,...,k",
				coordinates:    "espaço tensorial esférico irredutível sob SO(3)",
				modelValidity:  "tensores esféricos de posto inteiro em três dimensões espaciais",
				limitingCase:   "posto zero tem uma componente e posto um tem três componentes vetoriais",
			},
			pfacts("k", k, "l", l))
	case 2:
		s := limit(0, 20)
		m := limit(-s, s)
		j := float64(s)
		ans := math.Sqrt(j * (j + 1.0))
		return mkProblem("wigner_eckart_reduced_J", kp,
			fmt.Sprintf(`Para um multipleto de momento angular com spin $j = %d$ e número quântico magnético fixo $m = %d$, calcule o elemento de matriz reduzido $\langle j\|J\|j\rangle = \sqrt{j(j+1)}$. Arredonde para 4 casas decimais.`, s, m),
			fmtFloat4(ans),
			fmt.Sprintf(`O teorema de projeção de Wigner-Eckart dá $\langle j\|J\|j\rangle = \sqrt{j(j+1)} = \sqrt{%d \cdot %d} = %s$, independente de $m = %d$.`, s, s+1, fmtFloat4(ans), m),
			physMeta{
				unit: "dimensionless", dimension: "momento angular em unidades de hbar",
				signConvention: "elemento de matriz reduzido com a convenção de fase de Wigner-Eckart",
				coordinates:    "base magnética do multipleto de spin-j |j,m>",
				modelValidity:  "operador de momento angular atuando dentro de uma representação irredutível de spin-j",
				limitingCase:   "o elemento de matriz reduzido se anula para j = 0 e cresce como sqrt(j(j+1)) para j grande",
			},
			pfacts("s", s, "m", m))
	default:
		n := limit(0, 30)
		m := limit(0, 30)
		small := n
		if m < small {
			small = m
		}
		ans := small + 1
		return mkProblem("wigner_eckart_triangle_count", kp,
			fmt.Sprintf(`Um estado de spin-$j$ com $2j = %d$ sofre a ação de um operador tensorial esférico de ordem $k$ com $2k = %d$. Conte o número de spins alvo permitidos $j'$ que satisfazem a desigualdade triangular $|j-k| \le j' \le j+k$ em passos inteiros.`, n, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Dobrando os limites, obtém-se $|%d-%d| \le 2j' \le %d+%d$ com passo 2. A contagem é $2\min(j,k)+1 = \min(%d,%d)+1 = %d$.`, n, m, n, m, n, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "número de spins finais permitidos",
				signConvention: "desigualdade triangular com rótulos semi-inteiros dobrados",
				coordinates:    "acoplamento de Clebsch-Gordan de irreps de SU(2)",
				modelValidity:  "representações de dimensão finita de SU(2) com regras de seleção de momento angular",
				limitingCase:   "tensor de ordem zero permite apenas o spin original e ordem um permite três spins alvo",
			},
			pfacts("n", n, "m", m))
	}
}

func genLorentzGroup(kp int) generator.Problem {
	switch kp {
	case 1:
		r1 := limit(1, 20)
		r2 := limit(1, 20)
		eta := float64(r1+r2) / 10.0
		ans := math.Cosh(eta)
		return mkProblem("lorentz_boost_gamma", kp,
			fmt.Sprintf(`Dois boosts de Lorentz colineares têm rapididades $\eta_1 = %d/10$ e $\eta_2 = %d/10$. Seu produto é um boost com rapididade $\eta_1+\eta_2$. Calcule o fator de Lorentz resultante $\gamma = \Lambda^0{}_0 = \cosh(\eta_1+\eta_2)$. Arredonde para 4 casas decimais.`, r1, r2),
			fmtFloat4(ans),
			fmt.Sprintf(`A rapididade combinada é $(%d+%d)/10 = %s$. Assim, $\gamma = \cosh(%s) = %s$, o que preserva $\Lambda^T\eta\Lambda = \eta$.`, r1, r2, fmtFloat2(eta), fmtFloat2(eta), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "fator de Lorentz da rapididade",
				signConvention: "assinatura da métrica (-,+,+,+) com rapididades colineares aditivas",
				coordinates:    "uma direção de boost no espaço-tempo de Minkowski",
				modelValidity:  "boosts de Lorentz próprios ortócronos com |v| < c",
				limitingCase:   "gamma é igual a 1 para rapididade zero e cresce como cosh eta para rapididade grande",
			},
			pfacts("r1", r1, "r2", r2))
	case 2:
		r := limit(1, 30)
		x0 := limit(-20, 20)
		x3 := limit(-20, 20)
		eta := float64(r) / 10.0
		ans := math.Cosh(eta)*float64(x0) + math.Sinh(eta)*float64(x3)
		return mkProblem("lorentz_sl2c_boost_time", kp,
			fmt.Sprintf(`O boost $SL(2,\mathbb{C})$ $A = \operatorname{diag}(e^{\eta/2},e^{-\eta/2})$ com $\eta = %d/10$ atua por $X \mapsto A X A^\dagger$ sobre $X = x^0 I + x^3\sigma_3$. Para $x^0 = %d$ e $x^3 = %d$, calcule a componente temporal transformada $x'^0 = x^0\cosh\eta + x^3\sinh\eta$. Arredonde para 4 casas decimais.`, r, x0, x3),
			fmtFloat4(ans),
			fmt.Sprintf(`Com $\eta = %s$ e $\cosh\eta$, $\sinh\eta$ do boost, $x'^0 = (%d)\cosh(%s) + (%d)\sinh(%s) = %s$. O determinante $\det X = (x^0)^2-(x^3)^2$ é preservado.`, fmtFloat2(eta), x0, fmtFloat2(eta), x3, fmtFloat2(eta), fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "coordenada temporal",
				signConvention: "convenção de matriz hermitiana X = x0 I + x sigma e assinatura (+,-,-,-)",
				coordinates:    "uma direção de boost espacial em coordenadas espinoriais SL(2,C)",
				modelValidity:  "boost próprio ortócrono representado na cobertura universal SL(2,C)",
				limitingCase:   "eta -> 0 retorna x0 e vetores nulos permanecem nulos",
			},
			pfacts("r", r, "x0", x0, "x3", x3))
	default:
		a := limit(0, 30)
		b := limit(0, 30)
		ans := (a + 1) * (b + 1)
		return mkProblem("lorentz_irrep_dimension", kp,
			fmt.Sprintf(`Uma representação irredutível de dimensão finita de $SL(2,\mathbb{C})$ é rotulada por $(j_L,j_R)$ com rótulos dobrados inteiros $2j_L = %d$ e $2j_R = %d$. Calcule sua dimensão $(2j_L+1)(2j_R+1)$.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A dimensão é $(%d+1)(%d+1) = %d$. Espinores de Lorentz de dimensão finita são não unitários, exceto para a representação trivial, porque $SO^+(1,3)$ é não compacto.`, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão da representação",
				signConvention: "rótulos de spin esquerdo e direito dobrados são inteiros não negativos",
				coordinates:    "representação complexa de dimensão finita de sl(2,C)",
				modelValidity:  "representações irredutíveis de dimensão finita da álgebra de Lie de Lorentz",
				limitingCase:   "a representação escalar (0,0) tem dimensão 1 e o espinor de Dirac (1/2,0)+(0,1/2) tem dimensão 4",
			},
			pfacts("a", a, "b", b))
	}
}

func genPoincareAlgebra(kp int) generator.Problem {
	switch kp {
	case 1:
		x1 := limit(-20, 20)
		y1 := limit(-20, 20)
		x2 := limit(-20, 20)
		y2 := limit(-20, 20)
		tx := x1 - y2
		ty := y1 + x2
		ans := tx*tx + ty*ty
		return mkProblem("poincare_semidirect_translation", kp,
			fmt.Sprintf(`Dois elementos de Poincaré euclidianos são $(a_1,R_1)$ com translação $(%d,%d)$ e rotação nula e $(a_2,R_2)$ com translação $(%d,%d)$ e $R_2(90^\circ)$ rotacionando $(x,y)\mapsto(-y,x)$. Usando $(a_1,R_1)(a_2,R_2) = (a_1 + R_1 a_2, R_1 R_2)$, calcule a norma ao quadrado da translação combinada.`, x1, y1, x2, y2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A segunda translação rotacionada é $R_2 a_2 = (%d,%d)$. Somando, obtém-se $(%d + %d, %d + %d) = (%d,%d)$, cuja norma ao quadrado é $%d^2 + %d^2 = %d$.`, -y2, x2, x1, -y2, y1, x2, tx, ty, tx, ty, ans),
			physMeta{
				unit: "dimensionless", dimension: "norma da translação ao quadrado",
				signConvention: "composição do produto semidireto com a ação R_2 de rotação de +90 graus",
				coordinates:    "plano euclidiano com subgrupo de translações e rotações",
				modelValidity:  "estrutura de produto semidireto do grupo de Poincaré T^d semidireto SO(d)",
				limitingCase:   "sem rotação a translação soma linearmente e as rotações preservam a norma",
			},
			pfacts("x1", x1, "y1", y1, "x2", x2, "y2", y2))
	case 2:
		m := limit(1, 20)
		s := limit(0, 10)
		ans := -m * m * s * (s + 1)
		return mkProblem("poincare_pauli_lubanski_casimir", kp,
			fmt.Sprintf(`No referencial de repouso de uma partícula massiva de massa $m = %d$ e spin $s = %d$, o pseudovetor de Pauli-Lubanski satisfaz $W^2 = -m^2 s(s+1)$ na assinatura métrica $(-,+,+,+)$. Calcule o segundo invariante de Casimir $C_2 = W^2$.`, m, s),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Substituindo, obtém-se $W^2 = -(%d)^2 \cdot %d \cdot %d = %d$. O primeiro invariante de Casimir é $C_1 = P^2 = m^2 = %d$.`, m, s, s+1, ans, m*m),
			physMeta{
				unit: "dimensionless", dimension: "segundo invariante de Casimir de Poincaré",
				signConvention: "métrica (-,+,+,+) com W^2 = -m^2 s(s+1) no referencial de repouso",
				coordinates:    "pseudovetor de Pauli-Lubanski W^mu no referencial de repouso",
				modelValidity:  "representação irredutível massiva de spin finito do grupo de Poincaré",
				limitingCase:   "C2 se anula para uma partícula sem spin e escala quadraticamente com a massa",
			},
			pfacts("m", m, "s", s))
	default:
		m := limit(1, 15)
		s := limit(0, 10)
		m2 := m * m
		c2 := -m * m * s * (s + 1)
		ans := 2*s + 1
		return mkProblem("poincare_spin_multiplicity", kp,
			fmt.Sprintf(`Uma representação massiva tem invariantes de Casimir $C_1 = P^2 = %d$ e $C_2 = W^2 = %d$ em unidades nas quais $C_2 = -m^2 s(s+1)$. Calcule sua multiplicidade de spin $2s+1 = \sqrt{1 - 4C_2/C_1}$.`, m2, c2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A razão $-C_2/C_1 = %d/%d = %d$ é igual a $s(s+1)$ com $s = %d$. Portanto, $2s+1 = %d$.`, -c2, m2, s*(s+1), s, ans),
			physMeta{
				unit: "dimensionless", dimension: "multiplicidade de estados de spin",
				signConvention: "convenção de Casimir C2 = -m^2 s(s+1) e multiplicidade positiva",
				coordinates:    "representação irredutível massiva de Poincaré rotulada por (m,s)",
				modelValidity:  "representação unitária massiva de spin finito do grupo de Poincaré",
				limitingCase:   "spin zero dá multiplicidade 1 e spins inteiros ou semi-inteiros dão multiplicidades ímpares ou pares",
			},
			pfacts("m2", m2, "c2", c2))
	}
}

func genWignerClassification(kp int) generator.Problem {
	switch kp {
	case 1:
		E := limit(1, 30)
		px := limit(-15, 15)
		py := limit(-15, 15)
		pz := limit(-15, 15)
		ans := E*E - px*px - py*py - pz*pz
		return mkProblem("wigner_momentum_invariant", kp,
			fmt.Sprintf(`Um quadrimomento é $p^\mu = (%d, %d, %d, %d)$ na assinatura $(+,-,-,-)$. Calcule o invariante de Lorentz $p_\mu p^\mu = E^2 - p_x^2 - p_y^2 - p_z^2$ para classificar sua órbita.`, E, px, py, pz),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Calculando, obtém-se $%d^2 - (%d)^2 - (%d)^2 - (%d)^2 = %d$. Valores positivos estão na órbita massiva, zero no cone sem massa e valores negativos em órbitas taquiônicas ou do tipo espaço.`, E, px, py, pz, ans),
			physMeta{
				unit: "dimensionless", dimension: "massa ao quadrado ou norma do quadrimomento",
				signConvention: "assinatura (+,-,-,-) com p^2 = E^2 - |p|^2",
				coordinates:    "espaço dos quadrimomentos com órbitas de Lorentz",
				modelValidity:  "quadrimomento real e classificação de Lorentz invariante na camada de massa",
				limitingCase:   "invariante nulo corresponde ao cone nulo sem massa",
			},
			pfacts("E", E, "px", px, "py", py, "pz", pz))
	case 2:
		n := limit(0, 80)
		h := limit(0, 20)
		extra := 2
		if h == 0 {
			extra = 1
		}
		ans := n + 1 + extra
		return mkProblem("wigner_polarization_count", kp,
			fmt.Sprintf(`Uma partícula massiva de spin $s$ com rótulo dobrado $2s = %d$ tem $2s+1$ estados de polarização. Uma partícula sem massa tem helicidade $h = %d$; uma helicidade não nula tem dois estados, enquanto helicidade zero tem um. Calcule o número total de estados de polarização físicos na soma direta.`, n, h),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O bloco massivo contribui com $2s+1 = %d+1 = %d$ estados. O bloco sem massa contribui com $%d$ estados, dando um total de $%d$.`, n, n+1, extra, ans),
			physMeta{
				unit: "dimensionless", dimension: "contagem de estados de polarização",
				signConvention: "estados de polarização contados como estados físicos independentes de helicidade ou spin",
				coordinates:    "representações do pequeno grupo de Wigner: SU(2) massivo e ISO(2) til sem massa",
				modelValidity:  "multiplete massivo de spin finito e multiplete sem massa de helicidade finita",
				limitingCase:   "partícula massiva de spin zero contribui com um estado e helicidade zero sem massa contribui com um",
			},
			pfacts("n", n, "h", h))
	default:
		m := limit(-90, 90)
		ans := fmtHalf(m)
		return mkProblem("wigner_helicity_value", kp,
			fmt.Sprintf(`Uma representação do pequeno grupo sem massa é rotulada pelo caráter inteiro $m = 2\lambda$ com $m = %d$. Calcule a helicidade $\lambda$ em unidades de $\hbar$, arredondada para uma casa decimal.`, m),
			ans,
			fmt.Sprintf(`Dividir por dois dá $\lambda = %d/2 = %s$. O $m$ semi-inteiro produz helicidade semi-inteira, o que é consistente com a cobertura dupla do pequeno grupo sem massa.`, m, ans),
			physMeta{
				unit: "hbar", dimension: "helicidade (projeção do momento angular)",
				signConvention: "helicidade com sinal ao longo da direção do momento com rótulo inteiro dobrado m = 2lambda",
				coordinates:    "órbita do momento sem massa e seu caráter de pequeno grupo U(1)",
				modelValidity:  "representação induzida sem massa de helicidade finita do grupo de Poincaré",
				limitingCase:   "a paridade emparelha helicidades opostas e helicidade zero dá um único estado de helicidade",
			},
			pfacts("m", m))
	}
}

func genCliffordAlgebras(kp int) generator.Problem {
	switch kp {
	case 1:
		p := limit(0, 8)
		q := limit(0, 8)
		d := p + q
		k := limit(0, d)
		ans := chooseInt(d, k)
		return mkProblem("clifford_grade_dimension", kp,
			fmt.Sprintf(`Para a álgebra de Clifford $Cl(%d,%d)$ de dimensão total $d = %d$, calcule a dimensão de seu subespaço de grau %d $\Lambda^%d$, que é igual a $\binom{%d}{%d}$.`, p, q, d, k, k, d, k),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O subespaço de grau %d é gerado por produtos ordenados de %d geradores distintos. Sua dimensão é $\binom{%d}{%d} = %d$.`, k, k, d, k, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão do espaço vetorial",
				signConvention: "Cl(p,q) com p geradores de quadrado positivo e q de quadrado negativo",
				coordinates:    "base graduada de potências exteriores da álgebra de Clifford",
				modelValidity:  "álgebra de Clifford real de dimensão finita gerada por uma base ortonormal",
				limitingCase:   "grau 0 e grau d têm ambos dimensão 1 e a soma sobre os graus é 2^d",
			},
			pfacts("p", p, "q", q, "k", k))
	case 2:
		d := limit(1, 20)
		N := limit(1, 10)
		half := d / 2
		ans := N * ipowInt(2, half)
		return mkProblem("clifford_spinor_dimension", kp,
			fmt.Sprintf(`Em $d = %d$ dimensões do espaço-tempo, um espinor de Dirac irredutível tem dimensão $2^{\lfloor d/2\rfloor}$. Para $N = %d$ sabores de férmions de Dirac, calcule o número total de componentes do espinor.`, d, N),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A dimensão de um único espinor é $2^{\lfloor %d/2\rfloor} = 2^{%d} = %d$. Com $N = %d$ sabores o total é $%d \cdot %d = %d$.`, d, half, ipowInt(2, half), N, N, ipowInt(2, half), ans),
			physMeta{
				unit: "dimensionless", dimension: "contagem de componentes do espinor",
				signConvention: "dimensão do espinor de Dirac 2^{floor(d/2)} em d dimensões do espaço-tempo",
				coordinates:    "espaço de espinores do módulo de Clifford tensorializado com o espaço de sabor",
				modelValidity:  "representação de Clifford de dimensão finita para dimensão inteira do espaço-tempo d >= 1",
				limitingCase:   "d = 1 tem espinor de uma componente e d = 4 tem espinor de Dirac de quatro componentes",
			},
			pfacts("d", d, "N", N))
	default:
		a0 := limit(1, 8)
		b0 := limit(-8, 8)
		b1 := limit(-8, 8)
		c1 := limit(1, 8)
		d0 := limit(-8, 8)
		d1 := limit(-8, 8)
		ab := a0 * b0
		ad := a0 * d0
		bc := b1 * c1
		cd := c1 * d1
		ans := 4 * (ab*cd + ad*bc)
		return mkProblem("clifford_gamma_trace", kp,
			fmt.Sprintf(`Na álgebra de Clifford euclidiana quadridimensional com matrizes gama hermitianas, tome $a = (%d,0,0,0)$, $b = (%d,%d,0,0)$, $c = (0,%d,0,0)$ e $d = (%d,%d,0,0)$. Calcule $\operatorname{Tr}(\slashed{a}\slashed{b}\slashed{c}\slashed{d}) = 4(a\cdot b\,c\cdot d - a\cdot c\,b\cdot d + a\cdot d\,b\cdot c)$.`, a0, b0, b1, c1, d0, d1),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Os produtos escalares relevantes são $a\cdot b = %d$, $a\cdot c = 0$, $a\cdot d = %d$, $b\cdot c = %d$, $c\cdot d = %d$ e $b\cdot d = %d$. A substituição dá $4(%d \cdot %d + %d \cdot %d) = %d$.`, ab, ad, bc, cd, b0*d0+b1*d1, ab, cd, ad, bc, ans),
			physMeta{
				unit: "dimensionless", dimension: "coeficiente do traço de gamas",
				signConvention: "relação de Clifford euclidiana {gamma_i,gamma_j} = 2 delta_ij e Tr(I) = 4",
				coordinates:    "representação de espinores euclidiana quadridimensional",
				modelValidity:  "matrizes gama de quatro componentes com métrica euclidiana positiva",
				limitingCase:   "traços de um número ímpar de matrizes gama se anulam e a fórmula se reduz a 4(a.b)(c.d) para pares ortogonais",
			},
			pfacts("a0", a0, "b0", b0, "b1", b1, "c1", c1, "d0", d0, "d1", d1))
	}
}

func genDiracEquation(kp int) generator.Problem {
	switch kp {
	case 1:
		m := limit(1, 20)
		px := limit(-10, 10)
		py := limit(-10, 10)
		pz := limit(-10, 10)
		p2 := px*px + py*py + pz*pz
		ans := math.Sqrt(float64(m*m + p2))
		return mkProblem("dirac_positive_energy", kp,
			fmt.Sprintf(`Uma partícula de Dirac livre tem massa $m = %d$ e componentes do momento $(p_x,p_y,p_z) = (%d,%d,%d)$ em unidades $\hbar = c = 1$. Calcule o autovalor de energia positiva $E = +\sqrt{m^2 + |p|^2}$. Arredonde para 4 casas decimais.`, m, px, py, pz),
			fmtFloat4(ans),
			fmt.Sprintf(`O momento ao quadrado é $%d^2 + (%d)^2 + (%d)^2 = %d$, então $E = \sqrt{%d + %d} = %s$. O ramo de energia negativa é $-E$ com igual multiplicidade.`, px, py, pz, p2, m*m, p2, fmtFloat4(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energia em unidades hbar = c = 1",
				signConvention: "ramo de energia positiva de H_D = alpha.p + beta m",
				coordinates:    "autoestado de momento de partícula livre em três dimensões espaciais",
				modelValidity:  "hamiltoniana de Dirac livre com massa positiva e momento real",
				limitingCase:   "E se reduz à massa m no momento zero e a |p| em momento alto",
			},
			pfacts("m", m, "px", px, "py", py, "pz", pz))
	case 2:
		E := limit(1, 30)
		px := limit(-10, 10)
		py := limit(-10, 10)
		pz := limit(-10, 10)
		m := limit(1, 20)
		ans := E*E - px*px - py*py - pz*pz - m*m
		return mkProblem("dirac_onshell_residual", kp,
			fmt.Sprintf(`Um candidato a quadrimomento de onda plana é $(E,p_x,p_y,p_z) = (%d,%d,%d,%d)$ com massa de Dirac $m = %d$ em unidades $\hbar = c = 1$. Calcule o resíduo on-shell $R = E^2 - p_x^2 - p_y^2 - p_z^2 - m^2$.`, E, px, py, pz, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A avaliação resulta em $%d^2 - (%d)^2 - (%d)^2 - (%d)^2 - %d^2 = %d$. A onda plana satisfaz a equação de Dirac on-shell precisamente quando $R = 0$.`, E, px, py, pz, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "resíduo da massa ao quadrado",
				signConvention: "condição on-shell E^2 = |p|^2 + m^2 com assinatura (+,-,-,-)",
				coordinates:    "espaço dos quadrimomentos para uma onda plana de Dirac",
				modelValidity:  "relação de dispersão de Dirac livre com massa finita",
				limitingCase:   "o resíduo se anula sobre a camada de massa e é positivo ou negativo fora dela",
			},
			pfacts("E", E, "px", px, "py", py, "pz", pz, "m", m))
	default:
		E1 := limit(1, 30)
		E2 := limit(1, 30)
		p1 := limit(-15, 15)
		q1 := limit(-15, 15)
		m := limit(1, 20)
		ans := 4 * (E1*E2 - p1*q1 + m*m)
		return mkProblem("dirac_spin_sum_trace", kp,
			fmt.Sprintf(`Em 1+1 dimensões com assinatura $(+,-)$, dois espinores on-shell carregam momentos $p = (%d,%d)$ e $q = (%d,%d)$ e massa $m = %d$ em unidades $\hbar = c = 1$. Calcule o traço somado sobre spins $\operatorname{Tr}((\slashed p + m)(\slashed q + m)) = 4(p\cdot q + m^2)$.`, E1, p1, E2, q1, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O produto escalar é $p\cdot q = %d \cdot %d - (%d) \cdot %d = %d$. Portanto, o traço é $4(%d + %d^2) = %d$.`, E1, E2, p1, q1, E1*E2-p1*q1, E1*E2-p1*q1, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "traço somado sobre spins",
				signConvention: "assinatura de Minkowski 1+1 (+,-) e identidades padrão de traços de gammas",
				coordinates:    "espaço de momentos de espinores de Dirac bidimensionais",
				modelValidity:  "ondas planas livres de spin 1/2 com massa m e momentos on-shell",
				limitingCase:   "o traço se reduz a 4m^2 para momentos espaciais nulos e se anula para momentos ortogonais sem massa",
			},
			pfacts("E1", E1, "p1", p1, "E2", E2, "q1", q1, "m", m))
	}
}

func genCPTDiscrete(kp int) generator.Problem {
	switch kp {
	case 1:
		L := limit(0, 20)
		N := limit(1, 20)
		sign := 1
		if (N*(L+1))%2 == 1 {
			sign = -1
		}
		return mkProblem("cpt_total_parity", kp,
			fmt.Sprintf(`Cada um dos $N = %d$ estados ligados férmion-antiférmion tem momento angular orbital $L = %d$ e paridade intrínseca $P = (-1)^{L+1}$. Calcule o sinal da paridade total $(-1)^{N(L+1)}$ como $+1$ ou $-1$.`, N, L),
			fmt.Sprintf("%d", sign),
			fmt.Sprintf(`O expoente total é $N(L+1) = %d \cdot %d = %d$, que é %s. Portanto, a paridade total é $%d$.`, N, L+1, N*(L+1), map[bool]string{true: "ímpar", false: "par"}[N*(L+1)%2 == 1], sign),
			physMeta{
				unit: "dimensionless", dimension: "sinal da paridade",
				signConvention: "paridade intrínseca férmion-antiférmion (-1)^{L+1}",
				coordinates:    "números quânticos internos e orbitais de múltiplas partículas",
				modelValidity:  "estados ligados que conservam paridade com momento angular orbital definido",
				limitingCase:   "N par com L+1 par dá paridade positiva e produtos ímpares dão paridade negativa",
			},
			pfacts("L", L, "N", N))
	case 2:
		Nf := limit(0, 20)
		Nb := limit(0, 20)
		sign := 1
		if Nf%2 == 1 {
			sign = -1
		}
		return mkProblem("cpt_time_reversal_square", kp,
			fmt.Sprintf(`Um sistema de múltiplas partículas contém $N_f = %d$ constituintes fermiônicos de spin semi-inteiro e $N_b = %d$ constituintes bosônicos. Calcule o autovalor do operador reversão temporal ao quadrado $T^2 = (-1)^{N_f}$ como $+1$ ou $-1$.`, Nf, Nb),
			fmt.Sprintf("%d", sign),
			fmt.Sprintf(`Cada férmion contribui com um fator $-1$ para $T^2$ e cada bóson contribui com $+1$. Com $N_f = %d$ e $N_b = %d$, o sinal é $(-1)^{%d} = %d$.`, Nf, Nb, Nf, sign),
			physMeta{
				unit: "dimensionless", dimension: "sinal do quadrado antiunitário",
				signConvention: "T é antiunitário com T^2 = (-1)^{2s} por constituinte",
				coordinates:    "conteúdo de partículas do espaço de Fock rotulado pela estatística de spin",
				modelValidity:  "espaço de Hilbert de múltiplas partículas invariante por reversão temporal com número fermiônico definido",
				limitingCase:   "sistemas puramente bosônicos têm T^2 = +1 e um número ímpar de férmions dá T^2 = -1",
			},
			pfacts("Nf", Nf, "Nb", Nb))
	default:
		Nf := limit(0, 20)
		Nb := limit(0, 20)
		deg := 1
		if Nf%2 == 1 {
			deg = 2
		}
		return mkProblem("cpt_kramers_degeneracy", kp,
			fmt.Sprintf(`Um sistema invariante por reversão temporal contém $N_f = %d$ constituintes fermiônicos de spin semi-inteiro e $N_b = %d$ constituintes bosônicos. Usando o teorema de Kramers, calcule a degenerescência mínima de energia exigida pela simetria de reversão temporal.`, Nf, Nb),
			fmt.Sprintf("%d", deg),
			fmt.Sprintf(`A degenerescência de Kramers se aplica quando o autovalor total de T^2 é $-1$, o que ocorre para $N_f$ ímpar. Aqui $N_f = %d$ e $N_b = %d$, então a degenerescência mínima é $%d$.`, Nf, Nb, deg),
			physMeta{
				unit: "dimensionless", dimension: "degenerescência mínima",
				signConvention: "pares de Kramers impostos quando T^2 = -1 e T comuta com H",
				coordinates:    "autoespaço de energia invariante por reversão temporal",
				modelValidity:  "sistema não relativístico ou invariante de Lorentz com simetria antiunitária de reversão temporal",
				limitingCase:   "um campo magnético externo pode separar os pares de Kramers, enquanto perturbações eletrostáticas os preservam",
			},
			pfacts("Nf", Nf, "Nb", Nb))
	}
}
