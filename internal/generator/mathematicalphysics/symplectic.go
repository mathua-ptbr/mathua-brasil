package mathematicalphysics

import (
	"fmt"
	"math"

	"github.com/chuma-beep/mathua/internal/generator"
)

func symplecticConcepts() []mpGen {
	return []mpGen{
		{id: "mathphys.symp.symplectic_manifolds", label: "Variedades simpléticas e 2-formas não degeneradas", gen: genSymplecticManifolds},
		{id: "mathphys.symp.darboux_theorem", label: "Teorema de Darboux e coordenadas canônicas locais", gen: genDarboux},
		{id: "mathphys.symp.hamiltonian_vf", label: "Campos vetoriais hamiltonianos e volume de Liouville", gen: genHamiltonianVF},
		{id: "mathphys.symp.poisson_brackets", label: "Colchetes de Poisson e variedades de Poisson", gen: genPoissonBrackets},
		{id: "mathphys.symp.canonical_transforms", label: "Simplectomorfismos e funções geradoras", gen: genCanonicalTransforms},
		{id: "mathphys.symp.lagrangian_submanifolds", label: "Subvariedades lagrangianas e geometria de Hamilton-Jacobi", gen: genLagrangianSubmanifolds},
		{id: "mathphys.symp.liouville_integrability", label: "Integrabilidade de Liouville-Arnold e toros invariantes", gen: genLiouvilleIntegrability},
		{id: "mathphys.symp.action_angle", label: "Coordenadas de ação-ângulo e invariantes adiabáticos", gen: genActionAngle},
		{id: "mathphys.symp.momentum_maps", label: "Ações de grupo hamiltonianas e aplicações momento equivariantes", gen: genMomentumMaps},
		{id: "mathphys.symp.marsden_weinstein", label: "Redução simplética de Marsden-Weinstein", gen: genMarsdenWeinstein},
	}
}

func genSymplecticManifolds(kp int) generator.Problem {
	switch kp {
	case 1:
		uq := limit(-9, 9)
		up := limit(-9, 9)
		vq := limit(-9, 9)
		vp := limit(-9, 9)
		ans := uq*vp - up*vq
		return mkProblem("symp_man_pairing", kp,
			fmt.Sprintf(`No plano simplético com forma canônica $\omega = dq \wedge dp$, calcule $\omega(u,v)$ para os vetores tangentes $u = %d\,\partial_q + %d\,\partial_p$ e $v = %d\,\partial_q + %d\,\partial_p$.`, uq, up, vq, vp),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O emparelhamento canônico é $\omega(u,v) = u_q v_p - u_p v_q = (%d)(%d) - (%d)(%d) = %d$.`, uq, vp, up, vq, ans),
			physMeta{
				unit: "dimensionless", dimension: "área simplética",
				signConvention: "omega = dq wedge dp dá omega(d_q,d_p) = +1",
				coordinates:    "coordenadas de Darboux (q,p) em R^2",
				modelValidity:  "vetores tangentes de coeficientes constantes em um ponto de um plano simplético",
				limitingCase:   "omega(u,u) = 0 por antissimetria e omega é não degenerada",
			},
			pfacts("uq", uq, "para cima", up, "vq", vq, "vp", vp))
	case 2:
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-8, 8)
		ans := a + b + c
		return mkProblem("symp_man_closedness", kp,
			fmt.Sprintf(`Em $\mathbb{R}^3$, considere $\omega = %d x\,dy \wedge dz + %d y\,dz \wedge dx + %d z\,dx \wedge dy$. Calcule o coeficiente de $dx \wedge dy \wedge dz$ em $d\omega$.`, a, b, c),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A diferenciação exterior dá $d\omega = (%d + %d + %d)\,dx \wedge dy \wedge dz = %d\,dx \wedge dy \wedge dz$. A forma é fechada exatamente quando esse coeficiente se anula.`, a, b, c, ans),
			physMeta{
				unit: "dimensionless", dimension: "coeficiente da 3-forma",
				signConvention: "orientação dx wedge dy wedge dz positiva",
				coordinates:    "coordenadas cartesianas em R^3",
				modelValidity:  "2-forma suave de coeficientes constantes; a condição de fechada é local",
				limitingCase:   "d omega se anula quando a soma dos coeficientes é zero; formas fechadas persistem sob pullback",
			},
			pfacts("a", a, "b", b, "c", c))
	default:
		a := limit(2, 12)
		b := limit(2, 12)
		n := limit(1, 4)
		ans := ipowInt(a*b, n)
		return mkProblem("symp_man_volume", kp,
			fmt.Sprintf(`Para a aplicação linear $(q_i,p_i) \mapsto (%d q_i, %d p_i)$ no espaço vetorial simplético de dimensão $2n$ com $n = %d$, calcule o fator pelo qual a forma de volume de Liouville $\omega^n/n!$ escala.`, a, b, n),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Cada par canônico contribui com um fator $%d \cdot %d = %d$, e $n = %d$ pares dão $(%d)^%d = %d$.`, a, b, a*b, n, a*b, n, ans),
			physMeta{
				unit: "dimensionless", dimension: "fator de escala do volume",
				signConvention: "escala positiva que preserva a orientação",
				coordinates:    "n pares canônicos (q_i,p_i) em R^{2n}",
				modelValidity:  "aplicação linear diagonal de escala em um espaço vetorial simplético",
				limitingCase:   "a aplicação é simplética quando o fator é igual a 1; o volume se anula apenas em limites degenerados",
			},
			pfacts("a", a, "b", b, "n", n))
	}
}

func genDarboux(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(2, 20)
		b := limit(2, 20)
		ans := 2 * a * b
		return mkProblem("darboux_volume_two_form", kp,
			fmt.Sprintf(`Em $\mathbb{R}^4$, considere a 2-forma constante $\omega = %d\,dx_1 \wedge dx_2 + %d\,dx_3 \wedge dx_4$. Calcule o coeficiente de $dx_1 \wedge dx_2 \wedge dx_3 \wedge dx_4$ em $\omega \wedge \omega$.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Como $\omega$ é uma 2-forma, $\omega \wedge \omega = 2(%d\,dx_1 \wedge dx_2) \wedge (%d\,dx_3 \wedge dx_4) = %d\,dx_1 \wedge dx_2 \wedge dx_3 \wedge dx_4$. O fato de não se anular confirma a não degenerescência local e a aplicabilidade de Darboux.`, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "coeficiente da 4-forma",
				signConvention: "orientação dx1 cunha dx2 cunha dx3 cunha dx4 positiva",
				coordinates:    "coordenadas do tipo Darboux em R^4",
				modelValidity:  "2-forma constante em R^4; a não degenerescência é uma condição aberta pontual",
				limitingCase:   "o coeficiente se anula se a ou b se anular e a forma degenera",
			},
			pfacts("a", a, "b", b))
	case 2:
		a := limit(2, 30)
		b := limit(1, a-1)
		ans := float64(a) / float64(a-b)
		return mkProblem("darboux_moser_critical", kp,
			fmt.Sprintf(`Seja $\omega_t = (%d + t(%d - %d))\,dx \wedge dy$ a homotopia linear de Moser entre duas formas simpléticas constantes em $\mathbb{R}^2$. Para qual valor de $t$ a forma se torna degenerada? Arredonde para 2 casas decimais.`, a, b, a),
			fmtFloat2(ans),
			fmt.Sprintf(`O coeficiente é $%d + t(%d - %d)$. Igualando-o a zero, obtém-se $t = %d / %d = %s$.`, a, b, a, a, a-b, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "parâmetro de homotopia",
				signConvention: "t varia de 0 a 1 entre as formas extremas",
				coordinates:    "parâmetro de interpolação 1D t em R^2",
				modelValidity:  "formas simpléticas de coeficientes constantes em uma vizinhança contrátil",
				limitingCase:   "t = 0 recupera a primeira forma e t = 1 a segunda; a degenerescência ocorre no parâmetro calculado",
			},
			pfacts("a", a, "b", b))
	default:
		c := limit(2, 40)
		a := limit(2, 20)
		ans := float64(c) / float64(a)
		return mkProblem("darboux_canonical_chart", kp,
			fmt.Sprintf(`Em $\mathbb{R}^2$, uma 2-forma é $\omega = %d\,dx \wedge dy$. Uma carta de Darboux local é tomada como $q = %d x$ e $p = b y$. Calcule $b$ de modo que $dq \wedge dp = \omega$. Arredonde para 2 casas decimais.`, c, a),
			fmtFloat2(ans),
			fmt.Sprintf(`O pullback é $dq \wedge dp = (%d)(b)\,dx \wedge dy$, logo $b = %d / %d = %s$.`, a, c, a, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "escala de coordenadas",
				signConvention: "dq cunha dp tomada com orientação positiva",
				coordinates:    "carta canônica linear (q,p) sobre (x,y)",
				modelValidity:  "densidade simplética constante positiva em R^2",
				limitingCase:   "b -> 0 tornaria a carta degenerada; b = 1 quando c = a",
			},
			pfacts("c", c, "a", a))
	}
}

func genHamiltonianVF(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 7)
		b := limit(1, 7)
		c := limit(-7, 7)
		q := limit(-6, 6)
		p := limit(-6, 6)
		if q == 0 && p == 0 {
			q = 1
		}
		qdot := 2*b*p + c*q
		pdot := -(2*a*q + c*p)
		ans := math.Hypot(float64(qdot), float64(pdot))
		return mkProblem("ham_vf_magnitude", kp,
			fmt.Sprintf(`Para o hamiltoniano $H = %d q^2 + %d p^2 + (%d) q p$ em coordenadas de Darboux $(q,p)$, calcule o módulo $|X_H|$ do campo vetorial hamiltoniano $X_H = (\partial_p H, -\partial_q H)$ em $(q,p) = (%d, %d)$. Arredonde para 2 casas decimais.`, a, b, c, q, p),
			fmtFloat2(ans),
			fmt.Sprintf(`Aqui $\dot q = \partial_p H = %d p + (%d) q = %d$ e $\dot p = -\partial_q H = -%d q - (%d) p = %d$. Assim, $|X_H| = \sqrt{%d^2 + (%d)^2} = %s$.`, 2*b, c, qdot, 2*a, c, pdot, qdot, pdot, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "energia por par canônico",
				signConvention: "X_H = (dH/dp, -dH/dq) a partir de omega = dq cunha dp",
				coordinates:    "coordenadas de Darboux (q,p)",
				modelValidity:  "hamiltoniano quadrático suave com forma simplética unitária",
				limitingCase:   "X_H se anula em um ponto crítico de H; o fluxo preserva H e omega",
			},
			pfacts("a", a, "b", b, "c", c, "q", q, "p", p))
	case 2:
		a := limit(-15, 15)
		b := limit(-15, 15)
		c := limit(-15, 15)
		d := limit(-15, 15)
		ans := a + d
		return mkProblem("ham_vf_divergence", kp,
			fmt.Sprintf(`Um campo vetorial plano tem componentes $F_q = %d q + %d p$ e $F_p = %d q + %d p$. Calcule seu divergente $\partial_q F_q + \partial_p F_p$ para testar a preservação do volume no espaço de fases.`, a, b, c, d),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`As derivadas parciais são $\partial_q F_q = %d$ e $\partial_p F_p = %d$, logo o divergente é $%d + %d = %d$. Ele se anula exatamente quando o campo preserva área.`, a, d, a, d, ans),
			physMeta{
				unit: "dimensionless", dimension: "tempo inverso",
				signConvention: "divergente positivo significa que a área do espaço de fases se expande",
				coordinates:    "coordenadas cartesianas do plano de fases (q,p)",
				modelValidity:  "campo vetorial linear autônomo em R^2",
				limitingCase:   "divergente nulo é a condição infinitesimal de Liouville; campos hamiltonianos têm divergente zero",
			},
			pfacts("a", a, "b", b, "c", c, "d", d))
	default:
		a := limit(1, 20)
		b := limit(1, 20)
		E := limit(1, 30)
		ans := 2.0 * math.Pi * float64(E) / math.Sqrt(float64(a*b))
		return mkProblem("ham_vf_ellipse_area", kp,
			fmt.Sprintf(`Para $H(q,p) = \frac{1}{2}(%d q^2 + %d p^2)$, calcule a área do espaço de fases delimitada pela curva de nível de energia $H = %d$ em um grau de liberdade usado pelo volume de Liouville. Arredonde para 2 casas decimais.`, a, b, E),
			fmtFloat2(ans),
			fmt.Sprintf(`A curva de nível é uma elipse com semieixos $\sqrt{2E/%d}$ e $\sqrt{2E/%d}$, logo sua área é $\pi \sqrt{2E/%d}\sqrt{2E/%d} = 2\pi E/\sqrt{ab} = %s$.`, a, b, a, b, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "área do espaço de fases",
				signConvention: "orientação anti-horária no plano (q,p)",
				coordinates:    "coordenadas de Darboux (q,p) com ômega = dq cunha dp",
				modelValidity:  "hamiltoniano quadrático positivo-definido com E > 0",
				limitingCase:   "a área se anula quando E -> 0 e cresce linearmente em E",
			},
			pfacts("a", a, "b", b, "E", E))
	}
}

func genPoissonBrackets(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(1, 8)
		b := limit(1, 8)
		if b%2 == 0 {
			a = limit(1, 8)
		}
		q := limit(1, 6)
		p := limit(1, 6)
		ans := 3 * a * b * q * q * p * p
		return mkProblem("poisson_polynomial", kp,
			fmt.Sprintf(`Usando o colchete canônico $\{q,p\} = 1$, calcule $\{ %d q^2 p, %d q p^2 \}$ em $(q,p) = (%d, %d)$.`, a, b, q, p),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Pela regra de Leibniz, $\{a q^2 p, b q p^2\} = ab(2q p \cdot 2q p - q^2 \cdot p^2) = 3ab q^2 p^2$. Substituindo, obtém-se $3(%d)(%d)(%d)^2(%d)^2 = %d$.`, a, b, q, p, ans),
			physMeta{
				unit: "dimensionless", dimension: "taxa de produto de observáveis",
				signConvention: "{q,p} = +1 em coordenadas de Darboux",
				coordinates:    "plano de fase (q,p)",
				modelValidity:  "observáveis polinomiais e a estrutura simplética de Poisson padrão",
				limitingCase:   "o colchete se anula nos eixos q = 0 ou p = 0 e é antissimétrico",
			},
			pfacts("a", a, "b", b, "q", q, "p", p))
	case 2:
		a := limit(1, 10)
		b := limit(1, 10)
		q := limit(1, 8)
		p := limit(1, 8)
		ans := 2 * (a*p*p - b*q*q)
		return mkProblem("poisson_evolution", kp,
			fmt.Sprintf(`Para $f(q,p) = q p$ e $H(q,p) = %d p^2 + %d q^2$ com $\{q,p\} = 1$, calcule a derivada temporal inicial $\{f,H\}$ em $(q,p) = (%d, %d)$.`, a, b, q, p),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O colchete é $\{qp,H\} = p(2 \cdot %d p) - q(2 \cdot %d q) = %d p^2 - %d q^2$. Em $(%d,%d)$ isso dá %d.`, a, b, 2*a, 2*b, q, p, ans),
			physMeta{
				unit: "dimensionless", dimension: "energy",
				signConvention: "df/dt = {f,H} para ômega = dq cunha dp",
				coordinates:    "coordenadas de Darboux (q,p)",
				modelValidity:  "fluxo hamiltoniano canônico com hamiltoniano quadrático suave",
				limitingCase:   "o colchete se anula no momento nulo ou em um ponto de retorno onde a p^2 = b q^2",
			},
			pfacts("a", a, "b", b, "q", q, "p", p))
	default:
		a := limit(-8, 8)
		b := limit(-8, 8)
		c := limit(-8, 8)
		d := limit(-8, 8)
		Lz := limit(-10, 10)
		ans := (a*d - b*c) * Lz
		return mkProblem("poisson_lie_poisson", kp,
			fmt.Sprintf(`Em $\mathfrak{so}(3)^*$ com o colchete de Lie-Poisson $\{L_x,L_y\}=L_z$ e colchetes cíclicos, calcule $\{ %d L_x + (%d) L_y, %d L_x + (%d) L_y \}$ em $L_z = %d$.`, a, b, c, d, Lz),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A bilinearidade e a antissimetria dão $(%d \cdot %d - (%d) \cdot %d)L_z = %d L_z$. Em $L_z = %d$ o valor é %d.`, a, d, b, c, a*d-b*c, Lz, ans),
			physMeta{
				unit: "dimensionless", dimension: "momento angular ao quadrado",
				signConvention: "{L_x,L_y} = L_z com simetria cíclica",
				coordinates:    "coordenadas lineares na álgebra de Lie dual so(3)*",
				modelValidity:  "funções lineares em uma estrutura de Lie-Poisson com Casimir L^2",
				limitingCase:   "o colchete se anula para funções de Casimir e em combinações lineares proporcionais",
			},
			pfacts("a", a, "b", b, "c", c, "d", d, "Lz", Lz))
	}
}

func genCanonicalTransforms(kp int) generator.Problem {
	switch kp {
	case 1:
		a := limit(2, 12)
		b := limit(-11, 11)
		c := limit(-11, 11)
		d := limit(2, 12)
		ans := a*d - b*c
		return mkProblem("canon_symplectic_entry", kp,
			fmt.Sprintf(`Para a aplicação linear do espaço de fase com matriz $S = \begin{pmatrix} %d & %d \\ %d & %d \end{pmatrix}$ e $J = \begin{pmatrix} 0 & 1 \\ -1 & 0 \end{pmatrix}$, calcule a entrada $(1,2)$ de $S^T J S$.`, a, b, c, d),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Como $S^T J S = (ad-bc)J$, a entrada $(1,2)$ é $ad-bc = (%d)(%d) - (%d)(%d) = %d$. A aplicação é simplética exatamente quando isso é igual a 1.`, a, d, b, c, ans),
			physMeta{
				unit: "dimensionless", dimension: "coeficiente da forma simplética",
				signConvention: "J = [[0,1],[-1,0]] com q primeiro e p segundo",
				coordinates:    "coordenadas lineares do espaço de fase (q,p)",
				modelValidity:  "transformação linear em um grau de liberdade",
				limitingCase:   "a entrada é igual a 1 em Sp(2,R) = SL(2,R); matrizes degeneradas dão outros valores",
			},
			pfacts("a", a, "b", b, "c", c, "d", d))
	case 2:
		a := limit(-6, 6)
		Q := limit(-10, 10)
		P := limit(-10, 10)
		ans := (Q-a*P)*(Q-a*P) + P*P
		return mkProblem("canon_shear_hamiltonian", kp,
			fmt.Sprintf(`O cisalhamento canônico $Q = q + (%d) p$ e $P = p$ transforma $H = \frac{1}{2}(q^2 + p^2)$ em $H'(Q,P)$. Calcule $2H'(Q,P)$ em $(Q,P) = (%d, %d)$.`, a, Q, P),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Como $q = Q - (%d)P$ e $p = P$, temos $2H' = (Q - (%d)P)^2 + P^2$. Substituindo, obtém-se $%d$.`, a, a, ans),
			physMeta{
				unit: "dimensionless", dimension: "o dobro da energia",
				signConvention: "convenção canônica Q = q + a p, P = p",
				coordinates:    "coordenadas de Darboux antigas e novas (q,p) e (Q,P)",
				modelValidity:  "simplectomorfismo linear preservando {Q,P} = 1",
				limitingCase:   "a = 0 recupera 2H = Q^2 + P^2",
			},
			pfacts("a", a, "Q", Q, "P", P))
	default:
		a := limit(1, 8)
		b := limit(1, 8)
		q := limit(-8, 8)
		P := limit(-8, 8)
		ans := a*P + 2*b*q
		return mkProblem("canon_gen_function", kp,
			fmt.Sprintf(`Uma função geradora do tipo 2 é $F_2(q,P) = %d q P + %d q^2$. Com $p = \partial F_2/\partial q$ e $Q = \partial F_2/\partial P$, calcule $p$ em $q = %d$ e $P = %d$.`, a, b, q, P),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Derivando, obtém-se $p = %d P + 2 \cdot %d q$ e $Q = %d q$. Substituindo $q = %d$ e $P = %d$, obtém-se $p = %d$.`, a, b, a, q, P, ans),
			physMeta{
				unit: "dimensionless", dimension: "momento canônico",
				signConvention: "convenções do tipo 2 p = dF2/dq e Q = dF2/dP",
				coordinates:    "coordenadas mistas (q,P) e par canônico (Q,P)",
				modelValidity:  "função geradora suave com hessiana mista a não nula",
				limitingCase:   "b = 0 dá a transformação pontual p = a P; a = 1 dá Q = q",
			},
			pfacts("a", a, "b", b, "q", q, "P", P))
	}
}

func genLagrangianSubmanifolds(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 30)
		k := limit(1, n)
		ans := 2*n - k
		return mkProblem("lagrangian_complement_dim", kp,
			fmt.Sprintf(`Em um espaço vetorial simplético de dimensão $2n$ com $n = %d$, um subespaço $W$ tem dimensão $k = %d$. Calcule $\dim W^{\omega}$, a dimensão de seu complemento ortogonal simplético.`, n, k),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A não degenerescência de $\omega$ dá $\dim W + \dim W^\omega = 2n$. Assim, $\dim W^\omega = 2 \cdot %d - %d = %d$.`, n, k, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão do espaço vetorial",
				signConvention: "complemento ortogonal simplético em relação a ômega não degenerada",
				coordinates:    "espaço vetorial simplético linear de dimensão 2n",
				modelValidity:  "forma skew não degenerada de dimensão finita",
				limitingCase:   "W é lagrangiano quando dim W = n e então W = W^omega",
			},
			pfacts("n", n, "k", k))
	case 2:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := a - b
		return mkProblem("lagrangian_exterior_derivative", kp,
			fmt.Sprintf(`Considere a 1-forma $\alpha = %d q_1\,dq_2 + %d q_2\,dq_1$ em $\mathbb{R}^2$. Calcule o coeficiente de $dq_1 \wedge dq_2$ em $d\alpha$ para testar se seu gráfico é lagrangiano.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Derivando, obtém-se $d\alpha = %d\,dq_1 \wedge dq_2 + %d\,dq_2 \wedge dq_1 = (%d - %d)\,dq_1 \wedge dq_2 = %d\,dq_1 \wedge dq_2$. O gráfico é lagrangiano exatamente quando isso se anula.`, a, b, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "coeficiente da 2-forma",
				signConvention: "orientação positiva de dq1 wedge dq2",
				coordinates:    "coordenadas de base (q1,q2) de um fibrado cotangente",
				modelValidity:  "1-forma suave; seu gráfico é lagrangiano se, e somente se, d alpha = 0",
				limitingCase:   "a fechadura falha a menos que a = b, quando alpha é exata",
			},
			pfacts("a", a, "b", b))
	default:
		m := limit(1, 12)
		a := limit(-10, 10)
		b := limit(-10, 10)
		q := limit(-8, 8)
		ans := float64(a*q+b) / float64(m)
		return mkProblem("lagrangian_hj_velocity", kp,
			fmt.Sprintf(`Em um gráfico de Hamilton-Jacobi $p = \partial S/\partial q$ com $S(q) = \frac{%d}{2} q^2 + (%d) q$ e hamiltoniano cinético $H = p^2/(2m)$ com $m = %d$, calcule a velocidade de configuração $\dot q = p/m$ em $q = %d$. Arredonde para 2 casas decimais.`, a, b, m, q),
			fmtFloat2(ans),
			fmt.Sprintf(`O momento do gráfico é $p = %d q + (%d) = %d$ em $q = %d$. Dividindo por $m = %d$, obtém-se $\dot q = %d/%d = %s$.`, a, b, a*q+b, q, m, a*q+b, m, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "velocity",
				signConvention: "p = dS/dq e qdot = dH/dp = p/m",
				coordinates:    "coordenada de configuração q com gráfico de Legendre p(q)",
				modelValidity:  "termo cinético quadrático não relativístico com massa positiva",
				limitingCase:   "a velocidade é constante para a = 0 e se anula no ponto de retorno p = 0",
			},
			pfacts("m", m, "a", a, "b", b, "q", q))
	}
}

func genLiouvilleIntegrability(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(2, 30)
		m := limit(0, n-1)
		ans := n - m
		return mkProblem("liouville_needed_integrals", kp,
			fmt.Sprintf(`Um sistema hamiltoniano em um espaço de fase de dimensão $2n$ tem $n = %d$ graus de liberdade e $m = %d$ integrais independentes conhecidas em involução. Quantas integrais comutantes adicionais são necessárias para a integrabilidade de Liouville?`, n, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A integrabilidade de Liouville em um espaço de fase de dimensão $2n$ requer $n$ integrais independentes em involução. Com $m = %d$ já conhecidas, são necessárias $%d - %d = %d$ adicionais.`, m, n, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "contagem de integrais",
				signConvention: "contagem positiva de integrais comutantes independentes adicionais",
				coordinates:    "espaço de fase simplético de dimensão 2n",
				modelValidity:  "sistema hamiltoniano regular com integrais funcionalmente independentes em involução",
				limitingCase:   "não precisa de integrais adicionais quando m = n e o movimento é Liouville integrável",
			},
			pfacts("n", n, "m", m))
	case 2:
		n := limit(2, 30)
		m := limit(1, n)
		ans := 2*n - m
		return mkProblem("liouville_level_dimension", kp,
			fmt.Sprintf(`Em uma variedade simplética de dimensão $2n$ com $n = %d$, sejam $m = %d$ integrais independentes em involução definindo um conjunto de nível comum regular. Calcule a dimensão desse conjunto de nível.`, n, m),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`A independência das $m$ restrições reduz a dimensão em $m$, então o conjunto de nível regular tem dimensão $2n - m = 2 \cdot %d - %d = %d$. Quando $m = n$, o conjunto de nível é lagrangiano.`, n, m, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão da variedade",
				signConvention: "a codimensão é igual ao número de restrições independentes",
				coordinates:    "conjunto de nível regular de integrais em involução",
				modelValidity:  "valor regular onde as diferenciais são linearmente independentes",
				limitingCase:   "m = n produz um conjunto de nível lagrangiano de dimensão n",
			},
			pfacts("n", n, "m", m))
	default:
		a := limit(2, 60)
		b := limit(2, 60)
		for a == b {
			b = limit(2, 60)
		}
		g := gcdInt(a, b)
		ans := (a + b) / g
		return mkProblem("liouville_winding_sum", kp,
			fmt.Sprintf(`Uma órbita no toro $T^2$ tem frequências angulares proporcionais a $%d$ e $%d$. Sua órbita fechada primitiva tem números de enrolamento $m = a/g$ e $n = b/g$, onde $g = \gcd(a,b)$. Calcule o número de enrolamento total $m + n$.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Dividindo por $g = \gcd(%d,%d) = %d$, obtêm-se os números de enrolamento $m = %d$ e $n = %d$. A soma deles é $%d$.`, a, b, g, a/g, b/g, ans),
			physMeta{
				unit: "dimensionless", dimension: "número de enrolamento",
				signConvention: "contagens de enrolamento inteiras positivas em um toro bidimensional",
				coordinates:    "coordenadas angulares em T^2 com frequências constantes",
				modelValidity:  "razão de frequências racional produzindo uma órbita fechada em um toro invariante",
				limitingCase:   "razões de frequências irracionais dão órbitas densas que não se fecham, em vez de um número de enrolamento finito",
			},
			pfacts("a", a, "b", b))
	}
}

func genActionAngle(kp int) generator.Problem {
	switch kp {
	case 1:
		E := limit(1, 30)
		a := limit(1, 20)
		b := limit(1, 20)
		ans := float64(E) / math.Sqrt(float64(a*b))
		return mkProblem("action_angle_action", kp,
			fmt.Sprintf(`Um oscilador unidimensional tem hamiltoniana $H(q,p) = \frac{1}{2}(%d q^2 + %d p^2)$. Calcule a variável de ação $I = \frac{1}{2\pi}\oint p\,dq$ na órbita $H = %d$. Arredonde para 2 casas decimais.`, a, b, E),
			fmtFloat2(ans),
			fmt.Sprintf(`A área no espaço de fases da elipse da órbita é $2\pi E/\sqrt{ab}$, então $I = \text{área}/(2\pi) = E/\sqrt{ab} = %d/\sqrt{%d \cdot %d} = %s$.`, E, a, b, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "action",
				signConvention: "I = (1/2pi) integral fechada de p dq com orientação positiva",
				coordinates:    "coordenadas de ação-ângulo (I,theta) para um grau de liberdade",
				modelValidity:  "órbita fechada de energia positiva de um oscilador quadrático não degenerado",
				limitingCase:   "I -> 0 quando E -> 0 no ponto de equilíbrio",
			},
			pfacts("E", E, "a", a, "b", b))
	case 2:
		a := limit(1, 20)
		b := limit(-20, 20)
		I := limit(1, 30)
		ans := 2*a*I + b
		return mkProblem("action_angle_frequency", kp,
			fmt.Sprintf(`Uma hamiltoniana integrável de um grau de liberdade em variáveis de ação é $H(I) = %d I^2 + (%d) I$. Calcule a frequência angular $\omega = dH/dI$ em $I = %d$.`, a, b, I),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Derivando, obtém-se $dH/dI = 2 \cdot %d I + (%d)$. Em $I = %d$, isso é igual a $%d$.`, a, b, I, ans),
			physMeta{
				unit: "dimensionless", dimension: "frequência angular",
				signConvention: "omega = dH/dI com theta periódico módulo 2pi",
				coordinates:    "coordenadas de ação-ângulo (I,theta)",
				modelValidity:  "hamiltoniana integrável de um grau de liberdade suave em I > 0",
				limitingCase:   "b desloca a frequência e a = 0 dá rotação uniforme",
			},
			pfacts("a", a, "b", b, "I", I))
	default:
		p1 := limit(1, 30)
		L1 := limit(2, 30)
		L2 := limit(2, 30)
		for L2 == L1 {
			L2 = limit(2, 30)
		}
		ans := float64(p1*L1) / float64(L2)
		return mkProblem("action_angle_adiabatic_box", kp,
			fmt.Sprintf(`Uma partícula em uma caixa unidimensional em expansão lenta tem ação $I = pL/\pi$. Se o comprimento da caixa muda de $L_1 = %d$ para $L_2 = %d$ e o momento inicial é $p_1 = %d$, calcule o momento final $p_2$ sob invariância adiabática. Arredonde para 2 casas decimais.`, L1, L2, p1),
			fmtFloat2(ans),
			fmt.Sprintf(`A invariância adiabática mantém $I = pL/\pi$ constante, então $p_2 L_2 = p_1 L_1$. Portanto, $p_2 = %d \cdot %d / %d = %s$.`, p1, L1, L2, fmtFloat2(ans)),
			physMeta{
				unit: "dimensionless", dimension: "momentum",
				signConvention: "magnitude do momento positiva e comprimento da caixa positivo",
				coordinates:    "coordenada da caixa x em [0,L] com ação I = pL/pi",
				modelValidity:  "variação lenta e adiabática da parede longe de ressonâncias",
				limitingCase:   "p_2 = p_1 quando L_2 = L_1 e p_2 diminui à medida que a caixa se expande",
			},
			pfacts("p1", p1, "L1", L1, "L2", L2))
	}
}

func genMomentumMaps(kp int) generator.Problem {
	switch kp {
	case 1:
		p1 := limit(-40, 40)
		p2 := limit(-40, 40)
		ans := p1 + p2
		return mkProblem("momentum_map_translation", kp,
			fmt.Sprintf(`Para duas partículas na reta com momentos $p_1 = %d$ e $p_2 = %d$, o levantamento cotangente das translações espaciais simultâneas tem aplicação momento $\mu = p_1 \xi^1 + p_2 \xi^2$ com componentes do gerador $\xi^1 = \xi^2 = 1$. Calcule $\mu$.`, p1, p2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O gerador é a mesma translação unitária para ambas as partículas, então $\mu = p_1 + p_2 = %d + (%d) = %d$.`, p1, p2, ans),
			physMeta{
				unit: "dimensionless", dimension: "momento linear",
				signConvention: "gerador de translação xi = +1 ao longo do eixo coordenado",
				coordinates:    "fibrado cotangente T*R^2 com posições e momentos",
				modelValidity:  "levantamento cotangente de uma ação de translação abeliana",
				limitingCase:   "o mapa momento se anula quando os momentos se cancelam e é aditivo entre partículas",
			},
			pfacts("p1", p1, "p2", p2))
	case 2:
		a := limit(-20, 20)
		b := limit(-20, 20)
		ans := a * b
		return mkProblem("momentum_map_comomentum", kp,
			fmt.Sprintf(`Em um plano simplético com $\{q,p\} = 1$, dois geradores hamiltonianos têm mapas momento $\mu^{\xi} = %d q$ e $\mu^{\eta} = %d p$. Calcule o colchete $\{\mu^{\xi},\mu^{\eta}\}$.`, a, b),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Usando $\{q,p\} = 1$, obtém-se $\{%d q, %d p\} = (%d)(%d)\{q,p\} = %d$. A equivariância identifica isso com o mapa momento do colchete de Lie dos geradores.`, a, b, a, b, ans),
			physMeta{
				unit: "dimensionless", dimension: "colchete de mapas momento",
				signConvention: "{q,p} = +1 e equivariância {mu^xi,mu^eta} = mu^[xi,eta]",
				coordinates:    "coordenadas de Darboux (q,p) com geradores lineares",
				modelValidity:  "geradores lineares com mapas momento definidos globalmente",
				limitingCase:   "o colchete se anula quando um dos geradores é trivial ou os mapas são proporcionais",
			},
			pfacts("a", a, "b", b))
	default:
		q1 := limit(-12, 12)
		q2 := limit(-12, 12)
		p1 := limit(-12, 12)
		p2 := limit(-12, 12)
		ans := q1*p2 - q2*p1
		return mkProblem("momentum_map_rotation", kp,
			fmt.Sprintf(`Em $T^*\mathbb{R}^2$ com a ação de rotação canônica, o mapa momento $U(1)$ é $\mu = q_1 p_2 - q_2 p_1$. Em $(q_1,q_2,p_1,p_2) = (%d, %d, %d, %d)$, calcule $\mu$.`, q1, q2, p1, p2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Avaliando o mapa momento quadrático, obtém-se $%d \cdot %d - (%d) \cdot %d = %d$.`, q1, p2, q2, p1, ans),
			physMeta{
				unit: "dimensionless", dimension: "momento angular",
				signConvention: "mapa momento da rotação anti-horária q1 p2 - q2 p1",
				coordinates:    "coordenadas cotangentes (q1,q2,p1,p2)",
				modelValidity:  "levantamento cotangente de rotações planas em torno da origem",
				limitingCase:   "mu = 0 para movimento radial e mu é conservado sob hamiltonianas invariantes por rotação",
			},
			pfacts("q1", q1, "q2", q2, "p1", p1, "p2", p2))
	}
}

func genMarsdenWeinstein(kp int) generator.Problem {
	switch kp {
	case 1:
		n := limit(3, 30)
		g := limit(1, 6)
		h := limit(1, g)
		if 2*n-g-h < 0 {
			h = 1
		}
		ans := 2*n - g - h
		return mkProblem("marsden_reduced_dimension", kp,
			fmt.Sprintf(`Uma ação hamiltoniana de um grupo de Lie com $\dim G = %d$ atua em uma variedade simplética de dimensão $2n = %d$ com $n = %d$. Em um valor regular de momento, o subgrupo de isotropia coadjunta tem dimensão $h = %d$. Calcule a dimensão reduzida de Marsden-Weinstein $\dim M - \dim G - \dim G_\nu$.`, g, 2*n, n, h),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O conjunto de nível regular tem dimensão $\dim M - \dim G = %d - %d = %d$. Quocientando pelo subgrupo de isotropia de dimensão $%d$, obtém-se $%d - %d = %d$.`, 2*n, g, 2*n-g, h, 2*n-g, h, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão da variedade",
				signConvention: "dimensão reduzida positiva para um valor regular de órbita coadjunta",
				coordinates:    "conjunto de nível de momento módulo isotropia coadjunta",
				modelValidity:  "valor regular de um mapa momento equivariante com quociente limpo",
				limitingCase:   "redução abeliana livre com dim G_nu = dim G dá dim M - 2 dim G",
			},
			pfacts("g", g, "n", n, "h", h))
	case 2:
		L := limit(2, 40)
		r := limit(0, L-1)
		ans := L - r
		return mkProblem("marsden_kernel_dimension", kp,
			fmt.Sprintf(`Em um conjunto de nível de momento regular de dimensão $L = %d$, a dois-forma restrita $i^*\omega$ tem posto $r = %d$. Calcule a dimensão de sua distribuição nula $\ker(i^*\omega)$.`, L, r),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`O teorema do núcleo e da imagem dá $\dim \ker(i^*\omega) = L - r = %d - %d = %d$. Esse núcleo é gerado pelas tangentes às órbitas de isotropia.`, L, r, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão do núcleo",
				signConvention: "o posto de uma dois-forma antissimétrica é par e não negativo",
				coordinates:    "fibrado tangente restrito a um conjunto de nível regular",
				modelValidity:  "dois-forma restrita de posto constante em um conjunto de nível suave",
				limitingCase:   "o núcleo se anula em um quociente simplético quando r = L",
			},
			pfacts("L", L, "r", r))
	default:
		n1 := limit(2, 30)
		n2 := limit(2, 30)
		ans := 2 * (n1 + n2 - 2)
		return mkProblem("marsden_cp_product_dim", kp,
			fmt.Sprintf(`Reduzir $\mathbb{C}^{%d}$ por $S^1$ em um nível regular não nulo dá $\mathbb{CP}^{%d-1}$, e reduzir $\mathbb{C}^{%d}$ por $S^1$ dá $\mathbb{CP}^{%d-1}$. Calcule a dimensão real do espaço reduzido produto.`, n1, n1, n2, n2),
			fmt.Sprintf("%d", ans),
			fmt.Sprintf(`Cada redução tem dimensão real $2(n-1)$, então o produto tem $2(%d-1) + 2(%d-1) = %d$.`, n1, n2, ans),
			physMeta{
				unit: "dimensionless", dimension: "dimensão da variedade real",
				signConvention: "dimensão complexa n-1 dá dimensão real 2n-2",
				coordinates:    "produto de espaços projetivos complexos reduzidos",
				modelValidity:  "níveis regulares não nulos de U(1) com ação livre do círculo",
				limitingCase:   "na origem o quociente é singular; n = 1 dá um ponto de dimensão zero",
			},
			pfacts("n1", n1, "n2", n2))
	}
}
